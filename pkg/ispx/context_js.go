//go:build js && wasm

package ispx

import "github.com/go-wyvern/go2wasm/exec"

func defaultContext() (*Context, error) {
	return exec.NewContext(guestCompiler())
}
