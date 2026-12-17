const assert = require('node:assert/strict')
const { readFileSync } = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const source = readFileSync(path.join(__dirname, '../web/game.js'), 'utf8')
const bindings = readFileSync(path.join(__dirname, '../../../godot_modules/spx/web/js/engine/gdspx.js'), 'utf8')

function newRunner(mode) {
    const calls = []
    const images = []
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
        Error,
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
            static async runIR(bytes) {
                checkBindings()
                calls.push('image.load')
                let finish
                const image = { bytes, done: new Promise(resolve => { finish = resolve }) }
                images.push(image)
                context.ispx_build = files => {
                    image.files = files
                    calls.push('project.build')
                }
                context.ispx_start = start
                context.ispx_stop = () => { runner.onRuntimeReset(0) }
                context.ispx_dispose = () => {
                    calls.push('image.dispose')
                    finish(0)
                }
                return image
            }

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
    const start = context.ispx_start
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
    return { runner, context, calls, downloads, progress, images }
}

const project = { 'game.llgo': { content: Uint8Array.of(1, 2, 3).buffer } }

test('loads the visible image bytes once and forwards only JSON to SPX', async () => {
    const { runner, images } = newRunner('normal')
    const bytes = Buffer.from([4, 0, 255, 42, 0, 5]).subarray(1, 5)
    await runner.InitEngine()
    await runner.InitGame({
        'game.llgo': { content: bytes }, 'assets/sprite.llgo': { content: [] },
        'helper.xgo': { content: [] }, 'main.spx': { content: [] },
        'assets/index.json': { content: [1] }, 'assets/hero.png': { content: [] },
    })
    assert.equal(images.length, 1)
    assert.deepEqual(Buffer.from(images[0].bytes), bytes)
    assert.deepEqual(Object.keys(images[0].files), ['assets/index.json'])
    assert.deepEqual(Array.from(images[0].files['assets/index.json']), [1])
})

test('normal mode supports stop and restart, then waits for disposal before replacing an image', async () => {
    const { runner, images, context } = newRunner('normal')
    await runner.InitEngine()
    await runner.InitGame(project)
    await runner.StartGame()
    await assert.rejects(runner.InitGame(project), /Stop the current game/)
    await runner.StopGame()
    await runner.StartGame()
    assert.equal(images.length, 1)
    await runner.StopGame()
    let release
    const dispose = context.ispx_dispose
    context.ispx_dispose = () => { release = dispose }
    context.gdspx_on_contact_events = () => {}
    const next = runner.InitGame(project)
    await new Promise(setImmediate)
    assert.equal(images.length, 1)
    assert.equal(context.ispx_build, undefined)
    assert.equal(context.gdspx_on_contact_events, undefined)
    assert.equal(context.FFI, null)
    release()
    await next
    await runner.StartGame()
    assert.equal(images.length, 2)
})

test('failed and legacy images cannot reuse callbacks from the previous project', async () => {
    const { runner, context, calls } = newRunner('normal')
    await runner.InitEngine()
    await assert.rejects(runner.InitGame({}), /Missing game.llgo/)
    await runner.InitGame(project)
    const runIR = context.Go.runIR
    context.Go.runIR = async () => ({ done: Promise.resolve(1) })
    await assert.rejects(runner.InitGame(project), /recompile/)
    assert.equal(context.ispx_start, undefined)
    assert.equal(runner.image, null)
    const badImage = new Error('bad checksum')
    context.Go.runIR = async () => {
        context.ispx_build = () => {}
        throw badImage
    }
    await assert.rejects(runner.InitGame(project), error => {
        assert.equal(error.cause, badImage)
        assert.match(error.message, /bad checksum.*recompile/)
        return true
    })
    assert.equal(context.ispx_build, undefined)
    context.Go.runIR = async bytes => {
        const image = await runIR(bytes)
        context.ispx_build = () => new Error('bad config')
        return image
    }
    await assert.rejects(runner.InitGame(project), /bad config/)
    assert.equal(context.ispx_start, undefined)
    assert.equal(calls.filter(call => call === 'image.dispose').length, 2)
    context.Go.runIR = runIR
    await runner.InitGame(project)
    await runner.StartGame()
})

test('a failed image release prevents loading new assets and can be retried', async () => {
    const { runner, images, context } = newRunner('normal')
    await runner.InitEngine()
    await runner.InitGame(project)
    const dispose = context.ispx_dispose
    const busy = new Error('busy')
    context.ispx_dispose = () => busy
    let changed = false
    runner.engine.updateAssetsData = () => { changed = true }
    await assert.rejects(runner.InitGame(project), error => error === busy)
    assert.equal(changed, false)
    assert.equal(runner.image, images[0])
    context.ispx_dispose = dispose
    await runner.InitGame(project)
    assert.equal(changed, true)
    assert.equal(runner.image, images[1])
})

test('releases the image when startup or input preparation fails', async () => {
    const { runner, context, calls } = newRunner('normal')
    await runner.InitEngine()
    await runner.InitGame(project)
    context.ispx_start = () => new Error('start failed')
    await assert.rejects(runner.StartGame(), /start failed/)
    assert.equal(runner.image, null)
    assert.equal(context.ispx_start, undefined)
    await runner.InitGame(project)
    runner.waitInputSessionStarted = async () => { throw new Error('input failed') }
    await assert.rejects(runner.StartGame(), /input failed/)
    assert.equal(runner.image, null)
    assert.equal(calls.filter(call => call === 'image.dispose').length, 2)
})

for (const mode of ['normal', 'miniprogram', 'worker', 'minigame']) {
    test(`preserves runtime bootstrap and project startup in ${mode} mode`, async () => {
        const { runner, context, calls, downloads, progress } = newRunner(mode)
        await runner.InitEngine()
        const prepare = mode === 'minigame' ? ['sdk']
            : mode === 'miniprogram' ? ['logic.load', 'logic.run'] : []
        const initialize = mode === 'minigame' ? ['logic.load', 'logic.run']
            : mode === 'worker' ? ['callbacks'] : []
        assert.deepEqual(calls, [
            'engine.create', ...prepare, 'engine.init', 'engine.unpack', ...initialize, 'engine.start',
        ])
        const wasm = mode === 'minigame' ? [] : ['/engine.wasm.br']
        if (mode === 'miniprogram') wasm.push('/ispx.wasm.br')
        assert.deepEqual(downloads, [...wasm, '/engine.zip'])
        assert.deepEqual(progress, [0.5, 0.5, 0.6, 0.7, 0.8, 1])

        calls.length = 0
        await runner.InitGame(mode === 'normal' ? project : {})
        await runner.StartGame()
        const startup = mode === 'worker' ? ['threads', 'bindThreads', 'project.update']
            : ['project.start']
        const build = mode === 'worker' ? [] : mode === 'normal' ? ['image.load', 'project.build'] : ['project.build']
        assert.deepEqual(calls, [...build, 'restart', ...startup, 'focus'])
        if (mode !== 'worker') {
            const createAudio = context.gdspx_audio_create_audio
            assert.deepEqual({ ...createAudio() }, { low: 0, high: 0 })
        }
    })
}

for (const mode of ['miniprogram', 'minigame']) {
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

for (const step of ['init', 'unpackEngineData', 'start']) {
    test(`retries after engine.${step} fails without starting another Go runtime`, async () => {
        const { runner, context, calls } = newRunner('miniprogram')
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
    const { runner, context, calls } = newRunner('miniprogram')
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
