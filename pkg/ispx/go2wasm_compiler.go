//go:build !ispx_precompiled

package ispx

import (
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"strings"

	"github.com/go-wyvern/go2wasm/compiler"
	"github.com/go-wyvern/go2wasm/exec"
	"github.com/goplus/mod/modfile"
	"github.com/goplus/spx/v4/internal/spxproject"
	"github.com/goplus/xgo/cl"
	"github.com/goplus/xgo/x/build"
)

func init() {
	cl.SetDebug(cl.FlagNoMarkAutogen)
	RegisterProject(spxproject.New())
}

// RegisterProject configures XGo class files and optional command-specific
// auto-imports. Call it before Init.
func RegisterProject(p *modfile.Project) {
	project := build.RegisterClassFileType(p.Ext, p.Class, p.Works, p.PkgPaths...)
	*project = *p
}

// BuildFS serializes access to the project compiler. Reuse the host's
// declarations across rebuilds without retaining project ASTs.
var xgoHost *Context
var xgoCompiler *build.Context

func transpile(ctx *Context, fsys fs.FS) ([]byte, error) {
	if xgoHost != ctx {
		fset := token.NewFileSet()
		importer, err := compiler.NewHostImporter(ctx.HostInterface(), fset)
		if err != nil {
			return nil, err
		}
		xgoCompiler = build.NewContext(importer, fset)
		xgoHost = ctx
	}
	return xgoCompiler.BuildFSDir(parserFS{fsys}, ".")
}

func compileSources(ctx *Context, fsys fs.FS) (*exec.Package, error) {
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
		if strings.HasSuffix(name, ".spx") || strings.HasSuffix(name, ".xgo") {
			source, err := transpile(ctx, fsys)
			if err != nil {
				return nil, fmt.Errorf("failed to build XGo source: %w", err)
			}
			return ctx.LoadFile("xgo_autogen.go", source)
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
	return ctx.LoadFiles(generated)
}

func guestCompiler() exec.Compiler { return compiler.New() }
