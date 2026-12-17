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

// Package ispx compiles a game and its SPX runtime into one browser image.
package ispx

import (
	"fmt"

	"github.com/goplus/spx/v4/internal/spxproject"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
	"github.com/goplus/xgo/x/build"
	"github.com/xgo-dev/llgo/interp"
)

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
	c.OptimizeWasm = true
	c.Bootstrap = "github.com/goplus/spx/v4/pkg/ispx"
	return c.CompileIR("main.go", src)
}
