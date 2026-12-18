// The lab measures API boundaries in this window. A runner may supply additional
// spx-build-stage events during initGame. No project-specific hooks are needed.
const launchRoute = (() => {
	const panel = document.getElementById('route')
	const mode = document.getElementById('routeMode')
	const state = document.getElementById('routeState')
	const total = document.getElementById('routeTotal')
	const cover = document.getElementById('cover')
	const flow = document.getElementById('primaryFlow')
	const steps = Object.fromEntries(Array.from(flow.children, step => [step.dataset.stage, step]))
	let startedAt, lastAt, current, timer

	function format(ms) {
		return ms < 1000 ? ms.toFixed(1) + ' ms' : (ms / 1000).toFixed(2) + ' s'
	}

	function updateTime(now = performance.now()) {
		total.textContent = format(now - startedAt)
		if (current) current.querySelector('span').textContent = format(now - lastAt)
	}

	function finish(status, message) {
		if (panel.dataset.status === 'failed') return
		clearInterval(timer)
		if (current) {
			updateTime()
			current.dataset.state = status === 'failed' ? 'failed' : 'pending'
			current = null
		}
		panel.dataset.status = status
		state.textContent = cover.textContent = message
		cover.hidden = status === 'done'
	}

	function advance(step) {
		step.dataset.state = 'done'
		current = step.nextElementSibling
		while (current && current.hidden) current = current.nextElementSibling
		if (!current) {
			finish('done', '运行中')
			return
		}
		current.dataset.state = 'busy'
		const message = {
			files: '正在读取项目…',
			compiled: '正在编译游戏…',
			prepared: '正在装载项目…',
			started: '正在启动游戏…',
		}[current.dataset.stage]
		state.textContent = cover.textContent = message
		if (current.offsetLeft + current.offsetWidth > flow.scrollLeft + flow.clientWidth) {
			flow.scrollLeft = current.offsetLeft + current.offsetWidth - flow.clientWidth
		}
	}

	function mark(stage) {
		if (!current) return
		const now = performance.now()
		// Only show the Worker stages when the runner actually starts compilation.
		if (stage === 'compile' && current === steps.prepared && steps.compile.hidden) {
			steps.compile.hidden = steps.compiled.hidden = false
			current.dataset.state = 'pending'
			current.querySelector('span').textContent = '—'
			current = steps.compile
		}
		if (current !== steps[stage]) return
		updateTime(now)
		lastAt = now
		advance(current)
	}

	function start() {
		clearInterval(timer)
		startedAt = lastAt = performance.now()
		mode.hidden = true
		panel.dataset.status = 'busy'
		cover.hidden = false
		steps.compile.hidden = steps.compiled.hidden = true
		for (const step of flow.children) {
			step.dataset.state = 'pending'
			if (step !== steps.start) step.querySelector('span').textContent = '—'
		}
		flow.scrollLeft = 0
		advance(steps.start)
		updateTime()
		timer = setInterval(updateTime, 100)
	}

	function project(hasModule) {
		mode.textContent = hasModule ? '发布模式' : '源码模式'
		mode.hidden = false
		mark('files')
	}

	function ready(duration) {
		document.getElementById('preloadTime').textContent = format(duration)
		finish('idle', '点击 Start 启动游戏')
	}

	return { ready, start, project, mark, finish }
})()
