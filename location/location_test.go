//go:build js && wasm

package location

import (
	"errors"
	"syscall/js"
	"testing"
)

func setTop(t *testing.T, body string) {
	t.Helper()
	g := js.Global()
	old := g.Get("Object").Call("getOwnPropertyDescriptor", g, "top")
	g.Get("Function").New(body).Invoke()
	t.Cleanup(func() {
		if old.IsUndefined() {
			g.Get("Reflect").Call("deleteProperty", g, "top")
			return
		}
		g.Get("Object").Call("defineProperty", g, "top", old)
	})
}

func TestGetTopInAFrameOfAnotherOrigin(t *testing.T) {
	// What Chromium does there: top.location is reachable, its href throws.
	setTop(t, `Object.defineProperty(globalThis, "top", { configurable: true, value: { location: {
		get href() { throw new DOMException("Blocked a frame", "SecurityError"); } } } });`)
	if u, err := GetTop(); !errors.Is(err, ErrCrossOrigin) || u != nil {
		t.Fatalf("GetTop = %v, %v; want nil, ErrCrossOrigin", u, err)
	}
}

func TestGetTopSameOrigin(t *testing.T) {
	setTop(t, `Object.defineProperty(globalThis, "top", { configurable: true,
		value: { location: { href: "https://example.test/app?x=1" } } });`)
	u, err := GetTop()
	if err != nil || u.Host != "example.test" || u.Query().Get("x") != "1" {
		t.Fatalf("GetTop = %v, %v", u, err)
	}
}
