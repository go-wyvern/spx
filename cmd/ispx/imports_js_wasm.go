//go:build llgo.wasmcompiler

package main

import (
	_ "embed"

	"github.com/xgo-dev/llgo/interp"
)

// Package metadata belongs to the host and must match its Go packages.
//
//go:embed imports.zip
var importsArchive []byte

func init() {
	var err error
	hostImports, err = interp.ReadImports(importsArchive)
	if err != nil {
		panic(err)
	}
}
