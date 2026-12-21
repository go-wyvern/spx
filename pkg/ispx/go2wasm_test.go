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
		got, err := loadProject(ctx, files)
		if err != nil || !bytes.Equal(got.Wasm, wasm) {
			t.Fatalf("loadProject = %v, %v", got, err)
		}
	}
	for _, files := range []memfs.FS{
		{"host.wasm": wasm, "game.wasm": wasm},
		{"go2wasm.json": []byte(`{"host":"Z3Vlc3Q=","guest":"Z3Vlc3Q="}`)},
		{"go2wasm.json": []byte("?")},
		{"main.spx": []byte("?")},
	} {
		if _, err := loadProject(ctx, files); err == nil {
			t.Errorf("accepted invalid files %v", files)
		}
	}
}
