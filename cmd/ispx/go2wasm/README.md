# Building the SPX WebAssembly Host with go2wasm

This module builds the original SPX packages, scratchcompat, the Web runner and the shared control package into `ispx.wasm`. The runner and loader come from this directory. The SPX packages in `go.mod` match the official Web release. Set `SPX_WEB_VERSION=v4.0.4` to enforce that version, or `SPX_WEB_VERSION=dev` to use the repository root with a matching development engine. The build uses a temporary module file to select the compiler checkout for both the native builder and the compiler embedded in the Host.

From the SPX repository root, run

```sh
export GO2WASM_COMPILER_DIR=/absolute/path/to/go2wasm
SPX_WEB_VERSION=v4.0.4 sh cmd/ispx/go2wasm/build.sh /tmp/ispx-go2wasm
(cd cmd/ispx/go2wasm && GOWORK=off go test ./...)
```

The output includes the Host, build metadata, `javascript.js` from the compiler and the SPX loader `native.js`. Use an independent copy of the SPX web release for each engine. Leave the ixgo copy unchanged. In the go2wasm copy, install these files and load the JS module `native.js` after `game.js`. The loader instantiates the Host, publishes its type interface and dispatches pending work after engine callbacks.

A project may contain a precompiled `game.wasm` or source files. The Guest imports the Host's memory, function table and package interfaces. Its `Go2WasmStart` function calls `control.Start(main)`. The Host owns the event loop, the SPX input session and teardown. Rebuild Guests against the exact Host used for playback.

Set `GO2WASM_RUNNER_BENCH=1` to expose the preparation, XGo and Guest compilation callbacks used by go2wasm-bench. For precompiled Guests alone, `GO2WASM_RUNNER_PRECOMPILED=1` omits the source compiler. The regular ixgo build and its base and AI profiles remain independent.
