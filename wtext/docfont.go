package wtext

// Fonts a DOCUMENT brings as bytes — the third door into the webfont
// registry, beside the two store doors (see fontstore.go).
//
// A book imported from somewhere else carries its own font files. The
// stores can only stand in for the ones their libre catalogs happen to
// have; a face bought, commissioned or simply never published there has no
// copy to ask for, and the book loses its typography on the way in. This
// door installs the file the document itself carries.
//
// What keeps that from being a way to launder a font out of one work and
// into another is OWNERSHIP: a font installed here belongs to the document
// that brought it.
//
//   - It leaves the registry, and the browser, when that editor loads
//     another document (dropDocumentFonts, from SetContent and Detach).
//   - It has no store URL, so nothing that travels BY REFERENCE can carry
//     it: a style library file skips it, and a document does not remember
//     it as a wtfont.* property.
//   - An export embeds it because the document's own rules still name the
//     family — the rule every font follows — and the bytes go back exactly
//     as they came, neither subset nor converted.
//
// So the file returns to the book it came out of and goes nowhere else.
//
// Security: the bytes are hostile input handed to the browser's font
// engine. This package never parses them — it checks a magic number and a
// size, and the browser's own sanitizer and sandbox do the rest, as they do
// for every webfont on every page. The realistic risk is resource
// exhaustion, hence the bounds below.
//
// This file is portable: validation, the persisted reference and the
// registry bookkeeping are plain Go (tested natively, fuzzed). The js half
// (docfont_js.go) hands the bytes to the FontFace API and keeps a copy in
// the browser's private file system so a reload can bring the font back.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Bounds of the document-font door.
const (
	// MaxDocFontFileLen bounds one font file a document brings. Tighter
	// than MaxFontFileLen: a store is on the allowlist, a book is not.
	MaxDocFontFileLen = 2 << 20
	// DefaultMaxDocFontFaces is how many font files one document may have
	// installed at a time, summed over its families, unless the app says
	// otherwise (SetMaxDocFontFaces). It leaves room for a book whose
	// fonts came from a store: stores split each face into per-script
	// subset files (seven or so for a Latin family), and all of them are
	// needed for full coverage.
	DefaultMaxDocFontFaces = 64
	// MaxDocFontFacesCeiling is the most SetMaxDocFontFaces accepts. A
	// bound an app can raise without limit is not a bound.
	MaxDocFontFacesCeiling = 1024

	maxUnicodeRangeLen = 512
)

// docFontCfgPrefix namespaces the document properties that remember a
// font installed from the document's own bytes: one wtdocfont.<id> per
// family, holding a reference (docFontRef) — the descriptors of each face
// and the SHA-256 of its file. Never the bytes: a document is a string
// rebuilt on every keystroke, and megabytes of base64 in it would be paid
// on each one.
const docFontCfgPrefix = "wtdocfont."

var (
	// ErrDocFont reports a document font that cannot be installed: no
	// usable face, a family that is not a name, or the per-document bound.
	ErrDocFont = errors.New("wtext: document font refused")
	// ErrFontHeldByDocument reports a store font that was not installed
	// because the loaded document provides that family from its own file.
	// The document's file stands for as long as the document is loaded.
	ErrFontHeldByDocument = errors.New("wtext: the document provides this font from its own file")
)

// maxDocFontFaces is the per-document bound in force. Guarded by fontMu.
var maxDocFontFaces = DefaultMaxDocFontFaces

// MaxDocFontFaces returns how many font files one document may have
// installed at a time, summed over its families.
func MaxDocFontFaces() int {
	fontMu.Lock()
	defer fontMu.Unlock()
	return maxDocFontFaces
}

// SetMaxDocFontFaces changes how many font files one document may bring
// (DefaultMaxDocFontFaces unless set). It is the app's call: an editor for
// richly typeset books may raise it, one that wants documents light may
// lower it, and 0 closes the document-font door altogether while leaving
// the stores open. Each file is still bounded by MaxDocFontFileLen, so the
// memory a document's fonts can take is n times that.
//
// It is meant to be called once, at start-up; fonts already installed are
// not removed by lowering it. n outside [0, MaxDocFontFacesCeiling] is an
// error and changes nothing.
func SetMaxDocFontFaces(n int) error {
	if n < 0 || n > MaxDocFontFacesCeiling {
		return fmt.Errorf("wtext: SetMaxDocFontFaces(%d): want 0 to %d", n, MaxDocFontFacesCeiling)
	}
	fontMu.Lock()
	maxDocFontFaces = n
	fontMu.Unlock()
	return nil
}

// SniffFontFormat recognizes a font file by its magic number and returns
// the format name the rest of the pipeline uses ("woff2", "woff", "ttf",
// "otf"). The check is on the bytes, never on a file name or a declared
// media type — both are whatever the document's author typed.
//
// Collections ("ttcf") are refused: FontFace takes a single face. So is
// anything else, which notably includes the obfuscated font files many
// commercial EPUBs ship — their first bytes are scrambled on purpose.
func SniffFontFormat(data []byte) (format string, ok bool) {
	if len(data) < 4 {
		return "", false
	}
	switch string(data[:4]) {
	case "wOF2":
		return "woff2", true
	case "wOFF":
		return "woff", true
	case "OTTO":
		return "otf", true
	case "\x00\x01\x00\x00", "true":
		return "ttf", true
	}
	return "", false
}

var (
	fontStyleRE  = regexp.MustCompile(`^(normal|italic|oblique( -?[0-9]{1,3}(\.[0-9]{1,3})?deg){0,2})$`)
	fontWeightRE = regexp.MustCompile(`^(normal|bold|[0-9]{1,4}( [0-9]{1,4})?)$`)
	uniRangeRE   = regexp.MustCompile(`^[Uu]\+[0-9A-Fa-f?]{1,6}(-[0-9A-Fa-f]{1,6})?( ?, ?[Uu]\+[0-9A-Fa-f?]{1,6}(-[0-9A-Fa-f]{1,6})?)*$`)
	sha256HexRE  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// cleanFontDescriptors normalizes the three @font-face descriptors a
// document supplies. They are hostile strings that end up in two places a
// stray character would matter — the FontFace constructor and the
// @font-face rule of an exported book — so each is matched against the
// shape it must have and replaced by its default when it does not. A face
// with a mangled descriptor is still a face; refusing it would cost the
// book a font over a typo.
func cleanFontDescriptors(style, weight, urange string) (string, string, string) {
	style = strings.ToLower(strings.Join(strings.Fields(style), " "))
	if !fontStyleRE.MatchString(style) {
		style = "normal"
	}
	weight = strings.ToLower(strings.Join(strings.Fields(weight), " "))
	if !fontWeightRE.MatchString(weight) {
		weight = "400"
	}
	urange = strings.Join(strings.Fields(urange), " ")
	if len(urange) > maxUnicodeRangeLen || !uniRangeRE.MatchString(urange) {
		urange = ""
	}
	return style, weight, urange
}

// checkDocumentFont validates what a document offers as one family and
// returns the faces worth installing, each with its format sniffed, its
// descriptors normalized and its checksum computed. Faces that fail are
// dropped one by one; the family is refused only when none is left.
func checkDocumentFont(family string, faces []WebFontSource) (string, []WebFontSource, error) {
	return checkFontFaces(ErrDocFont, family, faces, MaxDocFontFaces(), MaxDocFontFileLen)
}

// checkFontFaces is the vetting both byte doors share (a document's own
// files, the app's): at most limit faces, each at most maxLen bytes. Its
// errors wrap kind, the door's own sentinel.
func checkFontFaces(kind error, family string, faces []WebFontSource, limit, maxLen int) (string, []WebFontSource, error) {
	family, err := cleanFamilyName(family)
	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", kind, err)
	}
	var out []WebFontSource
	seen := map[string]bool{}
	for _, f := range faces {
		if len(out) >= limit {
			break
		}
		if len(f.Data) == 0 || len(f.Data) > maxLen {
			continue
		}
		format, ok := SniffFontFormat(f.Data)
		if !ok {
			continue
		}
		style, weight, urange := cleanFontDescriptors(f.Style, f.Weight, f.Range)
		key := style + "/" + weight + "/" + urange
		if seen[key] {
			continue // one file per (style, weight, range), first wins
		}
		seen[key] = true
		sum := sha256.Sum256(f.Data)
		out = append(out, WebFontSource{
			Style: style, Weight: weight, Range: urange, Format: format,
			Data: f.Data, sum: hex.EncodeToString(sum[:]),
		})
	}
	if len(out) == 0 {
		return "", nil, fmt.Errorf("%w: %q has no usable font file", kind, family)
	}
	return family, out, nil
}

// ── the persisted reference ─────────────────────────────────────────────

// docFontRef is what a document remembers about a font installed from its
// own bytes. The checksum is the address of the file in the browser's
// private store and the proof, when it is read back, that it is the same
// file.
type docFontRef struct {
	Family string           `json:"family"`
	Faces  []docFontFaceRef `json:"faces"`
}

type docFontFaceRef struct {
	Style  string `json:"style"`
	Weight string `json:"weight"`
	Range  string `json:"range,omitempty"`
	Format string `json:"format"`
	Sum    string `json:"sha256"`
}

// encodeDocFontRef renders the reference. A struct through encoding/json,
// so the bytes are stable: the property is part of Content(), and a value
// that changed order between calls would read as a document that changed.
func encodeDocFontRef(family string, srcs []WebFontSource) (string, error) {
	ref := docFontRef{Family: family}
	for _, s := range srcs {
		ref.Faces = append(ref.Faces, docFontFaceRef{
			Style: s.Style, Weight: s.Weight, Range: s.Range, Format: s.Format, Sum: s.sum,
		})
	}
	b, err := json.Marshal(ref)
	if err != nil {
		return "", err
	}
	if len(b) > MaxConfigValueLen {
		return "", fmt.Errorf("%w: reference to %q is %d bytes (max %d)", ErrDocFont, family, len(b), MaxConfigValueLen)
	}
	return string(b), nil
}

// decodeDocFontRef parses a reference out of a document property. Hostile
// input — the document may come from anywhere: bounded, every field
// re-validated, and a face whose checksum or format is not well-formed is
// dropped rather than trusted.
func decodeDocFontRef(value string) (docFontRef, error) {
	var ref docFontRef
	if len(value) > MaxConfigValueLen {
		return ref, fmt.Errorf("%w: reference too long", ErrDocFont)
	}
	if err := json.Unmarshal([]byte(value), &ref); err != nil {
		return docFontRef{}, fmt.Errorf("%w: %v", ErrDocFont, err)
	}
	family, err := cleanFamilyName(ref.Family)
	if err != nil {
		return docFontRef{}, fmt.Errorf("%w: %w", ErrDocFont, err)
	}
	ref.Family = family
	limit := MaxDocFontFaces()
	faces := ref.Faces[:0]
	for _, f := range ref.Faces {
		if len(faces) >= limit {
			break
		}
		if !sha256HexRE.MatchString(f.Sum) {
			continue
		}
		switch f.Format {
		case "woff2", "woff", "ttf", "otf":
		default:
			continue
		}
		f.Style, f.Weight, f.Range = cleanFontDescriptors(f.Style, f.Weight, f.Range)
		faces = append(faces, f)
	}
	if len(faces) == 0 {
		return docFontRef{}, fmt.Errorf("%w: reference to %q names no usable face", ErrDocFont, family)
	}
	ref.Faces = faces
	return ref, nil
}

// DocumentFontProperty reports whether a document property is the
// reference to a font the document brought as bytes, and names its family.
// It is how code that only sees a persisted document — an exporter going
// through Content() — learns which fonts the document expects to have,
// whether or not they are installed right now.
func DocumentFontProperty(key, value string) (family string, ok bool) {
	if !strings.HasPrefix(key, docFontCfgPrefix) {
		return "", false
	}
	ref, err := decodeDocFontRef(value)
	if err != nil {
		return "", false
	}
	return ref.Family, true
}

// ── registry bookkeeping ────────────────────────────────────────────────

// Hooks into the js half; nil under the native toolchain, where a document
// font is registered (so an export still finds its bytes) but nothing is
// handed to a browser or written to its store.
var (
	// installDocFontFaces hands the faces to the browser's font engine
	// and reports the ones it accepted, WITHOUT making them available to
	// the page yet: activate does that, and the caller runs it only once
	// the font is in the registry. Asynchronous; done runs exactly once.
	installDocFontFaces func(owner any, id, family string, srcs []WebFontSource,
		done func(loaded []WebFontSource, activate func(), err error))
	// releaseDocFontFaces takes a document font's faces back out of the
	// browser.
	releaseDocFontFaces func(owner any, ids []string)
	// storeDocFontFiles keeps the files where a reload can find them.
	storeDocFontFiles func(srcs []WebFontSource)
)

// docFontLoads counts content loads per editor, so an asynchronous install
// that finishes after its document is gone can tell and step aside.
// Guarded by fontMu; an editor's entry is removed when it detaches.
var docFontLoads = map[any]uint64{}

// docFontLoad returns the editor's current load count.
func docFontLoad(owner any) uint64 {
	fontMu.Lock()
	defer fontMu.Unlock()
	return docFontLoads[owner]
}

// dropDocumentFonts removes the fonts owner's document brought as bytes —
// from the registry and, through the js hook, from the browser. A content
// load calls it: the fonts belong to the document leaving, and letting
// them outlive it is exactly how a font would wander from one work into
// another. forget also drops the editor's own bookkeeping (Detach).
func dropDocumentFonts(owner any, forget bool) {
	if owner == nil {
		return
	}
	fontMu.Lock()
	if forget {
		delete(docFontLoads, owner)
	} else {
		docFontLoads[owner]++
	}
	var ids []string
	kept := webFonts[:0]
	for _, wf := range webFonts {
		if wf.FromDocument && wf.owner == owner {
			ids = append(ids, wf.ID)
			if wf.displaced != nil {
				// The store copy this font stood in front of comes back:
				// it was the app's (or the user's) before the document
				// arrived and is theirs again now that it left.
				kept = append(kept, *wf.displaced)
			}
			continue
		}
		kept = append(kept, wf)
	}
	clear(webFonts[len(kept):]) // let the dropped fonts' bytes go
	webFonts = kept
	fontMu.Unlock()
	if len(ids) == 0 {
		return
	}
	if releaseDocFontFaces != nil {
		releaseDocFontFaces(owner, ids)
	}
	notifyWebFonts()
}

// heldFontErr says why a store copy of the family with this id may not be
// installed now: the app provides it (ErrFontHeldByApp), or a loaded
// document provides it from its own file (ErrFontHeldByDocument). nil
// when the slot is free or holds a store copy.
func heldFontErr(id, family string) error {
	wf, ok := webFontByID(id)
	switch {
	case !ok:
		return nil
	case wf.FromApp:
		return fmt.Errorf("%w: %q", ErrFontHeldByApp, family)
	case wf.FromDocument:
		return fmt.Errorf("%w: %q", ErrFontHeldByDocument, family)
	}
	return nil
}

// registerDocumentFont puts a document font in the registry. The
// document's file wins over a store copy of the same family: whoever built
// the book chose to carry those bytes — so that it reads the same with no
// network, if nothing else — and that choice is honoured. A store copy
// already installed is not thrown away, though: it is set aside
// (displaced) and comes back when the document leaves, since it was the
// app's or the user's before this document arrived.
//
// What only the registry can see is enforced here: one document's fonts
// stay within MaxDocFontFaces() in total, and a family another editor's
// document holds is not taken from it, nor one the app installed itself
// (ErrFontHeldByApp). Re-registering a family the same document already
// brought replaces it.
func registerDocumentFont(owner any, family string, srcs []WebFontSource) error {
	id := fontSlug(family)
	fontMu.Lock()
	faces := len(srcs)
	at := -1
	var displaced *WebFont
	for i, wf := range webFonts {
		switch {
		case wf.ID == id && wf.FromApp:
			// The app installed this family itself, and the app's choice
			// is explicit where a document's is not (appfont.go).
			fontMu.Unlock()
			return fmt.Errorf("%w: %q", ErrFontHeldByApp, family)
		case wf.ID == id && wf.FromDocument && wf.owner != owner:
			// Another editor on the page holds this family from ITS
			// document; the registry has one slot per family.
			fontMu.Unlock()
			return fmt.Errorf("%w: %q is held by another editor's document", ErrDocFont, family)
		case wf.ID == id && wf.FromDocument:
			at, displaced = i, wf.displaced
		case wf.ID == id:
			store := wf
			at, displaced = i, &store
		case wf.FromDocument && wf.owner == owner:
			faces += len(wf.Sources)
		}
	}
	if faces > maxDocFontFaces {
		limit := maxDocFontFaces
		fontMu.Unlock()
		return fmt.Errorf("%w: the document may hold %d font files", ErrDocFont, limit)
	}
	if at < 0 && len(webFonts) >= maxWebFonts {
		fontMu.Unlock()
		return fmt.Errorf("wtext: webfont registry full (%d)", maxWebFonts)
	}
	delete(embeddedFamilies, id)
	f := WebFont{
		ID:           id,
		Label:        family,
		Family:       `"` + family + `"`,
		Sources:      srcs,
		Embedded:     true,
		FromDocument: true,
		owner:        owner,
		displaced:    displaced,
	}
	if at >= 0 {
		webFonts[at] = f
	} else {
		webFonts = append(webFonts, f)
	}
	fontMu.Unlock()
	notifyWebFonts()
	return nil
}

// AddDocumentFontData installs a font from the bytes a DOCUMENT carries —
// an imported book's own font files — and ties it to that document: it is
// gone when core loads other content, it is not offered to style
// libraries, and an export of the document embeds the files back
// unchanged. faces carry Data and the @font-face descriptors (Style,
// Weight, Range); Format is sniffed from the bytes and URL is ignored.
//
// The document's own files take precedence over a store copy of the same
// family, installed or remembered: carrying the bytes was the choice of
// whoever made the book, and it is what lets the book read the same with
// no network. A store copy that was already installed is set aside and
// returns when the document leaves; one that arrives later is refused
// (ErrFontHeldByDocument) for as long as the document is loaded.
//
// Each file is checked by magic number and size (MaxDocFontFileLen), a
// document holds at most MaxDocFontFaces() of them, and the browser has the
// last word: a file its font sanitizer rejects is not installed and will
// not be embedded by an export. done receives nil when at least one face
// was installed. Asynchronous in the browser; under the native toolchain
// the font is registered synchronously and nothing else happens.
func AddDocumentFontData(core EditorCore, family string, faces []WebFontSource, done func(err error)) {
	finish := func(err error) {
		if done != nil {
			done(err)
		}
	}
	fontMu.Lock()
	disabled := webFontsDisabled
	fontMu.Unlock()
	if disabled {
		finish(ErrWebFontsDisabled)
		return
	}
	family, srcs, err := checkDocumentFont(family, faces)
	if err != nil {
		finish(err)
		return
	}
	id := fontSlug(family)
	var owner any = core
	load := docFontLoad(owner)
	commit := func(loaded []WebFontSource) error {
		if docFontLoad(owner) != load {
			// The document that asked is no longer the one loaded.
			return fmt.Errorf("%w: %q arrived after its document was replaced", ErrDocFont, family)
		}
		if err := registerDocumentFont(owner, family, loaded); err != nil {
			return err
		}
		rememberDocumentFont(core, family, loaded)
		if storeDocFontFiles != nil {
			storeDocFontFiles(loaded)
		}
		return nil
	}
	if installDocFontFaces == nil {
		finish(commit(srcs))
		return
	}
	installDocFontFaces(owner, id, family, srcs, func(loaded []WebFontSource, activate func(), err error) {
		if err == nil {
			err = commit(loaded)
		}
		if err != nil {
			finish(err) // never activated: the faces just go away
			return
		}
		activate()
		finish(nil)
	})
}

// rememberDocumentFont persists the reference in the document. Failure is
// logged, not fatal: the font works for this session and simply does not
// come back after a reload.
func rememberDocumentFont(core EditorCore, family string, srcs []WebFontSource) {
	if core == nil {
		return
	}
	ref, err := encodeDocFontRef(family, srcs)
	if err == nil {
		err = core.SetConfig(docFontCfgPrefix+fontSlug(family), ref)
	}
	if err != nil {
		G.Logf(1, "wtext: document font %q will not survive a reload: %v\n", family, err)
	}
}
