import test from 'node:test'
import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'
import {cueForMove} from '../web/sound.js'

const before = {room:'ABC123',version:8,history:[{}]}
const after = {room:before.room,version:9,event:'move',history:[{},{}]}

test('每步只播一声，优先级为将死、将军、吃子、落子',()=>{
  assert.equal(cueForMove(after,before),'move')
  const capture = {...after,history:[{},{taken:'n'}]}
  assert.equal(cueForMove(capture,before),'capture')
  assert.equal(cueForMove({...capture,check:true},before),'check')
  const check = {...after,history:[{},{check:true,taken:'c'}]}
  assert.equal(cueForMove(check,before),'check')
  assert.equal(cueForMove({...check,result:'mate'},before),'mate')
})

test('首次打开、重连补步、重复推送、换房、悔棋和互动不补播',()=>{
  assert.equal(cueForMove(after,undefined),undefined)
  for (const change of [
    {room:'ABC124'}, {version:8}, {version:10}, {history:[{}]},
    {history:[{},{},{}]}, {event:'undo'}, {event:'away'}, {event:'tomato'}, {event:'join'},
  ]) assert.equal(cueForMove({...after,...change},before),undefined)
})

test('四段内置音效能离线解码，单声道、短促且未削波',async()=>{
  const lengths = new Set()
  for(const key of ['move','capture','check','mate']) {
    const wav = await readFile(new URL('../web/sounds/'+key+'.wav',import.meta.url))
    assert.equal(wav.toString('ascii',0,4),'RIFF')
    assert.equal(wav.toString('ascii',8,16),'WAVEfmt ')
    assert.equal(wav.readUInt16LE(20),1)
    assert.equal(wav.readUInt16LE(22),1)
    assert.equal(wav.readUInt32LE(24),24000)
    assert.equal(wav.readUInt16LE(34),16)
    assert.equal(wav.toString('ascii',36,40),'data')
    assert.equal(wav.readUInt32LE(40),wav.length-44)
    const seconds = (wav.length-44)/48000
    assert.ok(seconds > 0.08 && seconds < 0.6)
    let peak=0
    for(let i=44;i<wav.length;i+=2) peak=Math.max(peak,Math.abs(wav.readInt16LE(i)))
    assert.ok(peak>1000 && peak<32767)
    lengths.add(wav.length)
  }
  assert.equal(lengths.size,4)
})
