import {$, dialog, show, help} from './dialogs.js'
import {updates} from './update.js'

const body = document.body
export const covered = () => body.classList.contains('covered')
export const option = (key,fallback = false) => (localStorage.getItem(key) ?? (fallback ? '1' : '0')) === '1'
export const save = (key,value) => localStorage.setItem(key,value ? '1' : '0')

export function initPrivacy(onCover, onRestore, sound) {
  function title(hidden) {
    document.title = hidden ? '项目排期表' : '象棋'
    $('#favicon').href = hidden ? '/sheet.svg' : '/xiangqi.svg'
    window.chrome?.webview?.postMessage(hidden ? 'cover' : 'board')
  }
  const auto = $('#auto')
  auto.checked = option('auto',true)
  let leave = option('mouseLeave')
  let seconds = Number(localStorage.getItem('idle')) || 0
  let deadline, timer
  // Mouse movement only advances a deadline. At most one idle timer runs.
  function activity() {
    if (!seconds || covered()) return
    deadline = Date.now()+seconds*1000
    if (!timer) timer = setTimeout(check,seconds*1000)
  }
  function check() {
    timer = null
    if (covered() || !seconds) return
    const left = deadline-Date.now()
    if (left > 0) timer = setTimeout(check,left)
    else cover()
  }
  function cover() {
    if (covered()) return
    body.classList.add('covered')
    title(true)
    clearTimeout(timer)
    timer = null
    if (dialog.open) dialog.close()
    $('#toast').hidden = true
    onCover()
    sessionStorage.setItem('covered','1')
    window.scrollTo(0,0)
  }
  function restore() {
    body.classList.remove('covered')
    title(false)
    sessionStorage.setItem('covered','0')
    onRestore()
    window.scrollTo(0,0)
    activity()
  }

  // Mask the page before the ordinary hotkeys, including inside a dialog,
  // while composing with an IME, or when an input owns keyboard focus.
  window.addEventListener('keydown',e => {
    if (e.key !== 'Escape') return
    e.preventDefault()
    e.stopImmediatePropagation()
    if (e.repeat) return
    if (!covered()) cover()
    else if (e.target.matches?.('input,select')) {
      // Esc in the task search must not accidentally uncover the board.
      if (e.target.type === 'search') {
        e.target.value = ''
        e.target.dispatchEvent(new Event('input'))
      }
      e.target.blur()
    } else restore()
  },true)
  document.querySelectorAll('[data-cover]').forEach(el => el.onclick = cover)
  $('#restore').onclick = restore
  auto.onchange = () => save('auto',auto.checked)
  const lostFocus = () => { if (auto.checked) cover() }
  window.addEventListener('blur',lostFocus)
  document.addEventListener('visibilitychange',() => { if (document.hidden) lostFocus() })
  window.addEventListener('pagehide',lostFocus)
  document.documentElement.addEventListener('mouseleave',e => {
    if (leave && !e.relatedTarget) cover()
  })
  for (const event of ['keydown','pointermove','pointerdown','wheel']) {
    document.addEventListener(event,activity,{capture:true,passive:true})
  }

  $('#settings').onclick = () => {
    const toggle = (id,text) => '<label class="preference">'+text+
      '<input type="checkbox" role="switch" class="switch" id="'+id+'"></label>'
    if (!show('preferences','视图设置','sliders',`
      <section id="sound-options"></section>
      <p class="preference-title">自动切到任务清单</p>
      `+toggle('start-switch','打开页面时先显示清单')+
      toggle('blur-switch','切换窗口或标签页')+
      toggle('leave-switch','鼠标移出页面')+`
      <label class="preference">无操作时
        <select id="idle">
          <option value="0">不切换</option><option value="30">30 秒后</option>
          <option value="60">1 分钟后</option><option value="180">3 分钟后</option>
          <option value="300">5 分钟后</option>
        </select>
      </label>
      <p class="preference-hint">切换后仍会同步。按 Esc 或点「排期明细」恢复。</p>
      <p class="preference-title">操作偏好</p>
      `+toggle('confirm-switch','提交前再次确认')+
      toggle('effects-switch',body.classList.contains('coded') ? '互动动画' : '番茄动画')+`
      <p class="preference-hint">代号模式或系统开启减少动态效果时，仅显示静态标记。</p>
      <div class="dialog-actions"><button class="btn" id="more-help">使用帮助</button>
      <button class="btn" id="updates" hidden>版本与更新</button>
      <button class="btn primary" data-close>完成</button></div>`)) return
    sound.settings($('#sound-options'))
    const connect = (id, key, value, changed) => {
      const input = $('#'+id)
      input.checked = value
      input.onchange = () => {
        save(key,input.checked)
        changed?.(input.checked)
      }
    }
    connect('start-switch','startCovered',option('startCovered'))
    connect('blur-switch','auto',auto.checked,v => { auto.checked = v })
    connect('leave-switch','mouseLeave',leave,v => { leave = v })
    connect('confirm-switch','confirmMove',option('confirmMove'))
    connect('effects-switch','effects',option('effects'))
    $('#idle').value = String(seconds)
    $('#idle').onchange = e => {
      seconds = Number(e.target.value)
      localStorage.setItem('idle',String(seconds))
      clearTimeout(timer)
      timer = null
      activity()
    }
    $('#more-help').onclick = help
    if (location.hostname === '127.0.0.1' || location.hostname === 'localhost') {
      $('#updates').hidden = false
      $('#updates').onclick = updates
    }
  }

  // HTML starts masked, so even a slow module load can't flash a game.
  if (option('startCovered') || sessionStorage.getItem('covered') === '1' || (document.hidden && auto.checked)) cover()
  else title(false)
  activity()
}
