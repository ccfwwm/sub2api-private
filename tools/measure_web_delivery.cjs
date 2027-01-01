/* Read-only HTTP/2 acceptance. No login, query strings, custom hosts or redirects.
 * Pass the first JSON line from measure_web.cjs usage-return to also warm the
 * Hong Kong edge for those exact public JS/CSS assets after the version check. */
const { connect } = require('node:http2')
const { readFileSync } = require('node:fs')
const { join } = require('node:path')
const { gunzipSync, brotliDecompressSync, inflateSync, zstdDecompressSync } = require('node:zlib')
const { performance } = require('node:perf_hooks')
const assert = require('node:assert/strict')

const hk = 'hkcode.aicodeme.xyz'
const hosts = ['code.aicodeme.xyz', 'code.aicodeme.cn', hk]
const asset = /^\/assets\/[\w.-]+-[\w-]{8,}\.(?:css|js)$/
const dist = join(__dirname, '../backend/internal/web/dist')
const ms = start => Math.round(performance.now() - start)

function parseAssets(input) {
  const files = JSON.parse(input.trim().split('\n')[0]).usagePage.assets
  assert(Array.isArray(files) && files.length > 0 && files.length <= 64)
  for (const file of files) assert(typeof file === 'string' && asset.test(file))
  return [...new Set(files)]
}

function get(session, path) {
  return new Promise((resolve, reject) => {
    const start = performance.now()
    const req = session.request({ ':path': path, 'accept-encoding': 'gzip, deflate, br, zstd' })
    const chunks = []
    let headers, ttfb, bytes = 0
    req.setTimeout(15000, () => req.destroy(new Error('HTTP/2 timeout')))
    req.on('error', reject)
    req.on('response', h => { headers = h; ttfb = ms(start) })
    req.on('data', chunk => {
      bytes += chunk.length
      if (bytes > 4194304) req.destroy(new Error('unexpected asset size'))
      else chunks.push(chunk)
    })
    req.on('end', () => {
      try {
        const total = ms(start)
        assert.equal(headers[':status'], 200, path + ' HTTP ' + headers[':status'])
        const encoding = headers['content-encoding'] || 'identity'
        const raw = Buffer.concat(chunks)
        const decode = { identity: b => b, gzip: gunzipSync, br: brotliDecompressSync, deflate: inflateSync, zstd: zstdDecompressSync }[encoding]
        assert(decode, 'unsupported encoding: ' + encoding)
        const body = decode(raw, { maxOutputLength: 8388608 })
        const cache = headers['x-hkcode-cache'] || headers['x-proxy-cache'] || '-'
        resolve({ path, ttfb, total, cache, bytes, headers, body })
      } catch (err) { reject(err) }
    })
    req.end()
  })
}

async function checkAsset(session, path) {
  assert(asset.test(path))
  const result = await get(session, path)
  assert.match(result.headers['cache-control'] || '', /immutable/i)
  assert.match(result.headers['content-type'] || '', path.endsWith('.js') ? /javascript/ : /text\/css/)
  assert(result.body.equals(readFileSync(join(dist, path))), 'asset differs from local build: ' + path)
  return result
}

const summary = ({ path, ttfb, total, bytes, cache }) => ({ path, ttfb, total, bytes, cache })

async function measure(host, version, files) {
  const start = performance.now()
  const session = connect('https://' + host)
  let tcp, tls
  session.socket.once('connect', () => { tcp = ms(start) })
  session.socket.once('secureConnect', () => { tls = ms(start) - tcp })
  session.setTimeout(20000, () => session.destroy(new Error('connection timeout')))
  session.on('error', () => {}) // Each request also receives the transport error.
  try {
    const health = await get(session, '/health')
    const settings = await get(session, '/api/v1/settings/public')
    assert.equal(JSON.parse(settings.body).data.version, version.slice(1))
    const home = await get(session, '/')
    assert.match(home.headers['cache-control'] || '', /no-store/i)
    const entry = home.body.toString().match(/src="(\/assets\/index-[\w-]{8,}\.js)"/)?.[1]
    const first = await checkAsset(session, entry)
    const again = await checkAsset(session, entry)
    console.log(JSON.stringify({ host, version, tcp, tls, requests: [health, settings, home, first, again].map(summary) }))
    if (host === hk && files.length) {
      // Validate all paths against this build before requesting any extra file.
      assert(files.includes(entry))
      for (const file of files) readFileSync(join(dist, file))
      let hits = 0, misses = 0
      for (const file of files) {
        const r = await checkAsset(session, file)
        if (r.cache === 'HIT') hits++
        else {
          misses++
          const repeat = await checkAsset(session, file)
          assert.equal(repeat.cache, 'HIT', 'edge did not retain ' + file)
        }
      }
      console.log(JSON.stringify({ host, hits, misses, verified: files.length }))
    }
  } finally {
    session.destroy()
  }
}

async function main([version, sample]) {
  assert(/^v\d+\.\d+\.\d+$/.test(version), 'expected vMAJOR.MINOR.PATCH')
  const files = sample ? parseAssets(readFileSync(sample, 'utf8')) : []
  for (const host of hosts) await measure(host, version, files)
}

if (require.main === module) main(process.argv.slice(2)).catch(e => {
  console.error(e.message)
  process.exitCode = 1
})
module.exports = { parseAssets }
