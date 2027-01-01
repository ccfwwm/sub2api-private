/* Run against a local Vite dist only, e.g. NODE_PATH=/tmp/bench/node_modules CHROME_PATH=... node tools/measure_web.cjs dist 20 weak
 * Add guest-home, guest-login or guest-register to compare a single public entry point.
 * Append motion to measure the auto-rotating WebGL experience including delayed textures.
 * Use slow-style or missing-style to exercise the standalone boot screen. */
const { chromium } = require('playwright-core')
const fs = require('node:fs')
const http = require('node:http')
const path = require('node:path')
const zlib = require('node:zlib')
const [directory, repetitions = '1', profile = 'desktop', scenario = 'normal'] = process.argv.slice(2)
const dir = path.resolve(directory)
const hk = profile === 'hk'
const weak = profile === 'weak' || hk
const mobile = weak || profile === 'mobile'
const settings = {
  api_base_url: '', custom_endpoints: [], hide_ccs_import_button: false, site_name: 'Benchmark', version: '1.0.0', registration_enabled: false, backend_mode_enabled: false,
  password_reset_enabled: false, login_agreement_enabled: false, turnstile_enabled: false, tencent_captcha_enabled: false,
  aliyun_captcha_enabled: false, passkey_enabled: false, linuxdo_oauth_enabled: false, dingtalk_oauth_enabled: false,
  github_oauth_enabled: false, google_oauth_enabled: false, oidc_oauth_enabled: false, wechat_oauth_enabled: false,
  model_plaza_enabled: true, table_default_page_size: 20, table_page_size_options: [20, 100], custom_menu_items: []
}
const guest = new Map([
  ['guest-home', ['/', 'a[href="/keys"]']],
  ['guest-login', ['/login', '#email:enabled']],
  ['guest-register', ['/register', '#email:enabled']],
]).get(scenario)
const motion = Boolean(guest && process.argv[6] === 'motion')
if (guest) Object.assign(settings, {
  site_name: '词元互联', registration_enabled: true, password_reset_enabled: true, email_verify_enabled: true,
  github_oauth_enabled: true, google_oauth_enabled: true, linuxdo_oauth_enabled: true,
  registration_email_domain_quota_enabled: false, promo_code_enabled: false, invitation_code_enabled: false,
  affiliate_enabled: false, model_plaza_require_auth: false,
})
const fixture = { id: 1, email: 'test@example.invalid', username: 'Fixture', balance: 10, role: 'user', status: 'active', allowed_groups: [] }
const key = { id: 1, name: 'KeyFixture', key: 'fixture', status: 'active', group_id: null, created_at: '2026-01-01T00:00:00Z' }
const usage = { id: 2, model: 'UsageFixture', input_tokens: 10, output_tokens: 1, actual_cost: 0, total_cost: 0, created_at: key.created_at }
const pageOf = entry => ({ items: [entry], page: 1, page_size: 20, total: 1, pages: 1 })
const api = {
  '/settings/public': settings,
  '/auth/login': { user: fixture, access_token: 'test-only', expires_in: 3600 },
  '/auth/me': fixture, '/keys': pageOf(key), '/keys/batch-image-access': { allowed: false },
  '/usage/stats': { total_requests: 1, total_tokens: 11, total_actual_cost: 0, total_cost: 0,
    total_input_tokens: 10, total_output_tokens: 1, total_cache_read_tokens: 0, total_cache_creation_tokens: 0 },
  '/usage/dashboard/models': { models: [] }, '/usage': pageOf(usage), '/user/platform-quotas': { platform_quotas: [] },
  '/usage/dashboard/stats': { total_api_keys: 1, today_requests: 17 },
  '/usage/dashboard/snapshot-v2': { trend: [], models: [] },
  '/usage/dashboard/api-keys-usage': { stats: {} }, '/model-plaza': { groups: [] }
}
let broken = false
const assets = new Map()
const server = http.createServer((req, res) => {
  const name = new URL(req.url, 'http://localhost').pathname
  const endpoint = name.replace(/^\/api\/v1/, '')
  const apiCall = name.startsWith('/api/') || name.startsWith('/setup/')
  const entry = !apiCall && !path.extname(name)
  const filename = entry ? 'index.html' : name.slice(1)
  const file = path.resolve(dir, filename)
  const fail = (scenario === 'boot' && entry === false && /^assets\/index-.*js$/.test(filename)) ||
    (scenario === 'missing-style' && /^assets\/index-.*\.css$/.test(filename)) ||
    (scenario === 'locale' && /^assets\/public-.*js$/.test(filename)) ||
    (scenario === 'settings' && endpoint === '/settings/public' && !broken) ||
    (['upgrade', 'rollback'].includes(scenario) && broken && filename.startsWith('assets/KeysView-'))
  if (fail || (!apiCall && (!file.startsWith(dir + path.sep) || !fs.existsSync(file)))) {
    res.writeHead(404, { 'Cache-Control': 'no-store' }).end()
    return
  }
  let body
  if (apiCall) {
    const data = endpoint === '/settings/public' && broken
      ? { ...settings, version: scenario === 'rollback' ? '0.9.0' : '2.0.0' }
      : api[endpoint] ?? []
    body = zlib.gzipSync(JSON.stringify({ code: 0, data }))
  } else {
    if (!assets.has(filename)) {
      let bytes = fs.readFileSync(file)
      if (entry && scenario !== 'settings') bytes = Buffer.from(bytes.toString().replace('</head>', '<script>window.__APP_CONFIG__=' + JSON.stringify(settings) + '</script></head>'))
      assets.set(filename, zlib.gzipSync(bytes))
    }
    body = assets.get(filename)
  }
  const type = { '.js': 'text/javascript', '.css': 'text/css', '.webp': 'image/webp', '.svg': 'image/svg+xml', '.html': 'text/html' }
  const delay = endpoint === '/usage/dashboard/stats' ? (scenario === 'slow' ? 5000 : 700) : apiCall ? (hk ? 165 : 100) : 0
  setTimeout(() => {
    res.writeHead(200, { 'Content-Type': apiCall ? 'application/json' : type[path.extname(filename)] || 'application/octet-stream',
      'Cache-Control': apiCall || entry ? 'no-store' : 'public,max-age=31536000,immutable',
      'Content-Encoding': 'gzip', 'Content-Length': body.length })
    res.end(body)
  }, scenario === 'slow-style' && /^assets\/index-.*\.css$/.test(filename) ? 1600 : delay)
})
async function run() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROME_PATH, headless: true,
    args: ['--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1']
  })
  // Test code must not send even synthetic login data to a real site.
  const origin = 'http://127.0.0.1:' + server.address().port
  try {
    for (let i = 0; i < Number(repetitions); i++) {
      broken = false
      const ctx = await browser.newContext({ locale: 'zh-CN', isMobile: mobile, hasTouch: mobile, reducedMotion: motion ? 'no-preference' : 'reduce',
        colorScheme: mobile ? 'dark' : 'light', viewport: mobile ? { width: 390, height: 844 } : { width: 1440, height: 900 } })
      try {
        const p = await ctx.newPage()
        const cdp = await ctx.newCDPSession(p)
        await cdp.send('Network.enable')
        await cdp.send('Network.setBlockedURLs', { urls: ['https://*'] })
        await cdp.send('Network.emulateNetworkConditions', {
          offline: false, latency: hk ? 320 : weak ? 160 : 30, downloadThroughput: weak ? 220000 : 2500000, uploadThroughput: 750000
        })
        if (motion) await p.addInitScript(() => {
          const observer = new MutationObserver(() => {
            if (document.querySelector('.hero-map[data-running][data-ready]')) {
              window.globeStarted = Math.round(performance.now())
              observer.disconnect()
            }
          })
          observer.observe(document, { subtree: true, attributes: true, attributeFilter: ['data-running', 'data-ready'] })
        })
        await p.addInitScript(limited => {
          window.samples = { long: 0, cls: 0 }
          for (const type of ['longtask', 'layout-shift']) new PerformanceObserver(list => {
            for (const item of list.getEntries()) {
              if (type === 'longtask') window.samples.long++
              else if (!item.hadRecentInput) window.samples.cls += item.value
            }
          }).observe({ type, buffered: true })
          if (limited) Object.defineProperty(navigator, 'connection', { value: { effectiveType: '3g', addEventListener() {}, removeEventListener() {} } })
        }, weak || (!guest && !['normal', 'settled', 'usage'].includes(scenario)))
        p.setDefaultTimeout(14000)
        p.on('pageerror', e => {
          console.error('browser', e.message.slice(0, 140))
          process.exitCode = 1
        })
        const metrics = () => p.evaluate(() => {
          const resources = performance.getEntriesByType('resource')
          return { ms: Math.round(performance.now()), fcp: Math.round(performance.getEntriesByName('first-contentful-paint')[0]?.startTime || 0),
            bytes: resources.reduce((n,r) => n+r.transferSize, 0), requests: resources.length, ...window.samples }
        })
        let config = 0, lists = 0
        p.on('request', r => {
          if (r.url().includes('/settings/public')) config++
          if (new URL(r.url()).pathname === '/api/v1/keys') lists++
        })
        if (guest) {
          const [url, selector] = guest
          const measure = async () => {
            await p.waitForFunction(s => document.querySelector(s)?.getClientRects().length, selector)
            const ready = await metrics()
            // Include deferred graphics and styles in the transfer budget.
            await p.waitForLoadState('networkidle')
            const globe = motion ? await p.evaluate(() => ({
              rotation: window.globeStarted ?? null,
              textureBytes: performance.getEntriesByType('resource')
                .filter(r => /\/(day|cloud|home-orbit-renderer)-/.test(r.name))
                .reduce((sum, r) => sum + r.transferSize, 0)
            })) : {}
            const settled = await metrics()
            const action = await p.locator(url === '/' ? selector : 'button[type="submit"]').first().boundingBox()
            return { fcp: settled.fcp, ready: ready.ms, ...globe, bytes: settled.bytes, requests: settled.requests, cls: settled.cls,
              actionBottom: action && Math.round(action.y + action.height) }
          }
          await p.goto(origin + url, { waitUntil: 'commit' })
          const cold = await measure()
          await p.reload({ waitUntil: 'commit' })
          console.log(JSON.stringify({ scenario, profile, cold, warm: await measure(), config }))
          continue
        }
        await p.goto(origin + '/login', { waitUntil: 'commit' })
        if (scenario === 'slow-style') {
          await p.waitForSelector('#boot .orbit-seed')
          await p.waitForFunction(() => performance.getEntriesByName('first-contentful-paint').length > 0)
          if (!await p.locator('#boot').isVisible()) throw Error('Entry styles blocked the boot screen')
          await p.waitForSelector('#email:enabled')
          const css = await p.evaluate(() => performance.getEntriesByType('resource')
            .filter(r => /\/assets\/index-.*\.css$/.test(r.name)).map(r => r.responseEnd))
          const { fcp } = await metrics()
          if (!css.length || css[0] <= fcp) throw Error('No paint before entry styles')
          console.log(scenario, { fcp, styles: Math.round(css[0]), requests: css.length })
          continue
        }
        if (['boot','locale','missing-style'].includes(scenario)) {
          await p.locator('#boot a').waitFor()
          if (scenario === 'missing-style') await p.locator('#boot.failed .failure').waitFor()
          console.log(scenario, 'recovery visible')
          continue
        }
        if (scenario === 'settings') {
          const retry = p.locator('[role="alert"] button').first()
          await retry.waitFor()
          if (await p.locator('#email').isEnabled()) throw Error('unsafe login')
          broken = true
          await retry.click()
        }
        await p.waitForFunction(() => document.querySelector('#email:enabled'))
        const cold = await metrics()
        await p.reload({ waitUntil: 'commit' })
        await p.waitForFunction(() => document.querySelector('#email:enabled'))
        const warm = await metrics()
        await p.fill('#email', fixture.email)
        await p.fill('#password', 'test-only')
        const login = p.waitForResponse(r => r.url().endsWith('/auth/login')).then(() => Date.now())
        await p.click('form button[type=submit]')
        const start = await login
        await p.waitForFunction(() => document.body.textContent.includes('UsageFixture'))
        const recent = Date.now() - start
        if (scenario === 'slow' && recent >= 5000) throw Error('blocked by stats')
        if (['upgrade','rollback'].includes(scenario)) broken = true
        if (scenario === 'settled') await p.waitForTimeout(1500)
        const link = p.locator('a[href="/keys"]:not(.sidebar-link):visible').first()
        await link.waitFor()
        const before = Date.now()
        await link.evaluate(el => el.click())
        if (['upgrade','rollback'].includes(scenario)) {
          await p.getByText(/网站版本已变化/).waitFor()
          if (!p.url().endsWith('/dashboard')) throw Error('navigation discarded')
          console.log(scenario, 'foreground recovery without reload')
          continue
        }
        await p.waitForFunction(() => document.body.textContent.includes('KeyFixture'))
        const keys = Date.now() - before
        let usagePage
        if (scenario === 'usage' || scenario === 'usage-return') {
          // Allow the keys page to finish its own requests before counting.
          await p.waitForTimeout(600)
          const endpoints = []
          p.on('request', r => {
            const path = new URL(r.url()).pathname
            if (path.startsWith('/api/v1/')) endpoints.push(path.slice(8))
          })
          const usageLink = p.locator('a[href="/usage"]').first()
          await usageLink.waitFor({ state: 'attached' })
          const clicked = Date.now()
          await usageLink.evaluate(el => el.click())
          await p.waitForFunction(() => location.pathname === '/usage' && document.body.textContent.includes('UsageFixture'))
          const visible = Date.now() - clicked
          await p.waitForTimeout(500)
          usagePage = { visible, endpoints: [...endpoints] }
          if (scenario === 'usage-return') {
            await p.locator('a[href="/keys"]').first().evaluate(el => el.click())
            await p.waitForFunction(() => location.pathname === '/keys' && document.body.textContent.includes('KeyFixture'))
            await p.waitForTimeout(600)
            endpoints.length = 0
            const returned = Date.now()
            const fresh = p.waitForResponse(r => new URL(r.url()).pathname === '/api/v1/usage' && r.status() === 200)
            await usageLink.evaluate(el => el.click())
            await p.waitForFunction(() => location.pathname === '/usage' && document.body.textContent.includes('UsageFixture'))
            usagePage.returnVisible = Date.now() - returned
            await fresh
            await p.waitForFunction(() => !document.querySelector('[data-testid="usage-preview"]'))
            usagePage.returnFresh = Date.now() - returned
            usagePage.returnEndpoints = [...endpoints]
            usagePage.assets = await p.evaluate(() => [...new Set(performance.getEntriesByType('resource')
              .map(r => new URL(r.name).pathname)
              .filter(name => /^\/assets\/[\w.-]+-[\w-]{8,}\.(?:css|js)$/.test(name)))])
          }
        }
        console.log(JSON.stringify({ cold, warm, recent, keys, config, lists, usagePage }))
      } catch(e) {
        console.error('failed', i, e.message.slice(0, 210))
        process.exitCode = 1
      } finally { await ctx.close() }
    }
  } finally { await browser.close() }
}
server.listen(0, '127.0.0.1', () => run().finally(() => server.close()))
