//go:build js && wasm

// Package cssheet puts CSS on a page through constructable stylesheets
// (new CSSStyleSheet + adoptedStyleSheets) instead of <style> elements.
//
// A page under a strict Content-Security-Policy (`style-src 'self'`, no
// 'unsafe-inline') refuses every <style> a script creates: the element is
// there, the CSS is never applied. A constructed sheet is not inline CSS
// and the policy does not govern it — the browser applies it either way.
// It is also cheaper: one sheet per component, shared by every instance,
// parsed once, where a <style> per instance re-parsed the same text.
//
// Where the browser has no constructable sheets (Safari before 16.4, the
// Node DOM shim the wasm tests run on), Supported reports false and the
// caller keeps its <style>: the page works as before, without the CSP.
package cssheet

import (
	"fmt"
	"sync"
	"syscall/js"

	"github.com/luisfurquim/wings/internal/jsguard"
)

var (
	once      sync.Once
	supported bool
)

// Supported reports whether this browser can construct and adopt sheets.
// Decided once, at first use (not at init: the tests' DOM shim installs
// document after package init).
func Supported() bool {
	once.Do(func() {
		g := js.Global()
		doc := g.Get("document")
		if doc.Type() != js.TypeObject || g.Get("CSSStyleSheet").Type() != js.TypeFunction {
			return
		}
		// Probe the real thing: a constructor that exists but refuses
		// (an old engine, a shim) must count as unsupported.
		err := jsguard.Do("cssheet probe", func() {
			s := g.Get("CSSStyleSheet").New()
			s.Call("replaceSync", "")
			cur := doc.Get("adoptedStyleSheets")
			if cur.Type() != js.TypeObject {
				panic("document.adoptedStyleSheets is missing")
			}
		})
		supported = err == nil
	})
	return supported
}

// New returns a constructed sheet holding css.
func New(css string) (js.Value, error) {
	if !Supported() {
		return js.Undefined(), fmt.Errorf("cssheet: constructable stylesheets are not supported here")
	}
	return jsguard.Value("CSSStyleSheet.replaceSync", func() js.Value {
		s := js.Global().Get("CSSStyleSheet").New()
		s.Call("replaceSync", css)
		return s
	})
}

// Replace swaps the rules of sheet; every root that adopted it follows.
func Replace(sheet js.Value, css string) error {
	return jsguard.Do("CSSStyleSheet.replaceSync", func() { sheet.Call("replaceSync", css) })
}

// Adopt appends sheet to root's adopted sheets (a document or a shadow
// root), after those already there, unless it is already one of them.
// Appending keeps the cascade of insertion order: a sheet adopted later
// wins a tie, as a <style> appended later did.
func Adopt(root, sheet js.Value) error {
	return update(root, "adopt", func(list js.Value) js.Value {
		if list.Call("includes", sheet).Bool() {
			return list
		}
		list.Call("push", sheet)
		return list
	})
}

// Drop removes sheet from root's adopted sheets.
func Drop(root, sheet js.Value) error {
	return update(root, "drop", func(list js.Value) js.Value {
		i := list.Call("indexOf", sheet).Int()
		if i >= 0 {
			list.Call("splice", i, 1)
		}
		return list
	})
}

// update rebuilds the list as a plain array and assigns it back: older
// engines expose adoptedStyleSheets as a frozen array that only accepts a
// whole new value. The assignment throws on a sheet of another document,
// so it goes through jsguard.Set (a throwing setter is not recoverable).
func update(root js.Value, op string, edit func(js.Value) js.Value) error {
	cur, err := jsguard.Get("adoptedStyleSheets", root, "adoptedStyleSheets")
	if err != nil {
		return err
	}
	var list js.Value
	if err := jsguard.Do("cssheet "+op, func() { list = edit(js.Global().Get("Array").Call("from", cur)) }); err != nil {
		return err
	}
	return jsguard.Set("adoptedStyleSheets", root, "adoptedStyleSheets", list)
}
