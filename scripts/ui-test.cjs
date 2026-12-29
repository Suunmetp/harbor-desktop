// Run the embedded UI against an isolated fixture without starting any service.
const { chromium } = require('playwright-core')
const fs = require('node:fs'),
  assert = require('node:assert/strict')
const path = require('node:path')
const text = (p) => fs.readFileSync(p, 'utf8')
const html = text('ui/index.html')
  .replace('__CSS__', () =>
    text('ui/style.css').replace(
      '__FONT__',
      fs.readFileSync('assets/HarborUI-Bold.otf').toString('base64'),
    ),
  )
  .replace('__CAPABILITY__', 'test')
  .replace('__SCRIPT__', () => text('ui/app.js'))
const S = { Logs: ['09:41:00  工作台已就绪'], File: {}, Gallery: {}, Active: 0, Total: 0 }
const init = {
  C: {
    Bridge: { IP: '127.0.0.1', TargetIP: '127.0.0.1', Local: 8080, Outside: 8081, Allow: '' },
    Share: 'D:\\Harbor\\Shared',
    SharePort: 8787,
    Web: 38651,
    API: 38650,
    Project: '',
    Motion: true,
    Tray: true,
  },
  F: { Server: '', Port: 7000, Name: 'web', Host: '127.0.0.1', Local: 8080, Domains: '', Token: '' },
  S,
  Other: false,
  N: [{ IP: '127.0.0.1', Name: '仅本机', Network: '127.0.0.0/8' }],
}
async function run() {
  const web = await chromium.launch({ executablePath: process.env.CHROME_PATH })
  const output = process.argv[2]
  if (output) fs.mkdirSync(output, { recursive: true })
  try {
    const page = await web.newPage({ viewport: { width: 1120, height: 730 }, locale: 'zh-CN' })
    const errors = []
    page.on('pageerror', (e) => errors.push(String(e)))
    await page.exposeFunction('harbor', async (key, op, r) => {
      assert.equal(key, 'test')
      if (op === 'bridge') {
        assert.equal(r.C.Bridge.Outside, 8081)
        S.Bridge = !S.Bridge
      }
      if (op === 'init') return init
      if (op === 'status') return S
    })
    await page.setContent(html)
    await page.waitForSelector('nav .active', { timeout: 5000 })
    for (let i = 0; i < 7; i++) {
      await page.locator('nav [data-page="' + i + '"]').click()
      await page.waitForTimeout(370)
      assert.equal(await page.locator('section:visible').count(), 1)
      assert.equal(await page.locator('#toast:visible').count(), 0)
      assert.equal(await page.locator('main').evaluate((e) => e.scrollWidth > e.clientWidth), false)
      if (output) await page.screenshot({ path: path.join(output, i + '.png') })
    }
    await page.locator('nav [data-page="0"]').click()
    await page.locator('[data-act=bridge]').click()
    await page.getByText('停止转发', { exact: true }).waitFor({ timeout: 3000 })
    await page.locator('[data-act=bridge]').click()
    await page.getByText('启动转发', { exact: true }).waitFor({ timeout: 3000 })
    assert.deepEqual(errors, [])
    console.log('PASS: seven pages, navigation, bridge form and start/stop rendering (fixture)')
  } finally {
    await web.close()
  }
}
run().catch((e) => {
  console.error(e)
  process.exitCode = 1
})
