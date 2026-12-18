# SPX Web interpreter

For `spx runweb`, follow [the split host installation](LLGO.md). The Web
page compiles source in a temporary Worker or replays a root `game.wasm`
without downloading a compiler. Both paths use LLGo's paired JS loader.

For a standalone host, build the matching LLGo static compiler archive first, then run
`bash cmd/ispx/build.sh --base` from the SPX repository root. See
[the build instructions](LLGO.md) for the required toolchain and paths.

The generated `ispx.wasm` includes the host package metadata, LLVM
interpreter, Wasm backend and LLD. Deploy it with the matching
`wasm_exec.js` loader and `web/game.js`. A project can include source
or a saved `game.wasm` or `game.ll` at its root. Only run trusted games.

From the SPX repository root, run the host checks with

```sh
python3 cmd/ispx/build_test.py
node --test cmd/ispx/tests/*.test.cjs
go test ./pkg/ispx/...
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
(cd cmd/ispx && GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" .)
```
