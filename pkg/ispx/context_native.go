//go:build !js || !wasm

package ispx

import "errors"

func defaultContext() (*Context, error) {
	return nil, errors.New("ispx: the default context requires ispx.wasm")
}
