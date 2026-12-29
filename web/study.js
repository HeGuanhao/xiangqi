import {Board} from './board.js'
import {$,dialog,show,message} from './dialogs.js'
import {icon} from './icons.js'
import {coordinate,coordinates,label,sideOf} from './notation.js'
import {explainAttempt,ruleFor} from './guidance.js'
import {markBoard} from './markers.js'
import {StudyProgress} from './study-progress.js'

const key = 'xiangqi.lessons.v1'

export function createStudy(sound,canEnter,leave) {
  const root = $('#school')
  const list = $('#lesson-list')
  const hint = $('#lesson-hint')
  const next = $('#lesson-next')
  const retry = $('#lesson-retry')
  const rule = $('#lesson-rule')
  const menu = $('#lesson-menu')
  let lessons, progress, board, lesson, step, index, solved, showing, mistake
  let loading = false, revision = 0, storageOK = true

  async function open() {
    if (loading || !root.hidden || !canEnter()) return
    if (!lessons) {
      loading = true
      $('#learn').disabled = true
      const controller = new AbortController()
      const timeout = setTimeout(() => controller.abort(),8000)
      try {
        const r = await fetch('/lessons',{signal:controller.signal})
        if (!r.ok) throw new Error()
        const data = await r.json()
        if (!data?.[0]?.steps?.length) throw new Error()
        let saved
        try { saved = localStorage.getItem(key) } catch { storageOK = false }
        progress = new StudyProgress(data,saved)
        lessons = data
        board = new Board($('#lesson-grid'),attempt,message,selected,invalid)
        makeList(list)
      } catch {
        message('课程没有加载成功，请稍后再点「学象棋」。',true)
        return
      } finally {
        clearTimeout(timeout)
        loading = false
        $('#learn').disabled = false
      }
      if (!canEnter()) return
    }
    document.body.classList.add('learning')
    root.hidden = false
    $('#leave-study').hidden = false
    sound.stop()
    $('#toast').hidden = true
    start(progress.id,progress.step)
  }

  function close(practice=false) {
    if (root.hidden) return
    board.stopDrag()
    sound.stop()
    root.hidden = true
    document.body.classList.remove('learning')
    $('#leave-study').hidden = true
    leave(practice)
    window.scrollTo(0,0)
    if (!dialog.open) $('#learn').focus({preventScroll:true})
  }

  function save() {
    if (storageOK) {
      try { localStorage.setItem(key,progress.serialize()) }
      catch { storageOK = false }
    }
    if (!storageOK) $('#lesson-count').title = '当前窗口无法保存，关掉页面会失去进度。'
    $('#lesson-count').textContent = '已完成 '+progress.done.size+' / '+lessons.length
    $('#lesson-progress').max = lessons.length
    $('#lesson-progress').value = progress.done.size
    paintList(list)
  }

  function makeList(node) {
    let chapter
    for (const [i,l] of lessons.entries()) {
      if (l.chapter !== chapter) {
        chapter = l.chapter
        const title = document.createElement('h3')
        title.textContent = chapter
        node.append(title)
      }
      const item = document.createElement('button')
      item.dataset.lesson = l.id
      item.innerHTML = '<span class="lesson-number">'+String(i+1).padStart(2,'0')+'</span><span></span><small></small>'
      item.children[1].textContent = l.title
      item.onclick = () => {
        if (dialog.open) dialog.close()
        start(l.id)
      }
      node.append(item)
    }
  }

  function paintList(node) {
    for (const item of node.querySelectorAll('[data-lesson]')) {
      const id = item.dataset.lesson
      const done = progress.done.has(id)
      const flagged = progress.review.has(id)
      if (id === lesson.id) item.setAttribute('aria-current','step')
      else item.removeAttribute('aria-current')
      item.classList.toggle('learned',done)
      item.lastElementChild.innerHTML = flagged ? '再练' : done ? icon('check') : id === lesson.id ? icon('next') : ''
      item.setAttribute('aria-label',item.children[1].textContent+(done?'，已完成':'')+(flagged?'，建议再练':''))
    }
  }

  function revealCurrent(node) {
    const item = node.querySelector('[aria-current]')
    if (!item || !node.clientHeight) return
    const y = item.getBoundingClientRect().top-node.getBoundingClientRect().top
    if (y < 0 || y+item.offsetHeight > node.clientHeight) node.scrollTop += y-node.clientHeight*.36
  }

  function contents() {
    if (!show('course','入门课程 · '+$('#lesson-count').textContent,'book',
      '<nav class="lesson-list" aria-label="选择课程"></nav><button class="btn primary" id="practice-now">边下边学，回到人机局</button>')) return
    const nav = $('#dialog nav')
    makeList(nav)
    paintList(nav)
    revealCurrent(nav)
    $('#practice-now').onclick = () => { dialog.close(); close(true) }
  }

  function start(id,at=0) {
    lesson = lessons.find(l => l.id === id)
    index = at
    step = lesson.steps[index]
    solved = false
    showing = 0
    mistake = null
    progress.start(id,index)
    $('#lesson-at').textContent = '第 '+(lessons.indexOf(lesson)+1)+' 课'
    $('#lesson-title').textContent = lesson.title
    $('#lesson-goal').textContent = step.goal
    $('#lesson-step').textContent = lesson.steps.length > 1 ? '第 '+(index+1)+' / '+lesson.steps.length+' 步' : ''
    hint.hidden = false
    hint.querySelector('span').textContent = '看提示'
    next.hidden = true
    board.root.dataset.zone = lesson.zone || ''
    board.update({
      room:id,version:++revision,mode:'study',side:'red',turn:'red',ready:true,check:step.check,
      board:step.board,history:step.reply ? [step.reply] : [],legal:step.legal,
    },false,false,null)
    board.cursor = step.answers[0].from
    board.render()
    explain(step.rule)
    save()
    revealCurrent(list)
    $('#lesson-title').focus({preventScroll:true})
    window.scrollTo(0,0)
  }

  function explain(text,tone='') {
    const area = $('#lesson-message')
    area.textContent = text
    area.parentElement.dataset.tone = tone
    rule.hidden = !tone || solved
  }

  function markers() {
    const answer = step.answers[0]
    const showSource = showing > 0 || (lessons.indexOf(lesson)<3 && board.selected<0)
    markBoard(board,{
      from:showSource ? answer.from : -1,
      to:showing === 2 ? answer.to : -1,
      block:mistake?.mark,
    })
  }

  function selected(at) {
    if (solved) return
    mistake = null
    markers()
    if (showing) return
    if (at < 0) return explain(step.rule)
    if (lesson.id === 'first') return explain('选对了！再点红兵正上方的绿色圆点，就走完了这一步。','tip')
    const piece = step.board[at]
    if (lesson.id === 'mate' && piece === 'R' && at !== step.answers[0].from) {
      explain('左车已经守住了第 2 行。让它留下来封住退路，再看右边那辆车。','tip')
    } else if (at !== step.answers[0].from) explain('你选中了红'+label(piece)+'。'+ruleFor(piece,at)+'再看看这一步的目标。','tip')
    else explain(step.rule)
  }

  function incorrect(info) {
    mistake = info
    progress.mark(lesson.id)
    save()
    markers()
    explain(info.text,'retry')
  }

  function invalid(from,to) {
    const info = explainAttempt(board.state,from,to)
    if (!info) return false
    if (from < 0 && (step.board[to] === '.' || sideOf(step.board[to]) === 'black')) {
      explain(info.text,'tip')
    } else incorrect(info)
    return true
  }

  function attempt(move) {
    if (solved) return
    const answer = step.answers.find(a => a.from === move.from && a.to === move.to)
    if (!answer) {
      board.selected = move.from
      board.render()
      let text = '这步符合走棋规则。要完成这道练习，还得换个走法。'
      if (lesson.id === 'mate') text = '这一手还不能将死。让左车守住第 2 行，再用右车沿第 1 行将军。'
      else if (move.from !== step.answers[0].from) {
        const source = step.answers[0].from
        text = '这步可以走。这次请试试 '+coordinate(source)+' 的红'+label(step.board[source])+'。'
      } else if (lesson.id === 'check') text = '这一格还不能攻击黑将。让车和黑将在同一行或同一列。'
      else if (step.answers[0].taken && step.board[move.to] === '.') text = '走空格也合法。这次要吃子，点带绿色虚线框的黑子试试。'
      incorrect({text})
      return
    }

    solved = true
    const position = [...step.board]
    position[answer.from] = '.'
    position[answer.to] = answer.piece
    board.update({...board.state,version:++revision,turn:'black',check:!!answer.check,board:position.join(''),
      result:'solved',legal:[],history:[answer]},false,false,null)
    markBoard(board)
    progress.finish(lesson.id,index)
    save()
    sound.play(step.mate ? 'mate' : answer.check ? 'check' : answer.taken ? 'capture' : 'move')
    const more = index+1 < lesson.steps.length
    const done = progress.done.size === lessons.length
    $('#lesson-goal').textContent = (more ? '走对了' : done ? '全部课程已完成' : '本课完成')+' · '+coordinates(answer)
    explain(step.why,'success')
    hint.hidden = true
    next.hidden = false
    next.querySelector('span').textContent = more ? '看黑方回应' : done ? '边下边学' :
      lessons.at(-1) === lesson ? '继续未学课程' : '下一课'
    next.focus({preventScroll:true})
  }

  function showHint() {
    if (solved) return
    showing = showing === 2 ? 0 : showing+1
    const answer = step.answers[0]
    board.selected = -1
    board.render()
    hint.querySelector('span').textContent = ['看提示','看走法','收起走法'][showing]
    if (showing === 1) explain(step.hint,'tip')
    if (showing === 2) {
      progress.mark(lesson.id)
      save()
      const target = answer.taken ? '的黑'+label(answer.taken) : '的空格'
      explain('点 '+coordinate(answer.from)+' 的红'+label(answer.piece)+'，再点 '+coordinate(answer.to)+' '+target+'。请自己走一遍。','tip')
    }
  }

  function advance() {
    if (!solved) return
    if (index+1 < lesson.steps.length) {
      start(lesson.id,index+1)
      sound.play('move')
    } else if (progress.done.size === lessons.length) close(true)
    else start(progress.next(lesson.id).id)
  }

  hint.onclick = showHint
  rule.onclick = () => {
    showing = 0
    mistake = null
    hint.querySelector('span').textContent = '看提示'
    explain(step.rule)
    markers()
  }
  next.onclick = advance
  retry.onclick = () => start(lesson.id)
  menu.onclick = contents
  $('#study-play').onclick = () => close(true)
  $('#leave-study').onclick = () => close()
  new ResizeObserver(() => revealCurrent(list)).observe(list)

  return {open,close,get active() { return !root.hidden },stopDrag:() => board?.stopDrag()}
}
