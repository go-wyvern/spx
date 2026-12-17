#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
    echo "usage: sh build.sh llgo-root output" >&2
    exit 2
fi
root=$1
output=$2
set --
config=${LLVM_CONFIG:-llvm-config}
version=$("$config" --version)
if [ "${version%%.*}" != 23 ]; then
    echo "llgo-jit requires LLVM 23, found $version" >&2
    exit 1
fi

# Use the same LLVM installation for the compiler, headers and libraries.
bindir=$("$config" --bindir)
libdir=$("$config" --libdir)
orc_rt=$("$bindir/clang" --print-file-name=liborc_rt_osx.a)
# Only the Godot entry point is public. Dead-strip unused LLVM components
# and keep all non-system runtime dependencies in the release directory.
zstd=$(pkg-config --variable=libdir libzstd)/libzstd.a
gc=$(pkg-config --variable=libdir bdw-gc)/libgc.dylib
dest=$(dirname "$output")
cp -f "$orc_rt" "$gc" "$dest/"
set -- "$@" -dynamiclib -fvisibility=hidden \
    -Wl,-exported_symbol,_gdspx_init -Wl,-dead_strip \
    "-Wl,-install_name,@rpath/$(basename "$output")" \
    "-L$libdir" $("$config" --link-static --libs orcjit native irreader) \
    -lm -lz "$zstd" -lxml2
exec "$bindir/clang++" -std=c++17 -fno-exceptions -O2 \
    -I"$("$config" --includedir)" -I"$root" "$(dirname "$0")/bridge.cpp" "$root/jit/native/loader.cpp" \
    "$@" -o "$output"
