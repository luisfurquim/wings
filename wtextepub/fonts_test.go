package wtextepub

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/luisfurquim/wings/wtext"
)

// fakeFont is a stand-in font file: the magic number is all the Go side
// ever inspects (the browser parses the rest), so a header plus a payload
// that makes each file distinct is faithful natively.
func fakeFont(magic, tag string, n int) []byte {
	return append([]byte(magic+tag), bytes.Repeat([]byte{0xC4}, n)...)
}

// fontBook hand-builds a one-chapter EPUB whose stylesheets and font files
// are whatever the test says — the shapes Build never writes: a sheet in
// its own directory, an obfuscated font, an oversized one, a src that
// points at the network.
func fontBook(t testing.TB, inlineCSS string, files map[string][]byte) []byte {
	t.Helper()
	const container = `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`
	var manifest strings.Builder
	i := 0
	for name := range files {
		mime := "application/octet-stream"
		if strings.HasSuffix(name, ".css") {
			mime = "text/css"
		}
		fmt.Fprintf(&manifest, `<item id="f%d" href="%s" media-type="%s"/>`+"\n", i, name, mime)
		i++
	}
	opf := `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Livro</dc:title><dc:identifier id="id">x</dc:identifier><dc:language>pt-BR</dc:language></metadata>
<manifest>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
<item id="c1" href="text/ch1.xhtml" media-type="application/xhtml+xml"/>
` + manifest.String() + `</manifest>
<spine><itemref idref="c1"/></spine></package>`
	const nav = `<?xml version="1.0"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><title>TOC</title></head><body>
<nav epub:type="toc"><ol><li><a href="text/ch1.xhtml">Heike</a></li></ol></nav></body></html>`
	ch1 := `<?xml version="1.0"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>1</title>
<link rel="stylesheet" type="text/css" href="../css/book.css"/>
<style>` + inlineCSS + `</style></head>
<body><p class="titulo">O sino de Gion</p><p class="corpo">ecoa a impermanência.</p></body></html>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, body []byte) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", []byte("application/epub+zip"))
	add("META-INF/container.xml", []byte(container))
	add("OEBPS/content.opf", []byte(opf))
	add("OEBPS/nav.xhtml", []byte(nav))
	add("OEBPS/text/ch1.xhtml", []byte(ch1))
	for name, body := range files {
		add("OEBPS/"+name, body)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestFontFacesResolveAgainstTheirOwnSheet: a url() is relative to the
// file that wrote it. The linked sheet lives in css/ and keeps its font
// beside itself (css/type/); the chapter lives in text/ and reaches up to
// fonts/. Resolving the sheet's url against the chapter — which is what
// would happen once the sheets are concatenated into one <style> — would
// look for text/type/cardinal.ttf and find nothing.
func TestFontFacesResolveAgainstTheirOwnSheet(t *testing.T) {
	sheet := `@font-face { font-family: "Cardinal"; src: url("type/cardinal.ttf") format("truetype") }
.titulo { font-family: "Cardinal", serif }`
	inline := `@font-face { font-family: 'Uncial Antiqua'; font-style: italic; font-weight: 700;
  unicode-range: U+0000-00FF; src: local("Uncial"), url(../fonts/uncial.woff2) format("woff2"), url(../fonts/uncial.ttf) }
@font-face { font-family: "Remote"; src: url(https://evil.example/f.woff2), url(data:font/woff2;base64,AAAA), url(/../../etc/passwd), url(../../../up.ttf) }
@font-face { font-family: serif; src: url(../fonts/cardinal.ttf) }
@font-face { src: url(../fonts/cardinal.ttf) }`
	book, err := Open(fontBook(t, inline, map[string][]byte{"css/book.css": []byte(sheet)}))
	if err != nil {
		t.Fatal(err)
	}
	_, faces, err := book.document(book.Chapters()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bookFontFace{}
	for _, f := range faces {
		got[f.family] = f
	}
	if len(faces) != 3 {
		t.Fatalf("faces = %+v, want Cardinal, Uncial Antiqua and Remote (a generic family and a nameless face name nothing)", faces)
	}
	if p := got["Cardinal"].paths; len(p) != 1 || p[0] != "css/type/cardinal.ttf" {
		t.Errorf("Cardinal (declared in css/book.css) resolved to %q", p)
	}
	u := got["Uncial Antiqua"]
	if len(u.paths) != 2 || u.paths[0] != "fonts/uncial.woff2" || u.paths[1] != "fonts/uncial.ttf" {
		t.Errorf("Uncial Antiqua (declared inline in text/ch1.xhtml) resolved to %q", u.paths)
	}
	if u.style != "italic" || u.weight != "700" || u.urange != "U+0000-00FF" {
		t.Errorf("descriptors = %q %q %q", u.style, u.weight, u.urange)
	}
	// Nothing outside the archive is ever a path to read.
	if p := got["Remote"].paths; len(p) != 0 {
		t.Errorf("a network, data: or climbing src became a path to read: %q", p)
	}
}

// TestFontFilesSayWhyNot: a family whose file cannot be used gets a reason,
// because "the font did not come" with no reason is the bug report nobody
// can act on.
func TestFontFilesSayWhyNot(t *testing.T) {
	sheet := `@font-face { font-family: "A Scrambled"; src: url(../fonts/scrambled.otf) }
@font-face { font-family: "B Huge"; src: url(../fonts/huge.woff2) }
@font-face { font-family: "C Remote"; src: url(https://example.com/x.woff2) }
@font-face { font-family: "D Second Src"; src: url(../fonts/scrambled.otf), url(../fonts/ok.woff) }`
	book, err := Open(fontBook(t, "", map[string][]byte{
		"css/book.css":        []byte(sheet),
		"fonts/scrambled.otf": []byte("\x9c\x1f\xa0\x33scrambled"),
		"fonts/huge.woff2":    fakeFont("wOF2", "", wtext.MaxDocFontFileLen),
		"fonts/ok.woff":       fakeFont("wOFF", "ok", 64),
	}))
	if err != nil {
		t.Fatal(err)
	}
	_, faces, err := book.document(book.Chapters()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	files := book.fontFiles(faces)
	for fam, want := range map[string]string{
		"a scrambled": "not a font file",
		"b huge":      "beyond",
		"c remote":    "names no file inside the book",
	} {
		if len(files.faces[fam]) != 0 {
			t.Errorf("%q yielded a face", fam)
		}
		if why := files.refused[fam]; !strings.Contains(why, want) {
			t.Errorf("%q refused with %q, want a reason mentioning %q", fam, why, want)
		}
	}
	// The first src is unusable, the second is fine: the face is kept and
	// the family is not reported as refused.
	if got := files.faces["d second src"]; len(got) != 1 || !bytes.HasPrefix(got[0].Data, []byte("wOFF")) {
		t.Errorf("fallback to the second src failed: %+v", got)
	}
	if why, bad := files.refused["d second src"]; bad {
		t.Errorf("a family that DID yield a face is reported as refused: %q", why)
	}
}

// TestFontFilesAreBounded: a book made of @font-face rules pointing at as
// many files as it likes yields no more faces than the app allows a
// document — and the allowance is the app's to change.
func TestFontFilesAreBounded(t *testing.T) {
	const families = 90
	var sheet strings.Builder
	files := map[string][]byte{}
	for i := 0; i < families; i++ {
		fmt.Fprintf(&sheet, "@font-face { font-family: \"Fam %d\"; src: url(../fonts/f%d.woff2) }\n", i, i)
		files[fmt.Sprintf("fonts/f%d.woff2", i)] = fakeFont("wOF2", fmt.Sprint(i), 16)
	}
	files["css/book.css"] = []byte(sheet.String())
	epub := fontBook(t, "", files)
	count := func() (int, bookFonts) {
		book, err := Open(epub)
		if err != nil {
			t.Fatal(err)
		}
		_, faces, err := book.document(book.Chapters()[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		got := book.fontFiles(faces)
		n := 0
		for _, f := range got.faces {
			n += len(f)
		}
		return n, got
	}
	t.Cleanup(func() { _ = wtext.SetMaxDocFontFaces(wtext.DefaultMaxDocFontFaces) })

	if n, _ := count(); n != wtext.DefaultMaxDocFontFaces {
		t.Errorf("default: kept %d faces, want the bound %d", n, wtext.DefaultMaxDocFontFaces)
	}
	if err := wtext.SetMaxDocFontFaces(5); err != nil {
		t.Fatal(err)
	}
	n, got := count()
	if n != 5 {
		t.Errorf("lowered to 5: kept %d faces", n)
	}
	if why := got.refused["fam 7"]; !strings.Contains(why, "5 font files per document") {
		t.Errorf("a family past the bound is refused with %q", why)
	}
	if err := wtext.SetMaxDocFontFaces(80); err != nil {
		t.Fatal(err)
	}
	if n, _ := count(); n != 80 {
		t.Errorf("raised to 80: kept %d faces", n)
	}
}

// TestDocumentFontReportNamesTheMissing: the document remembers a font it
// brought, its rules still name it, and the file is not in this browser's
// registry (opened on another machine). The export must say the book goes
// out without it — and say nothing about a font the document no longer
// uses.
func TestDocumentFontReportNamesTheMissing(t *testing.T) {
	ref := func(family string) string {
		return `{"family":"` + family + `","faces":[{"style":"normal","weight":"400","format":"ttf","sha256":"` +
			strings.Repeat("ab", 32) + `"}]}`
	}
	meta := func(id, family string) string {
		return `<meta name="wt-cfg-wtdocfont.` + id + `" content="` + escapeAttr(ref(family)) + `"/>`
	}
	content := `<!DOCTYPE html><html><head><meta charset="utf-8"/>` +
		meta("nowhere-face", "Nowhere Face") + meta("unused-face", "Unused Face") +
		`<meta name="wt-cfg-wtdocfont.broken" content="{not json"/>` +
		`<style>.titulo { font-family: "Nowhere Face", serif }</style></head>` +
		`<body><p class="titulo">x</p></body></html>`
	returned, missing := documentFontReport(content)
	if len(returned) != 0 {
		t.Errorf("returned = %q, want none", returned)
	}
	if len(missing) != 1 || missing[0] != "Nowhere Face" {
		t.Errorf("missing = %q, want only the font the rules still name", missing)
	}
}

// FuzzFontFaces: the @font-face reader is fed whatever a book's CSS says.
// It must not panic, and no path it returns may leave the archive — the
// one property that, if lost, would let a stylesheet name any file.
func FuzzFontFaces(f *testing.F) {
	f.Add(`@font-face{font-family:"X";src:url(../fonts/x.ttf) format("truetype")}`, "OEBPS/css/a.css")
	f.Add(`@font-face{font-family:X;src:url('a b.otf'),url("c.woff")}`, "ch.xhtml")
	f.Add(`@font-face{font-family:X;src:url(../../../../etc/passwd)}`, "a/b.css")
	f.Add(`@font-face{font-family:X;src:url(//host/x.ttf),url(file:///x),url(\\..\\x)}`, "a.css")
	f.Fuzz(func(t *testing.T, css, base string) {
		faces := appendFontFaces(nil, css, base)
		if len(faces) > maxFontFaceRules() {
			t.Fatalf("%d faces, over the bound", len(faces))
		}
		for _, face := range faces {
			if face.family == "" {
				t.Fatal("a face with no family")
			}
			if len(face.paths) > maxFontSrcs {
				t.Fatalf("%d paths for one face", len(face.paths))
			}
			for _, p := range face.paths {
				if p == "" || p == "." || p == ".." || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "../") ||
					strings.Contains(p, "/../") || strings.HasSuffix(p, "/..") {
					t.Fatalf("path %q leaves the archive (css %q, base %q)", p, css, base)
				}
			}
		}
	})
}

// TestForeignBookIsMarked: a book that does not say which of its rules are
// this editor's named styles gets an empty style list, which is what makes
// the editor read its plain ".title" rule as the book's own rule — styling
// the paragraph that carries the class — instead of as a named style whose
// character half only reaches spans. A book that already carries a list
// (one this editor exported) is left as it says.
func TestForeignBookIsMarked(t *testing.T) {
	const marker = `<meta name="wt-cfg-` + wtext.StyleListProperty + `" content="`
	book, err := Open(fontBook(t, `.titulo { font-size: 2em }`, map[string][]byte{"css/book.css": []byte("p { margin: 0 }")}))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := book.Document(book.Chapters()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc, marker+wtext.EmptyStyleList+`"/>`) {
		t.Errorf("a foreign book's document is not marked with an empty style list:\n%s", doc)
	}

	// A document this editor wrote, through Build and back.
	own := `<!DOCTYPE html><html><head><meta charset="utf-8"/><style>
span.destaque { font-size: 2em }
p.destaque, h1.destaque { text-align: center }
</style>` + marker + `2:destaque"/></head><body><p class="destaque">a <span class="destaque">b</span></p></body></html>`
	epub, err := Build(own, "pt-BR", "Doc", Config{Title: "Doc"})
	if err != nil {
		t.Fatal(err)
	}
	back, err := Open(epub)
	if err != nil {
		t.Fatal(err)
	}
	doc, err = back.Document(back.Chapters()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(doc, marker); n != 1 || !strings.Contains(doc, marker+`2:destaque"/>`) {
		t.Errorf("this editor's own list did not survive the book round trip intact (%d markers):\n%s", n, doc)
	}
	if !strings.Contains(doc, "span.destaque { font-size: 2em }") || !strings.Contains(doc, "p.destaque, h1.destaque { text-align: center }") {
		t.Errorf("the split rules did not survive the book round trip:\n%s", doc)
	}
}
