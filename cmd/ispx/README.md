# SPX Web interpreter

Run `bash cmd/ispx/build.sh --base` from the SPX repository root to
build `cmd/ispx/ispx.wasm`. The base profile is the default. This module
uses Go 1.27 and the LLGo interpreter pinned in [go.mod](go.mod).
The host uses the standard Go WebAssembly loader supplied by SPX.

**This is a transitional host.** It loads in the browser and registers
the usual SPX entry points. Running games requires LLGo support for
in-memory package imports and script execution in the host instance.
Standalone WebAssembly images from earlier experiments are rejected.
The optional Builder AI profile is unavailable.

See [the LLGo integration plan](LLGO.md) for the boundaries, current
limitations and acceptance tests.

From the SPX repository root, run the host checks with

```sh
python3 cmd/ispx/build_test.py
node --test cmd/ispx/tests/*.test.cjs
go test ./pkg/ispx/...
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
(cd cmd/ispx && GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" .)
```
