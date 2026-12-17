// Run in the LLGo module so the game does not depend on LLVM bindings.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/xgo-dev/llgo/jit"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go spx-root output.llgo < game.go")
		os.Exit(2)
	}
	source, err := io.ReadAll(os.Stdin)
	if err == nil {
		c := jit.NewContext()
		c.Dir = os.Args[1]
		err = c.BuildLibrary("main.go", source, os.Args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
