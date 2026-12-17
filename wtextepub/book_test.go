package wtextepub

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strings"
	"testing"
)

// The documents below mirror a book: a title page outside the table of
// contents, two chapters sharing one theme, and an appendix with a sheet
// of its own.
const (
	themeCSS = `
p.chtitle { font-size: 2em }
`
	rostoDoc = `<!DOCTYPE html><html><head><meta charset="utf-8"/></head><body><p>Folha de rosto</p></body></html>`
	cap1Doc  = `<!DOCTYPE html><html><head><meta charset="utf-8"/>` +
		`<meta name="wt-cfg-wtext.styles" content="2:"/>` +
		`<style>` + themeCSS + `</style></head><body><p class="chtitle">Um</p><p>Primeiro&nbsp;capítulo.</p></body></html>`
	cap2Doc = `<!DOCTYPE html><html><head><meta charset="utf-8"/>` +
		`<style>` + themeCSS + `</style></head><body><p class="chtitle">Dois</p><p>Segundo.</p></body></html>`
	apendDoc = `<!DOCTYPE html><html><head><meta charset="utf-8"/>` +
		`<style>
.miudo { font-size: 0.8em }
</style></head><body><p class="miudo">Licenças</p></body></html>`
)

func sampleBook() []Document {
	return []Document{
		{Name: "Folha de rosto", Content: rostoDoc},
		{Name: "Laços de Família", Content: cap1Doc, InTOC: true},
		{Name: "Fogo Amigo", Content: cap2Doc, InTOC: true},
		{Name: "Licenças", Content: apendDoc, InTOC: true},
	}
}

func buildBookFiles(t *testing.T, docs []Document, cfg Config) map[string][]byte {
	t.Helper()
	b, err := BuildBook(docs, "pt-BR", cfg)
	if err != nil {
		t.Fatal(err)
	}
	return unzipBook(t, b)
}

// spineHrefs lists the content pages in reading order, resolving each
// spine itemref through the manifest.
func spineHrefs(t *testing.T, opf string) []string {
	t.Helper()
	href := map[string]string{}
	for _, m := range regexp.MustCompile(`<item id="([^"]+)" href="([^"]+)"`).FindAllStringSubmatch(opf, -1) {
		href[m[1]] = m[2]
	}
	var out []string
	for _, m := range regexp.MustCompile(`<itemref idref="([^"]+)"`).FindAllStringSubmatch(opf, -1) {
		out = append(out, href[m[1]])
	}
	return out
}

// TestBuildBookRoundTrip: the documents in the TOC come back through Open,
// in order, with their names, bodies, sheets and properties; the page
// outside the TOC is in the book but is not a chapter.
func TestBuildBookRoundTrip(t *testing.T) {
	b, err := BuildBook(sampleBook(), "pt-BR", Config{Title: "Caminhos"})
	if err != nil {
		t.Fatal(err)
	}
	book, err := Open(b)
	if err != nil {
		t.Fatal(err)
	}
	got := book.Chapters()
	want := []string{"Laços de Família", "Fogo Amigo", "Licenças"}
	if len(got) != len(want) {
		t.Fatalf("chapters = %v, want %v", got, want)
	}
	checks := [][]string{
		{`name="wt-cfg-wtext.styles"`, "p.chtitle { font-size: 2em }", `<p class="chtitle">Um</p>`, "Primeiro\u00a0capítulo."},
		{"p.chtitle { font-size: 2em }", `<p class="chtitle">Dois</p>`},
		{".miudo { font-size: 0.8em }", `<p class="miudo">Licenças</p>`},
	}
	for i, c := range got {
		if c.Title != want[i] {
			t.Errorf("chapter %d title = %q, want %q", i, c.Title, want[i])
		}
		doc, err := book.Document(c.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range checks[i] {
			if !strings.Contains(doc, w) {
				t.Errorf("chapter %q lost %q\n%s", c.Title, w, doc)
			}
		}
		if i != 2 && strings.Contains(doc, ".miudo") {
			t.Errorf("chapter %q picked up another document's sheet\n%s", c.Title, doc)
		}
	}
}

// TestBuildBookDedupesStyles: one file per DISTINCT sheet; documents with
// the same sheet link the same file; a document without rules links none.
func TestBuildBookDedupesStyles(t *testing.T) {
	files := buildBookFiles(t, sampleBook(), Config{Title: "Caminhos"})
	var sheets []string
	for name := range files {
		if strings.HasSuffix(name, ".css") {
			sheets = append(sheets, name)
		}
	}
	if len(sheets) != 2 {
		t.Fatalf("stylesheets = %v, want 2 (theme shared by both chapters + appendix)", sheets)
	}
	link := func(page string) string {
		m := regexp.MustCompile(`<link rel="stylesheet" type="text/css" href="([^"]+)"/>`).FindAllStringSubmatch(string(files["OEBPS/"+page]), -1)
		if len(m) > 1 {
			t.Errorf("%s links %d sheets, want at most 1", page, len(m))
		}
		if len(m) == 0 {
			return ""
		}
		return m[0][1]
	}
	if l := link("folha-de-rosto.xhtml"); l != "" {
		t.Errorf("rule-less page links %q", l)
	}
	c1, c2, ap := link("lacos-de-familia.xhtml"), link("fogo-amigo.xhtml"), link("licencas.xhtml")
	if c1 == "" || c1 != c2 {
		t.Errorf("chapters sharing a theme link %q and %q, want one file", c1, c2)
	}
	if ap == "" || ap == c1 {
		t.Errorf("appendix links %q, want its own sheet (theme is %q)", ap, c1)
	}
	if css := string(files["OEBPS/"+c1]); strings.Count(css, "p.chtitle") != 1 {
		t.Errorf("shared sheet must hold the theme once:\n%s", css)
	}
}

// TestBuildBookOrderAndTOC: reading order is the order given, after nav and
// cover; only InTOC documents are listed, under the heading.
func TestBuildBookOrderAndTOC(t *testing.T) {
	files := buildBookFiles(t, sampleBook(), Config{
		Title:      "Caminhos",
		TOCHeading: "Sumário",
		Cover:      &Resource{Name: "cover.png", MediaType: "image/png", Data: []byte("\x89PNGfake")},
	})
	got := spineHrefs(t, string(files["OEBPS/content.opf"]))
	want := []string{"index.xhtml", "cover.xhtml", "folha-de-rosto.xhtml", "lacos-de-familia.xhtml", "fogo-amigo.xhtml", "licencas.xhtml"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("spine = %v, want %v", got, want)
	}
	toc := string(files["OEBPS/index.xhtml"])
	if !strings.Contains(toc, "<h1>Sumário</h1>") {
		t.Errorf("TOC heading missing:\n%s", toc)
	}
	if strings.Contains(toc, "Folha de rosto") {
		t.Errorf("page outside the TOC is listed:\n%s", toc)
	}
	for _, w := range []string{"Laços de Família", "Fogo Amigo", "Licenças", `epub:type="cover"`} {
		if !strings.Contains(toc, w) {
			t.Errorf("TOC missing %q:\n%s", w, toc)
		}
	}
	if !bytes.Equal(files["OEBPS/cover.png"], []byte("\x89PNGfake")) {
		t.Error("cover image missing or altered")
	}
}

func TestBuildBookMetadata(t *testing.T) {
	files := buildBookFiles(t, sampleBook(), Config{
		Title:      "Caminhos",
		Identifier: "urn:isbn:9786512345679",
		Contributors: []Contributor{
			{Name: "Ilustra Dora", Role: "ill"},
			{Name: "Sem Papel"},
		},
	})
	opf := string(files["OEBPS/content.opf"])
	for _, w := range []string{
		">urn:isbn:9786512345679</dc:identifier>",
		`<dc:contributor id="contrib1">Ilustra Dora</dc:contributor>`,
		`<dc:contributor id="contrib2">Sem Papel</dc:contributor>`,
		`refines="#contrib1" property="role" scheme="marc:relators">ill<`,
	} {
		if !strings.Contains(opf, w) {
			t.Errorf("content.opf missing %q\n%s", w, opf)
		}
	}
	if strings.Contains(opf, `refines="#contrib2"`) {
		t.Error("a contributor without a role must carry no role refinement")
	}
}

// TestBuildBookNames: page files are ASCII slugs, unique regardless of
// case, and never a name ugarit writes itself or the cover derives.
func TestBuildBookNames(t *testing.T) {
	doc := `<html><body><p>x</p></body></html>`
	files := buildBookFiles(t, []Document{
		{Name: "Ação", Content: doc},
		{Name: "AÇÃO", Content: doc},
		{Name: "Index", Content: doc},
		{Name: "Cover", Content: doc},
		{Name: "Style 1", Content: `<html><head><style>p{}</style></head><body></body></html>`},
		{Name: "???", Content: doc},
		{Name: "", Content: doc},
	}, Config{
		Title: "Livro",
		Cover: &Resource{Name: "cover.png", MediaType: "image/png", Data: []byte{1}},
	})
	got := spineHrefs(t, string(files["OEBPS/content.opf"]))
	want := []string{"index.xhtml", "cover.xhtml", "acao.xhtml", "acao-2.xhtml", "index-2.xhtml", "cover-2.xhtml", "style-1.xhtml", "page.xhtml", "livro.xhtml"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("pages = %v\nwant    %v", got, want)
	}
	if !strings.Contains(string(files["OEBPS/livro.xhtml"]), "<title>Livro</title>") {
		t.Error("unnamed document must fall back to the book title")
	}
}

// TestBuildBookCoverNameCase: the cover keeps the case it was given, but
// its derived page still blocks a document page differing only in case.
func TestBuildBookCoverNameCase(t *testing.T) {
	files := buildBookFiles(t, []Document{{Name: "capa", Content: "<p>x</p>"}}, Config{
		Title: "Livro",
		Cover: &Resource{Name: "Capa.PNG", MediaType: "image/png", Data: []byte{1}},
	})
	got := spineHrefs(t, string(files["OEBPS/content.opf"]))
	want := []string{"index.xhtml", "Capa.xhtml", "capa-2.xhtml"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("pages = %v, want %v", got, want)
	}
}

func TestBuildBookValidation(t *testing.T) {
	doc := []Document{{Name: "x", Content: "<p>x</p>"}}
	img := []byte{1}
	cases := map[string]struct {
		docs []Document
		cfg  Config
	}{
		"no documents":  {nil, Config{Title: "T"}},
		"no title":      {doc, Config{}},
		"cover climbs":  {doc, Config{Title: "T", Cover: &Resource{Name: "../x.png", MediaType: "image/png", Data: img}}},
		"cover in dir":  {doc, Config{Title: "T", Cover: &Resource{Name: "a/x.png", MediaType: "image/png", Data: img}}},
		"cover dotfile": {doc, Config{Title: "T", Cover: &Resource{Name: ".x.png", MediaType: "image/png", Data: img}}},
		"cover no name": {doc, Config{Title: "T", Cover: &Resource{MediaType: "image/png", Data: img}}},
		"cover no type": {doc, Config{Title: "T", Cover: &Resource{Name: "x.png", Data: img}}},
		"cover empty":   {doc, Config{Title: "T", Cover: &Resource{Name: "x.png", MediaType: "image/png"}}},
		"cover is nav":  {doc, Config{Title: "T", Cover: &Resource{Name: "index.png", MediaType: "image/png", Data: img}}},
		"cover is opf":  {doc, Config{Title: "T", Cover: &Resource{Name: "content.opf", MediaType: "image/png", Data: img}}},
	}
	for name, c := range cases {
		if _, err := BuildBook(c.docs, "pt-BR", c.cfg); err == nil {
			t.Errorf("%s: BuildBook must fail", name)
		}
	}
}

// TestBuildBookWellFormed: every page, the nav and the package of a book
// with all the trimmings parse as XML.
func TestBuildBookWellFormed(t *testing.T) {
	files := buildBookFiles(t, sampleBook(), Config{
		Title: "Caminhos & Cia", TOCHeading: "Sumário <1>",
		Contributors: []Contributor{{Name: "A & B", Role: "ill"}},
		Cover:        &Resource{Name: "cover.png", MediaType: "image/png", Data: []byte{1}},
	})
	n := 0
	for name, data := range files {
		if !strings.HasSuffix(name, ".xhtml") && !strings.HasSuffix(name, ".opf") {
			continue
		}
		n++
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			_, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("%s is not well-formed XML: %v\n%s", name, err, data)
				break
			}
		}
	}
	if n < 7 { // opf, nav, cover, 4 pages
		t.Errorf("checked %d XML files, want at least 7", n)
	}
}

func TestPageSlug(t *testing.T) {
	cases := map[string]string{
		"Laços de Família":                      "lacos-de-familia",
		"Quem Conta um Conto, Aumenta um Ponto": "quem-conta-um-conto-aumenta-um-ponto",
		"Ñandú — 2ª parte":                      "nandu-2-parte",
		"日本語":                                   "page",
		"":                                      "page",
		"--x--":                                 "x",
	}
	for in, want := range cases {
		if got := pageSlug(in); got != want {
			t.Errorf("pageSlug(%q) = %q, want %q", in, got, want)
		}
	}
}
