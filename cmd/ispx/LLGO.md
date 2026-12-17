# Running SPX with LLGo in a browser

A single LLGo-built `ispx.wasm` runs saved game images. The SPX bindings
live in [pkg/ispx](../../pkg/ispx).

* On the development machine, [ispx.Build(files)](../../pkg/ispx/ispx.go)
  compiles SPX and XGo sources through XGo's frontend and
  `interp.CompileIR` with `TargetJSWasm`. Save the returned bytes as `game.llgo`.
* In the browser, `ispx_build` receives that file and the project JSON.
  `ispx_start` calls [ispx.Run(ir)](../../pkg/ispx/ispx_js.go), which
  links the SPX host package and calls `interp.RunIR`. Godot loads
  binary assets separately. Stopping the game cancels the guest and
  releases the engine session.

**Use only trusted games.** The image contains WebAssembly and an executable
JavaScript factory. It runs with the page's privileges and requires a CSP
that permits the factory to run. The checksum detects corruption.

## Build

Use Go 1.27 with cgo, a working LLGo js/wasm toolchain (LLVM, Emscripten and
LLGo's Binaryen), and [go-wyvern/llgo](https://github.com/go-wyvern/llgo)
at [`07c16eb1`](https://github.com/go-wyvern/llgo/commit/07c16eb1405c251550f66d46b30efdd0cafcdc7a)
or a revision containing [PR 10](https://github.com/go-wyvern/llgo/pull/10)
and [PR 11](https://github.com/go-wyvern/llgo/pull/11). The asynchronous
loader is needed for large Wasm images in Chrome.
Use a normal Web export of
this SPX revision as the base for the site. Its engine and scene pack must
match the SPX checkout, including the `SpxSayBubble` root in `UiSay.tscn`.

Run from the SPX repository root. The Go modules pin the tested LLGo
revision. Set `LLGO_ROOT` to the matching LLGo checkout. The script builds
the compiler there unless `LLGO` names an existing compiler. External Go
modules importing `pkg/ispx` need the same LLGo, runtime and tools
replacements as [cmd/ispx/go.mod](go.mod). Set `SITE` to
a copy of the exported Web directory.

```sh
export LLGO_ROOT=/absolute/path/to/llgo
export SITE=/absolute/path/to/web
bash cmd/ispx/build.sh
cp cmd/ispx/web/* cmd/ispx/ispx.wasm cmd/ispx/go.wasm.exec.js "$SITE/"
```

Keep the generated loader paired with the Wasm binary. For local Web
exports, install both files and place a compiled `game.llgo` at the root
of the game project before packaging it.

## Compile and change games

The [interactive example](../../pkg/ispx/testdata/llgo) reuses the assets
from `tutorial/00-Hello`. Run these steps again with
`project=tutorial/00-Hello` to switch back to the original script.

```sh
project=pkg/ispx/testdata/llgo
bundle=$(mktemp -d)
go -C cmd/ispx build -o "$bundle/ispx" .
"$bundle/ispx" -o "$bundle/game.llgo" "$project"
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
receiver to finish a frame wait. The calf sets and reads its volume,
waits for a timed speech bubble, then creates a clone and checks that
scalar fields and lists are independent. The clone checks overlap by name
and instance, moves away, then checks separation. Press Space to delete the
clone. Only the parent should remain. A failed check raises a script error.

### How a script reaches the host

The [host package](../../pkg/ispx/host.go) calls `Context.LinkPackage`
with the stage and the sprite type at build time and at run time. A script
imports `github.com/goplus/spx/v4` in the usual way. LLGo redirects that
exact import to the generated package, keeping the shared Scratch list
and operator code in the original module available to the guest.

LLGo discovers supported exported methods, including promoted methods.
For example, the calf calls `setVolume 50` and reads `volume` directly.
These reach `SpriteImpl.SetVolume` and `SpriteImpl.Volume` without entries
in a method table. Compatible `OnX` methods become persistent asynchronous
subscriptions. Methods that wait on the engine need scheduling through
`interp.Await`. Review new blocking methods in the stage or sprite API
before exposing them to scripts.

SPX still owns [engine scheduling and message completion](../../pkg/ispx/events.go),
[color and object conversions](../../pkg/ispx/sprite.go), and
[guest instance and subscription lifetimes](../../pkg/ispx/internal/guest/spx.go).
Register handlers during bootstrap and put suspending calls inside handlers.
`BroadcastAndWait` waits for guest listeners even when they suspend.
The host also accepts older images using the original SPX package path
or stage event names.

Random draws use the guest's random stream. SPX replay seeds do not
control that stream.

This experimental profile supports a subset of SPX. Scalar read-only
monitors are supported. List monitors, writable sliders, arbitrary Go
payloads, full script cancellation and event restart semantics, worker
mode and in-browser source compilation are outside this profile. Rebuild
the host and game together when changing the registered signatures.

```sh
go test ./pkg/ispx
GOOS=js GOARCH=wasm go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
GOOS=js GOARCH=wasm go -C cmd/ispx list -deps . \
  | grep 'llgo/interp'
node --test cmd/ispx/tests/*.test.cjs
```

The dependency list should contain `llgo/interp`.
