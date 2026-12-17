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
LLGo's Binaryen), and [go-wyvern/llgo](https://github.com/go-wyvern/llgo)
at [`b48eb7f3`](https://github.com/go-wyvern/llgo/commit/b48eb7f379cba77d628d47d9e5c825c60ac2f1fd)
or a later `jit` revision containing [PR 10](https://github.com/go-wyvern/llgo/pull/10).
The asynchronous loader is needed for large Wasm images in Chrome.
Use a normal Web export of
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

For the [clone and event example](../../pkg/ispx/testdata/llgo-events),
repeat the packaging steps with `project=pkg/ispx/testdata/llgo-events` and
the same calf assets. The stage broadcasts a message and waits for the
receiver to finish a frame wait. The calf creates a clone and checks that
scalar fields and lists are independent. The clone checks overlap by name
and instance, moves away, then checks separation. Press Space to delete the
clone. Only the parent should remain. A failed check raises a script error.

The [host package](../../pkg/ispx/_llgo/llgo_host.go) uses the same signatures
for building and running games. It still accepts images from the original
single-sprite example. The [event bindings](../../pkg/ispx/_llgo/llgo_events.go)
support startup, keyboard, mouse clicks, cloning, touch events and broadcasts.
`BroadcastAndWait` waits for guest listeners even when they suspend.
The [sprite bindings](../../pkg/ispx/_llgo/llgo_sprite.go) include movement,
size, costumes, graphic effects, pen drawing, input, timers and collision
queries for sprites, classes, the mouse, edges and colors.

[Guest code](../../pkg/ispx/internal/guest/spx.go) binds XGo receivers to
engine instances. Register handlers during bootstrap and put suspending
calls inside handlers. The compiler redirects the generated SPX imports to
the guest facade so the shared Scratch list and operator implementations
can run locally in the game. Random draws use the guest's random stream.
SPX replay seeds do not control that stream.

This experimental profile supports a subset of SPX. Scalar read-only
monitors are supported. List monitors, writable sliders, arbitrary Go
payloads, full script cancellation and event restart semantics, worker
mode and in-browser source compilation are outside this profile. Rebuild
the host and game together when changing the registered signatures.

```sh
go test -overlay=cmd/ispx/llgo.json ./pkg/ispx
GOOS=js GOARCH=wasm go test -overlay=cmd/ispx/llgo.json \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
GOOS=js GOARCH=wasm go list -deps -overlay=cmd/ispx/llgo.json ./cmd/ispx \
  | grep -E 'llgo/interp|/ixgo'
node --test cmd/ispx/tests/*.test.cjs
```

The dependency list should contain `llgo/interp` and no `/ixgo` packages.
