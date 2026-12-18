const assert = require('node:assert/strict')
const { readFileSync } = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const vm = require('node:vm')

const web = name => readFileSync(path.join(__dirname, '../../spx/template/platform/web', name), 'utf8')

async function lab() {
    const nodes = {}
    const element = id => nodes[id] ??= { dataset: {}, style: {}, addEventListener() {}, setAttribute() {} }
    const steps = Array.from(web('index.html').matchAll(/<li data-stage="(\w+)"/g), ([, stage]) => ({
        dataset: { stage }, querySelector() { return element(stage) },
    }))
    steps.forEach((step, i) => { step.nextElementSibling = steps[i + 1] })
    element('primaryFlow').children = steps

    const events = {}
    const clock = { timeOrigin: 1710000000000, ms: 0, now() { return this.ms } }
    const stage = (name, at) => events['spx-build-stage']({ detail: { stage: name, at } })
    const runner = element('runnerFrame').contentWindow = {
        addEventListener(name, fn) { events[name] = fn },
        onGameError() {}, onGameExit() {}, onEngineCrash() {},
        spxConfigureRunner: () => ({ input: { defaultMode: 'normal' } }),
        spxCreateInputSession: mode => ({ mode }),
        async initEngine(_, { compiler }) {
            assert.equal(compiler.loader, 'compiler/wasm_exec.js')
            assert.equal(compiler.wasm, 'compiler/ispx.wasm')
        },
        starts: 0,
        async startGame() { this.starts++ },
        async stopGame() { return { stopped: true } },
    }
    const ctx = vm.createContext({
        document: { getElementById: element }, location: { search: '' }, URLSearchParams,
        performance: clock, addEventListener() {},
        setTimeout() {}, clearTimeout() {}, setInterval() {}, clearInterval() {},
    })
    ctx.window = ctx
    for (const script of ['lab/route.js', 'lab/index.js']) vm.runInContext(web(script), ctx)
    const requests = []
    const archive = { bytes: [1], etag: '"v1"', unzips: 0 }
    ctx.fetch = async (url, { headers, cache }) => {
        assert.equal(cache, 'no-store')
        const tag = headers['If-None-Match']
        requests.push([url, tag])
        if (tag && tag === archive.etag) return { status: 304, ok: false }
        return {
            ok: true, status: 200, headers: { get: () => archive.etag },
            arrayBuffer: async () => Uint8Array.from(archive.bytes).buffer,
        }
    }
    ctx.fflate = { unzipSync(bytes) {
        archive.unzips++
        return { 'main.spx': bytes }
    } }
    await ctx.initializeRuntime()
    return { ctx, nodes, runner, stage, steps, clock, archive, requests }
}

test('Stop and Start revalidate game.zip and reuse only its successful module', async () => {
    const { ctx, runner, nodes, steps, archive, requests, stage } = await lab()
    const builds = []
    runner.initGame = async files => {
        if (files['game.wasm']) {
            assert.equal(new Uint8Array(files['game.wasm'].content)[0], 11)
            return
        }
        const source = new Uint8Array(files['main.spx'].content)[0]
        builds.push(source)
        for (const key of ['compile', 'ready', 'go', 'ssa', 'ir', 'compiled', 'prepared']) stage(key)
        return new Uint8Array([source + 10])
    }
    const run = async (cached, url = '/game.zip') => {
        await ctx.startProject(url, { input: null })
        assert.equal(steps.filter(s => s.dataset.state === 'skipped').length, cached ? 4 : 0)
        assert.equal(nodes.loadDetail.textContent.includes('缓存命中'), cached)
        await ctx.stopGame()
    }
    await run(false)
    await run(true)
    assert.equal(archive.unzips, 1)
    archive.etag = '"v2"'
    archive.bytes = [2]
    await run(false)
    await run(false, '/second.zip')
    assert.deepEqual(requests, [['/game.zip', undefined], ['/game.zip', '"v1"'],
        ['/game.zip', '"v1"'], ['/second.zip', undefined]])
    assert.deepEqual(builds, [1, 2, 2])
})

test('servers without validators reuse identical ZIPs but not same-size edits', async () => {
    const { ctx, runner, archive } = await lab()
    archive.etag = null
    const modules = []
    runner.initGame = async files => {
        modules.push(Object.hasOwn(files, 'game.wasm'))
        return new Uint8Array([7])
    }
    for (const value of [1, 1, 2]) {
        archive.bytes = [value]
        await ctx.startGame({ input: null })
        await ctx.stopGame()
    }
    assert.equal(archive.unzips, 2)
    assert.deepEqual(modules, [false, true, false])
})

test('a failed start cannot publish the freshly compiled image', async () => {
    const { ctx, runner, requests } = await lab()
    runner.initGame = async files => {
        assert.equal(files['game.wasm'], undefined)
        return new Uint8Array([7])
    }
    runner.startGame = async () => { throw Error('bad module') }
    await assert.rejects(ctx.startGame({ input: null }), /bad module/)
    runner.startGame = async () => {}
    await ctx.startGame({ input: null })
    assert.deepEqual(requests, [['/game.zip', undefined], ['/game.zip', undefined]])
})

test('Stop during compilation cannot launch the cancelled game or clear the recording baseline', async () => {
    const { ctx, runner, nodes, stage } = await lab()
    const building = Promise.withResolvers()
    const aborted = Promise.withResolvers()
    const capture = vm.runInContext('captureState', ctx)
    capture.rootHandle = { getDirectoryHandle() { assert.fail('unexpected baseline access') } }
    runner.initGame = () => {
        stage('compile')
        stage('ready')
        stage('go')
        building.resolve()
        return aborted.promise
    }
    runner.stopGame = async () => {
        aborted.resolve()
        return { stopped: false }
    }
    const start = ctx.startGame({ input: { mode: 'record' } })
    await building.promise
    assert.equal(nodes.stopGameBtn.disabled, false)
    await Promise.all([start, ctx.stopGame()])
    assert.equal(runner.starts, 0)
    assert.equal(capture.session.inputReplaySaved, false)
    assert.equal(nodes.route.dataset.status, 'stopped')
    assert.equal(nodes.startGameBtn.disabled, false)
})

test('a failed build can be retried, then a saved module skips compilation on the next start', async () => {
    const { ctx, runner, nodes, stage, steps, archive } = await lab()
    runner.initGame = async () => {
        stage('compile')
        stage('ready')
        throw Error('bad source')
    }
    await assert.rejects(ctx.startGame({ input: null }), /bad source/)
    assert.equal(nodes.route.dataset.status, 'failed')
    assert.equal(steps.find(step => step.dataset.stage === 'go').dataset.state, 'failed')
    assert.equal(nodes.startGameBtn.disabled, false)

    assert.doesNotMatch(web('index.html'), /routeMode/)
    for (const saved of [false, true, false]) {
        archive.etag = saved ? '"saved"' : '"source"'
        ctx.fflate.unzipSync = () => saved
            ? { 'main.spx': new Uint8Array(), 'game.wasm': new Uint8Array([1]) }
            : { 'main.spx': new Uint8Array(), 'assets/game.wasm': new Uint8Array([1]) }
        runner.initGame = async () => {
            if (!saved) {
                for (const key of ['compile', 'ready', 'go', 'ssa', 'ir', 'compiled']) stage(key)
                assert.equal(nodes.stopGameBtn.disabled, true)
            }
            stage('prepared')
        }
        await ctx.startGame({ input: null })
        assert.equal(nodes.route.dataset.status, 'done')
        assert.equal(nodes.routeMode, undefined)
        const visible = steps.filter(step => !step.hidden)
        assert.deepEqual(visible.map(step => step.dataset.stage),
            ['start', 'ready', 'go', 'ssa', 'ir', 'compiled', 'started'])
        for (const { dataset: { stage, state } } of visible) {
            if (saved && ['go', 'ssa', 'ir', 'compiled'].includes(stage)) {
                assert.equal(state, 'skipped')
                assert.equal(nodes[stage].textContent, '跳过')
            } else {
                assert.equal(state, 'done')
                if (stage !== 'start') assert.match(nodes[stage].textContent, / ms$/)
            }
        }
        await ctx.stopGame()
    }
    assert.equal(runner.starts, 3)
})

test('a saved game times only loading and startup, even without runner events', async () => {
    const { ctx, runner, nodes, steps, clock } = await lab()
    ctx.fflate.unzipSync = () => ({ 'game.wasm': new Uint8Array([1]) })
    runner.initGame = async () => {
        assert.equal(steps.filter(step => step.dataset.state === 'skipped').length, 4)
        clock.ms = 75
    }
    runner.startGame = async () => { clock.ms = 100 }
    await ctx.startGame({ input: null })
    assert.equal(nodes.ready.textContent, '75.0 ms')
    assert.equal(nodes.started.textContent, '25.0 ms')
    assert.equal(nodes.routeTotal.textContent, '100.0 ms')
})

test('Worker timestamps exclude delivery delay and all six intervals add up to startGame return', async () => {
    const { ctx, runner, nodes, stage, steps, clock } = await lab()
    runner.initGame = async () => {
        clock.ms = 25
        stage('compile')
        assert.equal(steps.find(s => s.dataset.stage === 'ready').dataset.state, 'busy')
        assert.equal(steps.find(s => s.dataset.stage === 'go').dataset.state, 'pending')
        // Stage events reach the parent long after the actual measurements.
        clock.ms = 710
        for (const [key, ms] of [['ready', 100], ['go', 125], ['ssa', 250], ['ir', 450]]) {
            stage(key, clock.timeOrigin + ms)
        }
        clock.ms = 810
        stage('compiled')
        clock.ms = 830
        stage('prepared')
    }
    runner.startGame = async () => { clock.ms = 900 }
    await ctx.startGame({ input: null })
    const values = ['ready', 'go', 'ssa', 'ir', 'compiled', 'started'].map(key => nodes[key].textContent)
    assert.deepEqual(values, ['100.0 ms', '25.0 ms', '125.0 ms', '200.0 ms', '360.0 ms', '90.0 ms'])
    assert.equal(nodes.routeTotal.textContent, '900.0 ms')
})

test('old or incomplete compiler event streams report one aggregate, other runners need no events', async () => {
    const { ctx, runner, nodes, stage, steps, clock } = await lab()
    for (const events of [['compile', 'compiled'], ['compile', 'ready', 'go', 'compiled'], []]) {
        runner.initGame = async () => {
            for (const key of events) {
                clock.ms += 10
                stage(key)
            }
        }
        await ctx.startGame({ input: null })
        assert.equal(nodes.route.dataset.status, 'done')
        assert.deepEqual(steps.filter(s => !s.hidden).map(s => s.dataset.stage), events.length
            ? ['start', 'ready', 'coarse', 'started']
            : ['start', 'ready', 'started'])
        if (events.length) assert.equal(nodes.coarse.textContent, events.length === 2 ? '10.0 ms' : '20.0 ms')
        await ctx.stopGame()
    }
})
