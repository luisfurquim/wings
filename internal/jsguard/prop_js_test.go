//go:build js && wasm

package jsguard

import (
	"errors"
	"strings"
	"syscall/js"
	"testing"
)

// hostile builds an object whose "bad" getter and setter throw, like
// localStorage in a sandboxed frame or innerHTML under Trusted Types.
func hostile(t *testing.T) js.Value {
	t.Helper()
	mk := js.Global().Get("Function").New(`
		const o = { good: 7 };
		Object.defineProperty(o, "bad", {
			get() { throw new DOMException("denied", "SecurityError"); },
			set(v) { throw new TypeError("needs TrustedHTML"); },
		});
		Object.defineProperty(o, "fixed", { value: 1, writable: false });
		return o;`)
	return mk.Invoke()
}

func TestGetCatchesAThrowingGetter(t *testing.T) {
	o := hostile(t)
	v, err := Get("o.bad", o, "bad")
	var pe *PanicError
	if !errors.As(err, &pe) || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("err = %v, want a PanicError carrying the DOMException", err)
	}
	if !v.IsUndefined() {
		t.Fatalf("value on failure = %v, want undefined", v)
	}
	// The program is still alive to run this line: the point of the test.
	if v, err := Get("o.good", o, "good"); err != nil || v.Int() != 7 {
		t.Fatalf("plain read: %v, %v", v, err)
	}
}

func TestGetOnANonObject(t *testing.T) {
	if _, err := Get("undefined.x", js.Undefined(), "x"); err == nil {
		t.Fatal("reading a property of undefined did not report")
	}
}

func TestSetCatchesAThrowingSetter(t *testing.T) {
	o := hostile(t)
	if err := Set("o.bad", o, "bad", "<b>"); err == nil || !strings.Contains(err.Error(), "TrustedHTML") {
		t.Fatalf("err = %v, want the setter's TypeError", err)
	}
	if err := Set("o.fixed", o, "fixed", 2); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("read-only property: err = %v, want a refusal", err)
	}
	if err := Set("o.good", o, "good", 8); err != nil || o.Get("good").Int() != 8 {
		t.Fatalf("plain write: %v", err)
	}
}
