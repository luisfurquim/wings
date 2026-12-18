---
name: wings-widgets
description: Use WINGS's built-in widgets instead of hand-rolling them — button (w-button), text input (w-input), rich-text editor (w-text), tabbed containers (w-tabs/w-tabbutton/w-tab), dialogs (w-dialog), multi-select combobox (w-combobox), record navbar (w-navbar), and the skin picker (skin-switcher). Use when an app needs any of these controls.
---

# Built-in widgets

WINGS ships custom elements for common UI so you don't hand-roll them. Each is
**blank-imported** to register, then used as a tag in your template. They emit
**component events** routed to your parent handlers with `@event="handler"` —
the same mechanism in `wings-component` (handler is a `func(args ...any)` set in
`Render`; remember the `TriggerHandler(nil)` placeholder in `InitData`).

Note on names: `@event` attribute values (handler names) may be camelCase —
attribute *values* are not lowercased. But any **bound attribute name** you pass
a widget (e.g. `nav_input`) must be snake_case (gotcha #1).

## Button — `w-button`

```go
import _ "github.com/luisfurquim/wings/widget/button"
```
```html
<w-button variant="primary" @click="onSave">Save</w-button>
<w-button variant="danger" size="sm" shape="pill">Delete</w-button>
<w-button loading="true">Saving…</w-button>

<!-- icon slots -->
<w-button variant="primary">
  <svg slot="prefix">…</svg>
  Submit
</w-button>
```

Attributes:
- `variant` — `secondary` (default) | `primary` | `ghost` | `danger` | `success`
- `size`    — `sm` | `md` (default) | `lg`
- `shape`   — `default` | `pill` | `square`
- `type`    — native-like form behavior: inside a `<form>`, a click submits it
  (`requestSubmit`, so constraint validation runs first — invalid `w-input`s
  block it) or, with `type="reset"`, resets it; `type="button"` opts out.
  Irrelevant outside a form.
- `loading` — `"true"` shows a spinner; button is non-interactive while loading
  (and never submits)
- `disabled` — standard HTML; reflected to inner `<button>` for a11y + keyboard

**Boolean attributes take the value `"true"`** (not bare presence) because the
WINGS observed-attribute system uses `coerceToType` against the InitData default:
`loading="true"` sets the bool to `true`; bare `loading` sets it to `false`.
Exception: `disabled` is a standard HTML boolean and IS handled by bare presence.

Clicks bubble naturally through open shadow DOM — use `@click` on the host as normal.
No Go-side `Render` logic needed for clicks.

**CSS hooks**: `::part(root)`, `::part(prefix)`, `::part(label)`, `::part(suffix)`,
`::part(spinner)`. Host attributes: `[variant]`, `[size]`, `[shape]`, `[disabled]`,
`[loading]`. All `--wings-button-*` tokens apply (see `wings-skins`).

## Text input — `w-input`

```go
import _ "github.com/luisfurquim/wings/widget/input"
```
```html
<w-input label="Email" type="email" placeholder="you@example.com"
         helper="We'll never share this."
         required="true" clearable="true"
         @change="onEmailChange" @clear="onEmailClear"></w-input>

<!-- password with icon prefix via slot -->
<w-input label="Password" type="password">
  <svg slot="prefix">…</svg>
</w-input>

<!-- show validation error from parent -->
<w-input label="Username" error="{{user_error}}"></w-input>
```

Attributes (all observed — template re-syncs on change):
- `type`      — `text` (default) | `email` | `password` | `search` | `number` | `tel` | `url`
- `label`     — label text; activates the label zone. Use `<slot name="label">` for HTML.
- `placeholder`/`value`/`helper`/`error`/`maxlength` — as expected
- i18n: `label`, `helper`, `error` (and `placeholder`) are translatable
  attributes by default — `gen_i18n` indexes them and they switch on `SetLang`.
  No extra wiring; add `translate="no"` on the element to opt a value out.
- `size`      — `sm` | `md` (default) | `lg`
- `required`  — `"true"` shows the `*` mark (same boolean convention as `w-button`)
- `clearable` — `"true"` shows × when field has content
- `disabled`  — standard HTML; reflected to inner `<input>`

**Surface form** (outlined / filled / underlined) is controlled by the active
**Material skin**, not by a per-instance attribute. Apply `wings.ApplySkin("filled")`
(or `"underlined"`) globally; all inputs update immediately. See `wings-skins`.

Events (native semantics): `@input` args[0] = current string value, fires on
every keystroke; `@change` args[0] = current string value, fires when the user
leaves the field (blur), after the two-way write-back — a bound
FieldCodec/Validator has already run. `@clear` fires when × is clicked.

**Form participation**: `w-input` is form-associated. Inside a native `<form>`,
an invalid field (native constraints or a bound Validator) blocks
`form.checkValidity()`/submission; give the host a `name` attribute and the
value is included in the submitted data. `form.reset()` (or a
`w-button type="reset"`) restores fields to their default and clears
validation; an ancestor `<fieldset disabled>` disables the field.

### Typed two-way binding + native validation

Bind a **pointer** to a typed field with `&value` and `w-input` validates it on
blur, natively. The field type owns the string conversion (so its Go type is
never replaced by a raw string) and returns a message **id** — never literal
text — so the message stays in HTML and is translated by `gen_i18n`.

Use a ready-made type from `wings/field`:

```go
import "github.com/luisfurquim/wings/field"

// in the parent component's InitData()
"email": field.NewEmail("email-bad"),            // POINTER; "email-bad" = message id
"age":   field.NewInt(0, 120, "age-nan", "age-bad"), // distinct not-a-number / range ids
```
```html
<w-input type="email" required="true" &value="{{email}}">
  <span slot="errors" id="email-bad">Invalid email address</span>
</w-input>
```

`field` provides `NewText()`, `NewEmail(id)`, `NewInt(min,max,notIntID,rangeID)`,
`NewPattern(re,id)`. Empty is always valid — use `required="true"` for empties.

For custom rules, implement the two small interfaces yourself:

```go
type Email struct{ raw string }
func (e *Email) FromString(s string) { e.raw = strings.TrimSpace(s) }   // ingest
func (e *Email) String() string      { return e.raw }                    // project back
func (e *Email) Validate() string {                                      // "" = valid
    if e.raw == "" || strings.Contains(e.raw, "@") { return "" }
    return "email-bad"   // id of a <span slot="errors"> below the field
}
```

Rules:
- Bind a **`*Type`** (pointer), not a value — pointer-receiver methods must satisfy
  `wings.FieldCodec`/`wings.Validator`, else the bind logs and keeps the value.
- `Validate()` returns a **message id**, resolved against `<span slot="errors" id="…">`
  children (translated in place). Empty string = valid.
- Native validity participates in `form.checkValidity()` — the host is a
  form-associated custom element (ElementInternals mirrors the inner input's
  ValidityState), so a wrapping `<form>` will not submit while any field is
  invalid. The message also shows below the field.
- A static `error="…"` attribute still works for manually-driven errors.

**Host state attributes** (set by the widget for external CSS hooks):
- `[data-focused]`   — present while the `<input>` has focus
- `[data-has-value]` — present while value ≠ `""`
- `[data-empty]`     — present while value = `""`
- `[data-invalid]`   — present when `error` attribute is non-empty

Floating label (pure external CSS, zero Go changes):
```css
w-input[data-focused]::part(label),
w-input[data-has-value]::part(label) {
  transform: translateY(-1.5em) scale(0.8);
  color: var(--wings-primary);
}
```

**CSS hooks**: `::part(root)`, `::part(label-wrap)`, `::part(label)`,
`::part(required-mark)`, `::part(field)`, `::part(prefix)`, `::part(input)`,
`::part(suffix)`, `::part(clear-btn)`, `::part(feedback)`, `::part(helper)`,
`::part(error)`, `::part(count)`. All `--wings-input-*` tokens apply (see `wings-skins`).

Named slots: `label`, `prefix`, `suffix`, `helper`, `error`.

---

## Tabs — `w-tabs` / `w-tabbutton` / `w-tab`

```go
import (
	_ "github.com/luisfurquim/wings/widget/tabs"
	_ "github.com/luisfurquim/wings/widget/tabbutton"
	_ "github.com/luisfurquim/wings/widget/tab"
)
```
`w-tabs` is **controlled**: the visible panel is the host's `active` (a `w-tab`
`tid` or index). Two shapes:

```html
<!-- Shape 1: buttons + panels as adjacent children; a click sets active for you -->
<w-tabs mode="panel">
  <w-tabbutton active>Overview</w-tabbutton>
  <w-tab><h2>Overview</h2>…</w-tab>
  <w-tabbutton>Details</w-tabbutton>
  <w-tab>…</w-tab>
</w-tabs>

<!-- Shape 2: headless/controlled — no w-tabbutton; you drive `active` -->
<w-tabs mode="detached" active="{{current}}">
  <w-tab tid="a">…</w-tab>
  <w-tab tid="b">…</w-tab>
</w-tabs>
```
Modes: `panel` (default), `detached` (chip buttons, transparent panels), `menu`
(left column), `accordion` (each button becomes a native `<summary>`; a `w-tab`
with `active` starts open). `@change` on `w-tabs` fires `args[0]` = selected tid
on user action (not at init, not for programmatic `active`). Panels keep their
DOM across switches. **Don't reinvent tabs with `?cond` + click handlers — use
this.** (For one-button-to-one disclosure, native `<details>` is fine.)

## Dialog — `w-dialog`

```go
import _ "github.com/luisfurquim/wings/widget/dialog"
```
```html
<w-dialog ?show_save_dialog title="Unsaved changes"
          buttons="save,discard,cancel"
          @save="on_save" @discard="on_discard" @cancel="on_cancel">
  <p>You have unsaved changes.</p>   <!-- content via slot -->
</w-dialog>
```
- Visibility is **the parent's** to control: a `?show_…` conditional on the tag
  (toggle the bool in your data to open/close).
- `buttons` is the authoritative, ordered set; valid ids: `save`, `discard`,
  `overwrite`, `cancel`. Each fires the matching event (`@save`, …).
- `title` optional; body goes in the default slot.
- **Escape and a click on the backdrop press Cancel** (only when `cancel` is in
  `buttons` — a dialog without it demands an explicit choice). Escape goes to
  the topmost dialog and is skipped if something already `preventDefault`ed
  it. The box never outgrows the viewport (`--wings-dialog-viewport-margin`,
  default 16px): header and buttons stay, the content scrolls.
- **Don't nest a `<w-dialog>` inside a `<w-tab>` panel (or anything else whose
  own CSS sets a non-`none` `backdrop-filter`, `filter`, `transform`, or
  `contain`)** — its overlay is `position: fixed`, meant to cover the
  viewport, but a fixed-position element is positioned relative to the
  nearest ancestor that establishes a new containing block instead, and
  `w-tab`'s `:host` sets `backdrop-filter: blur(var(--wings-surface-blur,
  0))` unconditionally (its atmosphere-opt-in convention) — `blur(0)` still
  counts as non-`none` per spec, even doing nothing visually. The symptom is
  exactly "dark overlay tint, no visible box": the dialog rendered, just
  scrolled off with the ancestor's own content instead of centering on the
  viewport. If you must open one from inside such a container (this is
  exactly why `w-text`'s own help dialog does it), create/mount the
  `<w-dialog>` at `document.body` instead of in place — but note wings'
  `@save`/`@cancel`/… attribute wiring resolves its handler by walking UP the
  DOM ancestor chain from the dialog, so it can no longer reach a handler
  declared on an ancestor once the dialog sits outside that tree; wire a
  plain DOM listener directly on the internal button instead
  (`dlg.shadowRoot.querySelector("#dlg-cancel")` — present synchronously the
  moment the element is created, since its default `InitData` already shows
  it before `Render` ever runs).

## Rich-text editor — `w-text`

```go
import (
	_ "github.com/luisfurquim/wings/widget/text"
	_ "github.com/luisfurquim/wings/widget/button"   // toolbar is built from these
	_ "github.com/luisfurquim/wings/widget/combobox"
)
```
```html
<w-text label="Biography" profile="basic" placeholder="Tell readers…"
        &value="{{bio}}"></w-text>
```
A pluggable `contenteditable` editor in the `w-input` family. Bind `&value` to a
`FieldCodec` (e.g. `field.NewText()`): it seeds the editor and reads back on
blur, as a **complete EPUB-style document** — the head `<style>` carries the
CSS of the named classes the content uses, so styles round-trip through
storage (loading also accepts a bare fragment; head rules are re-validated
before adoption). Attributes: `label`, `profile` (default `"basic"`),
`placeholder`, `helper`, `error`, `required`, `disabled`, `inspect`,
`maximizable`. Events: `@input`
(coalesced, args[0] = HTML) and `@change` (on blur after write-back). Form
lifecycle like `w-input` (`form.reset()` restores mount-time content **and**
clears undo; `<fieldset disabled>` → read-only). `::part()` surfaces include
`toolbar`, `editor` and `tip`; host reflects `[data-focused]`/`[data-empty]`/…
**Height:** the editing area grows up to `--wings-text-max-height` (default
`70vh`) and then scrolls — never stretches the page; `--wings-text-height`
fixes it (and caps it). Set them in `style` or the app's CSS, not by
wrapping the editor in a fixed-height box.

**`inspect`** adds a CSS-inspector toggle to the toolbar: while on, hovering
the text lists the selectors in effect at that point. A loaded document's own
stylesheet is carried with its selectors verbatim (a book's `p.haikai`,
`.chtitle *`) and rendered by the browser, so most of an imported document's
formatting comes from rules the user can neither apply nor remove and which
stay out of the style picker — this is how they become findable. Selectors
only, never declarations; nothing shows where no rule reaches. Supply
`wtext-inspect` and `wtext-inspect-help` in `slot="labels"`.

**`maximizable`** adds a toolbar button that lets the editor fill the browser
TAB (not the screen); the button again or Escape restores. The host gets
`[data-maximized]`. It works inside `w-tab`/skins because the host goes to the
top layer as a popover — do NOT wrap the editor in your own `position:fixed`
overlay for this. Supply `wtext-maximize`, `wtext-restore` and
`wtext-maximize-help` in `slot="labels"`.

**Don't hand-roll a `contenteditable`** — the security model is the whole point
and it is not something to reproduce ad hoc. Everything entering the document
(typing, paste, drop, and the initial `&value`, which may be stored/untrusted)
is sanitized by allowlist-copy through the browser's own `DOMParser`, so
scripts, `on*` handlers, `<img>`/`<iframe>`, and `javascript:`/`data:`
links can't exist in content. A pasted element's `style=""` is never copied
verbatim either — `epubhtml.FilterCSS` (the lenient counterpart to
`SanitizeCSS`: drops what it doesn't recognize instead of rejecting the
whole declaration list, since a real document's inline style routinely
mixes a couple of supported properties with several this profile was
never meant to carry) reduces it to what the profile supports and the
survivors are registered as a class (`PasteClassName`, a deterministic
hash so identical styles repeated across many pasted elements share one
class). Native formatting (Ctrl+B, mobile callouts) is
intercepted — formatting happens only via the toolbar; a stray `<b>`/`<i>`
from a native path the intercept misses still canonicalizes to
`<strong>`/`<em>`, and content that already carries those tags (pasted,
loaded) round-trips as written. A pasted paragraph break expressed as 2+
consecutive `<br>` (some sources never wrap a paragraph in its own block) is
split into real block boundaries; one `<br>` stays a literal line break. A
mark-shaped wrapper whose actual children are blocks is unwrapped rather than
forced inline — Google Docs wraps its whole clipboard export in a
`<b style="font-weight:normal" id="docs-internal-guid-…">` purely to cancel
`<b>`'s default rendering, holding real `<p>`s despite `<b>` being inline-only
per spec; naively canonicalizing it to `<strong>` would both falsely bold the
paste and dissolve every paragraph inside it as "block inside inline".
Undo/redo is the editor's own, DOM-level and
bounded. Toggling a mark with a collapsed caret arms it as **pending** (Word
behaviour: the next typing comes out marked, or escapes the mark when
toggling off inside one; moving the caret first disarms) — in plugin terms,
`Wrap`/`Unwrap` on a collapsed selection arm instead of no-op, and `InMark`
reads the armed state back so toolbar toggles light up correctly. A
non-collapsed toggle over part of a range (`Wrap`/`Unwrap`/`ApplyClass`/
`RemoveClass`) carves and lifts text nodes, restructuring the DOM without
touching its text content — the core re-locates and reapplies the same
selection by character offset afterward, so the selection a plugin sees
next is the one the user actually acted on, not a leftover fragment or a
stale reference to a node the mutation moved.

The stock `basic` profile gives a bold/italic/underline/code toolbar + a block picker
(`p`, `h1`–`h6`, `blockquote`, `pre`). **Bold, Italic and Underline are
CSS (`wt-b`/`wt-i`/`wt-u`), not `<strong>`/`<em>`/`<u>`** — a
toolbar click is a visual toggle for nearly every user, not an assertion of
semantic importance, and `StyleToolbar.CreateStyle` only ever captures CSS
classes: a mark-based bold would silently vanish when a style built from bold
text got reapplied elsewhere. `code` stays a real mark (structural, not a
font weight); `<strong>`/`<em>` remain valid content, just not what the stock
buttons produce — the toggle still *recognizes* them, though: pasted text
that arrived as `<strong>` lights up Bold and can be cleared from the
toolbar, same as `wt-b` text, via `DualMarkToggle("wt-b", "strong")`/
`DualMarkActive("wt-b", "strong")`. **Don't build a custom Bold/Italic on
`Wrap(Strong())` for the CreateStyle reason above, and don't use the plain
`ClassMarkToggle`/`ClassMarkActive` pair either** unless you're sure the
content your profile handles never arrives with the semantic mark already
on it (register the class via `InitPlugin` either way).
Two more stock toolbars compose with `basic` — don't rebuild what they
already do:

- **`wtext.FontToolbar{}`** — font face/size pickers + the four alignment
  toggles. Configurable `Faces`/`Sizes`; defaults are the CSS generic
  families PLUS curated web-safe named stacks (Georgia, Palatino, Times,
  Arial, Verdana, Trebuchet, Courier — always end a custom stack in a
  generic). The face picker previews each option in its own typeface: set
  `wtext.Option.Font` (flows to w-combobox's per-option `font` key; applied
  as a style.fontFamily PROPERTY assignment — never interpolate font strings
  into a style attribute, that's an injection vector). WEBFONTS come only
  from the HARD-CODED store allowlist (Google Fonts, Bunny Fonts — libre
  catalogs, which is what legitimizes EPUB embedding): the user pastes a
  store URL into the face picker (Enter → `@notinlist`), or the webdev
  calls `wtext.AddFont(url, done)`; NEVER try to fetch a font from any
  other origin — the parsers re-verify every file URL against the
  store's hosts and refuse the rest. Webdev control is deny-only:
  `wtext.DenyFontStore("google")` / `wtext.DisableWebFonts()` (fail
  closed; the list only shrinks). Used store fonts are embedded in the
  EPUB automatically. Never inline styles:
  each pick is a utility
  class (`wt-ff-*`, `wt-fs-*`, `wt-al-*`), one per axis, pending-at-caret
  like bold.
- **`wtext.StyleToolbar{}`** — "create style from selection" (✎ prompts for
  a name, captures the covering classes into one named class, swaps them on
  the source range) + a picker applying registered styles ("(none)" clears).
  The `wt-` prefix is reserved; direct formatting stays on the range and
  overrides the style, as in Word. Requires `widget/input` (the prompt
  popover renders a `w-input`).
- **`wtext.CounterToolbar{}`** — a live char/letter/word count docked to the
  toolbar's right edge. Purely passive: one `StatusItem` whose `Args`
  closure recounts `core.DocText()` on every refresh. Chars are runes with
  spaces included but line breaks excluded; letters are `unicode.IsLetter`
  runes; words are whitespace-separated fields carrying at least one letter
  or digit (a standalone comma or dash is not a word). It's also the
  reference for writing your own read-outs (see `StatusItem` below).
- **`wtext.StyleLibrary{DefaultName: "my-styles"}`** — the personal style
  library in the SIDE MENU (a `MenuPlugin`): "Export › Styles" downloads the
  document's NAMED styles as JSON (`{"wtstyles":1,"styles":[…],"fonts":[…]}`;
  `wt-*` utilities are wings' vocabulary and stay out), "Import › Styles"
  (a `MenuUpload`) loads one back. Pairs with `StyleToolbar` — it is how the
  styles a user builds in one document reach the next. Do NOT write a
  parallel importer: the file is hostile input and `ParseStyleLib` already
  bounds it (256 KiB / 256 styles / version) and funnels every entry through
  the SAME gate as a stored document's `<style>` (`ValidClassName` +
  `SanitizeCSS` + reserved `wt-`), dropping bad entries and keeping good
  ones. Two invariants to preserve if you extend it: fonts travel as a store
  REFERENCE (`WebFont.StoreURL`, re-followed through the allowlist), never as
  bytes or an `@font-face` rule; and import DEFINES styles, never APPLIES
  them. Its label ids (`wtext-stylelib-*`, `wtext-remember`) have built-in
  English defaults, so localize them as usual with `<span slot="labels">`.
- **`wtextepub.Menu{Cfg: wtextepub.Config{Title: …}}`** — "Export › EPUB"
  in the SIDE MENU (a `MenuPlugin`, NOT a toolbar plugin — document-level
  actions never go on the toolbar), from the SEPARATE module
  `github.com/luisfurquim/wings/wtextepub` (wings itself takes no ugarit
  dependency — respect that split; never add ugarit to an app's imports
  through wings). Add the SAME instance to `Profile.Config` too: it
  registers the Settings › Book section (title/author/publisher), whose
  values persist in the document and feed the export — the constructor
  `Cfg` is only their defaults (`Config.Title` required). It prompts for
  the DOCUMENT name (Save-As, seeded with the stored title): the typed
  string is the TOC entry and page `<title>` as is, its
  `Filename`-sanitized form is only the download name, and the stored
  title is the book's `dc:title`. It packages `core.Content()` as an
  EPUB 3 book and downloads it; book language is `wings.Locale` at click
  time. The nav/TOC
  is the first spine itemref (book opens on the TOC) and coverless books
  carry no cover landmark (both via ugarit v0.0.2). The SAME instance also
  puts "Import › EPUB" in the menu (a `MenuUpload`): it opens a book and
  loads one of its documents through `core.SetContent`, asking WHICH when
  the book holds several and warning that the load replaces the document
  being edited (a content load clears the undo stack). A document's
  properties ride the exported book as `wt-cfg-*` head metas, which is how
  a re-imported book brings back the webfonts it remembered — as store
  URLs re-followed through the allowlist, never as bytes. A FOREIGN book's
  embedded font is installed from the book's OWN file
  (`wtext.AddDocumentFontData` → `WebFont.FromDocument`), as a font that
  belongs to that document: it leaves the registry and the page when the
  editor loads another document, a style library never carries it, and an
  export puts the same bytes back. The file is sniffed by magic number and
  bounded (`MaxDocFontFileLen` per file; 64 files per document unless the
  app calls `wtext.SetMaxDocFontFaces(n)` at start-up) and handed to the
  browser's `FontFace`, never parsed in Go; it is kept in the browser's
  private file system (OPFS) under its SHA-256 so a reload restores it, and
  the document only remembers a reference (`wt-cfg-wtdocfont.<id>`) —
  nothing goes to a server, and you should not copy these files to one: a
  book's font may not be yours to store. The store shares your origin's
  quota, so it is capped (256 MiB; `wtext.SetDocFontStoreLimit(bytes)`, 0 =
  keep nothing) and pruned oldest-first, sparing fonts in use; supply your
  own policy with `wtext.SetDocFontPruner(p)` where `p` implements
  `Prune(files []wtext.StoredDocFont, maxBytes int64) []string`. The book's
  file WINS over a store
  copy of the same family (installed, or remembered by URL): carrying the
  bytes was the book's choice and is what makes it read the same offline.
  An installed store copy is set aside and returns when the document
  leaves; one arriving meanwhile gets `ErrFontHeldByDocument`. The stores
  are the fallback, by family NAME (`wtext.AddDocumentFont`), only when the
  file is unusable (obfuscated, too large, not a font); a family nobody can
  provide keeps its fallback,
  with a console line saying which. Export embeds a font the document
  names in its own rules, so a book that came in with embedded fonts goes
  back out with them. Its item
  label ids (`wtext-epub`, `wtext-epub-name`, `wtext-epub-help`,
  `wtext-epub-import`, `wtext-epub-import-help`, `wtext-epub-import-open`,
  `wtext-epub-import-replace`, `wtext-epub-import-pick`,
  `wtext-epub-import-pick-replace`) have NO built-in default —
  the app must provide the `<span slot="labels" id="…">` pair or the item
  shows the raw id (the `wtext-export`/`wtext-import` group ids do have
  defaults, as does `wtext-choose`, the picker's confirm button).
- **`wtextepub.BuildBook(docs, lang, cfg)`** — several documents as ONE
  book (chapters, title page, appendix): `[]wtextepub.Document{Name,
  Content, InTOC}` in reading order, `Content` being what `core.Content()`
  returns; pages outside the table of contents (a title page, credits)
  leave `InTOC` false. `Config` adds `Identifier` (e.g. `urn:isbn:…`),
  `Contributors` (`{Name, Role}`, Role a MARC relator code: `ill`, `cov`,
  `edt`…), `Cover` (`*wtextepub.Resource{Name, MediaType, Data}` — the
  cover is a RESOURCE of the book, never an `<img>` in a document, which
  the editor's policy drops; Name must be a bare file name) and
  `TOCHeading`. Each distinct stylesheet becomes ONE `style-N.css` linked
  by every document carrying it, fonts are embedded once, page files are
  ASCII slugs of the names. `Build` is `BuildBook` with one document.
- **`wtext.AddAppFontData(family, faces, wtext.AppFontOptions{Embed},
  done)`** — fonts the APP supplies as bytes (a book tool's licensed
  faces), for EVERY document, until `wtext.RemoveAppFont(family)`. The app
  font WINS over a store copy and over a document's own file of the same
  family (those get `wtext.ErrFontHeldByApp`; an imported book's file for
  the family is not even asked). `Embed` defaults to FALSE — display only
  (`WebFont.DisplayOnly`), the export leaves it out: embedding is
  redistribution, so ask for it only when the license allows. Same vetting
  as document fonts (magic number, `MaxAppFontFileLen` = 8 MiB,
  `MaxAppFontFaces` per family, the browser's sanitizer), no store URL,
  never written into a document or a style library, never kept by wings
  in OPFS — persisting the bytes, and their license, is the app's job.
  Use this, not `AddDocumentFontData`, for fonts that belong to the app:
  a document font leaves when the editor loads another document.
- **`wtext.SetFontSync(sync, wtext.FontSyncOptions{UserKey})`** — lets a
  document's own fonts follow the user to another machine through the APP's
  server: `sync` implements `Upload(id, blob, done)` / `Fetch(id, done)`,
  `UserKey` is 32 secret bytes per user (the app derives and protects it).
  wings encrypts every file itself and the app only moves opaque blobs under
  opaque ids — never send document fonts to a server any other way. Only
  document fonts; off by default; `SetFontSync(nil, …)` turns it off and
  zeroes the keys.

Classes apply with the **Word split**: character declarations become
`<span class>` on the exact range, paragraph declarations mark the touched
blocks. A `span` may exist only while carrying a registered class.

`Content()` saves a named style the way it is rendered — `span.name { … }`
plus `p.name, h1.name, … { … }` — and lists the named styles in the
reserved property `wt-cfg-wtext.styles` (`2:name1 name2`), so the saved HTML
looks the same outside the editor. Consequences for app code: the string
`Content()` returns changed form in this version (a "modified?" comparison
against stored copies fires once per styled document); documents without
the property are legacy and load unchanged (plain `.name` = named style);
never write `wtext.styles` yourself (`SetConfig` refuses it). HTML from
elsewhere that you pass to `SetContent` keeps plain-CSS meaning for its
`.name` rules only if you add
`<meta name="wt-cfg-wtext.styles" content="2:">` (`wtext.EmptyStyleList`);
the EPUB importer does this for you, which is why a foreign book's classes
format its text but do not appear in the style picker.

To customize, register your own `wtext.Profile` (toolbar/edition/clipboard
plugins) and select it by name:

```go
wtext.RegisterProfile("post", wtext.Profile{
    Toolbar: []wtext.ToolbarPlugin{
        wtext.BasicToolbar{}, wtext.FontToolbar{}, wtext.StyleToolbar{},
    },
    LinkPolicy: func(u *url.URL) error { /* restrict link hosts */ return nil },
})
```
```html
<w-text profile="post" &value="{{body}}"></w-text>
```
Build a toolbar by composing the exported helpers (`ToggleMark`, `MarkActive`,
`BlockCurrent`, `BlockPick`, `SwapClass`, `ClassPick`, `ClassToggle`,
`ClassCurrent`, `ClassActive`, `ClassMarkToggle`, `ClassMarkActive`,
`DualMarkToggle`, `DualMarkActive`) over the `wtext.EditorCore` API — which
also exposes the class registry (`Classes`, `ClassCSS`, `ClassesAt`,
`ClassSpanned`, `DefineClass`) and the whole-document reads: `DocText`
(plain text, with a newline at every block boundary so words in adjacent
paragraphs don't fuse) and `Content` (the persisted EPUB-style
serialization — what exporter plugins consume). Its write counterpart is
`SetContent(html)`, for IMPORTERS: it replaces the whole document,
re-validating the markup, the class rules and the properties exactly as a
paste is validated, and clears the undo stack — so ask the user before
calling it over work in progress (see `PendingDecision`). A toolbar item
needing a typed value (style name, URL)
declares an `InputItem`; a passive read-out (a counter, a save indicator)
declares a `StatusItem` — `Format` is a message id resolving to a `fmt`
template, `Args` computes its values, and the widget re-renders it in the
same pass that refreshes toggle state (translators reorder with `%[2]d`);
a plugin needing setup at attach time (defining its
utility classes, say) implements `wtext.InitPlugin`. Document-level
actions (export, import…) do NOT go on the toolbar: implement
`MenuPlugin` (`Profile.Menu`) declaring `MenuAction{Group, ID, Label,
Help, Do}` — or `MenuInput` when the action needs a typed value first
(same prompt popover as the toolbar's `InputItem`, with a `Value` hook
seeding it, opened selected: Enter keeps, typing replaces), or
`MenuUpload` when it acts on a FILE the user picks (the widget owns the
hidden `<input type=file>` and bounds the read — `MaxLen`, default 1 MiB —
then hands `Do(core, data []byte)` the bytes; `Accept` only filters what
the picker offers, so validate the payload as the hostile input it is;
never build your own file input, a plugin does not touch the DOM) — the
widget renders one accordion section per `Group`
(`w-tabs mode="accordion"` = native `<details>`) in a column beside the
editor, only when items exist (a hamburger button collapses the column).
When an action cannot finish without the USER's answer (an import about to
overwrite existing styles), do NOT open a dialog — a plugin never touches
the DOM. Return a `*wtext.PendingDecision` as an ordinary error
(`Title`/`Message` message ids, `Detail []string` of what is at stake — user
data, shown as-is — `Options []DecisionOption{Value, Label, Text}`, an optional
`Remember` storage key, and `Resume(core, choice) error`): an option says
either `Label` (a message id, for answers you wrote: "replace", "keep
mine") or `Text` (USER DATA shown as-is, for answers that come out of the
material being acted on: the chapters of an imported book — a catalog
lookup would translate a chapter titled like a message id). Beyond six
options the widget renders a picker plus one confirm button instead of a
button row, so a forty-chapter book is still a dialog. The widget picks
it out with `errors.As`, asks the question in a `w-dialog` with the app's own
widgets and catalog, and calls `Resume` with the chosen option's `Value`.
`Remember` adds the "don't ask again" checkbox (label id `wtext-remember`),
which stores the PICKED OPTION — a policy the widget can apply by itself
next time — re-validated against the declared options on read, since
`localStorage` is user-writable input, not state. Raise ONE decision per
action covering every affected item (a decision returned from inside
`Resume` is logged and dropped: no dialog loops).
USER-editable configuration is its own contract: `ConfigPlugin`
(`Profile.Config`) declares `ConfigSection`s of sealed fields
(`ConfigText`/`ConfigChoice` with defaults); the widget renders them
under the standard Settings menu group, each section opening a w-dialog
ANCHORED over the editor (`dialog.AnchorTo`; token
`--wings-dialog-anchor-inset`, default 1%/edge). Values persist INSIDE
the document (`wt-cfg-*` head metas of `Content()`) and are a commons:
read ANY property with `core.Config("section.field")`, write with
`SetConfig` (bounded; sanitize at the point of USE, the store is dumb
strings). Plugin constructor fields should feed the `Default`s — that is
the webdev's knob. Gotcha: seed a programmatically-created w-input via
its `value` ATTRIBUTE (the model), never the inner input — the widget's
async render wipes direct DOM writes. For menu groups, use the standard
ids `wtext-export`/`wtext-import`/`wtext-config` where they fit, and
remember the app must
`import _ ".../widget/tabs"`, `".../widget/tabbutton"`, `".../widget/tab"`
for the menu to render. The portable half of
`wtext` (the `EditorCore` interface, the `Fragment` builder, the sealed
`Mark` constructors, the stock toolbars) unit-tests against a fake core with
the native toolchain — no browser needed. When you DO touch the js side, mind
`sec-wasm-go`: a `js.Value.Call`/`Get` on a number/string primitive panics,
and a panic is whole-app death.

**Help dialog contract.** `ToggleItem`/`ButtonItem`/`SelectItem`/`InputItem`/
`StatusItem` each carry a `Help` field (a message id, alongside `Label`) — this is the
entire mechanism by which a `ToolbarPlugin` "hands over its own help" to
compose one dialog covering every control: declare `Help` on the items
`Items()` already returns, nothing more. It's additive — old plugin code
with named-field struct literals still compiles; an item with `Help == ""`
(the zero value) is just left out of the dialog. The widget adds a
trailing "?" button itself (only when at least one active plugin's item
sets `Help`), walks `profile.Toolbar`'s `Items()`, and opens a `w-dialog`
(registered along with `w-text` itself, which imports the dialog
widget) listing every
documented label + explanation in toolbar order — mounted at
`document.body` rather than in the toolbar itself (see the `w-dialog`
nesting gotcha above; `w-text` can sit inside a `w-tab` panel, which
triggers it). `BasicToolbar`,
`FontToolbar`, `StyleToolbar` document every item they declare — follow
that as the reference when adding `Help` to a custom toolbar. Localize the
`-help` ids the same way as `Label` ids (`<span slot="labels" id="…">`),
plus `wtext-help`/`wtext-help-title` for the button/dialog title.

## Combobox — `w-combobox`

```go
import _ "github.com/luisfurquim/wings/widget/combobox"
```
```html
<w-combobox options='["Alpha","Beta","Gamma"]' mode="single"
            value="Beta" placeholder="Type to filter…"
            @change="on_change" @notinlist="on_notinlist"></w-combobox>
```
- `options`: JSON array of strings or `{"label","value"}` objects.
- `mode`: `multi` (default, tags) or `single` (native-select-like). In `single`,
  `value` is authoritative and re-syncs silently (no `@change`) if the parent
  reverts it — good for controlled rollback after a confirm dialog.
- `@change` args = `[]any` of selected items; `@notinlist` = the typed string.

## Record navbar — `w-navbar`

```go
import _ "github.com/luisfurquim/wings/widget/navbar"
```
```html
<w-navbar nav_input="{{cur_record}}" total_count="{{record_count}}"
          @first="goFirst" @prev="goPrev" @next="goNext" @last="goLast"
          @prevmany="goPrevPage" @nextmany="goNextPage" @change="onSeek"></w-navbar>
```
Stateless: position/total are owned by the parent via the bound fields; the
position input is two-way bound.

## Skin picker — `skin-switcher`

```go
import _ "github.com/luisfurquim/wings/widget/skinswitcher"
```
```html
<skin-switcher></skin-switcher>
```
Self-contained: lists registered skins (import the ones you want — see
`wings-skins`), applies/deactivates them, and stays in sync via `OnSkinChange`.
No attributes needed.

## Also available

`w-test` / `w-test-report` (in-app test harness, `widget/test` + `widget/testreport`).
Full attribute tables and theming details: README "Built-in Widgets". Widgets
read `--wings-*` tokens, so they follow your skin automatically (`wings-skins`).
