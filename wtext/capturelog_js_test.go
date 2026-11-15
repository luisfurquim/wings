//go:build js && wasm

package wtext

import (
	"strings"
	"syscall/js"
)

// captureLog is the js half of the helper in capturelog_test.go: under
// GOOS=js goose emits through console.error/log/warn/info according to the
// message level, so those four are replaced for the duration of fn and put
// back afterwards.
func captureLog(fn func()) string {
	console := js.Global().Get("console")
	methods := []string{"error", "log", "warn", "info"}
	saved := make([]js.Value, len(methods))
	var sb strings.Builder
	sink := js.FuncOf(func(_ js.Value, args []js.Value) any {
		for i, a := range args {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(js.Global().Get("String").Invoke(a).String())
		}
		return nil
	})
	for i, m := range methods {
		saved[i] = console.Get(m)
		console.Set(m, sink)
	}
	defer func() {
		for i, m := range methods {
			console.Set(m, saved[i])
		}
		sink.Release()
	}()
	fn()
	return sb.String()
}
