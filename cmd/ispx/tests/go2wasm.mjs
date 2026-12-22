// Run against the actual output of build.sh --go2wasm with the compiler enabled.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { pathToFileURL } from 'node:url'

const dir = path.resolve(process.argv[2])
const ai = process.argv.includes('--ai')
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
assert(ispx_start({mode: 'invalid'}) instanceof Error)
// Exercise the XGo class registration and command-specific imports against
// the real host. The standard Go Wasm test harness has no shared Wasm table.
const script = text => ispx_build({ 'main.spx': new TextEncoder().encode(text) })
assert(script('onStart => {') instanceof Error)
const optional = script('var player ai.Player\n')
if (ai) assert.ifError(optional)
else assert.match(optional.message, /undefined.*ai/)
assert.ifError(script('onStart => { println("hello") }\n'))
assert.ifError(script('onStart => { println("rebuilt") }\n'))
const project = { 'main.xgo': new TextEncoder().encode('func main() {}\n') }
// A present, invalid guest must fail even when the source would build.
assert(ispx_build({ ...project, 'game.wasm': new Uint8Array() }) instanceof Error)
assert.ifError(ispx_build(project))
assert.ifError(ispx_start())
await Promise.resolve()
assert.ifError(ispx_stop())
await Promise.resolve()
for (let i = 1; i <= 2; i++) {
  const source = `package main
import "syscall/js"
func main(){js.Global().Set("testRun", ${i})}
`
  assert.ifError(ispx_build({ 'main.xgo': new TextEncoder().encode(source) }))
  assert.equal(globalThis.testRun, i === 1 ? undefined : i - 1)
  assert.ifError(ispx_start())
  await Promise.resolve()
  assert.equal(globalThis.testRun, i)
  assert.ifError(ispx_stop())
  await Promise.resolve()
}
console.log('Verified build, start, stop and rebuild on one go2wasm host')
