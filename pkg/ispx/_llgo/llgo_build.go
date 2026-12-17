//go:build !js

package ispx

import (
	_ "embed"
	"fmt"

	"github.com/goplus/spx/v4"
	"github.com/goplus/spx/v4/internal/spxproject"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
	"github.com/goplus/xgo/x/build"
	"github.com/xgo-dev/llgo/interp"
)

//go:embed internal/guest/spx.go
var guest string

func init() {
	p := spxproject.New()
	build.RegisterClassFileType(p.Ext, p.Class, p.Works, p.PkgPaths...)
}

// Build compiles SPX project sources into a reusable LLGo browser image.
// Run this on a development machine from a module that resolves SPX.
func Build(files map[string][]byte) ([]byte, error) {
	src, err := build.Default().BuildFSDir(parserFS{memfs.FS(files)}, ".")
	if err != nil {
		return nil, fmt.Errorf("ispx: build XGo: %w", err)
	}
	c := interp.NewContext()
	c.Target = interp.TargetJSWasm
	pkg := new(scriptGame).hostPackage()
	pkg.Source = []byte(guest + fmt.Sprintf(`
const (
	KeyRight Key = %d
	KeyLeft Key = %d
	KeyUp Key = %d
	KeyDown Key = %d
	KeySpace Key = %d
)
`, spx.KeyRight, spx.KeyLeft, spx.KeyUp, spx.KeyDown, spx.KeySpace))
	if err := c.RegisterPackage(pkg); err != nil {
		return nil, err
	}
	return c.CompileIR("main.go", src)
}
