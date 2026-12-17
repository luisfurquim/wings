package wtext

// Fonts the APP supplies as bytes — the fourth door into the webfont
// registry, beside the two store doors (fontstore.go) and a document's own
// files (docfont.go).
//
// An app that edits a known kind of work brings its own typography: a book
// production tool has the book's faces on hand, licensed by whoever runs
// it, and wants them in the editor for every chapter it opens. A document
// font cannot do that — it belongs to one document and leaves with it — and
// a store font only exists if a libre catalog happens to carry the face.
//
// What sets an app font apart:
//
//   - It serves every document and stays until the app removes it
//     (RemoveAppFont). Loading another document does not touch it.
//   - It wins over a store copy and over a document's own file of the same
//     family: the app's choice is explicit, and a document may come from
//     anywhere. A store copy it stands in front of comes back when it is
//     removed; a document's file it pushed aside does not — the document
//     installs it again the next time it is loaded.
//   - It has no store URL and is never written into a document: nothing
//     travels by reference (style libraries, wtfont.* properties) and the
//     bytes are not kept in the browser's private store. Keeping them is
//     the app's business — it had them to begin with — and so is their
//     license.
//   - An export embeds it when the document uses it, unless the app
//     installed it display-only (AppFontOptions.Embed false, the default).
//
// The bytes get the same vetting as a document's: magic number, a size
// bound, and the browser's font sanitizer has the last word. The app is
// trusted with the choice of fonts, not with their contents — they may
// well have come from a file a user picked.

import (
	"errors"
	"fmt"
)

// Bounds of the app-font door.
const (
	// MaxAppFontFileLen bounds one font file the app supplies: the store
	// bound, since the app is choosing the font as deliberately as an
	// allowlisted store would.
	MaxAppFontFileLen = MaxFontFileLen
	// MaxAppFontFaces bounds the files of one app family (one per style,
	// weight and unicode range).
	MaxAppFontFaces = 64
)

var (
	// ErrAppFont reports an app font that cannot be installed (no usable
	// face, a family that is not a name, a full registry) or removed (the
	// family is not an app font).
	ErrAppFont = errors.New("wtext: app font refused")
	// ErrFontHeldByApp reports a store font or a document's own font that
	// was not installed because the app provides that family itself.
	ErrFontHeldByApp = errors.New("wtext: the app provides this font")
)

// AppFontOptions are the app's choices for one font.
type AppFontOptions struct {
	// Embed lets an export put the font's files in the book when the
	// document uses it. false — the default — shows the font in the
	// editor only: embedding is redistribution, and a license that allows
	// one does not always allow the other, so it must be asked for.
	Embed bool
}

// appFontOwner is the owner key of app fonts' faces in the browser: no
// editor is ever equal to it, so no content load releases them.
type appOwner struct{}

var appFontOwner any = appOwner{}

// AddAppFontData installs a font from bytes the app supplies, for every
// document, until RemoveAppFont. faces carry Data and the @font-face
// descriptors (Style, Weight, Range); Format is sniffed from the bytes and
// URL is ignored. Adding a family the app already installed replaces it.
//
// Each file is checked by magic number and size (MaxAppFontFileLen), a
// family holds at most MaxAppFontFaces files, and the browser has the last
// word: a file its font sanitizer rejects is not installed and will not be
// embedded by an export. done receives nil when at least one face was
// installed. Asynchronous in the browser; under the native toolchain the
// font is registered synchronously and nothing else happens.
func AddAppFontData(family string, faces []WebFontSource, opt AppFontOptions, done func(err error)) {
	finish := func(err error) {
		if err != nil {
			G.Logf(1, "wtext: app font %q: %v\n", family, err)
		}
		if done != nil {
			done(err)
		}
	}
	fontMu.Lock()
	disabled := webFontsDisabled
	fontMu.Unlock()
	if disabled {
		finish(ErrWebFontsDisabled)
		return
	}
	family, srcs, err := checkFontFaces(ErrAppFont, family, faces, MaxAppFontFaces, MaxAppFontFileLen)
	if err != nil {
		finish(err)
		return
	}
	id := fontSlug(family)
	if installDocFontFaces == nil {
		_, err := registerAppFont(family, srcs, opt)
		finish(err)
		return
	}
	installDocFontFaces(appFontOwner, id, family, srcs, func(loaded []WebFontSource, activate func(), err error) {
		var pushed *WebFont
		if err == nil {
			pushed, err = registerAppFont(family, loaded, opt)
		}
		if err != nil {
			finish(err) // never activated: the faces just go away
			return
		}
		if pushed != nil && releaseDocFontFaces != nil {
			releaseDocFontFaces(pushed.owner, []string{pushed.ID})
		}
		activate()
		finish(nil)
	})
}

// registerAppFont puts an app font in the registry, taking the family's
// slot from whatever holds it. A store copy is set aside (displaced) and
// returns on RemoveAppFont. A document's own font is pushed out and
// returned, so the caller takes its faces out of the browser; the store
// copy THAT font stood in front of passes to the app font. An app font
// already in the slot is replaced.
func registerAppFont(family string, srcs []WebFontSource, opt AppFontOptions) (pushed *WebFont, err error) {
	id := fontSlug(family)
	fontMu.Lock()
	at := -1
	var displaced *WebFont
	for i, wf := range webFonts {
		if wf.ID != id {
			continue
		}
		at = i
		switch {
		case wf.FromApp:
			displaced = wf.displaced
		case wf.FromDocument:
			doc := wf
			pushed = &doc
			displaced = wf.displaced
		default:
			store := wf
			displaced = &store
		}
		break
	}
	if at < 0 && len(webFonts) >= maxWebFonts {
		fontMu.Unlock()
		return nil, fmt.Errorf("%w: webfont registry full (%d)", ErrAppFont, maxWebFonts)
	}
	delete(embeddedFamilies, id)
	f := WebFont{
		ID:          id,
		Label:       family,
		Family:      `"` + family + `"`,
		Sources:     srcs,
		FromApp:     true,
		DisplayOnly: !opt.Embed,
		displaced:   displaced,
	}
	if at >= 0 {
		webFonts[at] = f
	} else {
		webFonts = append(webFonts, f)
	}
	fontMu.Unlock()
	notifyWebFonts()
	return pushed, nil
}

// RemoveAppFont takes an app font out of the registry and the browser. A
// store copy it stood in front of comes back. A family that is not an app
// font is an error, and nothing changes.
func RemoveAppFont(family string) error {
	family, err := cleanFamilyName(family)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrAppFont, err)
	}
	id := fontSlug(family)
	fontMu.Lock()
	at := -1
	for i, wf := range webFonts {
		if wf.ID == id && wf.FromApp {
			at = i
			break
		}
	}
	if at < 0 {
		fontMu.Unlock()
		return fmt.Errorf("%w: %q is not an app font", ErrAppFont, family)
	}
	if d := webFonts[at].displaced; d != nil {
		webFonts[at] = *d
	} else {
		last := len(webFonts) - 1
		copy(webFonts[at:], webFonts[at+1:])
		webFonts[last] = WebFont{} // let the bytes go
		webFonts = webFonts[:last]
	}
	fontMu.Unlock()
	if releaseDocFontFaces != nil {
		releaseDocFontFaces(appFontOwner, []string{id})
	}
	notifyWebFonts()
	return nil
}
