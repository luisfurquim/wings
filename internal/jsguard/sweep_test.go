package jsguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// eachSourceLine calls fn for every non-comment line of every non-test Go
// file in the repository (nested modules included; _work, dot dirs and
// node_modules skipped), with its path relative to the repository root.
func eachSourceLine(t *testing.T, fn func(path string, n int, line string)) {
	t.Helper()
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for i, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			fn(filepath.ToSlash(rel), i+1, line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// throwingRead matches a direct js.Value.Get of a property whose getter
// throws in some browsing context (measured in Chromium: a sandboxed
// frame, a frame of another origin, site data blocked). Read that way, the
// exception ends the wasm program — recover() never sees it — so these
// properties are read only through Get (prop_js.go).
var throwingRead = regexp.MustCompile(
	`\.Get\("(localStorage|sessionStorage|cookie|serviceWorker)"\)` +
		`|\.Get\("(top|parent|opener)"\)\.Get\(`)

func TestThrowingPropertiesAreReadThroughJsguard(t *testing.T) {
	eachSourceLine(t, func(path string, n int, line string) {
		if m := throwingRead.FindString(line); m != "" {
			t.Errorf("%s:%d: %s — read it with jsguard.Get: an exception from this getter ends the wasm program", path, n, m)
		}
	})
}

// cspRefused lists what a strict Content-Security-Policy (no
// 'unsafe-inline', require-trusted-types-for 'script') refuses, each with
// the files allowed to do it and why. wings must run under that policy
// (README, Content Security Policy; the live demo is served with it).
var cspRefused = []struct {
	re      *regexp.Regexp
	why     string
	allowed map[string]bool
	unless  string // a line holding this is the sanctioned form
}{
	{regexp.MustCompile(`\.(Set|Call)\("(innerHTML|outerHTML|insertAdjacentHTML|setHTMLUnsafe)"`),
		"an HTML string throws under Trusted Types; build nodes, or use replaceChildren() to empty",
		nil, ""},
	{regexp.MustCompile(`"parseFromString", [a-zA-Z]`),
		"DOMParser needs a TrustedHTML: pass trustedhtml.Inert(html)",
		nil, "trustedhtml.Inert("},
	{regexp.MustCompile(`"setAttribute", "(style|on[a-z]+)"`),
		"inline style/handlers are refused: use the CSSOM (setStyleAttr, el.style) or addEventListener",
		map[string]bool{"dom.go": true}, ""}, // setStyleAttr's fallback for elements without .style
	{regexp.MustCompile(`"createElement", "style"\)|domCreateStyleNode\(`),
		"a <style> made by script is refused: use internal/cssheet (constructed sheets)",
		map[string]bool{"dom.go": true, "prana.go": true, "skin.go": true, "wtext/editor.go": true}, ""}, // fallbacks where sheets cannot be constructed
}

func TestNothingAStrictCSPRefuses(t *testing.T) {
	eachSourceLine(t, func(path string, n int, line string) {
		for _, r := range cspRefused {
			if r.re.MatchString(line) && !r.allowed[path] && (r.unless == "" || !strings.Contains(line, r.unless)) {
				t.Errorf("%s:%d: %s\n\t%s", path, n, r.why, strings.TrimSpace(line))
			}
		}
	})
}
