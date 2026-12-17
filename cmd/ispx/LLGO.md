# Running SPX with LLGo in a browser

The experimental normal Web runner uses a single LLGo-built `ispx.wasm` for
multiple games. The [Go overlay](llgo.json) selects the LLGo implementation of
`pkg/ispx` and `cmd/ispx` at build time. It excludes ixgo and its generated
bindings. The optional sources live in `_llgo` directories so a regular
`go mod tidy` can still use the released SPX dependencies.

* On the development machine, [ispx.Build(files)](../../pkg/ispx/_llgo/llgo_build.go)
  compiles SPX and XGo sources through XGo's frontend and
  `interp.CompileIR` with `TargetJSWasm`. Save the returned bytes as `game.llgo`.
* In the browser, `ispx_build` receives that file and the project JSON.
  `ispx_start` calls [ispx.Run(ir)](../../pkg/ispx/_llgo/llgo_js.go), which
  registers the SPX host package and calls `interp.RunIR`. Godot loads
  binary assets separately. Stopping the game cancels the guest and
  releases the engine session.

**Use only trusted games.** The image contains WebAssembly and an executable
JavaScript factory. It runs with the page's privileges and requires a CSP
that permits the factory to run. The checksum detects corruption.

## Build

Use Go 1.27 with cgo, a working LLGo js/wasm toolchain (LLVM, Emscripten and
LLGo's Binaryen), and the `jit` branch of
[go-wyvern/llgo](https://github.com/go-wyvern/llgo/tree/jit).
The following was tested at `a55431b1c826`. Use a normal Web export of
this SPX revision as the base for the site. Its engine and scene pack must
match the SPX checkout, including the `SpxSayBubble` root in `UiSay.tscn`.

Run from the SPX repository root. Set `LLGO_ROOT` to the LLGo checkout and
`SITE` to the absolute path of a copy of the exported Web directory.
Use a temporary workspace to resolve the unreleased LLGo packages.

```sh
export LLGO_ROOT=/absolute/path/to/llgo
export SITE=/absolute/path/to/web
work=$(mktemp -d)
spx=$PWD
(cd "$LLGO_ROOT" && GOWORK=off go build -o "$work/llgo" ./cmd/llgo)
(cd "$work" && GOWORK=off go work init "$spx" "$spx/cmd/ispx" "$LLGO_ROOT" "$LLGO_ROOT/runtime")
export GOWORK="$work/go.work"

GOOS=js GOARCH=wasm "$work/llgo" build -overlay=cmd/ispx/llgo.json \
  -O1 -pclntab=none -o "$SITE/ispx.wasm" ./cmd/ispx
cp "$SITE/wasm_exec.js" "$SITE/go.wasm.exec.js"
cp cmd/ispx/web/* "$SITE/"
```

Keep the generated loader paired with the Wasm binary. A fresh SPX export
installs the standard Go loader, so apply the LLGo files after exporting.

## Compile and change games

The [interactive example](../../pkg/ispx/testdata/llgo) reuses the assets
from `tutorial/00-Hello`. Run these steps again with
`project=tutorial/00-Hello` to switch back to the original script.

```sh
project=pkg/ispx/testdata/llgo
bundle=$(mktemp -d)
go run -overlay=cmd/ispx/llgo.json ./cmd/ispx -o "$bundle/game.llgo" "$project"
cp -R tutorial/00-Hello/assets "$bundle/"
(cd "$bundle" && zip -qr game.zip game.llgo assets)
cp "$bundle/game.zip" "$SITE/game.zip"
```

Serve `$SITE` over HTTP with the usual SPX cross-origin isolation headers
(`Cross-Origin-Opener-Policy: same-origin` and
`Cross-Origin-Embedder-Policy: require-corp`). Open the page and click
**Start**. The calf moves from x = −100 to −60 over ten frame waits and
says “Hello LLGo”. Right moves it to 50 and changes the text to “Right!”.
Left moves it back and shows “Left!”. Stop and start again to replay the
same image. No source files are needed in the archive.

## Scope and checks

The [host bindings](../../pkg/ispx/_llgo/llgo_host.go) cover stage and
sprite start and key handlers, arrow keys and space, sprite positions,
untimed speech and frame waits. The [guest shim](../../pkg/ispx/internal/guest/spx.go)
connects the XGo entry points to active SPX sprite objects. Register handlers
during bootstrap and put suspending calls inside the handlers. The initial
subset assumes one active instance per sprite class. Clones, the full SPX
API, browser source compilation and worker mode are outside this profile.

```sh
go test -overlay=cmd/ispx/llgo.json ./pkg/ispx
GOOS=js GOARCH=wasm go test -overlay=cmd/ispx/llgo.json \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
GOOS=js GOARCH=wasm go list -deps -overlay=cmd/ispx/llgo.json ./cmd/ispx \
  | grep -E 'llgo/interp|/ixgo'
node --test cmd/ispx/tests/*.test.cjs
```

The dependency list should contain `llgo/interp` and no `/ixgo` packages.
