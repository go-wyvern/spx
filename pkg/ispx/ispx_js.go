//go:build js && wasm

package ispx

import (
	"errors"
	"sync"

	spxfs "github.com/goplus/spx/v4/fs"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/pkg/ispx/internal/memfs"
)

var browser struct {
	sync.Mutex
	entry    func()
	prepared bool
	done     chan struct{}
	dispose  chan struct{}
}

// Main is the entry point of the linked image. The browser loads the image
// once, supplies project configuration, then starts the game on demand.
func Main(entry func()) {
	browser.Lock()
	browser.entry = entry
	dispose := make(chan struct{})
	browser.dispose = dispose
	browser.Unlock()
	<-dispose
	// Godot can report a reset just before the previous entry returns.
	// Complete disposal only after its cleanup has finished.
	browser.Lock()
	done := browser.done
	browser.Unlock()
	if done != nil {
		<-done
	}
}

func prepareProject(files map[string][]byte) error {
	browser.Lock()
	defer browser.Unlock()
	if browser.done != nil {
		return errors.New("ispx: already running")
	}
	spxfs.RegisterSchema("", func(path string) (spxfs.Dir, error) {
		return newResourceDir(memfs.FS(files), path), nil
	})
	browser.prepared = true
	return nil
}

func runProject() (int, error) {
	browser.Lock()
	if browser.done != nil {
		browser.Unlock()
		return 2, errors.New("ispx: already running")
	}
	if browser.entry == nil {
		browser.Unlock()
		return 2, errors.New("ispx: missing linked entry")
	}
	if !browser.prepared {
		browser.Unlock()
		return 2, errors.New("ispx: project not ready")
	}
	entry := browser.entry
	browser.done = make(chan struct{})
	browser.Unlock()
	defer func() {
		browser.Lock()
		close(browser.done)
		browser.done = nil
		browser.Unlock()
	}()
	entry()
	return 0, nil
}

// Shutdown requests SPX teardown and waits for the game entry to return.
func Shutdown() error {
	browser.Lock()
	done := browser.done
	browser.Unlock()
	if done != nil {
		engine.RequestExit(0)
		<-done
	}
	return nil
}

func disposeProject() error {
	browser.Lock()
	defer browser.Unlock()
	if browser.dispose != nil {
		close(browser.dispose)
		browser.dispose, browser.entry = nil, nil
		browser.prepared = false
	}
	return nil
}
