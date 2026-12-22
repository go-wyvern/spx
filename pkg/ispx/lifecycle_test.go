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
	"strings"
	"testing"

	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/fs/asset"
)

func TestConfigureFilesystemRoots(t *testing.T) {
	isolateInterpreter(t)
	if err := ConfigureFilesystemRoots("", ""); err == nil || !strings.Contains(err.Error(), "project root is empty") {
		t.Fatalf("empty roots = %v, want engine validation error", err)
	}
	activeContext = &Context{}
	if err := ConfigureFilesystemRoots("/unused/project", "/unused/assets"); err == nil || !strings.Contains(err.Error(), "before Init") {
		t.Fatalf("initialized roots = %v, want lifecycle rejection", err)
	}
	activeContext = nil
}

func TestInterpreterLifecycleGuards(t *testing.T) {
	isolateInterpreter(t)
	requireInterpreterPanic(t, "ispx: not initialized", func() { _ = Build(nil) })
	requireInterpreterPanic(t, "ispx: not built", func() { _, _ = Run() })
	if err := Shutdown(); err != nil {
		t.Fatalf("idle Shutdown() = %v", err)
	}
}

// Lifecycle tests own the package singleton and release every interpreter they
// build. None may run in parallel with another interpreter lifecycle test.
func isolateInterpreter(t *testing.T) {
	t.Helper()
	mu.Lock()
	previousCtx, previousInterp, previousDone := activeContext, builtProgram, runDone
	activeContext, builtProgram, runDone = nil, nil, nil
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		if runDone != nil {
			t.Error("test left an interpreter running")
		}
		if builtProgram != nil {
			if err := builtProgram.Close(); err != nil {
				t.Error(err)
			}
		}
		activeContext, builtProgram, runDone = previousCtx, previousInterp, previousDone
		spxfs.RegisterSchema("", asset.Open)
	})
}

func requireInterpreterPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	fn()
}
