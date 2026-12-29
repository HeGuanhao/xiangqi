import test from 'node:test'
import assert from 'node:assert/strict'
import {explainAttempt,describeAdvice,ruleFor} from '../web/guidance.js'
import {StudyProgress} from '../web/study-progress.js'
import {practicePly} from '../web/notation.js'

test('人机回看从自己的决策点继续，执黑保留电脑先手',()=>{
  const plies = [0,1,2,3,4,5,6]
  assert.deepEqual(plies.map(n=>practicePly('red',n)),[0,0,2,2,4,4,6])
  assert.deepEqual(plies.map(n=>practicePly('black',n)),[1,1,1,3,3,5,5])
})

const square = s => (Number(s.slice(1))-1)*9+s.charCodeAt(0)-65
const pieceState = (positions,side='red') => {
  const board = Array(90).fill('.')
  for (const p of positions.split(' ')) board[square(p.slice(1))] = p[0]
  return {board:board.join(''),side,legal:[]}
}
const move = (from,to) => ({from:square(from),to:square(to)})
test('非法落点的说明指出具体马腿、炮架、象眼和挡路的棋子',()=>{
  for (const [pieces,from,to,text,block] of [
    ['kE1 KE10 NE7 PE6 nF5','E7','F5',/红兵挡住了马腿/,'E6'],
    ['kE1 KF10 nC3 pD3','C3','E4',/黑卒挡住了马腿/,'D3'],
    ['kE1 KF10 BE8 nD7 rC6','E8','C6',/黑马塞住了象眼/,'D7'],
    ['kE1 KD10 RB8 nB4 cB2','B8','B2',/黑马挡住/,'B4'],
    ['kE1 KF10 CB8 nB5 rB2','B8','B5',/没有炮架/],
    ['kE1 KF10 CB8 nB5 pB6 rB2','B8','B2',/隔了 2 枚/,'B5'],
    ['kE1 KF10 CB8 nB5 rB2','B8','B3',/不能翻/,'B5'],
  ]) {
    const s=pieceState(pieces,from==='C3'?'black':'red')
    const info=explainAttempt(s,square(from),square(to))
    assert.match(info.text,text)
    assert.equal(info.mark,block?square(block):-1)
  }
})

test('区分没过河、后退、九宫、将帅照面和未解将军，支持执黑',()=>{
  for (const [pieces,side,from,to,re] of [
    ['kE1 KE10 PE7','red','E7','F7',/没.*过河/],
    ['kE1 KE10 pE5','black','E5','F5',/没.*过河/],
    ['kE1 KE10 pE6','black','E6','E5',/后退/],
    ['kE1 KE10 PE5 nF5','red','E5','F5',/照面/],
    ['kD1 KE10 rE6','red','E10','D10',/照面/],
    ['kD1 KE10 rE6','red','E10','E9',/还没解围/],
    ['kD1 KE10 rE6','red','E10','F9',/横竖/],
    ['kE1 KE10 AD10','red','D10','C9',/九宫/],
    ['kE1 KE10 bE3','black','E3','C5',/照面/],
    ['kE1 KE10 BC6','red','C6','E4',/不能过河/],
  ]) {
    const s=pieceState(pieces,side)
    s.check=to==='E9'
    assert.match(explainAttempt(s,square(from),square(to)).text,re)
  }
  assert.match(ruleFor('p',square('E6')),/已经过河/)
  const s=pieceState('kE1 KF10 RB8 nB4')
  s.legal=[move('B8','B4')]
  assert.equal(explainAttempt(s,-1,square('B8')),null)
  assert.equal(explainAttempt(s,square('B8'),square('B4')),null)
})

test('实战建议按实际吃子、将军和对方能否吃回给出说明',()=>{
  const s=pieceState('kE1 KF10 RB8 nB4 rB2')
  const suggestion={...move('B8','B4'),piece:'R',taken:'n'}
  const info=describeAdvice(s,{suggestion,exposed:[{...suggestion,by:square('B2')}]})
  assert.match(info.title,/B8→B4/)
  assert.match(info.text,/吃掉对方的马/)
  assert.match(info.text,/黑车下一步能吃回来/)
  assert.match(describeAdvice(s,{suggestion,result:'mate'}).text,/将死/)
  const first=pieceState('kE1 KE10 CH8 PE7 pE4')
  const cannon=describeAdvice(first,{suggestion:{...move('H8','E8'),piece:'C'},target:square('E4')})
  assert.match(cannon.text,/E7 的红兵作炮架，瞄准 E4 的黑卒/)
  const fromCenter=pieceState('kE1 KF10 CE7 pE4 NE6')
  const switched=describeAdvice(fromCenter,{suggestion:{...move('E7','E9'),piece:'C'},target:square('E4')})
  assert.match(switched.text,/E6 的红马作炮架/)
  const black=pieceState('kE1 KE10 CE8 PE7 pE4 nH1','black')
  const guard=describeAdvice(black,{suggestion:{...move('H1','G3'),piece:'n'},defends:move('E8','E4')})
  assert.match(guard.text,/守住 E4 的黑卒。如果红炮吃它，这枚马就能吃回来/)
  const flight=describeAdvice(pieceState('kE1 KF10 RB8 rB3'),{suggestion:{...move('B8','D8'),piece:'R'},escapes:square('B3')})
  assert.match(flight.text,/避开 B3 上那枚黑车的攻击/)
})

const lessons = ['start','rook','opening'].map(id=>({id,steps:id==='opening'?[1,2,3]:[1]}))
test('按课程标识恢复进度，忽略旧版本未知项目和损坏的值',()=>{
  for(const bad of [null,'null','{no','0','{"id":"retired","step":3,"done":["old"]}']){
    const p=new StudyProgress(lessons,bad)
    assert.equal(p.id,'start')
    assert.equal(p.step,0)
    assert.equal(p.done.size,0)
  }
  const p=new StudyProgress(lessons,'{"id":"opening","step":-1,"done":["rook","rook","unknown"]}')
  assert.equal(p.done.size,1)
  assert.equal(p.step,0)
  p.start('opening')
  p.finish('opening',0)
  assert.equal(p.done.has('opening'),false)
  const restored=new StudyProgress(lessons,p.serialize())
  assert.equal(restored.step,1)
  restored.finish('opening',1)
  restored.finish('opening',2)
  assert.equal(restored.id,'start')
  assert.equal(restored.done.size,2)
})
test('看演示和出错都不自动过关，自己完整重练后去掉再练标记',()=>{
  let p=new StudyProgress(lessons)
  p.start('opening')
  p.mark('opening')
  assert.equal(p.done.size,0)
  p.finish('opening',0)
  p=new StudyProgress(lessons,p.serialize())
  p.start(p.id,p.step)
  p.finish('opening',1)
  p.finish('opening',2)
  assert.ok(p.done.has('opening') && p.review.has('opening'))
  p.start('opening')
  for (let n=0;n<3;n++) p.finish('opening',n)
  assert.equal(p.review.size,0)
  assert.equal(p.done.size,1)
})
