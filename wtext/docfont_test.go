package wtext

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// fontBytes fakes a font file: the magic number is all this package ever
// looks at (the browser parses the rest), so a header and some padding is
// a faithful stand-in natively.
func fontBytes(magic string, n int) []byte {
	return append([]byte(magic), bytes.Repeat([]byte{0xAB}, n)...)
}

// resetDocFontState isolates a test from the registry and from the js
// half: under GOOS=js the hooks are wired to the browser by init, and these
// tests are about the portable logic, so they run with the hooks unset (or
// with the fakes a test installs) on both targets.
func resetDocFontState(t *testing.T) {
	t.Helper()
	resetFontState(t)
	install, release, store := installDocFontFaces, releaseDocFontFaces, storeDocFontFiles
	installDocFontFaces, releaseDocFontFaces, storeDocFontFiles = nil, nil, nil
	t.Cleanup(func() {
		fontMu.Lock()
		clear(docFontLoads)
		maxDocFontFaces = DefaultMaxDocFontFaces
		fontMu.Unlock()
		installDocFontFaces, releaseDocFontFaces, storeDocFontFiles = install, release, store
	})
}

func addDocFont(t *testing.T, core EditorCore, family string, faces ...WebFontSource) error {
	t.Helper()
	var got error
	called := false
	AddDocumentFontData(core, family, faces, func(err error) { got, called = err, true })
	if !called {
		t.Fatal("done was not called (the native path is synchronous)")
	}
	return got
}

func TestSniffFontFormat(t *testing.T) {
	cases := map[string]string{
		"wOF2rest":             "woff2",
		"wOFFrest":             "woff",
		"OTTOrest":             "otf",
		"\x00\x01\x00\x00rest": "ttf",
		"truerest":             "ttf",
	}
	for in, want := range cases {
		if got, ok := SniffFontFormat([]byte(in)); !ok || got != want {
			t.Errorf("SniffFontFormat(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "wOF", "ttcfrest", "<svg", "PK\x03\x04", "\x00\x01\x00"} {
		if got, ok := SniffFontFormat([]byte(in)); ok {
			t.Errorf("SniffFontFormat(%q) accepted as %q", in, got)
		}
	}
}

// TestCheckDocumentFontFilters: each face stands or falls alone, and what
// stands comes out with a sniffed format and descriptors that cannot carry
// anything but a descriptor.
func TestCheckDocumentFontFilters(t *testing.T) {
	family, srcs, err := checkDocumentFont(` "Cardinal" `, []WebFontSource{
		{Style: "normal", Weight: "400", Format: "lies", Data: fontBytes("\x00\x01\x00\x00", 64)},
		{Style: "italic", Weight: "400", Data: fontBytes("wOF2", MaxDocFontFileLen)}, // one byte... four bytes over
		{Style: "italic", Weight: "700", Data: []byte("not a font at all")},          // no magic
		{Style: "normal", Weight: "400", Data: fontBytes("OTTO", 8)},                 // duplicate (style, weight)
		{Style: `italic; } body { display: none`, Weight: "bolder", Range: "U+0000-00FF); x(", // hostile descriptors
			Data: fontBytes("wOFF", 32)},
		{Style: "ITALIC", Weight: " 100  900 ", Range: "U+0000-00FF, U+0131", Data: fontBytes("wOF2", 16)},
		{Data: nil},
	})
	if err != nil {
		t.Fatal(err)
	}
	if family != "Cardinal" {
		t.Errorf("family = %q", family)
	}
	type face struct{ style, weight, urange, format string }
	want := []face{
		{"normal", "400", "", "ttf"},
		// The hostile one: both descriptors fell back to their defaults, which
		// collides with the first face — so it is dropped as a duplicate.
		{"italic", "100 900", "U+0000-00FF, U+0131", "woff2"},
	}
	if len(srcs) != len(want) {
		t.Fatalf("kept %d faces, want %d: %+v", len(srcs), len(want), srcs)
	}
	for i, w := range want {
		g := face{srcs[i].Style, srcs[i].Weight, srcs[i].Range, srcs[i].Format}
		if g != w {
			t.Errorf("face %d = %+v, want %+v", i, g, w)
		}
		if len(srcs[i].sum) != 64 {
			t.Errorf("face %d has no checksum", i)
		}
	}
}

func TestCleanFontDescriptorsRejectsInjection(t *testing.T) {
	for _, in := range []string{
		`normal; src: url(https://evil.example/x)`, `italic}`, `oblique 10deg 20deg 30deg`, "normal\n}", `"italic"`,
	} {
		if s, _, _ := cleanFontDescriptors(in, "", ""); s != "normal" {
			t.Errorf("style %q survived as %q", in, s)
		}
	}
	for _, in := range []string{`400; x`, `12345`, `1 2 3`, `bold}`} {
		if _, w, _ := cleanFontDescriptors("", in, ""); w != "400" {
			t.Errorf("weight %q survived as %q", in, w)
		}
	}
	for _, in := range []string{`U+0-10FFFF; }`, `url(x)`, `U+00??, x`, strings.Repeat("U+0041, ", 200) + "U+0042"} {
		if _, _, r := cleanFontDescriptors("", "", in); r != "" {
			t.Errorf("range %q survived as %q", in, r)
		}
	}
	if s, w, r := cleanFontDescriptors("oblique 14deg", "bold", "u+4??"); s != "oblique 14deg" || w != "bold" || r != "u+4??" {
		t.Errorf("legitimate descriptors were altered: %q %q %q", s, w, r)
	}
}

func TestCheckDocumentFontRefusesWhenNothingIsLeft(t *testing.T) {
	_, _, err := checkDocumentFont("Cardinal", []WebFontSource{{Data: []byte("garbage")}})
	if !errors.Is(err, ErrDocFont) {
		t.Errorf("err = %v, want ErrDocFont", err)
	}
	_, _, err = checkDocumentFont(`x"; } body{`, []WebFontSource{{Data: fontBytes("wOF2", 8)}})
	if !errors.Is(err, ErrDocFont) || !errors.Is(err, ErrFontFamily) {
		t.Errorf("hostile family: err = %v, want ErrDocFont wrapping ErrFontFamily", err)
	}
}

// TestDocumentFontBelongsToItsDocument is the ownership rule end to end,
// natively: the font registers without a store URL, the document remembers
// a reference (never bytes), a style library does not carry it, and it is
// gone when that editor loads something else — while a store font and
// another editor's document font stay.
func TestDocumentFontBelongsToItsDocument(t *testing.T) {
	resetDocFontState(t)
	store := WebFont{ID: "inter", Label: "Inter", Family: `"Inter"`, StoreURL: "https://fonts.googleapis.com/css2?family=Inter"}
	if err := registerWebFont(store); err != nil {
		t.Fatal(err)
	}
	a, b := &fakeCore{}, &fakeCore{}
	data := fontBytes("\x00\x01\x00\x00", 100)
	if err := addDocFont(t, a, "Cardinal", WebFontSource{Style: "normal", Weight: "400", Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := addDocFont(t, b, "Uncial", WebFontSource{Data: fontBytes("wOF2", 10)}); err != nil {
		t.Fatal(err)
	}

	wf, ok := webFontByID("cardinal")
	if !ok || !wf.FromDocument || !wf.Embedded || wf.StoreURL != "" {
		t.Fatalf("registered font = %+v, ok=%v; want a FromDocument font with no store URL", wf, ok)
	}
	if len(wf.Sources) != 1 || !bytes.Equal(wf.Sources[0].Data, data) || wf.Sources[0].Format != "ttf" {
		t.Errorf("the registry does not hold the document's bytes unchanged: %+v", wf.Sources)
	}

	// The document remembers a reference, and it is small.
	ref := a.Config(docFontCfgPrefix + "cardinal")
	if fam, ok := DocumentFontProperty(docFontCfgPrefix+"cardinal", ref); !ok || fam != "Cardinal" {
		t.Errorf("reference %q does not name the family (got %q, %v)", ref, fam, ok)
	}
	if len(ref) > 300 || strings.Contains(ref, "\xab") {
		t.Errorf("the reference should be a short descriptor, got %d bytes: %q", len(ref), ref)
	}
	// ...and NOT as a store font.
	if got := a.Config(webFontCfgPrefix + "cardinal"); got != "" {
		t.Errorf("document font persisted as a store reference: %q", got)
	}

	// A style that names it exports no font reference: nothing that
	// travels by reference can carry a font that has no store.
	if err := a.DefineClass("titulo", `font-family: "Cardinal"; font-size: 2em`); err != nil {
		t.Fatal(err)
	}
	if lib := CollectStyleLib(a); len(lib.Fonts) != 0 {
		t.Errorf("style library carries the document's font: %+v", lib.Fonts)
	}

	// Editor a loads another document.
	dropDocumentFonts(a, false)
	if _, ok := webFontByID("cardinal"); ok {
		t.Error("the document's font outlived its document")
	}
	if _, ok := webFontByID("uncial"); !ok {
		t.Error("another editor's document font was dropped")
	}
	if _, ok := webFontByID("inter"); !ok {
		t.Error("a store font was dropped")
	}
}

// TestDocumentBytesWinOverTheStore: whoever built the book chose to carry
// the bytes, and that choice is honoured over a store copy of the same
// family — one the document remembers by URL, one already installed, one
// that arrives later. The installed copy is set aside, not destroyed: it
// was the app's before the document came and is back when it leaves.
func TestDocumentBytesWinOverTheStore(t *testing.T) {
	resetDocFontState(t)
	face := WebFontSource{Data: fontBytes("wOF2", 10)}

	// The document itself remembers a store URL for the family (a book
	// this editor exported carries both the reference and the files).
	remembers := &fakeCore{}
	if err := remembers.SetConfig(webFontCfgPrefix+"lobster", "https://fonts.googleapis.com/css2?family=Lobster"); err != nil {
		t.Fatal(err)
	}
	if err := addDocFont(t, remembers, "Lobster", face); err != nil {
		t.Fatalf("remembered store URL: the book's own file was refused: %v", err)
	}
	if wf, _ := webFontByID("lobster"); !wf.FromDocument {
		t.Errorf("the book's file did not win over a remembered store URL: %+v", wf)
	}

	// A store copy is installed (the webdev added it at boot).
	store := WebFont{ID: "inter", Label: "Inter", Family: `"Inter"`, StoreURL: "https://fonts.bunny.net/css?family=Inter",
		Sources: []WebFontSource{{Style: "normal", Weight: "400", Format: "woff2", Data: []byte("store bytes")}}}
	if err := registerWebFont(store); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{}
	if err := addDocFont(t, core, "Inter", face); err != nil {
		t.Fatalf("installed store copy: the book's own file was refused: %v", err)
	}
	wf, _ := webFontByID("inter")
	if !wf.FromDocument || !bytes.Equal(wf.Sources[0].Data, face.Data) {
		t.Errorf("the registry does not serve the book's bytes: %+v", wf)
	}
	if n := len(InstalledWebFonts()); n != 2 {
		t.Errorf("registry holds %d fonts, want 2 (one slot per family)", n)
	}

	// A store copy arriving while the document holds the family is refused.
	if err := registerWebFont(store); !errors.Is(err, ErrFontHeldByDocument) {
		t.Errorf("late store copy: err = %v, want ErrFontHeldByDocument", err)
	}
	if err := heldFontErr("inter", "Inter"); !errors.Is(err, ErrFontHeldByDocument) {
		t.Error("the late store copy displaced the document's font")
	}

	// The document leaves: the store copy the app had is back, intact.
	dropDocumentFonts(core, false)
	wf, ok := webFontByID("inter")
	if !ok || wf.FromDocument || wf.StoreURL != store.StoreURL || string(wf.Sources[0].Data) != "store bytes" {
		t.Errorf("the displaced store copy did not come back: %+v (ok=%v)", wf, ok)
	}
	// …and it can be registered again like any store font.
	if err := registerWebFont(store); err != nil {
		t.Errorf("store font refused after the document left: %v", err)
	}
}

// TestReimportKeepsTheDisplacedStoreCopy: the same document brings the
// family twice (a restore from the private store, then the import's own
// pass). The store copy set aside the first time must not be lost the
// second.
func TestReimportKeepsTheDisplacedStoreCopy(t *testing.T) {
	resetDocFontState(t)
	store := WebFont{ID: "inter", Label: "Inter", Family: `"Inter"`, StoreURL: "https://fonts.bunny.net/css?family=Inter"}
	if err := registerWebFont(store); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{}
	for i := 0; i < 2; i++ {
		if err := addDocFont(t, core, "Inter", WebFontSource{Data: fontBytes("wOF2", 10+i)}); err != nil {
			t.Fatal(err)
		}
	}
	dropDocumentFonts(core, false)
	if wf, ok := webFontByID("inter"); !ok || wf.StoreURL != store.StoreURL {
		t.Errorf("the store copy was lost across a re-registration: %+v (ok=%v)", wf, ok)
	}
}

func TestDocumentFontBounds(t *testing.T) {
	resetDocFontState(t)
	core := &fakeCore{}
	many := func(n int, magic string) []WebFontSource {
		var out []WebFontSource
		for i := 0; i < n; i++ {
			// Distinct weights make distinct faces.
			out = append(out, WebFontSource{Weight: strconv.Itoa(i + 1), Data: fontBytes(magic, 8)})
		}
		return out
	}
	// One family cannot exceed the bound by itself…
	if err := addDocFont(t, core, "Big", many(MaxDocFontFaces()+2, "wOF2")...); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID("big"); len(wf.Sources) != MaxDocFontFaces() {
		t.Errorf("one family installed %d faces, want the bound %d", len(wf.Sources), MaxDocFontFaces())
	}
	// …and a second family of the same document has no room left.
	if err := addDocFont(t, core, "Extra", many(1, "wOFF")...); !errors.Is(err, ErrDocFont) {
		t.Errorf("over the per-document bound: err = %v, want ErrDocFont", err)
	}
	// Another document has its own allowance.
	if err := addDocFont(t, &fakeCore{}, "Extra", many(1, "wOFF")...); err != nil {
		t.Errorf("another document was charged for this one's fonts: %v", err)
	}

	fontMu.Lock()
	webFontsDisabled = true
	fontMu.Unlock()
	if err := addDocFont(t, &fakeCore{}, "Late", many(1, "wOF2")...); !errors.Is(err, ErrWebFontsDisabled) {
		t.Errorf("DisableWebFonts did not close the document door: %v", err)
	}
}

// TestLateInstallStepsAside: the browser takes its time parsing a font,
// and the user loads another document meanwhile. The install that finishes
// afterwards must not put the old document's font into the new one — nor
// activate its faces.
func TestLateInstallStepsAside(t *testing.T) {
	resetDocFontState(t)
	var finish func()
	activated := false
	installDocFontFaces = func(_ any, _, _ string, srcs []WebFontSource,
		done func([]WebFontSource, func(), error)) {
		finish = func() { done(srcs, func() { activated = true }, nil) }
	}
	core := &fakeCore{}
	var got error
	called := false
	AddDocumentFontData(core, "Cardinal", []WebFontSource{{Data: fontBytes("wOF2", 8)}},
		func(err error) { got, called = err, true })
	if called {
		t.Fatal("done ran before the browser answered")
	}
	dropDocumentFonts(core, false) // the next document arrives
	finish()
	if !called || !errors.Is(got, ErrDocFont) {
		t.Errorf("late install: called=%v err=%v, want ErrDocFont", called, got)
	}
	if _, ok := webFontByID("cardinal"); ok || activated {
		t.Errorf("the previous document's font reached the new one (registered=%v activated=%v)", ok, activated)
	}
	if core.Config(docFontCfgPrefix+"cardinal") != "" {
		t.Error("the new document remembers a font it never brought")
	}

	// The same sequence without the interruption installs and activates.
	AddDocumentFontData(core, "Cardinal", []WebFontSource{{Data: fontBytes("wOF2", 8)}}, nil)
	finish()
	if _, ok := webFontByID("cardinal"); !ok || !activated {
		t.Errorf("an uninterrupted install did not complete (registered=%v activated=%v)", ok, activated)
	}
}

// TestSetMaxDocFontFaces: the bound is the app's to set, within a ceiling,
// and 0 closes the document door while the stores stay open.
func TestSetMaxDocFontFaces(t *testing.T) {
	resetDocFontState(t)
	for _, bad := range []int{-1, MaxDocFontFacesCeiling + 1} {
		if err := SetMaxDocFontFaces(bad); err == nil {
			t.Errorf("SetMaxDocFontFaces(%d) accepted", bad)
		}
	}
	if MaxDocFontFaces() != DefaultMaxDocFontFaces {
		t.Fatalf("a refused value changed the bound to %d", MaxDocFontFaces())
	}
	faces := func(n int) []WebFontSource {
		var out []WebFontSource
		for i := 0; i < n; i++ {
			out = append(out, WebFontSource{Weight: strconv.Itoa(i + 1), Data: fontBytes("wOF2", 8)})
		}
		return out
	}

	if err := SetMaxDocFontFaces(3); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{}
	if err := addDocFont(t, core, "Small", faces(5)...); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID("small"); len(wf.Sources) != 3 {
		t.Errorf("lowered to 3, installed %d faces", len(wf.Sources))
	}

	if err := SetMaxDocFontFaces(DefaultMaxDocFontFaces + 10); err != nil {
		t.Fatal(err)
	}
	if err := addDocFont(t, &fakeCore{}, "Large", faces(DefaultMaxDocFontFaces+5)...); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID("large"); len(wf.Sources) != DefaultMaxDocFontFaces+5 {
		t.Errorf("raised above the default, installed %d faces", len(wf.Sources))
	}

	if err := SetMaxDocFontFaces(0); err != nil {
		t.Fatal(err)
	}
	if err := addDocFont(t, &fakeCore{}, "None", faces(1)...); !errors.Is(err, ErrDocFont) {
		t.Errorf("with the bound at 0: err = %v, want ErrDocFont", err)
	}
	if err := registerWebFont(WebFont{ID: "inter", Label: "Inter", Family: `"Inter"`, StoreURL: "https://fonts.bunny.net/css?family=Inter"}); err != nil {
		t.Errorf("the store door closed along with the document door: %v", err)
	}
}

func TestDocFontRefRoundTrip(t *testing.T) {
	_, srcs, err := checkDocumentFont("EB Garamond", []WebFontSource{
		{Style: "normal", Weight: "400", Data: fontBytes("OTTO", 9)},
		{Style: "italic", Weight: "400", Range: "U+0000-00FF", Data: fontBytes("wOF2", 9)},
	})
	if err != nil {
		t.Fatal(err)
	}
	enc, err := encodeDocFontRef("EB Garamond", srcs)
	if err != nil {
		t.Fatal(err)
	}
	again, err := encodeDocFontRef("EB Garamond", srcs)
	if err != nil || again != enc {
		t.Fatalf("the reference is not byte-stable:\n%s\n%s", enc, again)
	}
	ref, err := decodeDocFontRef(enc)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Family != "EB Garamond" || len(ref.Faces) != 2 ||
		ref.Faces[1].Range != "U+0000-00FF" || ref.Faces[0].Format != "otf" || ref.Faces[0].Sum != srcs[0].sum {
		t.Errorf("decoded %+v from %s", ref, enc)
	}

	for _, bad := range []string{
		``, `{}`, `[]`, `{"family":"X","faces":[]}`,
		`{"family":"X","faces":[{"format":"woff2","sha256":"../../etc/passwd"}]}`,
		`{"family":"X","faces":[{"format":"exe","sha256":"` + strings.Repeat("a", 64) + `"}]}`,
		`{"family":"x\"; }","faces":[{"format":"woff2","sha256":"` + strings.Repeat("a", 64) + `"}]}`,
		strings.Repeat("x", MaxConfigValueLen+1),
	} {
		if ref, err := decodeDocFontRef(bad); err == nil {
			t.Errorf("decodeDocFontRef(%.60q) accepted: %+v", bad, ref)
		}
	}
	if _, ok := DocumentFontProperty("wtfont.x", enc); ok {
		t.Error("a property outside the namespace was read as a document font")
	}
}

// FuzzDecodeDocFontRef: a reference comes out of a document, and a document
// comes from anywhere. Decoding must never panic, and whatever it accepts
// must be safe to use as-is — a checksum that is a file name and nothing
// else, descriptors that are descriptors — and stable under re-encoding.
func FuzzDecodeDocFontRef(f *testing.F) {
	f.Add(`{"family":"Cardinal","faces":[{"style":"normal","weight":"400","format":"ttf","sha256":"` + strings.Repeat("0f", 32) + `"}]}`)
	f.Add(`{"family":"A","faces":[{"style":"x","weight":"y","range":"z","format":"woff2","sha256":"` + strings.Repeat("a", 64) + `"}]}`)
	f.Add(`{"family":"","faces":null}`)
	f.Add(`{"faces":[{"sha256":"../x"}]}`)
	f.Fuzz(func(t *testing.T, in string) {
		ref, err := decodeDocFontRef(in)
		if err != nil {
			return
		}
		if len(ref.Faces) == 0 || len(ref.Faces) > MaxDocFontFaces() {
			t.Fatalf("accepted %d faces", len(ref.Faces))
		}
		if _, err := cleanFamilyName(ref.Family); err != nil {
			t.Fatalf("accepted family %q: %v", ref.Family, err)
		}
		var srcs []WebFontSource
		for _, face := range ref.Faces {
			if !sha256HexRE.MatchString(face.Sum) {
				t.Fatalf("accepted checksum %q", face.Sum)
			}
			if s, w, r := cleanFontDescriptors(face.Style, face.Weight, face.Range); s != face.Style || w != face.Weight || r != face.Range {
				t.Fatalf("accepted descriptors that are not normalized: %+v", face)
			}
			srcs = append(srcs, WebFontSource{Style: face.Style, Weight: face.Weight, Range: face.Range, Format: face.Format, sum: face.Sum})
		}
		enc, err := encodeDocFontRef(ref.Family, srcs)
		if err != nil {
			return // legitimately too long once normalized
		}
		back, err := decodeDocFontRef(enc)
		if err != nil {
			t.Fatalf("re-encoded reference no longer decodes: %v\n%s", err, enc)
		}
		enc2, _ := encodeDocFontRef(back.Family, srcs)
		if enc2 != enc {
			t.Fatalf("not a fixed point:\n%s\n%s", enc, enc2)
		}
	})
}
