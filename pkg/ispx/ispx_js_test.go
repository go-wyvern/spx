//go:build js && wasm

package ispx

import (
	"strings"
	"testing"
)

func TestLLGoRequiresSavedImage(t *testing.T) {
	if err := prepareProject(map[string][]byte{"main.spx": {}}); err == nil || !strings.Contains(err.Error(), "game.llgo") {
		t.Fatalf("missing IR: %v", err)
	}
	for _, image := range []string{"", "LLGOIR01", "LLGOWM01"} {
		if code, err := Run([]byte(image)); err == nil || code == 0 || strings.Contains(err.Error(), "already running") {
			t.Fatalf("invalid image %q: code=%d, err=%v", image, code, err)
		}
		if err := Shutdown(); err != nil {
			t.Fatal(err)
		}
	}
}
