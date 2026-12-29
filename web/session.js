// The token is per tab. It is never part of an invitation or the URL.
const token = sessionStorage.getItem('player') || Array.from(crypto.getRandomValues(new Uint8Array(16)),
  n => n.toString(16).padStart(2,'0')).join('')
sessionStorage.setItem('player',token)

async function post(command, signal) {
  const response = await fetch('/api',{
    method: 'POST',
    headers: {'Content-Type':'application/json', 'X-Player':token},
    body: JSON.stringify(command),
    signal,
  })
  if (response.status === 204) return null
  const data = await response.json()
  if (!response.ok) {
    const error = new Error(data.error || '操作失败')
    error.status = response.status
    throw error
  }
  data.history ||= []
  data.legal ||= []
  data.chances ||= []
  return data
}

export class Session {
  constructor(update, sync, expired) {
    this.update = update
    this.sync = sync
    this.expired = expired
    this.busy = false
    this.state = null
    this.failures = 0
  }

  receive(data) {
    this.failures = 0
    this.sync(true)
    if (!data) return
    const prev = this.state
    this.state = data
    sessionStorage.setItem('room',data.room)
    this.update(data,prev)
  }

  stopPoll() {
    clearTimeout(this.timer)
    this.poll?.abort()
    this.poll = null
  }

  // Read-only, unlike send(). Don't interrupt a poll or apply this
  // snapshot if a real move or a room change overtakes the analysis.
  async advice(signal) {
    const {room, version} = this.state
    const data = await post({action:'coach', room, version},signal)
    if (this.state?.room === room && this.state.version === version) return data.advice
  }

  // A single outstanding long poll per tab. On each foreground command we
  // cancel it, then resume from the version returned by the server.
  async listen() {
    const current = this.state
    if (this.busy || !current || current.closed) return
    this.stopPoll()
    const controller = new AbortController()
    this.poll = controller
    const timeout = setTimeout(() => controller.abort(),22500)
    try {
      const data = await post({action:'wait', room:current.room,
        version:current.version, seen:current.sequence}, controller.signal)
      if (this.poll === controller) this.receive(data)
    } catch (error) {
      if (this.poll !== controller) return
      if ([403,404].includes(error.status)) {
        this.poll = null
        this.expired()
        return
      }
      this.failures++
      this.sync(false)
    } finally {
      clearTimeout(timeout)
    }
    if (this.poll === controller) {
      this.poll = null
      const delay = this.failures ? Math.min(8000, 500 * 2 ** Math.min(4,this.failures)) : 0
      this.timer = setTimeout(() => this.listen(),delay)
    }
  }

  async send(action, options = {}) {
    if (this.busy) return false
    this.busy = true
    this.stopPoll()
    const current = this.state
    const cmd = {action, room:current?.room, version:current?.version, ...options}
    if (action === 'create' || action === 'join') cmd.previous = current?.room
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(),8500)
    try {
      const data = await post(cmd,controller.signal)
      this.receive(data)
      return true
    } catch (e) {
      if (!e.status) {
        this.sync(false)
        throw new Error('未能连接到服务，请确认主机仍在运行')
      }
      throw e
    } finally {
      clearTimeout(timeout)
      this.busy = false
      this.listen()
    }
  }
}
