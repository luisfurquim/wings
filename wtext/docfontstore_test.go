package wtext

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func sumOf(c string) string { return strings.Repeat(c, 64) }

func resetDocFontStore(t *testing.T) {
	t.Helper()
	resetDocFontState(t)
	t.Cleanup(func() {
		fontMu.Lock()
		docFontStoreBytes = DefaultDocFontStoreBytes
		docFontPruner = OldestDocFontsFirst{}
		fontMu.Unlock()
	})
}

type prunerFunc func(files []StoredDocFont, maxBytes int64) []string

func (f prunerFunc) Prune(files []StoredDocFont, maxBytes int64) []string { return f(files, maxBytes) }

// TestOldestDocFontsFirst: the default policy frees just enough, oldest
// first, and never takes a font from a document that is on screen.
func TestOldestDocFontsFirst(t *testing.T) {
	day := func(n int) time.Time { return time.Unix(int64(n)*86400, 0) }
	files := []StoredDocFont{
		{Sum: sumOf("c"), Size: 100, LastUsed: day(3)},
		{Sum: sumOf("a"), Size: 100, LastUsed: day(1), InUse: true}, // oldest, but in use
		{Sum: sumOf("b"), Size: 100, LastUsed: day(2)},
		{Sum: sumOf("d"), Size: 100, LastUsed: day(4)},
	}
	got := OldestDocFontsFirst{}.Prune(files, 250)
	want := []string{sumOf("b"), sumOf("c")} // 400 → 200: two files, the two oldest not in use
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Prune = %v, want %v", got, want)
	}
	if got := (OldestDocFontsFirst{}).Prune(files, 400); len(got) != 0 {
		t.Errorf("a store that fits was pruned: %v", got)
	}
	// What is in use alone exceeds the cap: everything else goes, it stays.
	got = OldestDocFontsFirst{}.Prune(files, 50)
	if len(got) != 3 || got[0] == sumOf("a") || got[1] == sumOf("a") || got[2] == sumOf("a") {
		t.Errorf("Prune under an impossible cap = %v, want the three files not in use", got)
	}
}

// TestPlanDocFontPruneChecksThePolicy: the policy is the app's code and its
// answer is a request. Only files that exist can be deleted, each once; a
// policy that panics deletes nothing; one that keeps the store over the cap
// is reported, not overruled.
func TestPlanDocFontPruneChecksThePolicy(t *testing.T) {
	resetDocFontStore(t)
	files := []StoredDocFont{
		{Sum: sumOf("a"), Size: 100, LastUsed: time.Unix(1, 0)},
		{Sum: sumOf("b"), Size: 100, LastUsed: time.Unix(2, 0)},
		{Sum: sumOf("c"), Size: 100, LastUsed: time.Unix(3, 0)},
	}
	if err := SetDocFontStoreLimit(150); err != nil {
		t.Fatal(err)
	}

	// Default policy.
	remove, over := planDocFontPrune(files)
	if !reflect.DeepEqual(remove, []string{sumOf("a"), sumOf("b")}) || over != 0 {
		t.Errorf("default: remove %v over %d", remove, over)
	}

	// A store that fits never reaches the policy.
	called := false
	SetDocFontPruner(prunerFunc(func([]StoredDocFont, int64) []string { called = true; return nil }))
	if err := SetDocFontStoreLimit(300); err != nil {
		t.Fatal(err)
	}
	if remove, over := planDocFontPrune(files); len(remove) != 0 || over != 0 || called {
		t.Errorf("under the cap: remove %v over %d policy called=%v", remove, over, called)
	}
	if err := SetDocFontStoreLimit(150); err != nil {
		t.Fatal(err)
	}

	// A policy that names things it should not.
	var sawLimit int64
	SetDocFontPruner(prunerFunc(func(fs []StoredDocFont, max int64) []string {
		sawLimit = max
		fs[0].Sum = "tampered" // its copy, not ours
		return []string{sumOf("c"), "index.json", "../../etc/passwd", sumOf("z"), sumOf("c"), ""}
	}))
	remove, over = planDocFontPrune(files)
	if !reflect.DeepEqual(remove, []string{sumOf("c")}) {
		t.Errorf("hostile policy: remove = %v, want only the one real file, once", remove)
	}
	if over != 50 || sawLimit != 150 {
		t.Errorf("over = %d (want 50: 200 left against 150), limit seen = %d", over, sawLimit)
	}
	if files[0].Sum != sumOf("a") {
		t.Error("the policy changed the caller's view of the store")
	}

	// A policy that panics.
	SetDocFontPruner(prunerFunc(func([]StoredDocFont, int64) []string { panic("policy bug") }))
	remove, over = planDocFontPrune(files)
	if len(remove) != 0 || over != 150 {
		t.Errorf("panicking policy: remove %v over %d, want nothing deleted", remove, over)
	}

	// nil puts the default back.
	SetDocFontPruner(nil)
	if remove, _ := planDocFontPrune(files); len(remove) != 2 {
		t.Errorf("SetDocFontPruner(nil) did not restore the default: %v", remove)
	}
	if err := SetDocFontStoreLimit(-1); err == nil || DocFontStoreLimit() != 150 {
		t.Errorf("a negative cap was accepted (err=%v, limit=%d)", err, DocFontStoreLimit())
	}
}

// TestDocFontsInUse: what the loaded documents use is what a policy is
// told to spare — document fonts only, never a store font's files.
func TestDocFontsInUse(t *testing.T) {
	resetDocFontStore(t)
	if err := registerWebFont(WebFont{ID: "inter", Label: "Inter", Family: `"Inter"`, StoreURL: "https://fonts.bunny.net/css?family=Inter",
		Sources: []WebFontSource{{Data: []byte("store")}}}); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{}
	if err := addDocFont(t, core, "Cardinal", WebFontSource{Data: fontBytes("wOF2", 8)}); err != nil {
		t.Fatal(err)
	}
	wf, _ := webFontByID("cardinal")
	in := docFontsInUse()
	if len(in) != 1 || !in[wf.Sources[0].sum] {
		t.Errorf("in use = %v, want exactly the document font's file", in)
	}
	dropDocumentFonts(core, false)
	if in := docFontsInUse(); len(in) != 0 {
		t.Errorf("a font whose document left is still reported in use: %v", in)
	}
}

func TestDocFontIndex(t *testing.T) {
	idx := docFontIndex{sumOf("b"): 20, sumOf("a"): 10}
	enc := idx.encode()
	if string(enc) != `{"`+sumOf("a")+`":10,"`+sumOf("b")+`":20}` {
		t.Errorf("index is not stable, sorted JSON: %s", enc)
	}
	if got := decodeDocFontIndex(enc); !reflect.DeepEqual(got, idx) {
		t.Errorf("round trip = %v", got)
	}
	for _, bad := range []string{``, `not json`, `[]`, `{"index.json":5}`, `{"../x":5}`, `{"` + sumOf("a") + `":-3}`,
		strings.Repeat(" ", maxDocFontIndexLen+1)} {
		if got := decodeDocFontIndex([]byte(bad)); len(got) != 0 {
			t.Errorf("decodeDocFontIndex(%.30q) = %v, want empty", bad, got)
		}
	}
}

// TestStoreLimitZeroStillInstalls: a cap of 0 means "keep nothing between
// sessions", not "refuse the font". (Honouring the 0 is the js half's job;
// what is checked here is that the setting does not leak into installing.)
func TestStoreLimitZeroStillInstalls(t *testing.T) {
	resetDocFontStore(t)
	if err := SetDocFontStoreLimit(0); err != nil {
		t.Fatal(err)
	}
	if err := addDocFont(t, &fakeCore{}, "Cardinal", WebFontSource{Data: fontBytes("wOF2", 8)}); err != nil {
		t.Fatalf("with the store closed the font itself was refused: %v", err)
	}
	if _, ok := webFontByID("cardinal"); !ok {
		t.Error("font not installed for the session")
	}
}

// FuzzDecodeDocFontIndex: the index is read back from storage. Decoding
// must not panic and must hand back nothing but checksums.
func FuzzDecodeDocFontIndex(f *testing.F) {
	f.Add([]byte(`{"` + sumOf("a") + `":1700000000}`))
	f.Add([]byte(`{"x":1}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		idx := decodeDocFontIndex(data)
		for sum, at := range idx {
			if !sha256HexRE.MatchString(sum) || at <= 0 {
				t.Fatalf("accepted entry %q: %d", sum, at)
			}
		}
		if !reflect.DeepEqual(decodeDocFontIndex(idx.encode()), idx) {
			t.Fatal("not a fixed point")
		}
	})
}
