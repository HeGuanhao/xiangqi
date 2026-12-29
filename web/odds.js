import {$,show} from './dialogs.js'
import {percentages,trend,auditSample} from './chances.js'
import {fittedGames,heldOutGames} from './odds-audit.js'

const number = n => n.toLocaleString('en-US')

function sampleText(values,at) {
  const sample = auditSample(values,at)
  if (!at) {
    const actual = sample.results.map(n => (100*n/sample.count).toFixed(1)+'%')
    return `另留 ${number(sample.count)} 局核对开局估计。实际红胜 <b>${actual[0]}</b>、和棋 <b>${actual[1]}</b>、黑胜 <b>${actual[2]}</b>。`
  }
  const {side,low,high,count,wins} = sample
  const name = side===0 ? '红' : '黑'
  return `第 ${at} 手，${name}胜估计在 ${low}% 至 ${high}% 档。留出的 ${number(heldOutGames)} 局中，红黑双方共有 ${number(count)} 次预测落在此档，对应一方赢了 ${number(wins)} 次，<b>实际胜率 ${(100*wins/count).toFixed(1)}%</b>。`
}

function explain(values,at,split) {
  const meaning = split
    ? '红线、绿虚线和深色线分别表示红胜、和棋和黑胜，纵轴都是 0–100%。点图例可以突出这条线，再点一次恢复。最大变化按红方预期得分的单手变化计算，和棋折算半分。'
    : '曲线按红胜 1 分、和棋 0.5 分、黑胜 0 分计算红方预期得分。虚线表示均势。点曲线回看走势，最大变化只标出波动最大的一手。'
  show('odds','胜率是怎么算的？','trend',`
    <div class="odds-explain">
      <p>根据 ${number(fittedGames)} 局大师棋谱估计红胜、和棋和黑胜。开局用历史比例，落子后再看子力、攻守和短期交换。</p>
      <p class="odds-sample">${sampleText(values,at)}</p>
      <p><strong>前 20 手参考性较低。</strong> 快棋中容易高估和棋。双方棋力、用时和人机难度均未计入，短搜索也会看漏杀法。</p>
      <p>${meaning}</p>
      <p class="odds-source">数据来自 Yu-Han Tseng 的 CCPD（CC BY 4.0）。在房主设备上计算，不向外部服务上传对局。</p>
    </div>
    <div class="dialog-actions"><button class="btn primary" data-close>知道了</button></div>`)
}

export function createOdds(seek) {
  const panel = $('#odds')
  const body = $('#odds-body')
  const toggle = $('#odds-toggle')
  const info = $('#odds-info')
  const range = $('#odds-seek')
  const jump = $('#odds-jump')
  const keys = [...panel.querySelectorAll('.odds-key')]
  const labels = keys.map(el => el.querySelector('b'))
  const lines = keys.map(key => $('#outcome-lines [data-series="'+key.dataset.series+'"]'))
  const dots = keys.map(key => $('.odds-marker[data-series="'+key.dataset.series+'"]'))
  const names = ['红胜','和棋','黑胜']
  const bands = $('#odds-bar').children
  const track = $('.odds-track')
  let chart, previous, at, target, room, split, prefix, preview, highlight = -1

  function expand(on) {
    body.hidden = !on
    toggle.setAttribute('aria-expanded',String(on))
    toggle.title = on ? '收起胜率' : '展开胜率'
  }
  expand(localStorage.getItem('hideOdds') !== '1')
  toggle.onclick = () => {
    expand(body.hidden)
    localStorage.setItem('hideOdds',body.hidden?'1':'0')
  }
  info.onclick = () => explain(previous[at],at,split)
  range.oninput = () => seek(range.valueAsNumber)
  jump.onclick = () => seek(target)

  function emphasize(index) {
    highlight = index
    const active = split && !!chart
    keys.forEach((key,i) => {
      const selected = i === index
      key.disabled = !active
      if (active) key.setAttribute('aria-pressed',String(selected))
      else key.removeAttribute('aria-pressed')
      key.title = active ? selected ? '恢复全部走势' : '突出'+names[i]+'走势' : ''
      for (const el of [lines[i],dots[i]]) el.classList.toggle('muted',index >= 0 && !selected)
    })
    // Draw the selected series on top, even for exactly equal probabilities.
    if (index >= 0) $('#outcome-lines').append(lines[index])
  }
  keys.forEach((key,i) => { key.onclick = () => emphasize(highlight===i ? -1 : i) })

  function display(i) {
    const values = previous[i]
    const text = percentages(values)
    const step = i ? '第 '+i+' 手' : '开局'
    const head = i === at ? prefix : '预览 · '
    $('#odds-at').textContent = !i && !head ? '开局 · 历史比例' : head+step
    $('#odds-at').title = i<=20 ? '前 20 手的预测参考性较低，点问号了解验证结果' : ''
    for (let k=0;k<3;k++) {
      if (labels[k].textContent !== text[k]) labels[k].textContent = text[k]
      bands[k].style.width = values[k]/100+'%'
    }
    if (!chart) return
    const [x,y] = chart.coords[i]
    $('#odds-cursor').setAttribute('d','M'+x+' 0v42')
    if (split) {
      dots.forEach((dot,k) => {
        dot.style.left = x/240*100+'%'
        dot.style.top = (100-values[k]/100)+'%'
      })
    } else {
      $('#odds-dot').style.left = x/240*100+'%'
      $('#odds-dot').style.top = y/42*100+'%'
    }
    if (i === at) range.setAttribute('aria-valuetext',step+'，红胜 '+text[0]+'，和棋 '+text[1]+'，黑胜 '+text[2])
    const score = chart.points[i] / 100
    $('#odds-score b').textContent = score<.005 ? '<0.01' : score>=.995 ? '>0.99' : score.toFixed(2)
  }

  // Hover previews the numbers only. A click, drag or keypress seeks the board.
  range.onpointermove = e => {
    if (!split || !chart || range.disabled || e.buttons || e.pointerType !== 'mouse') return
    const rect = track.getBoundingClientRect()
    const fraction = Math.max(0,Math.min(1,(e.clientX-rect.left)/rect.width))
    const i = Math.round(fraction*(previous.length-1))
    if (preview !== i) display(preview=i)
  }
  range.onpointerleave = range.onpointercancel = range.onpointerdown = () => {
    if (preview != null) display(at)
    preview = null
  }

  function update(s,cursor,reviewing,quiet,locked) {
    const odds = s.chances
    panel.hidden = quiet || !s.ready || !odds?.length
    if (panel.hidden) return
    const end = odds.length-1
    at = Math.min(end,cursor)
    prefix = reviewing ? '回看 · ' : s.result ? '终局前 · ' : at && at<=20 ? '参考较弱 · ' : ''
    preview = null
    if (previous !== odds || room !== s.room) {
      if (room !== s.room || !end) highlight = -1
      room = s.room
      previous = odds
      split = s.mode === 'ai'
      chart = end ? trend(odds,split) : null
      panel.classList.toggle('multi',split && !!end)
      $('#odds-trend').hidden = !end
      range.max = String(end)
      range.setAttribute('aria-label',split ? '按红胜、和棋、黑胜概率回看' : '按红方预期得分走势回看')
      if (chart) {
        if (split) lines.forEach((line,i) => line.setAttribute('d',chart.lines[i]))
        else {
          $('#odds-line').setAttribute('d',chart.line)
          $('#odds-area').setAttribute('d',chart.line+'L240 21H0Z')
        }
      }
      emphasize(highlight)
    }
    range.value = String(at)
    range.disabled = jump.disabled = locked
    display(at)
    if (!chart) return
    jump.hidden = end<2 || Math.abs(chart.change)<.5
    const compare = cursor===chart.jump
    target = compare ? at-1 : chart.jump
    jump.toggleAttribute('data-prev',compare)
    $('#odds-jump span').textContent = compare ? '对比前一手' : '最大变化 · 第 '+chart.jump+' 手'
    jump.title = '第 '+chart.jump+' 手，红方预期得分'+(chart.change>0?'上升 ':'下降 ')+
      (Math.abs(chart.change)/100).toFixed(2)+' 分'
  }
  return {update}
}
