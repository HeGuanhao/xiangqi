// The cover is a self-contained, filterable example sheet. It never reads
// from the game or from any files on the user's machine.
const columns = ['序号','任务名称','模块','负责人','开始日期','截止日期','进度','状态']
const data = [
  ['需求清单整理','需求管理','林旭',-12,-10,100],
  ['版本范围确认','项目管理','陈一帆',-10,-8,100],
  ['数据口径核对','数据分析','许文',-10,-6,100],
  ['交互方案评审','产品设计','周宁',-8,-5,100],
  ['接口文档更新','基础服务','吴晨',-6,0,85],
  ['报表字段配置','数据分析','许文',-5,1,75],
  ['权限配置调整','基础服务','吴晨',-4,1,60],
  ['列表样式优化','产品设计','周宁',-4,2,65],
  ['测试用例补充','质量保障','李敏',-3,2,45],
  ['数据导出联调','数据分析','林旭',-1,4,30],
  ['使用手册修订','项目管理','陈一帆',0,4,20],
  ['回归测试','质量保障','李敏',3,6,0],
  ['发布计划评审','项目管理','陈一帆',6,7,0],
  ['版本验收','需求管理','林旭',7,8,0],
]

function date(offset) {
  const d = new Date()
  d.setDate(d.getDate()+offset)
  return [d.getFullYear(),d.getMonth()+1,d.getDate()].map(n => String(n).padStart(2,'0')).join('/')
}

// The optional wide layout puts ten sample tasks alongside the ten ranks.
// Keep these columns outside .cell so they never accept clicks or drags.
export function addTaskColumns(grid) {
  const items = data.filter(row => row[5] < 100)
  const labels = ['任务名称','模块','负责人','截止日期','进度','状态']
  grid.querySelectorAll('.grid-row').forEach((row,i) => {
    const [name,area,owner,,end,pct] = items[i-1] || []
    const cells = i ? [name,area,owner,date(end),pct+'%',pct ? '进行中' : '未开始'] : labels
    const columns = document.createElement('div')
    columns.className = 'task-columns'
    for (const value of cells) {
      const cell = document.createElement('span')
      cell.textContent = value
      columns.append(cell)
    }
    row.firstElementChild.after(columns)
  })
}

export function initTasks() {
  const filter = document.querySelector('#filter')
  const query = document.querySelector('#task-query')
  const table = document.querySelector('#tasks')
  const collate = new Intl.Collator('zh-CN',{numeric:true})
  let sort = 0, direction = 1
  const header = table.createTHead().insertRow()
  const body = table.createTBody()
  columns.forEach((text,i) => {
    const th = document.createElement('th')
    th.scope = 'col'
    const btn = document.createElement('button')
    btn.textContent = text
    btn.title = '按'+text+'排序'
    btn.onclick = () => {
      direction = sort === i ? -direction : 1
      sort = i
      render()
    }
    th.append(btn)
    header.append(th)
  })
  let rows
  function render() {
    const open = filter.getAttribute('aria-pressed') === 'true'
    const term = query.value.trim().toLowerCase()
    rows = data.map(([name,area,owner,a,b,pct],i) => [
      i+1,name,area,owner,date(a),date(b),pct+'%',pct === 100 ? '已完成' : pct ? '进行中' : '未开始',
    ]).filter(row => (!open || row[7] !== '已完成') && row.slice(1,4).some(v => v.toLowerCase().includes(term)))
    rows.sort((a,b) => direction*collate.compare(a[sort],b[sort]))
    for (const cell of header.cells) {
      if (cell.cellIndex === sort) cell.setAttribute('aria-sort',direction === 1 ? 'ascending' : 'descending')
      else cell.removeAttribute('aria-sort')
    }
    body.innerHTML = rows.map(row => {
      const cells = row.map((value,i) => {
        if (i === 6) value = '<progress max="100" value="'+parseInt(value,10)+'"></progress>'+value
        if (i === 7) {
          const cls = value === '已完成' ? 'done' : value === '进行中' ? 'doing' : ''
          value = '<span class="label '+cls+'">'+value+'</span>'
        }
        return '<td>'+value+'</td>'
      })
      return '<tr>'+cells.join('')+'</tr>'
    }).join('') || '<tr><td colspan="8" class="no-results">没有符合条件的任务</td></tr>'
    document.querySelector('#task-count').textContent = '共 '+rows.length+' 条'
    document.querySelector('#export').disabled = !rows.length
  }
  query.oninput = render
  filter.onclick = () => {
    filter.setAttribute('aria-pressed',String(filter.getAttribute('aria-pressed') !== 'true'))
    render()
  }
  document.querySelector('#export').onclick = () => {
    const text = [columns,...rows].map(row => row.join(',')).join('\r\n')
    const url = URL.createObjectURL(new Blob(['\ufeff',text],{type:'text/csv;charset=utf-8'}))
    const a = document.createElement('a')
    a.href = url
    a.download = '任务清单.csv'
    a.click()
    setTimeout(() => URL.revokeObjectURL(url),2000)
  }
  render()
}
