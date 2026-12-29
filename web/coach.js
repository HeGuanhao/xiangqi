import {$} from './dialogs.js'
import {coordinate,label} from './notation.js'
import {describeAdvice,explainAttempt,ruleFor} from './guidance.js'
import {markBoard} from './markers.js'

export function createCoach(game,board) {
  const panel = $('#coach')
  const suggest = $('#coach-suggest')
  const guide = $('#ai-guide')
  let enabled = sessionStorage.getItem('practice') === '1'
  let position, controller, advice, pending, focus, failed
  let once = false, requested = false

  function tell(title,text,tone='') {
    panel.dataset.tone = tone
    $('#coach-title').textContent = title
    $('#coach-text').textContent = text
  }

  function exposure(move) {
    if (panel.hidden || !move) return
    return advice?.exposed?.find(r => r.from === move.from && r.to === move.to)
  }

  function select(from) {
    if (panel.hidden) return
    const s = game.state
    if (once && from >= 0 && from !== focus?.from) return hide()
    const risks = advice?.exposed?.filter(r => r.from === from) || []
    if (focus && from >= 0 && from !== focus.from) focus = null
    guide.setAttribute('aria-pressed',String(!!focus || requested))
    const threat = exposure(pending)
    markBoard(board,pending ? {block:threat?.by} : {...focus,risks:once ? [] : risks})
    suggest.hidden = once && !failed
    suggest.disabled = !!controller || !!pending || !s.legal.length
    suggest.querySelector('span').textContent = controller ? '分析中' : failed ? '重试' : focus ? '收起提示' : '提示一步'
    if (threat) {
      const piece = label(s.board[threat.by])
      return tell('落子前再看一眼',coordinate(threat.by)+' 的对方'+piece+'能在下一步吃掉这枚'+label(s.board[pending.from])+'。想好要不要交换，再点确认。','risk')
    }
    if (pending && (controller || failed)) return tell('还没有确认风险','当前没有分析结果。请自行判断，也可以取消这一步。','risk')
    if (pending) return tell('确认这一步','看看走完以后，自己的将帅和其他棋子还有没有保护。')
    if (!s.legal.length) return tell('轮到电脑了','等它走完，先看看刚走的棋子在攻击谁。')
    if (focus) {
      const {title,text} = describeAdvice(s,advice)
      return tell(title,text)
    }
    if (requested && controller) return tell('正在分析这一步','正在比较你的走法和对方可能的应手。')
    if (failed) return tell('暂时没算出下一步','请检查本机连接，或点重试。')
    if (from >= 0) {
      const piece = s.board[from]
      const caution = risks.length ? ' 橙色落点可能被吃，点一下看是谁能吃。' : ''
      return tell(label(piece)+' · '+coordinate(from),ruleFor(piece,from)+caution,risks.length?'risk':'')
    }
    if (s.check) return tell('先解除将军','试一试躲开、挡住或吃掉对方进攻的棋子。','risk')
    if (controller) return tell('看看棋盘','点自己的棋子看走法。正在检查哪些落点可能被对方吃到。')
    tell('这一步你来选','选棋子看走法，橙色落点可能被吃。拿不准时，点「提示一步」。')
  }

  function explain(from,to) {
    if (panel.hidden || pending || once) return false
    const info = explainAttempt(game.state,from,to)
    if (!info) return false
    focus = null
    select(from)
    if (info.mark >= 0) markBoard(board,{block:info.mark})
    tell('再试一次',info.text,'risk')
    return true
  }

  function stop() {
    controller?.abort()
    controller = null
    focus = null
    requested = false
  }

  async function request() {
    const current = new AbortController()
    controller = current
    failed = false
    const timeout = setTimeout(() => current.abort(),8000)
    try {
      const data = await game.advice(current.signal)
      if (controller === current) advice = data
    } catch { /* The board and piece rules still work if the hint timed out. */ }
    finally {
      clearTimeout(timeout)
      if (controller === current) {
        controller = null
        failed = !advice
        if (requested && advice) focus = advice.suggestion
        requested = false
        select(board.selected)
      }
    }
  }

  function enable(value=true) {
    if (once) hide()
    enabled = value
    sessionStorage.setItem('practice',value?'1':'0')
    if (!value) hide()
  }

  function hide() {
    if (panel.hidden) return
    stop()
    once = false
    panel.hidden = true
    guide.setAttribute('aria-pressed','false')
    panel.removeAttribute('data-once')
    markBoard(board)
  }

  function show() {
    panel.toggleAttribute('data-once',once)
    panel.hidden = false
    const name = once ? 'AI 指导' : '边下边学'
    panel.querySelector('h2').textContent = name
    panel.setAttribute('aria-label',name)
    const close = $('#coach-close')
    close.title = once ? '收起 AI 指导（H）' : '关闭实战提示'
    close.setAttribute('aria-label',close.title)
  }

  function update(s,hidden,proposed) {
    guide.hidden = s.mode !== 'ai' || hidden
    guide.disabled = !!proposed || !s.legal.length || !!s.result
    if (s.mode !== 'ai' && enabled) enable(false)
    if (position?.room !== s.room || position.version !== s.version) {
      hide()
      advice = null
      position = {room:s.room,version:s.version}
      failed = false
    }
    pending = proposed
    if (guide.hidden || s.result || (once && pending)) return hide()
    if (!enabled) return
    show()
    if (s.legal.length && !failed && !advice && !controller) request()
  }

  function toggleHint() {
    if (guide.disabled || guide.hidden || document.body.matches('.covered,.learning')) return
    if (once && !failed) return hide()
    if (!enabled) {
      once = true
      show()
    }
    if (advice) focus = focus ? null : advice.suggestion
    else {
      requested = !requested
      if (!controller) request()
    }
    board.stopDrag()
    board.selected = -1
    board.render()
  }
  guide.onclick = suggest.onclick = toggleHint
  $('#coach-close').onclick = () => once ? hide() : enable(false)

  function needsConfirmation(move) {
    return enabled && !panel.hidden && (!advice || !!exposure(move))
  }
  return {enable,hide,update,select,explain,needsConfirmation}
}
