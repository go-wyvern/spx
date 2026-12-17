//go:build !js

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/goplus/spx/v4/pkg/ispx"
)

func main() {
	output := flag.String("o", "game.llgo", "LLGo image output path")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [-o game.llgo] project-directory\n", filepath.Base(os.Args[0]))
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
	// Projects unpacked from an archive often only have scripts and assets.
	// Keep an existing build module, or use the checkout that built the CLI.
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	if !hasModule(wd) {
		_, file, _, ok := runtime.Caller(0)
		if !ok || !filepath.IsAbs(file) || !hasModule(filepath.Dir(file)) {
			return fmt.Errorf("run ispx-build from the SPX checkout or a module that depends on SPX")
		}
		if err := os.Chdir(filepath.Dir(file)); err != nil {
			return err
		}
		defer os.Chdir(wd)
	}
	ir, err := ispx.Build(files)
	if err != nil {
		return err
	}
	if !filepath.IsAbs(output) {
		output = filepath.Join(wd, output)
	}
	return os.WriteFile(output, ir, 0644)
}

func hasModule(dir string) bool {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if dir == parent {
			return false
		}
		dir = parent
	}
}
