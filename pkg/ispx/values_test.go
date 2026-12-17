//go:build !js

package ispx

import "testing"

func TestGuestImports(t *testing.T) {
	const src = `package main
import (
	sprite "github.com/goplus/spx/v4"
	. "github.com/goplus/spx/v4/pkg/scratchcompat"
	"math"
)
//line game.spx:17
var name = "github.com/goplus/spx/v4"
`
	const want = `package main
import (
	sprite "` + guestPath + `"
	. "` + guestPath + `/scratchcompat"
	"math"
)
//line game.spx:17
var name = "github.com/goplus/spx/v4"
`
	got, err := guestImports([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("unexpected guest imports:\n%s", got)
	}
}
