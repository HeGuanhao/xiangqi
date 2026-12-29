import {icon} from './icons.js'

export const $ = selector => document.querySelector(selector)
export const dialog = $('#dialog')
let toastTimer

export function message(text, error = false) {
  if (document.body.classList.contains('covered')) return
  if (dialog.open) {
    const msg = $('#dialog .message')
    msg.classList.toggle('error',error)
    msg.textContent = text
    return
  }
  const node = $('#toast')
  node.classList.toggle('error',error)
  node.textContent = text
  node.hidden = false
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {node.hidden = true},2400)
}

export async function copy(text, what) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    // Plain HTTP on a LAN is not a secure context for the Clipboard API.
    const box = document.createElement('textarea')
    box.className = 'copy-source'
    box.value = text
    const parent = dialog.open ? dialog : document.body
    parent.append(box)
    box.select()
    let copied = false
    try { copied = document.execCommand('copy') } catch {}
    box.remove()
    if (!copied) {
      $('#invite-link')?.select()
      message('复制受限，请手动选中并复制',true)
      return
    }
  }
  message(what+'已复制')
}

export function show(kind, title, glyph, body) {
  if (document.body.classList.contains('covered')) return false
  $('#toast').hidden = true
  dialog.dataset.kind = kind
  dialog.innerHTML = `<div class="dialog-title">`+ icon(glyph) +
    '<h2 id="dialog-title">'+title+'</h2><button class="icon-btn" aria-label="关闭" data-close>'+icon('close')+
    '</button></div>'+body+'<div class="message" role="status"></div>'
  dialog.querySelectorAll('[data-close]').forEach(el => { el.onclick = () => dialog.close() })
  if (!dialog.open) dialog.showModal()
  return true
}

dialog.addEventListener('click', e => {
  if (e.target !== dialog) return
  const r = dialog.getBoundingClientRect()
  if (e.clientX<r.left || e.clientY<r.top || e.clientX>r.right || e.clientY>r.bottom) dialog.close()
})

export function confirmAction(title, text, label, fn, danger = false) {
  if (!show('confirm',title, danger ? 'exit' : 'reset',
    '<p>'+text+'</p><div class="dialog-actions"><button class="btn outline" data-close>取消</button>'+
    '<button class="btn '+(danger ? 'danger' : 'primary')+'" id="confirm">'+label+'</button></div>')) return
  $('#confirm').onclick = () => {
    dialog.close()
    fn()
  }
}

export function help() {
  const items = [
    ['隐藏 / 恢复','Esc'],['丢番茄','T'],['代号显示','C'],['紧凑视图','M'],
    ['翻转视角','F'],['撤回','Ctrl','Z'],['选格','↑','↓','←','→'],['选中 / 移动','Enter'],
    ['输入走法','/'],['前后回看','[',']'],['回到开局','Home'],['回到最新','End'],
    ['静音 / 恢复','S'],['并排视图','Q'],['人机 AI 指导','H'],
  ]
  const keys = items.map(([name,...codes]) => '<div><dt>'+name+'</dt><dd>'+
    codes.map(k => '<kbd>'+k+'</kbd>').join('')+'</dd></div>').join('')
  show('help','使用帮助','help','<dl class="help-list">'+keys+'</dl>'+`
    <div class="help-text">
      <p>在人机局点「学象棋」练习。点「看提示」找思路，再点「看走法」看箭头。课程记在本机，返回对局可接着下。</p>
      <p>人机局按 H 或点「AI 指导」看建议和理由，再点收起。想每手都检查风险，在课程里选「边下边学」。橙色表示对方下一步能吃到刚走的棋子。</p>
      <p>双方各走一次算 2 手。低、中、高档主搜索上限为 2、4、8 手。电脑会在限时内尽量多算，中高档会额外检查吃子和应将。</p>
      <p>人机局可连续撤回，回看时点「从这里重下」可以换招。真人局撤回必须得到对方同意，不能直接重下。</p>
      <p>按中国象棋规则走棋。先手为红方，后手为深色方。点选己方棋子，再点绿色标记处，也可用鼠标拖动。第 5、6 行之间是河界。</p>
      <p>按 / 在公式栏输入 H8 E8 或「炮二平五」，回车提交。已选中棋子时可以只输终点。视图设置里可以开启二次确认。</p>
      <p>点击对局记录或用公式栏右侧箭头回看，点「坐标」可切换中文棋谱。点「回到最新」继续。</p>
      <p>人机局红线看红胜，绿虚线看和棋，深色线看黑胜，点图例突出一项。真人局保留红方预期得分曲线。可点曲线回看，代号、并排、紧凑和任务清单视图会隐藏胜率。</p>
      <p>代号 K、A、B、N、R、C、P 分别表示将帅、士、象、马、车、炮、兵卒。数字 1 是先手，2 是后手。</p>
      <p>宽屏按 Q 切换并排视图。左侧是示例任务，右侧可用代号操作。再按 Q 恢复之前的布局。</p>
      <p>点击右上角邀请按钮创建局域网房间，发送链接给同一网络的伙伴。刷新当前标签页可以续局。主机退出后本次数据清空。</p>
      <p>按 S 或点顶部的扬声器切换静音。可在视图设置中试听落子、吃子、将军和将死。切窗或隐藏后立即静音。</p>
      <p>双人对局时点「离开一下」通知对方稍候。点「我回来了」或走一步即可恢复。暂离期间不锁定棋盘。</p>
      <p>丢番茄会标记对方刚移动的棋子，开局标记将帅。默认没有动画，可在视图设置中开启。</p>
      <p>按 Esc 或点「任务清单」立即切换。切走窗口时默认也会隐藏，仍会同步。再按 Esc 或点「排期明细」恢复。</p>
    </div>
    <div class="dialog-actions"><button class="btn primary" data-close>知道了</button></div>`)
}

export function invite(state, submit, initial = '', error = '') {
  const quiet = document.body.classList.contains('coded')
  const warning = state?.mode === 'ai' && state?.history.length && !state.result
    ? '<p class="dialog-note"><b>创建或加入后将结束当前'+(quiet ? '单人任务' : '人机对局')+'。</b></p>' : ''
  if (!show('invite',quiet ? '局域网协作' : '局域网对弈','people',`
    <div class="segments">
      <button id="create-tab" aria-pressed="true">创建房间</button>
      <button id="join-tab" aria-pressed="false">加入房间</button>
    </div>
    <div id="create-view">
      <p class="dialog-note">将邀请链接发给同一局域网的伙伴，对方用浏览器打开即可加入。</p>
      <div class="field"><span>`+(quiet ? '分组' : '我方')+`</span>
        <div class="choices">
          <button data-seat="red" aria-pressed="true"><i class="dot red"></i>`+(quiet ? '一组' : '先手')+`</button>
          <button data-seat="black" aria-pressed="false"><i class="dot black"></i>`+(quiet ? '二组' : '后手')+`</button>
        </div>
      </div>
    </div>
    <form id="join-view" hidden>
      <input id="join-code" type="text" aria-label="六位房间号" autocomplete="off" inputmode="numeric" maxlength="6" placeholder="请输入 6 位房间号">
      <p class="dialog-note">房间号只在同一台主机上有效。请先用浏览器打开房主提供的局域网地址，也可以直接使用邀请链接。</p>
    </form>`+warning+`
    <div class="dialog-actions">
      <button class="btn outline" data-close>取消</button>
      <button class="btn primary" id="enter">创建房间</button>
    </div>`)) return
  let joining, side = 'red'
  const code = $('#join-code')
  const button = $('#enter')
  const tab = join => {
    joining = join
    $('#create-tab').setAttribute('aria-pressed',String(!join))
    $('#join-tab').setAttribute('aria-pressed',String(join))
    $('#create-view').hidden = join
    $('#join-view').hidden = !join
    button.textContent = join ? '加入房间' : '创建房间'
    message('')
    if (join) code.focus()
  }
  $('#create-tab').onclick = () => tab(false)
  $('#join-tab').onclick = () => tab(true)
  const seats = dialog.querySelectorAll('[data-seat]')
  seats.forEach(seat => {
    seat.onclick = () => {
      side = seat.dataset.seat
      seats.forEach(el => el.setAttribute('aria-pressed', String(el === seat)))
    }
  })
  code.value = initial
  code.oninput = () => {code.value = code.value.replace(/\D/g,'')}
  tab(Boolean(initial))
  if (error) message(error,true)
  button.onclick = async () => {
    if (joining && !/^\d{6}$/.test(code.value)) {
      message('请输入 6 位数字房间号',true)
      return
    }
    button.disabled = true
    await submit(joining ? 'join' : 'create',joining ? {room:code.value} : {mode:'lan',side})
    button.disabled = false
  }
  $('#join-view').onsubmit = e => { e.preventDefault(); button.click() }
}

export async function share(state) {
  const {room,ready} = state
  if (!show('share',ready ? '房间信息' : document.body.classList.contains('coded') ? '邀请协作' : '邀请对弈','invite',`
    <div class="code-group">
      <span>房间号</span>
      <button id="share-code" title="复制房间号">`+room+icon('copy')+`</button>
      <span>`+(ready ? '双方已加入' : '等待对方加入')+`</span>
    </div>
    <div class="share-fields">
      <label for="invite-link">局域网邀请链接</label>
      <select id="address" aria-label="选择局域网地址" hidden></select>
      <input id="invite-link" readonly aria-label="邀请链接" placeholder="正在读取地址">
    </div>
    <p class="dialog-note" id="share-note">对方在同一局域网打开此链接即可加入。请保持主机程序运行。</p>
    <div class="dialog-actions">
      <button class="btn outline" data-close>关闭</button>
      <button id="copy-link" class="btn primary" disabled>`+icon('link')+`复制链接</button>
    </div>`)) return
  $('#share-code').onclick = () => copy(room,'房间号')
  const link = $('#invite-link'), button = $('#copy-link'), addresses = $('#address')
  link.onclick = () => link.select()
  let choices = []
  const local = ['127.0.0.1','localhost','[::1]'].includes(location.hostname)
  if (local) {
    try {
      const response = await fetch('/addresses',{signal:AbortSignal.timeout(3500)})
      choices = await response.json()
    } catch { /* A local link can still be used to play in two windows. */ }
  }
  if (!link.isConnected) return
  if (!choices.length) {
    choices = [{name:location.hostname,url:location.origin}]
    if (local) {
      $('#share-note').textContent = '未找到局域网地址。当前链接仅限本机另一标签页使用，请检查网络或监听地址。'
    }
  }
  if (choices.length>1) {
    addresses.hidden = false
    $('#share-note').textContent = '选择双方所在网络的地址，再把链接发给对方。请保持主机程序运行。'
  }
  const previous = localStorage.getItem('address')
  for (const {name,url} of choices) {
    const option = new Option(name+' · '+new URL(url).hostname,url)
    addresses.add(option)
    if (url === previous) option.selected = true
  }
  addresses.onchange = () => {
    link.value = addresses.value+'/#'+room
    localStorage.setItem('address',addresses.value)
  }
  addresses.onchange()
  button.disabled = false
  button.onclick = () => copy(link.value,'邀请链接')
}
