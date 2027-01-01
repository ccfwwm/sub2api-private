const test = require('node:test')
const assert = require('node:assert/strict')
const { parseAssets } = require('./measure_web_delivery.cjs')

const input = assets => JSON.stringify({ usagePage: { assets } })
test('only local hashed scripts and styles can be warmed', () => {
  const js = '/assets/UsageView-D123_456.js'
  const css = '/assets/index-D123_456.css'
  assert.deepEqual(parseAssets(input([js, css, js])), [js, css])
  for (const bad of ['/api/v1/usage', '//example.org/assets/index-D123_456.js',
    '/assets/../index-D123_456.js', '/assets/index.js', js + '?uid=1', js + '#fragment',
    '/assets/key-D123_456.json', '/assets/%2findex-D123_456.js']) {
    assert.throws(() => parseAssets(input([js, bad])))
  }
  assert.throws(() => parseAssets(input([])))
  assert.throws(() => parseAssets(input(Array(65).fill(js))))
})
