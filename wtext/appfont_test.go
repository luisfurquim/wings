package wtext

import (
	"bytes"
	"errors"
	"testing"
)

func addAppFont(t *testing.T, family string, opt AppFontOptions, faces ...WebFontSource) error {
	t.Helper()
	var got error
	called := false
	AddAppFontData(family, faces, opt, func(err error) { got, called = err, true })
	if !called {
		t.Fatal("done was not called (the native path is synchronous)")
	}
	return got
}

func storeFont(id, label string) WebFont {
	return WebFont{ID: id, Label: label, Family: `"` + label + `"`,
		StoreURL: "https://fonts.bunny.net/css?family=" + id,
		Sources:  []WebFontSource{{Style: "normal", Weight: "400", Format: "woff2", Data: []byte("store bytes")}}}
}

// TestAppFontInstalls: an app font serves from the registry with its own
// bytes, no store URL, and is display-only unless Embed was asked for.
func TestAppFontInstalls(t *testing.T) {
	resetDocFontState(t)
	face := WebFontSource{Style: "Italic", Weight: "700", Data: fontBytes("OTTO", 10)}
	if err := addAppFont(t, " \"EB Garamond\" ", AppFontOptions{}, face); err != nil {
		t.Fatal(err)
	}
	wf, ok := webFontByID(fontSlug("EB Garamond"))
	if !ok {
		t.Fatal("app font not in the registry")
	}
	if !wf.FromApp || wf.FromDocument || wf.StoreURL != "" || wf.Label != "EB Garamond" {
		t.Errorf("registered as %+v", wf)
	}
	if !wf.DisplayOnly {
		t.Error("the default must be display-only: embedding has to be asked for")
	}
	if s := wf.Sources[0]; s.Format != "otf" || s.Style != "italic" || s.Weight != "700" || !bytes.Equal(s.Data, face.Data) {
		t.Errorf("face altered on the way in: %+v", s)
	}
	if err := addAppFont(t, "EB Garamond", AppFontOptions{Embed: true}, face); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID(fontSlug("EB Garamond")); wf.DisplayOnly {
		t.Error("re-adding with Embed must replace the display-only font")
	}
	if n := len(InstalledWebFonts()); n != 1 {
		t.Errorf("registry holds %d fonts after a replace, want 1", n)
	}
}

// TestAppFontVetting: the bytes are checked like a document's, but against
// the store's size bound — the app chose the font deliberately.
func TestAppFontVetting(t *testing.T) {
	resetDocFontState(t)
	if err := addAppFont(t, "Lixo", AppFontOptions{}, WebFontSource{Data: []byte("not a font at all")}); !errors.Is(err, ErrAppFont) {
		t.Errorf("garbage: err = %v, want ErrAppFont", err)
	}
	if err := addAppFont(t, `x"; } body{`, AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 8)}); !errors.Is(err, ErrAppFont) {
		t.Errorf("hostile family: err = %v, want ErrAppFont", err)
	}
	big := WebFontSource{Data: fontBytes("wOF2", MaxDocFontFileLen+1)}
	if err := addAppFont(t, "Grande", AppFontOptions{}, big); err != nil {
		t.Errorf("a file above the document bound but within the app bound was refused: %v", err)
	}
	huge := WebFontSource{Data: fontBytes("wOF2", MaxAppFontFileLen)}
	if err := addAppFont(t, "Enorme", AppFontOptions{}, huge); !errors.Is(err, ErrAppFont) {
		t.Errorf("file beyond MaxAppFontFileLen: err = %v, want ErrAppFont", err)
	}
	DisableWebFonts()
	if err := addAppFont(t, "Desligada", AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 8)}); !errors.Is(err, ErrWebFontsDisabled) {
		t.Errorf("webfonts disabled: err = %v, want ErrWebFontsDisabled", err)
	}
}

// TestAppFontWinsOverTheStore: the store copy steps aside, a later one is
// refused, and the one set aside comes back intact on RemoveAppFont.
func TestAppFontWinsOverTheStore(t *testing.T) {
	resetDocFontState(t)
	store := storeFont("inter", "Inter")
	if err := registerWebFont(store); err != nil {
		t.Fatal(err)
	}
	face := WebFontSource{Data: fontBytes("wOF2", 10)}
	if err := addAppFont(t, "Inter", AppFontOptions{Embed: true}, face); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID("inter"); !wf.FromApp {
		t.Fatalf("the store copy kept the slot: %+v", wf)
	}
	if err := registerWebFont(store); !errors.Is(err, ErrFontHeldByApp) {
		t.Errorf("late store copy: err = %v, want ErrFontHeldByApp", err)
	}
	if err := heldFontErr("inter", "Inter"); !errors.Is(err, ErrFontHeldByApp) {
		t.Errorf("the store door's last check: err = %v, want ErrFontHeldByApp", err)
	}
	if err := RemoveAppFont("Inter"); err != nil {
		t.Fatal(err)
	}
	wf, ok := webFontByID("inter")
	if !ok || wf.FromApp || wf.StoreURL != store.StoreURL || string(wf.Sources[0].Data) != "store bytes" {
		t.Errorf("the store copy did not come back intact: %+v", wf)
	}
	if err := RemoveAppFont("Inter"); !errors.Is(err, ErrAppFont) {
		t.Errorf("removing a store font: err = %v, want ErrAppFont", err)
	}
}

// TestAppFontWinsOverADocument: whichever arrives first, the app holds the
// family; a document's own file is pushed out (and its faces released from
// the browser), and the document leaving does not take the app's font.
func TestAppFontWinsOverADocument(t *testing.T) {
	resetDocFontState(t)
	var released []string
	releaseDocFontFaces = func(owner any, ids []string) {
		for _, id := range ids {
			who := "doc"
			if owner == appFontOwner {
				who = "app"
			}
			released = append(released, who+":"+id)
		}
	}
	store := storeFont("cardinal", "Cardinal")
	if err := registerWebFont(store); err != nil {
		t.Fatal(err)
	}
	core := &fakeCore{}
	docFace := WebFontSource{Data: fontBytes("\x00\x01\x00\x00", 10)}
	if err := addDocFont(t, core, "Cardinal", docFace); err != nil {
		t.Fatal(err)
	}
	appFace := WebFontSource{Data: fontBytes("OTTO", 12)}
	if err := addAppFont(t, "Cardinal", AppFontOptions{Embed: true}, appFace); err != nil {
		t.Fatal(err)
	}
	wf, _ := webFontByID("cardinal")
	if !wf.FromApp || !bytes.Equal(wf.Sources[0].Data, appFace.Data) {
		t.Fatalf("the document's font kept the slot: %+v", wf)
	}
	// Natively nothing is handed to a browser, so nothing is released;
	// the push-out itself is what registerAppFont reports.
	if err := addDocFont(t, core, "Cardinal", docFace); !errors.Is(err, ErrFontHeldByApp) {
		t.Errorf("document font after the app's: err = %v, want ErrFontHeldByApp", err)
	}
	dropDocumentFonts(core, false)
	if wf, _ := webFontByID("cardinal"); !wf.FromApp {
		t.Errorf("the document leaving took the app's font: %+v", wf)
	}
	// The store copy the document had set aside passed to the app font.
	if err := RemoveAppFont("Cardinal"); err != nil {
		t.Fatal(err)
	}
	if wf, _ := webFontByID("cardinal"); wf.StoreURL != store.StoreURL {
		t.Errorf("the store copy behind the document's font was lost: %+v", wf)
	}
	if len(released) != 1 || released[0] != "app:cardinal" {
		t.Errorf("released %v, want the app's faces only", released)
	}
}

// TestRegisterAppFontPushesTheDocumentFont pins what the browser path
// relies on: registerAppFont reports the document font it took the slot
// from, with its owner, so its faces can be released.
func TestRegisterAppFontPushesTheDocumentFont(t *testing.T) {
	resetDocFontState(t)
	core := &fakeCore{}
	if err := addDocFont(t, core, "Heike", WebFontSource{Data: fontBytes("wOF2", 4)}); err != nil {
		t.Fatal(err)
	}
	pushed, err := registerAppFont("Heike", []WebFontSource{{Data: fontBytes("wOF2", 4), Format: "woff2"}}, AppFontOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if pushed == nil || pushed.owner != EditorCore(core) || pushed.ID != "heike" {
		t.Errorf("pushed = %+v, want the document's font with its owner", pushed)
	}
	pushed, err = registerAppFont("Heike", []WebFontSource{{Data: fontBytes("wOF2", 4), Format: "woff2"}}, AppFontOptions{})
	if err != nil || pushed != nil {
		t.Errorf("replacing an app font pushed %+v (err %v), want nothing", pushed, err)
	}
}

func TestRemoveAppFontRefuses(t *testing.T) {
	resetDocFontState(t)
	if err := RemoveAppFont("Nunca"); !errors.Is(err, ErrAppFont) {
		t.Errorf("unknown family: err = %v, want ErrAppFont", err)
	}
	if err := RemoveAppFont(`a"b`); !errors.Is(err, ErrAppFont) {
		t.Errorf("not a family name: err = %v, want ErrAppFont", err)
	}
	if err := addAppFont(t, "Um", AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 4)}); err != nil {
		t.Fatal(err)
	}
	if err := addAppFont(t, "Dois", AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 4)}); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAppFont("Um"); err != nil {
		t.Fatal(err)
	}
	fonts := InstalledWebFonts()
	if len(fonts) != 1 || fonts[0].Label != "Dois" {
		t.Errorf("after removing one of two: %v", fonts)
	}
}

// TestAppFontBrowserPathReleasesThePushedFaces drives AddAppFontData's
// browser path with a fake install: the document font the app pushed out
// has its faces released from the page, under ITS owner, before the app's
// faces are activated; a refused install activates nothing.
func TestAppFontBrowserPathReleasesThePushedFaces(t *testing.T) {
	resetDocFontState(t)
	core := &fakeCore{}
	if err := addDocFont(t, core, "Heike", WebFontSource{Data: fontBytes("wOF2", 4)}); err != nil {
		t.Fatal(err)
	}
	var log []string
	releaseDocFontFaces = func(owner any, ids []string) {
		who := "app"
		if owner == EditorCore(core) {
			who = "doc"
		}
		for _, id := range ids {
			log = append(log, "release "+who+":"+id)
		}
	}
	installDocFontFaces = func(owner any, id, family string, srcs []WebFontSource,
		done func([]WebFontSource, func(), error)) {
		done(srcs, func() { log = append(log, "activate "+id) }, nil)
	}
	if err := addAppFont(t, "Heike", AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 6)}); err != nil {
		t.Fatal(err)
	}
	want := []string{"release doc:heike", "activate heike"}
	if len(log) != len(want) || log[0] != want[0] || log[1] != want[1] {
		t.Errorf("browser steps = %v, want %v", log, want)
	}

	log = nil
	installDocFontFaces = func(owner any, id, family string, srcs []WebFontSource,
		done func([]WebFontSource, func(), error)) {
		done(nil, nil, ErrAppFont) // the browser accepted no file
	}
	if err := addAppFont(t, "Outra", AppFontOptions{}, WebFontSource{Data: fontBytes("wOF2", 6)}); err == nil {
		t.Error("a font the browser refused was reported installed")
	}
	if _, ok := webFontByID("outra"); ok || len(log) != 0 {
		t.Errorf("refused font: registered=%v, browser steps %v", ok, log)
	}
}
