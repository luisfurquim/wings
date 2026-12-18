package jsguard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// throwingRead matches a direct js.Value.Get of a property whose getter
// throws in some browsing context (measured in Chromium: a sandboxed
// frame, a frame of another origin, site data blocked). Read that way, the
// exception ends the wasm program — recover() never sees it — so these
// properties are read only through Get (prop_js.go).
var throwingRead = regexp.MustCompile(
	`\.Get\("(localStorage|sessionStorage|cookie|serviceWorker)"\)` +
		`|\.Get\("(top|parent|opener)"\)\.Get\(`)

func TestThrowingPropertiesAreReadThroughJsguard(t *testing.T) {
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
		for i, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if m := throwingRead.FindString(line); m != "" {
				t.Errorf("%s:%d: %s — read it with jsguard.Get: an exception from this getter ends the wasm program", path, i+1, m)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
