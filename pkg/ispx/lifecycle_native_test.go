//go:build !js

package ispx

import (
	"errors"
	"testing"
	"testing/synctest"

	"github.com/goplus/spx/v4/internal/engine"
	"github.com/goplus/spx/v4/internal/engine/wrap"
	gdx "github.com/goplus/spx/v4/pkg/spx/pkg/engine"
)

type interpreterExitBackend struct {
	gdx.IExtMgr
	exit func(int64)
}

type interpreterPlatform struct{ gdx.IPlatformMgr }

func TestInterpreterWaitsForRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		stop func() error
	}{
		{"shutdown", Shutdown},
		{"rebuild", func() error {
			err := Build(nil)
			if err == nil {
				return errors.New("empty project built")
			}
			return nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initTestInterpreter(t)
			synctest.Test(t, func(t *testing.T) {
				waitForActiveRun(t, tc.stop)
			})
		})
	}
}

func waitForActiveRun(t *testing.T, stop func() error) {
	t.Helper()
	previousExt, previousPlatform := gdx.ExtMgr, gdx.PlatformMgr
	wrap.Init(func(call func()) { call() })
	var exits []int64
	gdx.ExtMgr = interpreterExitBackend{exit: func(code int64) { exits = append(exits, code) }}
	gdx.PlatformMgr = interpreterPlatform{}
	t.Cleanup(func() {
		gdx.ExtMgr, gdx.PlatformMgr = previousExt, previousPlatform
		wrap.Init(engine.WaitMainThread)
	})

	// Hold the lifecycle signal open until the exit request has been observed.
	mu.Lock()
	runDone = make(chan struct{})
	mu.Unlock()
	stopped := false
	go func() {
		if err := stop(); err != nil {
			t.Errorf("stopping interpreter: %v", err)
		}
		stopped = true
	}()
	synctest.Wait()
	if len(exits) != 1 || exits[0] != 0 || stopped {
		t.Fatalf("while running: exit requests %v, stop returned %v", exits, stopped)
	}
	mu.Lock()
	close(runDone)
	runDone = nil
	mu.Unlock()
	synctest.Wait()
	if !stopped || runDone != nil {
		t.Fatal("stop did not finish after Run completed")
	}
}

func (b interpreterExitBackend) RequestExit(code int64) { b.exit(code) }

func (interpreterPlatform) IsMainThread() bool { return true }
