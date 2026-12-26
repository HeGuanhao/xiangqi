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

function explain(values,at) {
  show('odds','胜率是怎么算的？','trend',`
    <div class="odds-explain">
      <p>根据 ${number(fittedGames)} 局大师棋谱估计红胜、和棋和黑胜。开局用历史比例，落子后再看子力、攻守和短期交换。</p>
      <p class="odds-sample">${sampleText(values,at)}</p>
      <p><strong>前 20 手参考性较低。</strong> 快棋中容易高估和棋。双方棋力、用时和人机难度均未计入，短搜索也会看漏杀法。</p>
      <p>曲线按红胜 1 分、和棋 0.5 分、黑胜 0 分计算红方预期得分。虚线表示均势。点曲线回看走势，最大变化只标出波动最大的一手。</p>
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
  const labels = ['red','draw','black'].map(k => $('#odds-'+k))
  const bands = $('#odds-bar').children
  let chart, previous, at, target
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
  info.onclick = () => explain(previous[at],at)
  range.oninput = () => seek(range.valueAsNumber)
  jump.onclick = () => seek(target)

  function update(s,cursor,reviewing,quiet,locked) {
    const odds = s.chances
    panel.hidden = quiet || !s.ready || !odds?.length
    if (panel.hidden) return
    const end = odds.length-1
    at = Math.min(end,cursor)
    const values = odds[at]
    const text = percentages(values)
    const step = at ? '第 '+at+' 手' : '开局'
    const prefix = reviewing ? '回看 · ' : s.result ? '终局前 · ' : at && at<=20 ? '参考较弱 · ' : ''
    $('#odds-at').title = at<=20 ? '前 20 手的预测参考性较低，点问号了解验证结果' : ''
    $('#odds-at').textContent = !at && !prefix ? '开局 · 历史比例' : prefix+step
    for (let i=0;i<3;i++) {
      if (labels[i].textContent !== text[i]) labels[i].textContent = text[i]
      bands[i].style.width = values[i]/100+'%'
    }
    $('#odds-trend').hidden = !end
    if (!end) {
      previous = odds
      chart = null
      range.max = '0'
      range.value = '0'
      return
    }
    if (previous !== odds) {
      previous = odds
      chart = trend(odds)
      $('#odds-line').setAttribute('d',chart.line)
      $('#odds-area').setAttribute('d',chart.line+'L240 21H0Z')
      range.max = String(end)
      jump.hidden = end<2 || Math.abs(chart.change)<.5
    }
    const compare = cursor===chart.jump
    target = compare ? at-1 : chart.jump
    jump.toggleAttribute('data-prev',compare)
    $('#odds-jump span').textContent = compare ? '对比前一手' : '最大变化 · 第 '+chart.jump+' 手'
    jump.title = '第 '+chart.jump+' 手，红方预期得分'+(chart.change>0?'上升 ':'下降 ')+
      (Math.abs(chart.change)/100).toFixed(2)+' 分'
    range.value = String(at)
    range.setAttribute('aria-valuetext',step+'，红胜 '+text[0]+'，和棋 '+text[1]+'，黑胜 '+text[2])
    range.disabled = jump.disabled = locked
    const [x,y] = chart.coords[at]
    $('#odds-cursor').setAttribute('d','M'+x+' 0v42')
    $('#odds-dot').style.left = x/240*100+'%'
    $('#odds-dot').style.top = y/42*100+'%'
    const score = chart.points[at] / 100
    $('#odds-score b').textContent = score<.005 ? '<0.01' : score>=.995 ? '>0.99' : score.toFixed(2)
  }
  return {update}
}
