# SPX Web interpreter

[Build the LLGo host and compile a game](LLGO.md) from the SPX repository
root. Run `bash cmd/ispx/build.sh` to produce `cmd/ispx/ispx.wasm` and its
matching `cmd/ispx/go.wasm.exec.js`. Compile the game once and pass
`game.llgo` and the project configuration to the browser.

The `ai` submodule retains the Builder dependency metadata and JavaScript
transport. The LLGo host does not yet implement the optional AI bindings.

Run the build script and browser asset tests with
`python3 cmd/ispx/build_test.py` and `node --test cmd/ispx/tests/*.test.cjs`.
