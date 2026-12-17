//go:build !js

package ispx

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/xgo-dev/llgo/interp"
)

func TestLLGoBindings(t *testing.T) {
	if err := interp.NewContext().RegisterPackage(new(scriptGame).hostPackage()); err != nil {
		t.Fatal(err)
	}
}

func TestLLGoInvalidScript(t *testing.T) {
	ir, err := Build(map[string][]byte{"main.spx": []byte("onStart => {")})
	if ir != nil || err == nil || !strings.Contains(err.Error(), "build XGo") {
		t.Fatalf("invalid script produced %d bytes, err = %v", len(ir), err)
	}
}

func TestLLGoBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("requires LLGo's js/wasm toolchain")
	}
	for _, project := range []string{"llgo", "llgo-events"} {
		t.Run(project, func(t *testing.T) {
			files := make(map[string][]byte)
			for _, name := range []string{"main.spx", "Calf.spx"} {
				src, err := os.ReadFile("testdata/" + project + "/" + name)
				if err != nil {
					t.Fatal(err)
				}
				files[name] = src
			}
			ir, err := Build(files)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(ir, []byte("LLGOWM01")) {
				t.Fatal("expected a browser image")
			}
		})
	}
}
