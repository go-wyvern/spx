#!/bin/sh
set -eu
here=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
compiler=$(cd "${GO2WASM_COMPILER_DIR:?set GO2WASM_COMPILER_DIR to the compiler checkout}" && pwd)
out=${1:-"$here/dist"}
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$here"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp go.mod "$work/local.mod"
cp go.sum "$work/local.sum"
export GOWORK=off GOFLAGS="-modfile=$work/local.mod"
go mod edit -replace="github.com/go-wyvern/go2wasm=$compiler"
# The SPX Go bindings and the renderer must expose the same engine API.
# Use the local checkout for development with a matching engine build.
if [ "${SPX_WEB_VERSION:-}" = dev ]; then
    go mod edit -replace="github.com/goplus/spx/v4=$(cd ../../.. && pwd)"
    test "$(go list -m -f '{{.Dir}}' github.com/goplus/spx/v4)" = "$(cd ../../.. && pwd)"
elif [ -n "${SPX_WEB_VERSION:-}" ]; then
    version=$(go list -m -f '{{if not .Replace}}{{.Version}}{{end}}' github.com/goplus/spx/v4)
    if [ "$version" != "$SPX_WEB_VERSION" ]; then
        echo "SPX bindings $version do not match web release $SPX_WEB_VERSION" >&2
        exit 1
    fi
fi
test "$(go list -m -f '{{.Dir}}' github.com/go-wyvern/go2wasm)" = "$compiler"
go run -tags go2wasm_wide ./build -o "$out/ispx.wasm"
cp "$compiler/web/javascript.js" "$out/javascript.js"
cp player.js "$out/native.js"
