import {heldOutGames, openingTest, winBands} from './odds-audit.js'

// Basis points, always in Red / draw / Black order. The expected score
// remains a separate summary and drives the review shortcut in both modes.
export const expectation = ([red,draw]) => (red+draw/2)/100

// Purely descriptive. These independent test counts do not feed the model.
export function auditSample(values, at) {
  if (at===0) return {count:heldOutGames,results:openingTest}
  const side = values[0]>=values[2] ? 0 : 2
  const bin = Math.min(9,Math.floor(values[side]/1000))
  const [count,wins] = winBands[bin]
  return {side,low:bin*10,high:bin*10+10,count,wins}
}

export function percentages(values) {
  const rounded = values.map(n => Math.floor(n/100))
  const order = [0,1,2].sort((a,b) => values[b]%100-values[a]%100)
  const rest = 100-rounded.reduce((sum,n) => sum+n,0)
  for (let i=0; i<rest; i++) rounded[order[i]]++
  return rounded.map(n => n===0 ? '<1%' : n===100 ? '>99%' : n+'%')
}

// The largest absolute one-move change is a review shortcut, not a verdict
// that a mistake was made. Terminal results aren't appended to this line.
function path(coords) {
  return coords.map(([x,y],i) => (i?'L':'M')+x.toFixed(2)+' '+y.toFixed(2)).join('')
}

export function trend(chances,split=false) {
  const points = chances.map(expectation)
  let jump=0, change=0
  const coords = points.map((v,i) => {
    const delta = i ? v-points[i-1] : 0
    if (Math.abs(delta) > Math.abs(change)) {
      change = delta
      jump = i
    }
    return [240*i/Math.max(1,points.length-1),42*(1-v/100)]
  })
  // All outcomes share the same fixed 0–100% scale. Never rescale a
  // single series or derive a win probability from the rounded labels.
  const lines = split ? [0,1,2].map(k => path(chances.map((values,i) =>
    [coords[i][0],42*(1-values[k]/10000)]))) : []
  return {points,coords,line:split ? '' : path(coords),lines,jump,change}
}
