//go:build !js || !wasm

package ispx

import (
	"context"
	"fmt"
	"os"

	"github.com/go-wyvern/go2wasm"
	"github.com/go-wyvern/go2wasm/compiler"
	"github.com/go-wyvern/go2wasm/exec"
)

// The native library embeds its own trusted host at build time. A developer
// running the package directly may point SPX_ISPX_HOST at a matching build.
func defaultContext() (*Context, error) {
	data, err := nativeHost()
	if err != nil {
		return nil, err
	}
	api, err := compiler.HostInterface(data)
	if err != nil {
		return nil, fmt.Errorf("ispx: host interface: %w", err)
	}
	ctx := context.Background()
	engine := go2wasm.New()
	engine.Output = os.Stdout
	host, err := engine.NewHost(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("ispx: create host: %w", err)
	}
	return exec.NewContextWithEntry(ctx, host, api, engine, "Go2WasmStart", []byte(nativeEntry)), nil
}

// Recover inside the guest while the original panic value is still available.
// An uncaught panic crossing the Wasm boundary would only expose a trap.
const nativeEntry = `package main
import (
 "fmt"
 "os"
)
func Go2WasmStart(){
 defer func(){
  if p:=recover(); p!=nil{
   fmt.Fprintln(os.Stderr, "ispxnative: interpreter exited with code 2:",p)
   os.Exit(2)
  }
 }()
 main()
}
`
