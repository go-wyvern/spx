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

# gid's wasm fast path uses Go assembly. Select its portable implementation
# in the temporary module without touching the source checkout or module cache.
gid=$(go list -mod=mod -f '{{.Dir}}' github.com/visualfc/gid)
mkdir "$work/gid"
cp "$gid/go.mod" "$gid/gid_slow.go" "$work/gid/"
sed '/^\/\/go:build /d' "$gid/gid.go" > "$work/gid/gid.go"
go mod edit -replace="github.com/visualfc/gid=$work/gid"

source_dir=$(GOOS=js GOARCH=wasm CGO_ENABLED=0 go list -mod=mod -tags="$tags" -f '{{.Dir}}' "$module/pkg/ispx")
if [[ ! "$source_dir" -ef "$root/pkg/ispx" ]]; then
    echo "Expected checkout pkg/ispx, got $source_dir" >&2
    exit 1
fi
shared=("$module" "$module/pkg/scratchcompat" github.com/go-wyvern/go2wasm/exec)
if [[ "$profile" == ai ]]; then
    shared+=(github.com/goplus/builder/tools/ai)
fi
int_bits=64
max_pages=16384
args=(-buildmode=host -mod=mod -tags="$tags" -intbits="$int_bits" -wallclock -max-memory-pages="$max_pages")
for pkg in "${shared[@]}"; do
    args+=(-share "$pkg")
done
go run -mod=mod -tags=go2wasm_wide github.com/go-wyvern/go2wasm/cmd/go2wasm build \
    "${args[@]}" -o "$out/ispx.wasm" .

# Keep the benchmark's build record in sync with the CLI arguments.
IFS=, read -ra tag_list <<< "$tags"
printf -v tags_json '"%s",' "${tag_list[@]}"
printf -v packages_json '"%s",' "${shared[@]}"
cat > "$out/ispx.wasm.build.json" <<EOF
{"spxVersion":"$version","hostBuildTags":[${tags_json%,}],"hostPackages":[${packages_json%,}],
 "intBits":$int_bits,"wallClock":true,"maxMemoryPages":$max_pages}
EOF
cp -f "$compiler/web/javascript.js" "$out/javascript.js"
chmod u+w "$out/javascript.js"
cp "$script_dir/web/go2wasm.js" "$out/native.js"
