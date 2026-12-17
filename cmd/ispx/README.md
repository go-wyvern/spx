# SPX Web interpreter

Run `bash cmd/ispx/build.sh --base` from the SPX repository root to
build `cmd/ispx/ispx.wasm`. The base profile is the default. This module
uses Go 1.27 and the LLGo interpreter pinned in [go.mod](go.mod).
Deploy the matching `wasm_exec.js` with the host. Build each project
on the desktop using `go -C cmd/ispx run . -o /path/game.llgo /path/project`.
The browser runs saved modules and shares its LLGo runtime with them.
Only run trusted projects.

See [the build and deployment instructions](LLGO.md) for the Web
packaging steps and current platform limitations.

From the SPX repository root, run the host checks with

```sh
python3 cmd/ispx/build_test.py
node --test cmd/ispx/tests/*.test.cjs
go test ./pkg/ispx/...
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
(cd cmd/ispx && GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" .)
```
