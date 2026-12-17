package wtextepub

// Which fonts an export embeds, and what it says about the ones a document
// brought as its own files. Portable, like Build: it reads the registry and
// the persisted document, nothing of the browser, so the whole
// import → export loop is exercised natively.

import (
	"strings"

	"github.com/luisfurquim/wings/wtext"
)

// usedWebFonts collects the installed fonts the document actually uses, as
// embeddable files. Two kinds of font live in the registry and both go out
// the same way, for different reasons: a STORE font, because the store's
// libre catalog is what makes embedding it legitimate; and a font the
// document brought in its own file (wtext.WebFont.FromDocument), because
// the export is only handing that file back to the book it came out of —
// byte for byte, since wtext keeps what the book carried and never subsets
// or converts it. A document font cannot reach any OTHER document: it
// leaves the registry when its document does.
//
// A document uses a font in one of two ways, and both count. The picker
// applies one through its `wt-ff-<id>` class, which shows up in the
// markup. A document that arrived from somewhere else — an imported book
// — names the family in its OWN rules instead (`font-family: "Lobster"`),
// and its font was installed from the store by that name: a book that
// came in with embedded fonts must go back out with them, or a round trip
// through this editor would quietly strip a book of its typography.
//
// A font the APP installed (wtext.WebFont.FromApp) goes out the same way,
// on the app's word that it may: unless the app installed it display-only.
func usedWebFonts(content string) []EmbeddedFont {
	used := fontUsage(content)
	var out []EmbeddedFont
	for _, wf := range wtext.InstalledWebFonts() {
		// An app font installed display-only stays out of the book: the
		// app said its license covers the screen, not redistribution.
		if wf.DisplayOnly || !used(wf.ID, wf.Label) {
			continue
		}
		for _, s := range wf.Sources {
			out = append(out, EmbeddedFont{
				Family: wf.Label, Style: s.Style, Weight: s.Weight,
				Range: s.Range, Format: s.Format, Data: s.Data,
			})
		}
	}
	return out
}

// documentFontReport says what an export does about the fonts the document
// brought as its own files: which ones it puts back into the book, and
// which ones the document expects but this browser does not hold (the
// document was opened somewhere its font files were never stored), so the
// book goes out without them. Both are things a person looking at the
// exported book would otherwise have to guess.
func documentFontReport(content string) (returned, missing []string) {
	used := fontUsage(content)
	have := map[string]bool{}
	for _, wf := range wtext.InstalledWebFonts() {
		have[strings.ToLower(wf.Label)] = true
		if wf.FromDocument && used(wf.ID, wf.Label) {
			returned = append(returned, wf.Label)
		}
	}
	parts, err := splitContent(content)
	if err != nil {
		return returned, nil
	}
	named := map[string]bool{}
	for _, fam := range namedFontFamilies(parts.css) {
		named[strings.ToLower(fam)] = true
	}
	for _, p := range parts.props {
		family, ok := wtext.DocumentFontProperty(strings.TrimPrefix(p.name, docPropPrefix), p.value)
		if !ok {
			continue
		}
		if key := strings.ToLower(family); named[key] && !have[key] {
			missing = append(missing, family)
		}
	}
	return returned, missing
}
