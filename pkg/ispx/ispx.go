//go:build !js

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

// Package ispx compiles SPX scripts on the development machine and runs
// saved LLGo images in a js/wasm host.
package ispx

import (
	_ "embed"
	"fmt"
	"strings"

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
	src, err = guestImports(src)
	if err != nil {
		return nil, err
	}
	c := interp.NewContext()
	if err := registerValues(c); err != nil {
		return nil, err
	}
	c.Target = interp.TargetJSWasm
	pkg := new(scriptGame).hostPackage()
	pkg.Source = []byte(guest + valueSource() + spriteSource() + fmt.Sprintf(`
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

//go:embed internal/guest/sprite.go
var spriteGuest string

// Keep guest constants aligned with SPX, including its unexported enum types.
func spriteSource() string {
	_, body, _ := strings.Cut(spriteGuest, "package spx")
	return body + fmt.Sprintf(`
const (
    ThisScript StopKind = %d
    KeyC Key = %d
    KeyZ Key = %d
    Next SwitchAction = %d
    Prev SwitchAction = %d
    Mouse SpecialObject = %d
    Edge SpecialObject = %d
    EdgeLeft SpecialObject = %d
    EdgeRight SpecialObject = %d
    EdgeTop SpecialObject = %d
    EdgeBottom SpecialObject = %d
    ColorEffect EffectKind = %d
    FishEyeEffect EffectKind = %d
    WhirlEffect EffectKind = %d
    PixelateEffect EffectKind = %d
    MosaicEffect EffectKind = %d
    BrightnessEffect EffectKind = %d
    GhostEffect EffectKind = %d
    PenHue PenColorParam = %d
    PenSaturation PenColorParam = %d
    PenBrightness PenColorParam = %d
    PenTransparency PenColorParam = %d
)
`, spx.ThisScript, spx.KeyC, spx.KeyZ, spx.Next, spx.Prev, spx.Mouse, spx.Edge,
		spx.EdgeLeft, spx.EdgeRight, spx.EdgeTop, spx.EdgeBottom,
		spx.ColorEffect, spx.FishEyeEffect, spx.WhirlEffect, spx.PixelateEffect,
		spx.MosaicEffect, spx.BrightnessEffect, spx.GhostEffect,
		spx.PenHue, spx.PenSaturation, spx.PenBrightness, spx.PenTransparency)
}
