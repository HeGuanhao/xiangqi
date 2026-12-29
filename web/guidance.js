import {coordinate, coordinates, label, sideOf, notation} from './notation.js'

const row = i => Math.floor(i/9)
const same = (a,b) => a.from === b.from && a.to === b.to
const name = piece => (sideOf(piece) === 'red' ? '红' : '黑')+label(piece)
const crossed = (piece,i) => piece === 'P' ? row(i)<5 : row(i)>4
const result = (text,mark=-1) => ({text,mark})

export function ruleFor(piece,from) {
  switch (piece.toUpperCase()) {
    case 'P': return crossed(piece,from) ? '已经过河，能向前或左右走一格，不能后退。' : '还没过河，只能向对方走一格，不能横走或后退。'
    case 'R': return '横竖都能走，距离不限，路上不能越过其他棋子。'
    case 'C': return '走直线。走空格时不能翻子，吃子时中间要隔一枚。'
    case 'N': return '走日字。一边数两格，再拐一格，第一格不能被挡。'
    case 'B': return '斜走两格，不能过河，斜线中间的象眼要空着。'
    case 'A': return '只能在己方九宫里斜走一格。'
    case 'K': return '只能在己方九宫横竖走一格，将帅不能直接照面。'
  }
}

// Geometry is used only to explain a rejected attempt. The server's legal
// list always determines which moves can actually be played.
function between(from,to) {
  if (from === to || (from%9 !== to%9 && row(from) !== row(to))) return []
  const occupied = []
  const step = Math.sign(to-from)*(from%9 === to%9 ? 9 : 1)
  for (let i=from+step; i !== to; i+=step) occupied.push(i)
  return occupied
}

export function explainAttempt(s,from,to) {
  const {board,side,legal} = s
  const target = board[to]
  if (target !== '.' && sideOf(target) === side) {
    if (legal.some(m => m.from === to)) return null // switch pieces
    if (from >= 0) return result('这里有自己的'+label(target)+'，不能吃自己一方的棋子。',to)
    if (s.check) return result('正在被将军。这枚棋子解不了围，试试移开将帅、挡住或吃掉进攻的棋子。',to)
    return result(name(target)+'现在没有安全的落点。'+ruleFor(target,to),to)
  }
  if (from < 0) return result('先点一枚'+(side === 'red' ? '红' : '黑')+'色棋子，再点要去的格子。')
  if (legal.some(m => m.from === from && m.to === to)) return null
  const piece = board[from]
  const kind = piece.toUpperCase()
  const dx = to%9-from%9, dy = row(to)-row(from)
  const x = Math.abs(dx), y = Math.abs(dy)
  const red = side === 'red'
  const blocker = at => coordinate(at)+' 的'+name(board[at])
  const general = red ? '帅' : '将'

  if (target.toUpperCase() === 'K') return result('先让对方的将帅受到攻击。将军后对方没有办法解围，棋局就结束了。')
  if (kind === 'P') {
    if ((red ? dy : -dy) > 0) return result('兵和卒都不能后退，过河以后也一样。')
    if (x && !crossed(piece,from)) return result('这枚'+label(piece)+'还没有过河，只能沿原来那一列向前走一格。')
    if (x+y !== 1) return result('兵卒每次只走一格，吃子也不能斜走或跳着走。')
  }
  if (kind === 'N') {
    if (x*y !== 2) return result('马走「日」字。先横着或竖着数两格，再往旁边数一格。')
    const leg = from + (x === 2 ? Math.sign(dx) : 9*Math.sign(dy))
    if (board[leg] !== '.') return result(blocker(leg)+'挡住了马腿，马不能往这个方向跳。',leg)
  }
  if (kind === 'B') {
    if (red ? row(to)<5 : row(to)>4) return result('相和象都不能过河，只能守在己方这半边。')
    if (x !== 2 || y !== 2) return result('相走「田」字，沿同一条斜线走两格，不能只走一格。')
    const eye = (from+to)/2
    if (board[eye] !== '.') return result(blocker(eye)+'塞住了象眼。斜线中间的格子要空着。',eye)
  }
  if (kind === 'A' || kind === 'K') {
    if (to%9<3 || to%9>5 || (red ? row(to)<7 : row(to)>2)) return result(name(piece)+'不能离开己方九宫。九宫就在底部或顶部正中的九格。')
    if (kind === 'K' ? x+y !== 1 : x*y !== 1) return result(label(piece)+ruleFor(piece,from))
  }
  if (kind === 'C' || kind === 'R') {
    if (x && y) return result(label(piece)+'走直线。选同一行或同一列的格子，不能斜着走。')
    const path = between(from,to).filter(i => board[i] !== '.')
    if (kind === 'C' && target !== '.') {
      if (!path.length) return result('中间没有炮架。炮吃子时，和目标之间必须正好隔一枚棋子。')
      if (path.length > 1) return result('中间隔了 '+path.length+' 枚棋子。炮只能隔一枚吃子。',path[1])
    } else if (path.length) {
      return result(blocker(path[0])+'挡住了路。'+(kind === 'C' ? '炮不吃子时不能翻过去。' : '车不能跳过棋子。'),path[0])
    }
  }
  const next = [...board]
  next[to] = piece
  next[from] = '.'
  const king = next.indexOf('K'), other = next.indexOf('k')
  if (king%9 === other%9 && between(king,other).every(i => next[i] === '.')) {
    return result('这一步会让将和帅直接照面。同一列上，两个将帅之间必须有棋子隔开。',red ? other : king)
  }
  return result(s.check ? '这一步还没解围。先让自己的'+general+'离开攻击，或挡住、吃掉进攻的棋子。'
    : '这样走，自己的'+general+'会被对方直接攻击。先保证它安全。',red ? board.indexOf('K') : board.indexOf('k'))
}

export function describeAdvice(s,advice) {
  const m = advice.suggestion
  const risk = advice.exposed?.find(x => same(x,m))
  const title = notation(s.board,m)+' · '+coordinates(m)
  let text
  if (advice.result === 'mate') text = '将军后对方没有一步可以解围，这一步能将死。'
  else if (advice.result === 'stalemate') text = '对方的将帅没有被将军，但无棋可走，按困毙判负。'
  else if (advice.result) text = '这步会使本局结束。可以先看看是否有别的选择。'
  else {
    const reasons = []
    if (s.check) reasons.push('先解除将军')
    if (m.taken) reasons.push('吃掉对方的'+label(m.taken))
    if (m.check) reasons.push('将军，让对方先解围')
    if (reasons.length) text = reasons.join('，')+'。'
    else if (Number.isInteger(advice.escapes)) {
      const by = advice.escapes
      text = '这步能避开 '+coordinate(by)+' 上那枚'+name(s.board[by])+'的攻击。'
    } else if (Number.isInteger(advice.target)) {
      const target = coordinate(advice.target)+' 的'+name(s.board[advice.target])
      if (m.piece.toUpperCase() === 'C') {
        const mount = between(m.to,advice.target).find(i => i !== m.from && s.board[i] !== '.')
        text = mount === undefined ? '注意这门炮和 '+target+'的位置。' :
          '借 '+coordinate(mount)+' 的'+name(s.board[mount])+'作炮架，瞄准 '+target+'。'
      } else text = '这样走，'+label(m.piece)+'就能威胁到 '+target+'。'
    } else if (advice.defends) {
      const {from,to} = advice.defends
      text = '守住 '+coordinate(to)+' 的'+name(s.board[to])+'。如果'+name(s.board[from])+'吃它，这枚'+label(m.piece)+'就能吃回来。'
    } else if (advice.extraMoves > 1) text = '在对方回应前，这枚'+label(m.piece)+'比原来多了 '+advice.extraMoves+' 个可选落点。'
    else text = ({
      N:'让马换个位置，看看能从哪边跳到对方的阵地。',
      R:'观察车所在的横线和竖线，路越通畅，能控制的格子越多。',
      C:'看看这门炮的新位置。找一枚炮架，沿直线看它能攻击到谁。',
      B:'相主要用来防守。再看看斜线上的象眼有没有被挡住。',
      A:'调整九宫里的防守，看看这枚'+label(m.piece)+'能守住哪几个格子。',
      K:'在九宫里换到一个不受攻击的格子，注意将帅不能照面。',
      P: crossed(m.piece,m.to) ? '过河的兵卒也可以左右走，能控制更多方向。' : '把兵卒向前推进一格。过河后就能横着走了。',
    })[m.piece.toUpperCase()]
    if (risk) text += '注意，'+name(s.board[risk.by])+'下一步能吃回来。'
    else if (!reasons.length && !'KA'.includes(m.piece.toUpperCase())) text += '对方下一手吃不到它。'
  }
  return {title,text}
}
