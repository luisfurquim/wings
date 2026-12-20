<p align="center">
  <img src="https://raw.githubusercontent.com/luisfurquim/wings/main/assets/logo.png" alt="WINGS logo" width="200">
</p>

<h1 align="center">WINGS</h1>

<p align="center"><strong>Web IN Go Sphere</strong></p>

[![Go Reference](https://pkg.go.dev/badge/github.com/luisfurquim/wings.svg)](https://pkg.go.dev/github.com/luisfurquim/wings)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL%202.0-brightgreen.svg)](https://opensource.org/licenses/MPL-2.0)
[![CI](https://github.com/luisfurquim/wings/actions/workflows/ci.yml/badge.svg)](https://github.com/luisfurquim/wings/actions/workflows/ci.yml)
[![AGENTS.md](https://img.shields.io/badge/AGENTS.md-ready-2088FF)](AGENTS.md)
[![Claude Code plugin](https://img.shields.io/badge/Claude%20Code-wings--authoring-8A2BE2)](#ai-assisted-development)

> **[Live Demo](https://luisfurquim.github.io/wings/)** — try it in your browser, no install needed.
> Or run locally: clone the repo, `cd live-demo && bash build.sh && go run serve.go`
>
> or jump to the [Quick Start](#quick-start) / [Full Example](#full-example)

**Build reactive Web Components in pure Go — no JavaScript framework required.**

WINGS compiles to WebAssembly and gives you custom HTML elements with
automatic data binding, conditional rendering, array iteration, two-way
form binding, hash-based routing, and parent-child communication — all
authored in Go and running natively in the browser.

### Why WINGS?

| | |
|---|---|
| **Pure Go** | Write components, state, and logic entirely in Go. Templates stay in plain HTML. |
| **Reactive** | Change a value with `Set()` and the DOM updates automatically — no virtual DOM diffing overhead. |
| **Lightweight** | Direct DOM manipulation via targeted refs. No framework runtime to download beyond your WASM binary. |
| **Encapsulated** | Each component lives inside a Shadow DOM with scoped CSS — no style leaks, no naming collisions. |
| **Strict CSP ready** | Runs under `script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; require-trusted-types-for 'script'`: no inline scripts, no inline styles, no HTML strings outside one Trusted Types policy (`wings`). The [live demo](https://luisfurquim.github.io/wings/) is served that way — see [Content Security Policy](#content-security-policy). |
| **Two-Way Binding** | The `&` prefix syncs `<input>`, `<select>`, `<textarea>`, and custom elements with your Go data map in both directions — with optional [typed parsing and validation](#typed-two-way-binding-fieldcodec--validator) in pure Go. |
| **Hash Routing** | Built-in `{{#}}` binding and `wings.GoTo()` for SPA navigation without a router library. |
| **Composable** | Nest components freely. Parent-to-child data flows via attributes; child-to-parent events flow via `@` triggers. |
| **Standard Web** | Uses native Custom Elements v1 and Shadow DOM — works alongside any existing page or framework. |
| **Internationalized** | Build-time text extraction + runtime catalog lookup, with plural/gender flexion and locale-aware number/date/measure formatting. |
| **Themeable** | Global `--wings-*` design tokens; compose multiple runtime [skins](#skins--theming-with---wings--tokens) (colours, geometry, depth, motion, atmosphere, material form). |
| **Testable in-web** | Wrap any widget in [`<w-test>`](#wingswidgettest--in-web-test-harness-w-test) to spy its events and seal a pass/fail; modules declare self-tests via `Testable()`, and [`<w-test-report>`](#wingswidgettestreport--module-self-tests-testable--w-test-report) collects the whole page (auto + visual) into one JSON report. |
| **Zero-toolchain dev** | A Docker [dev container](#dev-container-rebuild-on-save) recompiles your `wings.wasm` and serves it on every save — iterate with no Go toolchain on the host, or run the same loop natively. |

---

## What's New

Release highlights — full history in [CHANGELOG.md](CHANGELOG.md).

### v0.32.0

- **Strict CSP ready.** wings runs under `script-src 'self'
  'wasm-unsafe-eval'; style-src 'self'; require-trusted-types-for 'script';
  trusted-types wings`: component CSS and skins are constructed stylesheets,
  inline styles go through the CSSOM, HTML strings through one Trusted Types
  policy, and the bootstrap is a file, `wings_boot.js`, that can check the
  binary's integrity. The live demo is served under that policy. An app's
  `index.html` should load `wings_boot.js` instead of its inline bootstrap.
- **A document's fonts can follow the user.** `wtext.SetFontSync` sends the
  fonts a book brought to the app's server, encrypted per user in Go
  (XChaCha20-Poly1305), and fetches them back on another machine. Off
  unless the app turns it on.
- **A property getter that throws no longer ends the program** —
  `localstorage` in a sandboxed frame, `location.GetTop` across origins.

### v0.31.0

- **`w-text` gives the writer room.** The `maximizable` attribute adds a
  button that lets the editor fill the browser tab (Escape restores), and
  the editing area now scrolls past `70vh` instead of stretching the page —
  `--wings-text-height` fixes its height.
- **A tall `w-dialog` no longer traps the user**: it stays within the
  screen with its content scrolling, and Escape or a click outside press
  Cancel.

### v0.30.0

- **A book of several documents.** `wtextepub.BuildBook` packages chapters,
  title page and appendix as one EPUB, with a cover, contributors and a
  table of contents; each distinct stylesheet is written once and shared.
  `Build` is now `BuildBook` with one document.
- **Fonts the app supplies.** `wtext.AddAppFontData` installs an app's own
  faces for every document, ahead of store and document copies; whether an
  export may embed them is the app's choice (display only by default).
- **Requires Go 1.26** — dependency updates that close the vulnerabilities
  govulncheck reported.

### v0.29.0

- **An imported book keeps the fonts it carries.** A face that exists in no
  libre catalog used to be lost on import; the book's own font files are
  now installed as fonts that belong to that document — gone when another
  is loaded, embedded back unchanged on export, kept across reloads in the
  browser's private storage, never sent to a server.
- **A saved document looks the same outside the editor.** Styles are saved
  the way the editor renders them, and a foreign book's `.title` on a
  paragraph keeps its CSS meaning. `Content()`'s output changes form —
  see the CHANGELOG's compatibility notes.
- **Editing an imported book no longer strips its formatting** — the first
  keystroke used to remove the classes its own rules depend on.

### v0.28.0

- **A style created from a selection carries the document's own
  formatting.** With a book's stylesheet now preserved, most of an
  imported document's look comes from rules that were never registered
  classes, so pressing ✎ over a drop cap produced a style missing the
  very face that prompted it. `EditorCore.StyleLayersAt` reports what
  actually styles a point, and the merge honours `!important`.

### v0.27.0

- **A CSS inspector for `w-text`** — the new `inspect` attribute adds a
  toolbar toggle; hovering the text then lists the selectors in effect at
  that point. It is the companion to carrying a book's own stylesheet:
  most of an imported document's formatting comes from rules nobody can
  apply or remove, and this is how they become findable. It found two
  bugs on its first outing, both fixed here.

### v0.26.0

- **An imported book keeps its stylesheet.** A rule whose selector is not
  a plain class — `p.haikai`, `.chtitle *`, which is how a stylesheet is
  ordinarily written — used to be dropped for having nowhere to be
  stored; measured on a real book, 4 of its 60 rules survived. Such rules
  are now carried with their selectors verbatim and handed to the browser,
  which is what understands matching, specificity and `!important`; the
  shadow root every component renders in is what makes that safe. The
  property allowlist grew into the same job: it had been drawn for what
  this editor writes, not for what a book may say, and a drop cap was
  losing its `float`.

---

## Table of Contents

- [What's New](#whats-new)
- [Migrating from `wprana`](#migrating-from-wprana)
- [Quick Start](#quick-start)
- [Dev Container (rebuild-on-save)](#dev-container-rebuild-on-save)
- [AI-Assisted Development](#ai-assisted-development)
- [Project Setup](#project-setup)
- [Creating a Module](#creating-a-module)
- [Template Syntax](#template-syntax)
  - [Expression Binding](#expression-binding)
  - [Hash Fragment Binding](#hash-fragment-binding)
  - [Conditional Rendering](#conditional-rendering)
    - [Boolean (truthiness)](#boolean-truthiness)
    - [Negated Boolean](#negated-boolean-var)
    - [Equality](#equality-varvalue)
    - [Inequality](#inequality-varvalue)
    - [Prefix](#prefix-varvalue)
    - [Suffix](#suffix-varvalue)
    - [Contains](#contains-varvalue)
  - [Array Iteration](#array-iteration)
  - [Two-Way Binding](#two-way-binding)
    - [Typed Two-Way Binding (FieldCodec / Validator)](#typed-two-way-binding-fieldcodec--validator)
  - [Events (Child to Parent)](#events-child-to-parent)
- [Reactive Data API](#reactive-data-api)
  - [Navigation — Hash Fragment](#navigation--hash-fragment)
- [How DOM Updates Work](#how-dom-updates-work)
- [Helper Packages](#helper-packages)
  - [wings/dom — Events and Queries](#wingsdom--events-and-queries)
  - [wings/timer — Timers](#wingstimer--timers)
  - [wings/location — Browser Location](#wingslocation--browser-location)
  - [wings.KeyStorage — Storage Interface](#wingskeystorage--storage-interface)
  - [wings/localstorage — LocalStorage](#wingslocalstorage--localstorage)
  - [wings/opfs — Origin Private File System](#wingsopfs--origin-private-file-system)
  - [JavaScript Interop (core)](#javascript-interop-core)
- [Customizable Widgets](#customizable-widgets)
  - [Customizable Interface](#customizable-interface)
  - [wings.Update — Dynamic CSS](#wingsupdate--dynamic-css)
- [Skins — Theming with --wings-* Tokens](#skins--theming-with---wings--tokens)
  - [Multi-skin composition](#multi-skin-composition)
  - [Built-in skins (23) and bundles](#built-in-skins-23-and-bundles)
  - [Material skins — widget surface form](#material-skins--widget-surface-form)
  - [Registering your own skin](#registering-your-own-skin)
  - [Private categories (your own design dimensions)](#private-categories-your-own-design-dimensions)
  - [Skin API](#skin-api)
- [Built-in Widgets](#built-in-widgets)
  - [wings/widget/button — Button](#wingswidgetbutton--button-w-button)
  - [wings/widget/input — Text Field](#wingswidgetinput--text-field-w-input)
  - [wings/widget/text — Rich-Text Editor](#wingswidgettext--rich-text-editor-w-text)
  - [wings/widget/combobox — Multi-select Combobox](#wingswidgetcombobox--multi-select-combobox)
  - [wings/widget/tabs — Tabbed Container](#wingswidgettabs--tabbed-container-w-tabs--w-tabbutton--w-tab)
  - [wings/widget/navbar — Record Navigation Toolbar](#wingswidgetnavbar--record-navigation-toolbar-w-navbar)
  - [wings/widget/dialog — Dialog](#wingswidgetdialog--dialog-w-dialog)
  - [wings/widget/skinswitcher — Skin Picker](#wingswidgetskinswitcher--skin-picker-skin-switcher)
- [Internationalization (i18n)](#internationalization-i18n)
  - [Pipeline Overview](#pipeline-overview)
  - [wings/wi18n — Runtime Lookup](#wingswi18n--runtime-lookup)
  - [Runtime Locale Switching (SetLang)](#runtime-locale-switching-setlang)
  - [cmd/gen_i18n — Build-time Extractor](#cmdgen_i18n--build-time-extractor)
    - [Opting out (translate=no)](#opting-out-translateno)
  - [Flexion — Plurals & Gender (SynPrinter)](#flexion--plurals--gender-synprinter)
  - [Programmable Flex — Custom Inflection Engines (CustomFlex)](#programmable-flex--custom-inflection-engines-customflex)
  - [Locale-Aware Formatting (FmtPrinter)](#locale-aware-formatting-fmtprinter)
  - [Physical Measure Packages](#physical-measure-packages)
  - [cmd/dictbuild & cmd/dictlookup — Flexion Dictionaries](#cmddictbuild--cmddictlookup--flexion-dictionaries)
  - [helpers/wlate — Translation Editor GUI](#helperswlate--translation-editor-gui)
    - [server.conf — mini-server configuration](#serverconf--mini-server-configuration)
- [Component Lifecycle](#component-lifecycle)
- [Parent-Child Communication](#parent-child-communication)
- [Syntax Quick-Reference](#syntax-quick-reference)
- [Important Notes](#important-notes)
- [Full Example](#full-example)
- [License](#license)

---

## Migrating from `wprana`

WINGS was previously published as **`wprana`**. The import path is now
`github.com/luisfurquim/wings` and the package identifier is `wings`.

**New code** imports it directly:

```go
import "github.com/luisfurquim/wings"

// wings.Register(...), wings.Main(), wings.GoTo(...), etc.
```

**Already have code that calls `wprana.Foo(...)`?** You don't have to touch every
call site. Point your module at the new path and alias the import back to
`wprana`:

```bash
go get github.com/luisfurquim/wings
```

```go
import wprana "github.com/luisfurquim/wings"

// every existing wprana.Foo(...) call keeps compiling unchanged
```

Only the `import` line changes — the rest of your code stays as-is. You can
migrate to the `wings.` name gradually, or not at all.

---

## Quick Start

WASM binaries cannot be loaded from `file://` URLs. The snippet below
builds a hello-world component, copies the required runtime files, and
starts a tiny Go server so you can open the page in a browser.

> **Windows users:** the tutorial snippets below assume a POSIX shell — run
> them under **WSL** (recommended — official Microsoft path, ships with
> Windows 10/11) or **Git Bash** (bundled with Git for Windows). Native
> `cmd.exe` / PowerShell will not execute them directly.
>
> The project's *own* build, however, is pure Go and cross-platform: run
> `go run ./cmd/build <target>` (targets: `lib`, `example`, `live-demo`,
> `wlate`, `all`, `vulncheck`) — no `sed`, `openssl`, or `python3` needed. The
> `build.sh` files in each directory are thin wrappers around it, kept for habit.
>
> `vulncheck` runs [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
> over every module in the repo, twice each: a native call-graph pass and a
> `GOOS=js` package-level pass (js-only packages are invisible to the native pass).
> It needs network access for the vulnerability DB, so it is not part of
> `all` — run it before each release; any finding fails it.

```bash
# 1. Create the project
mkdir hello-wings && cd hello-wings
go mod init hello-wings
go get github.com/luisfurquim/wings

# 2. Copy the JS helpers from the wings module
WPRANA=$(go list -m -f '{{.Dir}}' github.com/luisfurquim/wings)
mkdir -p static
cp "$WPRANA/prana_helper.js" "$WPRANA/wings_boot.js" static/
# Go 1.24+: lib/wasm/   Go ≤1.23: misc/wasm/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" static/ 2>/dev/null || \
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" static/
```

Create `static/index.html`:

```html
<!DOCTYPE html>
<html>
<head>
   <script src="prana_helper.js"></script>
   <script src="wasm_exec.js"></script>
   <script src="wings_boot.js" data-wasm="wings.wasm"></script>
</head>
<body>
   <hello-world></hello-world>
</body>
</html>
```

Create `mod/hello/hello.go`:

```go
//go:build js && wasm

package hello

import (
    _ "embed"
    "github.com/luisfurquim/wings"
)

//go:embed hello.html
var htmlContent string

type Hello struct{}

func init() {
    wings.Register("hello-world", htmlContent, "",
        func() wings.PranaMod { return &Hello{} })
}

func (h *Hello) InitData() map[string]any {
    return map[string]any{"greeting": "Hello from Go + WASM!"}
}

func (h *Hello) Render(_ *wings.PranaObj) {}
```

Create `mod/hello/hello.html`:

```html
<h1>{{greeting}}</h1>
```

Create `main.go`:

```go
//go:build js && wasm

package main

import (
    "github.com/luisfurquim/wings"
    _ "hello-wings/mod/hello"
)

func main() { wings.Main() }
```

Build and serve:

```bash
# 3. Build the WASM binary
GOOS=js GOARCH=wasm go build -o static/wings.wasm .

# 4. Start a minimal dev server (paste into serve.go, then run it)
cat > serve.go.tmp <<'GOFILE'
//go:build ignore

package main

import (
    "fmt"
    "net/http"
)

func main() {
    fs := http.FileServer(http.Dir("static"))
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path[len(r.URL.Path)-5:] == ".wasm" {
            w.Header().Set("Content-Type", "application/wasm")
        }
        fs.ServeHTTP(w, r)
    })
    fmt.Println("Listening on http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
GOFILE
go run serve.go.tmp
```

Open **http://localhost:8080** and you should see "Hello from Go + WASM!".

## Dev Container (rebuild-on-save)

For an iterative loop without rebuilding by hand — or without a Go toolchain on
your machine at all — WINGS ships a Docker dev environment under
[`dev/docker/`](dev/docker/). Copy three files into your app's root
(`Dockerfile`, `docker-compose.yml`, and `.env.example` → `.env`), then:

```bash
docker compose up
```

Your source stays on the host (bind-mounted), and on every save the container
re-lints, recompiles `wings.wasm`, and serves it on
**http://localhost:8080** — reload the browser to see the change. The module
cache persists across runs.

Under the hood this is the build orchestrator's **`dev`** mode, which also runs
natively (Go installed, no Docker):

```bash
# from your app's root
go run github.com/luisfurquim/wings/cmd/build@latest dev
```

It is configured entirely through `WINGS_*` environment variables:

| Variable             | Default              | Purpose                                                            |
| -------------------- | -------------------- | ------------------------------------------------------------------ |
| `WINGS_PORT`         | `8080`               | Dev server port.                                                   |
| `WINGS_WEBROOT`      | `.`                  | Dir with `index.html`; `wings.wasm` + JS helpers are written here. |
| `WINGS_MAIN`         | `.`                  | Main package compiled to wasm (relative to the app root).          |
| `WINGS_HTTPD`        | *(empty)*            | Custom server command; empty uses the built-in static server.      |
| `WINGS_DEFLANG`      | *(empty)*            | If set (e.g. `pt-BR`), runs `gen_i18n` each build.                 |
| `WINGS_GENI18N_ARGS` | *(empty)*            | Extra `gen_i18n` flags.                                            |
| `WINGS_BUILD_TAGS`   | *(empty)*            | Extra `-tags` for `go build`.                                      |
| `WINGS_WATCH_EXT`    | `go,html,css,json`   | File extensions that trigger a rebuild.                            |
| `WINGS_WATCH_MODE`   | `auto`               | `auto` rebuilds on every save; `on-demand` only logs changes and rebuilds when you `touch REBUILD` at the app root. |
| `WINGS_DEBOUNCE_MS`  | `200`                | Coalesce window (ms) for bursts of saves.                          |

If your app needs a real backend instead of the built-in static server, set
`WINGS_HTTPD` to the command that starts it (e.g. `WINGS_HTTPD=go run ./server`);
build-and-watch keep running alongside it.

When `WINGS_DEFLANG` is set, the loop also runs `gen_i18n` on each build (and
publishes the signed catalogs into the webroot), and two optional passes can be
enabled: `WINGS_AUTO_FLEX` (fill inflections from baked Unitex dictionaries —
list locales in `WINGS_DICT_LANGS`) and `WINGS_AUTO_TRANSLATE` (machine/LLM
pre-fill, configured via `WINGS_TR_*`).

To see the loop drive a real i18n-enabled app, run the bundled **live-demo** in
the container with only `.env` flags (copy its `live-demo/` and `docs/` folders,
no code changes). See [`dev/docker/README.md`](dev/docker/README.md) for that
recipe and the full variable reference.

## AI-Assisted Development

If you build WINGS apps with an AI coding assistant, this repo ships a context
kit so the assistant writes correct WINGS code instead of guessing from a long
README — including the most common mistake (camelCase binding names silently
becoming no-ops; WINGS lowercases attribute names, so use snake_case).

- **Any assistant** (Codex, Cursor, Copilot, Gemini CLI, Windsurf, Aider, …):
  the repo-root [`AGENTS.md`](AGENTS.md) is read automatically by tools that
  support the open `AGENTS.md` standard. It carries the mental model, the
  must-know gotchas, and the template-syntax quick reference.
- **Tools with their own rules format**: thin wrappers re-point Cursor
  (`.cursor/rules/`), Kiro (`.kiro/steering/`), and GitHub Copilot
  (`.github/copilot-instructions.md`) back to `AGENTS.md`, so each picks it up
  through its native always-on mechanism — no content is duplicated.
- **Claude Code**: install the `wings-authoring` plugin for deeper,
  task-triggered skills. The wings repository is itself the marketplace — no
  public store:
  ```
  /plugin marketplace add luisfurquim/wings
  /plugin install wings-authoring@wings
  ```

The plugin ships skills for components, i18n, skins, built-in widgets, and the
build (`wings-component`, `wings-i18n`, `wings-skins`, `wings-widgets`,
`wings-build`), plus app-flavored security skills that re-aim WINGS's own
hardening practices at the app you write (`sec-wasm-go`, `sec-hostile-input`,
`sec-fail-operational`, `sec-supply-chain`, `sec-minimal-trusted-code`,
`sec-fuzzing`).

## Project Setup

A WINGS project has the following structure:

```
myapp/
├── go.mod
├── main.go                 # WASM entry point
├── mod/
│   └── mywidget/
│       ├── mywidget.go     # Module logic (implements PranaMod)
│       ├── mywidget.html   # Template with binding syntax
│       └── mywidget.css    # Component styles
└── static/
    ├── index.html          # HTML page
    ├── prana_helper.js     # wings JS bridge (from wings package)
    └── wasm_exec.js        # Go WASM runtime
```

### HTML Page

The load order is critical. `prana_helper.js` **must** come before `wasm_exec.js`,
and both must come before the WASM binary:

```html
<!DOCTYPE html>
<html>
<head>
   <!-- 1. wings JS bridge (defines window._pranaDef) -->
   <script src="prana_helper.js"></script>

   <!-- 2. Go WASM runtime -->
   <script src="wasm_exec.js"></script>

   <!-- 3. Load and run the WASM binary (a file, not an inline script:
        a Content-Security-Policy with script-src 'self' runs no inline
        script; it also keeps the Go instance off window) -->
   <script src="wings_boot.js" data-wasm="wings.wasm"></script>
</head>
<body>
   <my-widget title="Demo"></my-widget>
</body>
</html>
```

### Entry Point (main.go)

```go
//go:build js && wasm

package main

import (
    "github.com/luisfurquim/wings"

    // Side-effect imports: each init() registers a module via wings.Register()
    _ "myapp/mod/mywidget"
)

func main() {
    wings.Main() // Defines all custom elements and blocks forever
}
```

## Creating a Module

Each module implements the `PranaMod` interface:

```go
type PranaMod interface {
    InitData() map[string]any    // Returns initial component state
    Render(obj *PranaObj)        // Called after connection to DOM
}
```

### Example Module

**mod/counter/counter.go**
```go
//go:build js && wasm

package counter

import (
    _ "embed"
    "github.com/luisfurquim/wings"
    "github.com/luisfurquim/wings/timer"
)

//go:embed counter.html
var htmlContent string

//go:embed counter.css
var cssContent string

type Counter struct{}

func init() {
    wings.Register(
        "my-counter",       // custom element tag name
        htmlContent,         // embedded HTML template
        cssContent,          // embedded CSS
        func() wings.PranaMod { return &Counter{} },
        "title",             // observed attributes
    )
}

func (c *Counter) InitData() map[string]any {
    return map[string]any{
        "title": "Counter",
        "count": 0,
    }
}

func (c *Counter) Render(obj *wings.PranaObj) {
    // Set up a ticker that increments count every second
    go func() {
        tk := timer.NewTicker(1000)
        defer tk.Stop()
        n := 0
        for range tk.Tick {
            n++
            obj.This.Set("count", n)
        }
    }()
}
```

**mod/counter/counter.html**
```html
<div class="counter">
   <h2>{{title}}</h2>
   <p>Count: <span>{{count}}</span></p>
</div>
```

## Template Syntax

### Expression Binding

Use `{{expression}}` to bind data values to the DOM. Expressions are automatically
updated when the data changes.

```html
<!-- Simple variable -->
<span>{{title}}</span>

<!-- Nested field access -->
<span>{{user.name}}</span>

<!-- Array access with literal index -->
<span>{{items[0]}}</span>

<!-- Array access with variable index -->
<span>{{items[i].label}}</span>

<!-- Attributes -->
<img src="{{avatar_url}}" alt="{{username}}" />
```

### Hash Fragment Binding

The special reference `{{#}}` resolves to the current URL hash fragment
(i.e. the portion of `window.location.hash` after the `#` sign).

```html
<!-- If URL is https://example.com/app#settings, displays "settings" -->
<span>Current view: {{#}}</span>

<!-- Conditional rendering based on hash -->
<div ?#="home">Home content here</div>
<div ?#="settings">Settings panel</div>
```

wings automatically monitors `window.location.hash` and triggers a sync on
**all** live component instances whenever the hash changes, so `{{#}}`
references are always up to date.

To change the hash programmatically from Go:

```go
wings.GoTo("settings")   // sets window.location.hash = "settings"
```

This fires the browser's `hashchange` event, which in turn updates every
`{{#}}` binding across all components.

### Conditional Rendering

Use the `?` prefix on an attribute to conditionally show or hide an element.
Seven forms are supported:

#### Boolean (truthiness)

```html
<!-- Shows only when show_details is truthy -->
<div ?show_details>
    <p>Details: {{details}}</p>
</div>

<!-- Shows only when items array has elements -->
<div ?items.length>
    <p>There are items!</p>
</div>
```

#### Negated Boolean (`?!var`)

Shows the element only when the variable is **falsy** (the logical negation of
the truthiness check):

```html
<!-- Shows only when is_loading is falsy -->
<div ?!is_loading>
    <p>Content has loaded.</p>
</div>

<!-- Shows only when items array is empty -->
<div ?!items.length>
    <p>No items found.</p>
</div>
```

#### Equality (`?var="value"`)

Shows the element only when the variable's string representation equals the
given value:

```html
<!-- Shows only when user_type is "A" (Author) -->
<div ?user_type="A">
    <p>Author-specific content</p>
</div>

<!-- Shows only when status is "active" -->
<span ?status="active" class="badge">Active</span>
```

#### Inequality (`?var!="value"`)

Shows the element only when the variable's string representation does **not**
equal the given value:

```html
<!-- Shows for any user_type except "R" (Reader) -->
<div ?user_type!="R">
    <p>Extra profile fields</p>
</div>

<!-- Hides when status is "deleted" -->
<div ?status!="deleted">
    <p>This record is visible</p>
</div>
```

#### Prefix (`?var^="value"`)

Shows the element only when the variable's string representation **starts with**
the given value:

```html
<!-- Shows only when url starts with "https" -->
<div ?url^="https">
    <p>Secure connection</p>
</div>
```

#### Suffix (`?var$="value"`)

Shows the element only when the variable's string representation **ends with**
the given value:

```html
<!-- Shows only when filename ends with ".pdf" -->
<div ?filename$=".pdf">
    <p>PDF document</p>
</div>
```

#### Contains (`?var*="value"`)

Shows the element only when the variable's string representation **contains**
the given value as a substring:

```html
<!-- Shows only when tags contain "urgent" -->
<div ?tags*="urgent">
    <p class="alert">Urgent item</p>
</div>
```

#### How operators map to HTML attributes

The browser parses these forms naturally — no special escaping is needed:

| Template syntax | HTML attr name | HTML attr value | Operator |
|---|---|---|---|
| `?cond` | `?cond` | *(empty)* | truthy |
| `?!cond` | `?!cond` | *(empty)* | negated truthy |
| `?cond="abc"` | `?cond` | `abc` | equality |
| `?cond!="abc"` | `?cond!` | `abc` | inequality |
| `?cond^="abc"` | `?cond^` | `abc` | starts with |
| `?cond$="abc"` | `?cond$` | `abc` | ends with |
| `?cond*="abc"` | `?cond*` | `abc` | contains |

> **Note:** Comparison operators `<` and `>` are not supported because they
> conflict with HTML tag syntax.

#### Behavior

When the condition is falsy (or the comparison fails), the element is replaced
by a comment node. When the condition becomes truthy (or the comparison
succeeds), the original element is restored.

**Truthiness rules** (for the boolean form, same as JavaScript):
- Falsy: `nil`, `false`, `0`, `""`, empty `[]any{}`
- Truthy: everything else

**Comparison rules** (for equality/inequality forms):
- The variable value is converted to its string representation via
  `fmt.Sprintf("%v", value)` before comparing with the attribute value.
- This means numeric values work as expected: `?count="0"` matches when
  count is `0` (int) or `"0"` (string).

### Array Iteration

Use the `*` prefix to repeat an element for each item in an array.

#### Single-element iteration (`*array:index`)

Creates a `<span>` wrapper around the repeated elements:

```html
<ul>
   <li *items:i>{{items[i].label}}</li>
</ul>
```

With data:
```go
"items": []any{
    map[string]any{"label": "Alpha"},
    map[string]any{"label": "Beta"},
    map[string]any{"label": "Gamma"},
}
```

Produces:
```html
<ul>
   <span>
      <li>Alpha</li>
      <li>Beta</li>
      <li>Gamma</li>
   </span>
</ul>
```

#### Container iteration (`**array:index`)

The parent element itself becomes the container (no extra wrapper):

```html
<!--
   Important! With **, the iterator attribute goes on the CONTAINER element
   (here <ul>), not on the repeated child. The first child element (<li>)
   becomes the template that is cloned for each array item.
-->
<ul **items:i>
   <li>{{items[i].label}}</li>
</ul>
```

Produces:
```html
<ul>
   <li>Alpha</li>
   <li>Beta</li>
   <li>Gamma</li>
</ul>
```

The index variable (`:i`) is available in the template. You can use `{{i}}` to
access the current iteration index.

### Two-Way Binding

Use the `&` prefix on an attribute to establish a two-way binding between a form
input and a data variable. Changes to the input update the data, and changes to
the data update the input.

```html
<input &value="{{username}}" type="text" placeholder="Username" />
<input &value="{{password}}" type="password" />
<select &value="{{selected}}">
    <option value="a">Option A</option>
    <option value="b">Option B</option>
</select>
<textarea &value="{{bio}}"></textarea>
```

Two-way binding works with:
- `<input>`
- `<select>`
- `<textarea>`
- custom elements (any tag with a hyphen, e.g. `<w-input>`) — the element must
  expose the bound property (e.g. `.value`) and fire a native `change` event
  when it should be read back; [`w-input`](#wingswidgetinput--text-field-w-input)
  does both out of the box

And requires a pure reference (single `{{variable}}`), not mixed text like
`"prefix {{variable}}"`.

#### Typed Two-Way Binding (FieldCodec / Validator)

By default a two-way bound value round-trips as a string. If the bound map
entry implements `wings.FieldCodec`, the binding instead parses in place and
the entry keeps its Go type forever:

```go
type FieldCodec interface {
    fmt.Stringer         // render: value → text shown in the field
    FromString(string)   // parse: text typed by the user → value, in place
}
```

If it also implements `wings.Validator`, every write-back validates:

```go
type Validator interface {
    Validate() string // "" = valid; otherwise the id of an error message
}
```

`Validate` returns a message **id**, not text — the widget resolves the id to a
translated message (see [w-input](#wingswidgetinput--text-field-w-input)), so
validation logic stays i18n-clean. The `wings/field` package ships ready-made
implementations — `field.NewText()`, `field.NewEmail(id)`,
`field.NewInt(min, max, notIntID, rangeID)` (distinct "not a number" and
"out of range" messages), `field.NewPattern(re, id)` — all pure Go and
unit-testable with the native toolchain:

```go
// component
func (m *Mod) InitData() map[string]any {
    return map[string]any{
        "email": field.NewEmail("email-bad"),
        "age":   field.NewInt(0, 120, "age-nan", "age-bad"),
    }
}
```

```html
<w-input type="email" label="Email" required="true" &value="{{email}}">
  <span slot="errors" id="email-bad">Invalid email address</span>
</w-input>
```

Empty values are always considered valid by the shipped types — use the native
`required` attribute to flag empty fields, and `form.checkValidity()` gates
submission for free.

### Events (Child to Parent)

Use the `@` prefix in the **parent's template** to bind a child component event
to a handler function defined in the parent's data. The child fires the event
using `obj.Trigger("event_name")`.

```html
<!-- Parent template: @event_name="handler_name" -->
<my-login @login="on_login" @logout="on_logout"></my-login>
```

The naming works like this:
- `@login` is the **event name** — this is what the child passes to `Trigger`
- `"on_login"` is the **handler function name** — looked up in the parent's data map

The child fires the event using only the name **without** the `@` prefix:
```go
// In the CHILD's Render:
obj.Trigger("login")       // matches @login in parent's template
obj.Trigger("logout")      // matches @logout in parent's template
```

The handler must be a `func(...any)` (or `wings.TriggerHandler`) in the
parent's data map.

**Important:** In `InitData`, the `obj` parameter is not yet available —
it only becomes available in `Render`. If your handler needs `obj` (which
is almost always the case), use `wings.TriggerHandler(nil)` as a
placeholder in `InitData`, then set the real handler in `Render`:

```go
func (app *App) InitData() map[string]any {
    return map[string]any{
        // Placeholder — obj is not available here
        "on_login":  wings.TriggerHandler(nil),
        "on_logout": wings.TriggerHandler(nil),
    }
}

func (app *App) Render(obj *wings.PranaObj) {
    // Now obj is available — define the real handlers
    obj.This.Set("on_login", func(args ...any) {
        obj.This.Set("is_logged", true)
        obj.This.Set("is_anonymous", false)
    })
    obj.This.Set("on_logout", func(args ...any) {
        obj.This.Set("is_logged", false)
        obj.This.Set("is_anonymous", true)
    })
}
```

You can pass arguments from the child to the parent handler:
```go
obj.Trigger("login", username, token)
```

Note: `@` event attributes are read directly from the DOM at trigger time, so
they do **not** need to be listed in the child's observed attributes. Only
attributes whose values change at runtime (like `&` bindings) need to be observed.

See [Parent-Child Communication](#parent-child-communication) for a complete example.

#### Catch-all event channels (`@all` / `@else`)

A named binding like `@login` only routes the `login` event. Two wildcard
channels let a parent observe events without naming each one:

- **`@all`** — the **spy**. It fires on *every* event the child triggers,
  including events that also have a named `@handler`. It routes **last**, after
  the primary handler, so by the time `@all` runs the DOM and state already
  reflect the event's effect — ideal for assertions and logging.
- **`@else`** — the **rest**. It fires only for events that have *no* named
  `@handler`. For any given event, `@<event>` and `@else` never both fire
  (`@else` means "there was no specific handler").

Because one catch-all serves many events, its handler has a different signature
— `func(name string, params ...any)` — receiving the **event name typed as its
first argument** (a spy needs to know which event fired). A named handler keeps
the plain `func(...any)`.

```html
<my-widget
    @save="onSave"          <!-- specific handler -->
    @else="onOther"         <!-- fires for everything except save -->
    @all="onAny">           <!-- fires for everything, including save, last -->
</my-widget>
```

```go
obj.This.Set("onSave", func(args ...any) { /* args = save's args */ })
obj.This.Set("onOther", func(name string, params ...any) {
    // name = the event name, params = the event's own args
})
obj.This.Set("onAny", func(name string, params ...any) {
    // fires for every event, after the specific/else handler
})
```

These power the [`<w-test>`](#wingswidgettest--in-web-test-harness-w-test)
harness, which stamps `@all` on the widget it wraps to capture its whole event
stream. Like other `@` bindings they are read from the DOM at fire time and need
no observed-attribute declaration.

## Reactive Data API

The `ReactiveData` type wraps a `map[string]any` and triggers automatic DOM
synchronization on every mutation.

```go
func (c *MyComponent) Render(obj *wings.PranaObj) {
    // Set a value (triggers DOM sync)
    obj.This.Set("title", "New Title")

    // Get a value
    title := obj.This.Get("title").(string)

    // Delete a key
    obj.This.Delete("old_field")

    // Append to an array
    obj.This.Append("items", map[string]any{"label": "New Item"})

    // Set array element at index
    obj.This.SetAt("items", 0, map[string]any{"label": "Updated"})

    // Delete array element at index
    obj.This.DeleteAt("items", 2)

    // Access the raw map directly (no automatic sync)
    obj.This.M["key"] = "value"
    // Then trigger sync manually:
    obj.This.Sync()
}
```

### Navigation — Hash Fragment

WINGS exposes a package-level function to change the URL hash fragment:

```go
// Navigate to a new view
wings.GoTo("settings")  // -> window.location.hash = "#settings"

// Clear the hash
wings.GoTo("")          // -> window.location.hash = ""
```

All `{{#}}` bindings and `?#="value"` conditionals update automatically.

## How DOM Updates Work

WINGS does **not** use a Virtual DOM. Instead it relies on **direct,
targeted DOM manipulation** guided by a compile-time reference map.

### Reference Extraction

When a component is first connected, WINGS walks the HTML template once
and builds a `DOMRefNode` tree — a lightweight map that records, for every
DOM node, which data keys appear in its text content and attributes. This
map is stored alongside the component's reactive state and never
rebuilt.

### Synchronization Cycle

Every mutation through the `ReactiveData` API (`Set`, `Delete`, `Append`,
`DeleteAt`, `SetAt`, or `Sync`) increments a global **epoch counter** and
kicks off a synchronization pass:

1. **Epoch guard** — each component tracks the last epoch it was synced at.
   If the current epoch matches, the sync is skipped, breaking circular
   propagation between parent and child components.

2. **Tree walk** — the engine walks the `DOMRefNode` tree in parallel with
   the live DOM tree. For each node it:
   - **Text nodes**: resolves all `{{expression}}` segments against the
     current data context and writes the result to `node.data` (or
     `element.value` for `<textarea>`).
   - **Attributes**: resolves each bound attribute's segments and calls
     `setAttribute` only when the new value differs from the current one.
   - **Conditionals** (`?`): evaluates the condition. If false, the element
     is replaced by a comment placeholder; if true and currently hidden,
     the original element is restored from the stored reference.
   - **Arrays** (`*` / `**`): compares the current array length to the
     number of child nodes. Adds clones of the template for new items,
     removes excess nodes for deleted items, and recursively syncs each
     child with its corresponding array element.
   - **Two-way bindings** (`&`): updates the input's `value` property
     and keeps the stored context pointer current so the `onchange`
     handler always writes back to the correct data key.

3. **Propagation** — after the local sync, observed attributes on child
   custom elements are updated via `setAttribute`, which triggers their
   own `attributeChangedCallback` and a downstream sync (subject to the
   same epoch guard).

### Why Not a Virtual DOM?

A virtual DOM diffs an entire tree snapshot to compute the minimum set of
mutations. WINGS skips the diff entirely: the reference map already knows
*which* DOM nodes depend on *which* data keys, so it can jump directly to
the affected nodes. This makes updates O(bindings) rather than O(tree
size), with no garbage from disposable tree snapshots — an important
property in a WASM environment where GC pauses are more noticeable.

## Helper Packages

Helper functions are organized into subpackages so applications only
import what they actually use, keeping the WASM binary lean.

### wings/dom — Events and Queries

`import "github.com/luisfurquim/wings/dom"`

Register DOM event listeners with automatic `preventDefault` and `stopPropagation`
support:

```go
func (c *MyComponent) Render(obj *wings.PranaObj) {
    forms := dom.Query(obj.Dom, "form")
    if len(forms) > 0 {
        // Register submit handler with preventDefault
        handlerID := dom.AddEvent(forms[0], "submit",
            func(this js.Value, args []js.Value) any {
                username := obj.This.Get("username").(string)
                password := obj.This.Get("password").(string)
                // ... handle login
                return nil
            },
            true,  // preventDefault
            false, // stopPropagation
        )

        // Later, to remove the handler:
        // dom.RmEvent(handlerID)
    }
}
```

**API:**

```go
func dom.AddEvent(el js.Value, eventName string,
    handler func(this js.Value, args []js.Value) any,
    preventDefault, stopPropagation bool) int64

func dom.RmEvent(id int64)

func dom.Query(el js.Value, selector string) []js.Value
```

### wings/timer — Timers

`import "github.com/luisfurquim/wings/timer"`

```go
// Sleep blocks the current goroutine for ms milliseconds,
// yielding control to the JS event loop.
timer.Sleep(2000)

// NewTicker sends on Tick channel every ms milliseconds.
// Call Stop() to release resources.
tk := timer.NewTicker(1000)
defer tk.Stop()
for range tk.Tick {
    // called every second
}

// SetTimeout schedules fn after delay ms.
// Returns a channel that closes on completion.
done := timer.SetTimeout(func() {
    fmt.Println("fired!")
}, 5000)
<-done // wait for it

// SetInterval schedules fn every interval ms.
// Returns a cancel function.
cancel := timer.SetInterval(func() {
    fmt.Println("tick")
}, 1000)
// later:
cancel()
```

### wings/location — Browser Location

`import "github.com/luisfurquim/wings/location"`

```go
// Get window.location.href as *url.URL
loc, err := location.Get()

// Get top.location.href as *url.URL (useful inside iframes)
topLoc, err := location.GetTop()
if errors.Is(err, location.ErrCrossOrigin) {
    // inside a frame of another origin: the browser does not tell
}
```

### wings.KeyStorage — Storage Interface

The `wings.KeyStorage` interface defines a backend-agnostic key-value
storage API. It accepts arbitrary Go values and relies on an
Encoder/Decoder pair for serialization. Any storage backend (localStorage,
OPFS, IndexedDB, etc.) can implement this interface:

```go
type KeyStorage interface {
    Set(key string, val any) error
    Get(key string, outval any) error
    Del(key string) error
    Exists(key string) (bool, int64, error)
}
```

Modules that need persistent storage should accept a `wings.KeyStorage`
instead of a concrete type. This way the application's `main()` decides
which backend to use:

```go
// In a module package:
var Store wings.KeyStorage

// In main():
import "github.com/luisfurquim/wings/localstorage"
import "github.com/luisfurquim/wings/opfs"

// Option A: localStorage backend
myModule.Store = localstorage.NewKV(nil, nil)

// Option B: OPFS backend (recommended for larger/sensitive data)
myModule.Store = opfs.New(nil, nil)
```

### wings/localstorage — LocalStorage

`import "github.com/luisfurquim/wings/localstorage"`

Access browser `localStorage` with pluggable serialization.

#### Encoder / Decoder

Implement these interfaces to choose your encoding strategy
(JSON, Gob+base64, etc.):

```go
type Encoder interface {
    Encode(inpval any) string
}

type Decoder interface {
    Decode(buf string, outval any) error
}
```

If you pass `nil` for either parameter, a built-in default codec is used.
It handles common Go types out of the box:

| Type | Encode | Decode |
|------|--------|--------|
| `string` | passthrough | passthrough |
| `[]byte` | `string(v)` | `[]byte(s)` |
| `bool` | `"true"` / `"false"` | `strconv.ParseBool` |
| `int`, `int8`--`int64` | `strconv.FormatInt` | `strconv.ParseInt` |
| `uint`, `uint8`--`uint64` | `strconv.FormatUint` | `strconv.ParseUint` |
| `float32`, `float64` | `strconv.FormatFloat` | `strconv.ParseFloat` |

#### KV — Recommended API (implements wings.KeyStorage)

`KV` is the recommended way to use localStorage. It implements
`wings.KeyStorage`:

```go
// Create with default codec (handles string, int, float, bool, etc.)
kv := localstorage.NewKV(nil, nil)

// Or with a custom encoder/decoder
kv := localstorage.NewKV(myEncoder, myDecoder)

// Store a value
err := kv.Set("username", "Ana")

// Retrieve a value (outval must be a pointer)
var name string
err := kv.Get("username", &name)
if errors.Is(err, localstorage.ErrKeyNotFound) {
    // key does not exist
}

// Check existence and get the stored string's length in UTF-8 bytes
exists, size, err := kv.Exists("username")

// Remove a key
err := kv.Del("username")
```

Where the page cannot use `localStorage` — a sandboxed frame, site data
blocked, a private mode that refuses storage — every `KV` method returns
`localstorage.ErrUnavailable` (`LS` logs it), and a refused write returns
the browser's error (`QuotaExceededError`). Importing the package is safe
in any context: storage is reached when used, never at init.

#### LS — Legacy API

`LS` provides the original API with pluggable Encoder/Decoder. It does
**not** implement `wings.KeyStorage` (its `Set` and `Del` methods do not
return errors). New code should use `KV` instead.

```go
ls := localstorage.New(myEncoder, myDecoder)

// Or with the default codec
ls := localstorage.New(nil, nil)

ls.Set("user", map[string]any{"name": "Ana", "age": 30})

var user map[string]any
err := ls.Get("user", &user)

ls.Del("user")

// Iteration helpers (not available on KV)
n := ls.Len()
name, ok := ls.Key(0)
ls.Clear()
```

### wings/opfs — Origin Private File System

`import "github.com/luisfurquim/wings/opfs"`

Access the browser's [Origin Private File System](https://developer.mozilla.org/en-US/docs/Web/API/File_System_API/Origin_private_file_system)
directly from Go WASM. Files are stored in a sandboxed, origin-scoped
filesystem that is invisible to the user and not subject to the same
storage limits as localStorage.

`opfs.Store` implements `wings.KeyStorage` and uses the same
Encoder/Decoder pattern as `localstorage.KV`. If `nil` is passed for
either parameter, the built-in default codec is used (same type table
as localstorage).

```go
// Create with default codec
store := opfs.New(nil, nil)

// Store a value
err := store.Set("my-key", "hello world")

// Retrieve a value (outval must be a pointer)
var val string
err := store.Get("my-key", &val)
if errors.Is(err, opfs.ErrNotFound) {
    // key does not exist
}

// Check existence and get stored size in bytes
exists, size, err := store.Exists("my-key")

// Remove a key (no error if it does not exist)
err := store.Del("my-key")
```

The store accesses OPFS via the asynchronous File System API
(`navigator.storage.getDirectory()`), called directly through
`syscall/js`. No Service Worker is required.

### JavaScript Interop (core)

These functions remain in the core `wings` package:

```go
// Access the global window object
window := wings.JSGlobal()

// Create a persistent JS callback (must call Release() when done)
fn := wings.JSFunc(func(this js.Value, args []js.Value) any {
    // handle callback
    return nil
})
defer fn.Release()

// Create a one-shot JS callback (auto-releases after first call)
fn := wings.JSFuncOnce(func() {
    // handle callback
})
```

## Customizable Widgets

Modules that implement only `PranaMod` have fixed CSS. Modules that also
implement `Customizable` allow consuming applications to replace parts of
their CSS at runtime — for example, changing the color scheme without
touching the layout rules.

### Customizable Interface

```go
// CSSPart is a named section of a component's CSS.
type CSSPart struct {
    Name    string
    Content string
}

// Customizable extends PranaMod with CSS customization.
type Customizable interface {
    PranaMod
    ListCSS() []CSSPart
    ReplaceCSS(key string, content string)
}
```

- **`ListCSS()`** returns the CSS parts in order. The order matters: for
  example, a "Vars" part defining CSS custom properties must come before
  a "Design" part that uses `var()` references.
- **`ReplaceCSS(key, content)`** replaces the named part and updates all
  live instances immediately via `wings.Update()`.

### wings.Update — Dynamic CSS

```go
wings.Update(tagName string, cssContent string)
```

Replaces the CSS of a registered custom element in every live instance.
A component's CSS is one constructed stylesheet shared by all its
instances (`adoptedStyleSheets`), so this is a single rule swap; where the
browser cannot construct sheets, each instance has a `<style>` and each one
is updated. Called automatically by `ReplaceCSS`; can also be called
directly for full CSS replacement.

## Skins — Theming with `--wings-*` Tokens

A **skin** is a CSS payload — a block of `--wings-*` custom-property definitions
at `:root` — paired with a `SkinCategory` bitmask declaring which design
dimensions it touches. Widgets read every token through a `var(--wings-X,
fallback)` reference, so they look correct with no skin active and restyle
globally the moment one is applied. There is no per-widget theming step.

```go
import (
    "github.com/luisfurquim/wings"
    _ "github.com/luisfurquim/wings/skins/light" // blank import → init() registers it
    _ "github.com/luisfurquim/wings/skins/glass"
)

func main() {
    if err := wings.ApplySkin("light"); err != nil { /* … */ }
    _ = wings.ApplySkin("glass") // composes on top of light
    wings.Main()
}
```

Each active skin owns a constructed stylesheet adopted by the document
(`document.adoptedStyleSheets`; where the browser cannot construct sheets,
a `<style id="wings-skin-NAME" data-wings-skin="NAME">` in `document.head`).
Either way the order is the activation order, so later skins cascade over
earlier ones. Adopted sheets come after all of the page's own stylesheets in
the cascade: on a tie, a skin wins over the page's CSS.

### Multi-skin composition

Several skins can be active at once **provided their category bitmasks are
disjoint** (their AND is zero). This lets a *complete theme* (colours +
geometry + depth + …) compose with a *focused skin* that touches one orthogonal
dimension (e.g. `glass`, which is Atmosphere-only). Activating a skin whose
categories overlap an already-active skin returns a `*SkinConflictError`
instead of silently double-setting a token.

There are ten categories (`SkinCategory`, a `uint64` bitmask):

| Category | What it owns |
|---|---|
| `CategoryIdentity` | colours, surfaces, text, primary/secondary, borders, button colours, shadow *colour* |
| `CategoryGeometry` | corner-radius scale, border width/style |
| `CategoryDepth` | shadow *shapes* (offset/blur/spread); colour comes from Identity |
| `CategoryMotion` | transition durations/easing, hover-lift, active-scale |
| `CategoryInteraction` | focus-ring (chromatic feedback) |
| `CategoryTypography` | font family/size/weight *(reserved — no built-ins yet)* |
| `CategorySpacing` | padding / gap density |
| `CategoryLighting` | gradients, glows, gradient-shadow |
| `CategoryAtmosphere` | glass opacity, surface blur/saturate |
| `CategoryMaterial` | widget surface form: outlined / filled / underlined |

The split is principled: a token whose **value is a colour** belongs to a
chromatic category (Identity / Lighting / Interaction); a token whose value is a
**metric** (px, ms, ratio, transform) belongs to a structural/temporal one
(Geometry / Spacing / Depth / Motion). Shadows are split deliberately — the
*shape* is Depth, the *colour* rgba is Identity (`--wings-shadow-color-*`), and
Depth skins compose the final `--wings-shadow-*` that widgets read.

Convenience masks bundle the bits a typical skin of each kind declares:
`IdentitySkinCategories` (Identity|Lighting|Interaction), `GeometrySkinCategories`
(Geometry|Spacing), `DepthSkinCategories`, `MotionSkinCategories`,
`MaterialSkinCategories`.

### Built-in skins (23) and bundles

| Kind (mask) | Skins | Mutually exclusive? |
|---|---|---|
| Identity (theme) | `light` `dark` `autumn` `darkblueberry` `darkforest` `lightblueberry` `mushroom` `vividforest` | yes — pick one |
| Geometry | `sharp` `classic` `soft` | yes — pick one |
| Depth | `flat` `lifted` `floating` | yes — pick one |
| Motion | `gentle` `calm` `brisk` | yes — pick one |
| Atmosphere | `glass` | composes with anything |
| Lighting | `glasslighting` | composes with anything |
| Material | `outlined` `filled` `underlined` | yes — pick one |
| **Bundle** | `glassmorphism` = `glass` + `glasslighting` | claims Atmosphere\|Lighting |

A complete look is one from each row, e.g. the live-demo default is
`light + classic + lifted + calm`. Adding `filled` makes all fields use the
filled surface form; adding `glassmorphism` adds blur/gradient/halo effects.
Import each skin you intend to use (blank import) so its `init()` registers it.

**Bundles** are a composition pattern: each component skin exports a `CSS` and
`Categories` var so a bundle can concatenate them without duplicating definitions.
Apply the bundle for convenience (`ApplySkin("glassmorphism")`), or apply the
components individually for finer control.

### Material skins — widget surface form

The `Material` category governs the structural shape of field surfaces (not
colour). Widgets read `--wings-input-material-*` tokens; when none are set the
widget default produces the `outlined` look.

```go
_ = wings.ApplySkin("filled")     // all w-input fields become filled globally
_ = wings.ApplySkin("underlined") // conflict: only one Material skin at a time
```

| Skin | Effect on `w-input` |
|---|---|
| `outlined` | full border, rounded corners, opaque background (explicit default) |
| `filled` | bottom border only, tinted background, top corners rounded |
| `underlined` | bottom border only, transparent background, no horizontal padding |

### Registering your own skin

```go
//go:embed skin.css
var css string

func init() {
    // Declare exactly the dimensions your CSS defines, so composition and
    // conflict detection work. A chromatic theme uses the convenience mask:
    wings.RegisterSkin("midnight", wings.IdentitySkinCategories, css)
    // A focused skin declares a single bit:
    // wings.RegisterSkin("rounded", wings.GeometrySkinCategories, css)
}
```

The token contract every skin fills lives in `skins/tokens.md`, organised one
section per category. Define the tokens your declared categories own; widgets
supply literal fallbacks for everything else.

### Private categories (your own design dimensions)

`SkinCategory` is a `uint64`, and its bit space is partitioned like IANA
address space. The low bits are framework-owned built-ins (10 today) and grow
upward; the **high 16 bits (48–63) are permanently reserved for you**. A
built-in will never be assigned a bit in that range, so a private category you
mint today keeps working across WINGS upgrades. Mint one with `UserCategory`,
give it a display name (optional, shown by `<skin-switcher>`), then use it like
any built-in category — it participates in the same disjoint-mask conflict
detection:

```go
// A private "Brand" dimension, orthogonal to every built-in category.
var CategoryBrand wings.SkinCategory

func init() {
    b, err := wings.UserCategory(0) // n in [0,16)
    if err != nil {
        log.Fatal(err) // your call — the library returns the error, never panics
    }
    CategoryBrand = b
    _ = wings.RegisterCategoryName(CategoryBrand, "Brand")
    wings.RegisterSkin("acme", CategoryBrand, acmeCSS)
}
```

An `acme` skin declared this way composes freely with `light + classic + …`
and only conflicts with another skin that also claims `CategoryBrand`.

### Skin API

| Function | Purpose |
|---|---|
| `RegisterSkin(name, categories, css)` | Register a skin (call from `init()`). |
| `ApplySkin(name) error` | Activate. Idempotent; returns `*SkinNotRegisteredError` or `*SkinConflictError`. |
| `DeactivateSkin(name) error` | Remove one active skin. |
| `ClearSkins()` | Deactivate all. |
| `ActiveSkins() []string` / `ActiveSkin() string` | All active (activation order) / most-recent. |
| `ActiveCategories() SkinCategory` | OR of every active skin's mask. |
| `ConflictsWith(categories) []string` | Active skins that would block `categories`. |
| `ListSkins() []string` / `ListSkinInfos() []SkinInfo` | Registered names / names+categories. |
| `SkinCategoriesOf(name) (SkinCategory, bool)` | A skin's declared mask. |
| `UserCategory(n) (SkinCategory, error)` | Mint the n-th private category bit (n in [0,16)); reserved from built-ins. |
| `RegisterCategoryName(bit, name) error` | Name a private category so it shows in `Names()`/`String()`/`<skin-switcher>`. |
| `CategoryUserMask` | Mask of all 16 private bits — `c & CategoryUserMask != 0` tests for any private category. |
| `OnSkinChange(fn func())` | Hook fired after every apply/deactivate/clear (used by `<skin-switcher>` to stay in sync). |

The `<skin-switcher>` built-in widget exposes all of this as UI — see

| Function | Purpose |
|---|---|
| `RegisterSkin(name, categories, css)` | Register a skin (call from `init()`). |
| `ApplySkin(name) error` | Activate. Idempotent; returns `*SkinNotRegisteredError` or `*SkinConflictError`. |
| `DeactivateSkin(name) error` | Remove one active skin. |
| `ClearSkins()` | Deactivate all. |
| `ActiveSkins() []string` / `ActiveSkin() string` | All active (activation order) / most-recent. |
| `ActiveCategories() SkinCategory` | OR of every active skin's mask. |
| `ConflictsWith(categories) []string` | Active skins that would block `categories`. |
| `ListSkins() []string` / `ListSkinInfos() []SkinInfo` | Registered names / names+categories. |
| `SkinCategoriesOf(name) (SkinCategory, bool)` | A skin's declared mask. |
| `OnSkinChange(fn func())` | Hook fired after every apply/deactivate/clear (used by `<skin-switcher>` to stay in sync). |

The `<skin-switcher>` built-in widget exposes all of this as UI — see
[Built-in Widgets](#built-in-widgets) below.

## Built-in Widgets

### wings/widget/button — Button (`w-button`)

`import _ "github.com/luisfurquim/wings/widget/button"`

A button with semantic variants, sizes, shapes, and a loading state.

```html
<w-button variant="primary" @click="on_save">Save</w-button>
<w-button variant="danger" size="sm" shape="pill">Delete</w-button>
<w-button loading="true">Saving…</w-button>

<!-- icon + label via slots -->
<w-button variant="primary">
  <svg slot="prefix">…</svg>
  Submit
</w-button>
```

**Attributes:**

| Attribute | Description |
|-----------|-------------|
| `variant` | `secondary` (default), `primary`, `ghost`, `danger`, `success` |
| `size` | `sm`, `md` (default), `lg` |
| `shape` | `default`, `pill`, `square` |
| `type` | native-like: inside a `<form>`, a click submits it via `requestSubmit` (constraint validation runs first, so invalid `w-input`s block it) or, with `type="reset"`, resets it; `type="button"` opts out |
| `loading` | `"true"` shows a spinner and keeps the button non-interactive (and never submits) |
| `disabled` | standard HTML; reflected to the inner `<button>` for keyboard/a11y correctness |

**Events.** Clicks bubble naturally from the inner `<button>` through the open
shadow root and retarget to `<w-button>` — use `@click` on the host as normal.

**Theming.** Reads the shared [`--wings-*` skin tokens](#skins--theming-with---wings--tokens)
(`--wings-button-*`, `--wings-primary*`, `--wings-danger*`, `--wings-success*`,
radius/motion tokens). Every sub-element is exposed via `::part()`
(`root`, `prefix`, `label`, `suffix`, `spinner`), and the host reflects
`[variant]`, `[size]`, `[shape]`, `[disabled]`, `[loading]` for pure-CSS
theming. Implements `Customizable` with `"Vars"` and `"Design"` parts.

### wings/widget/input — Text Field (`w-input`)

`import _ "github.com/luisfurquim/wings/widget/input"`

A text field with full label/field/feedback anatomy, native validation, and a
surface form controlled by the active [Material skin](#material-skins--widget-surface-form)
(outlined by default).

```html
<w-input label="Email" type="email" placeholder="you@example.com"
         helper="We'll never share your email."
         required="true" clearable="true"
         @change="on_email_change">
</w-input>

<!-- icon prefix via slot -->
<w-input label="Search">
  <svg slot="prefix">…</svg>
</w-input>
```

**Attributes:**

| Attribute | Description |
|-----------|-------------|
| `type` | `text` (default), `email`, `password`, `search`, `number`, `tel`, `url` |
| `label` | Label text (activates the label zone); use `slot="label"` for HTML |
| `placeholder` | Placeholder text |
| `value` | Initial value; kept in sync via two-way binding |
| `helper` | Helper text below the field; use `slot="helper"` for HTML |
| `error` | Error message below the field (also sets native `setCustomValidity`); use `slot="error"` for HTML |
| `maxlength` | Max characters; enables the character count display |
| `size` | `sm`, `md` (default), `lg` |
| `required` | `"true"` shows the required mark (*) and flags empty fields natively |
| `clearable` | `"true"` shows a × button when the field has a value |
| `disabled` / `readonly` | standard HTML; reflected to the inner `<input>` |

**Events (via `@`, native semantics):**

| Event | Args | Description |
|-------|------|-------------|
| `@input` | current string value | Fires on every keystroke |
| `@change` | current string value | Fires when the user leaves the field (blur), after the two-way write-back — a bound `FieldCodec`/`Validator` has already run |
| `@clear` | — | Fires when the × clear button is clicked |

**Native form participation.** `w-input` is a form-associated custom element
(ElementInternals): inside a `<form>`, an invalid field — native constraints
like `required`/`type`/`maxlength` or a bound `wings.Validator` — blocks
`form.checkValidity()`, `reportValidity()` and submission, with the browser's
own localized bubble for native constraints. Give the host a `name` attribute
and the value is included in the submitted form data. `form.reset()` (or a
`w-button type="reset"`) restores each field to its mount-time default and
clears validation, and an ancestor `<fieldset disabled>` disables the field.

**Typed validation.** Bind `&value` to a
[`FieldCodec`/`Validator`](#typed-two-way-binding-fieldcodec--validator) map
entry and the field validates in Go on blur. The id returned by `Validate` is
resolved to a translated message — first against a slotted
`<span slot="errors" id="...">` in the light DOM (translated in place by
`gen_i18n`), then against a document-level element with that id (a shared
message table) — and wired to the native constraint-validation API, so
`form.checkValidity()` and `:invalid` work for free. On a `SetLang` switch the
visible message re-resolves automatically.

```html
<w-input type="email" label="Email" required="true" &value="{{email}}">
  <span slot="errors" id="email-bad">Invalid email address</span>
</w-input>
```

**Theming.** Reads `--wings-input-*` plus the core surface/text/radius/motion
tokens; the structural shape (outlined / filled / underlined) comes from the
active [Material skin](#material-skins--widget-surface-form). Sub-elements are
exposed via `::part()` (`root`, `label-wrap`, `label`, `required-mark`,
`field`, `prefix`, `input`, `suffix`, `clear-btn`, `feedback`, `helper`,
`error`, `count`), and the host reflects `[data-focused]`, `[data-has-value]`,
`[data-empty]`, `[data-invalid]`, `[size]` — enough for a floating label or a
danger border in external CSS without touching Go. Implements `Customizable`
with `"Vars"` and `"Design"` parts.

### wings/widget/text — Rich-Text Editor (`w-text`)

`import _ "github.com/luisfurquim/wings/widget/text"`

A pluggable `contenteditable` rich-text editor in the `w-input` family. It
renders its toolbar with WINGS's own `w-button` and `w-combobox`, so import
those too:

```go
import (
    _ "github.com/luisfurquim/wings/widget/text"
    _ "github.com/luisfurquim/wings/widget/button"
    _ "github.com/luisfurquim/wings/widget/combobox"
)
```

```html
<w-text label="Biography" profile="basic"
        placeholder="Tell readers about yourself…"
        helper="Basic formatting is supported."
        &value="{{bio}}">
</w-text>
```

Bind `&value` to a [`FieldCodec`](#typed-two-way-binding-fieldcodec--validator)
(e.g. `field.NewText()`): its `String()` seeds the editor and the content is
read back on blur. The value is a **complete EPUB-style document** — the body
holds the (policy-filtered) content and a head `<style>` carries the CSS of
the named classes the document uses, so styles round-trip through your
database. Loading accepts both this form and a bare HTML fragment; each class
rule found in the head is re-validated (name and CSS) before being adopted.
A plain string binding also works.

**Attributes:**

| Attribute | Description |
|-----------|-------------|
| `label` | Label text (activates the label zone); use `slot="label"` for HTML |
| `profile` | Registered editor profile name (default `"basic"`) — see below |
| `placeholder` | Shown while the editor is empty |
| `helper` | Helper text below the field; use `slot="helper"` for HTML |
| `error` | Error message below the field; use `slot="error"` for HTML |
| `required` | `"true"` shows the required mark (*) |
| `disabled` | standard HTML; makes the surface non-editable |
| `inspect` | adds a **CSS inspector** toggle to the toolbar (read at mount) |
| `maximizable` | adds a button that lets the editor **fill the browser tab** (read at mount) |

**Filling the tab — `maximizable`.** With `maximizable` present, the
toolbar's last button lets the editor take the whole browser tab — whoever
writes wants room — and the same button, or Escape, restores it. While
maximized the host carries `[data-maximized]`, the editing area fills the
height left by the toolbar (no `70vh` cap), and
`--wings-text-maximized-padding` / `--wings-text-maximized-bg` style the
frame. It covers the tab even inside a `w-tab` or under a skin's
`backdrop-filter`: the host enters the browser's top layer as a manual
popover rather than relying on `position: fixed`, which such ancestors
capture. For the same reason the editor's own dialogs (help, settings,
decision) are mounted inside it while maximized. The button is refused
while a settings or decision dialog is open. Labels: `wtext-maximize`,
`wtext-restore`, `wtext-maximize-help`.

**The CSS inspector.** With `inspect` present, the toolbar gains a toggle;
while it is on, hovering the text shows the selectors in effect at that
point — the document's own rules, the named styles, and the `wt-*`
utility classes the toolbar itself applies. It answers "why does this
paragraph look like this" for a document whose formatting comes from
rules the user can neither apply nor remove (see
[EPUB import](#wtextepub--epub-export-and-import)), which is most of an
imported book. It lists selectors only, never declarations, and shows
nothing where no rule reaches. A named style shows as the two rules it
really is — `span.name` for the character half it puts on the styled
words, `p.name` for the paragraph half it puts on the whole block — so
"the style is here" and "part of the style is here" stop looking alike.
The matching is the browser's (`Element.matches`); nothing here parses a
selector. Opt-in per instance
because it is an affordance for editing documents from elsewhere, not a
button every app should carry:

```html
<w-text profile="book" inspect></w-text>
<span slot="labels" id="wtext-inspect">Inspect CSS</span>
<span slot="labels" id="wtext-inspect-help">Hover the text to see which CSS selectors are in effect at that point.</span>
```

**Events (via `@`):**

| Event | Args | Description |
|-------|------|-------------|
| `@input` | current HTML string | Fires (coalesced) as the content changes |
| `@change` | current HTML string | Fires on blur, after the two-way write-back — a bound `FieldCodec`/`Validator` has already run |

**Security by construction.** Everything that enters the document — typing,
paste, drag-and-drop, and the initial `&value` (which may be stored, untrusted
data) — is sanitized by **allowlist-copy through the browser's own
`DOMParser`**: a clean tree is built by copying only what the
`epubhtml` policy admits, so scripts, event handlers,
`<img>`/`<iframe>`, and `javascript:`/`data:` links can't exist in editor
content. A `style=""` attribute is never copied verbatim either — its
declarations are filtered down to the properties this profile already
supports (`epubhtml.FilterCSS`, the lenient counterpart to `SanitizeCSS`:
it drops what it doesn't recognize instead of rejecting the whole list, the
right contract for a real document's inline style rather than a webdev's own
`DefineClass` call) and kept as a registered class, so a pasted paragraph's
justification/indent and a pasted run's font/color survive without ever
letting raw CSS reach the DOM — invisibly in the `StyleToolbar` picker until
named (see below), same as any other utility class. Sanitizing with the
same parser the browser will later use leaves no
parser differential for mutation-XSS. Native formatting shortcuts (Ctrl+B,
mobile callouts) are intercepted so formatting only ever happens through the
toolbar; a stray `<b>`/`<i>` from a native path the intercept doesn't cover
(mobile selection callouts) still canonicalizes to `<strong>`/`<em>`, and
pasted or loaded content that already carries those tags round-trips as
written — but `BasicToolbar`'s own Bold/Italic buttons don't produce them (see
below). A pasted paragraph break expressed as a run of 2+ `<br>` (common from
sources that don't wrap each paragraph in its own block) is split into real
paragraph boundaries; a single `<br>` still means a literal line break. A
mark-shaped element (something that would canonicalize to `<strong>`, `<em>`,
etc.) whose actual children are blocks is unwrapped instead of forced inline —
the real-world case is Google Docs, which wraps its whole clipboard export in
a `<b style="font-weight:normal" id="docs-internal-guid-…">` purely to cancel
`<b>`'s default rendering, holding real `<p>` paragraphs despite `<b>` being
inline-only per the HTML spec (browsers tolerate it regardless); treating
that wrapper as genuine bold would both falsely bold the paste and erase
every paragraph break inside it. Links are
canonicalized (IDN→punycode exposes homograph spoofs; `mailto` is rebuilt from
validated parts to kill header injection), and a plain-`http` link is flagged
with a `data-wings-insecure` badge. An app can further restrict link targets
with a `Profile.LinkPolicy`.

**Undo/redo** is the editor's own — DOM-level, bounded, and grouping each
toolbar action into a single step. `Ctrl+Z`/`Ctrl+Y` are handled internally
(the browser's own history would be incoherent with the filtered mutations).
`form.reset()` restores the mount-time content and clears the undo history.

**Profiles and plugins.** Behaviour is a `wtext.Profile` — collections of
toolbar, edition, and clipboard plugins — registered by name and selected with
`profile="…"`. The stock `basic` profile is a `BasicToolbar`
(bold/italic/underline/code toggles + a block-style picker for `p`,
`h1`–`h6`, `blockquote`, `pre`). Bold, Italic and Underline
are utility classes (`wt-b`/`wt-i`/`wt-u` — `font-weight`/`font-style`/
`text-decoration`), not `<strong>`/`<em>`/`<u>`: a toolbar click is a visual toggle for nearly every
user, not an assertion of semantic importance, and treating it as one meant a
named style captured from bold text silently dropped the bold on reapplication
(`StyleToolbar.CreateStyle` only ever captured CSS classes). `<strong>`/`<em>`
remain fully valid content (`<u>` joined the profile alongside them) — they
just aren't what the stock buttons produce
anymore, though the buttons still *recognize* them: pasted or loaded text
that arrived as `<strong>`/`<em>`/`<u>` lights up its toggle and can be cleared
from the toolbar like any other formatted text, just without rewriting it
into a class on sight. `code` is unchanged, a genuine semantic mark (a code
span is structural, not a font weight). Two more stock toolbars compose with it:

```go
wtext.RegisterProfile("full", wtext.Profile{
    Toolbar: []wtext.ToolbarPlugin{
        wtext.BasicToolbar{},
        wtext.FontToolbar{},  // or FontToolbar{Faces: …, Sizes: …}
        wtext.StyleToolbar{},
    },
})
```

- **`FontToolbar`** — font face and font size pickers plus the four paragraph
  alignment toggles. Faces/sizes are configurable; the defaults are the CSS
  generic families **plus a curated set of web-safe named stacks** (Georgia,
  Palatino, Times New Roman, Arial, Verdana, Trebuchet MS, Courier New —
  every stack ends in a generic, so it degrades safely on any device and in
  any EPUB reader) and an em-based ladder (EPUB-friendly). The face picker
  **previews each option in its own typeface** (`wtext.Option.Font`, carried
  to the combobox's per-option `font` key). Nothing becomes an
  inline style: each choice is a utility class (`wt-ff-*`, `wt-fs-*`,
  `wt-al-*`) defined at attach time, one per axis — picking another face
  replaces the previous. With a collapsed caret the pick arms as **pending**,
  like bold: the next typing comes out in the new font.

  **Webfonts, through trusted stores only.** Paste a
  [Google Fonts](https://fonts.google.com) or
  [Bunny Fonts](https://fonts.bunny.net) URL (a specimen page, a css2 API
  URL) into the face picker and press Enter: the font is fetched from the
  store, installed via the browser's `FontFace` API, joins the picker
  (previewing in itself) and, once used, **its files are embedded in the
  exported EPUB** with their `@font-face` rules. A webdev preloads fonts
  with `wtext.AddFont(url, done)` — same door, same checks. The store
  list is HARD-CODED in wings: both stores serve libre catalogs
  (OFL/Apache), which is exactly what makes the EPUB embedding
  legitimate, and every fetched file URL is re-verified against the
  store's own hosts (a hostile or misconfigured response cannot pull
  files from elsewhere; everything is bounded). The webdev's control only
  shrinks the surface: `wtext.DenyFontStore("google")` removes one store,
  `wtext.DisableWebFonts()` closes the feature — there is no way to add
  an origin the allowlist does not carry.
- **`StyleToolbar`** — Word's style gallery: the ✎ button prompts for a name
  and captures the formatting classes covering the selection into one named,
  reusable class (replacing them on the source selection, which then follows
  the style); the picker applies a registered style to any selection, with a
  "(none)" option to clear. User style names can't take the reserved `wt-`
  prefix, and `wt-*` direct formatting stays on the range, overriding the
  style — exactly Word's direct-formatting rule. The picker only ever lists
  *named* styles — anything under the `wt-` prefix is filtered out of it,
  the same convention that keeps `FontToolbar`'s own utility classes out of
  sight. A pasted element's translated `style=""` (see below) registers
  under such a name too (`wt-paste-<hash>`), so it does the right thing
  visually but never appears in the dropdown on its own — **to make a
  pasted style reusable and nameable, select the text and press ✎ like any
  other formatting**; `CreateStyle` captures everything in effect there —
  every class regardless of prefix, **and the document's own rules**. That
  second part matters for an imported book, where most of the formatting
  comes from rules that were never registered classes (a drop cap's face
  lives in the book's `span.dropcaps`); a style built from classes alone
  came out missing exactly the formatting that prompted it. What is merged
  is rule DECLARATIONS, never computed values — a computed style cannot
  say where a value came from, so it hands back inherited and initial
  values indistinguishable from declared ones, and a style built out of
  those stops describing formatting and starts imposing a whole context
  wherever it is applied.
- **`CounterToolbar`** — a live character/letter/word count docked to the
  toolbar's right edge. Characters are runes with spaces included but line
  breaks excluded, letters are the runes `unicode.IsLetter` accepts, words
  are whitespace-separated fields carrying at least one letter or digit
  (standalone punctuation is not a word — the office-suite rule). Purely
  passive — it declares a single `StatusItem` (see below) and never
  touches the document.

Classes apply with a **Word split**: character declarations (fonts, colors,
decorations) ride `<span class>` over the exact range, paragraph declarations
(alignment, indent, margins, page breaks) mark the touched blocks — one class
name, two scoped rules, so a mid-paragraph range with an alignment-carrying
style never silently loses it. A `<span>` may exist **only** while carrying a
registered class; classless spans are dissolved by the canonicalizer.

**The saved document says the same thing.** `Content()` writes each named
style as the two rules the editor renders it as —

```css
span.title { font-size: 2em }
p.title, h1.title, h2.title, … { text-align: center }
```

— and a document property, `wt-cfg-wtext.styles` (`2:` followed by the style
names), listing which of the sheet's rules are named styles. So whatever
shows the saved HTML outside the editor — your own page, an e-reader opening
the exported book — shows what the editor shows. Up to 0.28 a style was
saved as one `.title { … }` rule, which plain CSS applies whole to whatever
carries the class: a paragraph that carried it for the alignment, with the
font on a three-word selection, rendered the font on the entire paragraph
outside the editor, and twice over on the selection (`2em` compounding to
`4em`).

What this changes for you:

- **The string `Content()` returns is different** for any document with
  styles. An app that compares it with a stored copy to decide "modified?"
  sees every such document as changed once, the first time it is saved by
  this version. The body markup is untouched.
- **Old documents open as before.** One without `wt-cfg-wtext.styles` was
  saved by an earlier version: its plain `.name` rules are named styles,
  exactly as they were, and it is written back in the new form.
- **`wtext.styles` is reserved**: `SetConfig` refuses it, plugins do not see
  it, and the editor rewrites it on every `Content()`.
- **HTML you hand to `SetContent` yourself** follows the same rule. If it
  comes from somewhere else and its plain class rules should keep their CSS
  meaning, add `<meta name="wt-cfg-wtext.styles" content="2:">` to its head
  (`wtext.StyleListProperty`, `wtext.EmptyStyleList`).

Write your own toolbar by composing the exported helpers (`ToggleMark`,
`MarkActive`, `BlockCurrent`, `SwapClass`, `ClassPick`, `ClassToggle`,
`ClassCurrent`, `ClassActive`, `ClassMarkToggle`, `ClassMarkActive`,
`DualMarkToggle`, `DualMarkActive`, …) over the `wtext.EditorCore` API —
which now also exposes the class registry (`Classes`, `ClassCSS`,
`ClassesAt`, `ClassSpanned`). `ClassMarkToggle`/`ClassMarkActive` are
`ToggleMark`/`MarkActive`'s counterpart for a plain on/off character class
instead of a semantic mark (`ClassSpanned` checks both ends of the
selection, the same Word nuance `InMark` gives marks — a partially-covered
range spans fully before it ever toggles off). `DualMarkToggle`/
`DualMarkActive` go one further: they recognize *either* the class or a
named mark as "active" and clear whichever is actually present — what
`BasicToolbar` builds Bold/Italic from, so a click still works on text that
arrived as `<strong>`/`<em>` from paste rather than the toolbar's own
class. A
toolbar item that needs a typed value (a style name, a link URL) declares an
`InputItem`: the widget renders a button that opens a small popover with a
`w-input` (import `widget/input` when your profile uses one). A passive
read-out (a counter, a save indicator) declares a `StatusItem`: `Format` is
a message id whose resolved text is a `fmt` template, `Args` computes its
values, and the widget re-renders the item in the same pass that refreshes
toggle/select state — the plugin owns the numbers, the catalog owns their
presentation, and a translator reorders with explicit indexes (`%[2]d`).
`EditorCore` backs whole-document read-outs with `DocText()` — the plain
text of the entire document, with a newline at every block boundary so the
last word of one paragraph never fuses with the first of the next. A plugin that
must set the editor up at attach time — defining its utility classes, say —
implements `wtext.InitPlugin`. The portable half of the `wtext` package
unit-tests against a fake core without a browser.

**Toolbar help dialog.** Every `ToggleItem`/`ButtonItem`/`SelectItem`/`InputItem`/`StatusItem`
carries a `Help` field alongside `Label` — a message id for that control's
entry in a composed help dialog, resolved the same way. It's additive: a
plugin written before `Help` existed still compiles (named-field literals),
its items just come out with `Help == ""` and are silently left out of the
dialog. The widget renders a trailing "?" button — only when at least one
active plugin's item sets `Help` — that walks `profile.Toolbar`'s `Items()`
and opens a `w-dialog` (registered along with `w-text` itself, which now
imports the dialog widget) listing every documented
control's label and explanation, in toolbar order — mounted at
`document.body` rather than inside the toolbar, since `w-text` can itself
sit inside a `w-tab` panel, and `w-tab`'s `:host` sets a `backdrop-filter`
unconditionally (its atmosphere-opt-in convention — `blur(0)` still counts
as non-`none` per the CSS spec), which would otherwise trap the dialog's
`position: fixed` overlay off-screen instead of centering it on the
viewport. This is the whole mechanism by which a `ToolbarPlugin` "hands
over its own help": nothing beyond declaring `Help` on the items it
already returns from `Items()` — the widget never asks a plugin anything
else about itself. `BasicToolbar`,
`FontToolbar`, `StyleToolbar` and `CounterToolbar` document every control
they declare.

**The side menu — document-level actions.** Toolbars are for formatting
used keystroke-by-keystroke; document actions (export, import...) belong
in a menu, or every new exporter would sprout another button. A plugin
implementing `MenuPlugin` declares `MenuAction`s, each naming its `Group`
(a message id — `wtext-export` and `wtext-import` are the standard ids,
with built-in label defaults). The widget renders one accordion section
per distinct group — a `w-tabs mode="accordion"`, which is native
`<details>` under the hood — in a column beside the editing surface, and
composes each action's `Help` into the same "?" dialog as the toolbar's
("Export › EPUB"). An action that needs a typed value first — a file
name, a target — declares a `MenuInput` instead: the same prompt popover
as the toolbar's `InputItem`, plus a `Value` hook that seeds it (opened
selected — Enter keeps the suggestion, typing replaces it; a Save-As
dialog never opens empty). An action that acts on a FILE — the import
direction — declares a `MenuUpload`: the widget renders the button, owns
the hidden `<input type=file>`, bounds the file (`MaxLen`, default 1 MiB)
and hands `Do` the bytes, which the plugin parses as the hostile input
they are (`Accept` only filters what the picker offers — it is a courtesy,
never a check). A hamburger button heads the column,
collapsing it to its own width to hand the space back to the editor
(`aria-expanded` reflects the state). The whole thing is pay-per-use: a group with no items
is never created, a profile with no menu items gets no column at all, and
since the w-tabs family is registered by the app (not by `w-text`), a
profile using menu plugins needs
`import _ ".../widget/tabs"`, `".../widget/tabbutton"` and `".../widget/tab"`.

**Document settings — `ConfigPlugin`.** The iOS model: each plugin
registers the SCHEMA of what it needs configured — a `ConfigSection` of
sealed fields (`ConfigText`, `ConfigChoice`) with declared defaults — and
the widget renders one central settings UI per section, under the
standard "Settings" menu group. The VALUES belong to the document: they
persist as `<meta name="wt-cfg-section.field">` entries in `Content()`'s
head (so they travel with `&value` and reload with the document), and
they are a commons — any plugin reads any property through
`EditorCore.Config(key)` (`SetConfig` to write; both bounded). The read
chain is stored value → declared default → empty; whoever USES a value
runs it through the validator of its destination, never the store. The
defaults double as the webdev's knob: construct the plugin with different
defaults and the zero-config experience follows. Each section opens in an
**anchored dialog** — `w-dialog` gained an anchored mode
(`dialog.AnchorTo(dlg, anchor)`): positioned over the anchor element's
rectangle in document coordinates (it scrolls with the page), its scrim
dimming only that rectangle and its box filling it minus
`--wings-dialog-anchor-inset` (default 1% per edge, with a minimum floor
for small anchors) — the visual statement of WHICH editor is being
configured on a page with several.

**EPUB export and import — the `wtextepub` module.** A separate Go module
(`github.com/luisfurquim/wings/wtextepub`), so wings itself takes no
dependency on the packager: it builds on
[ugarit](https://github.com/luisfurquim/ugarit) for the EPUB 3 container
(OCF zip, OPF manifest, nav TOC). Add it to a profile's menu — and to its
config, so the user can edit the book metadata in the settings dialog —
and provide its label ids like any other:

```go
import "github.com/luisfurquim/wings/wtextepub"

epub := wtextepub.Menu{Cfg: wtextepub.Config{Title: "My Book", Author: "Me"}}
wtext.RegisterProfile("post", wtext.Profile{
    Toolbar: []wtext.ToolbarPlugin{wtext.BasicToolbar{}},
    Menu:    []wtext.MenuPlugin{epub},
    Config:  []wtext.ConfigPlugin{epub}, // Settings › Book: title, author, publisher
})
```
```html
<span slot="labels" id="wtext-export">Export</span>
<span slot="labels" id="wtext-epub">EPUB</span>
<span slot="labels" id="wtext-epub-name">File name</span>
<span slot="labels" id="wtext-epub-help">Builds an EPUB e-book from the editor content and downloads it.</span>
<!-- the import direction -->
<span slot="labels" id="wtext-import">Import</span>
<span slot="labels" id="wtext-epub-import">EPUB</span>
<span slot="labels" id="wtext-epub-import-help">Opens an EPUB e-book in the editor.</span>
<span slot="labels" id="wtext-epub-import-open">Open</span>
<span slot="labels" id="wtext-epub-import-replace">Opening this book replaces the document you are editing, and that cannot be undone.</span>
<span slot="labels" id="wtext-epub-import-pick">This book holds several documents. Which one should be opened?</span>
<span slot="labels" id="wtext-epub-import-pick-replace">This book holds several documents. Which one should be opened? The one you pick replaces the document you are editing, and that cannot be undone.</span>
<!-- the settings section (Profile.Config) -->
<span slot="labels" id="wtext-epub-config">Book</span>
<span slot="labels" id="wtext-epub-title">Title</span>
<span slot="labels" id="wtext-epub-author">Author</span>
<span slot="labels" id="wtext-epub-publisher">Publisher</span>
```

The action prompts for the document name (a `MenuInput` seeded with the
book title): the typed string names the document as is — the TOC entry,
the content page's `<title>` — while its `Filename`-sanitized form is
only the download name. It then serializes the whole document through
`EditorCore.Content()` (the same string `&value` persists), re-serializes
the browser's HTML as well-formed XHTML — self-closed voids, XML-safe
entities; an EPUB 3 content document is XML, and `innerHTML` output is not
— packages it with the used styles as a single-page book (`Build`, which
is `BuildBook` with one document), and hands the bytes to the browser as a
download. The book's language is `wings.Locale`
at the moment of the click; title, author and publisher come from the
document's settings (the `epub.*` config section above), with the
constructor's `wtextepub.Config` as their defaults — the stored title is
the book's `dc:title`. Store webfonts the document uses are embedded:
their files join the OCF (woff2 is an EPUB 3.3 core media type) and
their `@font-face` rules the content document, so the book renders the
same faces the editor showed. The document's own properties travel too,
as `wt-cfg-*` head metas of the content document (a reader that does not
know them ignores them) — which is what lets a book come back as the
DOCUMENT it was, not merely as its text.

The same instance declares the other direction, "Import › EPUB" (a
`MenuUpload`, so the widget owns the file picker and the plugin only ever
sees bytes). It opens the book, lists the documents its table of contents
offers, and loads the chosen one through `EditorCore.SetContent`. Two
things can make it a question rather than an act, and they are asked as
one: WHICH document, when the book holds several, and WHETHER to discard
what the editor already holds — a content load clears the undo stack, so
the old document is not coming back. A single-document book loaded into an
empty editor asks nothing. The answer is never remembered: "which chapter"
means nothing in the next book, and remembering "yes, replace" would
silently discard work.

The file is hostile input from an unknown source, so it is bounded before
it is read (the archive's declared unpacked size and entry count, then
each chapter and stylesheet as it is read), and what comes out is not
trusted either: the chapter is handed to `SetContent`, which runs it
through the editor's own policy walker, class-rule validation and property
bounds — the same gate a paste faces. A chapter's linked stylesheets are
followed INSIDE the book (never to the network) and merged into the
document's head, where only rules the class registry accepts survive.

Every rule a book from elsewhere carries — `.title`, `p.haikai`,
`span.dropcaps`, `.chtitle *` — is kept as a **document rule**: its selector
is checked, never interpreted, and travels verbatim into the editor's own
`<style>`, so `<p class="title">` with `.title { font-size: 2em }` is a
paragraph in double size, as its author wrote it. (Up to 0.28 a plain
`.name` rule became a named style instead, whose character half reaches
only spans — and the paragraph lost its font.) The importer says so by
marking the document with an empty style list; the named styles of a book
this editor exported are recognized by the list it carries and come back as
named styles.

Two consequences worth knowing:

- **A book's plain classes are not in the style picker.** They format the
  text and can be inspected, but applying one to new text takes making a
  style of it first — select text that wears it and press ✎, which captures
  the document's rules.
- **A book exported by wings 0.28 or earlier is read as any reader reads
  it.** Those files carry styles as plain `.name` rules with no list, so on
  import they are document rules with CSS meaning: not in the picker, and a
  style that had been applied to part of a paragraph shows on the whole
  paragraph — which is what that file has looked like in every e-reader all
  along. Re-export from the original document to get the new form.

**The browser is what understands selectors.** Matching, specificity,
source order and `!important` are delegated to it rather than
reimplemented here, because it has done them correctly for twenty-five
years and a second implementation would only be a worse one. What makes
carrying a foreign selector safe is where it lands: every wings component
renders inside a shadow root, and CSS in a shadow root cannot escape it,
so a book's `body { … }` never reaches the page around the widget. The
few selectors that *would* reach out — `:host`, `:host-context()`,
`::slotted()`, `::part()` — are refused, along with anything that could
close the rule and open a raw one. Declarations still pass the property
allowlist, so a pseudo-element cannot inject text (`content` is not
allowlisted) and nothing loads a remote resource.

The allowlist covers typography, colour, spacing, borders, pagination and
the flow and box properties a book needs — `float` (a drop cap is a
floated letter, and without it the letter sits on the first line's
baseline), `clear`, `width`/`height` with their min/max, `vertical-align`,
`list-style*`, the counters, grid and `gap`. Two properties are carried
but restricted by VALUE: `display` accepts anything except `none`, since
a document that hides its own text would carry that text, still invisible,
into the next export; and `overflow` accepts `hidden`, `scroll` and
`auto` — the values that contain what overflows — but not `visible`,
which is the initial value and asks for nothing. **`position` and its offsets are refused** —
`position: fixed` resolves against the viewport, so a rule living inside
the editor could cover the application around it. That is the one place
in this list where refusing is about safety rather than about what a book
is for.

What does not survive is reported. At-rules are not carried (`@font-face`
is read by the font path instead, `@import` is a network fetch), and a
rule left with nothing this profile supports is dropped. Losing formatting
in silence is the hardest kind of bug to even notice, so the adoption
keeps its own logger, **`wtext.GCSS`**, verbose by default (level 3) and
independent of `wtext.G` — this one section can explain itself without
raising the noise of the rest. Each refused rule says which selector and
why; a summary closes with how many rules were kept and as what; and a
refused rule that asked for a `font-family` is named explicitly, because
"the font is installed" and "the text ignores it" are otherwise two facts
with nothing connecting them. Turn it down with `wtext.GCSS.Set(1)` to
keep only the summary and the font lead.

On the way back out, the document's rules are re-emitted with the
selectors they came in with, pruned to those that still match something.
An exported sheet is therefore allowed to differ from the imported one by
exactly what the import reported dropping — and by nothing else. What was
refused was refused on purpose and does not reappear; from the second
pass on, the pipeline is the identity.
A font a foreign book embeds is installed **from the book's own file**, as
a font that belongs to that document (`wtext.AddDocumentFontData`,
`WebFont.FromDocument`). A face that was bought, commissioned or simply
never published in a libre catalog has no store copy to ask for, and a book
that loses its face on the way in is not the book any more. What keeps this
from moving a font of unknown license out of one work and into another is
ownership:

- the font leaves the registry, the face picker and the page when the
  editor loads another document;
- it has no store URL, so nothing that travels by reference can carry it —
  a style library file skips it;
- an export embeds it because the document's rules still name the family,
  and the bytes go back exactly as they came — neither subset nor converted
  — with a console line saying the font was returned to its book.

The file is checked by magic number (never by extension or declared media
type) and bounded: `wtext.MaxDocFontFileLen` (2 MiB) per file, and 64 files
per document — a store family alone is several per-script subset files —
which the app may change with `wtext.SetMaxDocFontFaces(n)` (0 closes the
document-font door and leaves the stores open); wings does not parse it — it goes to the browser's
`FontFace` API, whose sanitizer has the last word, and a file the browser
rejects is neither installed nor exported. Its `url()` is resolved against
the stylesheet that declares it and only inside the archive: importing does
not go to the network for a font.

So that a reload does not cost the document its font, the file is kept in
the browser's Origin Private File System under its SHA-256, and the document
remembers a short reference (`wt-cfg-wtdocfont.<id>`: family, descriptors,
checksum) — never the bytes, which would be megabytes of base64 rebuilt on
every keystroke. Nothing is sent to a server. A document opened in a browser
that never held the file keeps its fallback font and says so; exporting it
there says the book goes out without that font.

That store shares the origin's quota with everything else the app keeps in
the browser, so it has a cap of its own — 256 MiB unless the app calls
`wtext.SetDocFontStoreLimit(bytes)` (0 keeps nothing between sessions). When
a write puts the store over the cap it is pruned by a policy the app can
replace with `wtext.SetDocFontPruner`: anything implementing
`DocFontPruner.Prune(files, maxBytes)` and returning the checksums to
delete. The default, `OldestDocFontsFirst`, deletes the least recently used
files and spares the ones a loaded document is using. Whatever a policy
answers is checked — it can only name font files that are in the store, and
a policy that panics deletes nothing. A pruned font is not lost: its book
still carries it, and importing the book again brings it back.

The book's file wins over a store copy of the same family — one already
installed, or one the document remembers by URL, as a book exported from
here does. Whoever built the book chose to carry the bytes, which is what
lets it read the same with no network, and that choice is honoured. An
installed store copy is set aside and comes back when the document leaves;
one arriving while the document is loaded is refused
(`wtext.ErrFontHeldByDocument`).

The stores remain the fallback, asked by family NAME
(`wtext.AddDocumentFont`), for a family whose file cannot be used — an
obfuscated font, as many commercial EPUBs ship, fails the magic number. A
family nobody can provide installs nothing and the text keeps the fallback
its rules name, with a line in the console saying so — the difference
between a fallback and a mystery.

Known limit: the font registry is one per page, so with two `w-text` on the
same page the face picker of one lists the font the other's document
brought.

**Fonts the app supplies — `wtext.AddAppFontData`.** An app that edits a
known kind of work brings its own typography: a book production tool has
the book's faces on hand, licensed by whoever runs it, and wants them in the
editor for every chapter it opens. A document font cannot do that (it
leaves with its document) and a store font exists only if a libre catalog
carries the face. The app hands the bytes over itself:

```go
wtext.AddAppFontData("EB Garamond", []wtext.WebFontSource{
    {Style: "normal", Weight: "400", Data: regular},
    {Style: "italic", Weight: "400", Data: italic},
}, wtext.AppFontOptions{Embed: true}, func(err error) { /* … */ })
// later, if ever:
wtext.RemoveAppFont("EB Garamond")
```

- It serves EVERY document and stays until `RemoveAppFont`; loading
  another document does not touch it (`WebFont.FromApp`).
- It WINS over a store copy and over a document's own file of the same
  family — the app's choice is explicit, a document may come from
  anywhere. A store copy it stands in front of comes back on removal; a
  store font or a document font arriving while it is installed is refused
  (`wtext.ErrFontHeldByApp`), and importing a book that carries the family
  leaves the app's font in place without asking the book's file or the
  stores.
- `AppFontOptions.Embed` decides whether an export may put the files in
  the book. The default is **false — display only** (`WebFont.DisplayOnly`):
  embedding is redistribution, and a license that covers the screen does
  not always cover a book, so it has to be asked for.
- It has no store URL and is never written into a document: a style
  library skips it, no `wt-cfg-*` property remembers it, and wings does
  not keep its bytes in the browser's private store. Keeping them — and
  their license — is the app's business; it had them to begin with.

The bytes get the same vetting as a document's: magic number, a size bound
(`wtext.MaxAppFontFileLen`, the store bound, 8 MiB; at most
`wtext.MaxAppFontFaces` files per family) and the browser's `FontFace`
sanitizer has the last word. The app is trusted with the CHOICE of fonts,
not with their contents — they may well come from a file a user picked.
`wtext.DisableWebFonts()` closes this door too.

**A document's fonts on the app's server — `wtext.SetFontSync`.** A font a
document brought as bytes is kept in the browser's private store, so on
another machine — or after the site data is cleared — that text falls back.
An app with its own server can give such fonts a second home, and only
**encrypted per user**: wings never sends a font anywhere by itself, and
the app never sees one, only opaque blobs under opaque names.

```go
wtext.SetFontSync(mySync, wtext.FontSyncOptions{UserKey: key}) // 32 bytes per user
// mySync implements:
//   Upload(id string, blob []byte, done func(error))
//   Fetch(id string, done func(blob []byte, err error)) // nil blob = not there
```

When a document font is stored, each file is sent once (a record next to
the files remembers what went up, per key). When a document is opened and
a file is not in the store, it is fetched, and kept again. All the crypto
is Go, no browser crypto API: HKDF-SHA256 derives a cipher key and a naming
key from the user's key; a file's id on the server is
HMAC-SHA256(naming key, its SHA-256), so the server cannot tell which font
it holds nor link one font across users; the blob is
XChaCha20-Poly1305 with a random nonce and the id as additional data
(chosen over AES-GCM because Go's AES in wasm indexes tables with the
secret). What comes back is bounded, authenticated, proven against the
SHA-256 the document recorded, and vetted like any document font; a blob
that fails stays missing and the log names the face. Deriving and
protecting the user key is the app's job — wings keeps its derived keys
only while sync is on and zeroes them on `SetFontSync(nil, …)`. Only
document fonts are synced (app fonts are the app's own), and nothing is
synced when the app keeps no document fonts (`SetDocFontStoreLimit(0)`).

**A book of several documents — `wtextepub.BuildBook`.** An app that
organizes documents as a book (chapters, a title page, an appendix)
packages them in one EPUB:

```go
docs := []wtextepub.Document{
    {Name: "Title page", Content: titlePage},          // in the book, not in the TOC
    {Name: "Chapter one", Content: ch1, InTOC: true},  // Content: what core.Content() returns
    {Name: "Chapter two", Content: ch2, InTOC: true},
}
book, err := wtextepub.BuildBook(docs, "pt-BR", wtextepub.Config{
    Title:        "My Book",
    Author:       "Me",
    Identifier:   "urn:isbn:978…",                     // default: a timestamp
    Contributors: []wtextepub.Contributor{{Name: "An Illustrator", Role: "ill"}},
    Cover:        &wtextepub.Resource{Name: "cover.png", MediaType: "image/png", Data: png},
    TOCHeading:   "Contents",
    Fonts:        fonts,
})
```

One content page per document, in the order given, after the cover; `Name`
is the page `<title>` and, with `InTOC`, its table of contents entry
(empty: the book title). Page files are named after the document as ASCII
slugs ("Laços de Família" → `lacos-de-familia.xhtml`), unique regardless of
case and never one of the names the packager writes itself. **Each distinct
stylesheet is written once**, as `style-N.css`, and every document carrying
it links to it: chapters sharing a theme share one file. Fonts are embedded
once for the whole book. The cover travels as a resource of the book, not
in a document — the editor's policy drops `<img>` — and its name must be a
bare file name. Contributor roles are MARC relator codes (`ill`, `cov`,
`edt`, `trl`…). `Open` reads such a book back: its TOC documents are its
chapters, each with its own sheet inlined again.

The
portable half (`Build`, `BuildBook`, `Filename`, `Open`, `Book.Document`) is unit-tested
natively — the tests unzip the output and feed every document to
`encoding/xml` as the well-formedness proof, round-trip a document through
build-and-open, and fuzz the importer against arbitrary bytes.

**Personal style library — `StyleLibrary`.** The styles a user builds up
with `StyleToolbar` belong to the document that holds them; the library is
how they travel to the next one — Word's "styles live in the template",
minus the template. Add the plugin to a profile's menu and it declares two
items, one per direction:

```go
wtext.RegisterProfile("post", wtext.Profile{
    Toolbar: []wtext.ToolbarPlugin{wtext.BasicToolbar{}, wtext.StyleToolbar{}},
    Menu:    []wtext.MenuPlugin{wtext.StyleLibrary{DefaultName: "my-styles"}},
})
```

**Export** (under the standard Export group) prompts for a file name and
downloads every *named* style of the document — the `wt-*` utilities are
wings' own vocabulary, not the user's, so they stay out — as a small,
readable, hand-editable JSON file:

```json
{ "wtstyles": 1,
  "styles": [{"name": "epigraph", "css": "font-style: italic; font-family: \"Lobster\""}],
  "fonts":  [{"family": "Lobster", "url": "https://fonts.googleapis.com/css2?family=Lobster"}] }
```

**Import** (`MenuUpload`, under Import) reads a file back. A library file is
hostile input and is treated as one: it is bounded (256 KiB, 256 styles),
its version must be one this build reads, and **every entry funnels through
the very same gate as a stored document's `<style>`** — `ValidClassName` +
`SanitizeCSS` + the reserved-`wt-` rule — with the same fail-toward-text
rule, so one bad entry poisons only itself while the good ones load
(`ParseStyleLib` is a pure function over bytes, fuzzed). Two invariants
carry the design:

- **Fonts travel as a store REFERENCE, never as bytes and never as an
  `@font-face` rule.** Import re-follows the URL through the hard-coded
  store allowlist, exactly as if the user had just dropped it into the face
  picker — a file cannot smuggle in an origin the list does not carry, and a
  font that fails to load costs the import nothing (the style still imports,
  in its fallback family).
- **Import DEFINES styles; it never APPLIES them.** A library populates the
  picker — what the text wears stays the user's decision.

A name the document already uses is the one thing the plugin will not decide
alone. It returns a **`PendingDecision`** — the general contract for "a
plugin needs an answer": the plugin never touches the DOM, so it *declares*
the question (title, message, what is at stake, the options) and the widget
asks it in a `w-dialog`, with the app's own widgets and the app's own
catalog, then calls `Resume` with the chosen option. The dialog is raised
once per import, listing every colliding name at once, and its "don't ask
again" checkbox stores the PICKED OPTION (in `localStorage`, under the key
the plugin named) — what gets remembered is a policy the widget can apply by
itself, not merely the silence. A remembered answer is re-validated against
the options the plugin declared before it counts: `localStorage` is
user-writable, so what comes out of it is input, not state.

An imported style the user never applies still exists — it sits in the
picker for the next selection. It only lands in the *document* once something
wears it (`Content()` persists the styles the tree uses); the library file is
where an unused style lives.

**Webfonts persist in the document.** A font the USER installs — a store URL
dropped into the face picker, or one that came in with a library file — is
remembered in the document as a `wtfont.<id>` property (a `<meta name="wt-cfg-…">`
in `Content()`'s head, the store URL as its value). Reopening the document
re-installs it through the allowlist, asynchronously: without this the class
rule that NAMES the font (`font-family: "Lobster"`) would come back with no
`@font-face` behind it and the text would silently fall back — the formatting
there, the font gone. Fonts the webdev adds at boot with `AddFont` are not
persisted: the app puts them back on every load anyway.

**Localized toolbar.** Toolbar labels are message ids resolved at render, so
they translate like the rest of your UI. The editor ships built-in English
fallbacks; to localize, provide `<span slot="labels" id="wtext-…">` nodes in
the light DOM (translated in place by `gen_i18n`, exactly like `w-input`'s
error slots) — ids are `wtext-bold`/`wtext-italic`/`wtext-code`/`wtext-block`
and `wtext-block-p`/`-h1`…`-h6`/`-quote`/`-pre`; `FontToolbar` adds
`wtext-font`(+`-default`/`-serif`/`-sans`/`-mono`/`-cursive`), `wtext-size`
(+`-default`) and `wtext-align-left`/`-center`/`-right`/`-justify`;
`StyleToolbar` adds `wtext-style`, `wtext-style-new`, `wtext-style-name`,
`wtext-style-none`, `wtext-ok`, `wtext-cancel`; `CounterToolbar` adds
`wtext-counter`(+`-label`); the side menu adds `wtext-menu`,
`wtext-export`, `wtext-import` and `wtext-config`; `StyleLibrary` adds
`wtext-stylelib-export`(+`-help`), `wtext-stylelib-import`(+`-help`),
`wtext-stylelib-name`, and — for the collision dialog —
`wtext-stylelib-conflict`(+`-msg`), `wtext-stylelib-overwrite`,
`wtext-stylelib-skip` and `wtext-remember` (the "don't ask again" label,
shared by every `PendingDecision`). The stock toolbars'
`Help` ids follow the same `-help` suffix (`wtext-bold-help`,
`wtext-align-left-help`, …), plus `wtext-help`/`wtext-help-title` for the
"?" button and dialog title — the same slot convention translates them.
On a `SetLang` switch the toolbar re-resolves and updates in place.

**Height.** The editing area grows with its text up to
`--wings-text-max-height` (default `70vh`) and scrolls from there, so a long
text does not stretch the page. `--wings-text-height` fixes the height
instead (the area keeps it whether empty or full, and it is also the cap
unless a max is set); `--wings-text-min-height` (default `8rem`) is the
floor. Set them where the editor lives:
`<w-text style="--wings-text-height: 30rem">`, or in the app's stylesheet.

**Theming.** Reads `--wings-text-*` plus the shared surface/text/radius/motion
tokens, and follows the active [Material skin](#material-skins--widget-surface-form)
like the other field widgets. Sub-elements are exposed via `::part()` (`root`,
`label-wrap`, `label`, `required-mark`, `field`, `toolbar`, `editor`,
`feedback`, `helper`, `error`), and the host reflects `[data-focused]`,
`[data-has-value]`, `[data-empty]`, `[data-invalid]`, `[data-form-disabled]`.
Implements `Customizable` with `"Vars"` and `"Design"` parts.

### wings/widget/combobox — Multi-select Combobox

`import _ "github.com/luisfurquim/wings/widget/combobox"`

A multi-select combobox with type-ahead filtering, tag display, and
keyboard support.

```html
<w-combobox
    options='["Alpha","Beta","Gamma"]'
    placeholder="Type to filter..."
    mode="multi"
    @notinlist="on_notinlist"
    @change="on_change">
</w-combobox>
```

**Attributes:**

| Attribute | Description |
|-----------|-------------|
| `options` | JSON array of strings or `[{"label":"...","value":"..."},...]` objects. An optional `"font"` key previews that option in its own typeface (applied as a `style.fontFamily` property assignment — one CSS value, no way to smuggle extra declarations) |
| `placeholder` | Input placeholder text (default: "Type to filter...") |
| `mode` | `"multi"` (default — tag-based multi-select) or `"single"` (replaces previous selection, hides tag display, shows label in the input) |
| `value` | Pre-selected value. In `single` mode this attribute is **authoritative**: if it disagrees with the current selection (e.g. the parent reverts it after the user cancels a confirmation dialog), the visible selection re-syncs to match. The re-sync is silent — `@change` does NOT fire — so a controlled parent can safely roll back without re-entering its own change handler. In `multi` mode `value` only seeds the initial selection. |

**Events (via `@`):**

| Event | Args | Description |
|-------|------|-------------|
| `@notinlist` | typed string | Enter pressed with text not matching any option |
| `@change` | `[]any` of selected items | Selection changed by user action. Programmatic re-sync via `value` does not fire this. |

**Theming.** The combobox reads its colours and metrics from the shared
[`--wings-*` skin tokens](#skins--theming-with---wings--tokens) — `--wings-input-*`
(field), `--wings-list-box-*` / `--wings-list-item-*` (dropdown), `--wings-tiny-element-*`
(tags), `--wings-remover-*` (tag remove button), plus `--wings-radius-*`,
`--wings-shadow-md` and `--wings-transition-fast`. Apply a skin and the combobox
follows; no per-widget theming needed. It also opts into the `glass` skin via
`--wings-surface-blur`/`--wings-surface-saturate` on the dropdown panel.

The "No results" label is rendered via CSS `content: attr(data-i18n)`, so it is
translatable through the normal i18n pipeline.

**Per-instance overrides.** The widget still implements `Customizable` with
`"Vars"` and `"Design"` parts, so a single instance can override CSS without a
skin via `cb.ReplaceCSS("Vars", …)` (see [Customizable Widgets](#customizable-widgets)).

### wings/widget/tabs — Tabbed Container (`w-tabs` / `w-tabbutton` / `w-tab`)

```go
import (
    _ "github.com/luisfurquim/wings/widget/tabs"
    _ "github.com/luisfurquim/wings/widget/tabbutton"
    _ "github.com/luisfurquim/wings/widget/tab"
)
```

`w-tabs` is a **controlled** container: the single source of truth for which
panel is visible is the host's `active` attribute (a `w-tab` `tid`, or a
positional index). Panels are `w-tab` children; the `w-tabbutton` buttons are
*optional sugar*.

**Shape 1 — with buttons (simple tabs).** Co-locate each button with its panel
as direct children (`button, panel, button, panel`). `w-tabs` routes the buttons
into a strip and a click sets `active` for you:

```html
<w-tabs mode="panel">
  <w-tabbutton active>Overview</w-tabbutton>
  <w-tab><h2>Overview</h2>…</w-tab>
  <w-tabbutton>Details</w-tabbutton>
  <w-tab>…</w-tab>
</w-tabs>
```

**Shape 2 — headless (controlled).** Provide *no* `w-tabbutton`. `w-tabs` adds no
chrome and renders its content transparently (passthrough), so your own layout
reaches the panels; drive selection by binding `active`:

```html
<w-tabs mode="detached" active="{{current}}">
  <header>…your own buttons set `current`…</header>
  <w-tab tid="a">…</w-tab>
  <w-tab tid="b">…</w-tab>
</w-tabs>
```

**Modes** (`mode` attribute on `w-tabs`):

| Mode | Layout |
|---|---|
| `panel` (default) | button strip on top (scrolls on overflow), panel below |
| `detached` | same shape, chip-like free-floating buttons, transparent panels |
| `menu` | button column on the left, panel on the right |
| `accordion` | each button is **moved** into its panel to become the native `<summary>`; a `w-tab` marked `active` starts open, then open/close is the platform's job |

**Attributes.** On `w-tabs`: `mode`, `active`. On `w-tabbutton` / `w-tab`:
`tid` (optional identifier for deep-link/programmatic selection — pairing is by
DOM adjacency, so it's not required), `active` (boolean; you may set it on the
initial markup to choose the starting tab), and `mode` (managed — stamped by
`w-tabs`; don't write it yourself).

**Event to parent.** `@change` fires after a user-driven (click/keyboard)
activation; `args[0]` is the selected `tid` (or positional index as a string).
It does **not** fire at init or for programmatic `active` changes.

> Panels keep their DOM across switches (hidden via CSS, not destroyed), so
> input values, scroll position and embedded widgets survive. `w-tabbutton` is a
> deliberately stateless, CSS-only leaf — that's what makes the accordion "move"
> safe. For one-button-to-one-content disclosure, native `<details>` is often
> simpler than `accordion`.

### wings/widget/navbar — Record Navigation Toolbar (`w-navbar`)

```go
import _ "github.com/luisfurquim/wings/widget/navbar"
```

A record-navigation toolbar — first / prev-many / prev / position input / next /
next-many / last — that forwards actions to the parent as triggers. It keeps no
internal state: current position and total are owned by the parent through bound
fields.

```html
<w-navbar
    nav_input="{{cur_record}}"
    total_count="{{record_count}}"
    @first="goFirst"     @prevmany="goPrevPage"
    @prev="goPrev"       @next="goNext"
    @nextmany="goNextPage" @last="goLast"
    @change="onSeek">
</w-navbar>
```

The position input is two-way bound, so typing updates `nav_input`; `@change`
then fires with the new value (`args[0]`), and Enter fires it immediately
without waiting for blur. `w-navbar` implements `Customizable` (`"Vars"` /
`"Design"`).

### wings/widget/dialog — Dialog (`w-dialog`)

```go
import _ "github.com/luisfurquim/wings/widget/dialog"
```

A modal box over a dimmed backdrop. Opening and closing belong to the
parent: put a `?show_…` conditional on the tag and flip the bool.

```html
<w-dialog ?show_save_dialog title="Unsaved changes"
          buttons="save,discard,cancel"
          @save="onSave" @discard="onDiscard" @cancel="onCancel">
  <p>You have unsaved changes.</p>
</w-dialog>
```

`buttons` is the complete, ordered set (`save`, `discard`, `overwrite`,
`cancel`); each fires the matching trigger. **Escape and a click on the
backdrop press Cancel** — the same button, so `@cancel` and any listener on
it run as for a click — and only when the dialog offers one: a dialog
without `cancel` demands an explicit choice. Escape goes to the topmost
dialog, and not at all if something inside already handled it
(`preventDefault`). The box never outgrows the viewport: header and buttons
stay in place and the content scrolls
(`--wings-dialog-viewport-margin`, default 16px).

Its overlay is `position: fixed`, so an ancestor with a non-`none`
`transform`, `filter`, `backdrop-filter` or `contain` captures it — and
`w-tab` sets `backdrop-filter`. A dialog opened from inside such a
container is mounted at `document.body` and its buttons are wired
directly, since triggers resolve by walking up the DOM. `dialog.AnchorTo`
switches a dialog to the anchored mode described under
[`w-text` settings](#wingswidgettext--rich-text-editor-w-text): over one
element's rectangle instead of the whole viewport. `w-dialog` implements
`Customizable` (`"Vars"` / `"Design"`).

### wings/widget/skinswitcher — Skin Picker (`<skin-switcher>`)

```go
import _ "github.com/luisfurquim/wings/widget/skinswitcher"
```

A drop-in UI for the [skin system](#skins--theming-with---wings--tokens): one
checkbox per registered skin (so the user can stack a focused skin like `glass`
on top of a complete theme). It detects conflicts via the category bitmasks and,
on selecting a conflicting skin, auto-replaces the colliding active skin rather
than blocking. It registers an `OnSkinChange` hook so its UI stays in sync with
programmatic `ApplySkin` / `DeactivateSkin` calls. Just drop `<skin-switcher>`
into your markup.

### wings/widget/test — In-web Test Harness (`w-test`)

```go
import _ "github.com/luisfurquim/wings/widget/test"
```

Wrap any prana widget (the *subject*) in `<w-test>` to get an in-web integration
test: it stamps the [`@all`](#catch-all-event-channels-all--else) spy channel on
the subject to capture every event it fires, renders a live event log, and shows
a ⏳/✅/❌ seal. This complements the testing tripod — unit tests for pure logic,
`<w-test>` for DOM integration, the human eye for aesthetics — and the tests are
visible to everyone, right next to the thing they exercise.

```html
<w-test title="Counter fires changed"
        expect="Typing a new count should fire the changed event"
        check="countChanged">
    <count-input value="{{count}}"></count-input>
</w-test>
```

The assertion is a Go function registered by name (mirroring `RegisterSkin`),
run on mount, after every captured event, and on the **Re-run** button:

```go
wings.RegisterCheck("countChanged", func(ctx wings.CheckCtx) (bool, string) {
    for _, e := range ctx.Events {
        if e.Name == "changed" {
            return true, "saw changed"
        }
    }
    return false, "no changed event yet"
})
```

A `CheckFunc` receives a `CheckCtx{Subject, Dom, Events}` — the wrapped element,
a node to query, and the ordered event log — and returns `(pass bool, detail
string)`. With **no `check=` attribute** the test is manual: the seal is a
human-toggled ✅/❌ for purely visual checks (e.g. skin aesthetics). The host
carries `data-wtest-state="pending|pass|fail"`, so a later headless runner
(Playwright) can scrape seals without re-deriving them. The widget's own chrome
("Events", "Re-run") is in English.

### wings/widget/testreport — Module Self-tests (`Testable()` + `w-test-report`)

```go
import _ "github.com/luisfurquim/wings/widget/testreport"
```

Instead of (or alongside) hand-wiring `<w-test>` cards, a module can **declare its
own integration tests** by implementing the optional `Testabler` interface:

```go
type Testabler interface {
    Testable() map[string]wings.CheckFunc
}
```

The runtime discovers them **per live instance**: when an element whose module
implements `Testabler` mounts, its checks are registered against that element;
they are dropped when it disconnects. Each check sees a `CheckCtx` whose
`Subject`/`Dom` are the live element (`Events` is empty — event-stream
assertions belong in a `<w-test>` wrapper, which spies via `@all`).

Declare `Testable()` in a file gated by the **`wings_test` build tag** so the
tests compile only into test builds, never production:

```go
//go:build js && wasm && wings_test

func (w *CountInput) Testable() map[string]wings.CheckFunc {
    return map[string]wings.CheckFunc{
        "renders-number-input": func(ctx wings.CheckCtx) (bool, string) {
            inputs := dom.Query(ctx.Subject.Get("shadowRoot"), "#ci-inp")
            if len(inputs) == 0 {
                return false, "no #ci-inp rendered"
            }
            return true, "number input present"
        },
    }
}
```

Drop `<w-test-report>` into your markup; its button collects the **whole page's
test result** (`wings.RunReport()`) — every `<w-test>` card *including the
human-judged visual ones, in whatever state the tester left them*, plus every
`Testable()` check — shows it as JSON, and fires a `report` event carrying that
JSON:

```html
<w-test-report @report="on_report"></w-test-report>
```

Each entry is `{kind, label, state, detail}`, where `kind` is `"w-test"` or
`"testable"` and `state` is `"pass"`, `"fail"`, or `"pending"`. So a tester runs
the whole page, judges the visual cards by eye, and delivers one report of what
passed and what failed with a single click — no hand-written "these 100 of 500
failed".

**Transport is your call.** WINGS only *produces* the report — sending it to a
server, writing it to a file, or diffing it in CI is the app's decision, handled
in your `@report` handler. WINGS implements none of that.

To test **everything**, don't ask the framework to enumerate widgets — that is a
composition concern. Build a throwaway test app that imports and mounts all your
modules *flat* (no app hierarchy), compile it with `-tags wings_test`, and open
it only in your dev/CI pipeline — never publish it.

## Internationalization (i18n)

WINGS ships with an end-to-end i18n pipeline: a build-time extractor that
rewrites HTML templates with stable numeric indices, a per-language catalog
loaded at runtime by a zero-config package, a GUI editor for translators,
and (optional) morphological dictionaries used to pre-fill plural/gender
flexions from a Unitex DELAF source.

### Pipeline Overview

```
            ┌────────────────────────────┐
            │ *.html (mod/**)            │  ── templates with natural text
            └────────────┬───────────────┘     (text nodes + translatable
                         │                      attributes like title, alt,
                         │   cmd/gen_i18n       placeholder, aria-label) +
                         ▼                      flex blocks {{@g %c ~w ...}}
            ┌────────────────────────────────────────────────┐
            │ *.i18n.html                                    │
            │ i18n/<deflang>.json                            │  ── text catalog
            │ i18n/<deflang>.inflections.json  (if any flex) │  ── gender×CLDR
            └────────────┬───────────────────────────────────┘
                         │
              translator ▼ (helpers/wlate GUI — Texto + Inflexões tabs)
            ┌────────────────────────────────────────────────┐
            │ i18n/<lang>.json + <lang>.inflections.json     │
            └────────────┬───────────────────────────────────┘
                         │   runtime
                         ▼
            ┌────────────────────────────┐
            │ wi18n (WASM, side-effect)  │  ── fetches both JSONs in parallel,
            │ wings.Printer   = lookup  │     installs Printer (text index →
            │ wings.SynPrinter = flex   │     string) and SynPrinter (flex
            └────────────────────────────┘     block → locale-correct form)

   ┌──────────────────────────────────────────────────────────────┐
   │ Optional: cmd/dictbuild self-fetches the Unitex DELAF for a  │
   │ locale (gh:UnitexGramLab/unitex-lingua + auto-built          │
   │ UnitexToolLogger from gh:UnitexGramLab/unitex-core) and      │
   │ emits <lang>.db (gob) used by gen_i18n to pre-fill flexions. │
   │ cmd/dictlookup is a CLI inspector for that .db.              │
   └──────────────────────────────────────────────────────────────┘
```

The runtime side is intentionally tiny: a TextNode whose content is a
decimal number gets replaced by `table[n]` when the catalog is loaded, and
left untouched otherwise — so dynamic text produced via `{{expression}}`
passes through unchanged. The same lookup applies to values of the
attributes listed in `wings.TranslatableAttrs` (default: `title`,
`placeholder`, `alt`, `aria-label`, `data-i18n`, plus `label`, `helper`,
`error` — the human-text attributes of the `w-input` widget).

For plurals and gender agreement — cases where a single translation string
cannot reflect the target locale's grammar — WINGS ships a parallel
pipeline keyed on inline **flex sigils** (`@var`/`%var`/`~word`/`#N`). See
[Flexion — Plurals & Gender (SynPrinter)](#flexion--plurals--gender-synprinter)
below for the full syntax and catalog format.

### wings/wi18n — Runtime Lookup

`import _ "github.com/luisfurquim/wings/wi18n"` — side-effect import only.

On `init()`, `wi18n`:

1. Detects the browser language from `navigator.languages[0]`, falling back
   to `navigator.language`, then `en-US`.
2. Sets `<html lang="…">` accordingly.
3. Registers itself on `wings.InitWG` so `wings.Main()` waits for the
   catalog to load before defining custom elements.
4. Fetches `<BasePath><lang>.json` (with fallback chain: full tag → base
   language → `en-US`) relative to the current page. `BasePath` defaults to
   `i18n/`; apps that ship their own catalog next to the project's catalog
   call `wi18n.SetBasePath("<dir>/")` from an `init()` that runs after
   `wi18n`'s (see the wlate self-i18n setup below for a concrete example).
5. Decodes the JSON as a `[]wi18n.Entry` array (see schema below); builds
   the lookup table from each entry's `content` field.
6. Replaces `wings.Printer` with a function that parses the TextNode
   content (or attribute value, when the attribute is in
   `wings.TranslatableAttrs`) as a decimal index and returns `table[idx]`.
   Entries whose `content` is empty fall back to rendering the raw index —
   a deliberate visual signal for missing translations.

If no catalog can be loaded, `wings.Printer` stays as the default `ByPass`
and TextNodes render their raw numeric indices.

The bundle loaded at init is also stashed in an in-memory cache keyed by
the requested tag, so the first call to `wi18n.SetLang(<initial-lang>)`
later in the session is a cache hit (no re-fetch). See [Runtime Locale
Switching (SetLang)](#runtime-locale-switching-setlang) below.

```go
// Usage: import for side effects, that's it.
import (
    "github.com/luisfurquim/wings"
    _ "github.com/luisfurquim/wings/wi18n"
    _ "myapp/mod/mywidget"
)

func main() { wings.Main() }

// Optional: read the selected language tag
lang := wi18n.Lang()
```

**Catalog schema.** The catalog is split across two parallel files: a
browser-side data file and a server-side metadata file.

`i18n/<lang>.json` — shipped to the browser:

```json
[
  { "content": "Dashboard", "revised": true },
  { "content": "", "revised": false, "source": "llm:gemma4" }
]
```

`i18n/<lang>.meta.json` — server-only, same length, parallel-indexed:

```json
[
  { "context": "mywidget/mywidget.html:7:42",
    "ctxdetail": "a@mywidget/mywidget.html:7:42<br/>h2@mywidget/mywidget.html:65:17" },
  { "context": "mywidget/mywidget.html:9:5",
    "ctxdetail": "p@mywidget/mywidget.html:9:5" }
]
```

- `content` — source string for the default language; translation for every
  other language. Empty means "not translated yet".
- `revised` — translator-maintained flag, flipped in the wlate GUI once a
  human has reviewed the entry. Preserved across `gen_i18n` runs when the
  underlying source string has not changed.
- `source` — optional provenance tag, set automatically when the entry was
  pre-filled (e.g. `"llm:gemma4"`, `"dict:unitex-lingua"`). Displayed as a
  badge in wlate so translators know which entries need human review.
- `context` (meta) — first occurrence as `<path>:<line>:<col>` (forward
  slashes on every OS).
- `ctxdetail` (meta) — every occurrence joined by `<br/>`, each formatted as
  `<tag>@<path>:<line>:<col>`. For attribute values the tag is written as
  `<element>[<attr>]` (e.g., `button[title]`).

### Runtime Locale Switching (SetLang)

Once the page has loaded, applications can switch the active locale on
the fly without reloading the page or rebuilding the DOM. Form input,
list contents, scroll position and component state survive the switch —
only the bindings driven by `Printer` / `SynPrinter` / `FmtPrinter` are
refreshed in place.

```go
import "github.com/luisfurquim/wings/wi18n"

// from a click handler, language picker, etc.
wi18n.SetLang("en-US", func(err error) {
    if err != nil {
        // No catalog available for "en-US" or any of its fallbacks.
        return
    }
    // Locale switch is complete; wings.Locale is now "en-US"
    // and every visible custom element has been re-translated.
})
```

`SetLang(tag, done)` always runs in a goroutine and returns immediately;
this is mandatory because the catalog fetch goes through the JS event
loop, and a synchronous wait inside an event handler would deadlock the
very `fetch().then` callback we are awaiting. The optional `done`
callback fires (also from the goroutine) once the switch completes or
fails. Pass `nil` if you do not need notification.

**How it works:**

- The first call to a given tag fetches `<BasePath><lang>.json` (and
  `<lang>.inflections.json`, if any), parses it, and caches the resulting
  bundle keyed by the requested tag. Subsequent calls to the same tag
  reuse the cache, so toggling between languages does not re-fetch.
- The active text and inflection tables are atomically swapped, then
  `wings.Locale` and `<html lang="…">` are updated.
- Every live custom-element instance is then walked: each text node and
  attribute that the constructor stashed (via `_wi18nSrc` /
  `_wi18nAttr_*` JS expandos on the node) is re-translated, the new
  binding string is re-parsed, and the affected `PranaState` is
  re-synced. Existing `*items:i` clones, conditional state, two-way
  bindings and timer goroutines are preserved.

**Limitation — placeholder *set*, not order.** Translations may freely
**reorder** `{{...}}` placeholders to match the target language's word order.
A mixed text node (words *and* placeholders) is indexed **whole, with its
`{{...}}` inline**, so the catalog string for

```text
pt-BR:  O usuário {{nome}} comprou {{produto}}
```

is translated as a single unit and the placeholders can move anywhere:

```text
ja:     {{produto}} を {{nome}} が購入しました
```

At construction and on every `SetLang`, the runtime sets the node to
`Printer(index)` (the translated string) **and then re-parses it for
bindings**, so any permutation of the *same* placeholders binds correctly —
word-order differences (SVO → SOV, etc.) are fully supported.

What the `SetLang` walker does **not** do is create or destroy `DOMRefNode`s
on the fly: if a translation *adds* a `{{...}}` placeholder that was **absent**
from the source-language string, or *removes* one, that delta may render as
raw text. In short: keep the *set* of placeholders identical across locales;
their *order* is free.

**Performance caches.** Two memoisation layers sit underneath the
runtime so the per-switch cost stays low even for large pages:

- *Intl instance cache* (`wings/wi18n/intl_cache.go`).
  `Intl.NumberFormat` / `Intl.DateTimeFormat` instances are expensive to
  construct (each one parses CLDR locale data behind the syscall/js
  boundary) and essentially free to call. They are cached keyed by
  `(locale, options)` and reused across `SetLang` calls — so toggling
  back to a previous locale always hits warm formatters.
- *Parsed-template cache* (`wings/parse_cache.go`). The re-bind walker
  memoises `expr.ParseText` by its input string. Many instances of the
  same custom element produce identical translated strings, so the parse
  cost is paid once per unique `(locale, source string)` pair instead of
  once per node.

Neither cache is invalidated on `SetLang`: both are keyed on values
that stay stable for the lifetime of the catalog.

**Worked example.** The `live-demo/` directory at the repository root
ships a single tabbed application that exercises every feature
described in this README — including a locale switcher in the header
that demonstrates `SetLang` simultaneously refreshing the basics, flex,
fmt and i18n tabs across pt-BR / en-US / es-AR.

### cmd/gen_i18n — Build-time Extractor

```
go run github.com/luisfurquim/wings/cmd/gen_i18n \
    --path ./mod \
    --deflang pt-BR
```

What it does:

- Walks the directory tree, processes every `*.html` (skips files already
  ending in `.i18n.html`).
- For each HTML file, parses the DOM, extracts the natural text from every
  `TextNode` and the value of each element attribute whose name is in the
  translatable attribute set (see flags below), inserts the string into a shared
  trie keyed by an octal hash of the text, and replaces the node content
  (or attribute value) with the trie's decimal index.
- **Leaves runtime placeholders verbatim.** A text node (or attribute value)
  that is *only* `{{…}}` bindings plus whitespace — e.g. `{{count}}`,
  `{{%price}}`, `{{%dist:km}}` — carries no words to translate, so it is left
  untouched and never assigned a catalog index. This keeps the catalog clean
  and prevents non-deflang locales from rendering a bare index where the
  binding should be. (Flex blocks such as `{{@g %c …}}` are the deliberate
  exception: they *are* extracted — see Flex-block extraction below.)
- Skips any element (and its subtree) marked `translate="no"` — see
  [Opting out](#opting-out-translateno) below.
- Writes `<file>.i18n.html` next to each source template. Embed these at
  compile time via `//go:embed` instead of the original HTML. (Note: the
  parser emits a wrapping `<html><head></head><body>…</body></html>` — this is
  harmless; the framework sets the template via `<template>.innerHTML`, which
  dissolves those wrappers and keeps the fragment.)
- Writes two parallel files per language: `i18n/<lang>.json` (browser
  bundle — `content`, `revised`, optional `source`) and
  `i18n/<lang>.meta.json` (server-only — `context`, `ctxdetail`). The
  deflang `.json` has `content` set to the source string for every entry;
  other `<lang>.json` files are remapped in place across runs by the
  change-detection pass below.
- **Preserves translations across source edits.** Each run aligns the new
  source order against the committed deflang catalog (no side-car database —
  the JSON *is* the record). A source string still present is matched exactly
  regardless of where it moved, so its translation and `revised` flag carry
  over verbatim; a string that was *edited* is matched to its closest previous
  version (Levenshtein similarity, scoped between the surrounding unchanged
  anchors) and its old translation is reused but flagged `revised=false` for
  re-review; genuinely new strings start empty and disappeared ones are dropped.
- Validates `--deflang` as a BCP 47 tag via `golang.org/x/text/language`
  (falls back to `en-US` on invalid input).
- If legacy `<lang>.csv` files exist without a corresponding `<lang>.json`,
  they are converted once (the legacy `!` marker, if present, is stripped).
  This is a one-shot migration; CSV is no longer the on-disk format.

**Translatable-attribute flags.** Attributes like `title`, `placeholder`,
`alt`, `aria-label`, and `data-i18n` carry user-visible text just like text
nodes do, and so do the `label`/`helper`/`error` attributes of the built-in
`w-input`. `gen_i18n` extracts the values of the following attributes by
default:

```
title, placeholder, alt, aria-label, data-i18n, label, helper, error
```

**CSS `content:` via `data-i18n`.** CSS pseudo-elements (`::before` /
`::after`) can render translatable text without any CSS-level i18n
machinery. Declare the CSS once:

```css
.breadcrumb::before { content: attr(data-i18n); }
```

Then put the source text on the element as `data-i18n`:

```html
<span class="breadcrumb" data-i18n="Início"></span>
```

`gen_i18n` assigns a catalog index to the attribute value exactly as it
does for text nodes; the runtime `Printer` translates it at construction
time and again on every `SetLang()` call; the browser picks it up through
the standard CSS `attr()` function. No CSS parsing, no custom properties,
no extra runtime code.

Three flags tune this set:

| Flag | Effect |
|---|---|
| `--attrs <list>` | Replaces the default list entirely. Comma-separated, case-insensitive. |
| `--add-attrs <list>` | Appends to the active list (default, or whatever `--attrs` produced). |
| `--no-attrs <list>` | Removes from the active list after additions, so it can also drop defaults. |

In `ctxdetail`, attribute occurrences are distinguished from text-node
occurrences by the tag format: `button[title]@path:line:col` vs.
`button@path:line:col`.

#### Opting out (`translate="no"`)

`gen_i18n` honors the standard HTML
[`translate`](https://developer.mozilla.org/docs/Web/HTML/Global_attributes/translate)
attribute. An element marked `translate="no"` — and everything inside it — is
excluded from extraction (both text nodes and translatable attributes); a
nested `translate="yes"` re-enables it. The attribute is **build-time only**:
the wi18n runtime ignores it and still substitutes any numeric index it finds,
so a node can hold a *literal* index under `translate="no"` and still render
live.

Use it for content that must stay verbatim regardless of locale:

```html
<!-- Language autonyms never translate (each shows in its own language) -->
<select translate="no">
  <option value="pt-BR">Português</option>
  <option value="en-US">English</option>
  <option value="es-AR">Español</option>
</select>

<!-- Verbatim prose (e.g. an English API demo) kept out of the catalog -->
<div class="api-notes" translate="no"> … </div>
```

The combination — build-time skip + runtime substitution — also enables a
self-referential demo: a table whose cells contain literal catalog indices
under `translate="no"` won't be re-indexed by `gen_i18n`, yet the runtime
renders each index live (the live-demo's "Tradução" tab does exactly this).

**Runtime mirror.** At runtime, `wings.TranslatableAttrs` controls which
attributes the engine passes through `Printer`. Its default matches the
default `gen_i18n` set, and **must mirror** whatever flags produced the
catalog, otherwise attribute values render as raw decimal indices:

```go
// Option 1: assign a fresh slice (full override)
wings.TranslatableAttrs = []string{"title", "placeholder"}

// Option 2: incremental — safe with other packages that may also tweak it
wings.AddTranslatableAttrs("data-tip", "aria-placeholder")
wings.RemoveTranslatableAttrs("title")
```

The helpers are case-insensitive, trim whitespace, and skip duplicates.
Both the assignment and the helper calls must run before `wings.Main()`
finishes initialization (an `init()` in `package main` is the canonical
spot).

**Flex-block extraction.** In the same pass, `gen_i18n` scans every `{{...}}`
binding for flex sigils (`@`/`%`/`~`/`#N` — see next section). Each distinct
block is assigned a numeric rule index, rewritten to its canonical `{{@g %c
~word #N}}` form in the `.i18n.html`, and emitted as a row in
`i18n/<deflang>.inflections.json` (with a parallel `.inflections.meta.json`
holding `context`/`ctxdetail`). Translator-maintained `<lang>.inflections.json`
files are remapped in place across runs, same as the text catalog.

**Auto-fill flags.**

| Flag | Effect |
|---|---|
| `--auto-flex` | Consult per-language dictionaries (`.db` files built by `cmd/dictbuild`) to auto-fill empty inflection cells. Output is tagged `source: "dict:unitex-lingua"` and flagged for human review. |
| `--dict-dir <dir>` | Directory holding `<lang>.db` files. Default: `cmd/gen_i18n/dicts` under the WINGS module. |
| `--auto-translate` | Use the LLM/MT backend configured in `gen_i18n.json` to pre-fill text and flex entries that the dictionary pass could not fill. All LLM output is tagged with the model name and flagged `revised: false` for human review. |

**Degenerate-deflang lint.** When the deflang has no gender axis (e.g. `en-US`)
but at least one target locale does (e.g. `pt-BR`), any flex block missing
`@var` would collapse every row into a single gender column — leaving the
gendered locale's translator with no way to supply masculine/feminine forms.
`gen_i18n` emits a `lint:` warning on stderr pointing at the first occurrence
of each such block, so the webdev can add the `@<var>` sigil before shipping.

### Flexion — Plurals & Gender (SynPrinter)

Text catalogs work when one source string maps to exactly one translated
string. They break down for grammars that inflect: English "1 student / 2
students" has two forms, Portuguese "1 aluno aprovado / 2 alunos aprovados
/ 1 aluna aprovada / 2 alunas aprovadas" has four, and Arabic has six CLDR
plural categories per gender. WINGS's flex pipeline handles this by making
the grammar-shaping variables visible to the runtime via inline **sigils**.

**The sigils *are* selectors, not just morphology.** `@var` selects a row by
gender — exactly what Fluent expresses as
`{ $gender -> [male] … [female] … *[other] … }` — and `%var` selects the
CLDR plural category for the count. The per-cell table (`m.one`, `f.other`,
…) is the variant set those selectors choose from, so contextual selection
by gender and number is a first-class feature, not a side effect. What WINGS
adds on top is optional **morphological auto-fill**: `gen_i18n --auto-flex`
pre-populates those cells from Unitex DELAF dictionaries (see
[cmd/dictbuild](#cmddictbuild--cmddictlookup--flexion-dictionaries)), so a
translator reviews suggestions instead of hand-writing every gender×number
form.

**Template syntax.** Inside a `{{...}}` binding, four sigils signal a flex
block (as opposed to a plain reference):

| Sigil | Role | Example |
|---|---|---|
| `@var` | Gender axis — value is the row key (e.g. `"m"`, `"f"`). Not emitted into the rendered string. | `{{@genero ...}}` |
| `%var` | Count axis — value is the integer count. Emitted at its position in the rule (`{n}` placeholder inside cells). | `{{%qt ...}}` |
| `~word` | Flex marker — a lemma that will be inflected by the translator. Consumed at build time only (gen_i18n uses it to suggest default forms from `<lang>.db`). | `{{... ~aluno ~aprovado}}` |
| `#N` | Rule index — injected by `gen_i18n` during rewriting; the webdev does **not** write this by hand. | `{{@genero %qt ~aluno #42}}` |

**Path-based variables.** Both `@var` and `%var` accept full reference
paths — useful when the axis lives inside a struct or array element:

```html
<!-- Gender from a user record, count from the current cart line -->
<p>{{ @user.gender %cart[idx].qty ~aluno aprovado }}</p>
```

The resolver falls back to the cheap single-level lookup for bare names
(`@genero`, `%qt`) and routes path-bearing sigils through `wings.Solve`
against the live data context.

**Order matters inside the block.** `%var` emits the count value where it
appears in the rule, so placement controls the output. For "os 10 alunos"
write `~o %qt ~aluno` — placing `%qt` between the article and the noun. A
verb that agrees with number must carry its own `~` (e.g. `~ganhou`);
omitting it leaves a singular verb glued to a plural subject.

**Catalog schema.** Like the text catalog, the inflections catalog is split
across two parallel files.

`i18n/<lang>.inflections.json` — shipped to the browser:

```json
[
  {
    "label":   "o {n} aluno aprovado ganhou uma bolsa",
    "revised": false,
    "cells": {
      "m.one":   "o {n} aluno aprovado ganhou uma bolsa",
      "m.other": "os {n} alunos aprovados ganharam uma bolsa",
      "f.one":   "a {n} aluna aprovada ganhou uma bolsa",
      "f.other": "as {n} alunas aprovadas ganharam uma bolsa"
    },
    "sources": {
      "m.one": "dict:unitex-lingua",
      "f.one": "llm:gemma4"
    }
  }
]
```

`i18n/<lang>.inflections.meta.json` — server-only, parallel-indexed:

```json
[
  {
    "context":   "pages/result.html:12:8",
    "ctxdetail": "caption@pages/result.html:12:8"
  }
]
```

- `label` — translator-facing stem (the non-sigil tokens from the original
  block), used as a visible placeholder when no matching cell is found.
- `cells` — map keyed by `<gender>.<cldr-category>`. CLDR categories vary
  per locale (`zero`, `one`, `two`, `few`, `many`, `other`). Locales without
  a gender axis use a single empty-string gender key (`.one`, `.other`).
  `{n}` inside a cell is replaced by the numeric count at render time.
- `revised` — same semantics as the text catalog flag.
- `sources` — optional per-cell provenance map (same tag format as `source`
  in the text catalog). Omitted when empty.
- `context` / `ctxdetail` (meta) — same format as the text `.meta.json`.

**Runtime behavior.** When `wi18n` is imported, it fetches
`<lang>.inflections.json` in parallel with the main text catalog and
installs `wings.SynPrinter` — a second printer hook invoked by the syncer
on every flex block. `SynPrinter` resolves the gender and count variables
from the live data context, computes the CLDR plural category for the
current locale, and looks up `cells["<gender>.<cat>"]`.

The fallback chain handles sparse catalogs:

1. Explicit `<gender>.zero` wins when count is exactly 0 (useful in pt-BR
   where CLDR folds 0 into `one`).
2. Empty `zero` cell → try `<gender>.one`.
3. Any other empty cell → try `<gender>.other`.
4. Still empty → render the rule `Label` (the translator-facing stem) as a
   visible placeholder, rather than blank.

Without `wi18n` loaded, the default `wings.NoFlexSynPrinter` renders the
rule index as `#N` — missing inflection support stays obvious on the page
instead of silently dropping content.

### Programmable Flex — Custom Inflection Engines (CustomFlex)

The built-in `@`/`%` selectors plus dictionary auto-fill cover gender and number
out of the box, zero-config. When an app needs inflection the catalog can't
express — a remote morphology service, a domain-specific declension, a language
the dictionaries don't cover — it can supply its **own** engine. The principle:
WINGS shapes flexion at build time and integrates it at runtime; *implementing*
the inflection becomes the app's responsibility. With no engine available the raw
lemma is emitted (visible, not a silent drop) — by design.

**Additional sigils.** Three sigils extend the block grammar for custom engines:

| Sigil | Role |
|---|---|
| `*var` | A **CustomFlex engine** — a candidate to inflect the block's lemmas, elected by `Priority()`. May also act as a selector. |
| `$var` | A **dynamic value emitted verbatim** (not inflected) — e.g. a proper name interleaved in the sentence. Also exposed to the engine as a selector. |
| `~$var` | A **dynamic value to be inflected** — a `~word` whose text arrives at runtime. |

`~` means "inflect this", `$` means "dynamic value", `*` means "engine" — they're
orthogonal (`~$var` = `~` + `$var`). The engine is always `*` (a `$` value is pure
data and can't be a motor). Blocks must not be nested.

**The contract** (core `wings` package):

```go
type CustomFlex interface {
    // Flex returns the inflected form of word given the context. Selector
    // order is not guaranteed — identify by Name/Sigil, never by position.
    Flex(word string, selectors ...FlexSelector) (string, error)
    String() string // text this token emits at its position ("" = selector only)
}
type Prioritized interface { Priority() uint } // optional; absent ⇒ 0
type FlexSelector struct { Sigil byte; Name string; Value any }
```

**Engine election (one per block).** Candidates are the `*var` / `~$var` values
that implement `CustomFlex`; the highest `Priority()` wins and the others become
selectors passed to it. `@gender` / `%count` are selectors, never candidates. The
built-in catalog is the implicit engine, used only when there is no custom
candidate — so the zero-config path is unchanged. A tie between user candidates is
an error: it logs and falls back to emitting the raw lemmas.

**Build-time split.** `gen_i18n` keys the catalog format on the sigils it sees. A
block with only `@`/`%`/`~word` keeps the per-cell phrase catalog above. A block
carrying `*`/`~$` is split into locale-invariant **control** metadata (the
`@gender` / `%count` bindings, the `*engine`, the `#N` index) and a per-locale
**content** template (literal text + `$var`/`~$var`/`~word` + the count position)
that translators reorder freely — whitespace is preserved token-by-token, so a
space-free script like Japanese composes correctly.

**Async engines (the critical pattern).** `Flex` is synchronous and runs inside
the render epoch — it must not block on `fetch` (the same deadlock class as
`SetLang`). For a remote source: return the **cached** form; on a miss return a
**placeholder** (the raw value) and start the request in a goroutine; when it
resolves, populate the cache and re-trigger the render (`obj.This.Set`). The live
demo's `RemoteFlexer` demonstrates this end to end.

**Failure modes** — all visible, never silent: a tie between user engines, a
`~$var` left to the catalog-default engine (which has no runtime form for it), or
a `Flex` that returns an error each emit the raw value and log. `gen_i18n` emits a
soft `lint:` note when it sees `~$` without a `*` in a block.

#### By example — built-in vs custom

The live demo runs both kinds of block side by side. Comparing them shows where
each one keeps its inflection knowledge.

**Built-in (catalog-backed).** Gender and number, looked up from a table:

```html
<p>{{ @gender %qt #0 }}</p>
```

```go
// The component supplies only the *values* the selectors read:
func (w *Demo) InitData() map[string]any {
    return map[string]any{"gender": "f", "qt": 2}
}
```

There is **no inflection code**. A translator fills the per-cell table
(`m.one`, `m.other`, `f.one`, `f.other`, …) in `<lang>.inflections.json` —
optionally pre-filled by `gen_i18n --auto-flex` from dictionaries — and at runtime
WINGS picks the cell by gender + CLDR plural category. The forms exist **at build
time**; runtime is an indexed lookup.

**Custom (engine-backed).** A lemma chosen at runtime, inflected by your code:

```html
<p>{{ %qt *flexer ~$produto }}</p>
```

```go
// A minimal synchronous engine: pluralise Portuguese by appending "s".
type PtPluralizer struct{}

func (PtPluralizer) String() string { return "" } // contributes no text of its own

func (PtPluralizer) Flex(word string, sel ...wings.FlexSelector) (string, error) {
    n := 1
    for _, s := range sel {
        if s.Sigil == '%' { // the count axis, arriving from %qt
            if v, ok := s.Value.(int); ok {
                n = v
            }
        }
    }
    if n == 1 {
        return word, nil
    }
    return word + "s", nil // toy rule — a real engine would handle irregulars
}

// Optionally implement Priority() uint to outrank other engines / the catalog.

func (w *Demo) InitData() map[string]any {
    return map[string]any{
        "qt":      1,
        "produto": "maçã",         // dynamic: e.g. bound to a <select>
        "flexer":  PtPluralizer{},  // the *flexer engine
    }
}
```

Here `~$produto` is a lemma whose **text is dynamic** (the user picks it from a
dropdown), so it cannot live in a build-time catalog; `*flexer` inflects it at
runtime, and `%qt` is handed to the engine as a selector.

| | Built-in (`@`/`%` + `~word`) | Custom (`*engine` + `~$var`) |
|---|---|---|
| Who provides the forms | translator (catalog cells) + optional dict auto-fill | app developer (engine code) |
| When | build time → indexed lookup at runtime | runtime |
| Best for | fixed phrases, known lemmas, gender/number | dynamic lemmas, remote services, rules a table can't hold |
| When absent | renders the `Label` stem | renders the raw value |

The engine above is synchronous. For a backend-driven engine — where `Flex`
cannot block on the network — see the demo's
[`RemoteFlexer`](live-demo/mod/tabs/flex/remoteflexer.go): it returns the raw word
as a placeholder on a cache miss, fetches in a goroutine, and re-runs the render
(`obj.This.Set`) once the form arrives.

#### Arbitrary selection (coming from Fluent)

Selection in a flex block is not limited to gender and number. Every participant
is handed to the engine as a `FlexSelector`, so an engine can branch on an
**arbitrary** key — the role Fluent gives an arbitrary selector:

```properties
# Fluent
shortcut = { $platform ->
    [macos]  ⌘ + C
   *[other]  Ctrl + C
}
```

In WINGS that selection lives in a CustomFlex engine. The variants can be a plain
JSON table — shaped like the Fluent selector above, though an engine is free to
store its data however it likes:

```json
{ "copy": { "macos": "⌘ + C", "*": "Ctrl + C" } }
```

```go
type Shortcuts struct{ table map[string]map[string]string }

func (s Shortcuts) String() string { return "" }
func (s Shortcuts) Priority() uint  { return 10 }

func (s Shortcuts) Flex(word string, sel ...wings.FlexSelector) (string, error) {
    platform := "*"
    for _, sl := range sel {
        if sl.Sigil == '$' && sl.Name == "platform" { // the $platform selector
            if p, ok := sl.Value.(string); ok && p != "" {
                platform = p
            }
        }
    }
    if v, ok := s.table[word][platform]; ok {
        return v, nil
    }
    return s.table[word]["*"], nil
}
```

```html
<p>{{ *help Copy on $platform uses ~$action }}</p>
```

With `"platform": "macos"`, `"action": "copy"`, `"help": myShortcuts` this renders
**"Copy on macos uses ⌘ + C"**. Note that `$platform` plays two roles at once (like
`%count`): it is **emitted** in the sentence *and* handed to the engine as a
selector. The surrounding words remain ordinary catalog i18n (translated per
locale) while the engine resolves only the variant — so selection composes with
translation. And because the same engine inflects `~word`/`~$var`, WINGS unifies
*selecting* a variant with *generating* one, where Fluent selects among
pre-authored variants only. See the live demo's
[`PlatformHelper`](live-demo/mod/tabs/flex/platformhelper.go).

#### Message reuse (`=name` / `#name`)

The last piece Fluent has that a per-block syntax otherwise lacks is **one
message referencing another** — define a phrase once, reuse it in many places so
the translator edits a single entry:

```properties
# Fluent
-product = { $count } apples
cart    = In your cart: { -product }
receipt = Payment for { -product } confirmed
```

WINGS expresses this with two sigils that reuse the `#` you already know:

- `=name` **defines**: it names *this* block's message. The block still renders
  in place — naming is additive.
- `#name` **uses**: it renders the named message here. This unifies `#`: `#42`
  is "the message at index 42" (the literal index `gen_i18n` injects), and
  `#name` is "the message at the index bound to `name`" — literal vs. variable,
  the same distinction the rest of WINGS draws.

```html
<!-- define once (and render it here) -->
<p>{{ =cart %count *flexer ~$product }}</p>

<!-- reuse anywhere -->
<p>In your cart: {{ #cart }}.</p>
<p>Payment for {{ #cart }} confirmed.</p>
```

Names are **global per catalog**: a `#name` in any file resolves a `=name` in
any other file, in any order. Resolution happens entirely at **build time** —
`gen_i18n` rewrites `#name` to the definer's `#N` and emits a plain runtime
block, so the browser sees nothing new and reuse works for both catalog
(gender×number) and programmable messages.

A reuse site **inherits the definer's control axes and may override them per
slot**: an `@gender` or `%count` declared at the site wins (otherwise the
definer's is inherited), and declaring any `*engine` replaces the inherited
engines wholesale. The message *content* (`~word`/`$var`/`~$var`) always comes
from the definition — so each reference resolves its variables in the **context
where it appears**, which is strictly more than Fluent (whose message references
are static; only its terms take arguments):

```html
<!-- inherits *flexer and %count from =cart -->
<p>{{ #cart }}</p>

<!-- same message, but counted by a different variable at this site -->
<p>{{ #cart %backorder }}</p>
```

A literal `=` glued to a word (`price=value`) would otherwise read as `=value`;
write `==` to escape it. A `#name` with no matching `=name` is left verbatim and
logged — a visible, fixable degradation rather than a silent blank. See the live
demo's reuse section in
[`flextab.html`](live-demo/mod/tabs/flex/flextab.html).

### Locale-Aware Formatting (FmtPrinter)

Text catalogs translate strings and flex blocks resolve plurals/gender. A
third axis — **values** — needs locale-aware treatment too: numbers use
different decimal and grouping separators across locales, currencies have
their own symbols and fractional digits, dates span a zoo of formats. The
`FmtPrinter` pipeline handles all of these through the same sigil already
used for the count axis of flex blocks: `%var`.

**Template syntax.** When a `{{...}}` binding contains exactly one `%var`
(optionally followed by a path tail), it is a **format block** — the
value is resolved from the data context and handed to `wings.FmtPrinter`,
which picks the rendering based on the Go type of the value:

```html
<!-- Plain numeric value (locale separators) -->
<p>Total: {{%count}} unidades</p>

<!-- Nested path -->
<p>Saldo: {{%user.balance}}</p>

<!-- Array element — identical semantics to a plain reference path -->
<td>{{%invoices[idx].total}}</td>
```

A `%var` that shares a `{{...}}` with any of `@var`, `~word`, `#N`, or
other literal tokens is interpreted as a flex block count axis instead
(see the previous section) — the lone-`%var` rule is the only ambiguity
cleared at parse time, and it falls on the common case.

**Type-directed rendering.** `wi18n`'s `FmtPrinter` dispatches on the value's
Go type in this order:

| Type | Output |
|---|---|
| `nil` | empty string |
| `int`, `int64`, `uint`, `uint64`, etc. | `Intl.NumberFormat` integer (grouping per locale) |
| `float32`, `float64` | `Intl.NumberFormat` default precision |
| `time.Time` | `Intl.DateTimeFormat` (epoch ms bridge) |
| `js.Value` holding a JS `Date` | `Intl.DateTimeFormat` direct |
| anything implementing [`wi18n.Numerical`](#locale-aware-formatting-fmtprinter) | `v.Format(locale, formatName)` → `(string, error)`; error stops rendering |
| anything else | `fmt.Sprint` fallback |

`wi18n` uses the browser's `Intl` API rather than bundling locale tables
(ICU/CLDR) inside the WASM binary — keeps the artifact small and honors
the browser's tz database for dates.

**Numerical interface — customization without registries.** Any Go type
that implements the following interface is treated as a first-class
formattable value:

```go
type Numerical interface {
    Format(locale, formatName string) (string, error)
}
```

There is no registration step; satisfying the interface is the
registration. `formatName` comes from the `%var:formatName` template
syntax (empty string when the template uses bare `%var`).

Returning a non-nil error stops rendering for that binding: `FmtPrinter`
discards the returned string, logs the error with locale/formatName
context, and emits an empty string. Returning `("", nil)` produces an
empty string without triggering the error path. The implementation may
log domain-level detail before returning the error; `FmtPrinter` adds
the locale/formatName context on top.

**wi18n.Currency — built-in example of `Numerical`.**

```go
type Currency struct {
    Amount int64  // smallest unit (centavos, cents, yen-units)
    Code   string // ISO 4217 (BRL, USD, JPY, BHD)
}
```

`Currency` implements `Numerical`. The amount is stored as a signed `int64`
in the currency's minor unit — no float rounding surprises on financial
data — and the ISO code travels with the value so multi-currency templates
work by iterating a `[]Currency` naturally:

```go
// mod/invoice/invoice.go
data := map[string]any{
    "lines": []wi18n.Currency{
        {Amount: 123450, Code: "BRL"}, // R$ 1.234,50 in pt-BR
        {Amount: 9999,   Code: "USD"}, // $99.99 in en-US
    },
}
```

```html
<!-- mod/invoice/invoice.html -->
<tr *lines:i><td>{{%lines[i]}}</td></tr>
```

Applications with a single fixed currency typically wrap `Currency` in a
helper:

```go
func BRL(n int64) wi18n.Currency { return wi18n.Currency{Amount: n, Code: "BRL"} }
```

Or define their own domain type implementing `Numerical` and delegating to
`Currency` internally — that is exactly the pattern the built-in physical
measure packages follow (see [Physical Measure Packages](#physical-measure-packages)).

An ISO 4217 table (embedded in `wi18n/currency_iso4217.go`) decides the
number of fractional digits — most currencies use 2, with documented
exceptions for zero-decimal (JPY, KRW, VND, …), three-decimal (BHD, KWD,
…), and four-decimal (CLF, UYW) cases.

**Fallback behaviour.** Without `wi18n` imported, `wings.FmtPrinter`
stays as the default `NoFmtFmtPrinter`, which renders values via
`fmt.Sprint` — locale-incorrect but never blank. When `wi18n` is loaded
but the browser's `Intl` rejects a locale/currency combination (or the
environment has no `Intl` at all), each formatter falls back to a
locale-agnostic rendering (`strconv`, plain decimal point, RFC 3339 for
dates) so the page stays readable.

**Named formats (`%var:formatName`).** The `:formatName` suffix is
interpreted differently depending on the value type:

- **`Numerical` types** (measure packages, `Currency`, custom types):
  `formatName` is passed as the second argument to `Format`; the
  implementation decides what to do with it — measure packages treat it as
  a unit override (`{{%dist:km}}`), `Currency` ignores it.
- **Native scalars** (`int`, `float64`, etc.) and **`time.Time` / JS
  `Date`**: `fmtPrinter` looks up `formatName` in the current locale's
  `<lang>.fmt.json` `"named"` section and, if found, renders through the
  corresponding `Intl.NumberFormat` or `Intl.DateTimeFormat`
  (`{{%count:compact}}`). If the name is not configured, rendering falls
  back to the default locale-aware behavior and `formatName` is silently
  ignored.

The suffix is optional: bare `{{%dist}}` passes an empty string.

**Per-locale `<lang>.fmt.json`.** A file placed next to the text catalog
(e.g. `i18n/en-US.fmt.json`) carries two optional entry shapes loaded
automatically by `wi18n` when the locale is switched:

```json
{
  "km":      { "decimals": 2 },
  "mi":      { "decimals": 3 },
  "compact": { "type": "number", "notation": "compact" },
  "short":   { "type": "date",   "dateStyle": "short"  }
}
```

Entries **with** a `"type"` field are **named scalar formats**: every
key except `"type"` is forwarded verbatim as an Intl option object.
`"type": "number"` builds an `Intl.NumberFormat`; `"type": "date"` builds
an `Intl.DateTimeFormat`. The resulting formatter is cached per
(locale, name) and reused across renders.

Entries **without** `"type"` are **unit-precision overrides** (`"decimals"`
key): `wi18n.UnitDecimals(locale, unit)` returns the value, and measure
packages consult it before their built-in default. `wi18n.NamedFmt(locale,
name)` exposes named scalar entries to callers that need the raw Intl
options.

**`wi18n.SetConfig` — app-level unit overrides.** Call
`wi18n.SetConfig(jsonBytes)` at startup (e.g. from an embedded
`wings.json`) to set per-locale default units for any quantity:

```json
{ "measures": { "pt-BR": { "length": "km" }, "en-US": { "length": "mi" } } }
```

`wi18n.MeasureDefault(quantity, locale)` returns the configured unit, or
`("", false)` when none is set. Measure packages consult this before
falling back to their built-in locale heuristics.

### Physical Measure Packages

Eight packages under `wi18n/` model common physical quantities. Each
stores the value in a canonical SI unit and implements `wi18n.Numerical`
(the `//go:build js && wasm` `Format` method is in a separate file so the
pure-Go math is testable on the host):

| Package | Type | Canonical | Unit names |
|---|---|---|---|
| `wi18n/length` | `Length{Meters float64}` | m | `m` `km` `cm` `mm` `mi` `ft` `yd` `in` `nmi` `league` |
| `wi18n/temperature` | `Temperature{Kelvin float64}` | K | `k`/`kelvin` `c`/`celsius` `f`/`fahrenheit` `r`/`rankine` |
| `wi18n/speed` | `Speed{MetersPerSecond float64}` | m/s | `ms` `kmh` `mph` `kn` `fps` |
| `wi18n/volume` | `Volume{Liters float64}` | L | `L` `mL` `dL` `m3` `floz` `pt` `qt` `gal` `galimp` |
| `wi18n/weight` | `Weight{Kilograms float64}` | kg | `kg` `g` `mg` `t` `lb` `oz` `st` |
| `wi18n/area` | `Area{SquareMeters float64}` | m² | `m2` `km2` `cm2` `mm2` `ha` `mi2` `ft2` `yd2` `in2` `ac` |
| `wi18n/fueleconomy` | `FuelEconomy{LitersPer100km float64}` | L/100 km | `l100km` `mpg` `mpgimp` `kml` |
| `wi18n/cooking` | `Volume{Liters float64}` / `Weight{Kilograms float64}` | L / kg | vol: `L` `mL` `cup` `tbsp` `tsp` `floz` · wt: `kg` `g` `lb` `oz` |

**Template usage.** The data key holds a value of the measure type; the
template uses `%var` (locale default) or `%var:unit` (explicit unit):

```go
// mod/trip/trip.go
func (t *Trip) InitData() map[string]any {
    return map[string]any{
        "dist": length.Length{Meters: 42195},
        "temp": temperature.Temperature{Kelvin: 310.15},
    }
}
```

```html
<!-- locale default -->
<td>{{%dist}}</td>

<!-- explicit unit override -->
<td>{{%dist:km}}</td>
<td>{{%dist:mi}}</td>
<td>{{%temp:f}}</td>
```

**Locale defaults.** Each package's `DefaultUnit(locale)` applies common
regional conventions: `length` → `mi` for `en-US`/`en-GB`/`en-LR`/`my`,
`temperature` → `f` for `en-US`/`en-BS`/`en-BZ`/`en-KY`,
`speed` → `mph` for the same imperial group, `volume` → `gal` for `en-US`,
`weight` → `lb` for `en-US`, `fueleconomy` → `mpg` for `en-US` and
`mpgimp` for `en-GB`. All other locales get SI/metric defaults.

**Unit name constraints.** Unit identifiers contain only ASCII letters and
digits — no `/` or `-` — so they are safe as `%var:unit` tokens in
templates (`kmh` not `km/h`, `floz` not `fl-oz`, `ms` not `m/s`).

**`fueleconomy` inverse units.** `mpg`, `mpgimp`, and `kml` are inversely
proportional to `LitersPer100km`. `Format` and `Convert` return a non-nil
error when `LitersPer100km ≤ 0` for these units (avoids +Inf).

### cmd/dictbuild & cmd/dictlookup — Flexion Dictionaries

These two tools convert a Unitex/GramLab DELAF `.dic` (UTF-16 text) into a
compact Go-native lookup structure used to pre-fill plural/gender flexions
during the build.

`dictbuild` has two invocation modes:

- **`dictbuild -lang <tag>`** — fetch mode. Downloads the compiled
  `.bin`/`.inf` for the requested locale from
  [`UnitexGramLab/unitex-lingua`](https://github.com/UnitexGramLab/unitex-lingua),
  shallow-clones [`UnitexGramLab/unitex-core`](https://github.com/UnitexGramLab/unitex-core)
  at a pinned tag (currently `v3.3`), builds `UnitexToolLogger` from source
  with `make UNITEXTOOLLOGGERONLY=yes 64BITS=yes`, expands the compiled
  dictionary back to UTF-16 text via `Uncompress`, and parses the result.
  Persistent state (cloned tools, compiled binary, cached `.bin`/`.inf`)
  lives under `-state-dir` (defaults to `$XDG_CACHE_HOME/wings/dictbuild`).
  Pass `-tool /path/to/UnitexToolLogger` to skip the auto-build if you
  already have the binary. Output: `<tag>.db` in `-out` (defaults to `.`).
  Linux/macOS only — Windows requires a manual MSVC build.
- **`dictbuild [-out <dir>] <input.dic> <tag>`** — legacy mode for users
  who already have a UTF-16 DELAF on hand (e.g. produced by Unitex/GramLab
  desktop or pulled from an internal mirror).

The auto-fetch table covers every language directory in unitex-lingua
that ships at least one usable DELAF `.bin/.inf` pair: `de`, `el`, `en`,
`es`, `fi`, `fr`, `grc`, `it`, `la`, `mg`, `nn`, `no`, `oge`, `pl`,
`pt-BR`, `pt-PT`, `ru`, `sr-Cyrl`, `sr-Latn`, `th`, `zh`. For each
locale the most general/inflected dictionary upstream provides was
chosen; some entries are samples or partial dictionaries (`el`'s
"30percent", `nn`'s "Dela-sample", `grc`'s demo) because that is all
upstream ships. `ar` (separate noun and verb DELAFs) and `ko` (empty
upstream `Dela/`) are intentionally not listed. The dictbuild parser is
PT-centric in its verb-class aliasing (see `aliasHomograph`), so
`<lang>.db` for non-Portuguese locales is structurally correct but may
need language-specific tweaks on the gen_i18n side to interpret verbal
classes.

In both modes the tool applies DELAF-specific filters:

- `+Pr` (proper names) → dropped
- `+PRO` (enclitic pronoun) → dropped
- Imperative forms (code `Y*`) → dropped
- Finite 1st/2nd person verbal forms → dropped (only 3rd person, infinitive,
  gerund, and participle are needed for count/gender agreement in
  templates)

Each entry is decomposed into three axes — `Class` (tense/mood stem),
`Genre` (`m`/`f`/`n`/empty), `Count` (`s`/`p`/empty). The resulting shape:

```go
type Dict struct {
    Lemmas    map[string]*Lemma   // canonical form → grouped inflections
    FormIndex map[string][]FormRef // surface form → refs back into Lemmas
}
type FormRef struct { Lemma, Class, Genre, Count string }
type Lemma   struct {
    Category string                // "N", "V", "A", "ADV", ...
    Forms    map[string]Inflect    // key = Class+Genre+Count, e.g. "ms", "fp"
}
type Inflect struct { DiffPos int; Suffix string } // DiffPos in runes
```

**`dictlookup <file.db> <word>`** is a human-readable inspector. It prints
every `FormIndex` hit for the queried word, resolves each hit to its parent
`Lemma`, and reconstructs the surface form of every kept inflection so the
output needs no post-processing.

```bash
$ dictlookup pt-BR.db passou
loaded pt-BR.db: 128430 lemmas, 984712 form entries

FormIndex["passou"] → 1 reference(s):
  [0] Lemma="passar" Class="J" Genre="" Count="s"
      passar (V)
        W:    passar       (infinitive)
        G:    passando     (gerund)
        K:ms  passado      ...
        ...
```

### helpers/wlate — Translation Editor GUI

`helpers/wlate/` is a wings-built WASM app designed for translators to
review and edit catalogs side-by-side with a reference language.

**Features (implemented):**

- Two-panel layout: reference language (read-only) vs. target language
  (editable), with per-entry "revised" toggle (bordeaux left border = not
  yet reviewed; gray = reviewed).
- Two tabs: **Texto** (plain strings) and **Inflexões** (gender × CLDR
  plural category grid, using CSS Grid with `display: contents` on
  iteration wrappers).
- Keyboard shortcuts for navigation and toggling revised state (all
  rebindable via `wings.json`).
- Filter toggle: show only unrevised entries.
- Unsaved-changes guard (in-app dialog + `beforeunload`).
- On-save file creation: if the target catalog doesn't exist, wlate
  creates it mirroring the reference structure with empty content and
  `revised: false`.
- JSON schemas:

  ```json
  // i18n/<lang>.json — browser bundle (content + provenance)
  [{"content": "...", "revised": false, "source": "llm:gemma4"}]

  // i18n/<lang>.meta.json — server-only, parallel-indexed
  [{"context": "pages/result.html:12:8",
    "ctxdetail": "th@pages/result.html:12:8<br/>button[title]@pages/result.html:40:17"}]

  // i18n/<lang>.inflections.json
  // Sigil order matters: %qt emits the number where it appears, so place
  // it AFTER ~o and BEFORE ~aluno for "os 10 alunos" (not "10 os alunos").
  // Verbs that conjugate with number (~ganhou/ganharam) need the ~ too —
  // missing a ~ on a number-agreeing verb causes "10 alunos ganhou" bugs.
  [{"label": "o {n} aluno aprovado ganhou uma bolsa", "revised": false,
    "cells": {"m.one": "...", "f.other": "..."},
    "sources": {"m.one": "dict:unitex-lingua"}}]

  // i18n/<lang>.inflections.meta.json — server-only, parallel-indexed
  [{"context": "...", "ctxdetail": "caption"}]
  ```

**Collaboration & review come from your VCS.** Translation and inflection
catalogs are plain files in your repo tree, so branch / PR / merge / blame /
review apply to them exactly as to code — no separate TMS to provision or
sync. A translator works on a branch, opens a pull request, and reviewers diff
the JSON like any other change. wlate adds the editing ergonomics on top:
per-entry approval (`revised`), per-cell provenance (translator email when
OAuth2 is configured), and integrated MT/LLM pre-fill (`--auto-translate`). The
design premise is deliberate — a team that versions its code already has the
workflow translations need, and a team that doesn't version its code won't
want a heavier localization pipeline either.

**Self-i18n.** wlate itself is built as a translatable WINGS app — the
editor eats its own dog food. Its templates live under
`helpers/wlate/mod/wlate/`, `build.sh` runs `gen_i18n` against that tree
before compiling the WASM, and the resulting catalogs are published to
`dist/wlate-i18n/` so they don't collide with the `/i18n/*` route used
for the project being translated. On startup, `main.go` calls
`wi18n.SetBasePath("wlate-i18n/")` to point the runtime fetch at that
directory. Source language is pt-BR; en-US ships fully translated, es-CO
ships as a pt-BR copy with `revised=false` for human review.

Build and run:

```bash
cd helpers/wlate
bash build.sh                 # runs gen_i18n, copies catalogs, builds WASM
go run serve.go <project-dir> # starts the mini-server (see below)
```

#### server.conf — mini-server configuration

`serve.go` is both a dev server and a production-capable mini-server. If a
file named `server.conf` sits next to the executable, it is parsed as
`key=value` lines (comments starting with `#` and blank lines allowed;
values may be single- or double-quoted). Without `server.conf`, the
server keeps its original defaults (listens on `:8080`, plain HTTP, no
auth).

**Basic keys:**

| Key | Effect |
|---|---|
| `cert=<name>` | Enables TLS. Loads `<name>.crt` (or `<name>.pem`) from the executable's directory; if the file doesn't contain the private key, also loads `<name>.key`. Fatal on any load error. |
| `listen=<address>` | Address passed verbatim to `net.Listen("tcp", …)`. Fatal on bind error. |
| `root=<path>` | Overrides the positional `<project-dir>` argument. |

**OAuth2 / OIDC keys (all required together when any is set):**

| Key | Effect |
|---|---|
| `oauth2_issuer=<url>` | OIDC issuer URL. Discovery via `/.well-known/openid-configuration`; the provider must expose `userinfo_endpoint`. |
| `oauth2_client_id=<id>` | Client ID registered with the provider. |
| `oauth2_client_secret=<s>` | Client secret. |
| `oauth2_redirect_url=<url>` | Absolute callback URL; typically `https://<host>/oauth2/callback`. |
| `oauth2_allowed=<path>` | Optional. Path to a text file listing one allowed e-mail per line (blank lines and `#` comments ignored). If omitted, any authenticated user is allowed. |

When OAuth2 is configured, every non-`/oauth2/*` request is gated: GET
requests without a valid session cookie redirect to the provider's
authorization endpoint; other methods return `401`. The callback exchanges
the code for an access token, fetches the e-mail from `userinfo`, checks
the allowlist, and issues a `wlate_session` cookie (HttpOnly, SameSite=Lax,
`Secure` when served over TLS, 12 h TTL). Sessions are stored in-memory.
`GET /oauth2/logout` invalidates the session cookie.

**Example `server.conf`:**

```ini
# Bind and TLS
listen=:8443
cert=wlate

# Project root (overrides CLI arg)
root=/var/lib/wlate/mytranslations

# Gated access via Google OIDC
oauth2_issuer=https://accounts.google.com
oauth2_client_id=1234567890-abc.apps.googleusercontent.com
oauth2_client_secret=GOCSPX-…
oauth2_redirect_url=https://wlate.example.com/oauth2/callback
oauth2_allowed=/etc/wlate/allowed.txt
```

```text
# /etc/wlate/allowed.txt — one e-mail per line
translator1@example.com
translator2@example.com
```

OAuth2 support uses only the Go standard library (no `go-oidc` / `x/oauth2`
dependencies).

## Component Lifecycle

1. **Registration** (`init()`): Module calls `wings.Register()` to register the
   custom element tag, template, CSS, factory function, and observed attributes.

2. **Construction** (automatic): When the browser encounters the custom element tag,
   the constructor creates a shadow root, injects CSS, parses the template, calls
   `InitData()` for initial state, and sets up data bindings.

3. **Connection** (automatic): When the element is inserted into the DOM,
   `connectedCallback` fires and sets the ready flag.

4. **Render** (automatic): Once connected, `Render(obj)` is called with the
   `PranaObj` containing:
   - `obj.This` — `*ReactiveData` for reading/writing state
   - `obj.Dom` — `js.Value` of the container SPAN in the shadow root
   - `obj.Element` — `js.Value` of the custom element itself
   - `obj.Trigger` — function to dispatch events to the parent component

5. **Attribute Changes** (automatic): When an observed attribute changes,
   the new value is copied into the data map and a sync is triggered.

6. **Disconnection** (automatic): When the element is removed from the DOM,
   event handlers and bindings are cleaned up.

## Parent-Child Communication

### Passing Data Down (Attributes)

The parent passes data to children via attributes with `{{expression}}` bindings:

```html
<!-- Parent template -->
<my-child
    title="{{page_title}}"
    is_logged="{{is_logged}}"
    is_anonymous="{{is_anonymous}}"
></my-child>
```

Data flows one-way: parent to child. When the parent's data changes, the
child's attributes are updated automatically. To communicate from child
back to parent, use [Triggers](#dispatching-events-up-trigger).

### Dispatching Events Up (Trigger)

Children fire named events that invoke handler functions in the parent.
The `@` attribute in the parent's template maps event names to handler names:

**Parent template (app.html):**
```html
<!-- @login maps event "login" to handler function "on_login" -->
<my-login @login="on_login"></my-login>
```

**Parent code (app.go):**
```go
func (app *App) InitData() map[string]any {
    return map[string]any{
        // Placeholder — obj not available yet
        "on_login": wings.TriggerHandler(nil),
    }
}

func (app *App) Render(obj *wings.PranaObj) {
    // Real handler with obj in scope
    obj.This.Set("on_login", func(args ...any) {
        obj.This.Set("is_logged", true)
    })
}
```

**Child Render (login.go):**
```go
func (lgn *Login) Render(obj *wings.PranaObj) {
    // Trigger uses the event name (without @), not the handler name
    obj.Trigger("login", username)  // matches @login in parent template
}
```

The flow is: `obj.Trigger("login")` -> looks up `@login` attribute on the
child element -> finds `"on_login"` -> resolves `on_login` in the parent's
data map -> calls the function.

## Syntax Quick-Reference

| Prefix | Name | Example | Description |
|--------|------|---------|-------------|
| `{{ }}` | Binding | `{{user.name}}` | Display a data value. Updates automatically on change. |
| `{{#}}` | Hash | `{{#}}` | Current URL hash fragment. Updates on `hashchange`. |
| `?` | Conditional | `?is_admin` | Show/hide element based on truthiness. |
| `?!` | Negated | `?!is_loading` | Show element only when value is **falsy**. |
| `?="val"` | Equality | `?status="active"` | Show element only when value equals `"val"`. |
| `?!="val"` | Inequality | `?status!="deleted"` | Show element only when value does **not** equal `"val"`. |
| `?^="val"` | Prefix | `?url^="https"` | Show element only when value **starts with** `"val"`. |
| `?$="val"` | Suffix | `?name$=".pdf"` | Show element only when value **ends with** `"val"`. |
| `?*="val"` | Contains | `?tags*="urgent"` | Show element only when value **contains** `"val"`. |
| `*` | Iteration | `*items:i` | Repeat element for each array item (wrapped in `<span>`). |
| `**` | Iteration (no wrap) | `**items:i` | Repeat first child for each item (container stays). |
| `&` | Two-way | `&value="{{val}}"` | Sync `<input>` / `<select>` / `<textarea>` with data. |
| `@` | Event | `@click="on_save"` | Dispatch child event to parent handler function. |
| `@var` | Flex gender (i18n) | `{{@genero ~o %qt ~aluno}}` | Gender axis in a flexion block. Value keys the `<gender>.<category>` row. |
| `%var` | Flex count (i18n) | `{{%qt ~aluno}}` | Count axis in a flexion block. Emitted at its position; drives CLDR plural category. |
| `%var` (lone) | Format (i18n) | `{{%preco}}` | Locale-aware formatting. Type-directed: ints/floats, `time.Time`, `wi18n.Currency`, or any `Numerical`. |
| `~word` | Flex stem (i18n) | `{{~aluno ~aprovado}}` | Build-time marker for a word the translator will inflect. Consumed by `gen_i18n`. |
| `#N` | Flex rule index (i18n) | `{{@genero %qt #42}}` | Auto-assigned by `gen_i18n` when rewriting `.i18n.html`. Webdev never writes this. |

## Important Notes

### Attribute Names Are Lowercased

HTML attribute names are always converted to lowercase by the browser. This means
template variables used in attributes (`?condition`, `&attr`, `@event`) must use
**lowercase names only**. Use snake_case for multi-word identifiers.
The `!` suffix used for inequality (`?var!="val"`) is preserved by the browser
since only letters are lowercased:

```go
// CORRECT
"is_logged":    false,
"is_anonymous": true,

// WRONG - will not match because browser lowercases attributes
"isLogged":    false,
"isAnonymous": true,
```

```html
<!-- CORRECT -->
<my-child ?is_logged is_anonymous="{{is_anonymous}}"></my-child>

<!-- WRONG -->
<my-child ?isLogged isAnonymous="{{isAnonymous}}"></my-child>
```

Note: variables used only in text content (`{{camelCase}}`) are not affected by
this restriction, since they are parsed from text nodes, not attributes. However,
for consistency, snake_case is recommended everywhere.

The build orchestrator catches this for you: `go run ./cmd/build <target>` scans
every template and **fails the build** if a binding name (`?cond`, `*arr`,
`**arr`, `&attr`) contains an uppercase letter, with the offending `file:line` —
so a camelCase binding can never ship as a silent no-op.

### Template Root Element

If your template has multiple top-level elements, WINGS automatically wraps them
in a `<span>`. For predictable styling, consider using a single root element:

```html
<!-- Multiple roots (auto-wrapped in span) -->
<header>...</header>
<main>...</main>

<!-- Single root (no wrapper needed) -->
<div>
    <header>...</header>
    <main>...</main>
</div>
```

## Full Example

### main.go

```go
//go:build js && wasm

package main

import (
    "github.com/luisfurquim/wings"
    _ "myapp/mod/mywidget"
)

func main() {
    wings.Main()
}
```

### mod/mywidget/mywidget.go

```go
//go:build js && wasm

package mywidget

import (
    _ "embed"
    "syscall/js"

    "github.com/luisfurquim/wings"
    "github.com/luisfurquim/wings/dom"
    "github.com/luisfurquim/wings/timer"
)

//go:embed mywidget.html
var htmlContent string

//go:embed mywidget.css
var cssContent string

type MyWidget struct{}

func init() {
    wings.Register(
        "my-widget",
        htmlContent,
        cssContent,
        func() wings.PranaMod { return &MyWidget{} },
        "title",
    )
}

func (w *MyWidget) InitData() map[string]any {
    return map[string]any{
        "title":      "wings live demo",
        "count":      0,
        "count2":     0,
        "items":      []any{},
        "show_extra": false,
        "extra":      "This is extra content toggled by a boolean conditional.",
        "input_val":  "",
        "mode":       "edit",
    }
}

func (w *MyWidget) Render(obj *wings.PranaObj) {
    // Default to #list page if no hash fragment
    if js.Global().Get("location").Get("hash").String() == "" {
        wings.GoTo("list")
    }

    // Populate items
    obj.This.Set("items", []any{
        map[string]any{"label": "Alpha"},
        map[string]any{"label": "Beta"},
        map[string]any{"label": "Gamma"},
    })

    // Keep input_val in sync on every keystroke
    inputs := dom.Query(obj.Dom, "input[type=\"text\"]")
    if len(inputs) > 0 {
        dom.AddEvent(inputs[0], "input",
            func(this js.Value, args []js.Value) any {
                obj.This.Set("input_val", inputs[0].Get("value").String())
                return nil
            }, false, false)
    }

    // Form submit: add item
    forms := dom.Query(obj.Dom, "form")
    if len(forms) > 0 {
        dom.AddEvent(forms[0], "submit",
            func(this js.Value, args []js.Value) any {
                val := obj.This.Get("input_val").(string)
                if val != "" {
                    obj.This.Append("items", map[string]any{"label": val})
                    obj.This.Set("input_val", "")
                }
                return nil
            }, true, false)
    }

    // Toggle mode button
    toggleBtns := dom.Query(obj.Dom, "#btn-toggle-mode")
    if len(toggleBtns) > 0 {
        dom.AddEvent(toggleBtns[0], "click",
            func(this js.Value, args []js.Value) any {
                mode := obj.This.Get("mode").(string)
                if mode == "edit" {
                    obj.This.Set("mode", "readonly")
                } else {
                    obj.This.Set("mode", "edit")
                }
                return nil
            }, false, false)
    }

    // Toggle extra button
    extraBtns := dom.Query(obj.Dom, "#btn-toggle-extra")
    if len(extraBtns) > 0 {
        dom.AddEvent(extraBtns[0], "click",
            func(this js.Value, args []js.Value) any {
                show := obj.This.Get("show_extra").(bool)
                obj.This.Set("show_extra", !show)
                return nil
            }, false, false)
    }

    // Navigation links
    navList := dom.Query(obj.Dom, "#nav-list")
    if len(navList) > 0 {
        dom.AddEvent(navList[0], "click",
            func(this js.Value, args []js.Value) any {
                wings.GoTo("list")
                return nil
            }, true, false)
    }
    navDash := dom.Query(obj.Dom, "#nav-dash")
    if len(navDash) > 0 {
        dom.AddEvent(navDash[0], "click",
            func(this js.Value, args []js.Value) any {
                wings.GoTo("dashboard")
                return nil
            }, true, false)
    }

    // Page 1 counter: every 2 seconds
    go func() {
        tk := timer.NewTicker(2000)
        defer tk.Stop()
        n := 0
        for range tk.Tick {
            n++
            obj.This.Set("count", n)
        }
    }()

    // Page 2 counter: every 5 seconds
    go func() {
        tk := timer.NewTicker(5000)
        defer tk.Stop()
        n := 0
        for range tk.Tick {
            n++
            obj.This.Set("count2", n)
        }
    }()
}
```

### mod/mywidget/mywidget.html

```html
<div class="widget">
   <h1>{{title}}</h1>

   <!-- Navigation -->
   <nav>
      <a id="nav-list" href="#list">List</a>
      <a id="nav-dash" href="#dashboard">Dashboard</a>
   </nav>

   <!-- Toolbar -->
   <div class="toolbar">
      <button id="btn-toggle-mode">Toggle Mode</button>
      <button id="btn-toggle-extra">Toggle Extra</button>
      <span class="mode-badge">Mode: <strong>{{mode}}</strong></span>
   </div>

   <!-- Page 1: List -->
   <div ?#="list" class="page page-list">
      <h2>Item List</h2>
      <p>Auto-counter (every 2s): <span class="counter">{{count}}</span></p>

      <!-- Boolean conditional -->
      <div ?show_extra class="extra-box">
         <p>{{extra}}</p>
      </div>

      <!-- Negated boolean conditional -->
      <div ?!show_extra class="extra-hint">
         <p>Click "Toggle Extra" to reveal extra content.</p>
      </div>

      <!-- Equality conditional: only in edit mode -->
      <div ?mode="edit">
         <form>
            <input &value="{{input_val}}" type="text" placeholder="Add item..." />
            <input type="submit" value="Add" />
         </form>
      </div>

      <!-- Inequality conditional: hidden when readonly -->
      <div ?mode!="readonly" class="edit-hint">
         <p>Form is visible because mode != "readonly".</p>
      </div>

      <!-- Prefix conditional -->
      <div ?mode^="ed" class="cond-demo">
         <p>Prefix match: mode starts with "ed"</p>
      </div>

      <!-- Suffix conditional -->
      <div ?mode$="it" class="cond-demo">
         <p>Suffix match: mode ends with "it"</p>
      </div>

      <!-- Contains conditional -->
      <div ?mode*="d" class="cond-demo">
         <p>Contains match: mode contains "d"</p>
      </div>

      <ul>
         <li *items:i>{{items[i].label}}</li>
      </ul>
   </div>

   <!-- Page 2: Dashboard -->
   <div ?#="dashboard" class="page page-dash">
      <h2>Dashboard</h2>
      <p>Slow counter (every 5s): <span class="counter counter-lg">{{count2}}</span></p>

      <div class="dash-grid">
         <div class="dash-card">
            <h3>Items</h3>
            <ul>
               <li *items:i>{{items[i].label}}</li>
            </ul>
         </div>
         <div class="dash-card">
            <h3>Status</h3>
            <p>Mode: <strong>{{mode}}</strong></p>
            <p>Extra visible: <strong>{{show_extra}}</strong></p>
            <p>Fast counter: <strong>{{count}}</strong></p>
         </div>
      </div>

      <!-- Boolean conditional on dashboard too -->
      <div ?show_extra class="extra-box">
         <p>{{extra}}</p>
      </div>
   </div>
</div>
```

### mod/mywidget/mywidget.css

```css
.widget {
   max-width: 600px;
   margin: 24px auto;
   padding: 24px;
   font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
   color: #1a1a2e;
   background: #fff;
   border-radius: 12px;
   box-shadow: 0 2px 12px rgba(0,0,0,0.08);
}
h1 { margin: 0 0 12px; font-size: 1.4em; color: #16213e; }
nav { display: flex; gap: 8px; margin-bottom: 16px; border-bottom: 2px solid #e8e8e8; padding-bottom: 12px; }
nav a { padding: 6px 16px; border-radius: 6px; text-decoration: none; color: #0f3460; font-weight: 600; background: #e8f0fe; cursor: pointer; }
nav a:hover { background: #c5d9f7; }
.toolbar { display: flex; align-items: center; gap: 10px; margin-bottom: 16px; flex-wrap: wrap; }
.toolbar button { padding: 6px 14px; border: 1px solid #ccc; border-radius: 6px; background: #f4f4f9; cursor: pointer; }
.toolbar button:hover { background: #dde; }
.mode-badge { font-size: 0.85em; color: #555; }
h2 { margin: 0 0 12px; font-size: 1.15em; color: #0f3460; }
.counter { display: inline-block; background: #0f3460; color: #fff; padding: 2px 10px; border-radius: 4px; font-weight: 700; }
.counter-lg { font-size: 2em; padding: 8px 20px; border-radius: 8px; }
.extra-box { background: #e8f5e9; border-left: 4px solid #4caf50; padding: 8px 12px; border-radius: 4px; margin: 10px 0; }
.extra-hint { background: #fff3e0; border-left: 4px solid #ff9800; padding: 8px 12px; border-radius: 4px; margin: 10px 0; font-style: italic; }
.cond-demo { background: #ede7f6; border-left: 4px solid #7e57c2; padding: 6px 12px; border-radius: 4px; margin: 6px 0; font-size: 0.9em; }
form { display: flex; gap: 8px; margin: 12px 0; }
input[type="text"] { flex: 1; padding: 6px 10px; border: 1px solid #ccc; border-radius: 6px; }
input[type="submit"] { padding: 6px 16px; background: #0f3460; color: #fff; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; }
ul { list-style: none; padding: 0; }
li { padding: 6px 10px; background: #f9f9fb; border-radius: 4px; margin-bottom: 4px; border: 1px solid #eee; }
.dash-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin: 16px 0; }
.dash-card { background: #f4f4f9; border-radius: 8px; padding: 12px; border: 1px solid #e0e0e0; }
.dash-card h3 { margin: 0 0 8px; font-size: 1em; color: #16213e; }
```

## Security

### Shadow DOM isolation

Every custom element registered with `Register` uses an **open** shadow root
(`mode: "open"`) by default.  This means any same-page script can access the
component's internal DOM via `element.shadowRoot`.

**Relevant advisories:** CVE-2019-11730 (Firefox same-origin bypass via shadow
DOM adoption), GHSA-wh77-3x4m-4q9g (Lit SSR shadow DOM template injection).

If you need stronger DOM isolation, use `RegisterWithOpts` and set
`ComponentOpts.Closed = true`:

```go
wings.RegisterWithOpts("my-widget", html, css,
    wings.ComponentOpts{Closed: true},
    func() wings.PranaMod { return &MyWidget{} },
)
```

With `Closed: true` the shadow root's `mode` is `"closed"` — external scripts
get `null` from `element.shadowRoot`.  The WINGS runtime itself accesses the
shadow root via the reference stored at construction time, so all internal
features (CSS injection, `Update()`, data binding) continue to work normally.

**Trade-offs of closed mode:**
- Testing tools that query the shadow root via `element.shadowRoot` will break
  and must be refactored to use events, attributes, or test IDs.
- DevTools in some browsers show closed shadow roots with limited visibility.
- Closed mode is not an absolute security barrier — slotted content, CSS custom
  properties, and custom events still cross shadow boundaries.

### innerHTML invariant

`domCreateTemplate(html)` sets `template.innerHTML` internally.  The `html`
argument **must** be a compile-time constant (typically a `//go:embed` string).
Never pass runtime, user-supplied, or server-fetched content to this function —
`innerHTML` is a DOM XSS sink. Under Trusted Types the string goes through the
`wings` policy (`internal/trustedhtml`), whose only other door is `w-text`'s
`DOMParser`, which parses foreign HTML into an inert document that its policy
walker then filters. A test (`internal/jsguard/sweep_test.go`) fails on any
other HTML sink in the code.

### WASM memory isolation

A Go instance on `window` (the usual `const go = new Go()` at the top of a
page script) exposes the WASM linear memory buffer to any same-origin
script. `wings_boot.js` keeps it inside a closure, so `go` never reaches
`window` — load it instead of writing the bootstrap yourself.

### Script integrity (SRI)

`go run ./cmd/build` injects `integrity="sha384-..."` attributes on the
`<script>` tags for `prana_helper.js`, `wasm_exec.js` and `wings_boot.js`
after every build, and — where the boot script carries
`data-wasm-integrity` — the hash of `wings.wasm`, which the boot script then
passes to `fetch` (a binary that does not match is refused). This prevents a
compromised CDN or build pipeline from silently substituting modified
files. The wasm hash is opt-in: a dev loop that rebuilds the binary on every
save would otherwise have to restamp the page each time.

### Content Security Policy

wings runs under a strict policy — the live demo is served with it:

```
Content-Security-Policy: default-src 'none'; script-src 'self' 'wasm-unsafe-eval';
  style-src 'self'; connect-src 'self'; img-src 'self' data: blob:;
  base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none';
  require-trusted-types-for 'script'; trusted-types wings
```

- `'wasm-unsafe-eval'` cannot be avoided: it is what lets a page compile
  WebAssembly (it does not allow `eval`).
- **Scripts:** no inline script anywhere — the bootstrap is the
  `wings_boot.js` file.
- **Styles:** a component's CSS, skins and `w-text`'s rules are constructed
  stylesheets (`adoptedStyleSheets`), which `style-src` does not govern;
  inline styles wings writes go through the CSSOM (`el.style`), which it
  does not govern either. Where the browser cannot construct sheets (Safari
  before 16.4), wings falls back to `<style>` — fine without the CSP.
- **HTML:** one Trusted Types policy, named `wings`
  (see [innerHTML invariant](#innerhtml-invariant)). If the page's policy
  does not allow the name, the console says so:
  ``the Content-Security-Policy must allow `trusted-types wings` ``.
- **`w-text`**: its font store fetches from the font catalogs, so add them
  to `connect-src` when you use it (`https://fonts.googleapis.com
  https://fonts.gstatic.com`, or `https://fonts.bunny.net`). Pasting HTML
  that carries inline handlers (`onerror=…`) produces a `script-src-attr`
  report from the inert parse: nothing ran, the handler is dropped, and the
  report shows the attempt.

What the app must keep: no `style="…"` in its own templates (the browser
refuses it when it parses the template — use a class, or `&style="{{…}}"`,
which wings writes through the CSSOM), no `on…="…"` handlers (use `@event`
or `dom.AddEvent`), no `<style>` or inline `<script>` in its `index.html`
(link a `.css` file). With a `<meta http-equiv="Content-Security-Policy">`
the policy works on static hosting too (except `frame-ancestors`, which
only a header can set).

### Catalog signing (ed25519)

`gen_i18n` can sign every `.json` catalog with an ed25519 key.  The WASM app
embeds the matching public key and the `wi18n` loader verifies each catalog
before using it.

**Generate a keypair (run once per project):**

```
gen_i18n -genkey -sign-key-password <strong-password>
```

This writes `gen_i18n.ed25519.key` (encrypted private key) and
`gen_i18n.ed25519.pub` (public key for embedding).

**Sign catalogs on every run:**

```
gen_i18n --path . --deflang en-US \
         -sign-key gen_i18n.ed25519.key \
         -sign-key-password <password>
```

A `.json.sig` sidecar is written next to each published catalog: the main
`<lang>.json`, every emitted `<lang>.inflections.json`, and any hand-authored
`<lang>.fmt.json` found in the i18n directory.

**Verify in your WASM app:**

```go
//go:embed gen_i18n.ed25519.pub
var catalogPubKey []byte

func main() {
    if err := wi18n.SetCatalogPublicKey(catalogPubKey); err != nil {
        log.Fatal(err)
    }
    wings.Main()
}
```

Enforcement is opt-in and, once on, strict. With **no** public key configured,
verification is skipped and no `.sig` sidecar is even fetched (backward
compatible). Once a key **is** configured, every catalog the app loads MUST carry
a valid `.sig`: a missing sidecar is treated as tampering and the catalog is
rejected — the loader never falls through to an unsigned, possibly forged
catalog. This covers the main `<lang>.json` and the optional
`<lang>.inflections.json` / `<lang>.fmt.json`: an optional file that does not
exist is fine (nothing to verify), but one that loads must verify.

A rejection surfaces as `*wi18n.CatalogSignatureError` in the `SetLang` error
callback, so the app can tell tampering apart from ordinary load failures
(missing catalog, parse error):

```go
wi18n.SetLang(next, func(err error) {
    var sigErr *wi18n.CatalogSignatureError
    if errors.As(err, &sigErr) {
        // signature policy failure — warn loudly
    }
})
```

The live-demo's `locale-switcher` shows the recommended wiring: on error it
logs, reverts its `<select>` to the still-active `wings.Locale`, and fires an
`@error` trigger so the hosting app can react declaratively
(`<locale-switcher @error="fnLocaleError">` opening a `<w-dialog>`).

## Third-party data

`cmd/dictbuild` can download linguistic dictionaries from the
[UnitexGramLab/unitex-lingua](https://github.com/UnitexGramLab/unitex-lingua)
repository. These dictionaries are distributed under the
**[Lesser General Public License for Linguistic Resources (LGPLLR)](LICENSES/LGPLLR.txt)**.
They are **not stored in this repository** — they are fetched on demand
by `dictbuild -lang <tag>` and cached locally on the developer's machine.
WINGS's source code is not affected by the LGPLLR.

Copyright and per-language modification notices are in
[`cmd/gen_i18n/dicts/NOTICE.md`](cmd/gen_i18n/dicts/NOTICE.md).

**If you use `gen_i18n -auto-plurals`:** the generated
`*.inflections.json` files are derivative works of the LGPLLR-licensed
dictionaries. Before deploying them on your site, copy
[`NOTICE-TEMPLATE.md`](NOTICE-TEMPLATE.md) into your project's NOTICE
file and fill in the URL where your `i18n/` directory is accessible.
Users who fill plural forms by hand are not affected.

## Logo & credits

The WINGS logo (`assets/logo.png`) is a winged adaptation of the **Go gopher**.
The Go gopher was designed by **Renée French** and is licensed under the
[Creative Commons Attribution 3.0 license](https://creativecommons.org/licenses/by/3.0/).
This derivative keeps that attribution.

The illustration was produced with AI assistance and is provided **for use as
the WINGS project mascot only**. It is a separate asset from the source code:
it is *not* covered by the project's MPL 2.0 license, and (as an
AI-generated work) no independent copyright is claimed over it.

"Go" and the Go gopher are associated with the Go project / Google; WINGS is an
independent project and is **not affiliated with or endorsed by** them.

## Contributing

Patches welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for the checks to run
before pushing (both lint passes: native **and** `GOOS=js`), the commit message
convention, and how the nested modules are released. Everything written into the
repository is in English.

## License

This project is licensed under the [Mozilla Public License 2.0](LICENSE).
