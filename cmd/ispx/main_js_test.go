//go:build js && wasm

package main

import (
	"errors"
	"strings"
	"syscall/js"
	"testing"

	"github.com/goplus/spx/v4/pkg/ispx"
	"github.com/xgo-dev/llgo/interp"
)

func TestBrowserHost(t *testing.T) {
	ctx := newInterpreter()
	if err := ispx.Init(ctx); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ispx_build", "ispx_start", "ispx_stop"} {
		if js.Global().Get(name).Type() != js.TypeFunction {
			t.Fatalf("missing browser entry point %s", name)
		}
	}

	// Until LLGo ships the in-process backend, never fall back to
	// instantiating the standalone WebAssembly image inside this host.
	if _, err := ctx.CompileIR("main.go", []byte("package main; func main() {}")); !errors.Is(err, interp.ErrUnsupported) {
		t.Fatalf("unexpected LLGo browser compiler result: %v", err)
	}
	if _, err := ispx.Build(map[string][]byte{"main.spx": []byte("onStart => {}")}); err == nil || !strings.Contains(err.Error(), "LLGo browser compilation") {
		t.Fatalf("unexpected source build result: %v", err)
	}
	if _, err := ispx.Run([]byte("LLGOWM01")); err == nil || !strings.Contains(err.Error(), "standalone Wasm") {
		t.Fatalf("legacy image passed the host guard: %v", err)
	}
	invalid := []byte("invalid script IR")
	wantCode, wantErr := ctx.RunIR(invalid)
	if code, err := ispx.Run(invalid); wantErr == nil || err == nil || code != wantCode || err.Error() != wantErr.Error() {
		t.Fatalf("Run() = %d, %v, expected LLGo result %d, %v", code, err, wantCode, wantErr)
	}
}
