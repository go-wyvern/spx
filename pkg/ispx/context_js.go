//go:build js && wasm

package ispx

import (
	"errors"
	"syscall/js"

	"github.com/go-wyvern/go2wasm/exec"
)

func defaultContext() (*Context, error) {
	host := js.Global().Get("ispx_host")
	if isJSNil(host) {
		return nil, errors.New("ispx: missing go2wasm host")
	}
	var module []byte
	compiler := guestCompiler()
	if compiler != nil {
		var ok bool
		module, ok = copyBytesFromJS(js.Global().Get("ispx_host_interface"))
		if !ok {
			return nil, errors.New("ispx: invalid running host interface")
		}
	}
	return exec.NewWebContext(host, module, compiler), nil
}
