/*
 * wings_boot.js — starts the Go/WASM program.
 *
 * Load it as a file, after wasm_exec.js, instead of an inline <script>:
 * a page whose Content-Security-Policy says `script-src 'self'` (no
 * 'unsafe-inline') runs no inline script at all.
 *
 *   <script src="wings_boot.js" data-wasm="wings.wasm"
 *           data-wasm-integrity="sha384-…"></script>
 *
 * data-wasm        the binary to load (default "wings.wasm").
 * data-wasm-integrity  optional Subresource Integrity of the binary; the
 *                  fetch fails when the bytes differ. `go run ./cmd/build`
 *                  writes it for the targets it builds.
 *
 * The Go instance lives only inside this closure: a `go` on window would
 * let any same-origin script read the whole WASM memory through
 * go.mem.buffer (README, Security).
 */
(() => {
  "use strict";
  const me = document.currentScript;
  const wasm = (me && me.dataset.wasm) || "wings.wasm";
  const integrity = me && me.dataset.wasmIntegrity;
  const go = new Go();
  WebAssembly
    .instantiateStreaming(fetch(wasm, integrity ? { integrity } : {}), go.importObject)
    .then((r) => go.run(r.instance))
    .catch((err) => console.error("wings: the WASM program did not start:", err));
})();
