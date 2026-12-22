//go:build js && wasm

package ispx

import (
	"go/token"
	"io/fs"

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

// RegisterProject configures XGo class files and auto-imports before Init.
func RegisterProject(p *modfile.Project) {
	project := build.RegisterClassFileType(p.Ext, p.Class, p.Works, p.PkgPaths...)
	*project = *p
}

func defaultContext() (*Context, error) {
	return exec.NewContext(compiler.New())
}

// Reuse the running host's type declarations across XGo builds.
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
