// Keep stable lesson IDs rather than ordinals so adding a new lesson later
// cannot turn an old completion into credit for a different one.
export class StudyProgress {
  constructor(lessons,stored) {
    this.lessons = lessons
    let data
    try { data = JSON.parse(stored) } catch {}
    const known = values => new Set(lessons.map(l => l.id).filter(id => Array.isArray(values) && values.includes(id)))
    this.done = known(data?.done)
    this.review = known(data?.review)
    const at = lessons.findIndex(l => l.id === data?.id)
    this.id = lessons[at < 0 ? 0 : at].id
    this.step = at >= 0 && Number.isInteger(data.step) && data.step >= 0 && data.step < lessons[at].steps.length ? data.step : 0
    this.assisted = this.step > 0 && data.assisted === true
  }

  next(id) {
    const current = this.lessons.findIndex(l => l.id === id)
    return this.lessons[current+1] || this.lessons.find(l => !this.done.has(l.id))
  }

  start(id,step=0) {
    if (step === 0 || id !== this.id) this.assisted = false
    this.id = id
    this.step = step
  }

  finish(id,step) {
    const lesson = this.lessons.find(l => l.id === id)
    if (step+1 < lesson.steps.length) {
      this.start(id,step+1)
      return
    }
    this.done.add(id)
    // Work through the entire lesson without an error or a demonstrated
    // answer to clear the optional "再练" flag.
    if (!this.assisted) this.review.delete(id)
    this.start(this.next(id)?.id || id)
  }

  mark(id) {
    this.assisted = true
    this.review.add(id)
  }

  serialize() {
    return JSON.stringify({id:this.id, step:this.step, assisted:this.assisted, done:[...this.done], review:[...this.review]})
  }
}
