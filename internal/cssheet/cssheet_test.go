//go:build js && wasm

package cssheet

import "testing"

// The Node shim the wasm tests run on has no constructable stylesheets:
// what must hold there is that Supported says so and New refuses, so the
// callers keep their <style> (the real browser path is covered by the
// live demo, which runs under a strict CSP).
func TestUnsupportedRefusesCleanly(t *testing.T) {
	if Supported() {
		t.Skip("this runtime constructs sheets")
	}
	if _, err := New("p{}"); err == nil {
		t.Fatal("New succeeded where sheets are not supported")
	}
}
