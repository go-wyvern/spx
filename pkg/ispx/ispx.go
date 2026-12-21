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
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"path"
	"sync"

	"github.com/go-wyvern/go2wasm/exec"
	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
	_ "github.com/goplus/spx/v4/pkg/scratchcompat"
)

var (
	mu            sync.Mutex
	activeContext *Context
	builtProgram  *exec.Instance
	runDone       chan struct{}
)

// Context is a reusable compiler and execution context for one shared host.
type Context = exec.Context

// ConfigureFilesystemRoots sets strict project and asset roots before Init.
func ConfigureFilesystemRoots(projectDir, assetDir string) error {
	mu.Lock()
	defer mu.Unlock()
	if activeContext != nil {
		return fmt.Errorf("ispx: filesystem roots must be configured before Init")
	}
	return engine.SetFilesystemRoots(projectDir, assetDir)
}

// Init binds ispx to the running host. A nil context selects the current Web host.
func Init(ctx *Context) error {
	mu.Lock()
	defer mu.Unlock()
	if activeContext != nil {
		panic("ispx: already initialized")
	}
	if ctx == nil {
		var err error
		ctx, err = defaultContext()
		if err != nil {
			return err
		}
	}
	activeContext = ctx
	return nil
}

// Build builds the SPX program from the provided files.
func Build(files map[string][]byte) error {
	return BuildFS(memfs.FS(files))
}

// BuildFS builds from a borrowed file system that must remain usable while the
// Engine can load project resources.
func BuildFS(fsys fs.FS) error {
	stopRunAndLock()
	defer mu.Unlock()

	if activeContext == nil {
		panic("ispx: not initialized")
	}

	if builtProgram != nil {
		current := builtProgram
		builtProgram = nil
		if err := current.Close(); err != nil {
			return err
		}
	}

	wasm, err := buildWasm(activeContext, fsys)
	if err != nil {
		return err
	}

	next, err := activeContext.Instantiate(wasm)
	if err != nil {
		return err
	}

	// Project resources are loaded lazily from Engine callbacks, so publish
	// the new schema only after every fallible build step has succeeded. A
	// failed rebuild must not replace a previously working resource source.
	spxfs.RegisterSchema("", func(path string) (spxfs.Dir, error) {
		return newResourceDir(fsys, path), nil
	})
	builtProgram = next
	return nil
}

// buildWasm accepts a precompiled guest, XGo scripts or a Go main package.
func buildWasm(ctx *Context, fsys fs.FS) ([]byte, error) {
	wasm, err := fs.ReadFile(fsys, "game.wasm")
	if !errors.Is(err, fs.ErrNotExist) {
		return wasm, err
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		switch path.Ext(name) {
		case ".spx", ".xgo":
			source, err := transpile(ctx, fsys)
			if err != nil {
				return nil, fmt.Errorf("failed to build XGo source: %w", err)
			}
			return ctx.CompileFile("xgo_autogen.go", source)
		case ".go":
			files[name], err = fs.ReadFile(fsys, name)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(files) == 0 {
		return nil, errors.New("expected .spx scripts, generated Go, or game.wasm")
	}
	return ctx.CompileFiles(files)
}

// Run blocks until the game exits. Rebuild before running again.
func Run() (exitCode int, err error) {
	mu.Lock()
	if builtProgram == nil {
		mu.Unlock()
		panic("ispx: not built")
	}
	if runDone != nil {
		mu.Unlock()
		panic("ispx: already running")
	}
	current := builtProgram
	runDone = make(chan struct{})
	mu.Unlock()

	defer func() {
		mu.Lock()
		close(runDone)
		runDone = nil
		mu.Unlock()
	}()

	// Each game may define its own flags.
	previous := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(previous.Name(), previous.ErrorHandling())
	defer func() { flag.CommandLine = previous }()
	return current.Run()
}

// Shutdown requests the game to stop and waits for it to exit.
func Shutdown() error {
	stopRunAndLock()
	mu.Unlock()
	return nil
}

// stopRunAndLock requests exit for any active Run and returns with mu held.
func stopRunAndLock() {
	mu.Lock()
	for runDone != nil {
		done := runDone
		mu.Unlock()

		engine.RequestExit(0)
		<-done

		mu.Lock()
	}
}
