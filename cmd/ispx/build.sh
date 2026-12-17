#!/bin/bash
set -euo pipefail

usage() {
    echo "Usage: $0 [--base]"
    echo "Build the LLGo interpreter host as ispx.wasm."
}

profile="${SPX_ISPX_PROFILE:-base}"
if [ "$#" -gt 1 ]; then
    usage >&2
    exit 2
fi
if [ "$#" -eq 1 ]; then
    case "$1" in
        --base|--ai) profile="${1#--}" ;;
        -h|--help) usage; exit 0 ;;
        *) usage >&2; exit 2 ;;
    esac
fi
case "$profile" in
    base) ;;
    ai) echo "The AI profile is unavailable with LLGo." >&2; exit 2 ;;
    *) echo "Invalid SPX_ISPX_PROFILE: $profile (expected base)" >&2; exit 2 ;;
esac

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd -- "$script_dir"
# The SPX installer pins its own toolchain. Let Go honor the higher
# minimum version in this module when invoked by that installer.
if [ "${GOTOOLCHAIN:-}" = go1.26.5 ]; then
    export GOTOOLCHAIN=go1.26.5+auto
fi
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "$script_dir/ispx.wasm" .
