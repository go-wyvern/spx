//go:build js && wasm && ispx_go2wasm

package ispx

const guestEntrySource = `package main
import "github.com/goplus/spx/v4/pkg/ispx"
func Go2WasmStart(){ispx.RegisterGuest(main)}
`

// BuildFS serializes registration. The WebAssembly call only passes main
// back to the host. Run invokes it on the original ispxStart goroutine.
var registering *func()

// RegisterGuest is called once by a linked game during instantiation.
func RegisterGuest(entry func()) {
	if registering == nil || *registering != nil || entry == nil {
		panic("ispx: invalid guest registration")
	}
	*registering = entry
}

func registerGuest(start func()) (entry func()) {
	registering = &entry
	defer func() { registering = nil }()
	start()
	return entry
}
