#!/bin/bash
set -euo pipefail

usage() {
    echo "Usage: $0 [--base|--ai|--go2wasm]"
    echo "Build ispx.wasm; SPX_ISPX_PROFILE selects base, ai or go2wasm (default: ai)."
}

profile="${SPX_ISPX_PROFILE:-ai}"
if [ "$#" -gt 1 ]; then
    usage >&2
    exit 2
fi
if [ "$#" -eq 1 ]; then
    case "$1" in
        --base|--ai|--go2wasm) profile="${1#--}" ;;
        -h|--help) usage; exit 0 ;;
        *) usage >&2; exit 2 ;;
    esac
fi

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
case "$profile" in
    base|go2wasm) module_dir="$script_dir" ;;
    ai) module_dir="$script_dir/ai" ;;
    *) echo "Invalid SPX_ISPX_PROFILE: $profile (expected base, ai or go2wasm)" >&2; exit 2 ;;
esac

mkdir -p "${SPX_ISPX_OUT:-$script_dir}"
out="$(cd "${SPX_ISPX_OUT:-$script_dir}" && pwd)"
cd "$module_dir"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unset GOOS GOARCH
export GOWORK=off GOFLAGS= SPX_WEB_VERSION="${SPX_WEB_VERSION:-dev}"
compiler="${GO2WASM_COMPILER_DIR:-}"
if [[ -z "$compiler" ]]; then
    go mod download github.com/go-wyvern/go2wasm
    compiler="$(go list -m -f '{{.Dir}}' github.com/go-wyvern/go2wasm)"
fi
compiler="$(cd "$compiler" && pwd)"
module=github.com/goplus/spx/v4
root="$(cd "$script_dir/../.." && pwd)"
export SPX_ISPX_SOURCE="$root/pkg/ispx"
if [[ "$SPX_WEB_VERSION" == dev ]]; then
    cp go.mod "$work/host.mod"
    cp go.sum "$work/host.sum"
    bindings="$root"
else
    if [[ "$profile" == ai ]]; then
        echo "AI requires the development SPX checkout" >&2
        exit 2
    fi
    # Match the renderer's engine ABI while always using this checkout's
    # cmd/ispx and pkg/ispx. Never modify the Go module cache.
    go mod download "$module@$SPX_WEB_VERSION"
    release="$(go env GOMODCACHE)/$module@$SPX_WEB_VERSION"
    bindings="$work/spx"
    mkdir -p "$bindings/pkg"
    for file in "$release"/*; do
        [[ "$file" == "$release/pkg" ]] || ln -s "$file" "$bindings/"
    done
    for file in "$release/pkg"/*; do
        [[ "$file" == "$release/pkg/ispx" ]] || ln -s "$file" "$bindings/pkg/"
    done
    ln -s "$root/pkg/ispx" "$bindings/pkg/ispx"
    cp "$release/go.mod" "$work/host.mod"
    cp "$release/go.sum" "$work/host.sum"
    chmod u+w "$work/host.mod" "$work/host.sum"
    go mod edit -modfile="$work/host.mod" -module="$module/cmd/ispx" \
        -require="$module@$SPX_WEB_VERSION" -require=github.com/go-wyvern/go2wasm@v0.0.0
fi
export GOFLAGS="-modfile=$work/host.mod"
go mod edit -replace="$module=$bindings" -replace="github.com/go-wyvern/go2wasm=$compiler"
go run -mod=mod -tags go2wasm_wide "$script_dir/build_go2wasm.go" -o "$out/ispx.wasm"
cp -f "$compiler/web/javascript.js" "$out/javascript.js"
chmod u+w "$out/javascript.js"
cp "$script_dir/web/go2wasm.js" "$out/native.js"
