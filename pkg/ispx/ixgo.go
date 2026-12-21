//go:build !ispx_go2wasm

/*
 * Copyright (c) 2021 The XGo Authors (xgo.dev). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ispx

import (
	"fmt"
	"io/fs"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/transform"
	"github.com/goplus/ixgo/xgobuild"
	"github.com/goplus/spx/v4/internal/spxproject"
)

// Context preserves the public ixgo API in the default build.
type Context = ixgo.Context
type program = ixgo.Interp

var optimizeSSA bool

var preloadImportPaths = []string{
	"fmt",
	"io",
	"io/fs",
	"math",
	"os",
	"reflect",
	"strconv",
	"strings",
	"sync",
	"sync/atomic",
	"time",
	spxPackagePath,
	"github.com/goplus/spx/v4/pkg/scratchcompat",
	"github.com/qiniu/x/osx",
	"github.com/qiniu/x/stringslice",
	"github.com/qiniu/x/stringutil",
	"github.com/qiniu/x/xgo",
	"github.com/qiniu/x/xgo/ng",
}

// ixgo needs an interpreted version of the generic XGo widget lookup hook.
// See https://github.com/goplus/builder/issues/765#issuecomment-2313915805.
const widgetLookupPatch = `
package spx

import . "` + spxPackagePath + `"

func XGot_Game_XGox_GetWidget[T any](sg ShapeGetter, name WidgetName) *T {
	widget, ok := GetWidget(sg, name).(any).(*T)
	if !ok {
		panic("GetWidget: type mismatch - " + name)
	}
	return widget
}
`

func initContext(ctx *Context, opts initOptions) (*Context, error) {
	if ctx == nil {
		ctx = NewContext(ixgo.SupportMultipleInterp | ixgo.EnableCachedReg | xgobuild.StaticLoad)
	}
	if ctx.Lookup == nil {
		ctx.Lookup = func(string, string) (string, bool) { return "", false }
	}
	ctx.SetPanic(logRuntimePanic)

	for _, path := range preloadImportPaths {
		ctx.Loader.Import(path)
	}

	if err := ctx.RegisterPatch(spxPackagePath, widgetLookupPatch); err != nil {
		return nil, fmt.Errorf("failed to register spx patch: %w", err)
	}

	optimizeSSA = opts.optimizeSSA
	return ctx, nil
}

func buildProgram(ctx *Context, fsys fs.FS) (*program, error) {
	source, err := xgobuild.BuildFSDir(ctx, parserFS{fsys}, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to build XGo source: %w", err)
	}

	pkg, err := ctx.LoadFile("main.go", source)
	if err != nil {
		return nil, fmt.Errorf("failed to load XGo source: %w", err)
	}
	if optimizeSSA {
		if err := transform.Transform(pkg); err != nil {
			return nil, fmt.Errorf("failed to transform SSA: %w", err)
		}
	}

	interp, err := ctx.NewInterp(pkg)
	if err != nil {
		return nil, fmt.Errorf("failed to create interp: %w", err)
	}

	return interp, nil
}

func runProgram(ctx *Context, interp *program) (int, error) {
	return ctx.RunInterp(interp, "main.go", nil)
}

func releaseProgram(interp *program) { interp.UnsafeRelease() }

func init() {
	xgobuild.RegisterProject(spxproject.New())
}
