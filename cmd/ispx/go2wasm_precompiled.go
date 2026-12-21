//go:build js && wasm && ispx_go2wasm && ispx_precompiled

package main

import "github.com/goplus/spx/v4/pkg/ispx"

func webContext() (*ispx.Context, bool) { return nil, false }
