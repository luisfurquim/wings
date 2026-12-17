package wtextepub

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/luisfurquim/ugarit"
	"github.com/luisfurquim/wings/wtext"
	"golang.org/x/net/html"
)

// The import half: an EPUB file becomes a document the editor can load.
// It is the mirror of Build, and portable for the same reason — the
// parsing lives here, testable natively, while the js half only picks the
// file and hands the result to EditorCore.SetContent.
//
// Everything here treats the file as hostile input. It arrives from
// wherever the user got the book: the zip is bounded before it is read,
// each chapter and stylesheet is bounded as it is read, and NOTHING is
// trusted to be safe by the time it leaves — the string this package
// returns still goes through the editor's own policy walker, which is
// what actually decides what may exist in a document. This package's job
// is to be unable to hand over something ENORMOUS or malformed, not to
// decide what is safe.

// Import bounds. A book is a file from the outside: every dimension of it
// that a hostile author controls has a ceiling here.
const (
	// MaxImportBytes bounds the .epub file itself. Generous, because a
	// legitimate illustrated book with embedded fonts is genuinely large.
	MaxImportBytes = 32 << 20
	// MaxChapters bounds how many documents one book may offer.
	MaxChapters = 2000
	// MaxChapterBytes bounds one chapter's markup.
	MaxChapterBytes = 8 << 20
	// MaxStyleBytes bounds the CSS a chapter may drag in, summed over its
	// own <style> blocks and every stylesheet it links.
	MaxStyleBytes = 256 << 10
	// MaxUnpackedBytes bounds what the archive says it unpacks to, summed
	// over its entries. A 32 MiB zip can declare terabytes: the reads this
	// package performs are individually bounded, but the FIRST reads of an
	// epub are the container, the package document and the navigation, and
	// those happen inside the reader library, out of reach. Refusing the
	// file on its own declaration is the only bound that comes early
	// enough. A lying header still cannot get further than the bounded
	// reads below.
	MaxUnpackedBytes = 256 << 20
	// MaxEntries bounds how many files the archive may hold, so a book made
	// of a million empty entries costs a directory scan and nothing else.
	MaxEntries = 10000
)

var (
	// ErrTooLarge is returned for a file beyond MaxImportBytes — refused
	// whole, before any parsing: the cheapest place to say no.
	ErrTooLarge = errors.New("wtextepub: epub file too large")
	// ErrNoChapters is returned for a book with no readable document.
	ErrNoChapters = errors.New("wtextepub: no readable document in the book")
	// ErrNoSuchChapter is returned when a chapter id names nothing in the
	// book. The id crosses a dialog and comes back as user input, so it is
	// re-checked and never used to reach into the zip unvalidated.
	ErrNoSuchChapter = errors.New("wtextepub: no such chapter")
)

// Chapter is one document a book offers for import. ID is the opaque
// handle to ask for it (the book's own path for it, valid only within the
// Book that issued it); Title is USER DATA, the TOC entry or, failing
// that, the manifest id — never a message id, and never to be resolved
// through a catalog.
type Chapter struct {
	ID    string
	Title string
}

// Book is an opened EPUB. Open reads the whole file (a zip needs random
// access, and this one lives in browser memory anyway); the chapters are
// listed up front and their markup is read only when asked for.
type Book struct {
	rd       ugarit.BookReader
	chapters []Chapter
}

// Open reads an EPUB file and lists the documents it offers.
//
// The chapters are the book's TABLE OF CONTENTS, which is the reading
// order its author declared and the only list with titles a human wrote.
// A book whose TOC resolves to nothing (a bare package, a TOC that names
// no XHTML) falls back to every XHTML document in the manifest, ids for
// titles — degraded, but never empty when there is something to read.
func Open(data []byte) (*Book, error) {
	if len(data) > MaxImportBytes {
		return nil, fmt.Errorf("%w: %d bytes (max %d)", ErrTooLarge, len(data), MaxImportBytes)
	}
	if err := checkArchive(data, MaxUnpackedBytes, MaxEntries); err != nil {
		return nil, err
	}
	rd, err := ugarit.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("wtextepub: opening epub: %w", err)
	}
	b := &Book{rd: rd}
	for title, meta := range rd.Index() {
		if !isDocument(meta.MimeType) {
			continue
		}
		if b.add(title, meta.Path) {
			break
		}
	}
	if len(b.chapters) == 0 {
		for title, meta := range rd.Docs() {
			if !isDocument(meta.MimeType) {
				continue
			}
			if b.add(title, meta.Path) {
				break
			}
		}
	}
	if len(b.chapters) == 0 {
		return nil, ErrNoChapters
	}
	return b, nil
}

// checkArchive reads the zip's central directory — cheap, it is just the
// index — and refuses a file that declares more than it may. This runs
// BEFORE the epub reader opens anything: the point is to fail while the
// only thing anyone has done is read a table of contents.
func checkArchive(data []byte, maxUnpacked uint64, maxEntries int) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("wtextepub: opening epub: %w", err)
	}
	if len(zr.File) > maxEntries {
		return fmt.Errorf("%w: %d entries (max %d)", ErrTooLarge, len(zr.File), maxEntries)
	}
	var total uint64
	for _, f := range zr.File {
		total += f.UncompressedSize64
		if total > maxUnpacked {
			return fmt.Errorf("%w: archive unpacks to more than %d bytes", ErrTooLarge, maxUnpacked)
		}
	}
	return nil
}

// add appends a chapter, reporting whether the ceiling was reached and the
// listing should stop. A duplicate path (a TOC pointing twice into the
// same document, once per fragment) lists once.
func (b *Book) add(title, docPath string) (full bool) {
	if len(b.chapters) >= MaxChapters {
		return true
	}
	for _, c := range b.chapters {
		if c.ID == docPath {
			return false
		}
	}
	if title == "" {
		title = docPath
	}
	b.chapters = append(b.chapters, Chapter{ID: docPath, Title: title})
	return false
}

// Chapters returns what the book offers, in the order it declared.
func (b *Book) Chapters() []Chapter { return b.chapters }

// Document returns the chapter as a document of the shape the editor
// persists (and Content produces): the properties it carries as head
// metas, its style rules as one head <style>, its markup as the body. The
// editor's SetContent is what validates all three — class names, CSS
// declarations, property keys, every element and attribute of the body —
// so a chapter that arrives full of things a document may not hold simply
// loses them there.
func (b *Book) Document(id string) (string, error) {
	doc, _, err := b.document(id)
	return doc, err
}

// document is Document plus the @font-face rules the chapter's CSS
// declares, each with the files its src names resolved to paths inside the
// book. The paths are resolved HERE because this is the last point that
// knows where each piece of CSS came from: a url() is relative to the
// stylesheet that wrote it, and once the sheets are concatenated into the
// document's single <style> that origin is gone.
func (b *Book) document(id string) (string, []bookFontFace, error) {
	if !b.has(id) {
		return "", nil, fmt.Errorf("%w: %q", ErrNoSuchChapter, id)
	}
	raw, err := b.read(id, MaxChapterBytes)
	if err != nil {
		return "", nil, err
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return "", nil, fmt.Errorf("wtextepub: parsing %s: %w", id, err)
	}

	var (
		sb    strings.Builder
		css   strings.Builder
		props []prop
		body  *html.Node
		links []string
		faces []bookFontFace
	)
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "style":
				if n.FirstChild != nil {
					appendCSS(&css, n.FirstChild.Data)
					faces = appendFontFaces(faces, n.FirstChild.Data, id)
				}
				return
			case "link":
				if href, ok := styleHref(n); ok {
					links = append(links, href)
				}
				return
			case "meta":
				if name, value, ok := docProp(n); ok {
					props = append(props, prop{name, value})
				}
				return
			case "body":
				body = n
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	// Linked stylesheets are read from the book itself; a href pointing
	// anywhere else (an absolute URL, a path climbing out of the archive)
	// names something this file does not contain, and importing does not
	// go to the network.
	for _, href := range links {
		target, ok := resolveHref(id, href)
		if !ok {
			continue
		}
		sheet, err := b.read(target, MaxStyleBytes)
		if err != nil {
			continue // a missing or oversized stylesheet costs formatting, not the import
		}
		appendCSS(&css, string(sheet))
		faces = appendFontFaces(faces, string(sheet), target)
	}

	// A document that does not say which of its rules are named styles of
	// this editor did not come from it (or came from a version that wrote
	// plain ".name" rules, which every reader has been showing with plain
	// CSS meaning). Either way its sheet means what a browser says it
	// means, and marking it with an empty style list is what tells the
	// editor so: a plain ".title" rule then styles the paragraph that
	// carries the class, as its author intended, instead of becoming a
	// named style whose character half only reaches spans.
	marked := false
	for _, p := range props {
		if p.name == docPropPrefix+wtext.StyleListProperty {
			marked = true
			break
		}
	}
	if !marked {
		props = append(props, prop{docPropPrefix + wtext.StyleListProperty, wtext.EmptyStyleList})
	}

	sb.WriteString("<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"/>")
	for _, p := range props {
		sb.WriteString(`<meta name="`)
		sb.WriteString(escapeAttr(p.name))
		sb.WriteString(`" content="`)
		sb.WriteString(escapeAttr(p.value))
		sb.WriteString(`"/>`)
	}
	if css.Len() > 0 {
		sb.WriteString("<style>\n")
		sb.WriteString(css.String())
		sb.WriteString("</style>")
	}
	sb.WriteString("</head><body>")
	if body != nil {
		sb.WriteString(xhtmlBody(body))
	}
	sb.WriteString("</body></html>")
	return sb.String(), faces, nil
}

// importAction is the menu action: open the book, and load a document
// from it into the editor.
//
// Two things can make this a question rather than an act, and they are
// asked as ONE (a decision raised from inside Resume does not chain):
// WHICH document, when the book offers several, and WHETHER to discard
// what the editor currently holds, since a content load clears the undo
// stack and the old document is not coming back. When the book has a
// single document and the editor is empty, there is nothing to ask.
//
// The answer is never remembered: "which chapter" means nothing in the
// next book, and remembering "yes, replace" would silently discard a
// document the user was working on.
func importAction(core wtext.EditorCore, data []byte) error {
	book, err := Open(data)
	if err != nil {
		return err
	}
	load := func(core wtext.EditorCore, id string) error {
		doc, faces, err := book.document(id)
		if err != nil {
			return err
		}
		if err := core.SetContent(doc); err != nil {
			return err
		}
		// After the load, never before: SetContent replaces the document's
		// properties, and a font remembered into the OLD document would go
		// with it.
		requestFonts(core, doc, book.fontFiles(faces))
		return nil
	}
	chapters := book.Chapters()
	occupied := strings.TrimSpace(core.DocText()) != ""
	if len(chapters) == 1 && !occupied {
		return load(core, chapters[0].ID)
	}

	d := &wtext.PendingDecision{
		Title:  "wtext-epub-import",
		Resume: load,
	}
	if len(chapters) == 1 {
		d.Message = "wtext-epub-import-replace"
		d.Detail = []string{chapters[0].Title}
		d.Options = []wtext.DecisionOption{
			{Value: chapters[0].ID, Label: "wtext-epub-import-open"},
		}
		return d
	}
	d.Message = "wtext-epub-import-pick"
	if occupied {
		d.Message = "wtext-epub-import-pick-replace"
	}
	for _, c := range chapters {
		// Text, not Label: a chapter title is the book's words, not ours,
		// and must not be looked up in the app's catalog.
		d.Options = append(d.Options, wtext.DecisionOption{Value: c.ID, Text: c.Title})
	}
	return d
}

// maxDocumentFonts bounds how many families one imported document may ask
// the stores about — each is a network round trip.
const maxDocumentFonts = 16

// requestFonts installs the fonts the imported document carried embedded.
//
// The book's own files come first: files holds, per family, the font files
// found inside the book that are worth handing to the browser (fontFiles),
// and wtext.AddDocumentFontData installs them as fonts that BELONG to this
// document — gone when another is loaded, never offered to a style library,
// put back unchanged by the export. A book goes on looking like itself even
// when its face exists in no catalog.
//
// The book's files win even over a store copy of the same family — one
// already installed, or one the document remembers by URL (a book this
// editor exported carries both). Whoever built the book chose to put the
// bytes in it, and that is what makes it read the same with no network.
//
// The stores are the fallback, asked by family name, for a family the book
// declares without a usable file: an obfuscated font, a file that is not a
// font, one over the size bound.
//
// Either way the outcome is logged. A family nobody could provide leaves
// the text in its fallback font, and saying so out loud is the whole
// difference between a fallback and a mystery.
func requestFonts(core wtext.EditorCore, doc string, files bookFonts) {
	parts, err := splitContent(doc)
	if err != nil {
		return
	}
	installed := map[string]bool{}
	byApp := map[string]bool{}
	for _, wf := range wtext.InstalledWebFonts() {
		installed[strings.ToLower(wf.Label)] = true
		if wf.FromApp {
			byApp[strings.ToLower(wf.Label)] = true
		}
	}
	asked := 0
	askStore := func(name string) {
		if asked >= maxDocumentFonts {
			G.Logf(1, "wtextepub: import asks the stores for at most %d fonts; %q keeps its fallback\n",
				maxDocumentFonts, name)
			return
		}
		asked++
		wtext.AddDocumentFont(core, name, func(err error) {
			if err != nil {
				// "The stores could not provide it" — not "it does not
				// exist": a store answers an unknown family with an error
				// response, which reaches us as a failed request, and so does
				// a network that is simply down. The name is what the reader
				// needs either way, since a book's @font-face often names its
				// face something the catalog never called it.
				G.Logf(1, "wtextepub: the book embeds %q and no font store could provide it (%v); that text keeps its fallback font\n",
					name, err)
				return
			}
			G.Logf(1, "wtextepub: the book embeds %q; installed the stores' copy of it\n", name)
		})
	}
	for _, family := range embeddedFontFamilies(parts.css) {
		// Provenance first, whichever way this font arrives: installed
		// already, arriving from the document's own store URL as the
		// content load runs, from the book's files or by name below.
		wtext.MarkDocumentFont(family)
		key := strings.ToLower(family)
		name := family
		if byApp[key] {
			// The app installed this family itself, and the app wins: the
			// book's file and the stores are not asked.
			G.Logf(1, "wtextepub: the book embeds %q; the app provides that font, so the book's own file is not used\n", name)
			continue
		}
		faces := files.faces[key]
		if len(faces) == 0 && installed[key] {
			continue // no file to offer, and the picker already holds the family
		}
		installed[key] = true
		if len(faces) == 0 {
			if why := files.refused[key]; why != "" {
				G.Logf(1, "wtextepub: the book's own file for %q cannot be used (%s); asking the font stores instead\n", name, why)
			}
			askStore(name)
			continue
		}
		wtext.AddDocumentFontData(core, name, faces, func(err error) {
			if err != nil {
				G.Logf(1, "wtextepub: the book's own font %q was not installed (%v); asking the font stores instead\n", name, err)
				askStore(name)
				return
			}
			G.Logf(1, "wtextepub: the book embeds %q; installed its own font file(s), which belong to this document only\n", name)
		})
	}
}

// bookFontFace is one @font-face of a chapter's CSS: the family it
// declares, its descriptors as written, and the files its src lists,
// already resolved to paths inside the book (in the order written).
type bookFontFace struct {
	family, style, weight, urange string
	paths                         []string
}

// bookFonts is what a chapter's @font-face rules yielded once the files
// were read: per family (lowercased), the faces worth installing, and for a
// family that yielded none, why not.
type bookFonts struct {
	faces   map[string][]wtext.WebFontSource
	refused map[string]string
}

// maxFontSrcs bounds the url() entries considered per @font-face.
const maxFontSrcs = 4

// maxFontFaceRules bounds the @font-face rules read from one chapter's CSS:
// room for every face the app allows a document (wtext.MaxDocFontFaces,
// which the app may have raised) plus as many again that turn out
// unusable, and never fewer than the families the stores may be asked for.
func maxFontFaceRules() int {
	return max(2*wtext.MaxDocFontFaces(), maxDocumentFonts*4)
}

var (
	fontSrcRE        = regexp.MustCompile(`(?is)(?:^|[;\s])src\s*:\s*([^;}]+)`)
	fontURLRE        = regexp.MustCompile(`(?is)url\(\s*(?:"([^"]*)"|'([^']*)'|([^)\s"']*))\s*\)`)
	fontStyleDeclRE  = regexp.MustCompile(`(?is)font-style\s*:\s*([^;}]+)`)
	fontWeightDeclRE = regexp.MustCompile(`(?is)font-weight\s*:\s*([^;}]+)`)
	uniRangeDeclRE   = regexp.MustCompile(`(?is)unicode-range\s*:\s*([^;}]+)`)
)

// appendFontFaces reads the @font-face rules of one piece of CSS. base is
// the book path of the file that CONTAINS the CSS — a stylesheet, or the
// chapter itself for an inline <style> — which is what its url() values
// are relative to. A url that does not resolve to a plain path inside the
// archive (an absolute URL, a data: URI, a climb out of the root) is
// dropped by resolveHref: importing does not go to the network, and a
// font is read from the book or not at all.
func appendFontFaces(faces []bookFontFace, css, base string) []bookFontFace {
	limit := maxFontFaceRules()
	for _, block := range fontFaceRE.FindAllStringSubmatch(css, limit) {
		if len(faces) >= limit {
			break
		}
		decl := fontFamilyRE.FindStringSubmatch(block[1])
		if decl == nil {
			continue
		}
		names := familyValues(decl[1])
		if len(names) == 0 || isGenericFamily(names[0]) {
			continue
		}
		face := bookFontFace{family: names[0]}
		if m := fontStyleDeclRE.FindStringSubmatch(block[1]); m != nil {
			face.style = strings.TrimSpace(m[1])
		}
		if m := fontWeightDeclRE.FindStringSubmatch(block[1]); m != nil {
			face.weight = strings.TrimSpace(m[1])
		}
		if m := uniRangeDeclRE.FindStringSubmatch(block[1]); m != nil {
			face.urange = strings.TrimSpace(m[1])
		}
		for _, src := range fontSrcRE.FindAllStringSubmatch(block[1], maxFontSrcs) {
			for _, u := range fontURLRE.FindAllStringSubmatch(src[1], maxFontSrcs) {
				if len(face.paths) >= maxFontSrcs {
					break
				}
				href := u[1] + u[2] + u[3] // exactly one alternative matched
				if p, ok := resolveHref(base, href); ok {
					face.paths = append(face.paths, p)
				}
			}
		}
		faces = append(faces, face)
	}
	return faces
}

// fontFiles reads the files the @font-face rules name and keeps the ones
// that are fonts: recognized by magic number (never by extension or by the
// media type the manifest claims) and within wtext.MaxDocFontFileLen. For
// each face the first usable file of its src list wins. Everything is
// bounded — the faces kept, the distinct files read — and each file is
// read once however many rules point at it.
//
// What this does NOT do is judge the font. The bytes go to the browser's
// font sanitizer through wtext.AddDocumentFontData, which has the last
// word; and an obfuscated font (common in commercial EPUBs — the first
// bytes are scrambled on purpose) simply fails the magic number here and
// falls back to the stores, like before.
func (b *Book) fontFiles(faces []bookFontFace) bookFonts {
	out := bookFonts{faces: map[string][]wtext.WebFontSource{}, refused: map[string]string{}}
	type fileResult struct {
		data []byte
		why  string
	}
	read := map[string]fileResult{}
	kept := 0
	// Both bounds follow the app's setting: the faces kept, and the
	// distinct files pulled out of the archive looking for them. Each read
	// is itself bounded (wtext.MaxDocFontFileLen), so this caps the work a
	// book made of @font-face rules pointing at junk can cause.
	maxFaces := wtext.MaxDocFontFaces()
	maxReads := 2 * maxFaces
	for _, face := range faces {
		key := strings.ToLower(face.family)
		if kept >= maxFaces {
			if len(out.faces[key]) == 0 {
				out.refused[key] = fmt.Sprintf("this editor accepts %d font files per document", maxFaces)
			}
			continue
		}
		if len(face.paths) == 0 {
			if len(out.faces[key]) == 0 {
				out.refused[key] = "its @font-face names no file inside the book"
			}
			continue
		}
		for _, p := range face.paths {
			res, done := read[p]
			if !done {
				if len(read) >= maxReads {
					res = fileResult{why: "too many font files to look at"}
				} else {
					data, err := b.read(p, wtext.MaxDocFontFileLen)
					switch {
					case err != nil:
						res = fileResult{why: err.Error()}
					default:
						if _, ok := wtext.SniffFontFormat(data); ok {
							res = fileResult{data: data}
						} else {
							res = fileResult{why: p + " is not a font file this editor recognizes (it may be obfuscated)"}
						}
					}
					read[p] = res
				}
			}
			if res.data == nil {
				if len(out.faces[key]) == 0 {
					out.refused[key] = res.why
				}
				continue
			}
			out.faces[key] = append(out.faces[key], wtext.WebFontSource{
				Style: face.style, Weight: face.weight, Range: face.urange, Data: res.data,
			})
			delete(out.refused, key)
			kept++
			break
		}
	}
	return out
}

// fontUsage reports, for a persisted document, whether an installed font
// is one the document uses — by the picker's class or by the family name
// in the document's own rules.
//
// This is what keeps a book's typography across save/load/save/load: the
// rules a document carries name the family, the import re-adopts those
// rules and the export sees the name again, so every cycle reaches the
// same conclusion from the DOCUMENT, never from session state. Provenance
// (WebFont.Embedded) deliberately plays no part: a flag that decided this
// would have to survive every round trip, and the first one it did not
// survive would silently strip the book.
func fontUsage(content string) func(id, label string) bool {
	named := map[string]bool{}
	if parts, err := splitContent(content); err == nil {
		for _, fam := range namedFontFamilies(parts.css) {
			named[strings.ToLower(fam)] = true
		}
	}
	return func(id, label string) bool {
		return strings.Contains(content, "wt-ff-"+id) || named[strings.ToLower(label)]
	}
}

// fontFaceRE matches an @font-face block; fontFamilyRE, a font-family
// declaration's value. RE2 is linear-time and the CSS is already bounded
// (MaxStyleBytes), so neither can be made to run away.
var (
	fontFaceRE   = regexp.MustCompile(`(?is)@font-face\s*\{([^}]*)\}`)
	fontFamilyRE = regexp.MustCompile(`(?is)font-family\s*:\s*([^;}]+)`)
)

// embeddedFontFamilies returns the families an @font-face in css declares
// — what the document carries embedded — deduplicated, in order.
func embeddedFontFamilies(css string) []string {
	var out []string
	seen := map[string]bool{}
	for _, block := range fontFaceRE.FindAllStringSubmatch(css, maxDocumentFonts*4) {
		decl := fontFamilyRE.FindStringSubmatch(block[1])
		if decl == nil {
			continue // an @font-face with no family names nothing
		}
		for _, fam := range familyValues(decl[1]) {
			if isGenericFamily(fam) {
				continue // the browser has these; no store does
			}
			if key := strings.ToLower(fam); !seen[key] {
				seen[key] = true
				out = append(out, fam)
			}
		}
	}
	return out
}

// namedFontFamilies returns every family any rule in css names — how the
// exporter learns which installed fonts the document actually uses when
// it names them directly (an imported book's own rules) instead of
// through the picker's wt-ff-<id> class.
func namedFontFamilies(css string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range fontFamilyRE.FindAllStringSubmatch(css, -1) {
		for _, fam := range familyValues(m[1]) {
			if key := strings.ToLower(fam); !seen[key] {
				seen[key] = true
				out = append(out, fam)
			}
		}
	}
	return out
}

// genericFamilies are the families the browser resolves by itself. They
// are legitimate values, and no store has any of them.
var genericFamilies = map[string]bool{
	"serif": true, "sans-serif": true, "monospace": true, "cursive": true,
	"fantasy": true, "system-ui": true, "ui-serif": true, "ui-sans-serif": true,
	"ui-monospace": true, "ui-rounded": true, "math": true, "emoji": true,
	"fangsong": true, "inherit": true, "initial": true, "unset": true, "revert": true,
}

func isGenericFamily(name string) bool { return genericFamilies[strings.ToLower(name)] }

// familyValues splits a font-family value into its names, unquoted and
// trimmed.
func familyValues(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, `"'`)
		part = strings.TrimSpace(part)
		if part != "" && len(part) <= 128 {
			out = append(out, part)
		}
	}
	return out
}

// has reports whether id names a chapter of THIS book. The id makes a
// round trip through the widget's dialog and comes back as user input:
// it is checked against the list this book issued before it reaches the
// archive, so nothing else in the zip is addressable through it.
func (b *Book) has(id string) bool {
	for _, c := range b.chapters {
		if c.ID == id {
			return true
		}
	}
	return false
}

// read pulls one file out of the book, refusing to hold more than max
// bytes of it — a zip entry declares its size, and a declaration is not a
// promise. The extra byte read past the limit is how the overflow is
// detected without trusting the header.
func (b *Book) read(docPath string, max int) ([]byte, error) {
	r, err := b.rd.DocReader(docPath)
	if err != nil {
		return nil, fmt.Errorf("wtextepub: reading %s: %w", docPath, err)
	}
	data, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return nil, fmt.Errorf("wtextepub: reading %s: %w", docPath, err)
	}
	if len(data) > max {
		return nil, fmt.Errorf("%w: %s beyond %d bytes", ErrTooLarge, docPath, max)
	}
	return data, nil
}

// appendCSS accumulates stylesheet text up to MaxStyleBytes, truncating at
// the ceiling rather than dropping what came before: the editor validates
// each rule it can parse and ignores the rest, so a cut sheet degrades to
// fewer styles, never to a broken document.
func appendCSS(css *strings.Builder, text string) {
	room := MaxStyleBytes - css.Len()
	if room <= 0 {
		return
	}
	if len(text) > room {
		text = text[:room]
	}
	css.WriteString(text)
	css.WriteString("\n")
}

// isDocument reports whether a manifest media type is a content document.
// Anything else in the manifest — images, fonts, stylesheets, the audio of
// a read-along — is not something the editor can open.
func isDocument(mime string) bool {
	mime, _, _ = strings.Cut(mime, ";")
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "application/xhtml+xml", "text/html":
		return true
	}
	return false
}

// styleHref returns the href of a <link rel="stylesheet">.
func styleHref(n *html.Node) (string, bool) {
	var rel, href, typ string
	for _, a := range n.Attr {
		switch strings.ToLower(a.Key) {
		case "rel":
			rel = strings.ToLower(a.Val)
		case "href":
			href = a.Val
		case "type":
			typ = strings.ToLower(a.Val)
		}
	}
	if href == "" {
		return "", false
	}
	if !strings.Contains(rel, "stylesheet") && typ != "text/css" {
		return "", false
	}
	return href, true
}

// resolveHref turns a chapter-relative href into the book-relative path
// the reader takes. It refuses anything that is not a plain relative path
// inside the archive: an absolute URL (the network), a fragment or query
// (not a file), a path climbing above the root (the classic zip traversal
// — which the reader would not find anyway, and which has no business
// being asked for).
func resolveHref(docPath, href string) (string, bool) {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") {
		return "", false
	}
	u, err := url.Parse(href)
	if err != nil || u.IsAbs() || u.Host != "" || u.Opaque != "" {
		return "", false
	}
	p := u.Path
	if p == "" {
		return "", false
	}
	if !strings.HasPrefix(p, "/") {
		p = path.Join(path.Dir(docPath), p)
	}
	p = path.Clean(strings.TrimPrefix(p, "/"))
	if p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}
