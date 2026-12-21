// Run against the actual output of build.sh --go2wasm with the compiler enabled.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { pathToFileURL } from 'node:url'

const dir = path.resolve(process.argv[2])
const file = name => pathToFileURL(path.join(dir, name))
globalThis.window = globalThis
globalThis.GameRunner = class {
  startLogicWasm() { throw Error('expected the go2wasm Web loader') }
}
await import(file('native.js'))
const runner = new GameRunner()
runner.config = { wasmModule: await WebAssembly.compile(await readFile(file('ispx.wasm'))) }
await runner.startLogicWasm()
const host = runner.logicWasmInstance
await runner.startLogicWasm()
assert.equal(runner.logicWasmInstance, host)

assert(ispx_build({ 'game.wasm': new Uint8Array() }) instanceof Error)
assert(ispx_build({ 'host.wasm': new Uint8Array() }) instanceof Error)
assert(ispx_start({mode: 'invalid'}) instanceof Error)
for (let i = 1; i <= 2; i++) {
  const source = `package main
import "syscall/js"
func main(){js.Global().Set("testRun", ${i})}
`
  assert.ifError(ispx_build({ 'main.go': new TextEncoder().encode(source) }))
  assert.equal(globalThis.testRun, i === 1 ? undefined : i - 1)
  assert.ifError(ispx_start())
  await Promise.resolve()
  assert.equal(globalThis.testRun, i)
  assert.ifError(ispx_stop())
  await Promise.resolve()
}
console.log('Verified build, start, stop and rebuild on one go2wasm host')
