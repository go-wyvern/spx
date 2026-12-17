module github.com/goplus/spx/v4/cmd/ispx

go 1.27.0

require github.com/goplus/spx/v4 v4.0.0

require (
	github.com/creack/goselect v0.1.2 // indirect
	github.com/google/pprof v0.0.0-20260709232956-b9395ee17fa0 // indirect
	github.com/goplus/gogen v1.26.7 // indirect
	github.com/goplus/mod v0.22.1 // indirect
	github.com/goplus/spbase v0.1.1 // indirect
	github.com/goplus/xgo v1.8.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-tty v0.0.8 // indirect
	github.com/qiniu/x v1.19.3 // indirect
	github.com/tdewolff/minify/v2 v2.24.19 // indirect
	github.com/tdewolff/parse/v2 v2.8.16 // indirect
	github.com/visualfc/gid v0.3.6 // indirect
	github.com/xgo-dev/llgo v1.0.11-0.20261215082912-69f9169c445f // indirect
	github.com/xgo-dev/llgo/runtime v0.0.0-20261215082912-69f9169c445f // indirect
	github.com/xgo-dev/llvm v0.11.0 // indirect
	github.com/xgo-dev/plan9asm v0.7.0 // indirect
	go.bug.st/serial v1.6.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/arch v0.14.0 // indirect
	golang.org/x/image v0.23.0 // indirect
	golang.org/x/mobile v0.0.0-20220518205345-8578da9835fd // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

replace github.com/goplus/spx/v4 => ../..

replace golang.org/x/tools => github.com/xgo-dev/tools v0.51.1

// Use the jit fork for interp and its matching runtime until they land upstream.
replace github.com/xgo-dev/llgo v1.0.11-0.20261215082912-69f9169c445f => github.com/go-wyvern/llgo v0.0.0-20261217144606-07c16eb1405c

replace github.com/xgo-dev/llgo/runtime v0.0.0-20261215082912-69f9169c445f => github.com/go-wyvern/llgo/runtime v0.0.0-20261217144606-07c16eb1405c
