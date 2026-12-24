import {fillIcons, icon} from './icons.js'
import {Board, coordinate, label} from './board.js'
import {Session} from './session.js'
import {initTasks} from './tasks.js'
import {$, dialog, message, help, confirmAction, invite, share, copy} from './dialogs.js'
import {clearEffects, throwTomato} from './tomato.js'

fillIcons()
initTasks()
const body = document.body
const option = key => localStorage.getItem(key) === '1'
const save = (key,value) => localStorage.setItem(key,value ? '1' : '0')
const group = (selector,fn) => document.querySelectorAll(selector).forEach(fn)
const press = (el,value) => el.setAttribute('aria-pressed',String(value))
const sideName = side => side === 'red' ? '先手' : '后手'
const storedLevel = () => localStorage.getItem('level') || 'medium'
const game = new Session(update, sync, expired)
const board = new Board($('#grid'),move => send('move',{move}),message)
let reversed = false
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
  if (game.state) status(game.state)
}

function expired() {
  sessionStorage.removeItem('room')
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
    cooldown = 0
    clearEffects()
  }
  if (s.mode === 'ai') localStorage.setItem('level',s.level)
  if (fresh || s.version !== prev.version) {
    if (prev?.request && s.event === 'decline' && prev.request.by === s.side) message('请求已取消或被婉拒')
    if (prev?.request && s.event === 'accept' && !s.result) {
      message(prev.request.kind === 'undo' ? '已撤回' : '新一局已开始，双方已换边')
    }
    if (!fresh && !prev.ready && s.ready) {
      if (dialog.open && dialog.dataset.kind === 'share') dialog.close()
      message('对方已加入')
    }
    if (s.event === 'reset' || (s.event === 'accept' && !s.history.length)) clearEffects()
    render(s)
  } else if (s.away !== prev.away || s.opponentAway !== prev.opponentAway) {
    // A presence update must not clear selection or interrupt a drag.
    status(s)
  }
  if (!fresh && !s.result && s.side === prev.side && !dialog.open && s.opponentAway !== prev.opponentAway) {
    message(s.opponentAway ? '对方暂时离开，请稍候' : '对方回来了')
  }
  if (!fresh && s.sequence > prev.sequence) {
    for (const t of s.tomatoes || []) {
      if (t.id > prev.sequence) throwTomato(t)
    }
  }
}

function render(s) {
  const pair = s.mode === 'lan'
  body.classList.toggle('coded',encoded)
  group('[data-quiet]',el => {
    el.dataset.normal ||= el.textContent
    el.textContent = encoded ? el.dataset.quiet : el.dataset.normal
  })
  board.update(s,reversed,encoded)
  press($('#codes'),encoded)
  press($('#flip'),reversed !== (s.side === 'black'))
  $('#undo').disabled = !s.undo || Boolean(s.request)
  $('#reset').disabled = Boolean(s.request) || !s.ready || s.closed
  $('#tomato').disabled = !s.ready || s.closed || Date.now()<cooldown
  $('#invite').innerHTML = pair && !s.closed ? icon('people')+'<span>房间信息</span>' : icon('invite')+'<span>邀请协作</span>'
  $('#invite').setAttribute('aria-label',pair && !s.closed ? '房间信息' : '邀请协作')
  group('[data-mode]',el => press(el, el.dataset.mode === s.mode))
  group('[data-level]',el => press(el, el.dataset.level === s.level))
  group('[data-side]',el => press(el, el.dataset.side === s.side))
  $('#solo').hidden = pair
  $('#pair').hidden = !pair
  if (pair) {
    $('#room-id').innerHTML = s.room+icon('link')
    $('#room-id').disabled = s.closed
    const seat = encoded ? (s.side === 'red' ? '一组' : '二组') : '我方'+sideName(s.side)
    $('#seat').innerHTML = '<i class="dot '+s.side+'"></i>'+seat
    $('#draw').disabled = $('#resign').disabled = !s.ready || Boolean(s.request || s.result)
  }
  status(s)
  historyRows(s.history)
  notice(s)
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
  if (online && (s.away || s.opponentAway)) {
    detail = text
    text = s.opponentAway ? (s.away ? '双方暂离' : '对方暂离，请稍候') : '已通知对方'
    style = 'away'
  }
  $('.turn').className = 'turn '+style
  $('#turn').textContent = text
  $('#round').textContent = detail
}

const outcome = s => !s.winner ? '和棋' : s.winner === s.side ? '你赢了' : '对方获胜'
const coords = m => coordinate(m.from)+'→'+coordinate(m.to)
function historyRows(moves) {
  $('#total').textContent = moves.length
  $('#empty').hidden = Boolean(moves.length)
  $('#copy-log').disabled = !moves.length
  const rows = $('#log-rows')
  function item(m,side) {
    if (!m) return '<div></div>'
    return '<div><b class="'+side+'">'+label(m.piece,encoded)+'</b><span class="coord">'+coords(m)+'</span></div>'
  }
  const html = []
  for (let i=0; i<moves.length; i+=2) {
    html.push('<div class="log-row"><span>'+(1+i/2)+'</span>'+item(moves[i],'red')+item(moves[i+1],'black')+'</div>')
  }
  rows.innerHTML = html.join('')
  rows.scrollTop = rows.scrollHeight
}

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
  if (s.request) {
    const {kind,count,by} = s.request
    const what = {undo:'撤回 '+count+' 步', reset:'换边重开', draw:'和棋'}[kind]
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
    if (!s.closed) add(s.mode === 'lan' ? '换边再来' : '再来一局',() => reset(),true)
    else {
      add('返回人机',() => solo())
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
  if (game.state) render(game.state)
}

function setCompact(value) {
  compact = value
  body.classList.toggle('compact',compact)
  press($('#compact'),compact)
  $('#compact').innerHTML = compact ? icon('large')+'展开' : icon('small')+'紧凑'
  $('#compact').title = compact ? '展开视图（M）' : '紧凑视图（M）'
  save('compact',compact)
  updateBoard()
}

function cover(value) {
  if (dialog.open) dialog.close()
  $('#toast').hidden = true
  board.stopDrag()
  clearEffects()
  body.classList.toggle('covered',value)
  sessionStorage.setItem('covered',value ? '1' : '0')
  window.scrollTo(0,0)
  if (!value) $('#log-rows').scrollTop = $('#log-rows').scrollHeight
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
  if (s?.ready && !s.result) confirmAction('退出房间','退出将结束当前对局并返回人机模式。','退出房间',start,true)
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

function toss() {
  if (!game.state || game.busy || Date.now()<cooldown) return
  cooldown = Date.now()+2500
  const button = $('#tomato')
  button.classList.add('cooling')
  button.disabled = true
  send('tomato')
  setTimeout(() => {
    button.classList.remove('cooling')
    button.disabled = !game.state?.ready || game.state.closed || Date.now()<cooldown
  },2550)
}

group('[data-cover]',el => el.onclick = () => cover(true))
$('#restore').onclick = () => cover(false)
$('#auto').checked = option('auto')
$('#auto').onchange = e => save('auto',e.currentTarget.checked)
$('#help').onclick = help
$('#flip').onclick = () => { reversed = !reversed; updateBoard() }
$('#codes').onclick = () => { encoded = !encoded; save('codes',encoded); updateBoard() }
$('#compact').onclick = () => setCompact(!compact)
$('#tomato').onclick = toss
$('#away').onclick = async () => {
  if (!game.state) return
  if (game.busy) return message('正在同步，请稍后再试')
  $('#away').disabled = true
  await send(game.state.away ? 'back' : 'away')
  $('#away').disabled = false
}
$('#reset').onclick = () => reset()
$('#undo').onclick = () => send('undo')
$('#invite').onclick = $('#room-id').onclick = openLAN
$('#draw').onclick = () => send('draw')
$('#resign').onclick = () => confirmAction('确认认输','认输后本局将结束，对方获胜。','认输',() => send('resign'),true)
$('#leave').onclick = solo
$('#copy-log').onclick = () => {
  const text = game.state.history.map((m,i) =>
    (i+1)+'\t'+(i%2 ? '后手' : '先手')+'\t'+label(m.piece,encoded)+'\t'+coords(m)).join('\n')
  copy(text,'操作记录')
}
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
  if (e.repeat || e.isComposing) return
  if (e.key === 'Escape') {
    e.preventDefault()
    cover(!body.classList.contains('covered'))
    return
  }
  if (body.classList.contains('covered') || dialog.open || e.altKey || !game.state) return
  const key = e.key.toLowerCase()
  const id = (e.ctrlKey || e.metaKey)
    ? (key === 'z' && !e.shiftKey ? 'undo' : '')
    : ({c:'codes',f:'flip',m:'compact',t:'tomato','?':'help'})[key]
  if (id) {
    e.preventDefault()
    $('#'+id).click()
  }
},true)
function onBlur() {
  board.stopDrag()
  clearEffects()
  if ($('#auto').checked) cover(true)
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
  if (code !== game.state.room) invite(game.state,enterRoom,code)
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
    if (code && game.state.room !== code) invite(game.state,enterRoom,code,error)
    if (code) history.replaceState(null,'',location.pathname)
  } catch (e) {
    message(e.message,true)
    retry = setTimeout(boot,3500)
  }
}

setCompact(compact)
if (sessionStorage.getItem('covered') === '1') cover(true)
boot()
