# Running SPX with LLGo in a browser

## How it works

1. [ispx.Build(files)](../../pkg/ispx/ispx.go) translates project sources
   to Go with XGo. The generated code imports the real SPX package.
   LLGo's `interp.Context.CompileIR` builds an optimized browser image
   containing the game, SPX and the [startup code](../../pkg/ispx/ispx_js.go).
   The returned bytes can be saved directly as `game.llgo`.
2. In normal Web mode, [GameRunner](web/game.js) calls
   `const {done} = await Go.runIR(bytes)`. The image contains Wasm and
   its JavaScript factory. The game and SPX share one instance, including
   Go values, methods and callbacks. Godot runs in its own `engine.wasm`.
3. The linked image registers the browser lifecycle functions.
   `ispx_build` supplies project JSON, `ispx_start` invokes the game entry
   and `ispx_stop` requests a reset. A stopped game can restart. When
   switching images the runner calls `ispx_dispose` and awaits `done`
   before installing the next image.

Recompile images built for the older two-instance runtime. Normal Web
exports no longer load a separate `ispx.wasm` or call Go's `ispx.Run(ir)`.
The worker, minigame and miniprogram targets still need their own compatible
runtime. The commands below cover normal Web mode.

**Only run trusted games.** The browser executes the embedded JavaScript
factory with the page's privileges. The hash verifies integrity, and the
publisher must be trusted separately. Use HTTPS or localhost for Web Crypto
and a content security policy that permits the factory and Wasm to run.

## Build and export

Use Go 1.27 with cgo, LLVM, Emscripten and LLGo's Binaryen. The two Go
modules pin the LLGo fork and its runtime. If you set `LLGO_ROOT`, point
it to the matching checkout. External modules importing `pkg/ispx` need
the same replacements as [cmd/ispx/go.mod](go.mod).

Install from the SPX repository with `bash cmd/spx/install.sh --web`.
This installs the native `ispx-build` command and Web loader. Use the
matching SPX Web engine and scene pack. For a project outside a Go
module, keep the SPX checkout that built the compiler available.

- `spx runweb` and `spx exportweb` use a project-root `game.llgo` if
  present. A release project only needs this file and `assets/`.
- For source development, leave `game.llgo` out of the project root.
  The exporter compiles a fresh image in its staging area with
  `ispx-build`. Only the image and assets go into `game.zip`.
- `spx buildweb` explicitly compiles the source to
  `project/.builds/web/game.llgo`. Copy the resulting file to the
  release project root to use it as a prebuilt image.

## Try the event example

Set `SITE` to a copy of a normal Web export and run from the SPX
repository root.

```sh
bundle=$(mktemp -d)
bash cmd/ispx/build.sh
cp cmd/ispx/web/* cmd/ispx/go.wasm.exec.js "$SITE/"
go -C cmd/ispx build -o "$bundle/ispx-build" .
"$bundle/ispx-build" -o "$bundle/game.llgo" pkg/ispx/testdata/llgo-events
cp -R tutorial/00-Hello/assets "$bundle/"
(cd "$bundle" && zip -qr game.zip game.llgo assets)
cp "$bundle/game.zip" "$SITE/game.zip"
```

Serve the site with `Cross-Origin-Opener-Policy: same-origin` and
`Cross-Origin-Embedder-Policy: require-corp`. Click **Start**. The
[event example](../../pkg/ispx/testdata/llgo-events) exercises broadcast,
frame waits, collision checks and cloning. Press Space to remove the
clone. The parent should display “Parent OK”.

## Checks

```sh
go test ./pkg/ispx/... ./cmd/spx/internal/command ./cmd/spx/internal/pack
GOOS=js GOARCH=wasm go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./pkg/ispx
python3 cmd/ispx/build_test.py
node --test cmd/ispx/tests/*.test.cjs
```
