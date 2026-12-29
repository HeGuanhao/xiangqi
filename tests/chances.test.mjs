import test from 'node:test'
import assert from 'node:assert/strict'
import {percentages, expectation, trend, auditSample} from '../web/chances.js'
import {winBands} from '../web/odds-audit.js'

test('开局核对整局赛果，落子后红黑双方都按取整前的胜率查验证区间',()=>{
  const {count,results} = auditSample([4100,3200,2700],0)
  assert.equal(count,2426)
  assert.equal(results.reduce((s,x)=>s+x,0),count)
  assert.equal(winBands.reduce((total,[n])=>total+n,0),18823*2)
  const sample = {low:70,high:80,count:1417,wins:1030}
  assert.deepEqual(auditSample([7000,1200,1800],22),{...sample,side:0})
  assert.deepEqual(auditSample([1,2000,7999],13),{...sample,side:2})
  assert.equal(auditSample([8000,1000,1000],1).low,80)
  assert.equal(auditSample([0,0,10000],88).low,90)
})

test('三项取整后合计 100，未结束的局面不显示必胜',()=>{
  assert.deepEqual(percentages([3527,3588,2885]),['35%','36%','29%'])
  assert.deepEqual(percentages([9999,1,0]),['>99%','<1%','<1%'])
  for (let r=100; r<9800; r+=79) {
    const a = percentages([r,100,9900-r])
    assert.equal(a.reduce((total,s) => total+parseInt(s,10),0),100)
  }
})

test('和棋只在得分率曲线里折半，开局和回看都以红方为准',()=>{
  assert.equal(expectation([2400,5700,1900]),52.5)
  assert.equal(expectation([1000,8000,1000]),50)
  const opening = trend([[3700,3500,2800]])
  assert.equal(opening.points[0],54.5)
  assert.ok(!opening.line.includes("NaN"))
  assert.equal(opening.jump,0)
})

test('跳转定位变化最大的一手，第一手序号为 1，支持红方得分率下降',()=>{
  const snapshots = [[3500,3000,3500],[3700,3200,3100],[1100,3800,5100],[800,4400,4800]]
  const chart = trend(snapshots)
  assert.deepEqual(chart.points,[50,53,30,30])
  assert.equal(chart.jump,2)
  assert.equal(chart.change,-23)
  assert.equal(chart.coords[0][0],0)
  assert.equal(chart.coords.at(-1)[0],240)
  const undo = trend(snapshots.slice(0,2))
  assert.equal(undo.jump,1)
  assert.equal(undo.change,3)
})

test('人机三条走势共用百分比刻度，截图中的 35% / 10% / 55% 不会混入 0.40 得分',()=>{
  const history = [[4000,3000,3000],[3500,1000,5500],[1250,6250,2500]]
  const split = trend(history,true)
  assert.deepEqual(split.lines,[
    'M0.00 25.20L120.00 27.30L240.00 36.75',
    'M0.00 29.40L120.00 37.80L240.00 15.75',
    'M0.00 29.40L120.00 18.90L240.00 31.50',
  ])
  assert.equal(split.points[1],40)
  const lan = trend(history)
  assert.equal(lan.lines.length,0)
  assert.equal(lan.line,'M0.00 18.90L120.00 25.20L240.00 23.63')
  assert.equal(lan.jump,split.jump)
  assert.equal(lan.change,split.change)
})

test('撤回重走只保留新分支的胜和负数值，极端概率也不越界',()=>{
  const opening = [3333,3334,3333]
  const end = [9998,1,1]
  const line = trend([opening,[0,10000,0],end],true)
  assert.deepEqual(line.lines.map(l=>l.split('L').length),[3,3,3])
  const branch = trend([opening,[0,0,10000]],true)
  assert.ok(branch.lines[2].endsWith('L240.00 0.00'))
  assert.ok(branch.lines[0].endsWith('L240.00 42.00'))
  assert.deepEqual(branch.lines.map(l=>l.split('L').length),[2,2,2])
  assert.ok(trend([opening],true).lines.every(s=>s.startsWith('M0.00 ')&&!s.includes('NaN')))
})
