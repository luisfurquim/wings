//go:build !js

package wtextepub

// Native only. Under GOOS=js the install is handed to a browser's FontFace
// API, asynchronously, and the Node harness these tests run on has neither
// — there the path through the browser is checked in a real one. Natively
// wtext registers the font synchronously with nothing else behind it, which
// is exactly what makes the whole import → export loop observable here.

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/luisfurquim/wings/wtext"
)

func installedFont(label string) (wtext.WebFont, bool) {
	for _, wf := range wtext.InstalledWebFonts() {
		if wf.Label == label {
			return wf, true
		}
	}
	return wtext.WebFont{}, false
}

// TestImportInstallsTheBooksOwnFont is the feature end to end, natively:
// the file the book carries is what gets installed, as a font that belongs
// to the document; a font that cannot be used falls back to the stores'
// door instead of being installed; and the export hands the same bytes
// back, so a second import finds the very file the first one did.
func TestImportInstallsTheBooksOwnFont(t *testing.T) {
	cardinal := fakeFont("\x00\x01\x00\x00", "cardinal-regular", 4096)
	cardinalItalic := fakeFont("OTTO", "cardinal-italic", 2048)
	sheet := `@font-face { font-family: "Heike Cardinal"; src: url(../fonts/cardinal.ttf) }
@font-face { font-family: "Heike Cardinal"; font-style: italic; src: url(../fonts/cardinal-i.otf) }
@font-face { font-family: "Heike Obfuscated"; src: url(../fonts/scrambled.otf) }
@font-face { font-family: "Heike Huge"; src: url(../fonts/huge.woff2) }
@font-face { font-family: "Heike Absent"; src: url(../fonts/nowhere.woff2) }
.titulo { font-family: "Heike Cardinal", serif }
.corpo { font-family: "Heike Obfuscated", "Heike Huge", "Heike Absent", serif }`
	epub := fontBook(t, "", map[string][]byte{
		"css/book.css":         []byte(sheet),
		"fonts/cardinal.ttf":   cardinal,
		"fonts/cardinal-i.otf": cardinalItalic,
		"fonts/scrambled.otf":  []byte("\x9c\x1f\xa0\x33 what an obfuscated font looks like from outside"),
		"fonts/huge.woff2":     fakeFont("wOF2", "huge", wtext.MaxDocFontFileLen),
	})

	core := &fakeCore{}
	if err := importAction(core, epub); err != nil {
		t.Fatal(err)
	}
	wf, ok := installedFont("Heike Cardinal")
	if !ok {
		t.Fatal("the book's own font was not installed")
	}
	if !wf.FromDocument || wf.StoreURL != "" {
		t.Errorf("installed as %+v, want a document font with no store URL", wf)
	}
	if len(wf.Sources) != 2 {
		t.Fatalf("installed %d faces, want regular and italic", len(wf.Sources))
	}
	if !bytes.Equal(wf.Sources[0].Data, cardinal) || wf.Sources[0].Format != "ttf" || wf.Sources[0].Style != "normal" {
		t.Errorf("regular face altered on the way in: format %q style %q, %d bytes", wf.Sources[0].Format, wf.Sources[0].Style, len(wf.Sources[0].Data))
	}
	if !bytes.Equal(wf.Sources[1].Data, cardinalItalic) || wf.Sources[1].Format != "otf" || wf.Sources[1].Style != "italic" {
		t.Errorf("italic face altered on the way in: %+v", wf.Sources[1].Style)
	}
	for _, unusable := range []string{"Heike Obfuscated", "Heike Huge", "Heike Absent"} {
		if _, ok := installedFont(unusable); ok {
			t.Errorf("%q was installed from a file that is not a usable font", unusable)
		}
	}

	// Export: the document's rules name the family, so its files go back —
	// the same bytes — with a format hint a reader understands.
	fonts := usedWebFonts(core.content)
	var mine []EmbeddedFont
	for _, f := range fonts {
		if f.Family == "Heike Cardinal" {
			mine = append(mine, f)
		}
	}
	if len(mine) != 2 || !bytes.Equal(mine[0].Data, cardinal) || !bytes.Equal(mine[1].Data, cardinalItalic) {
		t.Fatalf("the export does not carry the document's font files unchanged: %d files", len(mine))
	}
	returned, _ := documentFontReport(core.content)
	if len(returned) != 1 || returned[0] != "Heike Cardinal" {
		t.Errorf("export report names %q as returned to the book, want Heike Cardinal", returned)
	}
	out, err := Build(core.content, "pt-BR", "Heike", Config{Title: "Heike", Fonts: mine})
	if err != nil {
		t.Fatal(err)
	}

	// Second import, from the book this editor wrote: same files again.
	book, err := Open(out)
	if err != nil {
		t.Fatal(err)
	}
	doc, faces, err := book.document(book.Chapters()[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc, `format("truetype")`) || !strings.Contains(doc, `format("opentype")`) {
		t.Errorf("exported @font-face lacks the CSS format names:\n%s", doc)
	}
	again := book.fontFiles(faces).faces["heike cardinal"]
	if len(again) != 2 || !bytes.Equal(again[0].Data, cardinal) || !bytes.Equal(again[1].Data, cardinalItalic) {
		t.Fatalf("round trip changed the font files: got %d faces", len(again))
	}
	if again[1].Style != "italic" {
		t.Errorf("round trip lost the italic descriptor: %q", again[1].Style)
	}
}

// TestAppFontsOnExportAndImport: an app font the document uses goes into
// the book only if the app allowed embedding; and importing a book that
// carries the same family leaves the app's font in place, unasked.
func TestAppFontsOnExportAndImport(t *testing.T) {
	appBytes := fakeFont("OTTO", "app-garamond", 1024)
	for _, fam := range []string{"Heike App Embed", "Heike App Screen"} {
		embed := fam == "Heike App Embed"
		var err error
		wtext.AddAppFontData(fam, []wtext.WebFontSource{{Data: appBytes}}, wtext.AppFontOptions{Embed: embed}, func(e error) { err = e })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = wtext.RemoveAppFont(fam) })
	}
	content := `<!DOCTYPE html><html><head><style>
.a { font-family: "Heike App Embed", serif }
.b { font-family: "Heike App Screen", serif }
</style></head><body><p class="a">x</p><p class="b">y</p></body></html>`
	var names []string
	for _, f := range usedWebFonts(content) {
		names = append(names, f.Family)
	}
	if strings.Join(names, ",") != "Heike App Embed" {
		t.Errorf("export embeds %v, want only the font the app allowed", names)
	}

	bookBytes := fakeFont("\x00\x01\x00\x00", "book-own", 2048)
	epub := fontBook(t, "", map[string][]byte{
		"css/book.css":  []byte(`@font-face { font-family: "Heike App Embed"; src: url(../fonts/own.ttf) } .t { font-family: "Heike App Embed" }`),
		"fonts/own.ttf": bookBytes,
	})
	var logged bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logged)
	core := &fakeCore{}
	err := importAction(core, epub)
	log.SetOutput(prev)
	if err != nil {
		t.Fatal(err)
	}
	// The book's file and the stores are not even asked: the log says the
	// app provides the family, and nothing about falling back to a store.
	if out := logged.String(); !strings.Contains(out, "the app provides that font") || strings.Contains(out, "asking the font stores") {
		t.Errorf("import log:\n%s", out)
	}
	wf, ok := installedFont("Heike App Embed")
	if !ok || !wf.FromApp || wf.FromDocument || !bytes.Equal(wf.Sources[0].Data, appBytes) {
		t.Errorf("after importing a book with the same family: %+v", wf)
	}
}
