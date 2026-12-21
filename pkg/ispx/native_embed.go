//go:build (!js || !wasm) && ispx_embed

package ispx

import _ "embed"

//go:embed native_host.wasm
var embeddedHost []byte

func nativeHost() ([]byte, error) { return embeddedHost, nil }
