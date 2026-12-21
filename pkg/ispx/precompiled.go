//go:build ispx_precompiled

package ispx

import (
	"errors"
	"io/fs"

	"github.com/go-wyvern/go2wasm/exec"
)

func guestCompiler() exec.Compiler { return nil }
func compileSources(*Context, fs.FS) (*exec.Package, error) {
	return nil, errors.New("this player requires a precompiled game.wasm")
}
