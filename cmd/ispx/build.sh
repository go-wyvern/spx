#!/bin/bash
set -euo pipefail

usage() {
    echo "Usage: $0 [--base]"
    echo "Build ispx.wasm and go.wasm.exec.js with LLGo."
    echo "Set LLGO to an executable or LLGO_ROOT to a local LLGo checkout."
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
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
if [[ -n "${LLGO_ROOT:-}" ]]; then
    LLGO_ROOT="$(cd -- "$LLGO_ROOT" && pwd)"
    if [[ -z "${LLGO:-}" ]]; then
        LLGO="$work/llgo"
        (cd "$LLGO_ROOT" && unset GOOS GOARCH && GOWORK=off CGO_ENABLED=1 go build -o "$LLGO" ./cmd/llgo)
    fi
fi
case "${LLGO:-llgo}" in
    /*) ;;
    */*) LLGO="$PWD/$LLGO" ;;
esac

cd -- "$script_dir"
# LLGo generates a loader specific to this host. Publish the pair only after
# the build succeeds so a stale wasm_exec.js cannot mask a missing loader.
GOOS=js GOARCH=wasm "${LLGO:-llgo}" build -O1 -pclntab=none -o "$work/ispx.wasm" .
if [[ ! -s "$work/wasm_exec.js" || ! -s "$work/ispx.wasm" ]]; then
    echo "LLGo must generate both ispx.wasm and wasm_exec.js." >&2
    exit 1
fi
mv "$work/wasm_exec.js" go.wasm.exec.js
mv "$work/ispx.wasm" ispx.wasm
