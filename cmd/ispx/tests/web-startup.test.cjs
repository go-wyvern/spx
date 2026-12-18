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
    const stage = name => events['spx-build-stage']({ detail: { stage: name } })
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
    let now = 0
    const ctx = vm.createContext({
        document: { getElementById: element }, location: { search: '' }, URLSearchParams,
        performance: { now: () => ++now }, addEventListener() {},
        setTimeout() {}, clearTimeout() {}, setInterval() {}, clearInterval() {},
    })
    ctx.window = ctx
    for (const script of ['lab/route.js', 'lab/index.js']) vm.runInContext(web(script), ctx)
    ctx.loadProjectArchive = async () => ({ 'main.spx': new Uint8Array() })
    await ctx.initializeRuntime()
    return { ctx, nodes, runner, stage, steps }
}

test('Stop during compilation cannot launch the cancelled game or clear the recording baseline', async () => {
    const { ctx, runner, nodes, stage } = await lab()
    const building = Promise.withResolvers()
    const aborted = Promise.withResolvers()
    const capture = vm.runInContext('captureState', ctx)
    capture.rootHandle = { getDirectoryHandle() { assert.fail('unexpected baseline access') } }
    runner.initGame = () => {
        stage('compile')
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
    const { ctx, runner, nodes, stage, steps } = await lab()
    runner.initGame = async () => { stage('compile'); throw Error('bad source') }
    await assert.rejects(ctx.startGame({ input: null }), /bad source/)
    assert.equal(nodes.route.dataset.status, 'failed')
    assert.equal(nodes.startGameBtn.disabled, false)

    for (const saved of [false, true]) {
        ctx.loadProjectArchive = async () => saved ? { 'game.wasm': new Uint8Array() } : {}
        runner.initGame = async () => {
            if (!saved) {
                stage('compile')
                stage('compiled')
                assert.equal(nodes.stopGameBtn.disabled, true)
            }
            stage('prepared')
        }
        await ctx.startGame({ input: null })
        assert.equal(nodes.route.dataset.status, 'done')
        assert.equal(nodes.routeMode.textContent, saved ? '发布模式' : '源码模式')
        const visible = steps.filter(step => !step.hidden)
        assert.equal(visible.length, saved ? 4 : 6)
        assert.ok(visible.every(step => step.dataset.state === 'done'))
        assert.ok(visible.slice(1).every(step => nodes[step.dataset.stage].textContent.endsWith(' ms')))
        await ctx.stopGame()
    }
    assert.equal(runner.starts, 2)
})
