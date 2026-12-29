import {fillIcons, icon} from './icons.js'
import {Board} from './board.js'
import {coordinate, coordinates, label, notation, parseMove, practicePly} from './notation.js'
import {MoveLog} from './history.js'
import {initPrivacy, covered, option, save} from './privacy.js'
import {Session} from './session.js'
import {initTasks, addTaskColumns} from './tasks.js'
import {$, dialog, message, help, confirmAction, invite, share} from './dialogs.js'
import {clearEffects, throwTomato} from './tomato.js'
import {createSound, cueForMove} from './sound.js'
import {initUpdates} from './update.js'
import {createOdds} from './odds.js'
import {createStudy} from './study.js'
import {createCoach} from './coach.js'

fillIcons()
initTasks()
const body = document.body
const sound = createSound($('#audio-toggle'), text => message(text,true))
const group = (selector,fn) => document.querySelectorAll(selector).forEach(fn)
const press = (el,value) => el.setAttribute('aria-pressed',String(value))
const sideName = side => side === 'red' ? '先手' : '后手'
const storedLevel = () => localStorage.getItem('level') || 'medium'
const levelNotes = {
  low:'最多看 2 手，防直接吃回和一步将死，接近的走法会轮换',
  medium:'主搜索最多 4 手，会继续检查吃子和应将，限时 0.3 秒',
  high:'主搜索最多 8 手，深入比较连续攻防，限时 1.45 秒',
}
const game = new Session(update, sync, expired)
const board = new Board($('#grid'),chooseMove,message,selection,(from,to) => coach.explain(from,to))
const coach = createCoach(game,board)
const study = createStudy(sound,canStudy,endStudy)
const log = new MoveLog(updateBoard)
const odds = createOdds(step => log.seek(step))
const input = $('#expression')
let pending = null
let deferredInvite
let reversed = false
const wide = matchMedia('(min-width: 940px)')
let schedule = false
let encoded = option('codes')
let compact = option('compact')
let cooldown = 0
let retry
let online

function sync(connected) {
  if (online === connected) return
  online = connected
  $('#sync').classList.toggle('off',!connected)
  $('#sync').innerHTML = connected ? icon('cloud')+'已同步' : icon('offline')+'重新连接中'
  if (game.state && !covered() && !study.active) status(game.state)
}

function expired() {
  sessionStorage.removeItem('room')
  clearEntry()
  game.state = null
  sync(false)
  message('原房间已失效，正在重新连接',true)
  if (dialog.open) dialog.close()
  setTimeout(boot,500)
}

async function send(action,fields) {
  try {
    return await game.send(action, fields)
  } catch (e) {
    message(e.message,true)
    return false
  }
}

function update(s,prev) {
  const fresh = !prev || s.room !== prev.room
  if (fresh || s.side !== prev.side) {
    reversed = s.side === 'black'
    clearEffects()
  }
  syncCooldown(s.tomatoWaitMs)
  if (s.mode === 'ai') localStorage.setItem('level',s.level)
  if (fresh || s.version !== prev.version) clearEntry()
  if (study.active && s.mode === 'ai') return
  if (study.active) study.close()
  // Continue receiving snapshots behind the task sheet, without touching
  // the board, opening dialogs or replaying missed effects on return.
  if (covered()) return
  if (!dialog.open && !log.reviewing) sound.play(cueForMove(s,prev))
  if (fresh || s.version !== prev.version) {
    if (prev?.request && s.event === 'decline' && prev.request.by === s.side) message('请求已取消或被婉拒')
    if (prev?.request && s.event === 'accept' && !s.result) {
      message(prev.request.kind === 'undo' ? '已撤回' : encoded ? '已交换分组' : '新一局已开始，双方已换边')
    }
    if (!fresh && !prev.ready && s.ready) {
      if (dialog.open && dialog.dataset.kind === 'share') dialog.close()
      message('对方已加入')
    }
    if (s.event === 'reset' || s.event === 'rewind' || s.event === 'undo' || (s.event === 'accept' && !s.history.length)) clearEffects()
    render(s)
  } else if (s.away !== prev.away || s.opponentAway !== prev.opponentAway) {
    // A presence update must not clear selection or interrupt a drag.
    status(s)
  }
  if (!fresh && !dialog.open && !log.reviewing && s.sequence > prev.sequence) {
    for (const t of s.tomatoes || []) {
      if (t.id > prev.sequence) throwTomato(t,!encoded && option('effects'))
    }
  }
}

function render(s) {
  const pair = s.mode === 'lan'
  const view = log.update(s,encoded,!!pending)
  const locked = log.reviewing || !!pending
  body.classList.toggle('coded',encoded)
  odds.update(s,log.index,log.reviewing,encoded || compact,!!pending)
  group('[data-quiet]',el => {
    el.dataset.normal ||= el.textContent
    el.textContent = encoded ? el.dataset.quiet : el.dataset.normal
  })
  group('[data-quiet-title]',el => {
    el.dataset.normalTitle ||= el.title
    el.title = encoded ? el.dataset.quietTitle : el.dataset.normalTitle
  })
  $('#learn').hidden = pair || encoded || compact
  $('#learn').disabled = !!pending
  coach.update(s,log.reviewing || encoded || compact,pending)
  board.update(view,reversed,encoded,pending)
  press($('#codes'),encoded)
  press($('#flip'),reversed !== (s.side === 'black'))
  const undo = $('#undo')
  const practice = !pair && !encoded && !compact
  const replay = practice && log.reviewing
  undo.disabled = (locked && !replay) || !s.undo || Boolean(s.request)
  undo.toggleAttribute('data-infinite',practice && !replay)
  undo.toggleAttribute('data-rewind',replay)
  $('#undo span').textContent = replay ? '从这里重下' : '撤回'
  undo.title = replay ? '回到这附近轮到你走的局面，换一种走法（Ctrl + Z）'
    : practice ? '无限撤回，回到自己上次走棋前（Ctrl + Z）' : '撤回（Ctrl + Z）'
  $('#reset').disabled = locked || Boolean(s.request) || !s.ready || s.closed
  const tomato = $('#tomato')
  updateTomatoButton()
  const hint = encoded ? '标记' : '丢番茄'
  if (tomato.getAttribute('aria-label') !== hint) {
    tomato.setAttribute('aria-label',hint)
    tomato.title = hint+'（T）'
    tomato.innerHTML = icon(encoded ? 'flag' : 'tomato')+'<span>'+hint+'</span>'
  }
  $('#invite').disabled = locked && (!pair || s.closed)
  const inviteLabel = pair && !s.closed ? '房间信息' : encoded ? '邀请协作' : '邀请对弈'
  $('#invite').innerHTML = icon(pair && !s.closed ? 'people' : 'invite')+'<span>'+inviteLabel+'</span>'
  $('#invite').setAttribute('aria-label',inviteLabel)
  group('[data-mode]',el => press(el, el.dataset.mode === s.mode))
  group('[data-level]',el => {
    const active = el.dataset.level === s.level
    press(el,active)
    el.title = encoded || pair ? '' : levelNotes[el.dataset.level]+(s.botDepth && active ? '。上次实际搜到 '+s.botDepth+' 手。' : '')
  })
  group('[data-side]',el => press(el, el.dataset.side === s.side))
  group('[data-mode],[data-level],[data-side],#leave',el => { el.disabled = locked })
  $('#solo').hidden = pair
  $('#pair').hidden = !pair
  if (pair) {
    $('#room-id').innerHTML = s.room+icon('link')
    $('#room-id').disabled = s.closed
    const seat = encoded ? (s.side === 'red' ? '一组' : '二组') : '我方'+sideName(s.side)
    $('#seat').innerHTML = '<i class="dot '+s.side+'"></i>'+seat
    $('#draw').disabled = $('#resign').disabled = locked || !s.ready || Boolean(s.request || s.result)
  }
  status(s)
  notice(s)
  body.classList.remove('loading')
}

function status(s) {
  const away = $('#away')
  away.hidden = s.mode !== 'lan' || !s.ready || s.closed || Boolean(s.result)
  press(away, s.away)
  $('#away span').textContent = s.away ? '我回来了' : '离开一下'
  away.title = s.away ? '通知对方你已回来' : '通知对方稍等一下'
  let text = encoded ? '可编辑' : '轮到你了'
  let style = ''
  if (!online) {
    text = '正在重连'
    style = 'warn'
  } else if (s.request) {
    text = s.side === s.request.by ? '等待确认' : '待确认'
    style = 'warn'
  } else if (s.result) {
    text = encoded ? '已结束' : outcome(s)
  } else if (!s.ready) {
    text = '等待加入'
    style = 'wait'
  } else if (s.check) {
    text = encoded ? (s.turn === s.side ? '请处理' : '等待处理') : (s.turn === s.side ? '请应将' : '将军')
    style = 'warn'
  } else if (s.turn !== s.side) {
    text = s.mode === 'ai' ? '计算中…' : '等待对方'
    style = 'wait'
  }
  const round = s.result ? Math.ceil(s.history.length/2) : Math.floor(s.history.length/2)+1
  let detail = !s.ready ? '' : encoded ? s.history.length+' 条记录' : '第 '+Math.max(1,round)+' 回合'
  if (online && log.reviewing) {
    detail = text
    text = s.mode === 'ai' && !encoded && !compact && s.undo ? '回看中' : '只读回看'
    style = 'wait'
  } else if (online && pending) {
    text = '待确认'
    style = 'warn'
  }
  if (online && (s.away || s.opponentAway)) {
    detail = text
    text = s.opponentAway ? (s.away ? '双方暂离' : '对方暂离，请稍候') : '已通知对方'
    style = 'away'
  }
  $('.turn').className = 'turn '+style
  $('#turn').textContent = text
  $('#round').textContent = detail
  const depth = $('#bot-depth')
  depth.hidden = !s.botDepth || s.mode !== 'ai' || encoded || compact || !online || pending != null || log.reviewing || !!s.result
  depth.textContent = depth.hidden ? '' : '电脑看了 '+s.botDepth+' 手'
  depth.title = depth.hidden ? '' : '上次落子完成的主搜索深度。双方各走一次算 2 手，不含额外的吃子和应将。'
}

const outcome = s => !s.winner ? '和棋' : s.winner === s.side ? '你赢了' : '对方获胜'

function notice(s) {
  const area = $('#notice')
  const actions = []
  const add = (name,fn,primary=false) => {
    const el = document.createElement('button')
    el.className = 'btn '+(primary ? 'primary' : 'outline')
    el.textContent = name
    el.onclick = fn
    actions.push(el)
  }
  let text
  if (log.reviewing) {
    if (s.request) {
      text = '有待确认的请求'
      add('回到最新',() => log.seek(s.history.length),true)
    }
  } else if (s.request) {
    const {kind,count,by} = s.request
    const what = {undo:'撤回 '+count+' 步',reset:encoded ? '交换分组' : '换边重开',draw:encoded ? '协商结束' : '和棋'}[kind]
    if (by === s.side) {
      text = '已申请'+what+'，等待对方确认'
      add('取消请求',() => send('decline'))
    } else {
      text = '对方申请'+what
      add('拒绝',() => send('decline'))
      add('同意',() => send('accept'),true)
    }
  } else if (s.result) {
    const result = {mate:'将死', stalemate:'困毙', repeat:'局面重复三次', perpetual:'单方长将判负',
      quiet:'连续 60 回合未吃子', agreed:'双方同意和棋', resigned:'认输', left:'对方已离开'}
    text = result[s.result]
    if (s.result === 'resigned') text = (s.side === s.winner ? '对方' : '我方')+'认输'
    if (s.winner) text = outcome(s)+' · '+text
    if (encoded) text = s.closed ? '对方已离开' : '本次已结束'
    if (!s.closed) add(encoded ? '重新开始' : s.mode === 'lan' ? '换边再来' : '再来一局',() => reset(),true)
    else {
      add(encoded ? '返回单人' : '返回人机',() => solo())
      add('新建房间',() => openLAN(),true)
    }
  } else if (!s.ready) {
    text = '等待对方加入 · 房间 '+s.room
    add('查看邀请',() => share(s),true)
  }
  area.hidden = !text
  area.replaceChildren()
  if (text) {
    const label = document.createElement('span')
    label.textContent = text
    area.append(label,...actions)
  }
}

function updateBoard() {
  clearEffects()
  if (game.state && !covered() && !study.active) render(game.state)
}

function canStudy() {
  return !covered() && !dialog.open && !encoded && !compact && !pending && game.state?.mode === 'ai'
}

function endStudy(practice) {
  if (practice && game.state?.mode === 'ai') {
    const begin = () => {
      coach.enable()
      if (game.state.result) reset()
      else if (log.reviewing) log.seek(game.state.history.length)
      else updateBoard()
    }
    if (game.state.result) confirmAction('带提示练一局','上一局已结束。重新开一局，并打开实战提示？','开始练习',begin)
    else return begin()
  }
  updateBoard()
}

function setCompact(value) {
  compact = value
  body.classList.toggle('compact',compact)
  press($('#compact'),compact)
  $('#compact').innerHTML = compact ? icon('large')+'展开' : icon('small')+'紧凑'
  $('#compact').title = compact ? '展开视图（M）' : '紧凑视图（M）'
  updateBoard()
}

function clearEntry() {
  input.value = ''
  input.removeAttribute('aria-invalid')
  pending = null
}

function selection(selected, count) {
  coach.select(selected)
  const s = board.state
  const last = s.history.at(-1)
  const at = pending?.from ?? (selected >= 0 ? selected : last?.to)
  $('#address-box').textContent = at === undefined ? 'A1:I10' : coordinate(at)
  $('#pending').hidden = !pending
  if (pending) {
    const text = encoded ? '' : notation(s.board,pending)+' · '
    $('#pending-label').textContent = text+coordinates(pending)
  }
  input.disabled = !!pending || !!s.review || !s.legal.length
  $('#entry button').disabled = input.disabled || !input.value.trim()
  const example = encoded ? '输入坐标，如 H8 E8' : '输入 H8 E8 或 炮二平五'
  let hint = selected >= 0 ? '输入终点坐标' : example
  input.title = hint+'（/）'
  if (document.activeElement !== input) {
    if (selected >= 0) hint = label(s.board[selected],encoded)+' · '+count+' 个可选位置'
    else if (last) hint = log.describe(s.history.length-1)
    else if (input.disabled) hint = '等待更新'
    else hint = '输入起止坐标，如 H8 E8'
  }
  input.placeholder = hint
}

function chooseMove(move) {
  if (!game.state || pending || log.reviewing || covered() || study.active) return
  if (game.busy || !online) return message('正在同步，请稍后再试')
  clearEntry()
  if (option('confirmMove') || coach.needsConfirmation(move)) {
    pending = move
    updateBoard()
    $('#send-move').focus({preventScroll:true})
  } else send('move',{move})
}

$('#cancel-move').onclick = () => { clearEntry(); updateBoard() }
$('#send-move').onclick = () => {
  if (!pending || game.busy || !online || covered()) return
  const move = pending
  clearEntry()
  updateBoard()
  send('move',{move})
}
input.oninput = () => {
  input.removeAttribute('aria-invalid')
  $('#entry button').disabled = !input.value.trim()
}
input.onfocus = () => { input.placeholder = input.title.replace('（/）','') }
input.onblur = () => {
  if (board.state) selection(board.selected,board.state.legal.filter(m => m.from === board.selected).length)
}
$('#entry').onsubmit = e => {
  e.preventDefault()
  if (input.disabled || !game.state || !input.value.trim()) return
  const move = parseMove(game.state,input.value,board.selected)
  if (!move) {
    input.setAttribute('aria-invalid','true')
    input.select()
    return message('当前走法无效，请检查起点和终点',true)
  }
  input.blur()
  chooseMove(move)
}

function applyLayout() {
  const enabled = option('schedule')
  schedule = wide.matches && enabled
  if (schedule && !$('.task-columns')) addTaskColumns($('#grid'))
  body.classList.toggle('schedule',schedule)
  press($('#schedule'),schedule)
  // Preserve the discreet alphabet on narrow windows and after zooming in.
  encoded = enabled || option('codes')
  clearEntry()
  setCompact(!schedule && option('compact'))
}

function reset(side) {
  const s = game.state
  if (!s) return
  if (s.mode === 'lan') {
    send('reset')
    return
  }
  const next = side || s.side
  const start = () => send('reset',{side:next})
  const played = s.history.length > (s.side === 'red' ? 0 : 1)
  if (played && !s.result) {
    const explanation = next !== s.side ? '切换为'+sideName(next)+'将重新开始，当前记录会清空。' : '当前进度和操作记录将清空。'
    confirmAction('重新开始',explanation,'重新开始',start)
  } else start()
}

function solo() {
  const s = game.state
  if (s?.mode === 'ai') return
  const start = () => send('create',{mode:'ai',level:storedLevel(),side:'red'})
  if (s?.ready && !s.result) confirmAction('退出房间',encoded ? '退出将结束本次协作并返回单人模式。' : '退出将结束当前对局并返回人机模式。','退出房间',start,true)
  else start()
}

async function enterRoom(action,options) {
  if (!await send(action,options)) return
  if (dialog.open) dialog.close()
  if (!game.state.ready) share(game.state)
}

function openLAN() {
  const s = game.state
  if (s?.mode === 'lan' && !s.closed) share(s)
  else invite(s,enterRoom)
}

function promptInvite(code,error) {
  if (study.active) study.close()
  if (covered()) deferredInvite = {code,error}
  else invite(game.state,enterRoom,code,error)
}

function updateTomatoButton() {
  const button = $('#tomato')
  button.classList.toggle('cooling',!!cooldown)
  button.disabled = !!cooldown || log.reviewing || !!pending || !game.state?.ready || game.state.closed
}

function syncCooldown(ms) {
  if (!cooldown && !ms) return
  clearTimeout(cooldown)
  cooldown = ms ? setTimeout(() => syncCooldown(0),ms) : 0
  if (!covered()) updateTomatoButton()
}

async function toss() {
  if (!game.state || game.busy || cooldown) return
  $('#tomato').disabled = true
  if (!await send('tomato')) updateTomatoButton()
}

initPrivacy(() => {
  sound.stop()
  study.stopDrag()
  coach.hide()
  board.stopDrag()
  board.selected = -1
  clearEffects()
  clearEntry()
},() => {
  updateBoard()
  if (deferredInvite) {
    promptInvite(deferredInvite.code,deferredInvite.error)
    deferredInvite = null
  }
},sound)
initUpdates()
$('#help').onclick = help
$('#learn').onclick = () => {
  board.stopDrag()
  clearEffects()
  study.open()
}
$('#flip').onclick = () => { reversed = !reversed; updateBoard() }
$('#schedule').onclick = () => {
  if (!wide.matches) return
  if (study.active) study.close()
  save('schedule',!schedule)
  applyLayout()
}
wide.addEventListener('change',() => {
  if (schedule || option('schedule')) applyLayout()
})
$('#codes').onclick = () => {
  save('codes',!encoded)
  save('schedule',false)
  applyLayout()
}
$('#compact').onclick = () => {
  if (schedule) {
    save('schedule',false)
    save('codes',true)
    save('compact',true)
    applyLayout()
  } else {
    save('compact',!compact)
    setCompact(!compact)
  }
}
$('#tomato').onclick = toss
$('#away').onclick = async () => {
  if (!game.state) return
  if (game.busy) return message('正在同步，请稍后再试')
  $('#away').disabled = true
  await send(game.state.away ? 'back' : 'away')
  $('#away').disabled = false
}
$('#reset').onclick = () => reset()
$('#undo').onclick = () => {
  const s = game.state
  if (!s || game.busy || pending || covered() || study.active) return
  if (!log.reviewing) {
    const waiting = s.mode === 'ai' && s.turn !== s.side && !s.result
    return send('undo',waiting ? {ply:s.history.length-1} : {})
  }
  if (s.mode !== 'ai' || !s.undo || encoded || compact) return
  const ply = practicePly(s.side,log.index)
  const where = !ply ? '开局' : '第 '+ply+' 手结束后'
  const why = log.index > ply ? '这手是你走的，将退到你走这一步之前。'
    : log.index < ply ? '你执黑，保留电脑的第一手。' : ''
  confirmAction('从这里重下',why+'回到'+where+'，撤掉后面的 '+(s.history.length-ply)+' 手，轮到你走。','确认重下',() => {
    if (s.room !== game.state?.room || s.version !== game.state.version) return message('局面已变化，请重新选一手',true)
    send('rewind',{ply})
  })
}
$('#invite').onclick = $('#room-id').onclick = openLAN
$('#draw').onclick = () => send('draw')
$('#resign').onclick = () => confirmAction(encoded ? '确认结束' : '确认认输',
  encoded ? '本次操作将结束协作，结果记为对方胜出。' : '认输后本局将结束，对方获胜。',
  encoded ? '结束' : '认输',() => send('resign'),true)
$('#leave').onclick = solo
group('[data-mode]',el => el.onclick = el.dataset.mode === 'ai' ? solo : openLAN)
group('[data-level]',el => {
  el.onclick = () => {
    if (game.state?.mode === 'ai' && el.dataset.level !== game.state.level) send('level',{level:el.dataset.level})
  }
})
group('[data-side]',el => {
  el.onclick = () => { if (el.dataset.side !== game.state?.side) reset(el.dataset.side) }
})

window.addEventListener('keydown', e => {
  if (e.repeat || e.isComposing || covered() || dialog.open || e.altKey || !game.state) return
  if (e.target.matches?.('input:not([type="checkbox"],[type="range"]),textarea,select,[contenteditable]')) return
  const key = e.key.toLowerCase()
  if (study.active) {
    if (e.ctrlKey || e.metaKey || !['s','?','q','c','m'].includes(key)) return
    if (key === 'c' || key === 'm') study.close()
  }
  if (key === '/' && !e.ctrlKey && !e.metaKey && !input.disabled) {
    e.preventDefault()
    input.focus()
    input.select()
    return
  }
  const id = (e.ctrlKey || e.metaKey)
    ? (key === 'z' && !e.shiftKey ? 'undo' : '')
    : ({c:'codes',f:'flip',m:'compact',q:'schedule',t:'tomato',s:'audio-toggle',h:'ai-guide','?':'help','[':'prev',']':'next',home:'first',end:'last'})[key]
  if (id === 'ai-guide' && $('#ai-guide').hidden) return
  if (id && !(pending && ['first','prev','next','last'].includes(id))) {
    e.preventDefault()
    $('#'+id).click()
  }
},true)
function onBlur() {
  study.stopDrag()
  board.stopDrag()
  clearEffects()
}
window.addEventListener('blur',onBlur)
document.addEventListener('visibilitychange',() => {
  if (document.hidden) onBlur()
  else if (!online) game.listen()
})
window.addEventListener('online',() => game.state ? send('state') : boot())
window.addEventListener('offline',() => sync(false))
window.addEventListener('hashchange',() => {
  const code = location.hash.match(/^#(\d{6})$/)?.[1]
  if (!code || !game.state) return
  if (code !== game.state.room) promptInvite(code)
  history.replaceState(null,'',location.pathname)
})

async function boot() {
  clearTimeout(retry)
  if (game.busy) return
  const code = location.hash.match(/^#(\d{6})$/)?.[1]
  const previous = sessionStorage.getItem('room')
  let error
  try {
    if (previous) {
      try {
        await game.send('state',{room:previous})
      } catch (e) {
        if (![403,404].includes(e.status)) throw e
        sessionStorage.removeItem('room')
      }
    }
    if (code && !game.state) {
      try { await game.send('join',{room:code}) }
      catch (e) { if (!e.status) throw e; error = e.message }
    }
    if (!game.state) await game.send('create',{mode:'ai',side:'red',level:storedLevel()})
    if (code && game.state.room !== code) promptInvite(code,error)
    if (code) history.replaceState(null,'',location.pathname)
  } catch (e) {
    message(e.message,true)
    retry = setTimeout(boot,3500)
  }
}

applyLayout()
boot()
