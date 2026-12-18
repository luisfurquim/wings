package wtext

// Font sync: the app's server as a second home for the fonts documents
// bring as bytes (docfont.go), so a document opened on another machine
// finds its typeface again.
//
// wings never sends a font anywhere by itself. A document font is a file
// of unknown license that a user's book carried; copying it to a server is
// the app's decision, and the rule is that it only leaves ENCRYPTED PER
// USER. So the encryption is done here, not left to the app: the app
// supplies a per-user key and a transport (FontSync), and only ever sees
// opaque blobs under opaque names. Without SetFontSync nothing changes and
// nothing leaves the browser.
//
// Crypto, all in Go — no browser crypto API:
//   - two subkeys from the user key by HKDF-SHA256, one to encrypt and one
//     to name;
//   - the name of a file on the server is HMAC-SHA256(name key, its
//     SHA-256): the server can neither tell which font it holds (the plain
//     hash of a known file would) nor link one font across users;
//   - the blob is XChaCha20-Poly1305 with a random 24-byte nonce and the
//     name as additional data, so a blob moved to another name is refused
//     too. Not AES-GCM: in wasm Go has no AES instructions and its generic
//     AES indexes tables with the secret — a cache-timing leak — while
//     ChaCha20 is additions, rotations and XORs, constant-time by
//     construction;
//   - what comes back is input: bounded before it is opened, authenticated
//     by the AEAD, then proven against the SHA-256 the document recorded,
//     then vetted like any document font.
//
// Keys live in this package's memory while sync is on. SetFontSync(nil, …)
// zeroes the copies kept here; temporaries inside the hash and cipher
// code, and Go stack copies, are not reachable and are not wiped.

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// FontSync is the app's transport to its server. Both methods must return
// promptly and report through done — from any goroutine, once; wings
// waits for done on a goroutine of its own, never on the JS event loop,
// and gives up after FontSyncTimeout.
type FontSync interface {
	// Upload stores blob under id. Storing an id that already exists must
	// succeed (the content is the same).
	Upload(id string, blob []byte, done func(error))
	// Fetch returns the blob stored under id, or a nil blob and a nil
	// error when the server has none.
	Fetch(id string, done func(blob []byte, err error))
}

// FontSyncOptions configures SetFontSync.
type FontSyncOptions struct {
	// UserKey is the user's secret, FontSyncKeyLen random bytes, the same
	// on every machine of that user. Deriving, storing and protecting it
	// is the app's business. wings derives its own keys from it at once
	// and keeps no reference to this slice: the app may zero it after the
	// call.
	UserKey []byte
}

const (
	// FontSyncKeyLen is the length of FontSyncOptions.UserKey.
	FontSyncKeyLen = 32
	// FontSyncTimeout bounds one Upload or Fetch.
	FontSyncTimeout = 60 * time.Second

	fontBlobVersion = 1
	fontBlobHeader  = 1 + chacha20poly1305.NonceSizeX
	// maxFontBlobLen bounds a fetched blob before anything is done with it.
	maxFontBlobLen = fontBlobHeader + MaxDocFontFileLen + chacha20poly1305.Overhead
)

// ErrFontSync wraps every font-sync failure.
var ErrFontSync = errors.New("wtext: font sync")

// fontSyncTimeout is FontSyncTimeout; a variable so tests can shorten it.
var fontSyncTimeout = FontSyncTimeout

var fontSyncState struct {
	mu     sync.Mutex
	sync   FontSync
	encKey []byte // nil while sync is off
	idKey  []byte
	tag    string // names the key in the record of what was uploaded
}

// SetFontSync turns server sync of document fonts on, with the app's
// transport and the user's key, or off with a nil FontSync. Turning it off
// (or on with another key) zeroes the keys held until then.
func SetFontSync(s FontSync, opt FontSyncOptions) error {
	if isNilFontSync(s) {
		clearFontSync()
		return nil
	}
	if len(opt.UserKey) != FontSyncKeyLen {
		return fmt.Errorf("%w: the user key must be %d bytes, not %d", ErrFontSync, FontSyncKeyLen, len(opt.UserKey))
	}
	enc, err := hkdf.Key(sha256.New, opt.UserKey, nil, "wings wtext font sync v1 encrypt", chacha20poly1305.KeySize)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFontSync, err)
	}
	id, err := hkdf.Key(sha256.New, opt.UserKey, nil, "wings wtext font sync v1 name", sha256.Size)
	if err != nil {
		clear(enc)
		return fmt.Errorf("%w: %v", ErrFontSync, err)
	}
	mac := hmac.New(sha256.New, id)
	mac.Write([]byte("key tag"))
	tag := hex.EncodeToString(mac.Sum(nil)[:8])

	fontSyncState.mu.Lock()
	defer fontSyncState.mu.Unlock()
	clear(fontSyncState.encKey)
	clear(fontSyncState.idKey)
	fontSyncState.sync, fontSyncState.encKey, fontSyncState.idKey, fontSyncState.tag = s, enc, id, tag
	return nil
}

func clearFontSync() {
	fontSyncState.mu.Lock()
	defer fontSyncState.mu.Unlock()
	clear(fontSyncState.encKey)
	clear(fontSyncState.idKey)
	fontSyncState.sync, fontSyncState.encKey, fontSyncState.idKey, fontSyncState.tag = nil, nil, nil, ""
}

// isNilFontSync also catches a typed nil pointer inside the interface.
func isNilFontSync(s FontSync) bool {
	if s == nil {
		return true
	}
	v := reflect.ValueOf(s)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.Interface:
		return v.IsNil()
	}
	return false
}

// fontSyncSession is a snapshot of the sync state for one batch of work:
// the transport and private copies of the keys, zeroed by close. Working
// on a snapshot means a SetFontSync in the middle of a batch neither races
// with it nor has its fresh keys zeroed by it.
type fontSyncSession struct {
	sync   FontSync
	encKey []byte
	idKey  []byte
	tag    string
}

// openFontSync returns the current session, or nil when sync is off.
func openFontSync() *fontSyncSession {
	fontSyncState.mu.Lock()
	defer fontSyncState.mu.Unlock()
	if fontSyncState.sync == nil {
		return nil
	}
	return &fontSyncSession{
		sync:   fontSyncState.sync,
		encKey: append([]byte(nil), fontSyncState.encKey...),
		idKey:  append([]byte(nil), fontSyncState.idKey...),
		tag:    fontSyncState.tag,
	}
}

func (fs *fontSyncSession) close() {
	clear(fs.encKey)
	clear(fs.idKey)
}

// id names a font file on the server.
func (fs *fontSyncSession) id(sum string) string {
	mac := hmac.New(sha256.New, fs.idKey)
	mac.Write([]byte(sum))
	return hex.EncodeToString(mac.Sum(nil))
}

// seal encrypts one font file for the server.
func (fs *fontSyncSession) seal(id string, data []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(fs.encKey)
	if err != nil {
		return nil, err
	}
	blob := make([]byte, fontBlobHeader, fontBlobHeader+len(data)+aead.Overhead())
	blob[0] = fontBlobVersion
	if _, err := rand.Read(blob[1:fontBlobHeader]); err != nil {
		return nil, err
	}
	return aead.Seal(blob, blob[1:fontBlobHeader], data, []byte(id)), nil
}

// open decrypts a blob fetched for the file whose SHA-256 is sum and
// proves it is that file.
func (fs *fontSyncSession) open(id, sum string, blob []byte) ([]byte, error) {
	if len(blob) < fontBlobHeader+chacha20poly1305.Overhead+1 || len(blob) > maxFontBlobLen {
		return nil, fmt.Errorf("%w: blob of %d bytes", ErrFontSync, len(blob))
	}
	if blob[0] != fontBlobVersion {
		return nil, fmt.Errorf("%w: unknown blob version %d", ErrFontSync, blob[0])
	}
	aead, err := chacha20poly1305.NewX(fs.encKey)
	if err != nil {
		return nil, err
	}
	data, err := aead.Open(nil, blob[1:fontBlobHeader], blob[fontBlobHeader:], []byte(id))
	if err != nil {
		return nil, fmt.Errorf("%w: the blob does not open with this user's key, or was altered", ErrFontSync)
	}
	if got := sha256.Sum256(data); hex.EncodeToString(got[:]) != sum {
		return nil, fmt.Errorf("%w: the blob is not the file the document names", ErrFontSync)
	}
	return data, nil
}

// upload sends one font file. Blocking: call it from a goroutine.
func (fs *fontSyncSession) upload(sum string, data []byte) error {
	id := fs.id(sum)
	blob, err := fs.seal(id, data)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFontSync, err)
	}
	ch := make(chan error, 1)
	if err := callApp("Upload", func() {
		fs.sync.Upload(id, blob, func(err error) {
			select {
			case ch <- err:
			default: // a second done is ignored
			}
		})
	}); err != nil {
		return err
	}
	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("%w: upload: %w", ErrFontSync, err)
		}
		return nil
	case <-time.After(fontSyncTimeout):
		return fmt.Errorf("%w: upload timed out", ErrFontSync)
	}
}

// fetch brings one font file back, opened and proven. A nil result with a
// nil error means the server does not have it. Blocking: call it from a
// goroutine.
func (fs *fontSyncSession) fetch(sum string) ([]byte, error) {
	id := fs.id(sum)
	type answer struct {
		blob []byte
		err  error
	}
	ch := make(chan answer, 1)
	if err := callApp("Fetch", func() {
		fs.sync.Fetch(id, func(blob []byte, err error) {
			select {
			case ch <- answer{blob, err}:
			default:
			}
		})
	}); err != nil {
		return nil, err
	}
	select {
	case a := <-ch:
		if a.err != nil {
			return nil, fmt.Errorf("%w: fetch: %w", ErrFontSync, a.err)
		}
		if a.blob == nil {
			return nil, nil
		}
		return fs.open(id, sum, a.blob)
	case <-time.After(fontSyncTimeout):
		return nil, fmt.Errorf("%w: fetch timed out", ErrFontSync)
	}
}

// fetchMissing asks the server, one file at a time, for every face the
// references name that have lacks. A face the server does not hold, or
// that fails to open, stays missing — the text keeps its fallback font —
// and the log says which. Blocking: call it from a goroutine.
func (fs *fontSyncSession) fetchMissing(refs []docFontRef, have map[string][]byte) map[string][]byte {
	got := map[string][]byte{}
	for _, ref := range refs {
		for _, f := range ref.Faces {
			if _, ok := have[f.Sum]; ok {
				continue
			}
			if _, ok := got[f.Sum]; ok {
				continue
			}
			data, err := fs.fetch(f.Sum)
			switch {
			case err != nil:
				G.Logf(1, "wtext: document font %q %s/%s could not be fetched: %v\n", ref.Family, f.Style, f.Weight, err)
			case data == nil:
				G.Logf(2, "wtext: document font %q %s/%s is not on the app's server either\n", ref.Family, f.Style, f.Weight)
			default:
				got[f.Sum] = data
			}
		}
	}
	return got
}

// callApp runs app code, turning a panic into an error: a bug in the
// app's transport must not take the editor down.
func callApp(method string, fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: FontSync.%s panicked: %v", ErrFontSync, method, r)
		}
	}()
	fn()
	return nil
}

// ── the record of what was uploaded ────────────────────────────────────

// fontSyncRecord lists the files already uploaded with the key named by
// Key, so a font is sent once, not on every document that uses it. It is
// stored next to the files; under another key it is void and everything
// is sent again.
type fontSyncRecord struct {
	Key  string   `json:"key"`
	Sums []string `json:"sums"`
}

const maxFontSyncRecordLen = 1 << 20

// decodeFontSyncRecord reads the record back from storage as input:
// bounded, and only well-formed checksums kept. It returns the set of
// checksums uploaded under tag, empty for another key or a broken record.
func decodeFontSyncRecord(data []byte, tag string) map[string]bool {
	set := map[string]bool{}
	if len(data) == 0 || len(data) > maxFontSyncRecordLen {
		return set
	}
	var rec fontSyncRecord
	if err := json.Unmarshal(data, &rec); err != nil || rec.Key != tag {
		return set
	}
	for _, s := range rec.Sums {
		if len(set) >= maxDocFontStoreEntries {
			break
		}
		if sha256HexRE.MatchString(s) {
			set[s] = true
		}
	}
	return set
}

// encodeFontSyncRecord renders the record with sorted checksums (stable
// bytes), keeping at most maxDocFontStoreEntries of them.
func encodeFontSyncRecord(tag string, set map[string]bool) []byte {
	sums := make([]string, 0, len(set))
	for s := range set {
		sums = append(sums, s)
	}
	sort.Strings(sums)
	rec := fontSyncRecord{Key: tag, Sums: sums}
	if len(rec.Sums) > maxDocFontStoreEntries {
		rec.Sums = rec.Sums[:maxDocFontStoreEntries]
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return nil
	}
	return b
}
