//go:build !js

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/goplus/spx/v4/pkg/ispx"
)

func main() {
	output := flag.String("o", "game.llgo", "LLGo image output path")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ispx [-o game.llgo] project-directory")
		os.Exit(2)
	}
	if err := compileProject(flag.Arg(0), *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compileProject(dir, output string) error {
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
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		files[name] = data
	}
	ir, err := ispx.Build(files)
	if err != nil {
		return err
	}
	return os.WriteFile(output, ir, 0644)
}
