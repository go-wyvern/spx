//go:build ignore

// Command build compiles the SPX Host and its shared package interfaces.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-wyvern/go2wasm/compiler"
)

const ispxPath = "github.com/goplus/spx/v4/pkg/ispx"

type inputPackage struct {
	ImportPath, Dir     string
	GoFiles, EmbedFiles []string
	Standard            bool
}

func main() {
	output := flag.String("o", "ispx.wasm", "output host")
	flag.Parse()
	if err := build(*output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(output string) error {
	args := []string{"list", "-mod=mod", "-deps", "-json=ImportPath,Dir,GoFiles,EmbedFiles,Standard"}
	tags := "go2wasm_wide,ispx_go2wasm"
	if os.Getenv("GO2WASM_RUNNER_PRECOMPILED") == "1" {
		tags += ",ispx_precompiled"
	}
	if os.Getenv("GO2WASM_RUNNER_BENCH") == "1" {
		tags += ",ispx_bench"
	}
	args = append(args, "-tags="+tags)
	args = append(args, ".")
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off")
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("resolve original runner: %w", err)
	}
	var inputs []inputPackage
	decoder := json.NewDecoder(bytes.NewReader(raw))
	for {
		var p inputPackage
		if err := decoder.Decode(&p); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		inputs = append(inputs, p)
	}
	deps := make(map[string]map[string][]byte)
	var app map[string][]byte
	spxVersion := os.Getenv("SPX_WEB_VERSION")
	for _, p := range inputs {
		if p.ImportPath == "github.com/goplus/ixgo" || strings.HasPrefix(p.ImportPath, "github.com/goplus/ixgo/") {
			return fmt.Errorf("ixgo dependency in go2wasm host: %s", p.ImportPath)
		}
		if p.ImportPath == ispxPath {
			dir, err := os.Stat(p.Dir)
			expected, err2 := os.Stat("../../pkg/ispx")
			if err != nil || err2 != nil || !os.SameFile(dir, expected) {
				return fmt.Errorf("expected checkout pkg/ispx, got %s", p.Dir)
			}
		}
		if p.Standard {
			continue
		}
		if p.ImportPath == "github.com/visualfc/gid" {
			// Use the library's upstream portable fallback for this runtime.
			p.GoFiles = []string{"gid.go", "gid_slow.go"}
		}
		files := make(map[string][]byte)
		for _, name := range p.GoFiles {
			data, err := os.ReadFile(filepath.Join(p.Dir, name))
			if err != nil {
				return err
			}
			files[name] = data
		}
		for _, name := range p.EmbedFiles {
			data, err := os.ReadFile(filepath.Join(p.Dir, name))
			if err != nil {
				return err
			}
			files[compiler.EmbedPrefix+filepath.ToSlash(name)] = data
		}
		if p.ImportPath == "github.com/goplus/spx/v4/cmd/ispx" {
			app = files
		} else {
			deps[p.ImportPath] = files
		}
	}
	if app == nil || deps[ispxPath] == nil {
		return fmt.Errorf("go2wasm host package was not selected")
	}
	builder := compiler.New()
	builder.IntBits = 64
	builder.WallClock = true
	builder.MaxMemoryPages = 16384
	builder.Packages = deps
	started := time.Now()
	host, err := builder.CompileHostPackages(app, "github.com/goplus/spx/v4", "github.com/goplus/spx/v4/pkg/scratchcompat", ispxPath)
	if err != nil {
		return fmt.Errorf("compile original host: %w", err)
	}
	fmt.Fprintf(os.Stderr, "original host bytes=%d elapsed=%s\n", len(host), time.Since(started))
	if err := os.WriteFile(output, host, 0644); err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]any{
		"spxVersion":    spxVersion,
		"hostCompileMS": float64(time.Since(started)) / float64(time.Millisecond),
		"hostBuildTags": strings.Split(tags, ","),
		"hostPackages":  []string{"github.com/goplus/spx/v4", "github.com/goplus/spx/v4/pkg/scratchcompat", ispxPath},
		"intBits":       64, "wallClock": true, "maxMemoryPages": 16384,
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(output+".build.json", append(metadata, '\n'), 0644); err != nil {
		return err
	}
	return nil
}
