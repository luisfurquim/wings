---
name: wings-dev-pitfalls
description: Field notes for working ON the wings codebase itself — how to build, test and lint on both targets, where diagnostics go, and the traps already paid for (trigger dispatch, i18n re-bind, w-text document stylesheet, dialog containing block, tab slot height, watcher loops, go.work, linter false positives). Use at the start of any debugging, bug-fix, refactor or feature task inside this repository, and before declaring a wings change verified.
---

# wings — development pitfalls

This is the project-specific companion of the general skills `dbg-root-cause`,
`dbg-wasm-boundary`, `verify-in-browser`, `bug-class-sweep`,
`design-before-code` and `test-adversarial` (installed per user; apply them
if present). Those give the method; this gives the local facts. Security
rules live in the `sec-*` skills and API usage in
`plugins/wings-authoring/skills/wings-*` — not repeated here.

Every entry below cost at least one debugging session. Check the current
source before relying on a name: the code moves, and the user may have
edited files since you last read them.

## Build, test, lint — the commands that count

| Need | Command | Trap it avoids |
|---|---|---|
| Find a symbol and its uses | `grafia grep <name>` (see CLAUDE.md) | — |
| Compile-check packages | `GOOS=js GOARCH=wasm go build ./...` and `go build ./...` | One target sees half the tree |
| Build a binary (lib, example, live-demo, wlate) | `go run ./cmd/build <target>` or that directory's `build.sh` | A bare `go build` skips i18n template preprocessing and the dictionary build; it compiles, and ships artefacts out of sync |
| Native tests | `go test ./...` | Covers only portable packages (`expr`, `codec`, `epubhtml`, `internal/jsguard`, `cmd/*`, …) |
| js/wasm tests | `./run-wasm-tests.sh ./...` (`[-v] [-run X] [pkg]`; no argument = root package only) | Core files are `//go:build js && wasm`; native `go test` silently skips them. The package `init()` touches `document`/`location`, hence the DOM shim in `testsupport/` |
| Lint | `golangci-lint run ./...` **and** `GOOS=js GOARCH=wasm golangci-lint run ./...`; same pair with `fmt --diff` | `unused` reports a function as dead when its only caller is in a `js`-tagged file. Cross both runs before deleting anything |
| Real browser | probe via the `verify-in-browser` skill against the served live-demo | The Node shim has no selection, caret, focus, layout or cascade |

`_work/` is scratch and may contain deliberately invalid Go; Go tooling
skips it (underscore prefix), `golangci-lint fmt` needs the exclusion that
is already configured.

A claim of "tested" for runtime or widget code needs the wasm run; for
anything touching input, focus, selection or layout it needs the browser,
or an explicit statement that the browser check is left to the user (who
does manual QA and does not want it duplicated by unsolicited broad
headless sweeps — a probe aimed at the bug in hand is fine).

## Diagnostics

- Logging is leveled (`G.Logf(level, …)`). `wtext` sets level 1 in `init()`
  precisely because recovered panics logged at level 1 were once invisible
  at level 0. If you expect a line and see none, check the level before
  concluding the code did not run. Raise to 3 temporarily when hunting.
- `buildTrigger` logs an unresolved handler at level 3 only — at the default
  level an unhandled trigger is completely silent.
- Guarded JS calls go through `internal/jsguard` (`Do`, `Value`), which
  returns a `*PanicError` carrying the recovered value and the stack.
  **Always log it.** The recovered value (a `DOMException` message) is the
  line that solves the bug.
- Temporary diagnostics: prefix with `DIAG` so they are easy to find and
  remove before committing.

## Runtime core

- **`jsguard.Do`/`Value` (and any `recover`) do NOT catch an exception
  from a property getter or setter** — `js.Value.Get`/`Set` have no
  try/catch in `wasm_exec.js`, the program simply ends. Use
  `jsguard.Get`/`Set` for `localStorage`, `sessionStorage`, `cookie`,
  `serviceWorker`, another window's `location`, and any setter that
  Trusted Types guards. A `guard(..., func(){ x = obj.Get(p) })` looks safe
  and is not: `w-text`'s decision store had exactly that, with a comment
  saying it was.
- **Triggers resolve by walking up prana ancestors** until one declares the
  named handler (`buildTrigger` in `prana.go`). Consequences: container
  widgets need no pass-through handlers; and an element moved out of its
  ancestor chain (e.g. a dialog re-parented to `document.body`) can no
  longer reach the original handler by `@event` — bind directly with
  `dom.AddEvent` on the node inside the dialog's shadow root instead.
- **"Click does nothing, no error"** → first suspect an unresolved trigger
  (see log level above), not the handler body.
- **`main` is parked on `<-make(chan struct{})` with a perpetual ticker**,
  not `select {}`, which tripped the runtime's deadlock detector in apps
  with no goroutine of their own.
- **Never block inside a handler called from JS.** `wi18n.SetLang` does its
  work in a goroutine and reports through a `done` callback for exactly
  this reason; follow that shape for any API that waits on a fetch.
- **i18n indices live on the live nodes**: `translateTextNodes` stashes the
  source index as `_wi18nSrc` / `_wi18nAttr_<name>` expandos, and
  `copyTranslateStash` re-applies them after `cloneNode` (expandos are not
  cloned). Anything that clones or re-creates translated nodes must preserve
  the stash or the node stops following `SetLang`.
- **Retranslation is two passes**: a lockstep walk over DOM × `DOMRefNode`
  for nodes with `{{…}}` bindings, then `applyStashSweep` for text nodes
  that are 100% i18n and therefore have no ref node. A fix made in one pass
  usually needs a look at the other.
- Known unimplemented case: a translation that gains or loses placeholders
  between locales; refs are not created or destroyed dynamically.
- **Attributes that carry JSON must be byte-stable** — build from a struct
  through `encoding/json`, never from ranging over a map. Otherwise the
  change detection fires on every refresh (it re-filtered an open
  `w-combobox` dropdown).
- **Test the programmatic creation path** (`createElement` + property +
  append) as well as the template path: an empty binding from the data map
  (`""` is a string) once shadowed the host property.

## Widgets, CSS, shadow DOM

- **There is no `<style>` in a shadow root any more** (where the browser
  constructs sheets): a component's CSS is ONE `CSSStyleSheet` per
  definition, shared by all instances via `adoptedStyleSheets`
  (`modDef.sheet`, `internal/cssheet`); skins sit in
  `document.adoptedStyleSheets`; `w-text`'s rules in its own sheet after the
  component's. Code that queried `shadowRoot.querySelector("style")` finds
  nothing. The Node shim has no constructable sheets, so the wasm tests run
  the `<style>` fallback — the sheet path is proven by the live demo, which
  runs under a strict CSP (`<meta>` in `docs/index.html`).
- **`style="…"` in a template is refused by a strict CSP at parse time.**
  Use a class, or `&style="…{{x}}…"`: the `&` form is not an attribute
  named style when parsed, and the binding writes it through the CSSOM.

- **`w-dialog` under an ancestor with `filter`/`backdrop-filter`/
  `transform`/`contain`** (skins add `backdrop-filter`, and `blur(0)` still
  counts) is positioned against that ancestor, not the viewport — it
  rendered off-screen inside `w-tab`. A dialog that must be modal over the
  page is mounted on `document.body`.
- **`w-dialog` is NOT top layer** (`position: fixed` + `z-index: 1000`), so
  anything in the top layer covers it. The maximized `w-text` is a top-layer
  popover; its dialogs go through `toolbar.dialogMount()` (inside the host
  while maximized) and the settings dialog through `anchorDialog` — anchored
  mode adds the page scroll to its coordinates, which is wrong inside a
  fixed host. A new dialog in `widget/text` must use both, never
  `body.appendChild` directly. Escape/backdrop close a dialog by CLICKING
  its `#dlg-cancel`, so direct listeners on that button keep working.
- **`w-tab` detached mode + slotted `display: grid` content**: flex height
  does not propagate through the slot in Chrome. The consumer sets an
  explicit height (`calc(100vh - Npx)`) on its grid. This is a deliberate
  workaround that replaced several failed "proper" attempts — do not undo it
  without a real-browser test, and ask before replacing any workaround the
  user put in place.
- **Use the project's own i18n for CSS text**: `data-i18n` +
  `content: attr(data-i18n)`, never literal text in `content:`. Grep before
  closing work. Label/helper/error texts of widgets are translatable by
  contract.
- **Catalog tables shown in the live-demo i18n tab hard-code index + source
  text**; inserting or deleting a demo string shifts them — re-sync.
- New widgets follow the family: same attribute, slot, event and token
  conventions as the existing ones; dogfood wings widgets inside wings.
- Skin tokens are semantic (`--wings-*` by functional role); a literal
  color in a widget stops answering to skins.

## w-text and the document stylesheet

The model: the document's stylesheet is **preserved, not interpreted**.
`epubhtml.ParseSheet` understands structure only; each selector is checked
(`SafeSelector`), kept verbatim, scoped (`ScopeSelector`) and injected in the
shadow root; the browser does matching, specificity, order and `!important`.
Do not propose a private cascade or selector engine.

- `ScopeSelector` splits on top-level commas rather than wrapping in
  `:is()`, because `:is()` rejects pseudo-elements (`p::first-line`).
- `\` is forbidden in declarations but legitimate in selectors
  (`[epub\:type="chapter"]`): two different ban lists.
- `matches`/`querySelector` with a book's selector throws → always under
  `jsguard`.
- **The policy walker (`wtext/filter.go`) drops unregistered classes and all
  `id`s.** A rule can be loaded and injected and still match nothing because
  the class was stripped from the element. Classes referenced by document
  rules are kept via `epubhtml.SelectorClasses` → `Editor.docClasses`.
  `#id` rules never match — known limitation.
- **A named style has two rules, in the editor AND in the saved document**
  (`wtext/sheetform.go`): `span.X` + `p.X, h1.X, …`, with the named styles
  listed in the reserved property `wtext.styles` (`2:` + names). A document
  without the property is legacy (plain `.X` = named style); with it, a
  plain `.X` is a DOCUMENT rule with browser semantics — that is how a
  foreign book's `<p class="title">` keeps its font, and why `wtextepub`
  adds an empty list to books that have none. Never emit `.X { all }` for a
  named style again: outside the editor it styles the whole paragraph and
  compounds `em` sizes on the span.
- **Class survival is ONE question: `Editor.classStays`** (registered, or a
  document rule's hook). Three sites decide it — the policy walker
  (`filter.go`), the canonicalizer (`canon.go`, whole tree, after every
  native edit) and the block re-tagger (`mutate.go`). The bug of stripping
  hooks was fixed in the first and survived in the other two for months;
  `classDefined` is only for "can the user pick this style", and
  `TestClassSurvivalAsksClassStays` lists who may call it.
- **A class can be a hook, not formatting.** `CreateStyle` must not remove a
  class that a document rule depends on, even if it is also a registered
  style: check `EditorCore.IsDocumentClass`. "Is registered" is not the
  property that matters.
- **Effective style = sum of matching rules, not `getComputedStyle`.**
  `StyleLayersAt` walks from the node to the root collecting declarations of
  rules that match plus registered classes; `MergeCSS` merges them honouring
  `!important` (and keeps the marker). Computed style would bake inherited
  and initial values into a style and kill skin response.
- **Round-trip criterion is not equality.** Filtering is permanent policy.
  The tests are: every divergence is announced by the filter's report, and
  export is a fixed point from the second pass on.
- Chromium specifics in the editor: selection is read/written through
  `shadowRoot.getSelection()`; the caret is refused in collapsible
  whitespace (insert NBSP); `MutationObserver` records must be consumed from
  the callback argument.
- **An app font (`appfont.go`) is the fourth door and outranks the
  others.** `FromApp` fonts serve every document, win over store copies AND
  document fonts (both refused with `ErrFontHeldByApp`, checked in
  `registerWebFont`, `registerDocumentFont` and `heldFontErr`, the store
  door's last check before faces reach the page). Their faces live in the
  browser under the `appFontOwner` key, which no editor equals, so a
  content load never releases them; a document font they push out has its
  faces released under ITS owner before the app's are activated.
  `DisplayOnly` (the default of `AppFontOptions`) keeps them out of
  `wtextepub.usedWebFonts`. Vetting is `checkFontFaces`, shared with the
  document door, with the store size bound.
- **Fonts have three doors, and one of them owns its font.** Store URL
  (`AddFont`), store by family name (`AddDocumentFont`) and the document's
  own bytes (`AddDocumentFontData`, `wtext/docfont.go`). A font from bytes
  has `FromDocument` set and NO `StoreURL`: it is dropped by
  `dropDocumentFonts` on `SetContent`/`Detach`, skipped by anything that
  travels by reference (style library, `wtfont.*`), and re-embedded by the
  export unchanged. It WINS over a store copy of the same family (user
  decision: the book carrying the bytes is a choice, e.g. offline use); the
  installed store copy is kept in `displaced` and restored on drop, and
  `AddFont` re-checks `documentHoldsFont` right before adding faces, because
  the face added LAST wins the browser's matching. Do not give it a URL, persist its bytes in `Content()`
  (rebuilt per keystroke), or send them to a server in clear — the user
  ruled that out for licensing reasons. The ONE way out is `SetFontSync`
  (`wtext/fontsync.go`): opt-in by the app, encrypted per user by wings
  itself (XChaCha20-Poly1305 in Go; the user rejects WebCrypto, and Go's
  AES in wasm is table-based), opaque HMAC ids. Keep it the only path.
- **The font store in OPFS shares the origin's quota with the app**, hence
  its own cap and a replaceable pruner (`wtext/docfontstore.go`). The
  pruner is app code: `planDocFontPrune` calls it under `jsguard` with a
  copy and accepts only checksums that exist. Last use lives in
  `index.json` because reading a file does not change its mtime. Store
  goroutines are serialized by a channel gate (they wait on promises while
  holding it — never take it from a JS-invoked callback).
- **Document-font installs are asynchronous**: the faces are loaded first
  and added to `document.fonts` only by `activate`, after the registry
  accepted the font; a load counter per editor makes an install that
  finishes after its document was replaced step aside.
- **A probe that mutates the editor's DOM changes the document under
  test.** Appending a helper `<span>` inside a paragraph to measure it made
  the next export lose the paragraph's classes and the document's rules.
  Measure on a canvas, or read computed style, without touching the tree.
- A title that "worked" in QA did so by accident (its class also existed as
  a simple rule). When one sample works and its neighbour does not, find out
  why the working one works.

## Build system, watcher, modules

- **The dev watcher decides by content hash, not by path or time window.**
  The build rewrites watched files (catalogs, `*.inflections.json`,
  `*.i18n.html`), so path-based ignore either loops or loses legitimate
  edits. Hash is recorded at event time; `snapshotOutputs` after a build
  covers **outputs only** — hashing sources there swallows an edit made
  during the build. Events arriving mid-build are queued and re-evaluated.
  Precondition: generators are deterministic.
- **`go.work` is local-only and must never be published** in the module zip
  (it broke `go build ./cmd/gen_i18n` from the module cache). Submodules use
  `go.work` plus a `require` of a published wings; do not add local
  `replace` directives. `buildGenI18n` runs with `GOWORK=off`.
- `gen_i18n` is compiled from the wings version the **app's** `go.mod` pins,
  because it must match the `wi18n`/`wsign` runtime.
- Adding a method to an exported interface (`EditorCore`, …) is a **minor**
  release, not a patch, even if plugins only receive it.
- A freshly pushed tag may not be on the module proxy for a few seconds;
  a `go install …@tag` failure right after tagging is that, not a broken
  release.

## Process rules that are easy to forget mid-task

These are the user's standing rules for this repository:

- The agreed plan is what is authorized. If the approach has to change,
  stop and discuss; an unanswered question is not consent.
- Explain from fundamentals, defining a term or file before using it.
- Public input validation returns `error`; it does not panic.
- Every feature updates README, CHANGELOG, the authoring-kit skills and
  `AGENTS.md`, not only the code.
- Commit messages: short, in English, shown for approval **before**
  committing. Commit and stop — pushing and tagging are done by the user.
- Never tag a commit whose CHANGELOG still says `Unreleased`.
- At the end of a task with many edits: `grafia update <edited files>` once.
