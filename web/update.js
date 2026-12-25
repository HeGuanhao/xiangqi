import {$, dialog, show} from './dialogs.js'

export function updates() {
  if (!show('updates','版本与更新','download',`
    <div class="version-line"><strong id="version">轻表</strong>
      <span id="update-state" role="status">正在读取版本</span>
    </div>
    <progress id="update-progress" aria-label="下载进度" max="100" hidden></progress>
    <p id="update-info" class="dialog-note"></p>
    <section id="release-notes" hidden>
      <h3 class="preference-title"></h3>
      <ul></ul>
    </section>
    <div class="dialog-actions">
      <button class="btn" id="back-settings">返回设置</button>
      <button class="btn outline" data-close>关闭</button>
      <button class="btn primary" id="check-update" disabled>检查更新</button>
    </div>`)) return
  const button = $('#check-update')
  const info = $('#update-info')
  const state = $('#update-state')
  const progress = $('#update-progress')
  const release = $('#release-notes')
  const active = () => button.isConnected && dialog.open
  $('#back-settings').onclick = () => $('#settings').click()
  let notesFor = ''

  async function refresh(check = false) {
    if (!active()) return
    button.disabled = true
    if (check) state.textContent = '正在检查'
    try {
      const response = await fetch('/update',{
        ...(check ? {method:'POST',headers:{'X-Update-Check':'1'}} : {}),
        signal:AbortSignal.timeout(4000)
      })
      if (!response.ok) throw Error()
      const {version,phase,latest,notes,percent,message} = await response.json()
      if (!active()) return
      const busy = ['checking','downloading','installing'].includes(phase)
      const labels = {
        local:'本地构建', off:'自动更新已关闭', checking:'正在检查',
        downloading:'正在下载 '+(percent || 0)+'%', installing:'正在校验并安装',
        installed:'已安装 v'+latest, latest:'已是最新版本', failed:'更新未完成'
      }
      const hints = {
        local:'当前构建不使用官方更新源。',
        off:'本次启动已禁用更新。如需恢复，请不带 -update=false 参数重新打开程序。',
        installed:'下次打开 EXE 时使用新版。本次服务将继续运行，关闭程序会清空当前数据。',
        downloading:'正在下载 v'+latest+'。可以关闭此窗口，当前操作不会中断。'
      }
      $('#version').textContent = '轻表 v'+version
      state.textContent = labels[phase]
      info.textContent = message || hints[phase] || '启动后自动检查 GitHub 发布的版本。新版通过签名校验后自动安装，下次打开生效。'
      info.classList.toggle('error',phase === 'failed')
      progress.hidden = phase !== 'downloading'
      progress.value = percent || 0
      button.hidden = ['installed','local','off'].includes(phase)
      button.disabled = busy
      if (notesFor !== (latest || version)) {
        notesFor = latest || version
        release.hidden = !notes?.length || document.body.classList.contains('coded')
        release.querySelector('h3').textContent = 'v'+notesFor+' 更新说明'
        release.querySelector('ul').replaceChildren(...notes.map(text => {
          const li = document.createElement('li')
          li.textContent = text
          return li
        }))
      }
      // Only poll local in-memory state while this dialog is open.
      if (busy) setTimeout(refresh,750)
    } catch {
      if (!active()) return
      state.textContent = '无法读取版本'
      info.textContent = '请通过主机的本机地址打开页面，并确认程序仍在运行。'
      progress.hidden = true
      button.disabled = false
    }
  }
  button.onclick = () => refresh(true)
  refresh()
}
