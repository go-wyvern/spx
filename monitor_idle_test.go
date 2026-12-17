package spx

import (
	"testing"

	"github.com/goplus/spx/v4/internal/engine/ui"
)

func TestMonitorAdvanceIdle(t *testing.T) {
	const half = monitorUpdateIntervalS / 2
	slider := func() bool {
		t.Error("idle check polled the slider")
		return false
	}
	for _, tc := range []struct {
		name  string
		m     Monitor
		skip  bool
		timer float64
	}{
		{"not due", Monitor{visible: true}, true, half},
		{"visible due", Monitor{visible: true, updateTimer: half}, false, half},
		{"dirty", Monitor{isDirty: true}, false, 0},
		{"slider", Monitor{visible: true, updateInput: slider}, false, 0},
		{"hidden slider", Monitor{panelHidden: true, updateInput: slider}, true, half},
		{"active getter", Monitor{evaluating: true}, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if skip := tc.m.advanceIdle(half); skip != tc.skip || tc.m.updateTimer != tc.timer {
				t.Fatalf("skip=%v timer=%v, want %v and %v", skip, tc.m.updateTimer, tc.skip, tc.timer)
			}
		})
	}
}

func TestMonitorAdvanceIdleAfterGetterHidesPanel(t *testing.T) {
	panel := &monitorPanelSpy{}
	m := &Monitor{panel: panel, visible: true, isDirty: true}
	m.eval = func() ui.MonitorValue {
		m.Hide()
		return ui.MonitorValue{}
	}
	m.onUpdate(0)
	// The getter changed visibility after the refresh took its snapshot.
	if m.visible || !panel.visible || m.advanceIdle(monitorUpdateIntervalS) {
		t.Fatal("skipped a pending panel hide")
	}
	m.onUpdate(monitorUpdateIntervalS)
	if panel.visible || !m.advanceIdle(monitorUpdateIntervalS) || m.updateTimer != 0 {
		t.Fatal("an already hidden panel should only reset its timer")
	}
	m.Show()
	if m.advanceIdle(0) {
		t.Fatal("skipped redisplay")
	}
	m.eval = func() ui.MonitorValue { return ui.MonitorValue{} }
	m.onUpdate(0)
	if !panel.visible || m.panelHidden {
		t.Fatal("panel was not shown again")
	}
}
