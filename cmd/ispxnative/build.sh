#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPT_DIR/../internal/macos_go_toolchain.sh"
configure_macos_go_toolchain

GOOS="$(go env GOOS)"
GOARCH="$(go env GOARCH)"

case "${GOOS}" in
    darwin)  EXT="dylib" ;;
    linux)   EXT="so" ;;
    windows) EXT="dll" ;;
    *)
        echo "Unsupported OS: ${GOOS}" >&2
        exit 1
        ;;
esac

LDFLAGS=""
if [[ "${GOOS}" == "windows" ]]; then
    LDFLAGS="-extldflags=-Wl,--allow-multiple-definition"
fi

# Build the host without embedding a second copy of the compiler in the library.
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
GO2WASM_RUNNER_PRECOMPILED=1 SPX_ISPX_OUT="$work" bash "$SCRIPT_DIR/../ispx/build.sh" --base
python3 - "$SCRIPT_DIR" "$work" <<'PYHOST'
import json, pathlib, sys
root, work = map(pathlib.Path, sys.argv[1:])
host = root.parent.parent / "pkg/ispx/native_host.wasm"
(work / "overlay.json").write_text(json.dumps({"Replace": {str(host): str(work / "ispx.wasm")}}))
PYHOST
go build -overlay "$work/overlay.json" -tags go2wasm_wide,ispx_embed -buildmode c-shared -ldflags "${LDFLAGS}" -o "gdspx-${GOOS}-${GOARCH}.${EXT}"
