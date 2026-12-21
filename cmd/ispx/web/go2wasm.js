// Original SPX packages execute in the shared go2wasm host and guest.
GameRunner.prototype.loadLogicWasm = async function (logicReady) {
  const [{ instantiateHost }, module] = await Promise.all([
    import('./javascript.js'),
    this.config.wasmModule || WebAssembly.compileStreaming(logicReady || fetch(this.wasmURL('ispx.wasm')))
  ])
  this.logicWasmInstance = await instantiateHost(module, { javascript: true })
}

GameRunner.prototype.runLogicWasm = function () {
  const host = this.logicWasmInstance.exports
  host.main()
  let scheduled = false
  const pump = () => {
    if (scheduled) return
    scheduled = true
    queueMicrotask(() => {
      scheduled = false
      host.__go2wasm_dispatch(0, 0)
    })
  }
  for (const key of ['ispx_start', 'ispx_stop']) {
    const call = window[key]
    window[key] = (...args) => {
      const result = call(...args)
      if (!result) pump()
      return result
    }
  }
  // SPX registers this callback once, when it links the engine. Leave an
  // ordinary writable function afterwards so observers can detach cleanly.
  Object.defineProperty(window, 'gdspx_dispatch', {
    configurable: true,
    set(call) {
      Object.defineProperty(window, 'gdspx_dispatch', {
        configurable: true, enumerable: true, writable: true,
        value(...args) {
          const result = call(...args)
          pump()
          return result
        }
      })
    }
  })
}

// Newer Web runners start the logic module in one step. v4.0.4 invokes
// loadLogicWasm and runLogicWasm separately.
if (GameRunner.prototype.startLogicWasm) {
  GameRunner.prototype.startLogicWasm = async function (logicReady) {
    if (this.go) return
    await this.loadLogicWasm(logicReady)
    this.runLogicWasm()
    this.go = this.logicWasmInstance
  }
}

const buildOriginalProject = GameRunner.prototype.buildGame
GameRunner.prototype.buildGame = function (files) {
  if (this.pendingStops > 0) return
  if (this.gameLifecycle && !this.gameLifecycle.completed) throw Error('Stop the running game before rebuilding')
  if (!files['game.wasm']) return buildOriginalProject.call(this, files)
  const project = Object.create(null)
  for (const [name, file] of Object.entries(files)) {
    if (name.endsWith('.json')) project[name] = new Uint8Array(file.content)
  }
  project['game.wasm'] = new Uint8Array(files['game.wasm'].content)
  const result = window.ispx_build(project)
  if (result instanceof Error) throw result
}
