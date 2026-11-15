package wtext

// The size of the browser-side store of document fonts, and who decides
// what leaves it.
//
// docfont_js.go keeps each font file a document brought in the browser's
// Origin Private File System, so a reload can restore it. That storage is
// not the fonts' alone: OPFS, IndexedDB and the rest share ONE quota per
// origin, so a store left to grow would eventually eat the space the app
// itself saves its documents in — and when a quota fills, the write that
// fails is whichever comes next, not necessarily a font's. Hence a cap of
// its own, set by the app, and a pruning policy the app can replace.
//
// This file is the portable half: the settings, the policy interface and
// its default, and the checking of whatever a policy answers. The js half
// lists the store, deletes what was decided and keeps the last-use index.

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/luisfurquim/wings/internal/jsguard"
)

// DefaultDocFontStoreBytes is the cap on the stored document fonts unless
// the app says otherwise (SetDocFontStoreLimit).
const DefaultDocFontStoreBytes = 256 << 20

// maxDocFontIndexLen bounds the last-use index file read back from the
// store, and maxDocFontStoreEntries how many entries of the store are
// looked at: both come from storage, which is input like any other.
const (
	maxDocFontIndexLen     = 1 << 20
	maxDocFontStoreEntries = 4096
)

// StoredDocFont is one font file in the browser-side store, as a pruning
// policy sees it.
type StoredDocFont struct {
	// Sum is the file's SHA-256, hex — its name in the store and what a
	// policy returns to have it deleted.
	Sum string
	// Size is the file's length in bytes.
	Size int64
	// LastUsed is when a document last installed the file from this store
	// or wrote it there. A file deleted here is not lost to the world: the
	// book it came from still carries it, and importing the book again
	// brings it back.
	LastUsed time.Time
	// InUse reports that a document loaded in this page is using the file
	// right now.
	InUse bool
}

// DocFontPruner decides which stored font files to delete when the store
// is over its cap. Prune receives every file in the store and the cap in
// bytes, and returns the checksums to delete; it is called after a
// document's fonts are written, only when the total exceeds maxBytes.
//
// The answer is taken as a request, not as a command: checksums that are
// not in files are ignored, nothing else in the store can be named, and a
// policy that panics deletes nothing. A policy that leaves the store over
// the cap is allowed to — it is logged, and it is the app's decision.
type DocFontPruner interface {
	Prune(files []StoredDocFont, maxBytes int64) (remove []string)
}

// OldestDocFontsFirst is the default policy: delete the least recently
// used files until the store fits, sparing the ones a loaded document is
// using. If what is in use alone exceeds the cap, the store stays over it
// until those documents are closed — taking a font away from the document
// on screen to honour a number would be the wrong trade.
type OldestDocFontsFirst struct{}

// Prune implements DocFontPruner.
func (OldestDocFontsFirst) Prune(files []StoredDocFont, maxBytes int64) []string {
	var total int64
	candidates := make([]StoredDocFont, 0, len(files))
	for _, f := range files {
		total += f.Size
		if !f.InUse {
			candidates = append(candidates, f)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if !candidates[i].LastUsed.Equal(candidates[j].LastUsed) {
			return candidates[i].LastUsed.Before(candidates[j].LastUsed)
		}
		return candidates[i].Sum < candidates[j].Sum // deterministic among equals
	})
	var remove []string
	for _, f := range candidates {
		if total <= maxBytes {
			break
		}
		remove = append(remove, f.Sum)
		total -= f.Size
	}
	return remove
}

// Store settings. Guarded by fontMu.
var (
	docFontStoreBytes int64         = DefaultDocFontStoreBytes
	docFontPruner     DocFontPruner = OldestDocFontsFirst{}
)

// SetDocFontStoreLimit sets the cap, in bytes, on the document fonts kept
// in the browser's private file system (DefaultDocFontStoreBytes unless
// set). The storage is shared with everything else the app keeps on its
// origin, so the right number is the app's to choose. 0 keeps nothing: a
// document's own fonts then last for the session and are gone after a
// reload until its book is imported again. A negative value is an error
// and changes nothing. Meant to be called once, at start-up.
func SetDocFontStoreLimit(bytes int64) error {
	if bytes < 0 {
		return fmt.Errorf("wtext: SetDocFontStoreLimit(%d): want 0 or more", bytes)
	}
	fontMu.Lock()
	docFontStoreBytes = bytes
	fontMu.Unlock()
	return nil
}

// DocFontStoreLimit returns the cap in force.
func DocFontStoreLimit() int64 {
	fontMu.Lock()
	defer fontMu.Unlock()
	return docFontStoreBytes
}

// SetDocFontPruner replaces the policy that chooses what to delete when
// the store is over its cap. nil restores the default,
// OldestDocFontsFirst. Meant to be called once, at start-up.
func SetDocFontPruner(p DocFontPruner) {
	if p == nil {
		p = OldestDocFontsFirst{}
	}
	fontMu.Lock()
	docFontPruner = p
	fontMu.Unlock()
}

// planDocFontPrune asks the policy what to delete and returns only what
// may be deleted: checksums actually present in files, each once. It
// returns nothing while the store fits. overAfter is how far over the cap
// the store remains once the returned files are gone (0 when it fits).
func planDocFontPrune(files []StoredDocFont) (remove []string, overAfter int64) {
	fontMu.Lock()
	limit, pruner := docFontStoreBytes, docFontPruner
	fontMu.Unlock()

	sizes := make(map[string]int64, len(files))
	var total int64
	for _, f := range files {
		sizes[f.Sum] = f.Size
		total += f.Size
	}
	if total <= limit {
		return nil, 0
	}
	// The policy is the app's code, called with a copy so it cannot reach
	// back into this function's view of the store — and guarded: a panic in
	// it would take the whole wasm app down over a housekeeping step.
	view := make([]StoredDocFont, len(files))
	copy(view, files)
	asked, err := jsguard.Value("document font pruner", func() []string { return pruner.Prune(view, limit) })
	if err != nil {
		G.Logf(1, "wtext: the document font pruner failed; nothing was deleted: %v\n", err)
		asked = nil
	}
	seen := map[string]bool{}
	for _, sum := range asked {
		size, known := sizes[sum]
		if !known || seen[sum] {
			continue
		}
		seen[sum] = true
		remove = append(remove, sum)
		total -= size
	}
	if total > limit {
		overAfter = total - limit
	}
	return remove, overAfter
}

// docFontsInUse returns the checksums of the files the loaded documents
// are using.
func docFontsInUse() map[string]bool {
	in := map[string]bool{}
	fontMu.Lock()
	defer fontMu.Unlock()
	for _, wf := range webFonts {
		if !wf.FromDocument {
			continue
		}
		for _, s := range wf.Sources {
			if s.sum != "" {
				in[s.sum] = true
			}
		}
	}
	return in
}

// ── the last-use index ──────────────────────────────────────────────────

// docFontIndex maps a stored file's checksum to when it was last used, in
// Unix seconds. It lives in the store as one small JSON file: reading a
// file does not change its modification time, so without it "oldest" could
// only mean "written longest ago", and the font of a book opened every day
// would be the first to go.
type docFontIndex map[string]int64

// decodeDocFontIndex parses the index. It is read back from storage and
// treated as input: bounded, and any key that is not a checksum is
// dropped. A broken index is an empty one — the files then fall back to
// their own modification time, which only costs accuracy.
func decodeDocFontIndex(data []byte) docFontIndex {
	idx := docFontIndex{}
	if len(data) == 0 || len(data) > maxDocFontIndexLen {
		return idx
	}
	var raw map[string]int64
	if err := json.Unmarshal(data, &raw); err != nil {
		return idx
	}
	for sum, at := range raw {
		if len(idx) >= maxDocFontStoreEntries {
			break
		}
		if sha256HexRE.MatchString(sum) && at > 0 {
			idx[sum] = at
		}
	}
	return idx
}

// encode renders the index (encoding/json sorts map keys: stable bytes).
func (idx docFontIndex) encode() []byte {
	b, err := json.Marshal(map[string]int64(idx))
	if err != nil {
		return []byte("{}")
	}
	return b
}
