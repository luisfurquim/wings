//go:build js && wasm

// Package location provides helpers for reading browser location URLs.
package location

import (
	"errors"
	"net/url"
	"syscall/js"

	"github.com/luisfurquim/wings"
	"github.com/luisfurquim/wings/internal/jsguard"
)

var jsGlobal = wings.JSGlobal()

// Get returns window.location.href as *url.URL.
func Get() (*url.URL, error) {
	href := jsGlobal.Get("location").Get("href").String()
	return url.Parse(href)
}

// ErrCrossOrigin is returned by GetTop when the top window belongs to
// another origin: the browser does not let this page read its URL.
var ErrCrossOrigin = errors.New("location: the top window is of another origin")

// GetTop returns top.location.href as *url.URL.
// Useful for detecting the real URL when inside an iframe. Inside a frame
// of another origin (or a sandboxed one) the browser refuses the read —
// the getter THROWS, which would end the wasm program if read with
// js.Value.Get — and GetTop returns ErrCrossOrigin instead.
func GetTop() (*url.URL, error) {
	loc, err := jsguard.Get("top.location", jsGlobal.Get("top"), "location")
	if err != nil {
		return nil, errors.Join(ErrCrossOrigin, err)
	}
	href, err := jsguard.Get("top.location.href", loc, "href")
	if err != nil || href.Type() != js.TypeString {
		return nil, errors.Join(ErrCrossOrigin, err)
	}
	return url.Parse(href.String())
}
