package wtextepub

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/luisfurquim/ugarit/epub30"
	"golang.org/x/text/unicode/norm"
)

// Config is the book metadata a profile fixes at registration time. Only
// Title is required; the language is not here because it is a property
// of the moment of export (wings.Locale), not of the profile.
type Config struct {
	Title     string
	Author    string
	Publisher string
	// Fonts are the font files to embed in the book. The Menu fills this
	// with the installed fonts the document uses: store fonts (libre
	// catalogs, OFL/Apache) and the fonts the document itself brought as
	// files, which are only being returned to their own book. A caller
	// building a Config by hand answers for the license of what it feeds
	// here — embedding is redistribution.
	Fonts []EmbeddedFont
	// Identifier is the book's dc:identifier (e.g. "urn:isbn:978…").
	// Empty: a timestamp, which identifies one export and nothing more.
	Identifier string
	// Contributors are the people credited besides the Author.
	Contributors []Contributor
	// Cover is the cover image. A document cannot carry it: the editor's
	// policy drops <img>, so the image travels as a resource of the book.
	Cover *Resource
	// TOCHeading is the visible heading of the table of contents
	// ("Sumário"). Empty: the TOC is a bare list.
	TOCHeading string
}

// Contributor is one credited person. Role, if not empty, is a MARC
// relator code: "ill" illustrator, "cov" cover designer, "edt" editor,
// "trl" translator…
type Contributor struct {
	Name, Role string
}

// Resource is a file packaged in the book as it is. Name is its file name
// inside the book (no directories); MediaType its MIME type.
type Resource struct {
	Name, MediaType string
	Data            []byte
}

// Document is one content document of a book, in the shape
// EditorCore.Content() persists. Name becomes the page's <title> and,
// with InTOC, its table of contents entry, exactly as typed; empty, it
// falls back to the book's title. Pages that are part of the book but
// not of its contents (a title page, the credits) leave InTOC false.
type Document struct {
	Name    string
	Content string
	InTOC   bool
}

// EmbeddedFont is one font file packaged inside the book, with the
// metadata its @font-face rule declares. Range carries the subset's
// unicode-range: stores split each (style, weight) into per-script
// files, and every one must ship, each under its range, or readers
// render fallback glyphs exactly like the browser did.
type EmbeddedFont struct {
	Family, Style, Weight, Format string
	Range                         string
	Data                          []byte
}

// Build packages one EditorCore.Content() document as an EPUB 3 book: a
// BuildBook of a single document, in the table of contents. lang is the
// book's BCP 47 tag — the js menu passes wings.Locale at click time.
// docName names THIS document: it becomes the TOC entry and the content
// page's <title>, exactly as typed (the export prompt's raw string; its
// sanitized form is only the download filename), while cfg.Title stays
// the BOOK's dc:title. Empty docName falls back to cfg.Title. The returned
// bytes are the complete .epub file.
func Build(content, lang, docName string, cfg Config) ([]byte, error) {
	return BuildBook([]Document{{Name: docName, Content: content, InTOC: true}}, lang, cfg)
}

// BuildBook packages documents as one EPUB 3 book, one content page per
// document in the order given, after the cover if there is one. Each
// distinct stylesheet is written once, as a file every document carrying
// it links to: chapters that share a theme share one file. Fonts are
// embedded once for the whole book.
func BuildBook(docs []Document, lang string, cfg Config) ([]byte, error) {
	if cfg.Title == "" {
		return nil, fmt.Errorf("wtextepub: Config.Title is required")
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("wtextepub: a book needs at least one document")
	}
	if lang == "" {
		lang = "en"
	}
	parts := make([]contentParts, len(docs))
	for i, d := range docs {
		p, err := splitContent(d.Content)
		if err != nil {
			return nil, fmt.Errorf("document %d (%q): %w", i, d.Name, err)
		}
		parts[i] = p
	}
	if cfg.Cover != nil {
		if err := checkResource(cfg.Cover); err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	id := cfg.Identifier
	if id == "" {
		id = now.Format("20060102150405")
	}
	var buf bytes.Buffer
	book, err := epub30.New(
		nopCloser{&buf},
		[]string{cfg.Title},
		[]string{lang},
		[]string{id},
		authors(cfg.Author),
		publishers(cfg.Publisher),
		[]epub30.Date{{Data: now.Format("2006-01-02")}},
		epub30.Signature{},
		nil,   // metatags
		"ltr", // page progression
		nil,   // no versioner: skip the ibooks version metatag
	)
	if err != nil {
		return nil, fmt.Errorf("wtextepub: creating book: %w", err)
	}
	for i, c := range cfg.Contributors {
		book.AddContributor(c.Name, fmt.Sprintf("contrib%d", i+1), c.Role)
	}

	names := newPageNames()
	if cfg.Cover != nil {
		if err = names.reserve(cfg.Cover.Name); err != nil {
			return nil, err
		}
		_, _, err = book.AddCover(cfg.Cover.Name, cfg.Cover.MediaType, bytes.NewReader(cfg.Cover.Data), nil)
		if err != nil {
			return nil, fmt.Errorf("wtextepub: adding cover: %w", err)
		}
	}

	// Embedded fonts: each file joins the OCF (and the manifest, via
	// AddFile) and its @font-face rule joins every stylesheet, so the
	// reader renders the same faces the editor showed. woff2 is an EPUB
	// 3.3 core media type.
	var faces strings.Builder
	for i, f := range cfg.Fonts {
		if len(f.Data) == 0 {
			continue
		}
		path := fontPath(f, i)
		_, _, err = book.AddFile(path, fontMime(f.Format), bytes.NewReader(f.Data), "", nil)
		if err != nil {
			return nil, fmt.Errorf("wtextepub: embedding font %s: %w", path, err)
		}
		faces.WriteString(fontFaceRule(f, path))
	}

	// One file per distinct stylesheet, numbered in order of first use.
	sheets := map[string]string{}
	for i, d := range docs {
		css := parts[i].css + faces.String()
		href := ""
		if css != "" {
			var seen bool
			if href, seen = sheets[css]; !seen {
				href = names.unique(fmt.Sprintf("style-%d", len(sheets)+1), ".css")
				sheets[css] = href
				_, _, err = book.AddFile(href, "text/css", strings.NewReader(css), "", nil)
				if err != nil {
					return nil, fmt.Errorf("wtextepub: adding stylesheet %s: %w", href, err)
				}
			}
		}
		name := d.Name
		if name == "" {
			name = cfg.Title
		}
		// interface{}, not *EPubOptions: ugarit dereferences a typed nil.
		var opt interface{}
		if d.InTOC {
			// TOCItemTitle alone: a flat TOC entry. TOCTitle would open a
			// SECTION containing the entry — a nested duplicate.
			opt = &epub30.EPubOptions{TOCItemTitle: name}
		}
		path := names.unique(pageSlug(name), ".xhtml")
		_, _, _, err = book.AddPage(
			path,
			"application/xhtml+xml",
			strings.NewReader(contentDocument(name, href, parts[i])),
			"",
			opt,
		)
		if err != nil {
			return nil, fmt.Errorf("wtextepub: adding page %s: %w", path, err)
		}
	}

	gen, err := epub30.NewIndexGenerator(cfg.Title)
	if err != nil {
		return nil, fmt.Errorf("wtextepub: creating TOC generator: %w", err)
	}
	if cfg.TOCHeading != "" {
		gen.SetHeading(cfg.TOCHeading)
	}
	if _, err = book.AddTOC(gen, ""); err != nil {
		return nil, fmt.Errorf("wtextepub: adding TOC: %w", err)
	}
	if err = book.Close(); err != nil {
		return nil, fmt.Errorf("wtextepub: closing book: %w", err)
	}
	return buf.Bytes(), nil
}

// contentDocument wraps the re-serialized body as a well-formed EPUB 3
// content document linking its stylesheet (sheet; empty: none). The
// document's own <style> is NOT written: BuildBook put it in that file.
func contentDocument(title, sheet string, parts contentParts) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	sb.WriteString("<!DOCTYPE html>\n")
	sb.WriteString(`<html xmlns="http://www.w3.org/1999/xhtml"><head><title>`)
	sb.WriteString(escapeText(title))
	sb.WriteString("</title>")
	// The document's own properties ride along, so that reading the book
	// back restores the document and not just its text: which webfonts it
	// remembers (as store URLs — never bytes), what a plugin configured in
	// it. A reader that does not know these metas ignores them, which is
	// what generic name/content metas are for.
	for _, p := range parts.props {
		sb.WriteString(`<meta name="`)
		sb.WriteString(escapeAttr(p.name))
		sb.WriteString(`" content="`)
		sb.WriteString(escapeAttr(p.value))
		sb.WriteString(`"/>`)
	}
	if sheet != "" {
		sb.WriteString(`<link rel="stylesheet" type="text/css" href="`)
		sb.WriteString(escapeAttr(sheet))
		sb.WriteString(`"/>`)
	}
	sb.WriteString("</head><body>")
	sb.WriteString(parts.body)
	sb.WriteString("</body></html>")
	return sb.String()
}

// pageNames hands out the book's root-level file names, unique without
// regard to case (an unzipped book may land on a case-insensitive file
// system), and never one ugarit writes itself.
type pageNames map[string]bool

func newPageNames() pageNames {
	return pageNames{"index.xhtml": true, "toc.ncx": true, "content.opf": true}
}

// reserve takes a name the book uses as given (the cover image) and the
// page ugarit derives from it (cover.png → cover.xhtml), refusing one
// that collides with a name already taken.
func (n pageNames) reserve(name string) error {
	stem := strings.TrimSuffix(name, path.Ext(name))
	for _, k := range []string{strings.ToLower(name), strings.ToLower(stem) + ".xhtml"} {
		if n[k] {
			return fmt.Errorf("wtextepub: %q collides with a file the book already has", name)
		}
	}
	n[strings.ToLower(name)] = true
	n[strings.ToLower(stem)+".xhtml"] = true
	return nil
}

// unique returns stem+ext, or stem-2+ext, stem-3+ext… if taken.
func (n pageNames) unique(stem, ext string) string {
	name := stem + ext
	for i := 2; n[strings.ToLower(name)]; i++ {
		name = fmt.Sprintf("%s-%d%s", stem, i, ext)
	}
	n[strings.ToLower(name)] = true
	return name
}

// pageSlug derives a portable file name stem from a document name: accents
// removed, ASCII letters and digits kept (lowercased), anything else
// collapsed to single dashes. "Laços de Família" → "lacos-de-familia".
// ASCII because some readers and zip tools still mangle non-ASCII names.
func pageSlug(name string) string {
	var sb strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// combining mark split off its letter by NFD: dropped
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			sb.WriteRune(r)
			dash = false
		default:
			if !dash && sb.Len() > 0 {
				sb.WriteRune('-')
				dash = true
			}
		}
	}
	s := strings.TrimSuffix(sb.String(), "-")
	if s == "" {
		return "page"
	}
	return s
}

// checkResource validates a caller-supplied resource before it reaches
// the archive: a bare file name (no directories, no climbing out), a
// media type, and content.
func checkResource(r *Resource) error {
	switch {
	case r.Name == "" || r.Name != path.Base(r.Name) || strings.ContainsAny(r.Name, `\/:`) || strings.HasPrefix(r.Name, "."):
		return fmt.Errorf("wtextepub: resource name %q must be a bare file name", r.Name)
	case r.MediaType == "":
		return fmt.Errorf("wtextepub: resource %q has no media type", r.Name)
	case len(r.Data) == 0:
		return fmt.Errorf("wtextepub: resource %q is empty", r.Name)
	}
	return nil
}

// fontPath names an embedded font file inside the book. The index keeps
// subset files of one (style, weight) apart.
func fontPath(f EmbeddedFont, i int) string {
	name := Filename(f.Family) // slug + ".epub"
	name = strings.TrimSuffix(name, ".epub")
	w := strings.ReplaceAll(f.Weight, " ", "-") // variable ranges: "100 900"
	st := strings.ReplaceAll(f.Style, " ", "-") // "oblique 14deg"
	return fmt.Sprintf("fonts/%s-%s-%s-%d.%s", name, w, st, i, fontExt(f.Format))
}

func fontExt(format string) string {
	if format == "" {
		return "woff2"
	}
	return format
}

func fontMime(format string) string {
	switch fontExt(format) {
	case "woff":
		return "font/woff"
	case "ttf":
		return "font/ttf"
	case "otf":
		return "font/otf"
	default:
		return "font/woff2"
	}
}

// fontFaceRule renders the @font-face of one embedded file. Family,
// style and weight came through the wtext store parser (bounded,
// shape-checked); the escaping here is belt and suspenders.
func fontFaceRule(f EmbeddedFont, path string) string {
	fam := strings.ReplaceAll(f.Family, `"`, "")
	urange := ""
	if f.Range != "" {
		urange = " unicode-range: " + f.Range + ";"
	}
	return fmt.Sprintf(
		"@font-face { font-family: %q; font-style: %s; font-weight: %s;%s src: url(%s) format(%q); }\n",
		fam, f.Style, f.Weight, urange, path, fontFormatHint(f.Format))
}

// fontFormatHint is the name CSS gives a font format inside format(…),
// which is not the file extension for the two sfnt flavours: a reader that
// honours the hint skips a source whose hint it does not know, so
// format("ttf") would cost the book its font.
func fontFormatHint(format string) string {
	switch fontExt(format) {
	case "ttf":
		return "truetype"
	case "otf":
		return "opentype"
	default:
		return fontExt(format)
	}
}

// Filename derives a safe download name from the book title: letters and
// digits kept (lowercased), everything else collapsed to single dashes.
func Filename(title string) string {
	var sb strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
			dash = false
			continue
		}
		if !dash && sb.Len() > 0 {
			sb.WriteRune('-')
			dash = true
		}
	}
	name := strings.TrimSuffix(sb.String(), "-")
	if name == "" {
		name = "document"
	}
	return name + ".epub"
}

func authors(a string) []epub30.Author {
	if a == "" {
		return nil
	}
	return []epub30.Author{{Data: a}}
}

func publishers(p string) []string {
	if p == "" {
		return nil
	}
	return []string{p}
}

// nopCloser adapts the in-memory buffer to the io.WriteCloser ugarit
// closes for us.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
