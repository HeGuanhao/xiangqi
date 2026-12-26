import {icon} from './icons.js'

// Use authoritative changes only. A long poll, a reconnect with several
// missed moves, undo or replay must not produce a burst of stale sounds.
export function cueForMove(now, before) {
  if (!before || now.room !== before.room || now.event !== 'move' ||
      now.version !== before.version + 1 || now.history.length !== before.history.length + 1) return
  const last = now.history.at(-1)
  if (now.result === 'mate') return 'mate'
  if (last.check || now.check) return 'check'
  return last.taken ? 'capture' : 'move'
}

const sounds = {move:'落子',capture:'吃子',check:'将军',mate:'将死'}
export function createSound(button, onProblem) {
  let muted = localStorage.getItem('muted') === '1'
  let volume = Number(localStorage.getItem('volume'))
  if (!Number.isFinite(volume) || volume < 1 || volume > 100) volume = 45
  let context, gain, active, token = 0
  const buffers = new Map()
  const visible = () => !document.hidden && document.hasFocus() && !document.body.classList.contains('covered')

  function stop() {
    token++
    if (active) {
      active.stop()
      active.disconnect()
      active = null
    }
  }
  function load(key) {
    if (!buffers.has(key)) {
      const pending = fetch('/sounds/'+key+'.wav').then(response => {
        if (!response.ok) throw Error('audio')
        return response.arrayBuffer()
      }).then(data => context.decodeAudioData(data))
      buffers.set(key,pending)
      pending.catch(() => buffers.delete(key))
    }
    return buffers.get(key)
  }
  // AudioContext must be activated by a real gesture, also in a LAN browser.
  function activate() {
    if (muted || !visible()) return
    try {
      if (!context) {
        context = new AudioContext()
        gain = context.createGain()
        gain.gain.value = volume / 100
        gain.connect(context.destination)
        for (const key of Object.keys(sounds)) load(key)
      }
      if (context.state !== 'running') context.resume().catch(() => {})
    } catch { /* Settings can still be used on browsers without Web Audio. */ }
  }
  async function play(key, preview = false) {
    if (!key || muted || !visible()) return
    if (preview) activate()
    // Don't unlock or queue autoplay for a passive observer.
    if (!context) {
      if (preview) onProblem('当前环境不支持播放音效')
      return
    }
    stop()
    const current = token
    const started = performance.now()
    try {
      const clip = await load(key)
      if (current !== token || muted || !visible() || (!preview && performance.now() - started > 300)) return
      if (context.state !== 'running') {
        if (preview) onProblem('请允许此页面播放声音')
        return
      }
      const source = context.createBufferSource()
      source.buffer = clip
      source.connect(gain)
      source.onended = () => {
        source.disconnect()
        if (active === source) active = null
      }
      active = source
      source.start()
    } catch {
      if (preview && current === token) onProblem('音效未能加载，请重试')
    }
  }
  function refresh() {
    const title = muted ? '取消静音' : '静音'
    button.setAttribute('aria-pressed',String(!muted))
    button.setAttribute('aria-label',title)
    button.title = title+'（S）'
    button.innerHTML = icon(muted ? 'muted' : 'speaker')+'<span>'+(muted ? '已静音' : '音效')+'</span>'
    const toggle = document.querySelector('#sound-switch')
    if (!toggle) return
    toggle.checked = !muted
    const slider = document.querySelector('#volume')
    slider.value = String(volume)
    slider.disabled = muted
    document.querySelector('#volume-value').textContent = volume+'%'
    document.querySelectorAll('[data-sample]').forEach(b => { b.disabled = muted })
  }
  function toggle() {
    muted = !muted
    localStorage.setItem('muted',muted ? '1' : '0')
    if (muted) stop()
    else activate()
    refresh()
  }
  function settings(container) {
    container.innerHTML = `
      <div class="sound-row">
        <label>对局音效<input type="checkbox" role="switch" class="switch" id="sound-switch"></label>
        <input id="volume" type="range" min="1" max="100" step="1" aria-label="音效音量">
        <output for="volume" id="volume-value"></output>
      </div>
      <div class="samples"><span>试听</span></div>`
    const slider = container.querySelector('#volume')
    slider.oninput = () => {
      volume = Number(slider.value)
      localStorage.setItem('volume',volume)
      if (gain) gain.gain.value = volume / 100
      refresh()
    }
    container.querySelector('#sound-switch').onchange = toggle
    for (const [key,name] of Object.entries(sounds)) {
      const sample = document.createElement('button')
      sample.dataset.sample = key
      sample.textContent = name
      sample.onclick = () => play(key,true)
      container.querySelector('.samples').append(sample)
    }
    refresh()
  }
  button.onclick = toggle
  window.addEventListener('pointerdown',activate,true)
  window.addEventListener('keydown',e => { if (e.key !== 'Escape') activate() },true)
  window.addEventListener('blur',stop)
  window.addEventListener('pagehide',stop)
  document.addEventListener('visibilitychange',() => { if (document.hidden) stop() })
  refresh()
  return {play,stop,settings}
}
