# Build SPX projects with LLGo

`spx llgo` translates a trusted SPX project on the build machine. Choose
`-web` to ship a WebAssembly game, `-engine` to package a native Godot
release, or omit both to generate a reusable native `.llgo` library image.

Run the examples from the root of the **adapted SPX 4.0.4 checkout**.
Pass this directory to `-spx`. It must contain this command, its
[frontend](_frontend/main.go) and the matching runtime sources. The stock
4.0.4 module lacks the build helpers.

```sh
tools=$(mktemp -d)
go build -o "$tools/spx" ./cmd/spx
export PATH="$tools:$PATH"
spx llgo -h
```

The frontend uses SPX's own ixgo and XGo packages to generate Go source.
LLGo compiles the translated game. Place flags before the project directory.
For either release target, choose a new output directory outside the
project's `assets/` and the Web template.

## Web release

Unpack the SPX 4.0.4 Web template and locate the directory containing
`index.html`, `runner.html`, `lab/` and `engine.wasm`. Use LLVM 23,
Emscripten 6.0.8 and the Binaryen version pinned in the LLGo checkout's
`.github/actions/setup-binaryen/action.yml`. Configure Emscripten and
`WASMOPT` to use the same installation.

```sh
export EM_BINARYEN_ROOT=/path/to/binaryen
export WASMOPT="$EM_BINARYEN_ROOT/bin/wasm-opt"
spx llgo -spx "$PWD" -llgo /path/to/llgo/bin/llgo \
  -web /path/to/spx_web -o web-release tutorial/02-Dragon
```

The `-llgo` flag defaults to `llgo` on `PATH`. The [packer](web.go)
stages a private SPX module, retains the JavaScript bridge, memory
filesystem and input session, and compiles for `GOOS=js GOARCH=wasm`.
The browser runs the compiled game without ixgo. The
[compiled runtime](_web/ispx.go) mounts resources on `Build`, invokes
the game entry on `Run` and requests engine exit on `Shutdown`.

Serve `web-release/` at the origin root with the SPX Web server. Keep
the template's isolation headers and serve `.wasm` as `application/wasm`.
Check that Start, Stop and a second Start all work. Deploy `ispx.wasm`,
its matching `go.wasm.exec.js` loader and `game.zip` together. The ZIP
holds assets and optional builder metadata. Rebuild the Wasm module and
loader whenever a script changes.

The compiler uses `-O3 -pclntab=none` and `llgo.wasm.fibercache`. With
the single-worker linear Wasm GC, the cache holds up to four cleared,
rooted pairs of default Fiber and Asyncify stacks (1 MiB total on wasm32).
Larger and custom stacks bypass reuse. SPX also optimizes generated
procedures that only stop themselves and direct list queries with known
receiver types. Ambiguous calls retain their original behavior. Compilation
errors stop the build.

When profiling, measure game updates separately from engine frames and
browser refresh callbacks. Script scheduling and hidden monitor dispatch
can still dominate frame time.

## Native release

Use Darwin/arm64, LLVM 23 with static libraries, Clang, LLD, pkg-config,
BDWGC and static zstd. Both native modes require `LLGO_ROOT` pointing to
a compatible LLGo checkout with `jit.Context.BuildLibrary` and
`jit/native/loader.h`. For `-engine` use the runtime version recorded in
[the runtime lock](../../../../internal/release/runtime.lock.json) and
keep the matching `.pck` beside the executable.

```sh
export LLGO_ROOT=/path/to/llgo
export LLVM_CONFIG="$(command -v llvm-config)"
export LLGO_SPX_ENGINE="$(go env GOPATH)/bin/gdspxrt4.0.4"
spx llgo -spx "$PWD" -engine "$LLGO_SPX_ENGINE" -o release tutorial/00-Hello
(cd release && ./gdspxrt --path .)
```

Ship the whole directory, including `.godot/extension_list.cfg`. It includes
the project template, assets, engine, pack and native extension. Keep
`libgc.dylib`, `liborc_rt_osx.a` and `game.llgo` alongside the extension
in `lib/`. The release runs without Go, the source checkout, an LLGo cache
or a separate LLVM installation.

For a script-only update, regenerate the library image and relaunch the
engine. Rebuild the release when assets or the host change.

```sh
spx llgo -spx "$PWD" -o release/lib/game.llgo tutorial/00-Hello
(cd release && ./gdspxrt --path .)
```

The [native compiler helper](_native/main.go) builds the image using the
LLGo checkout's dependencies. The image contains LLVM bitcode, dependency
archives and runtime metadata. Reuse skips source translation and lowering.
ORC still generates and links machine code on startup. Only load trusted
images. They may contain readable strings and source paths.

Godot enters the [native extension](_native/bridge.cpp) through `gdspx_init`.
The loader calls the extension's validator to check the guest export and
its signature before initializing LLGo and its packages. The extension
then forwards the resolver, library and callback table to the guest.
SPX calls `main.main` at scene initialization. The code, callbacks and
GC roots stay live until process exit.

## Tests

```sh
go test -count=1 ./cmd/spx/internal/llgobuild
```

The Web tests translate `tutorial/02-Dragon`, check the browser dependency
graph for ixgo, run list and restart tests, and exercise packaging with
compiler stubs. Set `LLGO_ROOT` and `LLGO_SPX_ENGINE` as above to include
the native smoke test. It deletes the temporary project, moves the release
and checks startup, a later frame and a clean headless exit.
