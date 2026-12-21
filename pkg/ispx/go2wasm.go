//go:build js && wasm && ispx_go2wasm

package ispx

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"syscall/js"

	_ "github.com/goplus/spx/v4/pkg/scratchcompat"
)

// GuestCompiler is the subset of go2wasm/compiler.Engine used by ispx.
type GuestCompiler interface {
	PrepareGuests(host []byte, imports ...string) (func(map[string][]byte) ([]byte, error), error)
}

// ProjectFS presents the same borrowed project files to both XGo frontends.
type ProjectFS = parserFS

// Context holds the web compiler and its prepared state for this host.
// A nil compiler supports precompiled games only.
type Context struct {
	Compiler     GuestCompiler
	Transpile    func(ProjectFS) ([]byte, error)
	host         js.Value
	compileGuest func(map[string][]byte) ([]byte, error)
}

type program struct {
	exports js.Value
	main    func()
}

func initContext(ctx *Context, opts initOptions) (*Context, error) {
	if opts.optimizeSSA {
		return nil, errors.New("ispx: WithSSAOptimization requires ixgo")
	}
	if ctx == nil {
		ctx = &Context{}
	}
	ctx.host = js.Global().Get("ispx_host")
	if isJSNil(ctx.host) {
		return nil, errors.New("ispx: missing go2wasm host")
	}
	return ctx, nil
}

func (ctx *Context) gameBytes(fsys fs.FS) ([]byte, error) {
	if _, err := fs.Stat(fsys, "host.wasm"); err == nil {
		return nil, errors.New("ispx: cannot replace the running host")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if data, err := fs.ReadFile(fsys, "game.wasm"); err == nil {
		return data, nil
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
		return pair.Guest, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return ctx.compileSources(fsys)
}

func buildProgram(ctx *Context, fsys fs.FS) (result *program, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("ispx: build game: %v", p)
		}
	}()
	wasm, err := ctx.gameBytes(fsys)
	if err != nil {
		return nil, err
	}
	if len(wasm) == 0 {
		return nil, errors.New("empty game.wasm")
	}
	web := js.Global().Get("WebAssembly")
	module := web.Get("Module").New(copyBytesToJS(wasm))
	guest := web.Get("Instance").New(module, map[string]any{"host": ctx.host}).Get("exports")
	defer func() {
		if result == nil && guest.Get("__go2wasm_close").Type() == js.TypeFunction {
			guest.Call("__go2wasm_close")
		}
	}()
	if guest.Get("Go2WasmStart").Type() != js.TypeFunction || guest.Get("__go2wasm_close").Type() != js.TypeFunction {
		return nil, errors.New("ispx: missing game.wasm lifecycle entry")
	}
	for _, key := range []string{"memory", "__indirect_function_table"} {
		if !ctx.host.Get(key).Equal(guest.Get(key)) {
			return nil, fmt.Errorf("ispx: host/guest mismatch: %s", key)
		}
	}
	entry := registerGuest(func() { guest.Call("Go2WasmStart") })
	if entry == nil {
		return nil, errors.New("ispx: game did not register main")
	}
	js.Global().Set("ispx_guest_updates", 0)
	js.Global().Set("ispx_guest_error", false)
	return &program{exports: guest, main: entry}, nil
}

func runProgram(_ *Context, current *program) (int, error) {
	if current.main == nil {
		return 1, errors.New("ispx: rebuild before running again")
	}
	defer releaseProgram(current)
	previous := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(previous.Name(), previous.ErrorHandling())
	defer func() { flag.CommandLine = previous }()
	current.main()
	return 0, nil
}

func releaseProgram(p *program) {
	if p.main != nil {
		p.main = nil
		p.exports.Call("__go2wasm_close")
		p.exports = js.Undefined()
	}
}
