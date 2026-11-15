package wtext

import (
	"reflect"
	"strings"
	"testing"

	"github.com/luisfurquim/wings/epubhtml"
)

func TestStyleRulesSplitForm(t *testing.T) {
	got := styleRules("destaque", "font-size: 2em; text-align: center; color: red")
	char, block := epubhtml.SplitCSS("font-size: 2em; text-align: center; color: red")
	want := "span.destaque { " + char + " }\n" +
		"p.destaque, h1.destaque, h2.destaque, h3.destaque, h4.destaque, h5.destaque, h6.destaque, blockquote.destaque, pre.destaque { " + block + " }\n"
	if got != want {
		t.Errorf("styleRules =\n%s\nwant\n%s", got, want)
	}
	if char == "" || block == "" || strings.Contains(char, "text-align") || strings.Contains(block, "font-size") {
		t.Fatalf("the fixture does not have both halves: %q / %q", char, block)
	}
	// A half with nothing in it is not written.
	if got := styleRules("so-char", "color: red"); strings.Contains(got, "p.so-char") || !strings.HasPrefix(got, "span.so-char {") {
		t.Errorf("character-only style: %q", got)
	}
	if got := styleRules("so-bloco", "text-align: center"); strings.Contains(got, "span.") || !strings.HasPrefix(got, "p.so-bloco, ") {
		t.Errorf("paragraph-only style: %q", got)
	}
}

func TestStyleHalf(t *testing.T) {
	type res struct {
		name string
		char bool
		ok   bool
	}
	cases := map[string]res{
		"span.titulo":                   {"titulo", true, true},
		"p.titulo, h1.titulo":           {"titulo", false, true},
		" p.titulo ,blockquote.titulo ": {"titulo", false, true},
		"P.titulo":                      {"titulo", false, true},
		// Not halves: a document's own selectors that merely look close.
		".titulo":                 {},
		"p.titulo, h1.outro":      {}, // two names
		"p.titulo, span.titulo":   {}, // a span in the block list
		"div.titulo":              {}, // not a block of this profile
		"span.titulo b":           {},
		"span.titulo::first-line": {},
		"p.titulo:hover":          {},
		"p":                       {},
		"span.":                   {},
		"p.a.b":                   {},
	}
	for sel, want := range cases {
		name, char, ok := styleHalf(sel)
		if (res{name, char, ok}) != want {
			t.Errorf("styleHalf(%q) = %q, char=%v, ok=%v; want %+v", sel, name, char, ok, want)
		}
	}
}

func TestStyleListRoundTrip(t *testing.T) {
	value, left := encodeStyleList([]string{"titulo", "corpo", "wt-ff-lobster"})
	if value != "2:corpo titulo wt-ff-lobster" || len(left) != 0 {
		t.Errorf("encode = %q, left %v", value, left)
	}
	names, ok := decodeStyleList(value)
	if !ok || !reflect.DeepEqual(names, map[string]bool{"corpo": true, "titulo": true, "wt-ff-lobster": true}) {
		t.Errorf("decode = %v, %v", names, ok)
	}
	if names, ok := decodeStyleList(EmptyStyleList); !ok || len(names) != 0 {
		t.Errorf("the empty list must still declare the split form: %v, %v", names, ok)
	}
	for _, legacy := range []string{"", "titulo corpo", "1:titulo", " 2:titulo"} {
		if _, ok := decodeStyleList(legacy); ok {
			t.Errorf("decodeStyleList(%q) declared the split form", legacy)
		}
	}
	// Hostile names are dropped one by one.
	names, _ = decodeStyleList(`2:ok "bad" a{b} ../x <i> também-ok`)
	if !names["ok"] || names[`"bad"`] || names["a{b}"] || names["../x"] || names["<i>"] {
		t.Errorf("decode kept a name that is not a class name: %v", names)
	}
	// Too many to fit: the overflow is reported, not silently cut mid-name.
	var many []string
	for i := 0; i < 600; i++ {
		many = append(many, "estilo-com-nome-comprido-"+strings.Repeat("x", 3)+string(rune('a'+i%26))+string(rune('a'+i/26)))
	}
	value, left = encodeStyleList(many)
	if len(value) > MaxConfigValueLen || len(left) == 0 {
		t.Errorf("overflow: value %d bytes, %d left out", len(value), len(left))
	}
	got, _ := decodeStyleList(value)
	if len(got)+len(left) < maxDocClasses && len(got)+len(left) != len(many) {
		t.Errorf("names lost: %d listed + %d left of %d", len(got), len(left), len(many))
	}
}

// sheet parses CSS the way a document load does.
func sheet(css string) []epubhtml.SheetRule { return epubhtml.ParseSheet(css) }

type planned struct{ name, body string }

func planOf(css, list string) []planned {
	var out []planned
	for _, it := range planSheet(sheet(css), list) {
		if it.Name != "" {
			out = append(out, planned{it.Name, it.CSS})
		} else {
			out = append(out, planned{"", it.Rule.Selector + " { " + it.Rule.Decls + " }"})
		}
	}
	return out
}

// TestPlanSheetLegacyDocument: a document saved before the split form has
// no style list, and its plain class rules are named styles exactly as
// they were. Nothing about an old document changes on opening it.
func TestPlanSheetLegacyDocument(t *testing.T) {
	got := planOf(`.titulo { font-size: 2em; text-align: center }
p.haikai { text-indent: 2em }
span.dropcaps { font-size: 3em }`, "")
	want := []planned{
		{"titulo", "font-size: 2em; text-align: center"},
		{"", "p.haikai { text-indent: 2em }"},
		// Without a list, a span rule is the document's own — never a half.
		{"", "span.dropcaps { font-size: 3em }"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("legacy plan = %+v\nwant %+v", got, want)
	}
}

// TestPlanSheetSplitDocument: with the list, the listed names come back as
// one style each from their two rules, in either order, and everything
// else — a plain class rule included — is the document's own rule.
func TestPlanSheetSplitDocument(t *testing.T) {
	css := `.livro { font-size: 2em }
p.haikai { text-indent: 2em }
span.dropcaps { font-size: 3em }
p.titulo, h1.titulo { text-align: center }
span.titulo { font-size: 2em }
span.nota { color: gray }
p.recuo, blockquote.recuo { text-indent: 1em }
span.forasteiro { color: red }`
	got := planOf(css, "2:titulo nota recuo ausente")
	want := []planned{
		{"", ".livro { font-size: 2em }"}, // plain class of a book: browser semantics
		{"", "p.haikai { text-indent: 2em }"},
		{"", "span.dropcaps { font-size: 3em }"},         // not listed: the book's own drop cap
		{"titulo", "font-size: 2em; text-align: center"}, // character half first, though it came second
		{"nota", "color: gray"},
		{"recuo", "text-indent: 1em"},
		{"", "span.forasteiro { color: red }"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("split plan =\n%+v\nwant\n%+v", got, want)
	}
}

// TestSplitFormIsAFixedPoint: write a style in the split form, read it
// back, write it again — the second writing equals the first. The saved
// document must not drift from one save to the next.
func TestSplitFormIsAFixedPoint(t *testing.T) {
	for _, css := range []string{
		"font-size: 2em; text-align: center; color: red; margin-left: 1em",
		"text-align: center; font-family: \"Lobster\", serif",
		"color: red",
		"text-indent: 2em",
	} {
		first := styleRules("x", css)
		items := planSheet(sheet(first), "2:x")
		if len(items) != 1 || items[0].Name != "x" {
			t.Fatalf("%q did not come back as one named style: %+v", css, items)
		}
		// What DefineClass would store.
		stored, err := epubhtml.SanitizeCSS(items[0].CSS)
		if err != nil {
			t.Fatalf("recombined style rejected: %v (%q)", err, items[0].CSS)
		}
		if second := styleRules("x", stored); second != first {
			t.Errorf("not a fixed point for %q:\nfirst  %q\nsecond %q", css, first, second)
		}
		// And nothing was lost between the original and what came back.
		oc, ob := epubhtml.SplitCSS(css)
		rc, rb := epubhtml.SplitCSS(stored)
		if oc != rc || ob != rb {
			t.Errorf("halves changed for %q: %q/%q -> %q/%q", css, oc, ob, rc, rb)
		}
	}
}

func TestStyleListPropertyIsReserved(t *testing.T) {
	core := &fakeCore{}
	if err := core.SetConfig(StyleListProperty, "2:x"); err == nil {
		t.Error("a plugin could write the style list")
	}
}

// FuzzPlanSheet: both inputs come out of a document. Planning must not
// panic, must name only valid class names the list declares, and must
// account for every kept rule exactly once or as a half of a style.
func FuzzPlanSheet(f *testing.F) {
	f.Add("span.a { color: red }\np.a, h1.a { text-align: center }", "2:a")
	f.Add(".a { color: red }", "")
	f.Add("p.a, span.a { color: red } span.a{} span.a { color: blue }", "2:a b")
	f.Add("span.a { color: red }", "2:"+strings.Repeat("a ", 5000))
	f.Fuzz(func(t *testing.T, css, list string) {
		rules := sheet(css)
		kept := 0
		for _, r := range rules {
			if r.Kept() {
				kept++
			}
		}
		listed, split := decodeStyleList(list)
		items := planSheet(rules, list)
		if len(items) > kept {
			t.Fatalf("%d items from %d kept rules", len(items), kept)
		}
		seen := map[string]bool{}
		for _, it := range items {
			if it.Name == "" {
				continue
			}
			if epubhtml.ValidClassName(it.Name) != nil {
				t.Fatalf("named style with an invalid name %q", it.Name)
			}
			if split && !listed[it.Name] {
				t.Fatalf("%q is a named style and the list does not declare it", it.Name)
			}
			if split && seen[it.Name] {
				t.Fatalf("%q planned twice", it.Name)
			}
			seen[it.Name] = true
		}
	})
}
