//go:build js && wasm && !ispx_go2wasm

package main

import (
	"github.com/goplus/ixgo"
	"github.com/goplus/spx/v4/pkg/ispx"
)

func webContext() (*ispx.Context, bool) {
	return ispx.NewContext(ixgo.SupportMultipleInterp | ixgo.EnableCachedReg), true
}
