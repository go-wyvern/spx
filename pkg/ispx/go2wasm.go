package ispx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"github.com/go-wyvern/go2wasm/exec"
	_ "github.com/goplus/spx/v4/pkg/scratchcompat"
)

// Precompiled guests and source projects share the same lifecycle.
func loadProject(ctx *Context, fsys fs.FS) (*exec.Package, error) {
	if _, err := fs.Stat(fsys, "host.wasm"); err == nil {
		return nil, errors.New("ispx: cannot replace the running host")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if data, err := fs.ReadFile(fsys, "game.wasm"); err == nil {
		return &exec.Package{Wasm: data}, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// Release versions of game.js forward only JSON and project scripts.
	if data, err := fs.ReadFile(fsys, "go2wasm.json"); err == nil {
		var pair struct{ Host, Guest []byte }
		if err := json.Unmarshal(data, &pair); err != nil {
			return nil, fmt.Errorf("go2wasm.json: %w", err)
		}
		if len(pair.Host) != 0 {
			return nil, errors.New("ispx: cannot replace the running host")
		}
		return &exec.Package{Wasm: pair.Guest}, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return compileSources(ctx, fsys)
}
