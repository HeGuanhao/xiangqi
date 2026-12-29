import {column, coordinate, sideOf, label} from './notation.js'

export class Board {
  constructor(root, move, hint, onSelect, explain) {
    this.root = root
    this.move = move
    this.hint = hint
    this.onSelect = onSelect
    this.explain = explain
    this.selected = -1
    this.cursor = 54
    this.cells = []
    this.rows = []
    this.columns = []
    const row = () => {
      const el = document.createElement('div')
      el.className = 'grid-row'
      el.setAttribute('role', 'row')
      root.append(el)
      return el
    }
    const square = (parent, role, css) => {
      const el = document.createElement('div')
      el.setAttribute('role',role)
      el.className = css
      parent.append(el)
      return el
    }
    const header = row()
    square(header,'presentation','axis origin')
    for (let i=0; i<9; i++) this.columns.push(square(header,'columnheader','axis'))
    for (let y=0; y<10; y++) {
      const line = row()
      this.rows.push(square(line,'rowheader',y === 4 ? 'axis river' : 'axis'))
      for (let x=0; x<9; x++) this.cells.push(square(line,'gridcell','cell'))
    }
    root.addEventListener('click', e => {
      const cell = e.target.closest('.cell')
      if (cell && !this.skipClick) this.click(Number(cell.dataset.square))
    })
    root.addEventListener('keydown', e => this.key(e))
    root.addEventListener('pointerdown', e => this.beginDrag(e))
    root.addEventListener('pointermove', e => this.drag(e))
    root.addEventListener('pointerup', e => this.endDrag(e))
    root.addEventListener('pointercancel', () => this.stopDrag())
    root.addEventListener('lostpointercapture', () => this.stopDrag())
    this.render()
  }

  index(i) { return this.flipped ? 89 - i : i }

  update(state, flipped, encoded, pending) {
    const prev = this.state
    if (!prev || prev.room !== state.room || prev.side !== state.side) {
      this.cursor = state.side === 'red' ? 54 : 35
    }
    if (!prev || state.version !== prev.version || prev.room !== state.room ||
        state.review !== prev.review || flipped !== this.flipped || pending !== this.pendingMove) {
      this.stopDrag()
      this.selected = -1
    }
    this.pendingMove = pending
    this.state = state
    this.flipped = flipped
    this.encoded = encoded
    this.root.classList.toggle('encoded',encoded)
    this.render()
  }

  render() {
    const state = this.state
    const last = state?.history.at(-1)
    const options = new Set((state?.legal || []).filter(m => m.from === this.selected).map(m => m.to))
    const sel = this.selected < 0 ? -1 : this.index(this.selected)
    this.columns.forEach((el,x) => {
      el.textContent = column(this.flipped ? 8-x : x)
      el.classList.toggle('current', sel % 9 === x)
    })
    this.rows.forEach((el,y) => {
      el.textContent = this.flipped ? 10-y : y+1
      el.classList.toggle('current', Math.floor(sel/9) === y)
    })
    this.cells.forEach((el,display) => {
      const i = this.index(display)
      const piece = state?.board[i] || '.'
      const occupied = piece !== '.'
      const side = sideOf(piece)
      const classes = ['cell']
      if (display >= 36 && display < 45) classes.push('river')
      if (!this.pendingMove && side === state?.side && state?.legal.length) classes.push('own')
      if (last?.from === i) classes.push('last-from')
      if (last?.to === i) classes.push('last-to')
      if (i === this.selected) classes.push('selected')
      if (i === this.pendingMove?.from || i === this.pendingMove?.to) classes.push('proposed')
      if (options.has(i)) classes.push('valid')
      if (state?.check && piece === (state.turn === 'red' ? 'K' : 'k')) classes.push('check')
      const css = classes.join(' ')
      if (el.className !== css) el.className = css
      if (el.dataset.square !== String(i)) el.dataset.square = i
      const tab = i === this.cursor ? 0 : -1
      if (el.tabIndex !== tab) el.tabIndex = tab
      const selected = String(i === this.selected)
      if (el.getAttribute('aria-selected') !== selected) el.setAttribute('aria-selected',selected)
      const text = occupied ? label(piece,this.encoded) : ''
      const title = !occupied ? '空' : this.encoded ? text : (side === 'red' ? '红' : '黑')+text
      const aria = coordinate(i)+' '+title+(options.has(i) ? ' 可移入' : '')
      if (el.getAttribute('aria-label') !== aria) el.setAttribute('aria-label',aria)
      if (el.textContent !== text || (occupied && !el.firstElementChild?.classList.contains(side))) {
        el.replaceChildren()
        if (occupied) {
          const chip = document.createElement('span')
          chip.className = 'piece ' + side
          chip.textContent = text
          el.append(chip)
        }
      }
    })
    if (state) this.onSelect(this.selected,options.size)
  }

  click(i) {
    const s = this.state
    if (s?.review || this.pendingMove) return
    if (!s || s.closed || s.result || s.request) return
    if (!s.ready) return this.hint('等待对方加入房间')
    if (s.turn !== s.side) return this.hint(s.mode === 'ai' ? '正在计算，请稍候' : '请等待对方操作')
    this.cursor = i
    if (this.selected === i) {
      this.selected = -1
    } else if (this.selected !== -1 && s.legal.some(m => m.from === this.selected && m.to === i)) {
      const from = this.selected
      this.selected = -1
      this.render()
      this.move({from, to:i})
      return
    } else if (this.explain?.(this.selected,i)) {
      // A lesson can explain an illegal destination without losing the
      // selection, so the next attempt needs only one click.
      return
    } else if (sideOf(s.board[i]) === s.side) {
      if (!s.legal.some(m => m.from === i)) {
        this.selected = -1
        this.hint(s.check && !this.encoded ? '需要先解除将军' : '这个位置暂时不能移动')
      } else {
        this.selected = i
      }
    } else if (this.selected !== -1) {
      this.selected = -1
    } else if (s.board[i] !== '.') {
      this.hint(this.encoded ? '请先选择'+(s.side === 'red' ? '一' : '二')+'组' : s.side === 'red' ? '请先选红色项' : '请先选深色项')
    }
    this.render()
  }

  key(e) {
    if (!e.target.matches('.cell')) return
    const i = Number(e.target.dataset.square)
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      this.click(i)
      return
    }
    const at = this.index(i)
    const next = {
      ArrowRight: at%9<8 ? at+1 : at,
      ArrowLeft: at%9>0 ? at-1 : at,
      ArrowDown: at<81 ? at+9 : at,
      ArrowUp: at>8 ? at-9 : at,
    }[e.key]
    if (next !== undefined) {
      e.preventDefault()
      this.cursor = this.index(next)
      this.cells[at].tabIndex = -1
      this.cells[next].tabIndex = 0
      this.cells[next].focus()
    }
  }

  // Touch uses taps, leaving vertical swipes available for scrolling.
  beginDrag(e) {
    this.skipClick = false
    if (e.button || e.pointerType === 'touch') return
    const cell = e.target.closest('.cell.own')
    if (!cell) return
    const from = Number(cell.dataset.square)
    if (!this.state.legal.some(m => m.from === from)) return
    this.pending = {from, cell, x:e.clientX, y:e.clientY, id:e.pointerId}
  }

  drag(e) {
    const d = this.pending
    if (!d || d.id !== e.pointerId || !(e.buttons & 1)) return
    if (!d.ghost) {
      if (Math.hypot(e.clientX-d.x,e.clientY-d.y) < 5) return
      this.root.setPointerCapture(e.pointerId)
      this.selected = d.from
      this.render()
      d.ghost = d.cell.firstElementChild.cloneNode(true)
      d.ghost.classList.add('drag-piece')
      this.root.append(d.ghost)
      this.skipClick = true
    }
    d.ghost.style.left = e.clientX+'px'
    d.ghost.style.top = e.clientY+'px'
    d.target?.classList.remove('target')
    d.target = document.elementFromPoint(e.clientX,e.clientY)?.closest('.cell.valid')
    d.target?.classList.add('target')
  }

  endDrag(e) {
    if (!this.pending) return
    const dest = this.pending.ghost && document.elementFromPoint(e.clientX,e.clientY)?.closest('.cell')
    this.stopDrag()
    if (dest && this.root.contains(dest)) {
      const to = Number(dest.dataset.square)
      if (dest.classList.contains('valid')) this.click(to)
      else if (to !== this.selected) this.explain?.(this.selected,to)
    }
    setTimeout(() => { this.skipClick = false }, 0)
  }

  stopDrag() {
    this.pending?.ghost?.remove()
    this.pending?.target?.classList.remove('target')
    this.pending = null
  }
}
