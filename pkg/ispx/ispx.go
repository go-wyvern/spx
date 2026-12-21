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
	"sync"

	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
)

var (
	mu            sync.Mutex
	activeContext *Context
	builtProgram  *program
	runDone       chan struct{}
)

// InitOption configures initialization.
type InitOption func(*initOptions)

type initOptions struct {
	optimizeSSA bool
}

// WithSSAOptimization enables ixgo's default SSA transformation pipeline before
// creating the interpreter.
func WithSSAOptimization() InitOption {
	return func(options *initOptions) {
		options.optimizeSSA = true
	}
}

// ConfigureFilesystemRoots sets strict project and asset roots before Init.
func ConfigureFilesystemRoots(projectDir, assetDir string) error {
	mu.Lock()
	defer mu.Unlock()
	if activeContext != nil {
		return fmt.Errorf("ispx: filesystem roots must be configured before Init")
	}
	return engine.SetFilesystemRoots(projectDir, assetDir)
}

// Init initializes the selected backend once. A nil ctx selects its defaults.
// The caller must leave ctx unchanged after initialization.
func Init(ctx *Context, options ...InitOption) error {
	mu.Lock()
	defer mu.Unlock()

	if activeContext != nil {
		panic("ispx: already initialized")
	}

	var opts initOptions
	for _, option := range options {
		option(&opts)
	}

	var err error
	activeContext, err = initContext(ctx, opts)
	return err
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
		releaseProgram(builtProgram)
		builtProgram = nil
	}
	next, err := buildProgram(activeContext, fsys)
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
	ctx, current := activeContext, builtProgram
	runDone = make(chan struct{})
	mu.Unlock()

	defer func() {
		mu.Lock()
		close(runDone)
		runDone = nil
		mu.Unlock()
	}()

	return runProgram(ctx, current)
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
