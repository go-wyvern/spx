#!/bin/bash
set -euo pipefail

usage() {
    echo "Usage: $0 [--base]"
    echo "Install LLGo's browser loader for self-contained game.llgo images."
    echo "Set LLGO_ROOT to use a matching local LLGo checkout."
}

profile="${SPX_ISPX_PROFILE:-base}"
if [ "$#" -gt 1 ]; then
    usage >&2
    exit 2
fi
case "${1:-}" in
    --base|--ai) profile="${1#--}" ;;
    -h|--help) usage; exit 0 ;;
    "") ;;
    *) usage >&2; exit 2 ;;
esac
case "$profile" in
    base) ;;
    ai) echo "The AI profile is unavailable with LLGo." >&2; exit 2 ;;
    *) echo "Invalid SPX_ISPX_PROFILE: $profile (expected base)" >&2; exit 2 ;;
esac

# The SPX runtime is linked into the application by interp.CompileIR.
# Install the generic loader without producing a second logic module.
root="${LLGO_ROOT:-}"
if [ -n "$root" ]; then
    root="$(cd -- "$root" && pwd)"
fi
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
if [ -z "$root" ]; then
    root="$(go list -m -f '{{.Dir}}' github.com/xgo-dev/llgo)"
fi
loader="$root/targets/wasm_exec.js"
if ! grep -q 'static async runIR(' "$loader"; then
    echo "LLGo loader with Go.runIR required at $loader" >&2
    exit 1
fi
cp "$loader" go.wasm.exec.js
