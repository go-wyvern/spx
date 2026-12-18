const assert = require('node:assert/strict')
const { readFileSync } = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const source = readFileSync(path.join(__dirname, '../web/game.js'), 'utf8')
const bindings = readFileSync(path.join(__dirname, '../../../godot_modules/spx/web/js/engine/gdspx.js'), 'utf8')

function newRunner(mode) {
    const calls = []
    const downloads = []
    const progress = []
    const threads = {}
    const exports = {}
    const goImports = {}
    const extension = () => {}
    const runtime = {
        _gdspx_ext_request_restart() { calls.push('restart') },
        _gdspx_audio_create_audio() {},
    }
    function checkBindings() {
        assert.equal(typeof context.go_wasm_init, 'function')
        assert.equal(typeof context.gdspx_dispatch, 'function')
        assert.equal(typeof context.gdspx_audio_create_audio, 'function')
    }
    const context = {
        EnginePackMode: mode,
        setTimeout, clearTimeout,
        LOG_LEVEL_VERBOSE: 1,
        isWasmCompressed: true,
        profiler: { profile: (_, fn) => fn(), mark() {}, measure() {} },
        GameGlobal: {},
        initExtensionWasm: extension,
        godotSdk: {
            set_engine(engine) {
                checkBindings()
                assert.equal(context.GameGlobal.engine, engine)
                calls.push('sdk')
            },
        },
        fetch: async url => {
            downloads.push(url)
            return { url, arrayBuffer: async () => url }
        },
        Engine: class {
            constructor(config) {
                calls.push('engine.create')
                assert.equal(config.wasmEngine, '/engine.wasm.br')
                this.rtenv = runtime
            }
            async init() {
                checkBindings()
                assert.equal(context.initExtensionWasm === extension, mode === 'worker')
                calls.push('engine.init')
            }
            async unpackEngineData(directory, name, data) {
                assert.equal(directory, 'engine')
                assert.equal(name, 'engine.zip')
                assert.equal(data, '/engine.zip')
                calls.push('engine.unpack')
            }
            async start({ args, canvas }) {
                assert.deepEqual(Array.from(args), ['--main-pack', 'engine/engine.zip', '--write-movie', 'engine/movie.avi'])
                assert.equal(canvas, runner.canvas)
                calls.push('engine.start')
            }
            updateAssetsData() {}
            deleteAssetsData() {}
            getPThread() {
                calls.push('threads')
                return threads
            }
        },
        WorkerMessageManager: class {
            bindMainThreadCallbacks(engine) {
                assert.equal(engine.rtenv, runtime)
                calls.push('callbacks')
            }
            setPThreads(value) {
                assert.equal(value, threads)
                calls.push('bindThreads')
            }
            callWorkerProjectDataUpdate(files, urls) {
                assert.equal(files, runner.nonAssetFiles)
                assert.equal(urls, runner.assetURLs)
                calls.push('project.update')
            }
        },
        Go: class {
            constructor() {
                checkBindings()
                this.importObject = goImports
            }
            run(instance) {
                assert.equal(instance.exports, exports)
                calls.push('logic.run')
                context.ispx_build = () => { calls.push('project.build') }
                return new Promise(() => {})
            }
        },
        WebAssembly: {
            Instance: class {},
            async instantiate(url, imports) {
                assert.equal(url, '/ispx.wasm.br')
                assert.equal(imports, goImports)
                calls.push('logic.load')
                return { instance: { exports } }
            },
            async instantiateStreaming(response, imports) {
                assert.equal((await response).url, '/ispx.wasm.br')
                assert.equal(imports, goImports)
                calls.push('logic.load')
                return { instance: { exports } }
            },
        },
        ispx_start(input) {
            assert.equal(input, null)
            assert.equal(context.Module, runtime)
            assert.equal(vm.runInContext('FFI === self', context), true)
            assert.equal(runner.gameLifecycle.completed, false)
            calls.push('project.start')
        },
        AllocGdObj: () => 1,
        ToJsObj: (_, result) => result,
        FreeGdObj() {},
    }
    context.window = context
    context.self = context
    vm.createContext(context)
    vm.runInContext(bindings, context)
    vm.runInContext(source, context)
    const runner = new context.GameRunner({
        gameCanvas: { focus: () => calls.push('focus') },
        recordingOnGameStart: true,
        onProgress: value => progress.push(value),
        assetURLs: {
            'engine.wasm': '/engine.wasm',
            'ispx.wasm': '/ispx.wasm',
            'engine.zip': '/engine.zip',
        },
    })
    runner.nonAssetFiles = {}
    return { runner, context, calls, downloads, progress }
}

test('forwards XGo sources alongside SPX scripts and JSON to the interpreter', () => {
    const { runner, context } = newRunner('normal')
    let inputs
    context.ispx_build = files => { inputs = files }
    const source = { content: Buffer.from('func answer() int { return 42 }') }
    runner.buildGame({
        'helper.xgo': source, 'main.spx': { content: [] },
        'assets/index.json': { content: [] }, 'assets/hero.png': { content: [] },
    })
    assert.deepEqual(Object.keys(inputs).sort(), ['assets/index.json', 'helper.xgo', 'main.spx'])
    assert.deepEqual(Buffer.from(inputs['helper.xgo']), source.content)
})

test('passes only root program images to the existing interpreter and reports its error', async () => {
    const { runner, context, calls } = newRunner('normal')
    await runner.InitEngine()
    const error = vm.runInContext('new Error("unsupported IR")', context)
    let inputs
    context.ispx_build = files => { inputs = files; return error }
    const image = Buffer.from([0, 1, 2, 255])
    await assert.rejects(runner.InitGame({
        'game.wasm': { content: image },
        'game.ll': { content: image },
        'game.llgo': { content: image },
        'assets/game.llgo': { content: [] },
        'assets/index.json': { content: [] },
    }), err => err === error)
    assert.deepEqual(Object.keys(inputs).sort(), ['assets/index.json', 'game.ll', 'game.llgo', 'game.wasm'])
    for (const path of ['game.wasm', 'game.ll', 'game.llgo']) {
        assert.deepEqual(Buffer.from(inputs[path]), image)
    }
    assert.deepEqual(Object.keys(runner.projectFilesMeta).sort(), ['assets/game.llgo', 'assets/index.json'])
    assert.equal(calls.filter(call => call === 'logic.load').length, 1)
})

for (const mode of ['normal', 'miniprogram', 'worker', 'minigame']) {
    test(`preserves runtime bootstrap and project startup in ${mode} mode`, async () => {
        const { runner, context, calls, downloads, progress } = newRunner(mode)
        await runner.InitEngine()
        const prepare = mode === 'minigame' ? ['sdk']
            : mode === 'worker' ? [] : ['logic.load', 'logic.run']
        const initialize = mode === 'minigame' ? ['logic.load', 'logic.run']
            : mode === 'worker' ? ['callbacks'] : []
        assert.deepEqual(calls, [
            'engine.create', ...prepare, 'engine.init', 'engine.unpack', ...initialize, 'engine.start',
        ])
        const wasm = mode === 'minigame' ? [] : ['/engine.wasm.br']
        if (mode === 'normal' || mode === 'miniprogram') wasm.push('/ispx.wasm.br')
        assert.deepEqual(downloads, [...wasm, '/engine.zip'])
        assert.deepEqual(progress, [0.5, 0.5, 0.6, 0.7, 0.8, 1])

        calls.length = 0
        await runner.InitGame({})
        await runner.StartGame()
        const startup = mode === 'worker' ? ['threads', 'bindThreads', 'project.update']
            : ['project.start']
        assert.deepEqual(calls, [...(mode === 'worker' ? [] : ['project.build']), 'restart', ...startup, 'focus'])
        if (mode !== 'worker') {
            const createAudio = context.gdspx_audio_create_audio
            assert.deepEqual({ ...createAudio() }, { low: 0, high: 0 })
        }
    })
}

test('waits for the new LLGo bridge before initializing the engine or building a project', async () => {
    const { runner, context, calls } = newRunner('normal')
    context.ispx_build = () => assert.fail('called a stale bridge')
    let register
    const run = context.Go.prototype.run
    context.Go.prototype.run = function (instance) {
        return new Promise(resolve => { register = resolve }).then(() => run.call(this, instance))
    }
    const startup = runner.InitEngine()
    const build = runner.InitGame({})
    await new Promise(resolve => setImmediate(resolve))
    assert.equal(typeof register, 'function')
    assert.equal(runner.go, null)
    assert.ok(!calls.includes('engine.init'))
    register()
    await Promise.all([startup, build])
    assert.ok(calls.indexOf('logic.run') < calls.indexOf('engine.init'))
    assert.ok(calls.includes('project.build'))
})

for (const mode of ['normal', 'minigame']) {
    test(`${mode} retries a failed Go launch before building the project`, async () => {
        const { runner, context, calls } = newRunner(mode)
        const run = context.Go.prototype.run
        const error = new Error('logic startup failed')
        context.Go.prototype.run = function () {
            context.Go.prototype.run = run
            if (mode === 'minigame') throw error
            return Promise.reject(error)
        }
        await assert.rejects(runner.InitEngine(), actual => actual === error)
        assert.equal(runner.engine, null)
        await runner.InitEngine()
        await runner.InitGame({})
        await runner.StartGame()
        assert.equal(calls.filter(call => call === 'logic.load').length, 2)
        assert.ok(calls.includes('project.start'))
    })
}

test('reports delayed LLGo initialization failures and permits retry', async () => {
    const { runner, context, calls } = newRunner('normal')
    const run = context.Go.prototype.run
    const error = new Error('module factory failed')
    context.Go.prototype.run = () => new Promise((_, reject) => setImmediate(() => reject(error)))
    await assert.rejects(runner.InitEngine(), actual => actual === error)
    assert.equal(runner.go, null)
    assert.ok(!calls.includes('engine.init'))
    context.Go.prototype.run = run
    await runner.InitEngine()
    await runner.InitGame({})
    assert.ok(calls.includes('project.build'))
})

test('rejects startup if the runtime exits before registering the bridge', async () => {
    const { runner, context } = newRunner('normal')
    context.Go.prototype.run = function () {
        setImmediate(() => this.exit(1))
        return new Promise(() => {})
    }
    await assert.rejects(runner.InitEngine(), /Go runtime exited during startup/)
    assert.equal(runner.go, null)
    assert.equal(runner.engine, null)
})

for (const step of ['init', 'unpackEngineData', 'start']) {
    test(`retries after engine.${step} fails without starting another Go runtime`, async () => {
        const { runner, context, calls } = newRunner('normal')
        const expected = new Error(step)
        const original = context.Engine.prototype[step]
        context.Engine.prototype[step] = function (...args) {
            context.Engine.prototype[step] = original
            throw expected
        }
        // A real Go runtime installs these callbacks, then stays alive across games.
        const run = context.Go.prototype.run
        const dispatch = () => {}
        context.Go.prototype.run = function (instance) {
            context.gdspx_dispatch = dispatch
            return run.call(this, instance)
        }
        await assert.rejects(runner.InitEngine(), err => err === expected)
        await runner.InitEngine()
        await runner.StartGame()
        assert.equal(calls.filter(call => call === 'logic.run').length, 1)
        assert.equal(calls.filter(call => call === 'engine.start').length, 1)
        assert.equal(context.gdspx_dispatch, dispatch)
    })
}

test('failed and exited engines cannot retire their successor', async () => {
    const { runner, context, calls } = newRunner('normal')
    const Base = context.Engine
    const engines = []
    context.Engine = class extends Base {
        constructor(config) {
            super(config)
            this.exit = config.onExit
            engines.push(this)
        }
        async start(args) {
            if (engines.length === 1) {
                this.exit(1)
                return
            }
            return super.start(args)
        }
    }
    await assert.rejects(runner.InitEngine(), /exited during startup/)
    await runner.InitEngine()
    engines[0].exit(1)
    assert.equal(runner.engine, engines[1])
    engines[1].exit(0)
    assert.equal(runner.engine, null)
    await runner.InitEngine()
    assert.equal(runner.engine, engines[2])
    assert.equal(calls.filter(call => call === 'logic.run').length, 1)
})

async function newSplitRunner() {
    const { context, runner } = newRunner('normal')
    runner.config.compiler = { loader: 'compiler/wasm_exec.js', wasm: 'compiler/ispx.wasm' }
    const stages = []
    const builds = []
    context.AbortController = AbortController
    context.CustomEvent = class {
        constructor(type, { detail }) { this.type = type; this.detail = detail }
    }
    context.dispatchEvent = e => {
        if (e.type === 'spx-build-stage') stages.push(e.detail.stage)
    }
    await runner.InitEngine()
    context.ispx_build = files => { builds.push(files) }
    return { context, runner, stages, builds }
}

test('split runtime returns the compiled image without mutating the source files', async () => {
    const { context, runner, stages, builds } = await newSplitRunner()
    const files = {
        'assets/data.png': { content: [5] }, 'assets/index.json': { content: [1] },
        'game.ll': { content: [2] }, 'game.llgo': { content: [2] },
        'main.spx': { content: [3] }, 'sprite.xgo': { content: [4] },
    }
    context.Go.compileInWorker = async ({ loader, wasm, entry, args, signal }) => {
        assert.equal(loader, 'compiler/wasm_exec.js')
        assert.equal(wasm, 'compiler/ispx.wasm')
        assert.equal(entry, 'ispx_build')
        assert.deepEqual(Object.keys(args[0]).sort(), ['assets/index.json', 'main.spx', 'sprite.xgo'])
        assert.equal(signal.aborted, false)
        return { image: args[0]['main.spx'] }
    }
    const first = await runner.InitGame(files)
    files['main.spx'].content = [7]
    const second = await runner.InitGame(files)
    assert.equal(first, builds[0]['game.wasm'])
    assert.equal(second, builds[1]['game.wasm'])
    assert.equal(files['game.wasm'], undefined)
    assert.deepEqual(builds.map(x => x['game.wasm'][0]), [3, 7])
    assert.deepEqual(stages, ['compile', 'compiled', 'prepared', 'compile', 'compiled', 'prepared'])
})

test('worker timestamps reach the page, but only the runner announces completion', async () => {
    const { context, runner } = await newSplitRunner()
    const events = []
    context.dispatchEvent = e => {
        if (e.type === 'spx-build-stage') events.push([e.detail.stage, e.detail.at])
    }
    context.Go.compileInWorker = async ({ onProgress }) => {
        onProgress('ready', 105.5)
        onProgress('go', 130)
        onProgress('ssa', 191)
        onProgress('ir', 399)
        onProgress('compiled', 453)
        return { image: new Uint8Array([7]) }
    }
    await runner.InitGame({ 'main.spx': { content: [3] } })
    assert.deepEqual(events, [
        ['compile', undefined], ['ready', 105.5], ['go', 130], ['ssa', 191],
        ['ir', 399], ['compiled', undefined], ['prepared', undefined],
    ])
})

test('a root module bypasses the compiler even alongside scripts, without fallback on an invalid image', async () => {
    const { context, runner, stages, builds } = await newSplitRunner()
    context.Go.compileInWorker = () => assert.fail('unexpected compiler')
    const files = { 'main.spx': { content: [] }, 'game.wasm': { content: [1, 2] } }
    await runner.InitGame(files)
    assert.deepEqual(Array.from(builds[0]['game.wasm']), [1, 2])
    context.ispx_build = () => vm.runInContext('new Error("bad image")', context)
    await assert.rejects(runner.InitGame({ 'game.wasm': { content: [] } }), /bad image/)
    assert.deepEqual(stages, ['prepared'])
})

test('stop aborts an active compile and a failed compile never runs a previous image', async () => {
    const { context, runner, builds } = await newSplitRunner()
    let started
    const ready = new Promise(resolve => { started = resolve })
    context.Go.compileInWorker = ({ signal }) => new Promise((resolve, reject) => {
        signal.addEventListener('abort', () => reject(signal.reason))
        started()
    })
    const files = { 'main.spx': { content: [6] } }
    const pending = runner.InitGame(files)
    await ready
    await Promise.all([pending, runner.StopGame()])
    context.Go.compileInWorker = async () => { throw new Error('compile failed') }
    await assert.rejects(runner.InitGame(files), /compile failed/)
    assert.equal(builds.length, 0)
    context.Go.compileInWorker = async () => ({ image: new Uint8Array([8]) })
    await runner.InitGame(files)
    assert.equal(builds.length, 1)
})
