//go:build js && wasm

package text

import (
	"syscall/js"

	"github.com/luisfurquim/wings/dom"
	"github.com/luisfurquim/wings/internal/jsguard"
	"github.com/luisfurquim/wings/widget/dialog"
)

// The maximized mode: with the `maximizable` attribute, a toolbar button
// lets the editor take the whole browser tab — whoever writes wants room.
//
// HOW it covers the tab is the whole design. position:fixed is not enough:
// under an ancestor with a non-"none" transform, filter or backdrop-filter
// a fixed box resolves against that ancestor, and w-tab sets one
// unconditionally (the trap described at toolbar.openHelp). So the host
// enters the browser's TOP LAYER as a manual popover, which no ancestor
// can contain or clip.
//
// The price: w-dialog is position:fixed with a z-index, not top layer, so
// a dialog mounted at document.body would sit BEHIND the maximized editor.
// While maximized, the editor's own dialogs (help, settings, decision) are
// therefore mounted inside the host's shadow root instead (dialogMount),
// where nothing between them and the top-layer host establishes a
// containing block. Dropdowns of w-combobox already open in the top layer,
// later than the host, so they show above it unchanged.

// maximizable reports whether the host opted into the button.
func (t *toolbar) maximizable() bool {
	return t.host.Call("hasAttribute", "maximizable").Bool()
}

// maximized reports whether the editor currently covers the tab.
func (t *toolbar) maximized() bool {
	return t.host.Call("hasAttribute", "data-maximized").Bool()
}

// renderMaximize appends the toggle as the toolbar's last control, after
// the composed help — a control the widget owns, like the inspector and
// the help button, because a plugin only sees the EditorCore and has no
// reach to the host element.
func (t *toolbar) renderMaximize() {
	if !t.maximizable() {
		return
	}
	sep := t.doc().Call("createElement", "div")
	sep.Call("setAttribute", "class", "wt-sep")
	t.container.Call("appendChild", sep)

	btn := t.doc().Call("createElement", "w-button")
	btn.Call("setAttribute", "type", "button")
	btn.Call("setAttribute", "variant", "ghost")
	btn.Call("setAttribute", "size", "sm")
	btn.Call("setAttribute", "data-item", "maximize")
	dom.AddEvent(btn, "mousedown", func(_ js.Value, _ []js.Value) any { return nil }, true, false)
	dom.AddEvent(btn, "click", func(_ js.Value, _ []js.Value) any {
		t.setMaximized(!t.maximized())
		return nil
	}, false, false)
	t.container.Call("appendChild", btn)
	t.maxBtn = btn
	t.markMaximize()
}

// markMaximize labels the button for the current state.
func (t *toolbar) markMaximize() {
	if !t.maxBtn.Truthy() {
		return
	}
	id, glyph := "wtext-maximize", "⛶"
	if t.maximized() {
		id, glyph = "wtext-restore", "🗗"
	}
	label := t.resolveLabel(id)
	t.maxBtn.Call("setAttribute", "aria-label", label)
	t.maxBtn.Call("setAttribute", "title", label)
	t.maxBtn.Call("setAttribute", "aria-pressed", boolAttr(t.maximized()))
	t.maxBtn.Set("textContent", glyph)
}

// setMaximized enters or leaves the maximized mode. It refuses while a
// settings or decision dialog is open: those hold state, and moving a
// mounted dialog between parents would disconnect and reconnect it. The
// stateless help dialog is simply closed — it was mounted for the other
// mode.
func (t *toolbar) setMaximized(on bool) {
	if on == t.maximized() {
		return
	}
	if t.cfgDlg.Truthy() || t.decDlg.Truthy() {
		return
	}
	t.closeHelp()
	if on {
		t.host.Call("setAttribute", "popover", "manual")
		if err := jsguard.Do("w-text showPopover", func() { t.host.Call("showPopover") }); err != nil {
			G.Logf(1, "w-text: maximize: %v\n", err)
			t.host.Call("removeAttribute", "popover")
			return
		}
		t.host.Call("setAttribute", "data-maximized", "")
		t.escID = dom.AddEvent(t.host, "keydown", func(_ js.Value, args []js.Value) any {
			if len(args) == 0 {
				return nil
			}
			ev := args[0]
			// A prompt, a dropdown or a dialog that handled its own Escape
			// marks it; only an Escape nobody claimed restores the editor.
			if ev.Get("key").String() != "Escape" || ev.Get("defaultPrevented").Bool() {
				return nil
			}
			if t.cfgDlg.Truthy() || t.decDlg.Truthy() || t.helpDlg.Truthy() {
				return nil
			}
			ev.Call("preventDefault")
			t.setMaximized(false)
			return nil
		}, false, false)
	} else {
		t.leaveMaximized()
	}
	t.markMaximize()
	t.editor.RestoreSel()
}

// leaveMaximized drops the top-layer state. Idempotent; also the teardown
// path when the host leaves the DOM (the browser hides a removed popover
// by itself, but the attributes and the Escape listener are ours).
func (t *toolbar) leaveMaximized() {
	if t.escID != 0 {
		dom.RmEvent(t.escID)
		t.escID = 0
	}
	if !t.host.Call("hasAttribute", "popover").Bool() {
		t.host.Call("removeAttribute", "data-maximized")
		return
	}
	if err := jsguard.Do("w-text hidePopover", func() { t.host.Call("hidePopover") }); err != nil {
		G.Logf(3, "w-text: restore: %v\n", err)
	}
	t.host.Call("removeAttribute", "popover")
	t.host.Call("removeAttribute", "data-maximized")
}

// dialogMount is where the editor's dialogs go: document.body normally
// (see toolbar.openHelp for why not inside the editor), the host's shadow
// root while maximized (see the top of this file for why).
func (t *toolbar) dialogMount() js.Value {
	if t.maximized() {
		if shadow := t.host.Get("shadowRoot"); shadow.Truthy() {
			return shadow
		}
	}
	return t.doc().Get("body")
}

// anchorDialog anchors the settings dialog over this editor. Normally
// that is dialog.AnchorTo, which places the dialog in DOCUMENT
// coordinates (rect + scroll) for a dialog mounted at body. Mounted in
// the maximized host instead, the containing block of the absolutely
// positioned dialog is the host itself, which already covers the tab:
// the dialog simply fills it, and the page's scroll must not be added.
func (t *toolbar) anchorDialog(dlg js.Value) (release func()) {
	if !t.maximized() {
		return dialog.AnchorTo(dlg, t.host)
	}
	dlg.Call("setAttribute", "anchored", "")
	style := dlg.Get("style")
	style.Set("top", "0")
	style.Set("left", "0")
	style.Set("width", "100%")
	style.Set("height", "100%")
	return func() {}
}

func boolAttr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
