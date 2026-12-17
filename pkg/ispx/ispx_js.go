//go:build js && wasm

package ispx

import (
	"context"
	"errors"
	"sync"
	"syscall/js"

	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
	"github.com/xgo-dev/llgo/interp"
)

var browser struct {
	sync.Mutex
	ir     []byte
	cancel context.CancelFunc
	done   chan struct{}
}

func prepareProject(files map[string][]byte) error {
	ir := files["game.llgo"]
	if len(ir) == 0 {
		return errors.New("ispx: LLGo runtime requires game.llgo")
	}
	browser.Lock()
	defer browser.Unlock()
	if browser.done != nil {
		return errors.New("ispx: already running")
	}
	delete(files, "game.llgo")
	spxfs.RegisterSchema("", func(path string) (spxfs.Dir, error) {
		return newResourceDir(memfs.FS(files), path), nil
	})
	browser.ir = ir
	return nil
}

func runProject() (int, error) {
	browser.Lock()
	ir := browser.ir
	browser.Unlock()
	return Run(ir)
}

// Run executes a trusted, saved browser image until the game exits.
func Run(ir []byte) (int, error) {
	if len(ir) == 0 {
		return 2, errors.New("ispx: missing LLGo image")
	}
	browser.Lock()
	if browser.done != nil {
		browser.Unlock()
		return 2, errors.New("ispx: already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	browser.cancel, browser.done = cancel, make(chan struct{})
	browser.Unlock()
	defer func() {
		cancel()
		browser.Lock()
		close(browser.done)
		browser.done, browser.cancel = nil, nil
		browser.Unlock()
	}()

	g := &scriptGame{cancel: cancel}
	c := interp.NewContext()
	c.RunContext = ctx
	if err := c.RegisterPackage(g.hostPackage()); err != nil {
		return 2, err
	}
	if err := c.RegisterPackage(g.basePackage()); err != nil {
		return 2, err
	}
	code, err := c.RunIR(ir)
	if g.stopped == nil && errors.Is(err, context.Canceled) {
		// A stop during asynchronous instantiation has no engine binding
		// to signal the pending stopGame promise.
		js.Global().Call("gdspx_ext_request_reset", 0)
	}
	if g.stopped != nil {
		select {
		case <-g.stopped:
		default:
			engine.RequestExit(0)
			<-g.stopped
		}
		if g.err != nil {
			return 2, g.err
		}
	}
	if errors.Is(err, context.Canceled) {
		return 0, nil
	}
	return code, err
}

// Shutdown cancels a pending load or a running guest and waits for SPX teardown.
func Shutdown() error {
	browser.Lock()
	cancel, done := browser.cancel, browser.done
	browser.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	return nil
}
