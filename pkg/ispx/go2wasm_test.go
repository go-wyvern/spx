//go:build js && wasm && ispx_go2wasm

package ispx

import (
	"bytes"
	"testing"

	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
)

func TestGuestSelection(t *testing.T) {
	ctx := new(Context)
	wasm := []byte("guest")
	for _, files := range []memfs.FS{
		{"game.wasm": wasm, "main.spx": []byte("?"), "go2wasm.json": []byte("?")},
		{"go2wasm.json": []byte(`{"guest":"Z3Vlc3Q="}`), "main.spx": []byte("?")},
	} {
		got, err := ctx.gameBytes(files)
		if err != nil || !bytes.Equal(got, wasm) {
			t.Fatalf("gameBytes = %q, %v", got, err)
		}
	}
	for _, files := range []memfs.FS{
		{"host.wasm": wasm, "game.wasm": wasm},
		{"go2wasm.json": []byte(`{"host":"Z3Vlc3Q=","guest":"Z3Vlc3Q="}`)},
		{"go2wasm.json": []byte("?")},
		{"main.spx": []byte("?")},
	} {
		if _, err := ctx.gameBytes(files); err == nil {
			t.Errorf("accepted invalid files %v", files)
		}
	}
}

func TestRegistrationDoesNotStartTheGame(t *testing.T) {
	called := 0
	for i := 0; i < 2; i++ {
		entry := registerGuest(func() { RegisterGuest(func() { called++ }) })
		if entry == nil || called != i || registering != nil {
			t.Fatal("registration must only capture main")
		}
		entry()
	}
	if called != 2 {
		t.Fatal("missing call to main")
	}
}
