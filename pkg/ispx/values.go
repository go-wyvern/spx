//go:build !js

package ispx

import (
	"bytes"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/xgo-dev/llgo/interp"
)

// Redirect only import literals emitted by the frontend. Keep aliases, script
// string values and XGo's source line directives intact.
func guestImports(src []byte) ([]byte, error) {
	const spxPath = "github.com/goplus/spx/v4"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	start := 0
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		switch path {
		case spxPath:
			path = guestPath
		case spxPath + "/pkg/scratchcompat":
			path = guestPath + "/scratchcompat"
		default:
			continue
		}
		out.Write(src[start:fset.Position(spec.Path.Pos()).Offset])
		out.WriteString(strconv.Quote(path))
		start = fset.Position(spec.Path.End()).Offset
	}
	out.Write(src[start:])
	return out.Bytes(), nil
}

// List access, scalar operations and random draws stay in the guest. The
// default list random source in scratch and Rand use the same math/rand stream.
func registerValues(c *interp.Context) error {
	return c.RegisterPackage(interp.HostPackage{
		Path: guestPath + "/scratchcompat", Name: "scratchcompat",
		Source: []byte(`package scratchcompat

import (
	"math/rand"
	"github.com/goplus/spx/v4/internal/core/scratch"
)

func Rand(from, to any) float64 {
	return scratch.Random(scratch.UnwrapValue(from), scratch.UnwrapValue(to), rand.Float64)
}
`),
	})
}

func valueSource() string {
	return `
type Value = scratch.Value
type List = scratch.List
type Pos = int

const (
	Invalid Pos = scratch.ListInvalid
	Last    Pos = scratch.ListLast
	All         = scratch.ListAll
	Random  Pos = scratch.ListRandom
)

func NewValue(v any) Value { return scratch.NewValue(v) }
func NewList(items ...any) List { return scratch.NewList(items...) }
func Compare(a, b any) int { return scratch.Compare(a, b) }
func Equal(a, b any) bool { return scratch.Equal(a, b) }
func Div(a, b float64) float64 { return scratch.Div(a, b) }
func FloorMod(a, b float64) float64 { return scratch.FloorMod(a, b) }

// SPX Iround rounds negative ties away from zero, unlike scratch.Round.
func Iround(v float64) int {
	if v >= 0 { return int(v + 0.5) }
	return int(v - 0.5)
}
`
}
