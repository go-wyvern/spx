// Measure startup through startGame's return. A saved module bypasses the
// compiler, but keeps its stages visible without inventing timestamps.
const launchRoute = (() => {
	const panel = document.getElementById('route')
	const state = document.getElementById('routeState')
	const total = document.getElementById('routeTotal')
	const cover = document.getElementById('cover')
	const flow = document.getElementById('primaryFlow')
	const loadDetail = document.getElementById('loadDetail')
	const steps = Object.fromEntries(Array.from(flow.children, step => [step.dataset.stage, step]))
	const direct = ['start', 'ready', 'started']
	const coarse = ['start', 'ready', 'coarse', 'started']
	const compilation = ['go', 'ssa', 'ir', 'compiled']
	const detailed = ['start', 'ready', ...compilation, 'started']
	const messages = {
		ready: '正在加载游戏…',
		coarse: '正在编译游戏…',
		go: '正在生成 Go 源码…',
		ssa: '正在构建 Go SSA…',
		ir: '正在生成 LLVM IR…',
		compiled: '正在生成 game.wasm…',
		started: '正在启动游戏…',
	}
	let path, times, current, lastAt, timer, hasModule

	function format(ms) {
		return ms < 1000 ? ms.toFixed(1) + ' ms' : (ms / 1000).toFixed(2) + ' s'
	}

	function updateTime(now = performance.now()) {
		total.textContent = format(now - times.start)
		if (current) steps[current].querySelector('span').textContent = format(now - lastAt)
	}

	function finish(status, message) {
		if (panel.dataset.status === 'failed') return
		clearInterval(timer)
		if (current) {
			updateTime()
			steps[current].dataset.state = status === 'failed' ? 'failed' : 'pending'
			current = null
		}
		panel.dataset.status = status
		state.textContent = cover.textContent = message
		cover.hidden = status === 'done'
	}

	function render(now) {
		current = path.find(key => times[key] == null)
		for (const [key, step] of Object.entries(steps)) {
			const skipped = hasModule && compilation.includes(key)
			step.hidden = !skipped && !path.includes(key)
			if (skipped) {
				step.dataset.state = 'skipped'
				step.querySelector('span').textContent = '跳过'
				continue
			}
			if (step.hidden) continue
			const done = times[key] != null
			step.dataset.state = done ? 'done' : current === key ? 'busy' : 'pending'
			if (key !== 'start') {
				step.querySelector('span').textContent = done ? format(times[key] - lastAt) : '—'
			}
			if (done) lastAt = times[key]
		}
		updateTime(now)
		if (!current) {
			finish('done', '运行中')
			return
		}
		state.textContent = cover.textContent = messages[current]
		const step = steps[current]
		if (step.offsetLeft + step.offsetWidth > flow.scrollLeft + flow.clientWidth) {
			flow.scrollLeft = step.offsetLeft + step.offsetWidth - flow.clientWidth
		}
	}

	function mark(stage, at) {
		if (!current) return
		const now = performance.now()
		// Worker and page clocks have different origins. Ignore message delivery
		// latency, clamping the remote instant to this launch's current interval.
		const local = Number.isFinite(at) ? at - performance.timeOrigin : NaN
		const measured = Number.isFinite(local) ? Math.max(lastAt, Math.min(local, now)) : now
		if (stage === 'compile' && current === 'ready' && !hasModule) {
			// A cold worker may still be downloading. Keep loading in progress
			// until it actually reaches the compiler entry.
			times.compile = now
			loadDetail.textContent = 'game.zip · Worker'
		} else if (stage === 'compiled' && times.compile != null && path === detailed && current !== 'compiled' && current !== 'started') {
			// Older loaders and partial traces can only measure one interval.
			path = coarse
			if (times.ready == null) {
				times.ready = times.compile
				loadDetail.textContent = 'game.zip'
			}
			times.coarse = now
		} else if (stage === 'prepared' && current === 'ready') {
			// Runners without any compiler events can only time loading and startup.
			path = direct
			times.ready = now
		} else if (stage === current) {
			times[stage] = measured
		} else {
			return
		}
		render(now)
	}

	function start() {
		clearInterval(timer)
		path = detailed
		hasModule = false
		times = { start: performance.now() }
		loadDetail.textContent = 'game.zip'
		panel.dataset.status = 'busy'
		cover.hidden = false
		flow.scrollLeft = 0
		render(times.start)
		timer = setInterval(updateTime, 100)
	}

	function project(saved, cached) {
		hasModule = saved
		if (cached) loadDetail.textContent = 'game.zip · 缓存命中'
		if (hasModule) {
			path = direct
			render(performance.now())
		}
	}

	function ready(duration) {
		document.getElementById('preloadTime').textContent = format(duration)
		finish('idle', '点击 Start 启动游戏')
	}

	return { ready, start, project, mark, finish }
})()
