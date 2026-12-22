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

package ispx

import (
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	spxfs "github.com/goplus/spx/v4/fs"
)

var testContext = sync.OnceValues(defaultContext)

func initTestInterpreter(t *testing.T) {
	t.Helper()
	isolateInterpreter(t)
	ctx, err := testContext()
	if err != nil {
		t.Fatal(err)
	}
	if err := Init(ctx); err != nil {
		t.Fatal(err)
	}
	requireInterpreterPanic(t, "ispx: already initialized", func() { _ = Init(nil) })
}

func TestInterpreterBuildLoadError(t *testing.T) {
	initTestInterpreter(t)
	for _, src := range []string{"package main; func main(){unknown()}", "package main; import _ \"example.invalid/unavailable\"; func main(){}"} {
		if err := Build(map[string][]byte{"main.xgo": []byte(src)}); err == nil || builtProgram != nil {
			t.Fatalf("invalid source built: %v", err)
		}
	}
}
func TestPrecompiledGuestTakesPriority(t *testing.T) {
	initTestInterpreter(t)
	wasm, err := activeContext.CompileFile("main.go", []byte("package main; func main() {}"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(map[string][]byte{"game.wasm": wasm, "main.spx": []byte("?")}); err != nil {
		t.Fatal(err)
	}
	if code, err := Run(); code != 0 || err != nil {
		t.Fatalf("Run() = %d, %v", code, err)
	}
}

func TestInterpreterBuildRunAndRebuild(t *testing.T) {
	initTestInterpreter(t)
	files := fstest.MapFS{
		"main.xgo":           {Data: []byte("var result int\nfunc main() { result = 6 * 7; if Result()!=42 { panic(42) } }\nfunc Result() int { return result }\n")},
		"assets/message.txt": {Data: []byte("first")},
	}
	assertResource := func(want string) {
		t.Helper()
		dir, err := spxfs.Open("assets")
		if err != nil {
			t.Fatal(err)
		}
		defer dir.Close()
		file, err := dir.Open("message.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || string(data) != want {
			t.Fatalf("resource = %q, %v, want %q", data, err, want)
		}
	}
	if err := BuildFS(files); err != nil {
		t.Fatal(err)
	}
	assertResource("first")
	// Resource reads are lazy: BuildFS borrows the supplied filesystem.
	files["assets/message.txt"].Data = []byte("updated")
	assertResource("updated")
	if code, err := Run(); code != 0 || err != nil {
		t.Fatalf("Run() = %d, %v", code, err)
	}
	if runDone != nil {
		t.Fatal("still running")
	}
	if _, err := Run(); err == nil {
		t.Fatal("second start without a rebuild succeeded")
	}
	if err := Build(map[string][]byte{"main.xgo": []byte("this is not valid code")}); err == nil || !strings.Contains(err.Error(), "failed to build XGo source") {
		t.Fatalf("invalid rebuild = %v", err)
	}
	if builtProgram != nil {
		t.Fatal("failed rebuild retained the released interpreter")
	}
	assertResource("updated")
	if err := Build(map[string][]byte{
		"main.xgo":           []byte("var result int\nfunc main() { result = 7; if Result()!=7 { panic(7) } }\nfunc Result() int { return result }\n"),
		"assets/message.txt": []byte("second"),
	}); err != nil {
		t.Fatal(err)
	}
	assertResource("second")
	if code, err := Run(); code != 0 || err != nil {
		t.Fatalf("rebuilt Run() = %d, %v", code, err)
	}
}

func TestProjectTutorials(t *testing.T) {
	for _, name := range []string{"01-Weather", "02-Dragon", "03-Clone"} {
		t.Run(name, func(t *testing.T) {
			initTestInterpreter(t)
			if err := BuildFS(os.DirFS("../../tutorial/" + name)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReadmeTutorialExamplesMatchSource(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	// Ignore presentation indentation, but preserve the source text on each line.
	normalize := func(source string) string {
		lines := strings.Split(strings.TrimSpace(source), "\n")
		for i := range lines {
			lines[i] = strings.TrimSpace(lines[i])
		}
		return strings.Join(lines, "\n")
	}
	examples := make(map[string]bool)
	for _, block := range strings.Split(string(readme), "```coffee\n")[1:] {
		code, _, ok := strings.Cut(block, "\n```")
		if !ok {
			t.Fatal("unclosed README code block")
		}
		examples[normalize(code)] = true
	}
	// These examples are presented as complete source files in the README.
	for _, path := range []string{
		"02-Dragon/Dragon.spx",
		"03-Clone/main.spx",
		"03-Clone/Arrow.spx",
		"04-Bullet/MyAircraft.spx",
		"04-Bullet/Bullet.spx",
	} {
		t.Run(path, func(t *testing.T) {
			source, err := os.ReadFile("../../tutorial/" + path)
			if err != nil {
				t.Fatal(err)
			}
			if !examples[normalize(string(source))] {
				t.Errorf("README must include the complete current source of tutorial/%s", path)
			}
		})
	}
}

func TestBuildAutoClosureConditions(t *testing.T) {
	initTestInterpreter(t)
	source, err := transpile(activeContext, fstest.MapFS{
		"main.spx": {Data: []byte(`n := 0
repeatUntil n > 0, => {
	n++
}
waitUntil n > 1
`)},
		"SpEvent.spx": {Data: []byte(`var score int
onCond score >= 3, => {
	score++
}
`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "spx.RepeatUntil(func() bool") {
		t.Fatalf("repeatUntil condition was not compiled as a closure:\n%s", source)
	}
	if !strings.Contains(string(source), "spx.WaitUntil(func() bool") {
		t.Fatalf("waitUntil condition was not compiled as a closure:\n%s", source)
	}
	if !strings.Contains(string(source), ".OnCond(func() bool") {
		t.Fatalf("onCond condition was not compiled as a closure:\n%s", source)
	}
}

func TestBuildSpriteDragMode(t *testing.T) {
	initTestInterpreter(t)
	if err := Build(map[string][]byte{
		"main.spx": []byte(""),
		"Tile.spx": []byte(`setDragMode Draggable
onKey KeySpace, => {
	setDragMode NotDraggable
}
`),
	}); err != nil {
		t.Fatalf("build sprite drag modes with embedded runtime types: %v", err)
	}
}
