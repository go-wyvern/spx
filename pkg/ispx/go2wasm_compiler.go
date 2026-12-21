//go:build js && wasm && ispx_go2wasm

package ispx

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall/js"
)

// The type interface comes from the running module's custom section. It is
// supplied by the player before main, so the compiler never embeds itself or
// assumes that another host has the same memory layout.
func (ctx *Context) prepareCompiler() (func(map[string][]byte) ([]byte, error), error) {
	if ctx.compileGuest != nil {
		return ctx.compileGuest, nil
	}
	value := js.Global().Get("ispx_host_interface")
	if value.IsUndefined() || value.IsNull() {
		return nil, errors.New("missing running host type interface")
	}
	data := make([]byte, value.Length())
	if js.CopyBytesToGo(data, value) != len(data) {
		return nil, errors.New("invalid host type interface")
	}
	build, err := ctx.Compiler.PrepareGuests(data)
	if err != nil {
		return nil, err
	}
	ctx.compileGuest = build
	return build, nil
}

func (ctx *Context) compileSources(fsys fs.FS) ([]byte, error) {
	if ctx.Compiler == nil || ctx.Transpile == nil {
		return nil, errors.New("this player requires a precompiled game.wasm")
	}
	files, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	generated := make(map[string][]byte)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		if strings.HasSuffix(name, ".spx") {
			source, err := ctx.Transpile(parserFS{fsys})
			if err != nil {
				return nil, fmt.Errorf("XGo: %w", err)
			}
			generated = map[string][]byte{"xgo_autogen.go": source}
			break
		}
		if strings.HasSuffix(name, ".go") {
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				return nil, err
			}
			generated[name] = data
		}
	}
	if len(generated) == 0 {
		return nil, errors.New("expected .spx scripts, generated Go, or game.wasm")
	}
	return ctx.compileGo(generated)
}

func (ctx *Context) compileGo(generated map[string][]byte) ([]byte, error) {
	generated["go2wasm_entry.go"] = []byte(guestEntrySource)
	build, err := ctx.prepareCompiler()
	if err != nil {
		return nil, err
	}
	return build(generated)
}
