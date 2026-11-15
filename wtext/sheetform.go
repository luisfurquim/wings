package wtext

// The persisted form of a document's styles, and how it is read back.
//
// A named style is one definition with two application points — the Word
// split: its character declarations ride a span over an exact range, its
// paragraph declarations mark the blocks touched (see ApplyClass). Inside
// the editor it is therefore RENDERED as two rules, span.name and
// block.name, never as .name.
//
// It used to be PERSISTED as .name { everything }, and that one line meant
// two different things. To the editor reading it back: a named style, split
// as above. To anything else that displays the document — a web page
// showing the saved HTML, an e-reader opening the exported book — plain
// CSS: everything, on whatever element carries the class. So a paragraph
// carrying the class for the paragraph half, with a span over three words
// for the character half, showed the font on three words in the editor and
// on the whole paragraph in a reader (and twice over on the three words,
// font-size: 2em compounding to 4em). The same ambiguity ran the other
// way: a book written against a browser, <p class="title"> with
// .title { font-size: 2em }, came in as a named style and lost the
// character half on its paragraphs.
//
// The persisted form now says what the editor renders:
//
//	span.name { character declarations }
//	p.name, h1.name, … { paragraph declarations }
//
// plus a document property, wtext.styles, listing the named styles — the
// one thing two CSS rules cannot say about themselves ("these two are one
// style the picker can apply"). Reading back:
//
//   - A document WITH the property: the listed names are recombined from
//     their two rules into named styles; every other rule — a plain .name
//     included — is a document rule, kept verbatim and left to the
//     browser, which is exactly what its author wrote it for.
//   - A document WITHOUT it is one this editor saved before the form
//     changed: plain .name rules are named styles, as they always were, so
//     it opens unchanged. It is written back in the new form.
//
// An importer of documents from elsewhere marks them with an empty list
// (EmptyStyleList), which is all it takes for their plain class rules to
// keep browser semantics.
//
// Portable: everything here is string work, tested natively. The js half
// (editor.go) calls it from Content and SetContent.

import (
	"sort"
	"strings"

	"github.com/luisfurquim/wings/epubhtml"
)

const (
	// StyleListProperty is the document property that lists the document's
	// named styles and, by being present, says its style rules are in the
	// split form. It is reserved: SetConfig refuses it, and the editor
	// writes it itself.
	StyleListProperty = "wtext.styles"
	// EmptyStyleList is the property's value for a document with no named
	// styles. An importer sets StyleListProperty to it on a document that
	// did not come from this editor, so that its plain class rules are
	// read as the document's own rules and not as named styles.
	EmptyStyleList = styleListPrefix

	// styleListPrefix versions the value; the names follow, space-separated.
	styleListPrefix = "2:"
)

// encodeStyleList renders the property value for the given style names,
// sorted. Names that would push the value past MaxConfigValueLen are left
// out and returned: their rules still render when read back, as document
// rules, they just are not offered by the picker.
func encodeStyleList(names []string) (value string, left []string) {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	var sb strings.Builder
	sb.WriteString(styleListPrefix)
	first := true
	for _, n := range sorted {
		extra := len(n)
		if !first {
			extra++
		}
		if sb.Len()+extra > MaxConfigValueLen {
			left = append(left, n)
			continue
		}
		if !first {
			sb.WriteByte(' ')
		}
		sb.WriteString(n)
		first = false
	}
	return sb.String(), left
}

// decodeStyleList parses the property value. ok reports that the document
// declares the split form at all; names are the well-formed class names it
// lists. The value comes out of a document — hostile input: bounded by the
// property store already, and every name re-validated here.
func decodeStyleList(value string) (names map[string]bool, ok bool) {
	rest, ok := strings.CutPrefix(value, styleListPrefix)
	if !ok {
		return nil, false
	}
	names = map[string]bool{}
	for _, n := range strings.Fields(rest) {
		if len(names) >= maxDocClasses {
			break
		}
		if epubhtml.ValidClassName(n) == nil {
			names[n] = true
		}
	}
	return names, true
}

// styleRules renders one named style in the persisted split form: the two
// rules the editor itself renders it as, with the block half spelled out
// per block tag — plain type.class selectors, which the oldest reading
// system understands. A half with no declarations is not written.
func styleRules(name, css string) string {
	char, block := epubhtml.SplitCSS(css)
	var sb strings.Builder
	if char != "" {
		sb.WriteString("span.")
		sb.WriteString(name)
		sb.WriteString(" { ")
		sb.WriteString(char)
		sb.WriteString(" }\n")
	}
	if block != "" {
		for i, tag := range epubhtml.BlockList() {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(tag)
			sb.WriteByte('.')
			sb.WriteString(name)
		}
		sb.WriteString(" { ")
		sb.WriteString(block)
		sb.WriteString(" }\n")
	}
	return sb.String()
}

// styleHalf recognizes a selector as one half of a named style in the
// split form: "span.name" is the character half; a comma list in which
// every part is "<block tag>.name", for one and the same name, is the
// paragraph half. The list need not be the current BlockList — a document
// saved when the profile had fewer block tags is still recognized.
func styleHalf(sel string) (name string, char, ok bool) {
	sel = strings.TrimSpace(sel)
	if rest, found := strings.CutPrefix(sel, "span."); found {
		if epubhtml.ValidClassName(rest) != nil {
			return "", false, false
		}
		return rest, true, true
	}
	if !strings.Contains(sel, ".") {
		return "", false, false
	}
	for _, part := range strings.Split(sel, ",") {
		tag, cls, found := strings.Cut(strings.TrimSpace(part), ".")
		if !found || !epubhtml.IsBlock(strings.ToLower(tag)) || epubhtml.ValidClassName(cls) != nil {
			return "", false, false
		}
		if name == "" {
			name = cls
		} else if name != cls {
			return "", false, false
		}
	}
	return name, false, name != ""
}

// sheetItem is one thing a document's sheet turned into: a named style
// (Name set, CSS its declarations) or a document rule kept verbatim.
type sheetItem struct {
	Name string             // named style, when not ""
	CSS  string             // its declarations (character half first)
	Rule epubhtml.SheetRule // document rule, when Name == ""
}

// planSheet decides what each KEPT rule of a document's sheet is, in source
// order. styleList is the raw StyleListProperty value ("" when the
// document has none).
//
// With the property, a named style is recombined from its halves and takes
// the position of the first one; a half arriving later only adds its
// declarations. Without it — a document from before the split form — a
// plain ".name" rule is a named style and everything else a document rule.
func planSheet(rules []epubhtml.SheetRule, styleList string) []sheetItem {
	listed, split := decodeStyleList(styleList)
	var out []sheetItem
	at := map[string]int{} // named style → its index in out
	for _, rule := range rules {
		if !rule.Kept() {
			continue
		}
		if !split {
			if name, plain := strings.CutPrefix(rule.Selector, "."); plain && epubhtml.ValidClassName(name) == nil {
				out = append(out, sheetItem{Name: name, CSS: rule.Decls})
				continue
			}
			out = append(out, sheetItem{Rule: rule})
			continue
		}
		name, char, ok := styleHalf(rule.Selector)
		if !ok || !listed[name] {
			out = append(out, sheetItem{Rule: rule})
			continue
		}
		i, seen := at[name]
		if !seen {
			at[name] = len(out)
			out = append(out, sheetItem{Name: name, CSS: rule.Decls})
			continue
		}
		// Character half first, whichever order the halves came in, so the
		// combined definition does not depend on it.
		if char {
			out[i].CSS = rule.Decls + "; " + out[i].CSS
		} else {
			out[i].CSS = out[i].CSS + "; " + rule.Decls
		}
	}
	return out
}
