import {$, copy} from './dialogs.js'
import {timeline, notation, label, coordinates} from './notation.js'

// The cursor is local to this tab. null means following the live game.
export class MoveLog {
  constructor(redraw) {
    this.step = null
    this.chinese = localStorage.getItem('notation') === '1'
    this.rows = $('#log-rows')
    this.redraw = redraw
    // The height can change when the odds chart opens or the window shrinks.
    new ResizeObserver(() => this.keepVisible()).observe(this.rows)
    $('#first').onclick = () => this.seek(0)
    $('#prev').onclick = () => this.seek(this.index-1)
    $('#next').onclick = () => this.seek(this.index+1)
    $('#last').onclick = () => this.seek(this.moves.length)
    this.rows.onclick = e => {
      const item = e.target.closest('button[data-step]')
      if (item) this.seek(Number(item.dataset.step))
    }
    $('#notation').onclick = () => {
      this.chinese = !this.chinese
      localStorage.setItem('notation',this.chinese ? '1' : '0')
      this.renderRows()
      this.highlight()
    }
    $('#copy-log').onclick = () => {
      const lines = this.moves.map((m,i) => [
        i+1, this.encoded ? (i%2 ? '二组' : '一组') : (i%2 ? '后手' : '先手'),
        this.useNames ? this.names[i] : label(m.piece,this.encoded), coordinates(m),
      ].join('\t'))
      copy(lines.join('\n'),'操作记录')
    }
  }

  get reviewing() { return this.step !== null }
  get index() { return this.step ?? this.moves.length }
  get useNames() { return this.chinese && !this.encoded }

  seek(n) {
    if (this.locked || !this.moves?.length) return
    this.step = n >= this.moves.length ? null : Math.max(0,n)
    this.redraw()
  }

  // New moves can arrive during review. Keep the selected position until
  // the line is replaced (undo, restart or room change), never edit it.
  update(s, encoded, locked) {
    const sameRoom = s.room === this.room
    const old = this.moves || []
    const extendsLine = sameRoom && old.length <= s.history.length &&
      old.every(({from,to},i) => from === s.history[i].from && to === s.history[i].to)
    if (!extendsLine) this.step = null
    const changed = !extendsLine || old.length !== s.history.length
    const redraw = changed || this.encoded !== encoded
    this.room = s.room
    this.encoded = encoded
    this.locked = locked
    this.moves = s.history
    if (changed) {
      this.positions = timeline(s)
      this.names = this.moves.map((m,i) => notation(this.positions[i],m))
    }
    if (redraw) this.renderRows()
    this.highlight()
    const review = this.reviewing
    const i = this.index
    $('#first').disabled = $('#prev').disabled = i === 0
    $('#next').disabled = $('#last').disabled = !review
    $('#timeline').hidden = locked
    $('#entry').hidden = review || locked
    $('#review-at').hidden = !review
    $('#review-count').textContent = '回看 '+i+' / '+this.moves.length
    $('#review-detail').textContent = i ? this.describe(i-1) : '初始状态'
    this.rows.inert = locked
    document.body.classList.toggle('reviewing',review)
    if (!review) return s
    return {
      ...s, review:true, board:this.positions[i], turn:i%2 ? 'black' : 'red',
      history:this.moves.slice(0,i), check:!!this.moves[i-1]?.check, legal:[],
    }
  }

  describe(i) {
    const m = this.moves[i]
    if (!m) return ''
    const taken = m.taken ? (this.encoded ? ' −' : ' · 吃')+label(m.taken,this.encoded) : ''
    const check = m.check && !this.encoded ? ' · 将军' : ''
    return (this.encoded ? '' : this.names[i]+' · ')+coordinates(m)+taken+check
  }

  renderRows() {
    const n = this.moves.length
    $('#total').textContent = n
    $('#empty').hidden = !!n
    $('#copy-log').disabled = !n
    $('#notation').hidden = this.encoded
    $('#notation').textContent = this.useNames ? '棋谱' : '坐标'
    $('#notation').setAttribute('aria-pressed',String(this.useNames))
    const item = (i,side) => {
      const m = this.moves[i]
      if (!m) return ''
      const text = this.useNames ? this.names[i] :
        '<b class="'+side+'">'+label(m.piece,this.encoded)+'</b><span class="coord">'+coordinates(m)+'</span>'
      const detail = this.describe(i)
      return '<button data-step="'+(i+1)+'" title="'+detail+'" aria-label="第 '+(i+1)+' 步 '+detail+'">'+text+'</button>'
    }
    const rows = []
    for (let i=0; i<n; i+=2) {
      rows.push('<div class="log-row"><span>'+(1+i/2)+'</span>'+item(i,'red')+item(i+1,'black')+'</div>')
    }
    this.rows.innerHTML = rows.join('')
  }

  highlight() {
    this.rows.querySelector('[aria-current]')?.removeAttribute('aria-current')
    const item = this.rows.querySelector('[data-step="'+this.index+'"]')
    if (!item) {
      this.rows.scrollTop = 0
      return
    }
    item.setAttribute('aria-current','step')
    this.keepVisible(item)
  }

  keepVisible(item = this.rows.querySelector('[aria-current]')) {
    if (!item || !this.rows.clientHeight) return
    // Only scroll this small list, never the page (especially on a phone).
    const row = item.parentNode
    if (row.offsetTop < this.rows.scrollTop) this.rows.scrollTop = row.offsetTop
    if (row.offsetTop+row.offsetHeight > this.rows.scrollTop+this.rows.clientHeight) {
      this.rows.scrollTop = row.offsetTop+row.offsetHeight-this.rows.clientHeight
    }
  }
}
