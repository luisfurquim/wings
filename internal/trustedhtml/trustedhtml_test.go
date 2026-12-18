//go:build js && wasm

package trustedhtml

import (
	"strings"
	"sync"
	"syscall/js"
	"testing"
)

// fresh forgets the policy and installs body (a function body that sets
// up globalThis.trustedTypes), removing it after the test.
func fresh(t *testing.T, body string) {
	t.Helper()
	once, policy, failed = sync.Once{}, js.Undefined(), nil
	if body != "" {
		js.Global().Get("Function").New(body).Invoke()
	}
	t.Cleanup(func() {
		js.Global().Get("Reflect").Call("deleteProperty", js.Global(), "trustedTypes")
		once, policy, failed = sync.Once{}, js.Undefined(), nil
	})
}

func TestWithoutTrustedTypesTheStringPasses(t *testing.T) {
	fresh(t, "")
	if got, ok := Template("<b>x</b>").(string); !ok || got != "<b>x</b>" {
		t.Fatalf("Template = %v, want the string itself", got)
	}
	if Err() != nil {
		t.Fatalf("Err = %v without Trusted Types", Err())
	}
}

// A stand-in for the browser: createPolicy records the name and wraps
// what createHTML returns, as TrustedHTML does.
const fakeTT = `
	globalThis.trustedTypes = {
		names: [],
		createPolicy(name, o) {
			if (this.names.includes(name)) throw new TypeError("Policy with name \"" + name + "\" already exists.");
			this.names.push(name);
			return { createHTML: s => ({ trusted: o.createHTML(s) }) };
		},
	};`

func TestThePolicyIsNamedWingsAndIsAnIdentity(t *testing.T) {
	fresh(t, fakeTT)
	v, ok := Template("<p>a</p>").(js.Value)
	if !ok || v.Get("trusted").String() != "<p>a</p>" {
		t.Fatalf("Template did not go through the policy: %v", v)
	}
	if n := js.Global().Get("trustedTypes").Get("names"); n.Length() != 1 || n.Index(0).String() != PolicyName {
		t.Fatalf("policies created: %v, want exactly [%q]", n, PolicyName)
	}
	if w, _ := Inert("<i>b</i>").(js.Value); w.Get("trusted").String() != "<i>b</i>" {
		t.Fatal("Inert did not go through the same policy")
	}
}

func TestARefusedPolicyIsReported(t *testing.T) {
	// The page's CSP does not list "wings" (or someone took the name):
	// createPolicy throws. wings must say so, not die.
	fresh(t, `globalThis.trustedTypes = { createPolicy(n) { throw new TypeError("Policy \"" + n + "\" disallowed."); } };`)
	if _, ok := Template("<b>x</b>").(string); !ok {
		t.Fatal("without a policy Template must hand back the plain string")
	}
	if err := Err(); err == nil || !strings.Contains(err.Error(), "disallowed") {
		t.Fatalf("Err = %v, want the browser's refusal", err)
	}
}
