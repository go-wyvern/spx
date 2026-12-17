# SPX Web compiler

[Build and run a game with LLGo](LLGO.md) from the SPX repository root.
`ispx-build` compiles project sources and the SPX runtime into one
`game.llgo` image. The normal Web runner loads that image with
`Go.runIR` and loads the Godot engine separately.

The optional AI profile is unavailable with this runtime. The `ai`
submodule retains the Builder dependency metadata and JavaScript transport.

Run the loader and Web runner tests with `python3 cmd/ispx/build_test.py`
and `node --test cmd/ispx/tests/*.test.cjs`.
