# Changelog

All notable changes to WINGS are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html) (pre-1.0: minor
bumps may carry breaking changes).

This is a curated history — release highlights, not every patch. For the full
per-commit record see the git log and tags.

## [0.32.0] — 2026-12-20

### Changed
- **wings runs under a strict Content-Security-Policy**
  (`script-src 'self' 'wasm-unsafe-eval'; style-src 'self';
  require-trusted-types-for 'script'; trusted-types wings`). Under it the
  live demo used to stay blank — the inline bootstrap never ran — and with
  that fixed every component came up unstyled and the first template threw.
  Now:
  - a component's CSS is one constructed stylesheet shared by all its
    instances (`adoptedStyleSheets`), and so are the skins (on the
    document) and `w-text`'s rules — no `<style>` in shadow roots any more.
    Where the browser cannot construct sheets, the old `<style>` remains;
  - inline styles go through the CSSOM (`el.style`): the span wrappers,
    `style` bindings, `w-dialog`'s button order (`&style`);
  - HTML strings go through one Trusted Types policy, `wings`, created in
    Go and never exposed: build-time templates and `w-text`'s inert
    `DOMParser`; the editor's toolbar and menu empty with
    `replaceChildren()`; the translation-check screen is built node by node;
  - the bootstrap is a file, **`wings_boot.js`** (copied by the build next
    to `prana_helper.js`), which keeps the Go instance off `window` and can
    check the binary's integrity (`data-wasm-integrity`, stamped by the
    build);
  - wlate: badge `onerror` handlers and its page `<style>` are gone.
  The live demo is now served under that policy (`<meta>` in
  `docs/index.html`), and a test fails on any HTML sink, `<style>` or
  inline style/handler outside the sanctioned paths.
  **Compatibility:** an app's `index.html` should load `wings_boot.js`
  instead of its inline bootstrap (the old one still works without a CSP);
  code that looked for a `<style>` inside a wings shadow root finds none;
  skins, as adopted sheets, now come after all of the page's stylesheets in
  the cascade.

### Fixed
- **`wi18n`'s translation-check screen could not appear before the body
  existed**: the code replaced `insertAdjacentHTML` with a string instead
  of calling it.
- **Reading a property whose getter throws no longer ends the wasm
  program.** `js.Value.Get`/`Set` do not catch JS exceptions (only `Call`
  does), so no `recover` could stop them. Four sites could die this way:
  `localstorage` read `window.localStorage` at package init (fatal on
  import in a sandboxed frame or with site data blocked), `w-text`'s
  decision store, `location.GetTop` in a frame of another origin, and
  `message` reading `navigator.serviceWorker` in a sandboxed frame. They
  now go through the new internal `jsguard.Get`/`Set`, and a test fails
  on a direct read of these properties.
- **`localstorage` reports failures**: `KV` methods return
  `ErrUnavailable` without storage and the browser's error when a write is
  refused (quota), instead of a panic; `KV.Exists` panicked on every
  existing key (`Value.Get` on a JS string) and now returns its length in
  UTF-8 bytes.

### Added
- **`localstorage.ErrUnavailable`** and **`location.ErrCrossOrigin`**.
- **`wings_boot.js`** — the bootstrap as a file (see Changed).
- **A document's fonts can follow the user to another machine
  (`wtext.SetFontSync`).** The fonts a document brought as bytes live in
  the browser's private store; with an app-supplied transport
  (`FontSync{Upload, Fetch}`) and a 32-byte per-user key
  (`FontSyncOptions.UserKey`), each file is also sent to the app's server
  once, and fetched back when a document is opened where the store lacks
  it. wings encrypts it itself — XChaCha20-Poly1305 in Go, ids that are
  HMACs of the checksum — so the app and its server only see opaque blobs;
  what comes back is authenticated, proven against the document's
  checksum and vetted. Off unless the app turns it on. Also exported:
  `FontSyncKeyLen`, `FontSyncTimeout`, `ErrFontSync`.

## [0.31.0] — 2026-12-17

### Added
- **`w-text` can fill the browser tab** (`maximizable` attribute): a toolbar
  button, or Escape to leave, gives the whole tab to the editor. The host
  enters the top layer as a manual popover, so no ancestor's
  `backdrop-filter`/`transform` can trap it, and the editor's dialogs are
  mounted inside it while maximized so they stay above it.

### Fixed
- **A tall `w-dialog` could trap the user.** The box grew past the screen
  with its buttons out of reach, the wheel scrolled the page behind it, and
  neither Escape nor a click outside did anything — `w-text`'s help list
  was enough to hit it. The box now stays within the viewport
  (`--wings-dialog-viewport-margin`, 16px) and its content scrolls; Escape
  and a click on the backdrop press Cancel, when the dialog offers one.

### Changed
- **`w-text` no longer stretches the page with its text.** The editing area
  grows up to `--wings-text-max-height`, now `70vh` by default (it was
  unbounded), and scrolls from there. New `--wings-text-height` fixes the
  height instead. An app that wanted the old behaviour sets
  `--wings-text-max-height: none`.

## [0.30.0] — 2026-12-17

### Added
- **Fonts the app supplies (`wtext.AddAppFontData`).** An app that edits a
  known kind of work — a book production tool — has its own licensed faces
  and wants them in the editor for every document it opens. A document font
  leaves with its document and a store font exists only if a libre catalog
  carries the face, so the app now hands the bytes over itself:
  `AddAppFontData(family, faces, AppFontOptions{Embed}, done)` installs a
  font for EVERY document until `RemoveAppFont(family)`
  (`WebFont.FromApp`). It wins over a store copy and over a document's own
  file of the same family: those are refused with `ErrFontHeldByApp`, a
  store copy already installed is set aside and returns on removal, and
  `wtextepub` importing a book that carries the family leaves the app's
  font in place without asking the book's file or the stores.
  `AppFontOptions.Embed` decides whether an export may embed it; the
  default is false, **display only** (`WebFont.DisplayOnly`), because
  embedding is redistribution and a license covering the screen does not
  always cover a book. Same vetting as document fonts (magic number, the
  browser's sanitizer), with the store's size bound
  (`MaxAppFontFileLen`, 8 MiB; `MaxAppFontFaces` files per family). It is
  never written into a document or a style library and wings does not keep
  its bytes: persisting them, and their license, is the app's business.
  Also exported: `ErrAppFont`.
- **A book of several documents (`wtextepub.BuildBook`).**
  `BuildBook([]Document{Name, Content, InTOC}, lang, cfg)` packages
  documents as one EPUB, one page each in the order given; pages such as a
  title page stay out of the table of contents with `InTOC` false. Each
  distinct stylesheet is written once as `style-N.css` and linked by every
  document carrying it; fonts are embedded once. `Config` gains
  `Identifier`, `Contributors` (`Contributor{Name, Role}`, MARC relator
  codes), `Cover` (a `Resource`: the cover is a file of the book, since a
  document cannot hold `<img>`) and `TOCHeading`, all optional.

### Changed
- **`wtextepub.Build` is `BuildBook` with one document**, so its output
  changes shape: the content page is named after the document
  (`memorias-causos.xhtml`, not `content.xhtml`) and its style rules are a
  linked `style-1.css` instead of an inline `<style>`. Importing reads both
  shapes the same way; code that looked inside the archive by file name
  must look the page up in the package document instead.
- `wtextepub` requires ugarit v0.0.4 (contributors, TOC heading).
- **The modules now require Go 1.26** (`go 1.26.0` in `go.mod`; was
  1.25). `golang.org/x/net` v0.64.0, the first release with the fixes
  below, requires it; Go 1.25 no longer receives security fixes. The
  repository builds with toolchain go1.27.5 and lints with golangci-lint
  v2.16.0 (v2.12.2 cannot read Go 1.27 code).

### Fixed
- **`w-text`'s side-menu prompt is no longer cut off.** A prompt such as
  "Export › EPUB"'s file name floated wider than the menu column inside an
  accordion section that clips its content; the focus then scrolled the
  section's own header out of sight. In the side menu the prompt now sits
  in the column, below its item.

### Security
- `golang.org/x/net` v0.55.0 → v0.64.0 and `golang.org/x/text` v0.37.0 →
  v0.44.0, plus the standard-library fixes in toolchain go1.27.5:
  govulncheck reported vulnerabilities reachable from WINGS code, and now
  reports none in any module.

## [0.29.0] — 2026-11-15

### Added
- **An imported book keeps the fonts it carries in its own files.** A face
  that exists in no libre catalog had no store copy to ask for, so the book
  lost it on import. `wtext.AddDocumentFontData` installs the file the
  document itself brings, as a font that BELONGS to that document
  (`WebFont.FromDocument`): it leaves the registry, the face picker and the
  page when the editor loads another document, a style library never
  carries it, and an export embeds the same bytes back — unchanged — and
  says so. The file is recognized by magic number and bounded
  (`MaxDocFontFileLen` 2 MiB; 64 files per document by default, which the
  app sets with `SetMaxDocFontFaces`), handed to
  the browser's `FontFace` and never parsed by wings; a file the browser
  rejects is neither installed nor exported. It is kept in the browser's
  private file system under its SHA-256 so a reload restores it, the
  document remembering only a reference (`wt-cfg-wtdocfont.<id>`); nothing
  is sent to a server. The book's file wins over a store copy of the same
  family: an installed one is set aside and returns when the document
  leaves, a later one is refused (`ErrFontHeldByDocument`). The stores
  remain the fallback, by family name, for a file that cannot be used. Also
  exported: `SniffFontFormat`, `DocumentFontProperty`, `ErrDocFont`. The
  browser-side store has its own cap, because it shares the origin's quota
  with the app's own data: 256 MiB by default, `SetDocFontStoreLimit` to
  change it, and a replaceable pruning policy (`DocFontPruner`,
  `SetDocFontPruner`; default `OldestDocFontsFirst`, which spares fonts in
  use).
  `wtextepub` resolves each `@font-face` `url()` against the stylesheet
  that declares it, inside the archive only.

### Changed
- **A document's styles are saved the way the editor renders them.** A
  named style applies with the Word split — character declarations on a
  span over the range, paragraph declarations on the blocks — but was saved
  as one `.name { … }` rule, which plain CSS applies whole to whatever
  carries the class. The saved document and the exported book therefore
  did not look like the editor: a paragraph carrying the class for its
  alignment, with the font on a selection, showed the font on the whole
  paragraph (and compounded on the selection, `2em` becoming `4em`).
  `Content()` now writes `span.name { … }` and `p.name, h1.name, … { … }`,
  and lists the named styles in the reserved property `wt-cfg-wtext.styles`.
  **Compatibility:** the string `Content()` returns changes for every
  document with styles, so a comparison against stored copies reports each
  as modified once; documents saved by earlier versions (no such property)
  open unchanged and are rewritten in the new form; `SetConfig` refuses the
  key `wtext.styles`. New: `StyleListProperty`, `EmptyStyleList`.
- **A book's plain class rules keep their CSS meaning on import.**
  `<p class="title">` with `.title { font-size: 2em }` — the commonest
  shape in an EPUB — came in as a named style and the paragraph lost the
  character half. `wtextepub` now marks a document that carries no style
  list as foreign, and its plain class rules are document rules, rendered
  verbatim. **Consequences:** a foreign book's plain classes no longer
  appear in the style picker (make a style from text that wears one with
  ✎); and a book exported by 0.28 or earlier, re-imported, is read as
  every reader reads it — styles as document rules, a partially applied
  style showing on the whole paragraph.

- **Contributor skill `wings-dev-pitfalls` versioned**
  (`.claude/skills/wings-dev-pitfalls`): the build/test/lint matrix for both
  targets, where diagnostics show up, and the traps this codebase has already
  paid for, written down for AI-assisted sessions working on WINGS itself.
  `CONTRIBUTING.md` now points at `.claude/skills/`. No change to the library.

### Fixed
- **Editing an imported book no longer strips its formatting.** A class
  that a preserved document rule selects on — the `haikai` of `p.haikai`,
  the `dropcaps` of `span.dropcaps` — was kept by the policy walker on the
  way in but not by the canonicalizer, which runs over the whole document
  after every native edit and only knew registered classes. The first
  keystroke removed those classes from every element, the rules stopped
  matching, and the export then dropped the rules as unused. Re-tagging a
  block (paragraph to heading) lost them the same way. All three now ask
  one question (`classStays`), and a source-level test fails when a new
  site decides class survival by registration alone. Present since 0.26.0.
- **`wi18n` no longer panics at start-up where there is no `document`.**
  `setHTMLLang` lacked the guard the rest of the runtime puts in front of
  DOM access; under the Node test harness that killed the package's init,
  and with it the whole test run of `wi18n` and of every package importing
  it — thirteen packages that reported failure on `GOOS=js` without running
  a test. With that and a log capture that works on both targets (two
  `wtext` tests read the standard logger, which the js build does not write
  to), every package passes under `./run-wasm-tests.sh ./...`, which CI now
  runs.
- **Exported `@font-face` rules use the CSS format names.** A TrueType or
  OpenType file was written with `format("ttf")` / `format("otf")`, which a
  reader honouring the hint skips; they are now `truetype` / `opentype`.
- **The `wtextepub` module was outside every check.** It is a nested
  module, and `./...` stops at a nested `go.mod`: CI never ran its tests,
  `go run ./cmd/build fuzz` never reached `FuzzOpen` and `FuzzFontFamilies`,
  and `vulncheck` did not scan it. Its test double had in fact stopped
  compiling against the tree when 0.28.0 added two methods to `EditorCore`,
  unnoticed. `fuzz` and `vulncheck` now walk one shared module list
  (`cmd/build/modules.go`, guarded by a test that compares it with the
  `go.mod` files in the tree), CI tests `wtextepub` against the tree, and the
  test double is complete again. No change to the library.

## [0.28.0] — 2026-08-02

### Fixed
- **A style created from a selection now captures the document's own
  rules.** Carrying a book's stylesheet meant most of an imported
  document's formatting came from rules that were never registered
  classes — a drop cap's face lives in the book's `span.dropcaps` — while
  `CreateStyle` merged registered classes only. Selecting text that
  plainly looked formatted and pressing ✎ produced a style missing
  exactly the formatting that prompted it. The new
  `EditorCore.StyleLayersAt` reports what actually styles a point: the
  declarations of every document rule matching the element chain, plus
  those of the registered classes those elements carry, outermost first.
  Rule DECLARATIONS, not computed values — a computed style cannot say
  where a value came from, so it returns inherited and initial values
  indistinguishable from declared ones, and a style built out of those
  stops describing formatting and starts imposing a whole context
  wherever it is applied.

  Two things had to be right for that to work, and neither was. `MergeCSS`
  now honours **`!important`** — a book's title carries an inline
  `font-family: "Arial"` (the innermost layer) under a
  `.chtitle * { font-family: "Uncial Antiqua" !important }`, so the reader
  sees Uncial while a last-wins merge captured Arial, the one value never
  on screen. And `CreateStyle` no longer strips a class a document rule
  SELECTS on: the title is `<p class="chtitle">` and its face comes from
  `.chtitle *`, so removing the class made the title lose its typography
  the instant a style was created from a word inside it. Being registered
  was no defence — `chtitle` is a named style AND a hook — hence the new
  `EditorCore.IsDocumentClass`.

## [0.27.1] — 2026-08-02

### Changed
- **One guard for the syscall/js boundary: `internal/jsguard`.** A JS
  exception reaching Go is a panic, and a panic in a wasm frontend takes
  the whole app down with the user's unsaved document — so nothing
  crossing into JavaScript may panic. That rule was implemented by hand
  thirteen times, each site re-deciding its own fallback and its own
  message, and seven of them (the Intl formatter cache) reported
  **nothing at all**: a locale or option the browser refused left numbers
  and dates rendering wrong with no clue anywhere. There is now one
  implementation, guarding a BLOCK — the shape the boundary actually has,
  since building an Intl formatter is a dozen JS calls that fail as a
  unit — and returning a typed `*PanicError` carrying the operation, the
  recovered value (a DOMException usually says more than any stack) and
  the trace in a FIELD rather than as a chain of wrapped errors, which
  would make `errors.Is` walk a wall of frames. Every site now logs its
  failure. The package touches no `syscall/js` at all, so it is portable
  and unit-tested natively.

## [0.27.0] — 2026-08-02

### Fixed
- **Creating a style inside an imported document no longer fails
  outright.** Carrying a book's stylesheet means an element may carry a
  class the editor never registered — a book's `dropcaps`, kept so the
  book's own `span.dropcaps` rule can match it — and that broke an
  assumption every path had until then: that a class on an element is a
  registered one. `CreateStyle` removes the classes it folds into the new
  style, `RemoveClass` refuses an unregistered class, and the whole
  transaction went down with it, so "create style from selection"
  silently did nothing anywhere inside an imported book. Classes the
  document owns are now left alone — which is also the right behaviour
  and not merely the safe one, since stripping the hook a book's
  stylesheet selects on would delete formatting nobody asked to lose.
- **A style created from a selection is now applied to that selection.**
  `CreateStyle` folds the formatting in effect into a new named class,
  then removes the classes it absorbed before applying the new one — and
  it captured the selection ONCE, reusing it across every step. But
  `RemoveClass` carves text nodes, and a selection captured before a
  carve stops describing the user's range: the original text node becomes
  the first carved piece, so the stale handles keep passing every
  validity check while naming a fragment. The final apply therefore
  landed on a sliver, and the text the style was made from did not get
  it. Every step re-reads the selection now, which is safe because each
  mutation restores it by character offset. Found by the new CSS
  inspector, which made the absence visible for the first time.

### Added
- **A CSS inspector for `w-text`** — the new `inspect` attribute adds a
  toolbar toggle; while it is on, hovering the text lists the selectors
  in effect at that point. Carrying a document's own stylesheet (v0.26.0)
  made this necessary: most of what formats an imported book is now rules
  the user can neither apply nor remove and which deliberately stay out
  of the style picker, so there was no way left to find out why a
  paragraph looks the way it does — a drop cap losing its `float` took
  two rounds to diagnose for exactly that reason. Selectors only, never
  declarations, and nothing at all where no rule reaches. The matching is
  the browser's (`Element.matches`, under `recover` — a selector we never
  parsed may not be valid CSS, and a JS exception through syscall/js is a
  panic); the pointer listeners exist only while the mode is on. Opt-in
  per instance, because inspecting CSS is an affordance for editing
  documents that came from elsewhere, not a button every app should pay
  for. `Editor.StyleProbes` exposes what to test against: a named style
  reports as the TWO selectors it is rendered as (`span.name` for its
  character half, the matched tag for its paragraph half) rather than as
  one collapsed `.name`, which claimed a whole style was in effect across
  a paragraph when only its character half sat on the styled words.

## [0.26.0] — 2026-08-02

### Added
- **An imported book keeps its stylesheet.** The editor used to accept
  only rules whose selector was a plain `.name`, because a named style
  was the only shape it could hold — and a real book is written against
  a browser: measured on one, 4 of its 22 rules survived, including every
  rule that carried its font. A rule that is not a plain class is now
  kept as a **document rule**, its selector checked but never
  interpreted, travelling verbatim into the editor's `<style>` and back
  out on export. Matching, specificity, source order and `!important` are
  the browser's job, not ours; a selector engine and a cascade here would
  be a second, worse copy of something already present and correct.
  What makes carrying a foreign selector safe is the shadow root every
  wings component renders in, which CSS cannot escape — plus a refusal
  of the few selectors that reach out of one (`:host`, `:host-context()`,
  `::slotted()`, `::part()`). Declarations still pass the property
  allowlist, so nothing loads a remote resource and a pseudo-element
  cannot inject text. `epubhtml.ParseSheet` reads the sheet's structure
  (brace depth, so a nested `@media` no longer cuts a rule in half;
  quotes and escapes, so `[title="{"]` and `a\}` cannot desynchronize the
  scan) and `epubhtml.ScopeSelector` confines each rule to the edited
  text, part by part — the editor and the toolbar share one shadow tree.

### Changed
- **The CSS property allowlist is a profile, and it had been drawn for
  the wrong job.** With a book's stylesheet now carried instead of
  reduced to named styles, the list stopped meaning "what this editor
  writes" and started meaning "what a book may say" — and most of what it
  refused was never a safety matter. Measured on a real book, thirteen
  properties were being lost and only one family had any security story:
  a drop cap styled `float: left` came out sitting on the first line's
  baseline, and thirty-six rules were dropped whole for holding nothing
  but `counter-reset`. Flow and box properties are now carried — `float`,
  `clear`, `width`/`height` with their min/max, `vertical-align`,
  `list-style*`, `counter-reset`/`counter-increment`, the grid and gap
  properties. Two are carried but value-restricted, the first value-level
  rules in the profile: `display` accepts everything except `none` (which
  would let a document hide its own text, and the text would then travel
  invisible into the next export), and `overflow` accepts `hidden`,
  `scroll` and `auto` — the values that contain what overflows — but not
  `visible`, the initial value, which asks for nothing. `position` and its offsets stay
  refused, and now for a stated reason rather than by omission:
  `position: fixed` resolves against the VIEWPORT, so a rule inside the
  editor could cover the application around it.

### Fixed
- **An imported book no longer loses its formatting in silence.**
  Adopting a document's stylesheet drops any rule it cannot hold as a
  named style, and it did so without a word: a book styled `p.haikai`
  and `span.dropcaps` — the ordinary way a stylesheet is written — had
  every font-bearing rule refused while the console reported only that
  the font had been installed, which is the opposite of a lead. The
  adoption now has its own logger, `wtext.GCSS`, verbose by default and
  separate from `wtext.G` so this one section can explain itself without
  raising the noise of the rest: each refused rule says which selector
  and why, a summary gives the counts, and a refused rule that asked for
  a `font-family` is named. `wtext.GCSS.Set(1)` keeps only the summary.
  CSS comments are now stripped before the sheet is split, so a
  commented-out rule stops being reported as a rule nobody wrote.

  This is diagnosis, not a widening: which rules are accepted has not
  changed. The named-style model still cannot express `p.haikai`.

## [0.25.0] — 2026-08-01

### Added
- **EPUB import (`wtextepub`)** — the reading half of the book round
  trip, in the same `Menu` plugin as the export: "Import › EPUB" opens a
  book (a `MenuUpload`, so the widget owns the file picker) and loads one
  of its documents into the editor. WHICH document, when the book holds
  several, and WHETHER to discard what the editor already holds are asked
  as ONE question — a content load clears the undo stack, and a decision
  raised from inside another one does not chain. The answer is never
  remembered: "which chapter" means nothing in the next book, and
  remembering "yes, replace" would silently discard work. The file is
  bounded before it is read (declared unpacked size, entry count, then
  each chapter and stylesheet as it is read) and trusted for nothing
  after: the chapter goes through `SetContent`, the same policy walker,
  class-rule validation and property bounds a paste faces. Linked
  stylesheets are followed inside the book and never to the network.
- **A book's embedded fonts come back — from the STORE.** An imported
  book's `@font-face` is never installed from the file: a font file is a
  binary of unknown origin fed to the browser's font engine, and the
  stores' curated libre catalogs are what make a font legitimate to carry
  into the next export. Only the family NAME is taken from the book, to
  ask the store for the same family (`wtext.AddDocumentFont`); what
  installs is the store's copy, marked `WebFont.Embedded`. A family no
  store has installs nothing and the text keeps the fallback its rules
  name, with a line in the console saying which font and why — the
  difference between a fallback and a mystery. The EPUB export now also
  embeds fonts the document names in its OWN rules (not only those
  applied through the picker's `wt-ff-<id>` class), so a book that came
  in with embedded fonts goes back out with them instead of being quietly
  stripped of its typography.
- **`EditorCore.SetContent`** — the write half of `Content`, for
  importers: it replaces the whole document, re-validating markup, class
  rules and properties, and clears the undo stack. It is the only way a
  plugin can replace a document (`Replace` needs a `Selection`, and no
  plugin can fabricate one spanning the document).
- **`DecisionOption.Text`** — a `PendingDecision` option whose text is
  USER DATA shown as-is (an imported book's chapter titles), as opposed
  to `Label`, which is a message id resolved through the catalog. Sending
  a chapter title through the catalog would translate one that happened
  to be titled like a message id. Past six options the widget renders a
  picker plus a confirm button instead of a row of buttons, so a
  forty-chapter book is still a dialog.

### Changed
- **An exported EPUB carries the document's properties** as `wt-cfg-*`
  head metas of its content document — the webfonts the document
  remembers (as store URLs), the book metadata, whatever a plugin stored
  in it. Without them a re-imported book came back as text that names
  fonts nobody can find. A reader that does not know these metas ignores
  them.

## [0.24.0] — 2026-07-14

### Added
- **Personal style library (`wtext.StyleLibrary`)** — a menu plugin that
  saves a document's *named* styles to a JSON file (`{"wtstyles":1,
  "styles":[…], "fonts":[…]}`, readable and hand-editable) and loads them
  into another document. The file is hostile input and gets no special
  trust: it is bounded (256 KiB, 256 styles, version-checked) and every
  entry funnels through the SAME gate a stored document's `<style>` does
  (`ValidClassName` + `SanitizeCSS` + the reserved `wt-` rule), one bad
  entry poisoning only itself (`ParseStyleLib` is portable and fuzzed).
  Fonts travel as a store REFERENCE (`WebFont.StoreURL`), never as bytes
  and never as an `@font-face` rule — import re-follows the URL through
  the hard-coded store allowlist — and import DEFINES styles, never
  APPLIES them: a library populates the picker, the text stays the user's
  decision.
- **`MenuUpload`** — the import counterpart of `MenuInput`: a sealed menu
  kind whose action acts on a FILE the user picks. The widget owns the
  hidden file input, bounds the file (`MaxLen`, default 1 MiB) and hands
  `Do` the bytes; the plugin never sees the DOM, and treats the payload as
  the hostile input it is (`Accept` only filters the picker's offer).
- **`PendingDecision`** — the general "a plugin needs an answer" contract:
  an action that cannot finish alone returns it as an ordinary `error`
  (title, message, what is at stake, the options, an optional `Remember`
  key) and the widget — the only half that may touch the DOM — asks the
  question in a `w-dialog` and calls `Resume` with the chosen option. The
  "don't ask again" checkbox stores the PICKED OPTION, so what is
  remembered is a policy; a remembered answer is re-validated against the
  declared options, since `localStorage` is user-writable input, not state.
- **A document remembers the webfonts it uses** — a font the USER installs
  (a store URL dropped into the face picker, or one arriving with a style
  library) is persisted as a `wtfont.<id>` document property holding its
  store URL, and re-installed through the allowlist when the document is
  reopened. Without it the class rule naming the font came back with no
  `@font-face` behind it: the formatting there, the font silently gone.
  Fonts the webdev adds at boot are not persisted — the app puts them back
  on every load.

## [0.23.0] — 2026-07-12

### Added
- **Webfonts through trusted stores (font plan, phase 2)** — a HARD-CODED
  allowlist of libre-catalog providers (Google Fonts: fonts.google.com /
  fonts.googleapis.com / fonts.gstatic.com; Bunny Fonts: fonts.bunny.net)
  feeds two doors into `w-text`'s face picker: `wtext.AddFont(url, done)`
  for the webdev and a store URL pasted straight into the picker
  (`SelectItem` gained the optional `NotInList` hook riding w-combobox's
  `@notinlist`). The store CSS is parsed as hostile input (bounded;
  every file URL re-verified against the store's own hosts; both parsers
  fuzzed), files load via the browser's `FontFace` API — EVERY per-script subset,
  each under its `unicode-range` (loading a single subset "succeeds" and
  then renders fallback glyphs, letter by letter) — and their bytes
  stay in a bounded registry (`InstalledWebFonts`,
  `OnWebFontsChanged`) — which is how the picker refreshes when an
  asynchronous load finishes and how `wtextepub` **embeds the used fonts
  in the exported EPUB** (`Config.Fonts`/`EmbeddedFont`: files in the
  OCF, `@font-face` rules in the content document; the libre-catalog
  curation is what makes the embed legitimate). The webdev's control is
  deny-only, fail-closed: `DenyFontStore(name)` (unknown names error) and
  `DisableWebFonts()` — the hard-coded list is a ceiling, never a floor.

### Fixed
- **Every widget's shadow `<style>` was littered with `<br>` elements** —
  the engine injected component CSS via `innerText`, which interprets
  newlines by forging `<br>`s (hundreds per instance). The CSS still
  parsed, since the CSSOM concatenates the text nodes around the junk,
  but any rule relying on a newline as its only token separator would
  silently break. Both injectors (creation and `wings.Update`) now use
  `textContent`.
- **Typing into a filterable `w-combobox` was erased as it was typed**:
  the `&value` two-way binding only syncs DOM→data on `change` (blur),
  and the filter's own reactive re-render repainted the input from the
  stale model, wiping each keystroke. `onInput` now syncs the model
  first. Longstanding bug — every filter-by-typing flow was affected.
- **`w-combobox` dropdown clipped by scrolling containers** — the open
  list now rides the Popover API's top layer (fixed-position, anchored
  to the field, height clamped to the viewport), so no ancestor with
  `overflow` (a tab panel, `w-text`'s own box) can cut its tail off.
  Browsers without the API keep the previous in-flow dropdown.
- **Pasting a value into a single-mode `w-combobox` could append to the
  previous label instead of replacing it** — an async model resync
  repainted the input right after focus and killed the select-all, so
  the paste landed after the old text. The resync now re-selects while
  the field is focused; and the face picker's URL door additionally
  salvages a URL glued to leftover text ("Serifadahttps://…"), which
  used to be dropped in silence — the reason a freshly added webfont
  seemed to appear only after the NEXT one was added.
- **Enter inside a `w-combobox` echoed into `w-text`'s editor** — the
  trigger handler returns focus to the editor during the keydown
  dispatch and the key's default action followed it, inserting a
  paragraph break at the caret. The Enter keydown is now cancelled.

## [0.22.0] — 2026-07-12

### Added
- **`w-text` document settings (`ConfigPlugin`)** — the iOS model: plugins
  register configuration SCHEMAS (`ConfigSection` + sealed
  `ConfigText`/`ConfigChoice` fields with defaults) and the widget renders
  a central settings UI per section under the standard Settings menu
  group. Values live in the DOCUMENT (persisted as `wt-cfg-*` head metas
  in `Content()`, reloaded by `SetContent`) and are a commons readable by
  every plugin via the new `EditorCore.Config`/`SetConfig` (bounded;
  validation at the point of use, never in the store). `wtextepub`
  registers its book-metadata section (title/author/publisher; the
  constructor `Config` becomes the defaults) and the export reads the
  store — user edits reach the OPF.
- **`w-dialog` anchored mode** — `dialog.AnchorTo(dlg, anchor)` positions
  the dialog over an element's rectangle in document coordinates
  (scrolls with the page; re-glues on resize), dims only that rectangle
  and fills it minus `--wings-dialog-anchor-inset` (default 1% per edge,
  minimum floor for small anchors): the settings dialog visually claims
  the editor it configures.

## [0.21.0] — 2026-07-12

### Added
- **`MenuInput`** joins the sealed menu-item set: a menu action that
  prompts for a typed value first (the toolbar `InputItem`'s popover,
  extracted and shared), with a `Value` hook seeding the prompt — opened
  selected, so Enter keeps the suggestion and typing replaces it.
- **EPUB export asks the document name** (`wtextepub` v0.2.0) — Save-As
  style, seeded with the book title. The typed string names the document
  AS IS (the TOC entry and the content page's `<title>`); only the
  download filename goes through the `Filename` sanitizer, and
  `Config.Title` stays the book's `dc:title`. The generated book also got three fixes, two of
  them via ugarit v0.0.2: the nav/TOC document is now the FIRST spine
  itemref (out of the spine its placement was reader-defined — one reader
  showed the TOC after the content), the TOC is flat (no nested duplicate
  entry), and a coverless book no longer emits a landmarks nav pointing
  at a cover.xhtml that does not exist.
- **Web-safe named font stacks + picker preview** — `DefaultFontFaces()`
  grows Georgia/Palatino/Times/Arial/Verdana/Trebuchet/Courier (every stack
  ends in a generic — device- and EPUB-safe, no licensing strings);
  `wtext.Option` gains `Font` and `w-combobox` a per-option `font` JSON key
  rendering each option in its own typeface. Deliberately a
  `style.fontFamily` PROPERTY assignment, never style-attribute
  interpolation: a property value parses as exactly one CSS value, so a
  hostile string cannot smuggle extra declarations. Phase 1 of the font
  plan — phase 2 (webfont "store" allowlist, dev/user font loading, EPUB
  embedding) is specified and pending.
- **`w-text` Underline toggle** in `BasicToolbar`, same design as
  Bold/Italic: a utility class (`wt-u`, `text-decoration: underline`), with
  `<u>` admitted into the content profile so pasted underlines survive and
  the toggle sees and clears either representation (DualMark). Native
  Ctrl+U stays blocked like all `format*` input — formatting exists only
  through the toolbar.

## [0.20.0] — 2026-07-12

### Added
- **`w-text` side menu for document-level actions** — new `MenuPlugin`
  contract (`Profile.Menu`, sealed `MenuItem`/`MenuAction`): plugins
  declare actions under a named group (`wtext-export`/`wtext-import` are
  the standard ids), the widget renders one accordion section per group —
  `w-tabs mode="accordion"`, native `<details>` under the hood — in a
  column beside the editor, and composes each action's `Help` into the
  toolbar's "?" dialog. A hamburger button collapses the column to hand
  the width back to the editor. Pay-per-use: no items, no column; the
  w-tabs family is registered by the app, not by `w-text`.
- **EPUB export for `w-text`** — new `wtextepub` module (its own Go module,
  keeping ugarit out of wings' dependency tree): `wtextepub.Menu` puts
  "Export › EPUB" in the side menu, packaging the editor document as an
  EPUB 3 e-book via github.com/luisfurquim/ugarit and downloading it. The
  portable `Build` re-serializes the browser's HTML as well-formed XHTML
  (self-closed voids, XML-safe entities, literal NBSP) and is natively
  tested by unzipping the output and parsing every document with
  `encoding/xml`. Book language is `wings.Locale` at click time.
  `EditorCore` gains `Content()` — the whole-document serialization
  `&value` already persisted, now readable by exporter plugins.

## [0.19.0] — 2026-07-11

### Added
- **`w-text` char/letter/word counter** — `wtext.CounterToolbar{}`, a stock
  toolbar plugin rendering a live count docked to the toolbar's right edge:
  characters (runes, spaces included, line breaks not), letters
  (`unicode.IsLetter`) and words (whitespace-separated fields carrying at
  least one letter or digit — standalone punctuation is not a word). Built on two
  contract additions open to custom plugins: `StatusItem`, a passive sealed
  toolbar kind whose `Format` message id resolves to a `fmt` template filled
  with `Args`' values on every state refresh (translators reorder with
  `%[2]d`), and `EditorCore.DocText()`, the whole-document plain text with a
  newline at every block boundary so words in adjacent paragraphs don't
  fuse. `StatusItem` carries `Help` and joins the composed help dialog like
  every other kind. The live-demo Widgets tab's editor now shows it.

## [0.18.1] — 2026-07-10

### Added
- **`w-text` translates a pasted element's inline `style=""` into a
  registered class instead of dropping it.** `epubhtml.FilterCSS` reduces
  the declaration list to the properties the profile already supports
  (font, color, alignment, indent, spacing, …), silently keeping what it
  recognizes and dropping the rest — unlike `SanitizeCSS` (which exists to
  validate a webdev's own `DefineClass` call and rejects the *whole* list
  over one unrecognized property), a real document's inline style
  routinely mixes a couple of supported properties with several this
  profile was never meant to carry (`vertical-align`, `white-space`, …),
  and losing the safe ones over the unsafe ones would throw away exactly
  the formatting worth keeping. Survivors are registered under a
  deterministic name (`epubhtml.PasteClassName`) so identical inline
  styles repeated across many pasted elements — every paragraph in a
  Google Docs export typically shares one verbatim — share one class
  instead of registering a near-duplicate per element. The name is a
  hash of the declarations sorted by property (not the raw string): two
  styles listing the same properties in a different order — nothing
  about how a source serializes `style=""` guarantees one order over
  another — still collapse onto the one class. Sorting by property name
  rather than the whole declaration matters: `color:red;color:blue` and
  `color:blue;color:red` both duplicate `color`, but the CSS cascade
  means whichever comes last wins, so they are genuinely different (one
  nets blue, the other red) and must not collide — a stable sort keeps
  duplicated properties in their original relative order, so only
  actually-equivalent inputs collapse.
- **`w-text`'s toolbar gets a composed help dialog, and the `ToolbarItem`
  contract grows a `Help` field to feed it.** `ToggleItem`, `ButtonItem`,
  `SelectItem` and `InputItem` each gained a `Help` message id alongside
  `Label` (additive — existing plugin code with named-field literals
  compiles unchanged, `Help` simply defaults to "" and that item is
  omitted from the dialog). A trailing "?" button — shown only when at
  least one active plugin's item declares `Help` — opens a `w-dialog`
  listing every documented control's label and explanation, gathered by
  walking `profile.Toolbar`'s `Items()`: this is how a `ToolbarPlugin`
  "delivers its own help" without the widget knowing anything about what
  any particular plugin does. `BasicToolbar`, `FontToolbar` and
  `StyleToolbar` now document every control they declare.

### Fixed
- **The toolbar's help dialog rendered as an empty dark box instead of its
  content.** `<w-dialog>`'s overlay is `position: fixed`, meant to cover the
  viewport — but a fixed-position element is instead positioned relative to
  the nearest ancestor that establishes a new containing block, and `w-tab`'s
  own `:host` rule sets a non-`none` `backdrop-filter` unconditionally (its
  "atmosphere opt-in" pattern reads `blur(var(--wings-surface-blur, 0))`,
  and `blur(0)` still counts as non-`none` per the CSS spec, even though it
  visually does nothing). Nested inside a tab panel, as `w-text` is in the
  demo, the dialog rendered off-screen, scrolled away with the panel's own
  content instead of centering over the viewport. It now mounts at
  `document.body` instead, escaping that (and any future ancestor with the
  same property) entirely. Because wings' own `@cancel`/`Trigger` plumbing
  resolves a named handler by walking up the DOM ancestor chain — and can no
  longer reach back into the toolbar's host once the dialog sits outside its
  tree — the close button is now wired with a direct DOM listener instead.
- **`w-text` formatting toggles now survive their own DOM surgery.**
  `Wrap`/`Unwrap`/`ApplyClass`/`RemoveClass` carve and lift text nodes to
  apply or remove a mark/class over part of a range — pure restructuring,
  never a text-content change — but the live selection did not reliably
  survive it: a boundary point whose node got detached or re-parented
  could be repositioned by the browser's own heuristics anywhere in the
  document (observed escaping the shadow root into unrelated whitespace),
  and the remembered fallback selection could keep pointing at a stale
  node that happened to still pass validity checks while no longer
  meaning what it used to — e.g. toggling Bold off on part of a bold
  range would visibly un-bold the text correctly, but the toolbar button
  stayed lit and a second click on a triple-click-selected paragraph
  would silently shrink the selection to a leftover fragment instead of
  toggling the whole thing. All four methods now capture the selection
  as character offsets from the editor root before mutating and
  explicitly re-locate and reapply those same offsets afterward —
  robust to arbitrary node restructuring since a formatting-only edit
  never changes the text content or its order.
- **`w-text`'s Bold/Italic buttons can now see and clear pasted
  `<strong>`/`<em>`.** Content pasted or loaded from elsewhere may
  legitimately carry those semantic marks (the profile has always kept
  them valid), but the toolbar's own Bold/Italic only ever looked at
  their CSS-class counterpart (`wt-b`/`wt-i`), so text that arrived
  already bold/italic this way read as "not active" and had no way to be
  turned off from the toolbar at all. The toggle now recognizes either
  representation — lighting up for whichever is present, and clearing
  whichever is actually there (the class, the mark, or both) — while
  still only ever *writing* the class for new formatting, so the
  CSS/named-style capture path is unaffected.
- **Pasted paragraph breaks expressed as `<br><br>` are now recognized as
  real paragraph boundaries.** Not every source wraps each paragraph in
  its own block element — plain editors, chat apps, and some word
  processors' partial-copy path export a blank line as a run of
  consecutive `<br>` inside one container instead. A paste like that
  used to land as one block with the break preserved as literal line
  breaks (two paragraphs visually merged into one); a run of 2 or more
  `<br>` is now split into separate blocks, while a single `<br>` still
  means what it always did — a literal line break within one paragraph
  (an address, a line of verse).
- Pasting into an empty paragraph (a fresh block, or one just cleared) no
  longer leaves an empty paragraph on each side of the pasted content —
  the empty block is replaced outright.
- **Pasting from Google Docs no longer merges every paragraph into one and
  falsely bolds the whole thing.** Docs wraps its ENTIRE clipboard export in
  a single `<b style="font-weight:normal" id="docs-internal-guid-…">`,
  purely to cancel `<b>`'s default rendering, even when nothing was bold —
  and lets it hold real `<p>` paragraphs despite `<b>` being inline-only
  per the HTML spec (browsers tolerate it). Canonicalizing that wrapper to
  `<strong>` and then dissolving "block inside inline" content (the
  correct rule for genuinely malformed markup) erased every paragraph
  break with nothing standing in for them, and bolded text that was
  explicitly marked *not* bold. A mark-shaped wrapper whose direct
  children are actually blocks is now unwrapped instead — its paragraphs
  survive as themselves. A trailing `<br class="Apple-interchange-newline">`
  — WebKit's own clipboard-boundary filler, seen on copies mediated by
  Safari/WebKit's editing stack — is dropped, the same as `<meta>`. Each
  paragraph's own `style=""` (justification, indent, spacing) and each
  run's (font, color) now survive too, via the inline-style-to-class
  translation above — a Docs paste keeps its visible formatting, not just
  its paragraph breaks.

## [0.18.0] — 2026-07-07

### Added
- **`wtext.FontToolbar`** — font face and font size pickers plus the four
  paragraph alignment toggles for `w-text`. Faces and sizes are configurable
  (defaults: the CSS generic families and an em-based size ladder). No choice
  ever becomes an inline style: each is a deterministic utility class
  (`wt-ff-<id>`, `wt-fs-<id>`, `wt-al-<dir>`) defined at attach time, one per
  axis — picking another face replaces the previous one on the range. A pick
  at a collapsed caret arms as **pending**, like bold: the next typing comes
  out in the new font, moving the caret first disarms.
- **`wtext.StyleToolbar`** — Word's style gallery: a "create style from
  selection" prompt captures the formatting classes covering the selection
  into one named, reusable class (merging their CSS, innermost wins, and
  replacing them on the source selection, which then follows the style), and
  a picker applies registered styles with a "(none)" option. User style names
  can't take the reserved `wt-` prefix; `wt-*` direct formatting stays on the
  range and overrides the style, as direct formatting does in Word.
- **Inline classes with the Word split.** `EditorCore.ApplyClass`/`RemoveClass`
  now split a class's CSS by property: character declarations (fonts, colors,
  decorations) ride `<span class>` over the exact range, paragraph
  declarations (alignment, indent, margins, page/breaks) mark the touched
  blocks. One class name, two scoped rules (`span.name` / block-only `.name`),
  so a block never inherits character formatting it should not carry. `<span>`
  joins the content profile as a **class carrier**: it may exist only while
  carrying a registered class — classless spans are dissolved by the filter
  and the canonicalizer, including the ones browsers generate on their own.
- **`EditorCore` class registry reads** — `Classes()`, `ClassCSS(name)` and
  `ClassesAt(sel)` (outside-in, pending-aware) — plus exported toolbar
  helpers `SwapClass`, `ClassPick`, `ClassToggle`, `ClassCurrent`,
  `ClassActive`.
- **`wtext.InputItem`** — new sealed toolbar item kind for values a click
  cannot express (a style name, a link URL): the widget renders a button that
  opens a popover with a `w-input` and confirm/cancel; Enter confirms, Esc
  dismisses. Profiles using one need `widget/input` imported.
- **`wtext.InitPlugin`** — optional plugin hook run once per editor at attach
  time, before content loads (where `FontToolbar` defines its utility
  classes, so persisted documents survive the class filter).
- **`epubhtml`**: `SplitCSS`/`PropIsBlock` (character vs paragraph property
  split), `MergeCSS` (order-preserving, later wins), `BlockList`,
  `IsInline`/`RequiresClass`, and a new fuzz target guaranteeing the split
  loses no declaration and both halves survive re-sanitization.
- **`EditorCore.ClassSpanned(s, name)`** — reports whether a class rides an
  actual `<span class>` covering the *whole* selection (both ends, the
  Word nuance `InMark` gives semantic marks), as opposed to merely being
  inherited from the enclosing block's own class — the read a mixed
  (character + paragraph) named style needs to avoid a false "already
  applied here" for untouched text sharing a paragraph with styled text.
  Plus `ToggleClass`/`ClassMarkToggle`/`ClassMarkActive`, the exported
  helpers built on it for a plain on/off character class (no picker
  family) like Bold or Italic.

### Changed
- **Bold and Italic are CSS now, not `<strong>`/`<em>`.** `BasicToolbar`'s
  Bold/Italic buttons apply utility classes (`wt-b` `font-weight: bold`,
  `wt-i` `font-style: italic`) through the same span mechanism as
  `FontToolbar`, instead of wrapping semantic mark elements. A toolbar's
  Bold/Italic click is a *visual* toggle for nearly every user — not an
  assertion that the text carries strong importance or emphasis — and
  treating it as one had a real cost: `StyleToolbar.CreateStyle` only ever
  captured CSS classes, so a style built from a selection that included
  bold silently dropped the bold on reapplication elsewhere. As a class,
  bold/italic flow through the exact same capture-and-merge path as
  font/size/alignment, so a named style now carries everything it visibly
  had. `<strong>`/`<em>` stay fully valid in the content profile — pasted
  or loaded content that already carries them (a document authored
  elsewhere, semantic markup a custom toolbar still wants to produce)
  keeps working; only the stock toolbar's own buttons stop minting new
  ones. `code` is unchanged — a code span is structural, not a font
  weight, and stays the semantic `<code>` mark.
- **`w-text` value format: a complete EPUB-style content document.** `Get`,
  `@input`/`@change` and form submission now carry
  `<!DOCTYPE html><html><head><style>…</style></head><body>…</body></html>`,
  where the head `<style>` holds one `.name { css }` rule per named class the
  content actually uses — styles round-trip through storage. Loading accepts
  both this form and the old bare fragment; every class rule found in the
  head is re-validated (class-name grammar + CSS sanitizer, bounded count)
  before adoption, and a document can never redefine a `wt-*` utility class
  owned by the attached plugins.
- The stock block picker's built-in English label changed from "Style" to
  "Block" — "Style" now names the `StyleToolbar` picker.
- Toolbar `SelectItem.Options` is re-queried on refresh and the combobox
  options attribute is rewritten when it changes (the style picker grows as
  styles are created). The JSON is byte-stable so unchanged lists never cause
  a spurious dropdown reload.

### Fixed
- A `w-text` created programmatically (`document.createElement` + `.value` +
  append) now seeds its content from the host `value` property; the empty
  template binding no longer shadows it.

## [0.17.0] — 2026-07-06

### Added
- **`w-text` rich-text editor widget** — a pluggable `contenteditable` editor
  in the `w-input` family (label/field/feedback anatomy, sizes, form
  participation). It ships a **`basic` profile**: a bold/italic/code toggle
  toolbar plus a block-style picker (`p`, `h1`–`h6`, `blockquote`, `pre`),
  rendered with WINGS's own `w-button`/`w-combobox` (so an app must also
  import those). Content is stored and submitted as EPUB-flavored HTML; bind
  `&value` to a `wings.FieldCodec` (e.g. `field.NewText()`) and it seeds the
  editor and reads back on blur. Native form lifecycle: `form.reset()` restores
  the mount-time content **and** clears the undo history, `<fieldset disabled>`
  makes the surface read-only. Toolbar labels are translatable
  (`<span slot="labels">` + built-in English fallback) and re-translate live
  on `SetLang`. Toggling a mark at a collapsed caret arms it as **pending**
  (Word behaviour): the next typing comes out marked — or escapes the mark
  when toggling off inside one — and moving the caret first disarms it.
- **`wtext` package — the editor engine and plugin API.** Split portable /
  js-wasm like the rest of WINGS: the plugin surface (`EditorCore`,
  `EditionPlugin`/`ClipboardPlugin`/`ToolbarPlugin`, the safe-by-construction
  `Fragment` builder, the sealed `Mark` constructors, exported toolbar helpers)
  compiles and unit-tests under the native toolchain, so a plugin author can
  test against a fake core without a browser; the js side is the mechanism
  (filtering walker, event spine, undo). Selections address the DOM through
  **opaque per-turn handles** (never a live node), so a plugin can neither hold
  nor leak a reference outside the editable root. Undo/redo is the core's own,
  DOM-level and bounded (100 steps / ~2 MB); `Txn` groups writes into one step.
  `RegisterProfile(name, Profile{…})` makes a profile selectable from a template
  via `profile="…"`.
- **`epubhtml` package — the portable content-security policy** (the "EPUB
  Content Document, no-script" profile). Pure Go (no `syscall/js`), so it is
  unit-tested and **fuzzed** natively: element/attribute allowlists,
  URL canonicalization (`http`/`https`/`mailto`/`#frag` only, userinfo
  rejected, IDN→punycode so homograph spoofs become visible, mailto rebuilt
  from validated parts to kill header injection, optional app `LinkPolicy`),
  invisible/bidi-control stripping (Trojan-Source aware; keeps ZWJ/ZWNJ), and a
  CSS declaration sanitizer for named classes. The editor sanitizes by
  **allowlist-copy through the browser's own `DOMParser`** — never a second Go
  HTML parse — so there is no parser differential for mutation-XSS to exploit,
  and pasted/loaded/dropped markup all take that one road. Fuzzing found three
  real IDN encode/decode asymmetries before ship.
- **`wings.OnDisconnect(tag, hook)`** — a per-instance teardown hook (mirroring
  `OnRetranslate`/`OnFormReset`), run when an instance leaves the DOM, for
  resources that reach outside the element's subtree and so escape the built-in
  `dom.AddEvent`/`dom.Observe` auto-release (a document-level listener, a
  hand-built `MutationObserver`). `w-text` uses it to detach its editor.

## [0.16.16] — 2026-07-04

### Added
- **`w-input` is a complete form citizen** — it now handles the form-associated
  lifecycle callbacks. `form.reset()` restores each field to its mount-time
  default value and clears validation; an ancestor `<fieldset disabled>`
  disables the field (the browser fires `formDisabledCallback` without touching
  the `disabled` attribute, so the widget reflects it to the inner input and a
  `:host([data-form-disabled])` hook).
- **`w-button type="reset"`** — a reset button inside a `<form>` now calls
  `form.reset()` (previously it only handled submit).
- **`wings.OnFormReset` / `wings.OnFormDisabled`** — per-tag hooks for the form
  lifecycle callbacks (mirroring `OnRetranslate`), wired through
  `prana_helper.js`. Any form-associated widget can opt in.

## [0.16.15] — 2026-07-03

### Added
- **`w-button` widget** — semantic variants (`secondary`/`primary`/`ghost`/
  `danger`/`success`), three sizes and shapes, loading spinner, prefix/suffix
  slots, full `::part()` surface, and host state attributes for pure-CSS
  theming.
- **`w-input` widget** — label/field/feedback anatomy with `::part()` on every
  sub-element, helper/error zones, clearable mode, character count, sizes, and
  host state hooks (`data-focused`, `data-invalid`, …) so a floating label or a
  danger border needs no Go changes.
- **Typed two-way binding** — `&value` now also works on custom elements, and
  a bound map entry implementing `wings.FieldCodec` (`fmt.Stringer` +
  `FromString`) keeps its Go type across the round-trip instead of decaying to
  a string. Add `wings.Validator` and every write-back validates, returning a
  message **id** that `w-input` resolves against translated
  `<span slot="errors" id="…">` nodes (or a document-level message table) and
  wires to the native constraint-validation API — `form.checkValidity()` and
  `:invalid` work for free, and messages re-resolve on `SetLang`.
- **`wings/field` package** — ready-made codecs/validators (`NewText`,
  `NewEmail`, `NewInt`, `NewPattern`); pure Go, unit-tested with the native
  toolchain. Empty values are valid by design — use `required` for that.
- **Material skins (`outlined`, `filled`, `underlined`)** — a new
  `CategoryMaterial` skin category governs the structural surface form of
  field widgets globally; `glasslighting` (Lighting) and the `glassmorphism`
  bundle (= `glass` + `glasslighting`) round out the set at 23 built-in skins.
- **`wings.OnRetranslate(tag, hook)`** — widgets can register a per-instance
  hook that runs after a `SetLang` re-render (used by `w-input` to refresh
  validation messages).
- **Native form participation (ElementInternals)** —
  `ComponentOpts.FormAssociated` defines a custom element as form-associated
  (`prana_helper.js` attaches internals, exposed as `_internals`). `w-input`
  mirrors the inner input's ValidityState into the internals, so inside a
  native `<form>` an invalid field (native constraints or a bound `Validator`)
  blocks `form.checkValidity()`/submission, and a `name` attribute puts the
  value in the submitted data. `w-button` gained the native-like `type`
  behavior: inside a form a click submits via `requestSubmit` (validation runs
  first); `type="button"` opts out.
- **`@input` event on `w-input`** — fires per keystroke; `@change` now follows
  native semantics and fires on blur, after the two-way write-back.
- **`dom.Observe` / `RmObserver` / `RmObserversUnder`** — registered
  MutationObservers, auto-released on component disconnect (mirrors the
  `dom.AddEvent` lifecycle). The built-in widgets migrated to it.
- **a11y in `w-input`** — `aria-invalid` on the inner input, `aria-describedby`
  wiring to helper/error, `role="alert"` on the error message, and `aria-label`
  reflected from the host to the real control.

### Changed
- **`label`, `helper`, `error` are translatable attributes by default** — the
  human-text attributes of `w-input` join the default `TranslatableAttrs` /
  `gen_i18n` set (alongside `title`/`placeholder`/`alt`/`aria-label`), so a
  `<w-input label="…" helper="…">` localizes without per-app wiring. Opt a
  value out with `translate="no"`, or edit the list via
  `AddTranslatableAttrs`/`RemoveTranslatableAttrs` and the `gen_i18n`
  `-attrs`/`-add-attrs`/`-no-attrs` flags.
- **`field.NewInt(min, max, notIntID, rangeID)`** — distinct message ids for
  "not a number" and "out of range".
- **wlate dogfoods the new widgets** — its raw `<button>`/`<input>` elements
  became `w-button`/`w-input` (tab chips, Approve/Save, copy button, inflection
  grid cells), styled via `::part()`.

### Fixed
- **`w-input` typing bug** — typing triggered a sync with the stale reactive
  value, overwriting the input mid-keystroke; the widget now writes the map
  value directly before any derived update.
- **MutationObserver leak** — observers built by hand in `w-input`/`w-button`/
  `w-tabs` pinned their Go callbacks forever (same class as the 0.16.14
  `dom.AddEvent` leak); all use `dom.Observe` now, freed on disconnect.
- **Validation id CSS-escaped** — a `Validator` id containing a quote/bracket
  made `querySelector` throw, panicking the whole WASM app; ids are now passed
  through `CSS.escape`.
- **Two-way binding hardened** — reads of a missing/non-string `value` property
  on a bound custom element no longer corrupt the map with placeholder strings;
  the change listener uses `addEventListener` (an author assigning `onchange`
  can't clobber it) and is detached before release, so a late event cannot hit
  a released callback.

### Removed
- **`prana2.js`** — the original JS prototype; the Go implementation in
  `refs.go` supersedes it entirely.

## [0.16.14] — 2026-06-15

### Added
- **App-flavored security skills in the `wings-authoring` plugin** —
  `sec-wasm-go`, `sec-hostile-input`, `sec-fail-operational`,
  `sec-supply-chain`, `sec-minimal-trusted-code`, and `sec-fuzzing`, re-aiming
  WINGS's own hardening practices at the apps you build with it. The
  `wings-component` skill also gained worked examples for state-driven views,
  reading native event values safely, loading data from a backend, and derived
  (filtered/sorted) lists.
- **Cross-tool wrappers to `AGENTS.md`** — thin Cursor (`.cursor/rules/`), Kiro
  (`.kiro/steering/`), and GitHub Copilot (`.github/copilot-instructions.md`)
  config files re-point to the canonical `AGENTS.md`, so non-Claude assistants
  pick up the guide through their native mechanism (no content is duplicated).

### Fixed
- **Native listeners are released on disconnect.** A listener registered with
  `dom.AddEvent` is now freed when its component leaves the DOM (new
  `dom.RmEventsUnder`, called from the disconnect path); previously it leaked
  across create/destroy cycles. `RmEvent` is idempotent, so calling it manually
  as well is still safe. Surfaced by validating the new `sec-wasm-go` skill
  against a generated component — the kind of bug the security work is meant to
  catch.

## [0.16.12] — 2026-06-13

### Added
- **Fuzz targets for the parsers** plus a `fuzz` build target.
  `go run ./cmd/build fuzz` runs every `Fuzz*` for a fixed budget each, covering
  the `expr` flex/reference readers, `codec`, the `gen_i18n` catalog aligner,
  catalog signature verification, the `<lang>.fmt.json` parser, and decimal
  formatting. Like `vulncheck`, it is not part of `all`.
- **On-demand watch mode in `dev`** (`WINGS_WATCH_MODE=on-demand`): source
  changes are only logged; the rebuild runs when you `touch REBUILD` at the app
  root — handy when an edit spans several files. Default `auto` keeps the
  rebuild-on-every-save behavior.
- **Typed `wi18n.CatalogSignatureError`** so `SetLang` error callbacks can
  branch on tampering (via `errors.As`) vs ordinary load failures. The
  live-demo `locale-switcher` now reverts its `<select>` on failure and fires
  an `@error` trigger; the demo shell opens a `w-dialog` with a
  signature-specific message.

### Security
- **Signature enforcement extended to secondary catalogs**: with a public key
  configured, `<lang>.inflections.json` and `<lang>.fmt.json` that load must
  also carry a valid `.sig` (absent optional files remain fine). `gen_i18n
  -sign-key` now signs them alongside the main catalogs.

### Changed
- **`verifyCatalog` and the fmt-config / decimal parsers dropped their
  `js && wasm` build tag** so they compile and fuzz natively; browser-only
  logic (the root runtime, `Intl` formatting) stays tagged.

### Fixed
- **`formatDecimal` mis-rendered the minimum `int64` amount** — negating it
  overflowed and leaked a stray double minus. Found by the new fuzzing.

## [0.16.11] — 2026-06-12

### Added
- **`vulncheck` build target.** `go run ./cmd/build vulncheck` runs govulncheck
  over every module in the repo — a native call-graph pass plus a `GOOS=js`
  package-level pass, since js-only packages are excluded from the native one
  by build constraints. Any finding fails the run. Part of the release
  checklist; not part of `all` (it needs network access for the vulnerability DB).

### Security
- **`golang.org/x/net` upgraded v0.53.0 → v0.55.0** (with sibling `x/*` bumps),
  clearing the five x/net vulnerabilities the first `vulncheck` run reported.
- **`toolchain go1.26.4` pinned in go.mod**, clearing the eight Go standard
  library vulnerabilities the same run reported (fixed in go1.26.2–1.26.4).
  Builds on older local toolchains transparently fetch 1.26.4.

### Changed
- **Six secure-coding skills versioned** (`.claude/skills/sec-*`): minimal
  trusted code, hostile input, fail-operational, supply chain, Go-on-WASM, and
  fuzzing — the practices the codebase follows, written down for AI-assisted
  sessions.
- **Local scratch dir renamed `work/` → `_work/`** so Go tooling (`./...`)
  skips it natively; it was failing `go test ./...` and showing up in scans.

## [0.16.10] — 2026-06-09

### Changed
- **README: the dev container gets its own section** plus a line under
  "Why WINGS?"; "What's New" pruned to the 0.16.x line. Docs-only release.

## [0.16.9] — 2026-06-09

> **First stable dev container.** The Docker rebuild-on-save path — experimental
> since `0.16.0-alpha` — is promoted to stable: serving a full app inside the
> container (build, `gen_i18n`, dictionary baking, and rebuild-on-save) is now
> validated end-to-end on a real app.

### Changed
- **The Docker dev container is no longer experimental.** The `⚠️ Experimental`
  notes are dropped and the version sheds its `-alpha` suffix. There is no code
  change from `0.16.8-alpha` — the watcher fixes from `0.16.6`–`0.16.8` ship here
  as the first stable cut.

## [0.16.8-alpha] — 2026-06-09

> **Pre-release.** Builds on `0.16.7-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Fixed
- **A quick second edit is no longer dropped.** The watcher's loop guard ignored
  *all* events while a build ran and folded the post-build fingerprint over the
  whole tree, so a save made during the (seconds-long) wasm compile was both
  ignored and absorbed into the fingerprint — the edit silently never compiled.
  Echo detection was reworked: each watched file's content hash is recorded when
  its event arrives (before the rebuild it triggers) and only the build's actual
  outputs are recorded afterward, so a real edit — even one made mid-build, now
  re-examined when the build finishes — always rebuilds, while the build's own
  writes still hash to a known value and are ignored. The 5-second echo window is
  gone; the decision is purely by content.

### Fixed
- **The dev watcher's echo detection now covers all build outputs.** `0.16.6`
  fingerprinted only the gen_i18n catalogs, but a build also writes `*.i18n.html`
  template outputs next to their sources — those slipped through as "real edits"
  and kept the loop alive. The fingerprint now hashes the whole watched tree, so
  every file the build writes back is recognized as its own echo.

## [0.16.6-alpha] — 2026-06-09

> **Pre-release.** Builds on `0.16.5-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Fixed
- **The dev watcher no longer rebuilds in an endless loop.** `gen_i18n` rewrites
  catalogs (and auto-flex writes `*.inflections.json`) into the watched i18n
  source tree, so the build's own output kept re-triggering it. The watcher now
  ignores events during a build and, for a few seconds after, tells the build's
  own writes apart from real edits by content hash: an event whose file still
  matches what the build wrote is the echo and is dropped, while a genuine edit
  (different content) rebuilds at once — even within that window.

## [0.16.5-alpha] — 2026-06-09

> **Pre-release.** Builds on `0.16.4-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Fixed
- **`go.work` is no longer published in the module zip.** The repo's local-dev
  workspace file was tracked, so the Go proxy packed it into the wings module
  zip. A downstream `go get` then landed a `go.work` in the module cache whose
  `./example`, `./helpers/wlate`, `./live-demo` `use` entries point at
  sub-modules excluded from the zip — so compiling `gen_i18n` from the cached
  wings tree failed with "open example/go.mod: no such file or directory". The
  file is now `.gitignore`d: it stays on disk for local development, only out of
  what is published.
- **The dev loop builds `gen_i18n` with `GOWORK=off`.** Belt-and-suspenders for
  the above: it resolves `gen_i18n`'s deps against wings's own `go.sum` (the
  reason it builds from the module dir) and stays immune to any `go.work` in
  scope, including the ones already shipped in `0.16.3-alpha`/`0.16.4-alpha`.

### Retracted
- **`v0.16.3-alpha` and `v0.16.4-alpha`** — both shipped the stray `go.work` and
  break a from-cache `gen_i18n` build. `go` will skip them; pin `0.16.5-alpha`.

## [0.16.4-alpha] — 2026-06-08

> **Pre-release.** Builds on `0.16.3-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Added
- **The dev container aligns the app's `go.mod` to `WINGS_VERSION`.** `gen_i18n`
  is compiled from the wings tree the app pins, so it must match the baked
  `wings-dev`/`dictbuild` binaries (installed from `WINGS_VERSION`). The loop now
  bumps the app's `go.mod` up to `WINGS_VERSION` when it is older (a `go get`,
  logged); a `go.mod` pinning a *newer* wings wins and only warns. Setting
  `WINGS_VERSION` is the webdev's opt-in — leave it at your `go.mod` version to
  change nothing.

### Fixed
- **Dev mode no longer fails on a fresh module cache.** A clean dev container
  (empty module-cache volume) left `go list -m -f {{.Dir}}` returning an empty
  wings dir, so the first build ran with no `go.mod` in scope ("go.mod file not
  found"). The loop now downloads the module before resolving its directory.

## [0.16.3-alpha] — 2026-06-07

> **Pre-release.** Builds on `0.16.2-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Added
- **Region locales auto-fall-back to their base language for `-auto-flex`.** A
  catalog locale such as `en-US` or `es-AR` no longer needs its own dictionary:
  `dictbuild` bakes it from the base `en`/`es` source and writes the honest
  `en.db`/`es.db` (never a misleading `en-US.db`), and `gen_i18n` mirrors the
  same `en-US`→`en` fallback when it loads the dictionary. Portuguese keeps its
  localised `pt-BR`/`pt-PT` dictionaries, which are not interchangeable. The new
  `gen_i18n -dict-strict` flag (and `WINGS_DICT_STRICT` in the dev container)
  refuses the fallback, leaving a locale empty unless its exact `.db` exists.

### Fixed
- **`dictbuild -lang en-US` no longer aborts with "not in the auto-fetch
  table".** Region/script variants without a dedicated dictionary now resolve to
  their base language instead of failing, so baking the dictionaries for a
  region-tagged catalog (`pt-BR,en-US,es-AR`) works in one shot.

## [0.16.2-alpha] — 2026-06-07

> **Pre-release.** Builds on `0.16.1-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Added
- **Dev mode serves i18n apps end-to-end, including modules in a sub-directory.**
  When `WINGS_DEFLANG` is set, the dev loop now publishes the freshly generated
  (and signed) catalogs into the webroot's `i18n/` on every rebuild, so a
  translated app works in the container with no extra steps. `WINGS_MAIN` now
  means the **module directory** (the one with `go.mod`); all `go` commands run
  there, so an app root that merely holds the module in a sub-dir and the webroot
  in a sibling — exactly the bundled live-demo (`live-demo/` + `docs/`) — works by
  copying folders. A new `WINGS_I18N_PATH` (relative to the module, default `.`)
  lets `gen_i18n`'s scan dir differ from the build target (the live-demo scans
  `mod` while building the module root). `dev/docker/` documents a copy-only
  recipe for running the live-demo in the container with only `.env` flags.

### Changed
- **Sub-modules use a `go.work` workspace instead of local `replace`s.** The
  `live-demo`, `example`, and `wlate` modules dropped their
  `replace …/wings => ../` directives (and `example` its local `goose` replace)
  in favour of a repo-root `go.work`. The "use local wings" override now lives in
  one file that does not travel when a module is copied out — so copying, say,
  `live-demo/` to a fresh folder resolves wings from the proxy (`require …/wings
  v0.15.9`) and builds with no `go.mod` edits, which is what the dev container
  needs. Lint in `dev` mode is now scoped to `WINGS_MAIN` rather than the whole
  app root.

### Fixed
- **`.env.example` no longer breaks on inline comments.** Comments are now on
  their own lines: docker compose reads an inline `# …` on an *empty* value as
  the value itself, so `WINGS_DICT_LANGS=  # comma list, e.g. pt-BR,en-US` was
  resolved to that comment string — triggering a (failing) dictionary build for
  an app that set nothing. Also clarified that dictionaries use language tags
  (`en`, `es`), not region tags (`en-US`, `es-AR`).

## [0.16.1-alpha] — 2026-06-07

> **Pre-release.** Fixes on top of `0.16.0-alpha`; the Docker dev path is still
> experimental (see the `0.16.0-alpha` note below).

### Fixed
- **Dev server no longer exposes the source tree.** The embedded server now
  disables directory listings: with `WINGS_WEBROOT` at the app root and no
  `index.html`, it previously served a browsable index of the source — `.env`
  files and signing keys included. Directory listings now return 404, dotfiles
  and `*.key`/`*.pem` are never served by direct path, and the server warns at
  startup when the webroot has no `index.html`.
- **Dev dictionary build uses an older GCC.** The throwaway dictionary stage now
  builds on Debian (GCC 10): recent GCC rejected unitex-core's `int x = NULL;`
  idiom, breaking the Unitex compile.
- **Clearer `dev` error when the wings module is unresolved.** Surfaces the
  underlying `go list` stderr instead of a bare "exit status 1".

## [0.16.0-alpha] — 2026-06-06

> **Pre-release.** The native `cmd/build dev` loop is tested and stable; the
> **Docker dev image is experimental and not yet validated end-to-end.** The
> image installs the dev tool via `go install …/cmd/build@<version>`, which
> requires this release to be published on the module proxy first — a
> chicken-and-egg that only clears once `v0.16.0-alpha` is tagged and pushed
> (then `WINGS_VERSION=v0.16.0-alpha` builds the image). The Docker path will be
> promoted to stable in `v0.16.0` after that round-trip is verified.

### Added
- **Dev container + `cmd/build dev` mode.** A zero-toolchain development loop for
  building your *own* wings app: edit source on the host and the system rebuilds
  `wings.wasm` and serves it on every save. The new `dev` mode in the build
  orchestrator (`go run ./cmd/build dev`, or the published binary) is generic —
  it resolves the wings module your app depends on via `go list -m`, lints your
  templates, optionally runs `gen_i18n` (when `WINGS_DEFLANG` is set), copies the
  JS helpers, compiles the wasm, serves the webroot, and watches the tree
  (debounced) for rebuilds. A failed build never stops the loop. Configuration is
  entirely through `WINGS_*` environment variables. `WINGS_HTTPD` lets you swap
  the built-in static server for your own backend command. File watching uses
  `github.com/fsnotify/fsnotify` (a new, pure-Go dependency).
- **i18n auto-flex and auto-translate in the dev loop.** When `WINGS_DEFLANG` is
  set, `WINGS_AUTO_FLEX` adds the dictionary inflection pass (`-auto-flex
  -dict-dir`) and `WINGS_AUTO_TRANSLATE` adds the machine/LLM pass. Translation
  backends are configured through `WINGS_TR_*` (`backend`, `url`, `model`, `key`,
  `timeout`), which synthesize a `gen_i18n.json` — but only when the app does not
  already ship one (a hand-authored config always wins).
- **Docker dev templates (`dev/docker/`).** Ready-to-copy `Dockerfile`,
  `docker-compose.yml`, and `.env.example` (plus a README): drop the three files
  into your app, `docker compose up`, and develop with your source bind-mounted
  and the module cache persisted across runs. No Go toolchain required on the
  host. The image is multi-stage: a throwaway builder bakes the Unitex
  dictionaries you list in `WINGS_DICT_LANGS` (compiling Unitex from source), so
  the lean final image carries only the resulting `<lang>.db` files.

## [0.15.9] — 2026-06-06

### Added
- **Go build orchestrator (`cmd/build`).** A single cross-platform tool replaces
  the four `build.sh` scripts: `go run ./cmd/build <lib|example|live-demo|wlate|all>`.
  It does in pure Go what the scripts shelled out for — SRI hashing
  (`crypto/sha512`), the wlate `.meta.json` placeholders (`encoding/json`), file
  copies, and the SRI rewrite — so `sed`, `openssl`, and `python3` are no longer
  needed and the build runs natively on Windows. The `build.sh` files are now
  thin wrappers around it (the old command still works).
- **Build-time lint for camelCase binding names.** Each target scans its
  templates and **fails the build** if a binding attribute name (`?cond`, `*arr`,
  `**arr`, `&attr`) contains an uppercase letter, reporting `file:line`. The
  browser lowercases attribute names, so such a binding silently never matches
  its model — previously an invisible render bug.

### Changed
- **Standardized the wasm binary name on `wings.wasm`.** Every demo and the docs
  now build and load `wings.wasm` — previously live-demo (`docs/`) and wlate
  (`dist/`) emitted `main.wasm`, while `example/` shipped a stale `main.wasm` the
  build no longer produced. The example is now self-contained like the others:
  the build copies `prana_helper.js` and `wasm_exec.js` into `example/`, so its
  `index.html` references them locally. Dropped the dead committed binaries
  `example/main.wasm` and `example/wprana.wasm` (the latter a pre-rename
  leftover).

### Fixed
- **Example app `?showExtra` binding.** `example/mywidget` used a camelCase
  conditional name that the browser lowercased, so the "Extra" block never
  rendered. Renamed to `?show_extra` (matching the model key and the README's
  Full Example). This is exactly the bug the new lint now blocks.
- **Live-demo build writes straight to the published `docs/`.** The durable
  follow-up to 0.15.5: `live-demo/build.sh` now emits directly into the
  repository-root `docs/` (the directory GitHub Pages serves) and the duplicate
  `live-demo/docs/` tree is gone. The two copies could no longer drift, so the
  live site can no longer go stale behind the build. `serve.go` serves the same
  unified `docs/` for local preview.

## [0.15.8] — 2026-06-06

### Added
- **wlate "Approve" button.** Marking a translation reviewed without editing it
  was only reachable through an unlabelled border strip (or `Alt+R`) — easy to
  miss, and Save does not change review state. A visible **✓ Approve** button now
  sits beside Save: it flips the current record's `revised` flag and advances to
  the next pending entry. Save stays persist-only.
- **wlate signs catalogs on save.** When the dev server is configured with a
  signing key (`sign_key` / `sign_key_password` in `server.conf`), each save
  re-signs the `<lang>.json` it just wrote, so a signed project's catalogs verify
  immediately — no separate build step to refresh the `.sig`. The signing and
  key-handling code moved out of `cmd/gen_i18n` into a new shared `wsign` package
  used by both the generator and the server. (Inflection catalogs stay unsigned,
  matching `gen_i18n`.)

### Changed
- **`gen_i18n` preserves translations across source edits.** A run now aligns
  the new source order against the committed deflang catalog: a string that only
  moved keeps its translation and `revised` flag (position-independent exact
  match), and an *edited* string is matched to its closest previous version
  (Levenshtein similarity, scoped between surrounding unchanged anchors) so its
  old translation is reused but flagged `revised=false` for re-review. Before,
  any edit — even a typo fix — reset the translation to empty. New strings start
  empty and removed ones are dropped, as before. Re-running on unchanged sources
  is a no-op (idempotent).

### Removed
- **Dead `i18n.db` artifact.** `gen_i18n` no longer writes the gob-encoded trie
  database (`loadDB`/`saveDB`): it was write-only — nothing ever read it back —
  and change detection now runs off the committed `i18n/*.json` catalogs. Any
  stale `i18n.db` on disk is harmless and ignored.

### Fixed
- **Live-demo localization.** The Tabs demo prose was hard-coded in English under
  a blanket `translate="no"`, so it never localized; it is now authored in the
  source language (pt-BR) with full en-US/es-AR catalogs, opting out only the
  inline code snippets. The i18n tab's "catalog by index" table had a stale
  hand-written source column (indices had drifted across versions); it is
  re-synced to the current catalog.

## [0.15.7] — 2026-06-04

### Documentation
- Cite in-web testing (`<w-test>` / `Testable()` / `<w-test-report>`) in the
  "Why WINGS?" table.

## [0.15.6] — 2026-06-04

### Added
- **In-web test harness (`<w-test>`).** A framework widget that wraps any prana
  widget and turns the live demo into a public, self-verifying test page. It
  spies on every event the wrapped subject fires (via the new `@all` channel),
  renders a live event log, and shows a ⏳/✅/❌ seal. With a `check="name"`
  attribute the seal is driven by a Go assertion registered via
  `wings.RegisterCheck` (`CheckFunc` over a `CheckCtx{Subject, Dom, Events}`),
  run on mount, after every captured event, and on a Re-run button; without
  `check=` the test is manual (human-toggled seal) for purely visual checks. The
  host carries `data-wtest-state` so a later headless runner can scrape results.
- **Catch-all event channels.** Two wildcard event bindings complement named
  `@handler` bindings: `@all` is an additive spy that fires on every event
  (including handled ones) and routes last, so assertions see the applied effect;
  `@else` fires only for events with no named handler. Their handler signature is
  `func(name string, params ...any)` — the event name is delivered typed as the
  first argument, since one handler serves many events (a plain `func(...any)` is
  still accepted, receiving the name prepended to the args). These make `<w-test>`
  able to observe any widget's full event stream.
- **Module self-tests + page report (`Testable()` + `<w-test-report>`).** A module
  can declare its own integration checks by implementing the optional `Testabler`
  interface (`Testable() map[string]wings.CheckFunc`); the runtime discovers them
  per live instance on mount. `<w-test-report>` collects the whole page's result
  via `wings.RunReport()` — every `<w-test>` card (including the human-judged
  visual ones, in whatever state they were left) plus every `Testable()` check —
  renders it as JSON (`{kind, label, state, detail}`), and fires a `report` event
  with that JSON. So a tester delivers one report of what passed and what failed
  with a single click. Transport/persistence is the app's job — WINGS only
  produces the report. Declare `Testable()` in a `wings_test`-tagged file so it
  compiles only into test builds, never production.
- **Test suites.** Unit tests plus a `js/wasm` harness (`run-wasm-tests.sh`) that
  runs the DOM-touching core under a minimal DOM shim, so the widget/runtime
  layer is testable without a browser.

### Fixed
- **`dictbuild` language matching.** BCP-47 case/format variants (e.g. `PT-BR`,
  `pt-br`) now resolve to the canonical key (`pt-BR`) after the raw-key match,
  while non-standard ISO 639-3 codes are preserved.

## [0.15.5] — 2026-06-02

### Fixed
- **Live-demo deployment.** The published site is served from the repository
  root `docs/`, but the build wrote to `live-demo/docs/`; the two had drifted, so
  the live site was stuck on a pre-i18n build. Synced the published `docs/` with
  the current build and dropped the stale `en-US.csv` catalog.

## [0.15.4] — 2026-06-02

### Added
- **Message reuse / composition (`=name` / `#name`).** Name a flex message with
  `=name` and render it elsewhere with `#name` — the last gap versus Fluent's
  message references. `#` is unified: `#42` is the literal rule index `gen_i18n`
  injects, `#name` is the index bound by a `=name`. A reuse site inherits the
  definition's control axes and overrides them per slot (`@gender`/`%count` win
  when present; declaring any `*engine` replaces the inherited engines), while the
  message content comes from the definition and resolves its variables in the
  context where it appears — strictly more than Fluent's static references. Names
  are global per catalog and resolved entirely at build time, so the runtime is
  unchanged and reuse works for both catalog and programmable messages. `==`
  escapes a literal `=`. The live demo's flex tab gains a reuse section.

## [0.15.3] — 2026-06-01

### Fixed
- Literal punctuation in a programmable flex source block (e.g. a `:`) no longer
  aborts the block's build-time rewrite. `ParseFlexBlock` now treats any
  non-control token as literal content (matching `TokenizeFlexContent`), so a
  mistyped sigil degrades to visible text instead of silently leaving the block
  unprocessed.

## [0.15.2] — 2026-06-01

### Added
- **Arbitrary contextual selection.** A `$var` in a flex block is now passed to the
  CustomFlex engine as a `FlexSelector` (while still being emitted, like `%count`),
  so an engine can branch on any key — platform, formality, tenant — and inflect in
  the same block. This is WINGS's analog of Fluent's arbitrary selectors. The live
  demo adds a `PlatformHelper` engine that selects from an embedded JSON table.

## [0.15.1] — 2026-06-01

### Documentation
- Added a "built-in vs custom" worked example to the Programmable Flex section.

## [0.15.0] — 2026-06-01

### Added
- **Programmable flex (CustomFlex).** Inflection is no longer limited to the
  built-in gender/count selectors and the dictionary path: an app can now supply
  its own inflection engine. New core contract `CustomFlex` / `Prioritized` /
  `FlexSelector`; new flex sigils in the `{{ … }}` block grammar — `*var` (a
  CustomFlex engine, elected by `Priority()`), `$var` (dynamic value emitted
  verbatim), and `~$var` (a dynamic value to be inflected). The build-time
  pipeline splits each block into locale-invariant **control** metadata and a
  per-locale **content** template, so translators reorder the sentence per
  language while the engine wiring stays fixed.
- **Catalog signature verification.** Optional, opt-in ed25519 signing of i18n
  catalogs. `gen_i18n -genkey` creates a keypair (private key encrypted with
  Argon2id + AES-256-GCM); `gen_i18n -sign-key` writes a `<lang>.json.sig`
  sidecar per catalog; the app calls `wi18n.SetCatalogPublicKey()` to require a
  valid signature on every catalog it loads. With no key configured the behaviour
  is unchanged (no `.sig` is fetched). Covers the main `<lang>.json` catalog.
- The live demo now dogfoods both features: a `RemoteFlexer` engine that fetches
  inflected forms from static JSON, and signed catalogs verified at runtime.

### Fixed
- **Subresource Integrity (SRI) injection in the build scripts.** Each `build.sh`
  (repo root, `live-demo/`, `helpers/wlate/`) now computes the `integrity` hash
  from the files it actually serves, and the injection is idempotent (re-running
  a build no longer duplicates `integrity`/`crossorigin` attributes). `wlate`
  gained SRI it never had.

## [0.14.0] – [0.14.3] — 2026-05 — "WINGS"

### Changed
- **Renamed `wprana` → WINGS** across the module path, package, repository, cache
  directory, log prefixes, and documentation. See
  [Migrating from `wprana`](README.md#migrating-from-wprana). (`v0.14.0`–`v0.14.2`)

### Added
- **Internationalization (i18n) suite.** Build-time text extraction + runtime
  catalog lookup; plural/gender **flexion** via `{{ … }}` blocks; a 21-language
  dictionary-backed auto-flexion pass (`gen_i18n -auto-flex`); optional
  LLM/LibreTranslate auto-translation (`-auto-translate`); runtime locale switch
  via `wi18n.SetLang()`; CSS `content` i18n through `data-i18n` + `attr()`.
- **Locale-aware formatting & measures.** `FmtPrinter` with a `Numerical`
  interface and `Currency` type; named formats; nine measure packages with
  `New(value, unit)` constructors and per-locale overrides.
- **Skins — theming with `--wings-*` tokens.** `RegisterSkin` / `ApplySkin` and a
  global design-token system; 18 composable skins decomposed across five
  orthogonal categories (Identity, Geometry/Spacing, Depth, Motion, Atmosphere);
  `<skin-switcher>` widget. (`v0.14.3`) **User-defined skin categories**: the high
  16 category bits (48–63) are reserved for application use via `UserCategory(n)`
  / `RegisterCategoryName`.
- **Widgets.** `w-tabs` / `w-tabbutton` / `w-tab` (panel / menu / detached modes),
  `w-navbar`, `w-dialog`, and `w-combobox` (`mode="single|multi"`).
- **wlate** — a browser-based translation editor GUI for the catalogs.
- Catalog/console logging routed through the `goose` logger, configurable from
  `wings.json`.

## [0.13.0] – [0.13.12] — 2026-04

### Added
- String conditionals: equality/inequality and prefix / suffix / contains tests.
- The interactive [live demo](https://luisfurquim.github.io/wings/).

## [0.9.0] – [0.12.2] — 2026-03–04

### Added
- `combobox` widget and the `Customizable` module interface (`v0.9.0`).
- URL hash-fragment routing support (`{{#}}` binding, `wings.GoTo()`) (`v0.12.0`).
- Console `error` / `warn` / `info` logging support (`v0.11.0`).
- Falsy boolean conditionals.

### Changed
- All source comments and runtime messages translated to English.

## [0.1.0] – [0.8.4] — 2026-03

### Added
- Helper subpackages: `AddEvent` / `RmEvent` / `Query`, `GetLocation` /
  `GetTopLocation`, `localStorage`, `postMessage` wrapper, and OPFS access.
- The trigger mechanism for child-to-parent communication (replacing the earlier
  buggy `syncUp`).

### Fixed
- Numerous early reactive-core synchronization, circular-propagation, and
  reference bugs (notably around `**` double-star iteration).

## [0.0.1] — 2026-03-13

- Initial release: reactive Web Components in pure Go, compiled to WebAssembly.

[0.15.3]: https://github.com/luisfurquim/wings/compare/v0.15.2...v0.15.3
[0.15.2]: https://github.com/luisfurquim/wings/compare/v0.15.1...v0.15.2
[0.15.1]: https://github.com/luisfurquim/wings/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/luisfurquim/wings/compare/v0.14.3...v0.15.0
