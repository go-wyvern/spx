//go:build js && wasm

package main

import (
	"syscall/js"
	"testing"
)

func TestBrowserEntrypoints(t *testing.T) {
	for _, name := range []string{"ispx_build", "ispx_start", "ispx_stop", "ispx_input_session_status", "ispx_input_recording_finish"} {
		if js.Global().Get(name).Type() != js.TypeFunction {
			t.Errorf("missing JavaScript function %s", name)
		}
	}
}
