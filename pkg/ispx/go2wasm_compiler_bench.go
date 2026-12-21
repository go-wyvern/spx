//go:build js && wasm && ispx_go2wasm && ispx_bench && !ispx_precompiled

package ispx

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
)

// Benchmark-only entry points measure the same compileGo path used by
// ispx_build, excluding the source copy and Wasm instantiation on both sides.
func init() {
	js.Global().Set("go2wasm_transpile_bench", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return js.Global().Get("Error").New("expected script JSON")
		}
		var scripts map[string]string
		if err := json.Unmarshal([]byte(args[0].String()), &scripts); err != nil {
			return js.Global().Get("Error").New(err.Error())
		}
		files := memfs.FS{}
		for name, src := range scripts {
			files[name] = []byte(src)
		}
		clock := js.Global().Get("performance")
		started := clock.Call("now").Float()
		source, err := activeContext.Transpile(parserFS{files})
		elapsed := clock.Call("now").Float() - started
		if err != nil {
			return js.Global().Get("Error").New(err.Error())
		}
		data := js.Global().Get("Uint8Array").New(len(source))
		js.CopyBytesToJS(data, source)
		return map[string]any{"source": data, "elapsedMS": elapsed}
	}))
	js.Global().Set("go2wasm_prepare_bench", js.FuncOf(func(js.Value, []js.Value) any {
		clock := js.Global().Get("performance")
		start := clock.Call("now").Float()
		_, err := activeContext.prepareCompiler()
		elapsed := clock.Call("now").Float() - start
		if err != nil {
			return js.Global().Get("Error").New(err.Error())
		}
		return elapsed
	}))
	js.Global().Set("go2wasm_compile_bench", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return js.Global().Get("Error").New("expected generated Go bytes")
		}
		data, ok := copyBytesFromJS(args[0])
		if !ok {
			return js.Global().Get("Error").New("invalid generated Go bytes")
		}
		clock := js.Global().Get("performance")
		start := clock.Call("now").Float()
		wasm, err := activeContext.compileGo(map[string][]byte{"xgo_autogen.go": data})
		elapsed := clock.Call("now").Float() - start
		if err != nil {
			return js.Global().Get("Error").New(fmt.Sprint(err))
		}
		bytes := js.Global().Get("Uint8Array").New(len(wasm))
		js.CopyBytesToJS(bytes, wasm)
		return map[string]any{"compileMS": elapsed, "wasm": bytes}
	}))
}
