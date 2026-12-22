# Web host development

This fork supplies the Web host source. The go2wasm benchmark checks out a pinned SPX revision and passes its compiler checkout through `GO2WASM_COMPILER_DIR`. It builds `ispx.wasm` and the matching guests for each compiler revision. A change in go2wasm can change the host binary even when the SPX sources are unchanged.

The build script invokes the go2wasm CLI with `-buildmode=host`. Each `-share` exposes a package to games. The base host shares SPX and scratchcompat. The AI host also shares Builder AI. Native launchers are outside the scope of this fork.

## Web profiles

| Module | Purpose |
| --- | --- |
| `cmd/ispx` | Base SPX host, with no Builder AI dependency |
| `cmd/ispx/ai` | Host with Builder AI auto-import and JavaScript transport |

The browser assets and JavaScript tests remain shared under `cmd/ispx/web` and `cmd/ispx/tests`.

Run these commands from the repository root. Each profile uses its pinned go2wasm version by default. Set `GO2WASM_COMPILER_DIR` to use a local compiler checkout.

```sh
# Build the local host with AI (default).
bash cmd/ispx/build.sh

# Build the base host.
bash cmd/ispx/build.sh --base

# Select the base profile through buildctl and installation.
SPX_ISPX_PROFILE=base make build-wasm
```

`SPX_ISPX_PROFILE` accepts `base` or `ai` and defaults to `ai`, including local installation. An explicit `--base` or `--ai` argument overrides that environment setting. The only output is `cmd/ispx/ispx.wasm`. Set `SPX_ISPX_OUT` to choose a different output directory.

Official GitHub release Web bundles (normal, worker, minigame, and miniprogram) and production and development npm packages use only the base host. Builder builds its own AI-enabled host.

Only load trusted source projects and guest modules. Guests share the host's memory, function table and browser capabilities. Isolate the player from pages containing sensitive data.

Build selection and failure handling can be tested without downloading Go dependencies:

```sh
python3 cmd/ispx/build_test.py
```

To test AI locally, select the Go version from `internal/release/runtime.lock.json` using `GOTOOLCHAIN`, put Node on `PATH`, and run the following commands.

```sh
cd cmd/ispx/ai
go test ./...
GOOS=js GOARCH=wasm go test -exec="\"$(go env GOROOT)/lib/wasm/go_js_wasm_exec\"" ./...
```

From the repository root, `make generate` generates bindings and runtime files, then formats all three modules. Use `make generate-runtime` to regenerate CLI dependency metadata.

## Switching Builder AI between upstream and a fork

[ai/go.mod](ai/go.mod) is the source of truth for the Builder AI version and any temporary fork replacement. The CLI generates matching dependency metadata from it; do not edit `cmd/spx/internal/command/builderai/version_gen.go` by hand. Both interpreter modules use local SPX replacements for development.

When upgrading SPX before Builder AI supports the new version, first update the fork's SPX requirement and imports to the target version, then push that commit. Keep the AI module path as `github.com/goplus/builder/tools/ai`. A major SPX upgrade requires changing imports such as `/v4` to `/v5` inside the fork; a replacement alone cannot make those types compatible.

From the SPX repository root, select the fork and resolve a commit to a pinned Go module version:

```sh
ai_fork=github.com/joeykchen/builder/tools/ai
ai_fork_ref='<fork-commit-sha>'
ai_fork_version="$(go -C cmd/ispx/ai list -m -f '{{.Version}}' "$ai_fork@$ai_fork_ref")"

go -C cmd/ispx/ai mod edit \
  "-replace=github.com/goplus/builder/tools/ai=$ai_fork@$ai_fork_version"
go -C cmd/ispx/ai mod tidy
make generate-runtime
```

Keep the `require` entry on the official module and use a versioned remote `replace` for the fork. The metadata generator rejects local directory replacements so generated projects can resolve the same dependency on other machines.

Once upstream supports the target SPX version, remove the replacement before updating the requirement:

```sh
ai_upstream_ref='<upstream-commit-or-version>'
go -C cmd/ispx/ai mod edit -dropreplace=github.com/goplus/builder/tools/ai
go -C cmd/ispx/ai get "github.com/goplus/builder/tools/ai@$ai_upstream_ref"
go -C cmd/ispx/ai mod tidy
make generate-runtime
```

After either switch, run the AI native and WASM tests above, `go test ./cmd/spx/internal/command/builderai/...` from the repository root, and `bash cmd/ispx/build.sh --ai`. Commit the module files, generated CLI metadata, and AI registration changes together. Changes to the upstream API may also require adapting the bridge and its tests.

## Building the base host with go2wasm

The `--go2wasm` flag is an alias for `--base`. The original `pkg/ispx` lifecycle owns resources, input and shutdown. `exec.NewContext` binds to the current `ispx.wasm` instance.

`BuildFS` first looks for a precompiled `game.wasm` linked against the running host. If the file is absent, XGo's `BuildFSDir` generates Go from the project's `.spx` or `.xgo` scripts using the host's declarations. `ctx.CompileFile` compiles that source to Wasm bytes. Both paths call `ctx.Instantiate(wasm)` to link the guest and read its Go `main` function from the shared table via `__go2wasm_main`. Rebuild older precompiled guests against the new host.

`ispx.Run` calls `instance.Run()` on the startup goroutine. It releases the instance on return. `ispx.Shutdown` requests an engine exit and waits for the game to stop. A rebuild can discard an unused instance with `instance.Close()`.

From the SPX repository root, run

```sh
export GO2WASM_COMPILER_DIR=/absolute/path/to/go2wasm
export SPX_ISPX_OUT=/tmp/ispx-go2wasm
SPX_WEB_VERSION=v4.0.4 bash cmd/ispx/build.sh --go2wasm
```

Without `GO2WASM_COMPILER_DIR`, a standalone local build uses the compiler pinned by `cmd/ispx/go.mod`. The build takes `cmd/ispx` and `pkg/ispx` from this checkout and uses the release's SPX and scratchcompat bindings for its renderer. The default `SPX_WEB_VERSION=dev` uses the whole checkout and requires the matching development engine.

The v4.0.4 Web release uses Go's `gojs` imports. This host still requires the go2wasm JavaScript runtime. [go2wasm-bench](https://github.com/go-wyvern/go2wasm-bench) owns the Web loader and enables `game.wasm` in the release's `game.js`. To check a local build, stage the scripts from the matching compiler and bench checkouts.

```sh
web=$(mktemp -d)
cp "$SPX_ISPX_OUT/ispx.wasm" "$GO2WASM_COMPILER_DIR/web/javascript.js" "$web/"
cp /absolute/path/to/go2wasm-bench/games/player/native.js "$web/"
node cmd/ispx/tests/go2wasm.mjs "$web"
```

For an AI build with development bindings, add `--ai` to the Node command.
