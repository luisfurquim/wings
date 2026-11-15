package wtext

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestClassSurvivalAsksClassStays guards a bug that has now happened twice.
//
// Whether an element may KEEP a class has two halves: the class is
// registered, or a preserved document rule selects on it (a hook — the
// `haikai` of `p.haikai`). classStays answers that. classDefined answers a
// different question — "is this a style the user can pick" — and using it to
// decide survival strips the hooks: first in the policy walker, where a
// book's rules loaded and matched nothing, then in the canonicalizer, which
// runs over the whole tree after every native edit and so removed them from
// the entire document on the first keystroke.
//
// The decisions live in browser-only code (they walk the DOM), out of reach
// of a native test and of the Node shim, so this checks the SOURCE: the
// functions allowed to call classDefined are listed, each with the reason
// it is asking about registration and not survival. A new caller fails here
// and has to say which question it is asking.
func TestClassSurvivalAsksClassStays(t *testing.T) {
	allowed := map[string]string{
		"classStays":      "the definition of survival itself",
		"usedClassRules":  "collects the REGISTERED styles to persist; document rules are emitted separately",
		"adoptDocClasses": "a document must not redefine a wt-* utility the toolbar registered",
		"checkClass":      "only a registered style can be applied or removed by name",
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		// Parsed as text, so browser-only files are read on every target.
		file, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "classDefined" {
					return true
				}
				seen[fn.Name.Name] = true
				if _, ok := allowed[fn.Name.Name]; !ok {
					t.Errorf("%s: %s calls classDefined. If it decides whether an element keeps a class, it must call classStays "+
						"(a document rule's hook is not a registered class). If it really asks about registration, add it to the list in this test with the reason.",
						fset.Position(call.Pos()), fn.Name.Name)
				}
				return true
			})
		}
	}
	// The list must not rot: an entry nobody matches is a stale permission.
	var stale []string
	for name := range allowed {
		if !seen[name] {
			stale = append(stale, name)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("functions listed as calling classDefined that no longer do: %v — remove them from the list", stale)
	}
}
