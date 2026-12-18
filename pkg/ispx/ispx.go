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

// Package ispx runs SPX projects with an interpreter supplied by the host.
package ispx

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/types"
	"io/fs"
	"runtime"
	"sync"

	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/internal/spxproject"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
	"github.com/goplus/xgo/x/build"
)

// Interpreter is the subset of LLGo's *interp.Context used by ispx.
// The executable owns the context and its toolchain dependency.
type Interpreter interface {
	Compile(filename string, source []byte) ([]byte, error)
	Run(ir []byte) (int, error)
}

var session struct {
	sync.Mutex
	ctx  Interpreter
	ir   []byte
	done chan struct{}
}

func init() {
	p := spxproject.New()
	build.RegisterClassFileType(p.Ext, p.Class, p.Works, p.PkgPaths...)
}

// ConfigureFilesystemRoots installs the native launcher's project and asset roots.
func ConfigureFilesystemRoots(projectDir, assetDir string) error {
	session.Lock()
	defer session.Unlock()
	if session.ctx != nil {
		return errors.New("ispx: filesystem roots must be configured before Init")
	}
	return engine.SetFilesystemRoots(projectDir, assetDir)
}

// Init attaches the host's LLGo interpreter once.
func Init(ctx Interpreter) error {
	session.Lock()
	defer session.Unlock()
	if session.ctx != nil {
		return errors.New("ispx: already initialized")
	}
	if ctx == nil {
		return errors.New("ispx: this host has no LLGo interpreter")
	}
	session.ctx = ctx
	return nil
}

// Build compiles project source files to an image owned by the caller.
func Build(files map[string][]byte) ([]byte, error) {
	session.Lock()
	defer session.Unlock()
	return compile(memfs.FS(files))
}

func compile(fsys fs.FS) ([]byte, error) {
	if session.ctx == nil {
		return nil, errors.New("ispx: not initialized")
	}
	if session.done != nil {
		return nil, errors.New("ispx: already running")
	}
	// In the browser, XGo must resolve imports from the interpreter's
	// package metadata. The desktop importer shells out to the Go tool.
	var builder *build.Context
	if imp, ok := session.ctx.(types.Importer); ok {
		builder = build.NewContext(imp, nil)
	} else if runtime.GOOS == "js" {
		return nil, errors.New("ispx: LLGo browser compilation is unavailable (missing in-memory package importer)")
	} else {
		builder = build.Default()
	}
	src, err := builder.BuildFSDir(parserFS{fsys}, ".")
	if err != nil {
		return nil, fmt.Errorf("ispx: build XGo: %w", err)
	}
	return session.ctx.Compile("main.go", src)
}

// BuildFS prepares a project for Run. A saved image bypasses the frontend.
// Retain the supplied filesystem for lazy loads only after preparation succeeds.
func BuildFS(fsys fs.FS) error {
	session.Lock()
	defer session.Unlock()
	if session.ctx == nil {
		return errors.New("ispx: not initialized")
	}
	if session.done != nil {
		return errors.New("ispx: already running")
	}
	ir, err := projectImage(fsys)
	if err != nil {
		return err
	}
	if err := checkImage(ir); err != nil {
		return err
	}
	spxfs.RegisterSchema("", func(path string) (spxfs.Dir, error) {
		return newResourceDir(fsys, path), nil
	})
	session.ir = ir
	return nil
}

// Prefer a precompiled module, then LLVM IR. Existing archives may store
// either format as game.llgo. Run detects the format from the bytes.
func projectImage(fsys fs.FS) ([]byte, error) {
	for _, name := range []string{"game.wasm", "game.ll", "game.llgo"} {
		data, err := fs.ReadFile(fsys, name)
		if !errors.Is(err, fs.ErrNotExist) {
			return data, err
		}
	}
	return compile(fsys)
}

func checkImage(ir []byte) error {
	if len(ir) == 0 {
		return errors.New("ispx: empty game image")
	}
	// The legacy browser format embeds a Wasm module. Its loader
	// instantiates another runtime and must never be used by this host.
	if bytes.HasPrefix(ir, []byte("LLGOWM01")) {
		return errors.New("ispx: standalone Wasm image requires a separate runtime")
	}
	return nil
}

// Run executes a supplied image or the last project prepared by BuildFS.
func Run(images ...[]byte) (int, error) {
	session.Lock()
	if session.done != nil {
		session.Unlock()
		return 2, errors.New("ispx: already running")
	}
	ctx, ir := session.ctx, session.ir
	switch len(images) {
	case 0:
		if ir == nil {
			session.Unlock()
			return 2, errors.New("ispx: project not ready")
		}
	case 1:
		ir = images[0]
	default:
		session.Unlock()
		return 2, errors.New("ispx: expected at most one image")
	}
	if ctx == nil {
		session.Unlock()
		return 2, errors.New("ispx: not initialized")
	}
	if err := checkImage(ir); err != nil {
		session.Unlock()
		return 2, err
	}
	session.done = make(chan struct{})
	session.Unlock()
	defer func() {
		session.Lock()
		close(session.done)
		session.done = nil
		session.Unlock()
	}()
	// A linked game shares the host's flag package. SPX registers its flags
	// at startup, so each invocation needs a fresh command line.
	if runtime.GOOS == "js" {
		old := flag.CommandLine
		flag.CommandLine = flag.NewFlagSet(old.Name(), flag.ContinueOnError)
		defer func() { flag.CommandLine = old }()
	}
	return ctx.Run(ir)
}

// Shutdown requests SPX teardown and waits for the game entry to return.
func Shutdown() error {
	session.Lock()
	done := session.done
	session.Unlock()
	if done != nil {
		engine.RequestExit(0)
		<-done
	}
	return nil
}
