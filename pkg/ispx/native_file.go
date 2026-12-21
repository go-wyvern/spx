//go:build (!js || !wasm) && !ispx_embed

package ispx

import (
	"errors"
	"os"
)

func nativeHost() ([]byte, error) {
	path := os.Getenv("SPX_ISPX_HOST")
	if path == "" {
		return nil, errors.New("ispx: provide a trusted host with SPX_ISPX_HOST or build cmd/ispxnative with build.sh")
	}
	return os.ReadFile(path)
}
