//go:build js && wasm

// Package localstorage provides typed access to browser localStorage
// with pluggable serialization.
package localstorage

import (
	"errors"
	"fmt"
	"syscall/js"

	"github.com/luisfurquim/wings"
	"github.com/luisfurquim/wings/codec"
	"github.com/luisfurquim/wings/internal/jsguard"
)

// ErrKeyNotFound is returned by LS.Get (and KV.Get) when the key does not
// exist in localStorage.
var ErrKeyNotFound = errors.New("localstorage: key not found")

// ErrUnavailable is returned when this browsing context has no usable
// localStorage: a sandboxed frame, site data blocked by the user or by
// the browser's policy, a private mode that refuses storage. Merely
// READING window.localStorage throws there, and a JS exception raised by
// a property getter cannot be recovered in Go — it ends the wasm program
// — so the property is read through jsguard, at each use rather than
// once at package init: importing this package must never be fatal.
var ErrUnavailable = errors.New("localstorage: not available in this browsing context")

// storage returns window.localStorage, or ErrUnavailable.
func storage() (js.Value, error) {
	st, err := jsguard.Get("window.localStorage", wings.JSGlobal(), "localStorage")
	if err != nil {
		return js.Undefined(), fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if st.IsNull() || st.IsUndefined() {
		return js.Undefined(), ErrUnavailable
	}
	return st, nil
}

// call runs a Storage method; a thrown exception (QuotaExceededError on
// setItem, SecurityError once storage is revoked) comes back as an error.
func call(op string, args ...any) (js.Value, error) {
	st, err := storage()
	if err != nil {
		return js.Undefined(), err
	}
	return jsguard.Value("localStorage."+op, func() js.Value { return st.Call(op, args...) })
}

// Encoder encodes a Go value into a string for storage.
type Encoder interface {
	Encode(inpval any) string
}

// Decoder decodes a string from localStorage into a Go value.
// outval must be a pointer to the destination type.
type Decoder interface {
	Decode(buf string, outval any) error
}

// ── Default codec ────────────────────────────────────────────────────────────

// defaultCodec is codec.Codec — a built-in Encoder/Decoder that handles
// common Go types. It is used when nil is passed to New or NewKV.
type defaultCodec = codec.Codec

// ── LS (legacy API) ──────────────────────────────────────────────────────────

// LS wraps browser localStorage with pluggable serialization via
// Encoder/Decoder.
type LS struct {
	enc Encoder
	dec Decoder
}

// New creates a localStorage wrapper with the given encoder/decoder.
// If enc or dec is nil, a built-in default codec that handles common
// Go types (string, bool, integers, floats, []byte) is used.
func New(enc Encoder, dec Decoder) *LS {
	if enc == nil {
		enc = defaultCodec{}
	}
	if dec == nil {
		dec = defaultCodec{}
	}
	return &LS{enc: enc, dec: dec}
}

// Set stores val under key using the configured Encoder. A failure (no
// storage, quota exceeded) is logged, not returned.
//
// Deprecated: Set does not return an error. Use NewKV which returns a
// wings.KeyStorage implementation instead.
func (ls *LS) Set(key string, val any) {
	if _, err := call("setItem", key, ls.enc.Encode(val)); err != nil {
		wings.G.Logf(1, "localstorage: %q not stored: %v\n", key, err)
	}
}

// Get reads key from localStorage and decodes it into outval using the
// configured Decoder. outval must be a pointer to the destination type.
// Returns an error if the key does not exist or if decoding fails.
//
// Deprecated: Use NewKV which returns a wings.KeyStorage implementation
// instead.
func (ls *LS) Get(key string, outval any) error {
	v, err := call("getItem", key)
	if err != nil {
		return err
	}
	if v.IsNull() || v.IsUndefined() {
		return ErrKeyNotFound
	}
	return ls.dec.Decode(v.String(), outval)
}

// Del removes key from localStorage. A failure is logged, not returned.
//
// Deprecated: Del does not return an error. Use NewKV which returns a
// wings.KeyStorage implementation instead.
func (ls *LS) Del(key string) {
	if _, err := call("removeItem", key); err != nil {
		wings.G.Logf(1, "localstorage: %q not removed: %v\n", key, err)
	}
}

// Clear removes all keys from localStorage. A failure is logged.
func (ls *LS) Clear() {
	if _, err := call("clear"); err != nil {
		wings.G.Logf(1, "localstorage: not cleared: %v\n", err)
	}
}

// Key returns the key name at the given index.
// Returns ("", false) if the index is out of range.
func (ls *LS) Key(index int) (string, bool) {
	v, err := call("key", index)
	if err != nil || v.IsNull() || v.IsUndefined() {
		return "", false
	}
	return v.String(), true
}

// Len returns the number of keys in localStorage (0 when there is none).
func (ls *LS) Len() int {
	st, err := storage()
	if err != nil {
		return 0
	}
	n, err := jsguard.Get("localStorage.length", st, "length")
	if err != nil || n.Type() != js.TypeNumber {
		return 0
	}
	return n.Int()
}

// ── KV (wings.KeyStorage implementation) ────────────────────────────────────

// KV wraps browser localStorage and implements wings.KeyStorage.
// Values are transparently transformed through the configured
// Encoder/Decoder before storage/retrieval. This is the recommended
// way to use localStorage.
type KV struct {
	enc Encoder
	dec Decoder
}

// NewKV creates a KV instance that implements wings.KeyStorage backed by
// browser localStorage. The Encoder and Decoder are applied transparently
// on Set and Get respectively. If enc or dec is nil, a built-in default
// codec that handles common Go types is used.
func NewKV(enc Encoder, dec Decoder) *KV {
	if enc == nil {
		enc = defaultCodec{}
	}
	if dec == nil {
		dec = defaultCodec{}
	}
	return &KV{enc: enc, dec: dec}
}

// Set stores val under key. The value is passed through the configured
// Encoder before being written to localStorage. It returns
// ErrUnavailable without storage, and the browser's error when the write
// is refused (QuotaExceededError).
func (kv *KV) Set(key string, val any) error {
	_, err := call("setItem", key, kv.enc.Encode(val))
	return err
}

// Get retrieves the value stored under key and decodes it into outval.
// outval must be a pointer to the destination type. The raw string is
// passed through the configured Decoder.
// Returns ErrKeyNotFound if the key does not exist.
func (kv *KV) Get(key string, outval any) error {
	v, err := call("getItem", key)
	if err != nil {
		return err
	}
	if v.IsNull() || v.IsUndefined() {
		return ErrKeyNotFound
	}
	return kv.dec.Decode(v.String(), outval)
}

// Del removes the key from localStorage.
func (kv *KV) Del(key string) error {
	_, err := call("removeItem", key)
	return err
}

// Exists checks whether key exists and returns the length of its stored
// string, in UTF-8 bytes.
func (kv *KV) Exists(key string) (bool, int64, error) {
	v, err := call("getItem", key)
	if err != nil {
		return false, 0, err
	}
	if v.IsNull() || v.IsUndefined() {
		return false, 0, nil
	}
	// Measured in Go: v is a JS string, and Value.Get on a string panics.
	return true, int64(len(v.String())), nil
}
