//go:build js && wasm

package jsguard

import (
	"fmt"
	"syscall/js"
)

// Reading or writing a JS property from Go is NOT covered by Do or Value.
//
// syscall/js has three ways into JavaScript and only one of them catches
// an exception: valueCall (js.Value.Call) wraps the call in try/catch and
// hands the exception to Go as a panic, which recover() can stop. valueGet
// (js.Value.Get) and valueSet (js.Value.Set) call Reflect.get/Reflect.set
// with no try: an exception thrown by a getter or a setter unwinds
// straight through the wasm frames, past every deferred recover, and the
// Go program is gone (wasm_exec.js, Go 1.27).
//
// Getters that do throw, measured in Chromium: localStorage,
// sessionStorage, document.cookie and navigator.serviceWorker in a
// sandboxed frame (or with site data blocked); top.location.href in any
// frame of another origin. Setters that do throw: innerHTML and its kin
// under Trusted Types, any setter of a value the app does not control.
//
// Get and Set route the access through Reflect.get/Reflect.set CALLED with
// js.Value.Call, so the exception takes the one path that is caught.

var reflect = js.Global().Get("Reflect")

// Get returns obj[prop], or an undefined value and a *PanicError when
// reading it threw (or obj is not an object).
func Get(op string, obj js.Value, prop string) (js.Value, error) {
	v, err := Value(op, func() js.Value { return reflect.Call("get", obj, prop) })
	if err != nil {
		return js.Undefined(), err
	}
	return v, nil
}

// Set assigns obj[prop] = v. It returns a *PanicError when the setter
// threw, and an error when the assignment was refused without an
// exception (a read-only or frozen property: Reflect.set returns false).
func Set(op string, obj js.Value, prop string, v any) error {
	var ok bool
	if err := Do(op, func() { ok = reflect.Call("set", obj, prop, v).Truthy() }); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("jsguard: %s: the property %q refused the assignment", op, prop)
	}
	return nil
}
