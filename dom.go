//go:build js && wasm

package wings

import (
	"strings"
	"syscall/js"

	"github.com/luisfurquim/wings/internal/cssheet"
	"github.com/luisfurquim/wings/internal/jsguard"
	"github.com/luisfurquim/wings/internal/trustedhtml"
)

// ── JS nodeType constants ───────────────────────────────────────────────────

const (
	jsNodeElement  = 1
	jsNodeText     = 3
	jsNodeComment  = 8
	jsNodeDocument = 9
)

// ── Node creation helpers ───────────────────────────────────────────────────

func domCreateElement(tag string) js.Value {
	return jsDoc.Call("createElement", tag)
}

func domCreateElementNS(ns, tag string) js.Value {
	return jsDoc.Call("createElementNS", ns, tag)
}

func domCreateComment(text string) js.Value {
	return jsDoc.Call("createComment", text)
}

func domCreateSpan() js.Value {
	span := domCreateElement("SPAN")
	setStyleAttr(span, "margin: 0px; padding: 0px;")
	return span
}

// setStyleAttr gives el the inline style css through the CSSOM
// (el.style.cssText). A strict Content-Security-Policy (style-src without
// 'unsafe-inline') refuses setAttribute("style", …) — the attribute is
// written, the declarations never apply — but not the CSSOM, which ends
// in the same attribute. Elements without a .style fall back.
func setStyleAttr(el js.Value, css string) {
	if st := el.Get("style"); st.Type() == js.TypeObject {
		st.Set("cssText", css)
		return
	}
	el.Call("setAttribute", "style", css)
}

// applyModCSS gives a component's shadow root its CSS: the definition's
// shared constructed sheet (created by the first instance), which a strict
// Content-Security-Policy allows, or a <style> of its own where the
// browser cannot construct sheets.
func applyModCSS(shadowRoot js.Value, tagName string, def *modDef) {
	if cssheet.Supported() {
		if !def.sheet.Truthy() {
			s, err := cssheet.New(def.css)
			if err != nil {
				G.Logf(1, "%s: stylesheet not built: %v\n", tagName, err)
				return
			}
			def.sheet = s
		}
		if err := cssheet.Adopt(shadowRoot, def.sheet); err != nil {
			G.Logf(1, "%s: stylesheet not adopted: %v\n", tagName, err)
		}
		return
	}
	shadowRoot.Call("appendChild", domCreateStyleNode(def.css))
}

func domCreateStyleNode(css string) js.Value {
	el := domCreateElement("style")
	// textContent, NOT innerText: innerText interprets line breaks by
	// inserting <br> ELEMENTS — every widget's shadow <style> was carrying
	// hundreds of them (the CSS still parsed, since the CSSOM concatenates
	// the text nodes around the junk, but any rule relying on a newline as
	// its only token separator would silently break).
	el.Set("textContent", css)
	return el
}

func domCreateTemplate(html string) js.Value {
	tmpl := domCreateElement("template")
	// SECURITY: html MUST be a compile-time constant (//go:embed). Never pass
	// runtime, user-derived, or server-fetched strings here — innerHTML is a
	// DOM XSS sink. See the security notes in README.md. Under Trusted Types
	// it goes through the "wings" policy (trustedhtml.Template), and the
	// assignment through jsguard.Set: a setter that throws (the policy was
	// refused) would otherwise end the program instead of being logged.
	if err := jsguard.Set("template.innerHTML", tmpl, "innerHTML", trustedhtml.Template(html)); err != nil {
		G.Logf(0, "wings: a component template was refused (%v); %s\n", err, trustedTypesHint())
	}
	return tmpl
}

// trustedTypesHint names what the page's CSP must allow, when the policy
// is what failed.
func trustedTypesHint() string {
	if err := trustedhtml.Err(); err != nil {
		return "the Content-Security-Policy must allow `trusted-types " + trustedhtml.PolicyName + "` (" + err.Error() + ")"
	}
	return "see the Content Security Policy section of the README"
}

// ── DOM navigation ──────────────────────────────────────────────────────────

// isInSVG checks if the node is inside an SVG tree (including shadow DOM).
// Equivalent to the isInSVG() from the original JS.
func isInSVG(node js.Value) bool {
	dom := node
	for {
		if dom.IsNull() || dom.IsUndefined() {
			return false
		}

		// Traverses shadow host
		host := dom.Get("host")
		if !host.IsUndefined() && !host.IsNull() {
			dom = host
			continue
		}

		nt := dom.Get("nodeType").Int()
		if nt == jsNodeDocument {
			return false
		}
		if nt == jsNodeElement {
			tag := dom.Get("tagName")
			if !tag.IsUndefined() && !tag.IsNull() {
				tagLow := jsGlobal.Get("String").New(tag).Call("toLowerCase").String()
				if tagLow == "svg" {
					return true
				}
			}
		}

		parent := dom.Get("parentNode")
		if parent.IsNull() || parent.IsUndefined() {
			return false
		}
		dom = parent
	}
}

// nodeType returns the nodeType of a JS node (1=element, 3=text, 8=comment...).
func nodeType(node js.Value) int {
	if node.IsNull() || node.IsUndefined() {
		return 0
	}
	v := node.Get("nodeType")
	if v.IsUndefined() {
		return 0
	}
	return v.Int()
}

// ── Node cloning ────────────────────────────────────────────────────────────

// cloneNode clones a DOM node and reassociates the _pranaId to avoid aliasing.
// Equivalent to the cloneNode() from the original JS (plus the cloneRefs part).
// Also re-stashes the i18n source markers (_wi18nSrc / _wi18nAttr_*) that
// JS cloneNode does not copy, so SetLang() can re-translate cloned nodes.
func cloneNode(model js.Value) js.Value {
	cloned := model.Call("cloneNode", true)
	reassignNodeIDs(cloned, model)
	copyTranslateStash(model, cloned)
	return cloned
}

// reassignNodeIDs traverses the cloned subtree and reassociates the Go-side state.
// Prevents the clone and model from sharing the same NodeState.
func reassignNodeIDs(cloned, original js.Value) {
	origID, hasID := getNodeID(original)
	if hasID {
		if origState, found := nodeRegistry[origID]; found {
			// Creates a shallow copy of the state for the clone
			stateCopy := *origState
			newID := assignNodeID(cloned)
			nodeRegistry[newID] = &stateCopy
		}
	}

	// Traverses children recursively
	origChildren := original.Get("childNodes")
	clonedChildren := cloned.Get("childNodes")
	if origChildren.IsUndefined() || origChildren.IsNull() {
		return
	}
	n := origChildren.Get("length").Int()
	for i := 0; i < n; i++ {
		reassignNodeIDs(clonedChildren.Index(i), origChildren.Index(i))
	}
}

// ── Attribute manipulation ──────────────────────────────────────────────────

// attrVal returns the value of an attribute or "" if it doesn't exist.
func attrVal(node js.Value, name string) string {
	v := node.Call("getAttribute", name)
	if v.IsNull() || v.IsUndefined() {
		return ""
	}
	return v.String()
}

// attrLen returns the number of attributes of the node.
func attrLen(node js.Value) int {
	attrs := node.Get("attributes")
	if attrs.IsNull() || attrs.IsUndefined() {
		return 0
	}
	return attrs.Get("length").Int()
}

// attrAt returns the i-th attribute as (name, value).
func attrAt(node js.Value, i int) (string, string) {
	a := node.Get("attributes").Index(i)
	return a.Get("name").String(), a.Get("value").String()
}

// ── Tag checks ──────────────────────────────────────────────────────────────

// tagName returns the tag of the node in lowercase, or "" if it is not an element.
func tagName(node js.Value) string {
	v := node.Get("tagName")
	if v.IsUndefined() || v.IsNull() {
		return ""
	}
	return jsGlobal.Get("String").New(v).Call("toLowerCase").String()
}

// isFormInput checks if the node is an input, select, or textarea.
func isFormInput(node js.Value) bool {
	tag := tagName(node)
	return tag == "input" || tag == "select" || tag == "textarea"
}

// isCustomElement reports whether node is a custom element — its tag name
// contains a hyphen, as required by the Custom Elements spec. Two-way `value`
// binding is extended to these so a widget like w-input (which exposes a
// `value` property and dispatches a native `change` event) can write back to
// the parent data map.
func isCustomElement(node js.Value) bool {
	return strings.Contains(tagName(node), "-")
}
