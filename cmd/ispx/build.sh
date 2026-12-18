#!/bin/bash
set -euo pipefail

usage() {
    echo "Usage: $0 [--base | --split]"
    echo "Build the LLGo host and loader. --split puts the compiler in compiler/ for runweb."
}

profile="${SPX_ISPX_PROFILE:-base}"
if [ "$#" -gt 1 ]; then
    usage >&2
    exit 2
fi
if [ "$#" -eq 1 ]; then
    case "$1" in
        --base|--split|--ai) profile="${1#--}" ;;
        -h|--help) usage; exit 0 ;;
        *) usage >&2; exit 2 ;;
    esac
fi
case "$profile" in
    base|split) ;;
    ai) echo "The AI profile is unavailable with LLGo." >&2; exit 2 ;;
    *) echo "Invalid SPX_ISPX_PROFILE: $profile (expected base)" >&2; exit 2 ;;
esac

llgo="${LLGO:-llgo}"
case "$llgo" in
    /*) ;;
    */*) llgo="$PWD/$llgo" ;;
esac
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd -- "$script_dir"
# The SPX installer pins its own toolchain. Let Go honor the higher
# minimum version in this module when invoked by that installer.
if [ "${GOTOOLCHAIN:-}" = go1.26.5 ]; then
    export GOTOOLCHAIN=go1.26.5+auto
fi
if [[ -z "${LLGO_LLI_ARCHIVE:-}" && -n "${LLGO_ROOT:-}" ]]; then
    export LLGO_LLI_ARCHIVE="$LLGO_ROOT/benchmark/wasm/lli/build/liblli-compiler.a"
fi
if [[ ! -f "${LLGO_LLI_ARCHIVE:-}" ]]; then
    echo "Set LLGO_LLI_ARCHIVE to liblli-compiler.a built with LLGo's build-host.sh --with-compiler." >&2
    exit 1
fi
# These generators run on the build machine. Both use the same js/wasm API.
packages=(github.com/goplus/spx/v4 github.com/goplus/spx/v4/pkg/scratchcompat github.com/goplus/spx/v4/pkg/spx fmt math strconv)
(
    unset GOOS GOARCH
    go run github.com/xgo-dev/llgo/chore/llihost -o register_js_wasm.go "${packages[@]}"
    go run github.com/xgo-dev/llgo/chore/wasmimports -handles -o imports.zip "${packages[@]}"
)
common_tags=llgo.dylink,llgo.wasm.fibercache,llgo.wasm.nocallers
build_host() {
    local out="$1" tags="$2" marker
    shift 2
    mkdir -p "$out"
    GOOS=js GOARCH=wasm "$llgo" build -tags="$tags" -pclntab=none "$@" \
        -goroutine-stack-size=512KB -o "$out/ispx.wasm" .
    # The Emscripten factory in each loader belongs to that specific binary.
    if ! IFS= read -r marker < "$out/wasm_exec.js" || [ "$marker" != "// llgo-wasm: ispx.wasm" ]; then
        echo "Missing matching LLGo loader for $out/ispx.wasm" >&2
        exit 1
    fi
}

compiler_dir="$script_dir"
if [[ "$profile" == split ]]; then
    compiler_dir="$script_dir/compiler"
fi
build_host "$compiler_dir" "llgo.lli,llgo.wasmcompiler,$common_tags" -O1
if [[ "$profile" == split ]]; then
    build_host "$script_dir" "$common_tags" -O3 -lto=full
fi
