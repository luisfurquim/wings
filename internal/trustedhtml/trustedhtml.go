//go:build js && wasm

// Package trustedhtml is the one place where wings turns a string into
// HTML for the browser, through a Trusted Types policy named "wings".
//
// A page whose Content-Security-Policy says
// `require-trusted-types-for 'script'` makes every HTML sink (innerHTML,
// DOMParser.parseFromString, insertAdjacentHTML, …) THROW when handed a
// plain string: only a TrustedHTML, minted by a named policy the page
// allows (`trusted-types wings`), gets through. The policy is the review
// point the page owner relies on, so it has exactly two doors, each with a
// contract its callers must keep:
//
//   - Template: HTML written by the developer and embedded at build time
//     (a component's template). Never runtime data.
//   - Inert: HTML of unknown origin parsed by DOMParser into a document
//     that runs nothing and loads nothing, which the caller then walks
//     and filters before anything reaches the page (w-text's paste and
//     load policy). Never assigned to a live node.
//
// The policy object stays in Go: nothing else can reach it, and the
// browser refuses a second policy of the same name, so no script can
// take the name over once wings created it. Where the browser has no
// Trusted Types, both functions return the string itself.
package trustedhtml

import (
	"sync"
	"syscall/js"

	"github.com/luisfurquim/wings/internal/jsguard"
)

// PolicyName is the name a Content-Security-Policy must allow:
// `trusted-types wings`.
const PolicyName = "wings"

var (
	once   sync.Once
	policy js.Value // undefined: no Trusted Types, or the policy was refused
	failed error
)

// Err reports why the policy could not be created (nil when it was, or
// when the browser has no Trusted Types).
func Err() error {
	ensure()
	return failed
}

func ensure() {
	once.Do(func() {
		tt, err := jsguard.Get("trustedTypes", js.Global(), "trustedTypes")
		if err != nil || tt.Type() != js.TypeObject {
			return
		}
		// createHTML is the global String: an identity that needs neither a
		// Go callback nor new Function (which the same CSP forbids).
		opts := js.Global().Get("Object").New()
		opts.Set("createHTML", js.Global().Get("String"))
		policy, failed = jsguard.Value("trustedTypes.createPolicy", func() js.Value {
			return tt.Call("createPolicy", PolicyName, opts)
		})
	})
}

func mint(html string) any {
	ensure()
	if !policy.Truthy() {
		return html
	}
	v, err := jsguard.Value("policy.createHTML", func() js.Value { return policy.Call("createHTML", html) })
	if err != nil {
		return html
	}
	return v
}

// Template returns html, written by the developer and embedded at build
// time, in the form an HTML sink accepts on this page.
func Template(html string) any { return mint(html) }

// Inert returns html of unknown origin in the form DOMParser accepts on
// this page. The result must only ever be parsed into an inert document.
func Inert(html string) any { return mint(html) }
