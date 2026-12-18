package ispx

import (
	"errors"
	"flag"
	"runtime"
	"strings"
	"testing"

	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
)

type testInterpreter struct {
	source string
	run    func([]byte) (int, error)
}

func (c *testInterpreter) Compile(name string, src []byte) ([]byte, error) {
	if name != "main.go" {
		return nil, errors.New("expected main.go")
	}
	c.source = string(src)
	return []byte("compiled IR"), nil
}

func (c *testInterpreter) Run(ir []byte) (int, error) {
	return c.run(ir)
}

func isolateSession(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		session.Lock()
		defer session.Unlock()
		session.ctx, session.ir, session.done = nil, nil, nil
	})
}

func TestBuildSource(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("the default XGo importer requires the desktop Go tool")
	}
	isolateSession(t)
	ctx := &testInterpreter{}
	if err := Init(ctx); err != nil {
		t.Fatal(err)
	}
	ir, err := Build(map[string][]byte{"main.xgo": []byte("println 42")})
	if err != nil || string(ir) != "compiled IR" || !strings.Contains(ctx.source, "func main()") {
		t.Fatalf("Build() = %q, %v; source %q", ir, err, ctx.source)
	}
	if ir, err := Build(map[string][]byte{"main.spx": []byte("onStart => {")}); ir != nil || err == nil || !strings.Contains(err.Error(), "build XGo") {
		t.Fatalf("invalid script produced %d bytes, err = %v", len(ir), err)
	}
}

func TestRunSavedImage(t *testing.T) {
	isolateSession(t)
	var calls int
	ctx := &testInterpreter{run: func(ir []byte) (int, error) {
		calls++
		if _, err := Run(); err == nil {
			t.Fatal("concurrent Run accepted")
		}
		if err := BuildFS(nil); err == nil {
			t.Fatal("rebuild while running")
		}
		if string(ir) != "saved IR" {
			t.Fatalf("Run got %q", ir)
		}
		return 7, nil
	}}
	if err := Init(ctx); err != nil {
		t.Fatal(err)
	}
	if err := Init(ctx); err == nil {
		t.Fatal("second Init succeeded")
	}
	if err := BuildFS(memfs.FS{"game.llgo": []byte("saved IR"), "main.xgo": []byte("invalid go !")}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, []byte("LLGOWM01unsafe")} {
		if err := BuildFS(memfs.FS{"game.llgo": bad}); err == nil {
			t.Fatal("accepted invalid project image")
		}
		if _, err := Run(bad); err == nil {
			t.Fatal("accepted invalid direct image")
		}
	}
	for _, args := range [][][]byte{nil, {[]byte("saved IR")}, nil} {
		if code, err := Run(args...); code != 7 || err != nil {
			t.Fatalf("Run() = %d, %v", code, err)
		}
	}
	if calls != 3 || ctx.source != "" {
		t.Fatalf("calls = %d, source = %q", calls, ctx.source)
	}
}

func TestBrowserRunIsolatesCommandLine(t *testing.T) {
	if runtime.GOOS != "js" {
		t.Skip("shared Web host only")
	}
	isolateSession(t)
	host := flag.CommandLine
	ctx := &testInterpreter{run: func([]byte) (int, error) {
		if flag.CommandLine == host || flag.Lookup("v") != nil {
			t.Fatal("game did not get a fresh flag set")
		}
		flag.Bool("v", false, "verbose")
		return 1, errors.New("test exit")
	}}
	if err := Init(ctx); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := Run([]byte("ir")); err == nil || flag.CommandLine != host {
			t.Fatal("host flags not restored after error")
		}
	}
}

func TestBrowserImagePriority(t *testing.T) {
	isolateSession(t)
	ctx := &testInterpreter{run: func(image []byte) (int, error) { return len(image), nil }}
	if err := Init(ctx); err != nil {
		t.Fatal(err)
	}
	fs := memfs.FS{
		"game.wasm": []byte("\x00asm"),
		"game.ll":   []byte("target triple"),
		"game.llgo": []byte("saved"),
		"main.xgo":  []byte("invalid input !"),
	}
	for _, name := range []string{"game.wasm", "game.ll", "game.llgo"} {
		if err := BuildFS(fs); err != nil {
			t.Fatal(err)
		}
		if code, err := Run(); err != nil || code != len(fs[name]) || ctx.source != "" {
			t.Fatalf("Run with %s returned %d, %v, source %q", name, code, err, ctx.source)
		}
		delete(fs, name)
	}
}
