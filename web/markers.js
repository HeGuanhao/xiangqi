// The board renders cells by display index. Keep help attached to the
// printed square even after a flip, and never change which moves are legal.
export function markBoard(board,{from=-1,to=-1,block=-1,risks=[]} = {}) {
  const root = board.root
  for (const el of root.querySelectorAll('[data-guide]')) {
    delete el.dataset.guide
    el.removeAttribute('aria-description')
  }
  const mark = (index,style,text) => {
    if (index < 0) return
    const el = board.cells[board.index(index)]
    el.dataset.guide = style
    el.setAttribute('aria-description',text)
  }
  for (const r of risks) mark(r.to,'risk','对方下一手可以吃到它')
  mark(from,'from','提示起点')
  mark(to,'to','提示终点')
  mark(block,'block','与这步棋有关的棋子')
  const old = root.querySelector('.guide-arrow')
  if (from < 0 || to < 0) {
    old?.remove()
    return
  }

  // Draw a quiet, static arrow with a gap at each end so it never covers a
  // piece. Horse moves turn after the long leg instead of cutting diagonally.
  const center = i => [(i%9+.5)*100,(Math.floor(i/9)+.5)*100]
  const a = center(board.index(from)), b = center(board.index(to))
  const dx = b[0]-a[0], dy = b[1]-a[1]
  const turn = Math.abs(dx*dy) === 20000
    ? Math.abs(dx) === 200 ? [b[0],a[1]] : [a[0],b[1]]
    : null
  function toward(u,v,d) {
    const dist = Math.hypot(u[0]-v[0],u[1]-v[1])
    return u.map((n,i) => n+(v[i]-n)*d/dist)
  }
  const start = toward(a,turn||b,35)
  const end = toward(b,turn||a,36)
  const base = toward(b,turn||a,52)
  const arrow = old || document.createElementNS('http://www.w3.org/2000/svg','svg')
  if (!old) {
    arrow.classList.add('guide-arrow')
    arrow.setAttribute('aria-hidden','true')
    arrow.setAttribute('viewBox','0 0 900 1000')
    arrow.append(document.createElementNS(arrow.namespaceURI,'path'))
    root.append(arrow)
  }
  const x=(base[1]-end[1])*.58, y=(end[0]-base[0])*.58
  arrow.firstChild.setAttribute('d','M'+start+(turn?' L'+turn:'')+' L'+end+
    ' M'+[base[0]+x,base[1]+y]+' L'+end+' L'+[base[0]-x,base[1]-y])
}
