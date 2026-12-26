import {$, dialog, show, message} from './dialogs.js'

const local = ['127.0.0.1','localhost'].includes(location.hostname)
const desktop = window.chrome?.webview
let pending = false
let timer
let current

const busy = phase => ['checking','downloading','installing'].includes(phase)

function render() {
  const {version,phase,latest,notes,percent,error,details,size} = current
  const labels = {
    local:'本地构建', off:'自动更新已关闭', checking:'正在检查',
    downloading:'正在下载 '+(percent || 0)+'%', installing:'正在校验并安装',
    installed:'已安装 v'+latest, latest:'已是最新版本', failed:'更新未完成'
  }
  const hints = {
    local:'当前构建不使用正式版更新源。',
    off:'本次启动已禁用更新。下次正常打开 EXE 即可恢复。',
    installed:'新版本已经就绪。可以继续对局，重新打开程序后使用新版。',
    downloading:'正在下载 v'+latest+(size ? '（'+(size/1048576).toFixed(1)+' MB）' : '')+'，关闭此面板不会中断下载。',
    installing:'正在验证发布签名和文件内容，并保留当前版本的备份。'
  }
  const badge = $('#update-badge')
  badge.hidden = !version
  badge.dataset.phase = phase
  badge.textContent = ({
    checking:'检查更新…',downloading:'更新 '+(percent || 0)+'%',
    installing:'安装中…',installed:desktop ? '重启生效' : '已更新'
  })[phase] || 'v'+version
  badge.title = '版本与更新 · '+(labels[phase] || '读取失败')
  if (!dialog.open || dialog.dataset.kind !== 'updates') return
  $('#version').textContent = version ? '象棋 v'+version : '象棋'
  $('#update-state').textContent = labels[phase] || '无法读取版本'
  const info = $('#update-info')
  info.textContent = error || details || hints[phase] || '启动时自动检查 GitHub 发布的版本。新版通过校验后自动安装，重启生效。'
  info.classList.toggle('error',!!error || phase === 'failed')
  $('#update-progress').hidden = phase !== 'downloading'
  $('#update-progress').value = percent || 0
  $('#check-update').hidden = ['installed','off','local'].includes(phase)
  $('#check-update').disabled = busy(phase) || pending
  $('#restart').hidden = !desktop || phase !== 'installed'
  const release = $('#release-notes')
  release.hidden = !notes?.length || document.body.classList.contains('coded')
  if (release.hidden || release.dataset.version === (latest || version)) return
  release.dataset.version = latest || version
  release.querySelector('h3').textContent = 'v'+(latest || version)+' 更新说明'
  release.querySelector('ul').replaceChildren(...notes.map(text => {
    const li = document.createElement('li')
    li.textContent = text
    return li
  }))
}

// Only the host checks GitHub. This brief poll reads in-memory status from
// the local executable, including when its dialog has already been closed.
async function refresh(check = false) {
  if (!local || pending) return
  clearTimeout(timer)
  pending = true
  if (check) {
    current = {...current,phase:'checking',error:'',details:''}
    render()
  }
  try {
    const response = await fetch('/update',{
      ...(check ? {method:'POST',headers:{'X-Update-Check':'1'}} : {}),
      signal:AbortSignal.timeout(4000)
    })
    if (!response.ok) throw Error()
    const data = await response.json()
    current = {...data,details:data.message}
  } catch {
    current = {phase:'failed',error:'请通过本机地址打开页面，并确认程序仍在运行。'}
  } finally {
    pending = false
  }
  render()
  if (busy(current.phase)) timer = setTimeout(refresh,700)
}

export function initUpdates() {
  if (!local) return
  $('#update-badge').onclick = updates
  desktop?.addEventListener('message',e => {
    if (e.data === 'restart-error') message('无法核对新版文件，请保留当前程序并检查更新目录。',true)
  })
  refresh()
}

export function updates() {
  if (!local || !show('updates','版本与更新','download',`
    <div class="version-line"><strong id="version">象棋</strong>
      <span id="update-state" role="status">正在读取版本</span>
    </div>
    <progress id="update-progress" aria-label="下载进度" max="100" hidden></progress>
    <p id="update-info" class="dialog-note"></p>
    <section id="release-notes" hidden>
      <h3 class="preference-title"></h3>
      <ul tabindex="0" aria-label="更新说明"></ul>
    </section>
    <div class="dialog-actions">
      <button class="btn" id="back-settings">返回设置</button>
      <button class="btn outline" data-close>关闭</button>
      <button class="btn primary" id="check-update" disabled>检查更新</button>
      <button class="btn primary" id="restart" hidden>立即重启</button>
    </div>`)) return
  $('#back-settings').onclick = () => $('#settings').click()
  $('#check-update').onclick = () => refresh(true)
  $('#restart').onclick = () => {
    if (!desktop || current?.phase !== 'installed') return
    if (!show('restart','重启象棋','reset',`
      <p>重启会关闭本机的所有房间，清空当前棋局并断开其他玩家。你也可以下完这局，下次打开时使用新版。</p>
      <div class="dialog-actions"><button class="btn outline" data-close>稍后</button>
      <button class="btn primary" id="restart-now">确认重启</button></div>`)) return
    $('#restart-now').onclick = () => {
      dialog.close()
      desktop.postMessage('restart')
    }
  }
  if (current) render()
  refresh()
}
