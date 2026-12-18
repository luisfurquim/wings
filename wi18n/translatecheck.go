//go:build js && wasm

package wi18n

import (
	"sort"
	"strconv"
	"syscall/js"

	"github.com/luisfurquim/wings"
)

// TranslateCheck mode constants.
const (
	TranslateCheckNone      byte = iota // no enforcement (default)
	TranslateCheckHighlight             // mark unrevised nodes with inline style
	TranslateCheckHold                  // block rendering entirely
)

var (
	translateCheckMode byte
	unrevisedIdx       map[int]bool // set of catalog indices not yet human-revised
)

// SetTranslateCheck installs the translation-review enforcement mode.
// Must be called before wi18n's init goroutine finishes (i.e., from an init()
// in a package that imports wi18n, or from main() before any await on InitWG).
func SetTranslateCheck(mode byte) {
	translateCheckMode = mode
}

// applyTranslateCheck is called by loadAndInstall after the bundle is ready.
// Returns true only in Hold mode when unrevised entries exist — the caller
// must NOT call wings.InitWG.Done() in that case.
func applyTranslateCheck(bundle *localeBundle) (blocked bool) {
	switch translateCheckMode {
	case TranslateCheckNone:
		return false
	case TranslateCheckHighlight:
		updateHighlightSet(bundle)
		installNodeAnnotator()
		return false
	case TranslateCheckHold:
		updateHighlightSet(bundle)
		if len(unrevisedIdx) == 0 {
			return false
		}
		injectIcarusScreen(bundle)
		return true
	}
	return false
}

// updateHighlightSet rebuilds unrevisedIdx from the bundle's revised flags.
func updateHighlightSet(bundle *localeBundle) {
	m := make(map[int]bool, len(bundle.revised))
	for i, rev := range bundle.revised {
		if !rev {
			m[i] = true
		}
	}
	unrevisedIdx = m
}

// installNodeAnnotator sets wings.NodeAnnotator to mark unrevised DOM nodes
// with an inline style (yellow outline). Any subsequent edit by the translator
// in wlate that flips Revised=true will remove the entry from unrevisedIdx,
// so a retranslation cycle clears the marker automatically.
func installNodeAnnotator() {
	wings.NodeAnnotator = func(rawIndex string, node js.Value) {
		idx, err := strconv.Atoi(rawIndex)
		if err != nil {
			return
		}
		style := node.Get("style")
		if style.IsUndefined() || style.IsNull() {
			return
		}
		if unrevisedIdx[idx] {
			style.Call("setProperty", "outline", "2px solid #f5a623", "important")
			style.Call("setProperty", "background-color", "rgba(245,166,35,0.12)", "important")
		} else {
			style.Call("removeProperty", "outline")
			style.Call("removeProperty", "background-color")
		}
	}
}

// injectIcarusScreen injects a full-viewport WINGS "Flight of Icarus" overlay
// into document.body. The page behind it is blocked; no dismiss button exists.
//
// Built node by node, with styles set through the CSSOM: a page under a
// strict Content-Security-Policy refuses both an HTML string
// (insertAdjacentHTML, under Trusted Types) and style="" attributes, and
// this screen exists precisely to be seen. Catalog text goes in as
// textContent, never parsed.
func injectIcarusScreen(bundle *localeBundle) {
	doc := wings.JSGlobal().Get("document")
	el := func(tag, css string) js.Value {
		e := doc.Call("createElement", tag)
		e.Get("style").Set("cssText", css)
		return e
	}
	text := func(tag, css, s string) js.Value {
		e := el(tag, css)
		e.Set("textContent", s)
		return e
	}

	screen := el("div", "position:fixed;inset:0;z-index:2147483647;background:#0a0a1a;color:#e8e8ff;font-family:monospace;display:flex;flex-direction:column;align-items:center;justify-content:center;overflow:auto;padding:2rem;box-sizing:border-box")
	screen.Set("id", "wings-icarus-screen")

	// SVG wings logo (minimalist feather silhouette)
	const svgNS = "http://www.w3.org/2000/svg"
	svg := doc.Call("createElementNS", svgNS, "svg")
	for k, v := range map[string]string{"width": "96", "height": "96", "viewBox": "0 0 96 96", "fill": "none"} {
		svg.Call("setAttribute", k, v)
	}
	svg.Get("style").Set("cssText", "margin-bottom:1.5rem")
	for _, p := range [][2]string{
		{"M48 80 C20 60 4 36 12 16 C28 32 40 48 48 80Z", "#4a90d9"},
		{"M48 80 C76 60 92 36 84 16 C68 32 56 48 48 80Z", "#357abd"},
	} {
		path := doc.Call("createElementNS", svgNS, "path")
		path.Call("setAttribute", "d", p[0])
		path.Call("setAttribute", "fill", p[1])
		path.Call("setAttribute", "opacity", "0.85")
		svg.Call("appendChild", path)
	}
	dot := doc.Call("createElementNS", svgNS, "circle")
	for k, v := range map[string]string{"cx": "48", "cy": "14", "r": "6", "fill": "#f5a623"} {
		dot.Call("setAttribute", k, v)
	}
	svg.Call("appendChild", dot)
	screen.Call("appendChild", svg)

	screen.Call("appendChild", text("div", "font-size:1.6rem;font-weight:bold;letter-spacing:.1em;color:#f5a623;margin-bottom:.5rem", "WINGS"))
	screen.Call("appendChild", text("div", "font-size:.9rem;color:#8888aa;margin-bottom:2rem;letter-spacing:.05em", "WEB IN GO SPHERE"))
	screen.Call("appendChild", text("div", "font-size:1.1rem;color:#ff6b6b;margin-bottom:.4rem;font-weight:bold", "\u2708 Flight of Icarus"))
	msg := el("div", "font-size:.85rem;color:#aaaacc;margin-bottom:2rem;text-align:center;max-width:36rem")
	msg.Call("append", "This build contains unrevised machine translations.", doc.Call("createElement", "br"), "All entries must be reviewed before deployment.")
	screen.Call("appendChild", msg)

	// Table of unrevised entries, in index order
	box := el("div", "background:#11112a;border:1px solid #334;border-radius:6px;padding:1rem;max-width:56rem;width:100%;max-height:40vh;overflow-y:auto")
	table := el("table", "border-collapse:collapse;width:100%;font-size:.8rem")
	head := doc.Call("createElement", "tr")
	for _, h := range []string{"Index", "Content"} {
		head.Call("appendChild", text("th", "text-align:left;padding:.3rem .6rem;color:#8888cc;border-bottom:1px solid #334", h))
	}
	thead := doc.Call("createElement", "thead")
	thead.Call("appendChild", head)
	table.Call("appendChild", thead)
	tbody := doc.Call("createElement", "tbody")
	idxs := make([]int, 0, len(unrevisedIdx))
	for idx := range unrevisedIdx {
		idxs = append(idxs, idx)
	}
	sort.Ints(idxs)
	for _, idx := range idxs {
		content := ""
		if idx >= 0 && idx < len(bundle.text) {
			content = bundle.text[idx]
		}
		tr := doc.Call("createElement", "tr")
		tr.Call("appendChild", text("td", "padding:.25rem .6rem;color:#f5a623;vertical-align:top;white-space:nowrap", strconv.Itoa(idx)))
		tr.Call("appendChild", text("td", "padding:.25rem .6rem;color:#ccccee;word-break:break-word", content))
		tbody.Call("appendChild", tr)
	}
	table.Call("appendChild", tbody)
	box.Call("appendChild", table)
	screen.Call("appendChild", box)

	body := doc.Get("body")
	if body.IsUndefined() || body.IsNull() {
		// Body not yet present — wait for DOMContentLoaded.
		var fn js.Func
		fn = js.FuncOf(func(this js.Value, args []js.Value) any {
			fn.Release()
			doc.Get("body").Call("appendChild", screen)
			return nil
		})
		doc.Call("addEventListener", "DOMContentLoaded", fn)
		return
	}
	body.Call("appendChild", screen)
}
