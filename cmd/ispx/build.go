//go:build !js

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/goplus/spx/v4/pkg/ispx"
	"github.com/xgo-dev/llgo/interp"
)

// The desktop and browser builds of ispx use the same target. Only the
// desktop side needs LLVM or the project sources.
func main() {
	host := flag.String("host", "ispx.wasm", "matching LLGo Web host")
	output := flag.String("o", "game.llgo", "script module output")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ispx [-host ispx.wasm] [-o game.llgo] project-directory")
		os.Exit(2)
	}
	if err := compileProject(flag.Arg(0), *host, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compileProject(dir, host, output string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	files := make(map[string][]byte)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || (filepath.Ext(name) != ".spx" && filepath.Ext(name) != ".xgo") {
			continue
		}
		files[name], err = os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("ispx: no .spx or .xgo files in %s", dir)
	}
	ctx := interp.NewContext()
	ctx.Target = interp.TargetJSModule
	ctx.ModuleHost, err = os.ReadFile(host)
	if err != nil {
		return err
	}
	if len(ctx.ModuleHost) == 0 {
		return fmt.Errorf("ispx: empty host %s", host)
	}
	if err := ispx.Init(ctx); err != nil {
		return err
	}
	ir, err := ispx.Build(files)
	if err != nil {
		return err
	}
	return os.WriteFile(output, ir, 0644)
}
