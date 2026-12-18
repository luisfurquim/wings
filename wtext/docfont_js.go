//go:build js && wasm

package wtext

// The browser half of the document-font door (see docfont.go): hand the
// bytes to the FontFace API, take them back when the document leaves, and
// keep a copy in the Origin Private File System — the browser's own
// per-origin storage, invisible to the page's network and to other
// origins — so a reload can bring the font back.
//
// Nothing here goes to the network, and nothing is written anywhere but
// this browser's private store: a font of unknown license that a user's
// book carries is not this library's to copy onto a server. The one
// exception is the app's own choice, encrypted per user (fontsync.go).
//
// Everything that waits on a promise runs on its own goroutine. None of
// it may be reached synchronously from a JS-invoked callback: the wait
// would block the event loop that has to deliver the answer.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"github.com/luisfurquim/wings/internal/jsguard"
)

// docFontDir is the OPFS directory holding document font files, one per
// distinct file, named by the SHA-256 of its bytes. Content addressing
// means a file is stored once however many documents carry it, and a file
// read back can be proven to be the one that was written.
const docFontDir = "wings-wtext-fonts"

type docFaceKey struct {
	owner any
	id    string
}

var (
	docFaceMu sync.Mutex
	// docFaces holds the FontFace objects active in document.fonts for each
	// document font, so they can be removed again.
	docFaces = map[docFaceKey][]js.Value{}
)

func init() {
	installDocFontFaces = installDocFaces
	releaseDocFontFaces = releaseDocFaces
	storeDocFontFiles = storeDocFiles
}

// awaitPromise blocks the calling goroutine until p settles.
func awaitPromise(p js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	ch := make(chan result, 1)
	var then, catch js.Func
	then = js.FuncOf(func(_ js.Value, args []js.Value) any {
		v := js.Undefined()
		if len(args) > 0 {
			v = args[0]
		}
		ch <- result{v: v}
		return nil
	})
	catch = js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := "promise rejected"
		if len(args) > 0 {
			// String(x) never throws on a value a promise can reject with,
			// unlike calling a method the value may not have.
			msg = js.Global().Get("String").Invoke(args[0]).String()
		}
		ch <- result{err: errors.New(msg)}
		return nil
	})
	p.Call("then", then, catch)
	r := <-ch
	then.Release()
	catch.Release()
	return r.v, r.err
}

// callAwait calls a promise-returning method and waits for it. The call
// itself is guarded: a browser without the API (or refusing it in this
// context) throws, and a throw across syscall/js is a panic.
func callAwait(op string, recv js.Value, method string, args ...any) (js.Value, error) {
	p, err := jsguard.Value(op, func() js.Value { return recv.Call(method, args...) })
	if err != nil {
		return js.Undefined(), err
	}
	return awaitPromise(p)
}

func toUint8Array(data []byte) js.Value {
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	return u8
}

// installDocFaces builds a FontFace per file and waits for the browser to
// parse it. A file the browser's sanitizer rejects fails here, with the
// browser's own reason, and is left out — which is also what keeps it out
// of a later export. Nothing is added to document.fonts until activate.
func installDocFaces(owner any, id, family string, srcs []WebFontSource,
	done func(loaded []WebFontSource, activate func(), err error)) {
	go func() {
		var (
			loaded []WebFontSource
			faces  []js.Value
		)
		for _, s := range srcs {
			face, err := loadDocFace(family, s)
			if err != nil {
				G.Logf(1, "wtext: document font %q %s/%s: the browser refused the file: %v\n",
					family, s.Style, s.Weight, err)
				continue
			}
			loaded = append(loaded, s)
			faces = append(faces, face)
		}
		if len(loaded) == 0 {
			done(nil, nil, fmt.Errorf("%w: the browser accepted none of the files of %q", ErrDocFont, family))
			return
		}
		activate := func() {
			key := docFaceKey{owner, id}
			docFaceMu.Lock()
			old := docFaces[key]
			docFaces[key] = faces
			docFaceMu.Unlock()
			if err := jsguard.Do("document.fonts", func() {
				fonts := js.Global().Get("document").Get("fonts")
				for _, f := range old {
					fonts.Call("delete", f)
				}
				for _, f := range faces {
					fonts.Call("add", f)
				}
			}); err != nil {
				G.Logf(1, "wtext: document font %q: %v\n", family, err)
			}
		}
		done(loaded, activate, nil)
	}()
}

// loadDocFace constructs one FontFace from bytes and waits for its load.
func loadDocFace(family string, s WebFontSource) (js.Value, error) {
	var loading js.Value
	face, err := jsguard.Value("FontFace", func() js.Value {
		desc := map[string]any{"style": s.Style, "weight": s.Weight}
		if s.Range != "" {
			desc["unicodeRange"] = s.Range
		}
		f := js.Global().Get("FontFace").New(family, toUint8Array(s.Data), desc)
		loading = f.Call("load")
		return f
	})
	if err != nil {
		return js.Undefined(), err
	}
	if _, err := awaitPromise(loading); err != nil {
		return js.Undefined(), err
	}
	return face, nil
}

// releaseDocFaces removes the faces of the given document fonts from the
// page.
func releaseDocFaces(owner any, ids []string) {
	var gone []js.Value
	docFaceMu.Lock()
	for _, id := range ids {
		key := docFaceKey{owner, id}
		gone = append(gone, docFaces[key]...)
		delete(docFaces, key)
	}
	docFaceMu.Unlock()
	if len(gone) == 0 {
		return
	}
	if err := jsguard.Do("document.fonts.delete", func() {
		fonts := js.Global().Get("document").Get("fonts")
		for _, f := range gone {
			fonts.Call("delete", f)
		}
	}); err != nil {
		G.Logf(1, "wtext: releasing document fonts: %v\n", err)
	}
}

// ── the browser's private store ─────────────────────────────────────────

// openDocFontDir returns the OPFS directory of document fonts. With
// create false a directory that was never made is an error — there is
// nothing to read.
func openDocFontDir(create bool) (js.Value, error) {
	storage, err := jsguard.Value("navigator.storage", func() js.Value {
		return js.Global().Get("navigator").Get("storage")
	})
	if err != nil {
		return js.Undefined(), err
	}
	if !storage.Truthy() {
		return js.Undefined(), errors.New("this browser offers no private file storage here")
	}
	root, err := callAwait("opfs root", storage, "getDirectory")
	if err != nil {
		return js.Undefined(), err
	}
	return callAwait("opfs directory", root, "getDirectoryHandle", docFontDir,
		map[string]any{"create": create})
}

// docFontIndexName is the last-use index file inside docFontDir. It can
// never collide with a font file: those are named by 64 hex digits.
const docFontIndexName = "index.json"

// docFontStoreGate serializes the goroutines that touch the store from this
// page, so two fonts finishing together do not interleave their
// read-modify-write of the index. A channel, not a mutex: every holder
// waits on promises while holding it.
var docFontStoreGate = make(chan struct{}, 1)

// storeDocFiles writes the files of an installed document font to the
// private store, each under its checksum, marks them as just used, and
// prunes the store if that put it over its cap. Best effort throughout:
// storage that is full, absent or refused (some private-browsing modes)
// costs the font its survival across a reload, nothing else — and says so.
func storeDocFiles(srcs []WebFontSource) {
	if DocFontStoreLimit() == 0 {
		return // the app keeps no document fonts between sessions
	}
	files := make([]WebFontSource, len(srcs))
	copy(files, srcs)
	go func() {
		docFontStoreGate <- struct{}{}
		defer func() { <-docFontStoreGate }()
		dir, err := openDocFontDir(true)
		if err != nil {
			G.Logf(1, "wtext: document fonts are kept for this session only: %v\n", err)
			return
		}
		var used []string
		for _, s := range files {
			if s.sum == "" {
				continue
			}
			// Already there? Same name means same bytes.
			if _, err := callAwait("opfs lookup", dir, "getFileHandle", s.sum); err != nil {
				if err := writeDocFontFile(dir, s.sum, s.Data); err != nil {
					G.Logf(1, "wtext: a document font file was not stored and will not survive a reload: %v\n", err)
					continue
				}
			}
			used = append(used, s.sum)
		}
		idx := touchDocFontIndex(dir, used)
		pruneDocFontStore(dir, idx)
		syncStoredFiles(dir, files)
	}()
}

// touchDocFontIndex records that the given files were used now and writes
// the index back. It returns the index as it now stands.
func touchDocFontIndex(dir js.Value, sums []string) docFontIndex {
	idx := readDocFontIndex(dir)
	if len(sums) == 0 {
		return idx
	}
	now := time.Now().Unix()
	for _, sum := range sums {
		idx[sum] = now
	}
	if err := writeDocFontFile(dir, docFontIndexName, idx.encode()); err != nil {
		G.Logf(1, "wtext: the document font store could not record what was used: %v\n", err)
	}
	return idx
}

func readDocFontIndex(dir js.Value) docFontIndex {
	data, ok := readStoreText(dir, docFontIndexName, maxDocFontIndexLen)
	if !ok {
		return docFontIndex{} // first use, or unreadable: an empty index
	}
	return decodeDocFontIndex(data)
}

// readStoreText reads one of the store's own small bookkeeping files,
// bounded. ok is false when it is absent, empty, too big or unreadable.
func readStoreText(dir js.Value, name string, maxLen int) (data []byte, ok bool) {
	handle, err := callAwait("opfs lookup", dir, "getFileHandle", name)
	if err != nil {
		return nil, false
	}
	file, err := callAwait("opfs file", handle, "getFile")
	if err != nil {
		return nil, false
	}
	size, err := jsguard.Value("opfs size", func() int { return file.Get("size").Int() })
	if err != nil || size <= 0 || size > maxLen {
		return nil, false
	}
	text, err := callAwait("opfs read", file, "text")
	if err != nil {
		return nil, false
	}
	return []byte(text.String()), true
}

// listDocFontStore enumerates the font files in the store. Anything not
// named like a checksum is left alone and not counted — this code only
// ever answers for the files it wrote.
func listDocFontStore(dir js.Value, idx docFontIndex) ([]StoredDocFont, error) {
	it, err := jsguard.Value("opfs list", func() js.Value { return dir.Call("values") })
	if err != nil {
		return nil, err
	}
	inUse := docFontsInUse()
	var out []StoredDocFont
	for n := 0; n < maxDocFontStoreEntries; n++ {
		step, err := callAwait("opfs next", it, "next")
		if err != nil {
			return nil, err
		}
		entry, err := jsguard.Value("opfs entry", func() js.Value {
			if step.Get("done").Bool() {
				return js.Null()
			}
			return step.Get("value")
		})
		if err != nil {
			return nil, err
		}
		if entry.IsNull() {
			return out, nil
		}
		name, err := jsguard.Value("opfs name", func() string {
			if entry.Get("kind").String() != "file" {
				return ""
			}
			return entry.Get("name").String()
		})
		if err != nil || !sha256HexRE.MatchString(name) {
			continue
		}
		file, err := callAwait("opfs file", entry, "getFile")
		if err != nil {
			continue
		}
		f, err := jsguard.Value("opfs stat", func() StoredDocFont {
			return StoredDocFont{
				Sum:      name,
				Size:     int64(file.Get("size").Float()),
				LastUsed: time.UnixMilli(int64(file.Get("lastModified").Float())),
			}
		})
		if err != nil {
			continue
		}
		if at, ok := idx[name]; ok {
			f.LastUsed = time.Unix(at, 0)
		}
		f.InUse = inUse[name]
		out = append(out, f)
	}
	return out, nil
}

// pruneDocFontStore brings the store back under its cap, deleting what the
// app's policy (planDocFontPrune) chose.
func pruneDocFontStore(dir js.Value, idx docFontIndex) {
	files, err := listDocFontStore(dir, idx)
	if err != nil {
		G.Logf(1, "wtext: the document font store could not be listed, so it was not pruned: %v\n", err)
		return
	}
	remove, over := planDocFontPrune(files)
	if len(remove) == 0 && over == 0 {
		return
	}
	for _, sum := range remove {
		if _, err := callAwait("opfs remove", dir, "removeEntry", sum); err != nil {
			G.Logf(1, "wtext: a stored document font could not be deleted: %v\n", err)
			continue
		}
		delete(idx, sum)
	}
	if len(remove) > 0 {
		G.Logf(1, "wtext: the document font store was over its cap; deleted %d file(s) — a document that used one gets it back when its book is imported again\n", len(remove))
		if err := writeDocFontFile(dir, docFontIndexName, idx.encode()); err != nil {
			G.Logf(1, "wtext: the document font store could not record what was deleted: %v\n", err)
		}
	}
	if over > 0 {
		G.Logf(1, "wtext: the document font store is still %d bytes over its cap (%d): what remains is in use, or the pruning policy kept it\n",
			over, DocFontStoreLimit())
	}
}

func writeDocFontFile(dir js.Value, name string, data []byte) error {
	handle, err := callAwait("opfs create", dir, "getFileHandle", name, map[string]any{"create": true})
	if err != nil {
		return err
	}
	w, err := callAwait("opfs open", handle, "createWritable")
	if err != nil {
		return err
	}
	if _, err := callAwait("opfs write", w, "write", toUint8Array(data)); err != nil {
		return err
	}
	_, err = callAwait("opfs close", w, "close")
	return err
}

// readDocFontFile reads one stored file back and proves it is the one the
// reference names: its size is bounded before it is read, and its SHA-256
// must equal its name. The store is this origin's own, but it is still a
// place bytes come back from — treated as input, not as memory.
func readDocFontFile(dir js.Value, sum string) ([]byte, error) {
	handle, err := callAwait("opfs lookup", dir, "getFileHandle", sum)
	if err != nil {
		return nil, err
	}
	file, err := callAwait("opfs file", handle, "getFile")
	if err != nil {
		return nil, err
	}
	size, err := jsguard.Value("opfs size", func() int { return file.Get("size").Int() })
	if err != nil {
		return nil, err
	}
	if size <= 0 || size > MaxDocFontFileLen {
		return nil, fmt.Errorf("stored font file is %d bytes (max %d)", size, MaxDocFontFileLen)
	}
	buf, err := callAwait("opfs read", file, "arrayBuffer")
	if err != nil {
		return nil, err
	}
	data, err := jsguard.Value("opfs copy", func() []byte {
		u8 := js.Global().Get("Uint8Array").New(buf)
		out := make([]byte, u8.Get("length").Int())
		js.CopyBytesToGo(out, u8)
		return out
	})
	if err != nil {
		return nil, err
	}
	if got := sha256.Sum256(data); hex.EncodeToString(got[:]) != sum {
		return nil, errors.New("stored font file does not match its checksum")
	}
	return data, nil
}

// restoreDocumentFonts re-installs the fonts a loaded document brought as
// bytes in an earlier session (its wtdocfont.<id> properties), reading the
// files back from the private store. A document opened in a browser that
// never held them — another machine, cleared site data — keeps its
// fallback font for that text, and the log names the family: the
// formatting is intact, the file is simply not here.
func (e *Editor) restoreDocumentFonts() {
	var refs []docFontRef
	for key, value := range e.config {
		if !strings.HasPrefix(key, docFontCfgPrefix) {
			continue
		}
		ref, err := decodeDocFontRef(value)
		if err != nil {
			G.Logf(1, "wtext: ignoring document font property %q: %v\n", key, err)
			continue
		}
		refs = append(refs, ref)
	}
	if len(refs) == 0 {
		return
	}
	load := docFontLoad(e)
	go func() {
		have := readStoredFaces(refs)
		if fetched := fetchMissingFaces(refs, have); fetched > 0 {
			G.Logf(2, "wtext: %d document font file(s) came back from the app's server\n", fetched)
		}
		for _, ref := range refs {
			var faces []WebFontSource
			for _, f := range ref.Faces {
				data, ok := have[f.Sum]
				if !ok {
					G.Logf(1, "wtext: document font %q %s/%s is not available in this browser; that text keeps its fallback font\n",
						ref.Family, f.Style, f.Weight)
					continue
				}
				faces = append(faces, WebFontSource{Style: f.Style, Weight: f.Weight, Range: f.Range, Data: data})
			}
			if len(faces) == 0 {
				continue
			}
			if docFontLoad(e) != load {
				return // another document was loaded while these were read
			}
			family := ref.Family
			AddDocumentFontData(e, family, faces, func(err error) {
				if err != nil {
					G.Logf(1, "wtext: document font %q was not restored: %v\n", family, err)
				}
			})
		}
	}()
}

// readStoredFaces reads from the private store every face the references
// name, keyed by checksum. Faces it does not hold are simply absent.
func readStoredFaces(refs []docFontRef) map[string][]byte {
	have := map[string][]byte{}
	docFontStoreGate <- struct{}{}
	defer func() { <-docFontStoreGate }()
	dir, err := openDocFontDir(false)
	if err != nil {
		return have // nothing stored in this browser yet
	}
	var read []string
	for _, ref := range refs {
		for _, f := range ref.Faces {
			if _, ok := have[f.Sum]; ok {
				continue
			}
			data, err := readDocFontFile(dir, f.Sum)
			if err != nil {
				G.Logf(3, "wtext: document font file %s is not in this browser's store: %v\n", f.Sum, err)
				continue
			}
			have[f.Sum] = data
			read = append(read, f.Sum)
		}
	}
	// Reading does not change a file's modification time; the index is
	// what tells the pruner these were used today.
	if len(read) > 0 {
		touchDocFontIndex(dir, read)
	}
	return have
}
