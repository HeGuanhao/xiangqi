// Sheet addresses are fixed to the printed A1:I10 labels, even when flipped.
const names = {
  K: '帅', A: '仕', B: '相', N: '马', R: '车', C: '炮', P: '兵',
  k: '将', a: '士', b: '象', n: '马', r: '车', c: '炮', p: '卒',
}
const numerals = '〇一二三四五六七八九'
const rank = i => Math.floor(i/9)
export const column = x => 'ABCDEFGHI'[x]
export const coordinate = i => column(i%9) + (1+rank(i))
export const coordinates = m => coordinate(m.from)+'→'+coordinate(m.to)

// A row in the log represents the position *after* that move. To replay
// your own move undo it too. Black must keep the computer's first move.
export function practicePly(side,step) {
  const first = side === 'black' ? 1 : 0
  return first + 2*Math.max(0,Math.floor((step-first)/2))
}
export const sideOf = piece => piece === '.' ? '' : piece === piece.toUpperCase() ? 'red' : 'black'
export const label = (piece, encoded = false) => encoded
  ? piece.toUpperCase() + (sideOf(piece) === 'red' ? '1' : '2')
  : names[piece]

// For doubled files, "front" is always relative to the moving side.
// Guards and elephants are already distinguished by their direction.
function origin(board, from, piece, red, number) {
  const name = names[piece]
  const ordinary = name + number(red ? 9-from%9 : 1+from%9)
  if (!'RNCP'.includes(piece.toUpperCase())) return ordinary
  const files = new Map()
  for (let i=0; i<90; i++) {
    const at = red ? i : 89-i
    if (board[at] !== piece) continue
    const x = at%9
    if (!files.has(x)) files.set(x, [])
    files.get(x).push(at)
  }
  const file = files.get(from%9)
  if (file.length === 1) return ordinary
  const stacked = [...files.keys()].filter(x => files.get(x).length > 1)
  if (stacked.length > 1 || file.length > 3) {
    stacked.sort((a,b) => red ? b-a : a-b)
    const pawns = stacked.flatMap(x => files.get(x))
    return numerals[pawns.indexOf(from)+1] + name
  }
  return (file.length === 2 ? '前后' : '前中后')[file.indexOf(from)] + name
}

export function notation(board, {from, to}) {
  const piece = board[from]
  const red = sideOf(piece) === 'red'
  const number = n => (red ? numerals : '０１２３４５６７８９')[n]
  const delta = (rank(from)-rank(to)) * (red ? 1 : -1)
  const action = delta === 0 ? '平' : delta > 0 ? '进' : '退'
  const target = from%9 === to%9 ? Math.abs(delta) : red ? 9-to%9 : 1+to%9
  return origin(board,from,piece,red,number) + action + number(target)
}

const aliases = {進:'进',後:'后',馬:'马',車:'车',俥:'车',帥:'帅',將:'将',砲:'炮',傌:'马'}
const normalize = value => value.normalize('NFKC').replace(/\s/g,'')
  .replace(/[進後馬車俥帥將砲傌]/g,ch => aliases[ch])
  .replace(/[一二三四五六七八九]/g,ch => numerals.indexOf(ch)).toUpperCase()
const address = point => (Number(point.slice(1))-1)*9 + point.charCodeAt(0)-65

// Only resolve an unambiguous option offered by the server for this turn.
export function parseMove(state, value, selected = -1) {
  const text = normalize(value)
  const pair = text.match(/^([A-I](?:10|[1-9]))(?:->|→|[-,:])?([A-I](?:10|[1-9]))$/)
  if (pair || (selected >= 0 && /^[A-I](?:10|[1-9])$/.test(text))) {
    const from = pair ? address(pair[1]) : selected
    const to = address(pair ? pair[2] : text)
    return state.legal.find(m => m.from === from && m.to === to)
  }
  if (text.length !== 4) return
  const matches = state.legal.filter(m => normalize(notation(state.board,m)) === text)
  if (matches.length === 1) return matches[0]
}

// Rewind the exact captures supplied by the server. Each snapshot is a string,
// independent of the live data, so review needs neither a server undo nor a poll.
export function timeline({board,history}) {
  const squares = [...board]
  const positions = new Array(history.length+1)
  positions[history.length] = board
  for (let i=history.length-1; i>=0; i--) {
    const m = history[i]
    squares[m.from] = m.piece
    squares[m.to] = m.taken || '.'
    positions[i] = squares.join('')
  }
  return positions
}
