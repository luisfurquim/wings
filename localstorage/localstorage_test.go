//go:build js && wasm

package localstorage

import (
	"errors"
	"strings"
	"syscall/js"
	"testing"
)

// install replaces globalThis.localStorage for one test with what
// setup.js returns (it receives nothing and runs as a function body).
func install(t *testing.T, body string) {
	t.Helper()
	g := js.Global()
	old := g.Get("Object").Call("getOwnPropertyDescriptor", g, "localStorage")
	g.Get("Function").New(body).Invoke()
	t.Cleanup(func() {
		if old.IsUndefined() {
			g.Get("Reflect").Call("deleteProperty", g, "localStorage")
			return
		}
		g.Get("Object").Call("defineProperty", g, "localStorage", old)
	})
}

const memStore = `
	const m = new Map();
	const s = {
		getItem: k => m.has(k) ? m.get(k) : null,
		setItem: (k, v) => { if (String(v).length > 20) throw new DOMException("full", "QuotaExceededError"); m.set(k, String(v)); },
		removeItem: k => { m.delete(k); },
		clear: () => m.clear(),
		key: i => [...m.keys()][i] ?? null,
		get length() { return m.size; },
	};
	Object.defineProperty(globalThis, "localStorage", { value: s, configurable: true });`

// A sandboxed frame: reading the property throws. Before this package
// read it through jsguard, the package variable alone ended the program
// at init — no test could even start.
const deniedStore = `
	Object.defineProperty(globalThis, "localStorage", {
		get() { throw new DOMException("denied", "SecurityError"); },
		configurable: true,
	});`

func TestKVWorks(t *testing.T) {
	install(t, memStore)
	kv := NewKV(nil, nil)
	if err := kv.Set("a", "x"); err != nil {
		t.Fatal(err)
	}
	var s string
	if err := kv.Get("a", &s); err != nil || s != "x" {
		t.Fatalf("Get: %q, %v", s, err)
	}
	if ok, n, err := kv.Exists("a"); !ok || n != 1 || err != nil {
		t.Fatalf("Exists: %v %d %v", ok, n, err)
	}
	if err := kv.Del("a"); err != nil {
		t.Fatal(err)
	}
	if err := kv.Get("a", &s); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("after Del: %v", err)
	}
}

func TestKVReportsTheQuota(t *testing.T) {
	install(t, memStore)
	err := NewKV(nil, nil).Set("big", strings.Repeat("x", 100))
	if err == nil || !strings.Contains(err.Error(), "full") {
		t.Fatalf("a refused write returned %v, want the QuotaExceededError", err)
	}
}

func TestNoStorageIsAnErrorNotTheEnd(t *testing.T) {
	install(t, deniedStore)
	kv := NewKV(nil, nil)
	var s string
	for name, err := range map[string]error{
		"Set": kv.Set("a", "x"),
		"Get": kv.Get("a", &s),
		"Del": kv.Del("a"),
	} {
		if !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: err = %v, want ErrUnavailable", name, err)
		}
	}
	if _, _, err := kv.Exists("a"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Exists: err = %v", err)
	}
	ls := New(nil, nil)
	ls.Set("a", "x") // logged, not fatal
	ls.Del("a")
	ls.Clear()
	if ls.Len() != 0 {
		t.Error("Len without storage is not 0")
	}
	if _, ok := ls.Key(0); ok {
		t.Error("Key without storage reported a key")
	}
	if err := ls.Get("a", &s); !errors.Is(err, ErrUnavailable) {
		t.Errorf("LS.Get: %v", err)
	}
}
