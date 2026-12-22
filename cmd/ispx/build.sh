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
export GOWORK=off GOFLAGS=
version="${SPX_WEB_VERSION:-dev}"
tags="go2wasm_wide${SPX_ISPX_TAGS:+,$SPX_ISPX_TAGS}"
if [[ ! "$version" =~ ^[[:alnum:]_.+-]+$ || ! "$tags" =~ ^[[:alnum:]_.]+(,[[:alnum:]_.]+)*$ ]]; then
    echo "Expected a Web release version and comma-separated Go build tags" >&2
    exit 2
fi
compiler="${GO2WASM_COMPILER_DIR:-}"
if [[ -z "$compiler" ]]; then
    go mod download github.com/go-wyvern/go2wasm
    compiler="$(go list -m -f '{{.Dir}}' github.com/go-wyvern/go2wasm)"
fi
compiler="$(cd "$compiler" && pwd)"
module=github.com/goplus/spx/v4
root="$(cd "$script_dir/../.." && pwd)"
if [[ "$version" == dev ]]; then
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
    go mod download "$module@$version"
    release="$(go env GOMODCACHE)/$module@$version"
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
        -require="$module@$version" -require=github.com/go-wyvern/go2wasm@v0.0.0
fi
export GOFLAGS="\"-modfile=$work/host.mod\""
go mod edit -replace="$module=$bindings" -replace="github.com/go-wyvern/go2wasm=$compiler"

# Supply the runtime-specific equivalent of gid's Go assembly fast path.
# Older toolchains use gid's portable Stack-based implementation.
gid=$(go list -mod=mod -f '{{.Dir}}' github.com/visualfc/gid)
mkdir "$work/gid"
cp "$gid/go.mod" "$gid/gid_slow.go" "$work/gid/"
if grep -q '^func GoroutineID() uint64' "$compiler/internal/runtime/api.go" 2>/dev/null; then
    cat > "$work/gid/gid.go" <<'GO'
package gid

import "runtime"

func Get() uint64 { return runtime.GoroutineID() }
GO
else
    sed '/^\/\/go:build /d' "$gid/gid.go" > "$work/gid/gid.go"
fi
go mod edit -replace="github.com/visualfc/gid=$work/gid"

source_dir=$(GOOS=js GOARCH=wasm CGO_ENABLED=0 go list -mod=mod -tags="$tags" -f '{{.Dir}}' "$module/pkg/ispx")
if [[ ! "$source_dir" -ef "$root/pkg/ispx" ]]; then
    echo "Expected checkout pkg/ispx, got $source_dir" >&2
    exit 1
fi

shared=(-share "$module" -share "$module/pkg/scratchcompat")
if [[ "$profile" == ai ]]; then
    shared+=(-share github.com/goplus/builder/tools/ai)
fi
go run -mod=mod -tags=go2wasm_wide github.com/go-wyvern/go2wasm/cmd/go2wasm build \
    -buildmode=host -mod=mod -tags="$tags" -intbits=64 -wallclock -max-memory-pages=16384 \
    "${shared[@]}" -o "$out/ispx.wasm" .
