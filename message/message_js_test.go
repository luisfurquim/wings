//go:build js && wasm

package message

import (
	"syscall/js"
	"testing"
)

func TestServiceWorkerRefusedIsUndefined(t *testing.T) {
	g := js.Global()
	nav := g.Get("navigator")
	if nav.IsUndefined() {
		g.Set("navigator", js.ValueOf(map[string]any{}))
		t.Cleanup(func() { g.Get("Reflect").Call("deleteProperty", g, "navigator") })
		nav = g.Get("navigator")
	}
	old := g.Get("Object").Call("getOwnPropertyDescriptor", nav, "serviceWorker")
	g.Get("Object").Call("defineProperty", nav, "serviceWorker", g.Get("Function").New(
		`return { configurable: true, get() { throw new DOMException("sandboxed", "SecurityError"); } }`).Invoke())
	t.Cleanup(func() {
		if old.IsUndefined() {
			g.Get("Reflect").Call("deleteProperty", nav, "serviceWorker")
			return
		}
		g.Get("Object").Call("defineProperty", nav, "serviceWorker", old)
	})
	if sw := serviceWorker(); !sw.IsUndefined() {
		t.Fatalf("serviceWorker() = %v, want undefined", sw)
	}
	if _, err := getController(); err == nil {
		t.Fatal("getController without a service worker did not report")
	}
}
