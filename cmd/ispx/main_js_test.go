//go:build js && wasm

package main

import (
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

	if ctx.Mode != interp.JIT {
		t.Fatalf("unexpected compiler mode %v", ctx.Mode)
	}
	if ctx.Imports != nil {
		if _, err := ctx.Import("github.com/goplus/spx/v4"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ispx.Run([]byte("LLGOWM01")); err == nil || !strings.Contains(err.Error(), "standalone Wasm") {
		t.Fatalf("legacy image passed the host guard: %v", err)
	}
	invalid := []byte("invalid script IR")
	wantCode, wantErr := ctx.Run(invalid)
	if code, err := ispx.Run(invalid); wantErr == nil || err == nil || code != wantCode || err.Error() != wantErr.Error() {
		t.Fatalf("Run() = %d, %v, expected LLGo result %d, %v", code, err, wantCode, wantErr)
	}
}
