package wtext

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSync is an in-memory server.
type fakeSync struct {
	mu        sync.Mutex
	store     map[string][]byte
	uploads   int
	fetches   int
	failWith  error
	panicking bool
	silent    bool // never calls done
	twice     bool // calls done twice
}

func newFakeSync() *fakeSync { return &fakeSync{store: map[string][]byte{}} }

func (f *fakeSync) Upload(id string, blob []byte, done func(error)) {
	if f.panicking {
		panic("transport bug")
	}
	if f.silent {
		return
	}
	f.mu.Lock()
	f.uploads++
	f.store[id] = append([]byte(nil), blob...)
	f.mu.Unlock()
	go func() {
		done(f.failWith)
		if f.twice {
			done(errors.New("second call"))
		}
	}()
}

func (f *fakeSync) Fetch(id string, done func([]byte, error)) {
	if f.panicking {
		panic("transport bug")
	}
	if f.silent {
		return
	}
	f.mu.Lock()
	f.fetches++
	blob := f.store[id]
	f.mu.Unlock()
	go func() {
		if f.failWith != nil {
			done(nil, f.failWith)
			return
		}
		done(blob, nil)
		if f.twice {
			done([]byte("junk"), nil)
		}
	}()
}

func hexSum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

func testKey(b byte) []byte { return bytes.Repeat([]byte{b}, FontSyncKeyLen) }

// withSync turns sync on for one test and off again after it.
func withSync(t *testing.T, s FontSync, key []byte) *fontSyncSession {
	t.Helper()
	if err := SetFontSync(s, FontSyncOptions{UserKey: key}); err != nil {
		t.Fatalf("SetFontSync: %v", err)
	}
	t.Cleanup(func() { _ = SetFontSync(nil, FontSyncOptions{}) })
	fs := openFontSync()
	if fs == nil {
		t.Fatal("sync is on but openFontSync returned nil")
	}
	t.Cleanup(fs.close)
	return fs
}

var syncFont = append([]byte("wOF2"), bytes.Repeat([]byte("glyph data "), 200)...)

func TestSetFontSyncValidatesAndClears(t *testing.T) {
	if err := SetFontSync(newFakeSync(), FontSyncOptions{UserKey: make([]byte, 16)}); !errors.Is(err, ErrFontSync) {
		t.Fatalf("short key: err = %v, want ErrFontSync", err)
	}
	if openFontSync() != nil {
		t.Fatal("a refused key turned sync on")
	}
	if err := SetFontSync(newFakeSync(), FontSyncOptions{UserKey: testKey(1)}); err != nil {
		t.Fatal(err)
	}
	held := fontSyncState.encKey
	heldID := fontSyncState.idKey
	var typedNil *fakeSync
	if err := SetFontSync(typedNil, FontSyncOptions{}); err != nil {
		t.Fatalf("typed nil: %v", err)
	}
	if openFontSync() != nil {
		t.Fatal("a typed-nil FontSync left sync on")
	}
	if !bytes.Equal(held, make([]byte, len(held))) || !bytes.Equal(heldID, make([]byte, len(heldID))) {
		t.Fatal("turning sync off did not zero the keys held")
	}
}

func TestSetFontSyncDoesNotKeepTheAppsSlice(t *testing.T) {
	key := testKey(7)
	fs := withSync(t, newFakeSync(), key)
	id := fs.id(hexSum(syncFont))
	clear(key) // the app zeroes its copy, as the docs allow
	fs2 := openFontSync()
	defer fs2.close()
	if fs2.id(hexSum(syncFont)) != id {
		t.Fatal("zeroing the app's key slice changed wings' keys")
	}
}

func TestSessionKeysAreACopy(t *testing.T) {
	fs := withSync(t, newFakeSync(), testKey(1))
	before := fs.id("x")
	if err := SetFontSync(newFakeSync(), FontSyncOptions{UserKey: testKey(2)}); err != nil {
		t.Fatal(err)
	}
	if fs.id("x") != before {
		t.Fatal("a new key changed an open session's keys")
	}
	sum := hexSum(syncFont)
	blob, err := fs.seal(fs.id(sum), syncFont)
	if err != nil {
		t.Fatal(err)
	}
	// The oracle is a fresh session of the ORIGINAL key, not fs itself: a
	// session whose key was zeroed would still agree with itself.
	if err := SetFontSync(newFakeSync(), FontSyncOptions{UserKey: testKey(1)}); err != nil {
		t.Fatal(err)
	}
	fresh := openFontSync()
	defer fresh.close()
	if got, err := fresh.open(fresh.id(sum), sum, blob); err != nil || !bytes.Equal(got, syncFont) {
		t.Fatalf("a new key changed an open session's cipher key: %v", err)
	}
	fs.close()
	if !bytes.Equal(fs.encKey, make([]byte, len(fs.encKey))) {
		t.Fatal("close did not zero the session's keys")
	}
	cur := openFontSync()
	defer cur.close()
	if bytes.Equal(cur.encKey, make([]byte, len(cur.encKey))) {
		t.Fatal("closing an old session zeroed the current keys")
	}
}

func TestFontSyncIDsAreOpaque(t *testing.T) {
	sum := hexSum(syncFont)
	a := withSync(t, newFakeSync(), testKey(1))
	idA := a.id(sum)
	if len(idA) != 64 || idA == sum || strings.Contains(idA, sum[:16]) {
		t.Fatalf("id %q does not hide the checksum %q", idA, sum)
	}
	if a.id(sum) != idA {
		t.Fatal("the id is not stable for one key")
	}
	if bytes.Equal(a.encKey, a.idKey) {
		t.Fatal("the cipher key and the naming key are the same")
	}
	b := withSync(t, newFakeSync(), testKey(2))
	if b.id(sum) == idA {
		t.Fatal("two users get the same id for the same font")
	}
}

func TestSealOpenRoundTrip(t *testing.T) {
	fs := withSync(t, newFakeSync(), testKey(1))
	sum := hexSum(syncFont)
	id := fs.id(sum)
	b1, err := fs.seal(id, syncFont)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := fs.seal(id, syncFont)
	if bytes.Equal(b1, b2) {
		t.Fatal("two seals of the same file are identical: the nonce is not random")
	}
	if bytes.Contains(b1, syncFont[:64]) {
		t.Fatal("the blob carries the plaintext")
	}
	got, err := fs.open(id, sum, b1)
	if err != nil || !bytes.Equal(got, syncFont) {
		t.Fatalf("open: %v", err)
	}
}

func TestOpenRefusesWhatIsNotTheFile(t *testing.T) {
	fs := withSync(t, newFakeSync(), testKey(1))
	sum := hexSum(syncFont)
	id := fs.id(sum)
	blob, _ := fs.seal(id, syncFont)

	other := withSync(t, newFakeSync(), testKey(2))
	if _, err := other.open(other.id(sum), sum, blob); !errors.Is(err, ErrFontSync) {
		t.Errorf("another user's key opened the blob: %v", err)
	}
	if _, err := fs.open(fs.id("elsewhere"), sum, blob); !errors.Is(err, ErrFontSync) {
		t.Errorf("a blob moved to another name opened: %v", err)
	}
	tampered := append([]byte(nil), blob...)
	tampered[len(tampered)/2] ^= 1
	if _, err := fs.open(id, sum, tampered); !errors.Is(err, ErrFontSync) {
		t.Errorf("a tampered blob opened: %v", err)
	}
	otherData := append([]byte("wOF2"), bytes.Repeat([]byte("other font "), 100)...)
	otherBlob, _ := fs.seal(id, otherData)
	if _, err := fs.open(id, sum, otherBlob); !errors.Is(err, ErrFontSync) {
		t.Errorf("a blob of another file passed for this one: %v", err)
	}
	v2 := append([]byte(nil), blob...)
	v2[0] = 2
	if _, err := fs.open(id, sum, v2); !errors.Is(err, ErrFontSync) {
		t.Errorf("an unknown version opened: %v", err)
	}
	for _, n := range []int{0, fontBlobHeader, fontBlobHeader + 16, maxFontBlobLen + 1} {
		b := make([]byte, n)
		if n > 0 {
			b[0] = fontBlobVersion // only the size may refuse it
		}
		if _, err := fs.open(id, sum, b); !errors.Is(err, ErrFontSync) || (n > 0 && !strings.Contains(err.Error(), "bytes")) {
			t.Errorf("a blob of %d bytes was not refused by size: %v", n, err)
		}
	}
}

func TestUploadThenFetch(t *testing.T) {
	srv := newFakeSync()
	fs := withSync(t, srv, testKey(1))
	sum := hexSum(syncFont)
	if err := fs.upload(sum, syncFont); err != nil {
		t.Fatal(err)
	}
	for id, blob := range srv.store {
		if id == sum || bytes.Contains(blob, syncFont[:64]) {
			t.Fatal("the server saw the checksum or the plaintext")
		}
	}
	got, err := fs.fetch(sum)
	if err != nil || !bytes.Equal(got, syncFont) {
		t.Fatalf("fetch: %v", err)
	}
	missing, err := fs.fetch(hexSum([]byte("not uploaded")))
	if err != nil || missing != nil {
		t.Fatalf("absent file: got %v, %v; want nil, nil", missing, err)
	}
}

func TestTransportFailures(t *testing.T) {
	sum := hexSum(syncFont)

	failing := newFakeSync()
	failing.failWith = errors.New("503")
	fs := withSync(t, failing, testKey(1))
	if err := fs.upload(sum, syncFont); !errors.Is(err, ErrFontSync) || !strings.Contains(err.Error(), "503") {
		t.Errorf("upload error not carried: %v", err)
	}
	if _, err := fs.fetch(sum); !errors.Is(err, ErrFontSync) {
		t.Errorf("fetch error not carried: %v", err)
	}

	panicking := newFakeSync()
	panicking.panicking = true
	fs = withSync(t, panicking, testKey(1))
	if err := fs.upload(sum, syncFont); !errors.Is(err, ErrFontSync) || !strings.Contains(err.Error(), "panicked") {
		t.Errorf("a panicking Upload was not contained: %v", err)
	}
	if _, err := fs.fetch(sum); !errors.Is(err, ErrFontSync) {
		t.Errorf("a panicking Fetch was not contained: %v", err)
	}

	twice := newFakeSync()
	twice.twice = true
	fs = withSync(t, twice, testKey(1))
	if err := fs.upload(sum, syncFont); err != nil {
		t.Errorf("a second done broke the upload: %v", err)
	}
	if got, err := fs.fetch(sum); err != nil || !bytes.Equal(got, syncFont) {
		t.Errorf("a second done broke the fetch: %v", err)
	}

	old := fontSyncTimeout
	fontSyncTimeout = 50 * time.Millisecond
	defer func() { fontSyncTimeout = old }()
	silent := newFakeSync()
	silent.silent = true
	fs = withSync(t, silent, testKey(1))
	if err := fs.upload(sum, syncFont); !errors.Is(err, ErrFontSync) || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("a silent Upload did not time out: %v", err)
	}
	if _, err := fs.fetch(sum); !errors.Is(err, ErrFontSync) {
		t.Errorf("a silent Fetch did not time out: %v", err)
	}
}

func TestFetchMissing(t *testing.T) {
	srv := newFakeSync()
	fs := withSync(t, srv, testKey(1))
	local := append([]byte("wOF2"), []byte("local face")...)
	remote := append([]byte("wOF2"), []byte("remote face")...)
	broken := append([]byte("wOF2"), []byte("broken face")...)
	absent := append([]byte("wOF2"), []byte("absent face")...)
	if err := fs.upload(hexSum(remote), remote); err != nil {
		t.Fatal(err)
	}
	if err := fs.upload(hexSum(broken), broken); err != nil {
		t.Fatal(err)
	}
	for id, blob := range srv.store {
		if id == fs.id(hexSum(broken)) {
			blob[len(blob)-1] ^= 1
		}
	}
	refs := []docFontRef{{Family: "Heike", Faces: []docFontFaceRef{
		{Style: "normal", Weight: "400", Sum: hexSum(local)},
		{Style: "italic", Weight: "400", Sum: hexSum(remote)},
		{Style: "normal", Weight: "700", Sum: hexSum(broken)},
		{Style: "italic", Weight: "700", Sum: hexSum(absent)},
	}}, {Family: "Twice", Faces: []docFontFaceRef{{Sum: hexSum(remote)}}}}
	have := map[string][]byte{hexSum(local): local}
	srv.fetches = 0
	got := fs.fetchMissing(refs, have)
	if len(got) != 1 || !bytes.Equal(got[hexSum(remote)], remote) {
		t.Fatalf("got %d faces, want only the remote one", len(got))
	}
	if srv.fetches != 3 {
		t.Fatalf("%d fetches, want 3: not the local face, and the shared one once", srv.fetches)
	}
}

func TestFontSyncRecord(t *testing.T) {
	a, b := hexSum([]byte("a")), hexSum([]byte("b"))
	data := encodeFontSyncRecord("tag1", map[string]bool{b: true, a: true})
	if again := encodeFontSyncRecord("tag1", map[string]bool{a: true, b: true}); !bytes.Equal(data, again) {
		t.Fatal("the record's bytes are not stable")
	}
	if set := decodeFontSyncRecord(data, "tag1"); len(set) != 2 || !set[a] || !set[b] {
		t.Fatalf("round trip: %v", set)
	}
	if set := decodeFontSyncRecord(data, "tag2"); len(set) != 0 {
		t.Fatal("a record written under another key was honoured")
	}
	hostile := []byte(`{"key":"tag1","sums":["../index.json","` + a + `","ABC"]}`)
	if set := decodeFontSyncRecord(hostile, "tag1"); len(set) != 1 || !set[a] {
		t.Fatalf("malformed checksums kept: %v", set)
	}
	if set := decodeFontSyncRecord(bytes.Repeat([]byte(" "), maxFontSyncRecordLen+1), "tag1"); len(set) != 0 {
		t.Fatal("an oversized record was read")
	}
	if set := decodeFontSyncRecord([]byte("{broken"), "tag1"); len(set) != 0 {
		t.Fatal("a broken record was read")
	}
}
