// Local vector artwork. Every effect lives inside the sheet and is
// decorative, so it never captures a click or changes a game square.
const fruit = `<svg viewBox="0 0 48 48" width="100%" height="100%">
  <path fill="#c33f34" d="M24 10C12 5 2 15 3 26c1 11 9 18 21 18s20-7 21-18C46 15 36 5 24 10Z"/>
  <path fill="#ec5543" d="M24 10C12 5 2 15 3 26c2 7 8 13 19 13 10 0 17-6 18-13 2-10-5-20-16-16Z"/>
  <path fill="#fb765c" d="M9 27c-4-7 2-15 8-13 5 3-2 17-8 13Z"/>
  <ellipse cx="12" cy="20" rx="2" ry="3.8" transform="rotate(34 12 20)" fill="#ffd9b7"/>
  <path d="M23 11 15 4c0 3 1 5 3 7-5 0-7 2-9 5 4-1 8 0 11-1l-2 6c4-2 6-4 7-6 4 2 6 2 10 1l-5-4 6-5-10 3Z" fill="#408249"/>
  <path d="M24 12q0-6 4-9" stroke="#28613b" fill="none" stroke-linecap="round" stroke-width="3"/>
</svg>`

const splash = `<svg viewBox="0 0 64 64" width="100%" height="100%">
  <path fill="#de4536" d="M28 14c6-17 8 8 12 4 14-16 6 3 5 6-2 4 20 0 17 6-1 4-16 3-11 10 15 21-5 1-9 6-3 6 7 21-4 13-5-4-5-11-10-8C10 66 25 42 15 45c-20 7-6-5-3-7 6-7-14-3-11-10 2-5 14 1 15-4 0-6-15-23 2-10 4 3 7 8 10 0Z"/>
  <path fill="#ff7151" d="M20 29c-2-6 8-11 15-9 12 4 10 12 7 18-7 9-26 4-22-9Z"/>
  <path fill="#ffcf86" d="M24 28c-5-3 6-7 3-2l-3 2m13 11c-3-4 6-5 4-3l-4 3m-1-15c-2 4-6 1-4-2Z"/>
</svg>`

function layer(parent, size, image = '') {
  const el = document.createElement('div')
  el.className = 'effect'
  el.setAttribute('aria-hidden', 'true')
  el.style.width = size + 'px'
  el.style.height = size + 'px'
  el.innerHTML = image
  parent.append(el)
  return el
}

function place(x, y, scale = 1, degrees = 0) {
  return `translate3d(` + x + 'px,' + y + 'px,0) translate(-50%,-50%) rotate(' + degrees + 'deg) scale(' + scale + ')'
}

function animate(el, frames, duration, done) {
  const anim = el.animate(frames, {duration, easing: 'linear'})
  anim.onfinish = () => {
    const shown = el.isConnected
    el.remove()
    if (shown && done) done()
  }
}

function burst(grid, x, y, size) {
  const spot = layer(grid, size * 1.65, splash)
  animate(spot, [
    {transform: place(x,y,.3), opacity: 1},
    {transform: place(x,y,1.1,5), opacity: .94, offset: .12},
    {transform: place(x,y,.9,4), opacity: .75, offset: .55},
    {transform: place(x,y+3,.88,4), opacity: 0},
  ], 565)
  for (let i = 0; i < 11; i++) {
    const angle = i * 2 * Math.PI / 11
    const drop = layer(grid, size * (.09 + i % 3 * .055))
    drop.classList.add(i % 4 === 0 ? 'seed' : 'juice')
    const speed = size * (1.08 + (i % 4) * .3)
    const frames = Array.from({length: 13}, (_, j) => {
      const t = j / 12
      const dx = Math.sin(angle) * t * speed
      const dy = Math.cos(angle) * t * speed + t * (t - .65) * size * 2
      return {transform: place(x+dx, y+dy, 1-.55*t), opacity: Math.min(1, 1.8*(1-t))}
    })
    animate(drop, frames, 350 + i % 4 * 54)
  }
}

export function clearEffects() {
  document.querySelectorAll('.effect').forEach(el => {
    el.getAnimations().forEach(a => a.cancel())
    el.remove()
  })
  document.querySelectorAll('.cell.marked').forEach(cell => {
    clearTimeout(cell.markTimer)
    cell.classList.remove('marked')
  })
}

export function throwTomato({from, to}, animated) {
  if (document.hidden || document.body.classList.contains('covered')) return
  const grid = document.querySelector('#grid')
  if (!animated || matchMedia('(prefers-reduced-motion: reduce)').matches) {
    // A sheet-style comment corner, with no movement or animation frames.
    const cell = grid.querySelector('[data-square="' + to + '"]')
    cell.classList.add('marked')
    clearTimeout(cell.markTimer)
    cell.markTimer = setTimeout(() => cell.classList.remove('marked'),1800)
    return
  }
  const bounds = grid.getBoundingClientRect()
  const point = i => {
    const r = grid.querySelector('[data-square="' + i + '"]').getBoundingClientRect()
    return {x: r.left-bounds.left+r.width/2, y: r.top-bounds.top+r.height/2, size:r.height}
  }
  const a = point(from), b = point(to)
  const size = Math.max(19, Math.min(31, a.size * .65))
  const tomato = layer(grid, size, fruit)
  const distance = Math.hypot(b.x-a.x,b.y-a.y)
  const bend = (b.x > a.x ? -1 : 1) * Math.min(bounds.width * .15, distance * .34)
  const lift = Math.min(bounds.height * .21, (a.y+b.y)*.35, distance*.45)
  const arc = Array.from({length: 34}, (_, i) => {
    const t = i / 33
    const height = 4*t*(1-t)
    const x = a.x + (b.x-a.x)*t + bend*height
    const y = a.y + (b.y-a.y)*t - lift*height
    return {transform: place(x, y, .78 + height*.66, 680*t)}
  })
  animate(tomato, arc, Math.min(595, 355+distance*.46), () => burst(grid,b.x,b.y,size))
}
