'use strict'
const $ = (id) => document.getElementById(id)
const all = (q) => [...document.querySelectorAll(q)]
const button = (op) => document.querySelector('[data-act="' + op + '"]')
const call = (op, r = {}) => window.harbor(capability, op, r)
const val = (id) => $(id).value.trim()
const number = (id) => (Number.isInteger(+val(id)) ? +val(id) : 0)
const txt = (id, v) => {
  if ($(id).textContent !== v) $(id).textContent = v
}
const paths = {
  bridge: 'M3 7h18l-4-4m4 4-4 4M21 17H3l4-4m-4 4 4 4',
  globe: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M2 12h20M12 2c6 4 6 16 0 20-6-4-6-16 0-20Z',
  folder: 'M2 7V5a2 2 0 0 1 2-2h5l3 4h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V7Zm0 2h20',
  image:
    'M5 3h14q2 0 2 2v14q0 2-2 2H5q-2 0-2-2V5q0-2 2-2ZM3 17l6-6 4 4 2-2 6 6M17 8a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
  api: 'M4 3h16q2 0 2 2v3q0 2-2 2H4q-2 0-2-2V5q0-2 2-2ZM4 14h16q2 0 2 2v3q0 2-2 2H4q-2 0-2-2v-3q0-2 2-2ZM6 6.5h1M6 17.5h1',
  logs: 'M2 12h5l3-9 4 18 3-9h5',
  settings:
    'M2 6h4m6 0h10M2 18h10m6 0h4M12 6a3 3 0 1 1-6 0 3 3 0 1 1 6 0M18 18a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
  rotate: 'M21 4v6h-6m6 0A9 9 0 1 0 20 16',
  down: 'M12 2v19m-7-7 7 7 7-7',
  copy: 'M8 8h13v13H8zM4 16H3V3h13v1',
  info: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 11v6m0-10v.2',
  save: 'M4 3h13l4 4v14H3V3zM8 3v6h8V3M7 21v-7h10v7',
  play: 'M6 3v18l15-9z',
  stop: 'M5 5h14v14H5z',
  pc: 'M3 3h18v14H3zM12 17v4m-5 0h10',
  external: 'M14 3h7v7m0-7L10 14m0-10H4v16h16v-6',
}
function icon(name) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg')
  svg.setAttribute('viewBox', '0 0 24 24')
  const path = document.createElementNS(svg.namespaceURI, 'path')
  path.setAttribute('d', paths[name])
  if (name === 'play' || name === 'stop') path.setAttribute('fill', 'currentColor')
  svg.append(path)
  return svg
}
const nav = all('nav [data-page]'),
  pages = all('section')
const names = nav.map((n) => n.textContent)
const subs = [
  '让指定设备访问这台电脑上的 TCP 服务。',
  '通过自己的 frps 服务器发布一个 HTTP 站点。',
  '在可信局域网内批量传输文件，支持断点续传。',
  '在本机或局域网中使用图像生成与编辑服务。',
  '管理已有项目的启动参数与本机地址。',
  '只保留当前会话的操作和服务状态。',
  '管理窗口行为、配置文件和许可信息。',
]
nav.forEach((b, i) =>
  b.prepend(icon(['bridge', 'globe', 'folder', 'image', 'api', 'logs', 'settings'][i])),
)
all('[data-icon]').forEach((el) => el.prepend(icon(el.dataset.icon)))
all('input[type=number]').forEach((el) => {
  el.min = 1
  el.max = 65535
})
let index = 0,
  S = {},
  C = {},
  N = [],
  other = false,
  busy = false,
  timer,
  lastLogs = '',
  extra,
  anim
function toast(msg) {
  clearTimeout(timer)
  txt('toast', String(msg))
  $('toast').hidden = false
  timer = setTimeout(() => ($('toast').hidden = true), 3800)
}
function change(i) {
  const prev = index
  index = i
  nav.forEach((b, j) => b.classList.toggle('active', j === i))
  $('rail').style.transform = 'translateY(' + nav[i].offsetTop + 'px)'
  txt('title', names[i])
  txt('sub', subs[i])
  document.querySelector('main').scrollTop = 0
  const container = $('pages')
  anim?.cancel()
  if (prev !== i && $('motion').checked) {
    const ghost = pages[prev].cloneNode(true)
    ghost.removeAttribute('id')
    ghost.querySelectorAll('[id]').forEach((el) => el.removeAttribute('id'))
    ghost.inert = true
    ghost.style.cssText = 'position:absolute;inset:0;pointer-events:none'
    container.style.position = 'relative'
    container.append(ghost)
    const fade = ghost.animate(
      [{ opacity: 1 }, { opacity: 0, transform: 'translateY(' + (prev - i > 0 ? 8 : -8) + 'px)' }],
      { duration: 145, fill: 'forwards' },
    )
    fade.onfinish = () => ghost.remove()
    anim = pages[i].animate(
      [
        { opacity: 0, transform: 'translateY(' + (prev - i > 0 ? -10 : 10) + 'px)' },
        { opacity: 1, transform: 'none' },
      ],
      { duration: 255, easing: 'cubic-bezier(.2,.72,.24,1)' },
    )
  }
  pages.forEach((el, j) => (el.hidden = i !== j))
  render()
}
function logs(id, list) {
  $(id).replaceChildren()
  for (const line of list) {
    const row = document.createElement('div'),
      time = document.createElement('time')
    row.className = 'event'
    time.textContent = line.slice(0, 8)
    row.append(time, document.createTextNode(line.slice(10)))
    $(id).append(row)
  }
  if (!list.length) txt(id, '暂无记录')
}
function flow(title, items, detail, action) {
  txt('railTitle', title)
  txt('detail', detail)
  const key = JSON.stringify(items)
  if ($('flow').dataset.current !== key) {
    $('flow').dataset.current = key
    $('flow').replaceChildren()
    for (const [symbol, label, value] of items) {
      const row = document.createElement('div'),
        mark = document.createElement('span'),
        box = document.createElement('div')
      const caption = document.createElement('small'),
        v = document.createElement('strong')
      row.className = 'step'
      mark.append(icon(symbol))
      caption.textContent = label
      v.textContent = value || '未填写'
      box.append(caption, v)
      row.append(mark, box)
      $('flow').append(row)
    }
  }
  $('extra').hidden = !action
  if (action) {
    const [op, name, sym, disabled] = action
    extra = op
    $('extra').disabled = !!disabled
    if ($('extra').textContent !== name) $('extra').replaceChildren(icon(sym), name)
  }
}
function toggle(op, on, start, stop) {
  const b = button(op),
    label = on ? stop : start
  b.classList.toggle('stop', !!on)
  b.classList.toggle('primary', !on)
  if (b.textContent !== label) b.replaceChildren(icon(on ? 'stop' : 'play'), label)
}
const state = (x) => (x ? '已监听' : '未监听')
function render() {
  const active = [S.Bridge, S.FRP, S.Share, S.Image, S.Web && S.API][index]
  let label = active ? '运行中' : '未启动'
  if (index === 1 && S.FRP) label = S.Registered ? '已注册' : '连接中'
  if (index === 4) label = active ? '已监听' : S.Web || S.API ? '部分监听' : '未监听'
  if (index >= 5) label = index === 5 ? (S.Logs || []).length + ' 条' : 'v2.0.0'
  txt('badge', label)
  $('badge').classList.toggle('online', !!active)
  const events = S.Logs || []
  if (JSON.stringify(events) !== lastLogs) {
    lastLogs = JSON.stringify(events)
    logs('recent', events.slice(0, 4))
    logs('allLogs', events)
  }
  if (index === 0) {
    const loop = val('ip') === '127.0.0.1'
    const range = N.find((n) => n.IP === val('ip'))?.Network || '—'
    for (const id of ['ip', 'target', 'local', 'outside']) $(id).disabled = !!S.Bridge
    $('allow').disabled = loop || !!S.Bridge
    button('refresh').disabled = !!S.Bridge
    txt('limit', loop ? '仅本机' : '白名单 · 可选')
    $('allow').placeholder = loop ? '127.0.0.1' : '留空允许 ' + range + ' 内的设备'
    txt(
      'hint',
      loop
        ? '当前入口只接受本机连接。选择局域网 IP 可开放给同一子网。'
        : '仅在受信任的网络上开放服务。填写一个 IPv4 地址可限制访客。',
    )
    toggle('bridge', S.Bridge, '启动转发', '停止转发')
    flow(
      '连接路径',
      [
        ['globe', '访问入口', val('ip') + ':' + val('outside')],
        ['bridge', '允许来源', loop ? '仅本机' : val('allow') || range],
        ['pc', '目标服务', val('target') + ':' + val('local')],
      ],
      S.Bridge
        ? '当前连接  ' + S.Active + '   ·   累计  ' + S.Total
        : '启动前请确保目标端口已有服务在监听。',
    )
  }
  if (index === 1) {
    toggle('frp', S.FRP, '启动穿透', '停止穿透')
    button('restore').disabled = !S.Backup
    $('auto').checked = !!S.Auto
    $('frpNotice').replaceChildren(
      icon('info'),
      other
        ? '检测到其他 FRP 客户端。启动穿透前请先退出旧客户端。'
        : '导出的 TOML 包含明文令牌，请保存在共享目录之外。',
    )
    flow(
      '代理路径',
      [
        ['globe', '访问域名', val('domains')],
        ['bridge', 'FRP 服务器', val('server') ? val('server') + ':' + val('port') : '未设置'],
        ['pc', '本地服务', val('host') + ':' + val('proxyPort')],
      ],
      S.Registered ? '已向服务器注册代理。' : '填写服务器信息，或导入已有的 frpc.toml。',
      ['guide', '服务端部署指南', 'info'],
    )
  }
  if (index === 2) {
    const f = S.File || {},
      url = f.URLs?.[0]
    toggle('share', S.Share, '启动共享', '停止共享')
    $('guest').checked = !!f.Upload
    $('guest').disabled = !S.Share
    txt('guestState', f.Upload ? '允许上传' : '仅下载')
    button('transfer').disabled = !S.Share
    button('pickShare').disabled = $('sharePort').disabled = !!S.Share
    button('receive').textContent = S.Receiving ? '暂停接收' : '开始接收'
    $('receiveURL').disabled = !!S.Receiving
    flow(
      '共享信息',
      [
        ['globe', '访客地址', url || (S.Share ? '暂无局域网地址' : '启动后生成')],
        ['folder', '传输方式', 'HTTP  /  8 MiB 分块'],
        ['pc', '本机管理', '127.0.0.1:' + val('sharePort')],
      ],
      S.Share ? '活动传输  ' + f.Active : '启动后打开传输页，可添加多个文件或文件夹。',
      ['copyShare', '复制访客地址', 'copy', !url],
    )
  }
  if (index === 3) {
    const g = S.Gallery || {}
    toggle('image', S.Image, '启动工作台', '停止工作台')
    $('lan').disabled = !!S.Image
    button('panel').disabled = button('gallery').disabled = !S.Image
    txt('keyState', !S.Image ? '启动后可配置' : g.Ready ? '已配置' : '尚未配置')
    flow(
      '画廊地址',
      [
        ['image', '当前模型', g.Model || '启动后读取'],
        ['pc', '本机画廊', '127.0.0.1:7867'],
        ['globe', '访客入口', g.LAN || '未开放'],
      ],
      '管理页面仅限本机访问。可在其中更换访问码。',
      ['copyImage', '复制访客地址', 'copy', !g.LAN],
    )
  }
  if (index === 4) {
    const dirty = C.API !== number('api') || C.Web !== number('web') || C.Project !== val('project')
    txt('apiUrl', 'http://127.0.0.1:' + val('api') + '/v1')
    txt('webUrl', 'http://127.0.0.1:' + val('web') + '/')
    button('launch').disabled = dirty || S.Web || S.API || !S.Project
    button('web').disabled = dirty || !S.Web
    flow(
      '本机状态',
      [
        ['folder', 'ChatGPT2API', S.Project ? '已找到项目' : '未选择项目'],
        ['api', '后端 API', C.API + ' · ' + state(S.API)],
        ['pc', '管理页面', C.Web + ' · ' + state(S.Web)],
      ],
      dirty ? '更改尚未保存，右侧显示上次保存的端口。' : '仅检查端口监听状态，不读取项目登录信息。',
      ['check', '重新检查', 'rotate'],
    )
  }
  if (index >= 5)
    flow(
      '服务概览',
      [
        ['bridge', '网络服务', [S.Bridge, S.FRP, S.Share].filter(Boolean).length + ' / 3 运行中'],
        ['image', '图像工作台', S.Image ? '运行中' : '未启动'],
        ['api', '本机 API', state(S.API)],
      ],
      '栖港只管理由本次启动的服务，不会结束其他客户端。',
    )
}
function networks(list, ip, target) {
  N = list
  for (const [id, chosen] of [
    ['ip', ip],
    ['target', target],
  ]) {
    $(id).replaceChildren(...N.map((n) => new Option(n.IP + '  ·  ' + n.Name, n.IP)))
    $(id).value = N.some((n) => n.IP === chosen) ? chosen : '127.0.0.1'
  }
  txt('net', N[1]?.IP || '仅本机')
}
function fill(f) {
  for (const [id, k] of Object.entries({
    server: 'Server',
    port: 'Port',
    token: 'Token',
    name: 'Name',
    host: 'Host',
    proxyPort: 'Local',
    domains: 'Domains',
  }))
    $(id).value = f[k]
}
async function copy(value) {
  const el = document.createElement('textarea')
  el.value = value
  el.style.cssText = 'position:fixed;left:-10000px'
  document.body.append(el)
  el.select()
  const ok = document.execCommand('copy')
  el.remove()
  if (!ok) await navigator.clipboard.writeText(value)
  toast('已复制到剪贴板')
}
async function execute(op) {
  if (busy) return
  busy = true
  try {
    const F = {
      Server: val('server'),
      Port: number('port'),
      Token: $('token').value,
      Name: val('name'),
      Host: val('host'),
      Local: number('proxyPort'),
      Domains: val('domains'),
    }
    const draft = {
      ...C,
      Bridge: {
        IP: val('ip'),
        TargetIP: val('target'),
        Allow: val('ip') === '127.0.0.1' ? '' : val('allow'),
        Local: number('local'),
        Outside: number('outside'),
      },
      Share: val('shareDir'),
      SharePort: number('sharePort'),
      Web: number('web'),
      API: number('api'),
      Project: val('project'),
      Motion: $('motion').checked,
      Tray: $('tray').checked,
    }
    switch (op) {
      case 'pickShare':
      case 'pickAPI': {
        const p = await call('pick')
        if (p) $(op === 'pickAPI' ? 'project' : 'shareDir').value = p
        break
      }
      case 'copyBridge':
        return await copy(val('ip') + ':' + val('outside'))
      case 'copyShare':
        return await copy(S.File.URLs[0])
      case 'copyImage':
        return await copy('http://' + S.Gallery.LAN + '/')
      case 'copyAPI':
        return await copy($('apiUrl').textContent)
      case 'refresh':
        networks(await call('networks'), val('ip'), val('target'))
        break
      case 'resetAPI':
        $('api').value = 38650
        $('web').value = 38651
        break
      case 'import':
        $('toml').click()
        break
      case 'importFile': {
        const file = $('toml').files[0]
        if (!file) return
        if (file.size > 262144) throw Error('配置不能超过 256 KiB')
        fill(await call('import', { Text: await file.text() }))
        toast('已导入草稿，请确认并保存')
        break
      }
      case 'check':
        break
      default: {
        const response = await call(op, {
          C: draft,
          F,
          On: op === 'image' ? $('lan').checked : !!$(op)?.checked,
          Text: val('receiveURL'),
        })
        if (response?.Server) fill(response)
        if (op === 'api') {
          Object.assign(C, { Web: draft.Web, API: draft.API, Project: draft.Project })
          toast('设置已保存')
        }
        if (op === 'saveFrp' || op === 'restore') toast('配置已校验并保存')
        if (op === 'prefs') document.body.classList.toggle('motionOff', !draft.Motion)
      }
    }
  } catch (e) {
    toast(e)
  } finally {
    if (op === 'importFile') $('toml').value = ''
    busy = false
    await update()
  }
}
async function update() {
  if (busy) return
  try {
    S = await call('status')
    render()
  } catch (e) {
    toast(e)
  }
}
async function init() {
  const data = await call('init')
  C = data.C
  S = data.S
  other = data.Other
  networks(data.N, C.Bridge.IP, C.Bridge.TargetIP)
  for (const [key, v] of Object.entries({
    outside: C.Bridge.Outside,
    local: C.Bridge.Local,
    allow: C.Bridge.Allow,
    shareDir: C.Share,
    sharePort: C.SharePort,
    api: C.API,
    web: C.Web,
    project: C.Project,
  }))
    $(key).value = v
  fill(data.F)
  $('motion').checked = C.Motion
  $('tray').checked = C.Tray
  document.body.classList.toggle('motionOff', !C.Motion)
  all('[data-act]').forEach((b) => (b.onclick = () => execute(b.dataset.act)))
  all('[data-page]').forEach((b) => (b.onclick = () => change(+b.dataset.page)))
  $('extra').onclick = () => execute(extra)
  $('toml').onchange = () => execute('importFile')
  for (const id of ['auto', 'guest', 'motion', 'tray'])
    $(id).onchange = () => execute(['motion', 'tray'].includes(id) ? 'prefs' : id)
  for (const id of ['ip', 'target'])
    $(id).onchange = () => {
      if (val('ip') === val('target') && number('outside') === number('local')) {
        const p = number('local')
        $('outside').value = p === 65535 ? p - 1 : p + 1
        toast('已调整入口端口，避免与目标冲突')
      }
      render()
    }
  document.oninput = (e) => {
    if (e.target.type !== 'checkbox') render()
  }
  window.onresize = () => change(index)
  change(0)
  await call('ready')
  setInterval(update, 2000)
}
window.addEventListener('dragover', (e) => e.preventDefault())
window.addEventListener('drop', (e) => e.preventDefault())
init().catch((e) => toast('无法初始化：' + e))
