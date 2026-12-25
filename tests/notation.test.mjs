import test from 'node:test'
import assert from 'node:assert/strict'
import {coordinate, coordinates, notation, parseMove, timeline} from '../web/notation.js'

const start = [
  'rnbakabnr','.........','.c.....c.','p.p.p.p.p','.........',
  '.........','P.P.P.P.P','.C.....C.','.........','RNBAKABNR',
].join('')

test('表格坐标固定为 A1 到 I10，支持连写、全角和只填终点',() => {
  const m = {from:70,to:67}
  const knight = {from:82,to:65}
  const state = {board:start,legal:[m,knight]}
  assert.equal(coordinate(0),'A1')
  assert.equal(coordinate(89),'I10')
  assert.equal(coordinates(knight),'B10→C8')
  for (const value of ['h8e8','H8 E8','H8→E8','Ｈ８，Ｅ８','H8 -> E8','炮二平五','炮2平5','砲二平五']) {
    assert.equal(parseMove(state,value),m,value)
  }
  assert.equal(parseMove(state,'e8',70),m)
  assert.equal(parseMove(state,'B10-C8'),knight)
  assert.equal(parseMove(state,'馬八進七'),knight)
  for (const value of ['', 'E8', 'E11E8', 'J8E8','H8H8','A7A6','炮八平五','H8E8E7','H0E8']) {
    assert.equal(parseMove(state,value),undefined,value)
  }
  assert.equal(parseMove({...state,legal:[]},'H8E8'),undefined)
})

test('双方中文谱按行棋方视角计路，直走用步数，斜走用终点列',() => {
  for (const [from,to,text] of [
    [70,67,'炮二平五'], [25,22,'炮８平５'], [54,45,'兵九进一'], [27,36,'卒１进１'],
    [88,69,'马二进三'], [7,24,'马８进７'], [83,67,'相七进五'], [3,13,'士４进５'],
    [81,63,'车九进二'], [0,18,'车１进２'], [64,82,'炮八退二'], [19,1,'炮２退２'],
  ]) assert.equal(notation(start,{from,to}),text)
  assert.deepEqual(parseMove({board:start,legal:[{from:7,to:24}]},'马八进七'),{from:7,to:24})
})

test('同列前后和多路兵卒可以正确区分，仕相沿用路数',() => {
  const board = Array(90).fill('.')
  for (const i of [18,36]) board[i]='R'
  for (const i of [26,44]) board[i]='r'
  for (const i of [67,85]) board[i]='B'
  for (const i of [5,14,23]) board[i]='P'
  const name = (from,to) => notation(board,{from,to})
  assert.equal(name(18,19),'前车平八')
  assert.equal(name(36,37),'后车平八')
  assert.equal(name(26,25),'后车平８')
  assert.equal(name(44,43),'前车平８')
  assert.equal(name(67,87),'相五退三')
  assert.equal(name(85,65),'相五进七')
  assert.equal(name(14,13),'中兵平五')
  board[3]=board[21]='P'
  assert.equal(name(5,4),'一兵平五')
  assert.equal(name(21,22),'五兵平五')
})

test('复盘能逐步还原双方吃子，不改动服务器快照',() => {
  const history = [
    {piece:'C',from:64,to:1,taken:'n'},
    {piece:'r',from:0,to:1,taken:'C'},
  ]
  const squares = [...start]
  const expected = [start]
  for (const m of history) {
    squares[m.to] = squares[m.from]
    squares[m.from] = '.'
    expected.push(squares.join(''))
  }
  const state = {board:squares.join(''),history}
  const copy = structuredClone(state)
  assert.deepEqual(timeline(state),expected)
  assert.deepEqual(state,copy)
  assert.deepEqual(timeline({board:start,history:[]}),[start])
})
