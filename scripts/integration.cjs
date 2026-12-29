const fs = require('fs'),
  path = require('path'),
  http = require('http'),
  assert = require('node:assert/strict'),
  cp = require('child_process'),
  crypto = require('crypto'),
  { once } = require('events')
const engine = path.resolve(process.argv[2] || 'release/Harbor.exe'),
  tmp = fs.mkdtempSync(path.join(require('os').tmpdir(), 'harbor-it-')),
  env = { ...process.env, LOCALAPPDATA: tmp, HARBOR_RECEIVE: tmp },
  opts = { env, windowsHide: true }
const wait = (ms) => new Promise((done) => setTimeout(done, ms))
async function start(args, url) {
  let p = cp.spawn(engine, args, opts)
  p.stdout.resume()
  p.stderr.resume()
  for (let i = 0; i < 60; i++) {
    await wait(100)
    if (p.exitCode !== null) throw Error('engine exited ' + p.exitCode)
    try {
      let r = await fetch(url, { signal: AbortSignal.timeout(800) })
      await r.text()
      if (r.ok) return p
    } catch {}
  }
  p.kill()
  throw Error('engine timeout')
}
async function stop(p) {
  if (!p || p.exitCode !== null) return
  let done = once(p, 'exit')
  p.kill()
  await done
}
async function files() {
  const home = 'http://127.0.0.1:28975',
    args = [
      'share',
      '-local',
      '-read-only',
      '-no-open',
      '-port',
      '28975',
      '-dir',
      path.join(tmp, '测试 Shared'),
    ]
  let p = await start(args, home)
  const block = 8 * 1024 * 1024,
    bytes = crypto.randomBytes(block * 2 + 579),
    sum = (b) => crypto.createHash('sha256').update(b).digest('hex')
  async function post(url, body) {
    let r = await fetch(home + url, { method: 'POST', headers: { 'X-Ferry': '1', Origin: home }, body })
    assert.equal(r.status, 200)
    return r
  }
  async function send(off, probe = false) {
    return (
      await post(
        '/upload?path=' +
          encodeURIComponent('测试/hello.bin') +
          '&size=' +
          bytes.length +
          '&stamp=56000&off=' +
          off +
          (probe ? '&probe=1' : ''),
        probe ? Buffer.alloc(0) : bytes.subarray(off, off + block),
      )
    ).json()
  }
  try {
    assert.equal((await (await fetch(home + '/info')).json()).upload, false)
    assert.equal(await (await post('/toggle?on=1')).json(), true)
    assert.equal((await send(0)).next, block)
    await stop(p)
    p = await start(args, home)
    let state = await send(0, true)
    assert.equal(state.next, block)
    assert.equal((await send(block)).next, 2 * block)
    assert((await send(2 * block)).done)
    let list = await (await fetch(home + '/files')).json(),
      id = list[0].id
    assert.equal(list.length, 1)
    let range = await fetch(home + '/d/' + id, { headers: { Range: 'bytes=' + block + '-' } })
    assert.equal(range.status, 206)
    let rest = Buffer.from(await range.arrayBuffer())
    assert.equal(sum(rest), sum(bytes.subarray(block)))
    assert.equal(sum(fs.readFileSync(path.join(tmp, '测试 Shared/测试/hello.bin'))), sum(bytes))
    console.log(
      'PASS ' +
        bytes.length +
        ' bytes, stop after ' +
        block +
        ', resume after restart, range HTTP 206, SHA-256 ' +
        sum(bytes),
    )
    let zip = Buffer.from(
      await (await post('/zip', new URLSearchParams({ ids: JSON.stringify([id]) }))).arrayBuffer(),
    )
    assert.equal(zip.readUInt32LE(0), 0x04034b50)
    let run = cp.spawnSync(engine, ['receive', home], { ...opts, timeout: 12000 })
    assert.equal(run.status, 0)
    assert.equal(sum(fs.readFileSync(path.join(tmp, 'Received/测试/hello.bin'))), sum(bytes))
    console.log('PASS visitor toggle, ZIP ' + zip.length + ' bytes, batch download, exact match')
  } finally {
    await stop(p)
  }
}
async function images() {
  const admin = 'http://127.0.0.1:7866',
    local = 'http://127.0.0.1:7867',
    model = 'gpt-image-2',
    calls = []
  const { chromium } = require('playwright-core')
  let web = await chromium.launch({
    executablePath: process.env.CHROME_PATH,
    args: ['--no-proxy-server'],
  })
  let p, server
  try {
    let pg = await web.newPage({
      locale: 'zh-CN',
      viewport: { width: 390, height: 844 },
      isMobile: true,
      hasTouch: true,
    })
    pg.setDefaultTimeout(10000)
    await pg.route('**/*', (route) =>
      route
        .request()
        .url()
        .startsWith(local + '/')
        ? route.continue()
        : route.abort(),
    )
    const png = await pg.evaluate(() => {
      let c = document.createElement('canvas')
      c.width = c.height = 256
      let g = c.getContext('2d')
      g.fillStyle = '#0a84ff'
      g.fillRect(0, 0, 256, 256)
      return c.toDataURL().split(',')[1]
    })
    server = http.createServer(async (req, res) => {
      let body = []
      for await (let chunk of req) body.push(chunk)
      assert(Buffer.concat(body).toString().includes(model))
      calls.push(req.url)
      res.setHeader('Content-Type', 'application/json')
      res.end(JSON.stringify({ created: Math.floor(Date.now() / 1000), data: [{ b64_json: png }] }))
    })
    await new Promise((r) => server.listen(0, '127.0.0.1', r))
    p = await start(['--quiet', '--local'], admin)
    async function panel(action, body = {}) {
      const resp = await fetch(admin + '/' + action, {
        method: 'POST',
        headers: { Origin: admin, 'X-Panel': '1', 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      })
      assert.equal(resp.status, 200)
      return resp.json()
    }
    let state = await panel('info')
    assert.equal(state.lan, '')
    assert.equal(state.ready, false)
    let fake = 'dummy-test-only'
    await panel('save', {
      Base: 'http://127.0.0.1:' + server.address().port + '/v1',
      Key: fake,
      Model: model,
    })
    assert(!fs.readFileSync(path.join(tmp, 'HarborGo', 'gallery', 'config.bin')).includes(fake))
    assert((await panel('info')).ready)
    await pg.goto(local)
    let field = pg.locator('[contenteditable=true]').first()
    await field.waitFor()
    await field.fill('local mock')
    await pg.locator('button[aria-label="生成图像"]').last().click()
    await pg.waitForFunction(() =>
      Array.from(document.images).some((i) => i.naturalWidth === 256 && i.naturalHeight === 256),
    )
    assert(calls.includes('/v1/images/generations'))
    console.log('PASS rendered mobile gallery, browser -> loopback mock generation -> 256 x 256 preview')
    assert(
      await pg.evaluate(
        async ({ png, model }) => {
          let f = new FormData()
          f.append('model', model)
          f.append('image[]', await (await fetch('data:image/png;base64,' + png)).blob(), 'test.png')
          f.append('prompt', 'test')
          let r = await fetch('/api-proxy/images/edits', { method: 'POST', body: f })
          return r.ok && (await r.json()).data[0].b64_json === png
        },
        { png, model },
      ),
    )
    assert(calls.includes('/v1/images/edits'))
    await panel('clear')
    console.log('PASS multipart edits, isolated test config cleared; no external requests')
  } finally {
    await stop(p)
    if (server) server.close()
    await web.close()
  }
}
;(async () => {
  try {
    await files()
    await images()
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true, maxRetries: 4 })
  }
})().catch((e) => {
  console.error(e)
  process.exitCode = 1
})
