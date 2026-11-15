//go:build !js

package wtext

import (
	"bytes"
	"log"
)

// captureLog collects what goose emits while fn runs — GCSS's output IS the
// feature in the tests that use it, so it is asserted rather than eyeballed
// in a browser console.
//
// Where the output goes depends on the target, hence two implementations:
// natively goose writes through the standard logger, which is what this one
// redirects; under GOOS=js it writes to the console instead (see
// capturelog_js_test.go). A single implementation that only knew the
// standard logger captured nothing under js, and the tests reading it
// failed there for as long as nobody ran them on that target.
func captureLog(fn func()) string {
	var buf bytes.Buffer
	out, flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(out)
		log.SetFlags(flags)
	}()
	fn()
	return buf.String()
}
