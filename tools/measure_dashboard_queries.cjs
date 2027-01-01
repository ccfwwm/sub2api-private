/* Offline only. Generate fresh synthetic data in an in-memory PostgreSQL instance. */
const { PGlite } = require('@electric-sql/pglite')
const { readFileSync } = require('node:fs')
const { deepStrictEqual } = require('node:assert')
const path = require('node:path')

function sql(file, method, start) {
  const source = readFileSync(path.join(__dirname, '../backend/internal/repository/usage_log_repo_' + file + '.go'), 'utf8')
  const body = source.split('func (r *usageLogRepository) ' + method + '(')[1]
  const text = body?.split(start + '`')[1]?.split('`')[0]
  if (!text?.includes('usage_logs')) throw Error('Update the SQL fixture for ' + method)
  return text
}
const total = sql('dashboard', 'GetUserDashboardStats', 'totalStatsQuery := ')
const daily = sql('dashboard', 'GetUserDashboardStats', 'todayStatsQuery := ')
const trend = sql('trend', 'GetUserUsageTrendByUserID', 'query := fmt.Sprintf(').replace('%s', 'YYYY-MM-DD HH24:00')
const batch = sql('stats', 'GetBatchAPIKeyUsageStats', 'query := ')
const filter = ' FILTER (WHERE created_at >= $2)'
const combined = total.split('FROM usage_logs')[0] + ', ' +
  daily.split('SELECT')[1].split('FROM usage_logs')[0]
    .replace('COUNT(*)', 'COUNT(*)' + filter).replace(/SUM\((\w+)\)/g, 'SUM($1)' + filter) +
  ' FROM usage_logs WHERE user_id=$1'

async function measure(db, account, label, statements) {
  const times = []
  const scans = []
  for (let round = 0; round < 9; round++) {
    let elapsed = 0
    for (const [query, params] of statements) {
      const { rows } = await db.query('EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) ' + query, params)
      const plan = rows[0]['QUERY PLAN'][0]
      elapsed += plan['Execution Time']
      function inspect(node) {
        if (node['Relation Name']) scans.push([node['Node Type'], node['Actual Rows'], node['Shared Hit Blocks']])
        for (const child of node.Plans || []) inspect(child)
      }
      if (round === 8) inspect(plan.Plan)
    }
    times.push(elapsed)
  }
  console.log(JSON.stringify({ account, label, medianMs: times.sort((a, b) => a - b)[4], scans }))
}

async function run() {
  const db = new PGlite()
  try {
    await db.exec(`
      SET TIME ZONE 'UTC';
      CREATE TABLE usage_logs(user_id bigint, created_at timestamptz, input_tokens integer, output_tokens integer,
        cache_creation_tokens integer, cache_read_tokens integer, total_cost numeric(18,6), actual_cost numeric(18,6),
        duration_ms integer, api_key_id bigint);
      INSERT INTO usage_logs
        SELECT CASE WHEN i<=100 THEN 1 WHEN i<=100100 THEN 2 ELSE 3 END,
          '2026-01-01T00:00:00Z'::timestamptz - (i%100) * interval '1 hour',
          i%50, i%60, i%22, i%72, i*.00001, CASE WHEN i%7=0 THEN 0 ELSE .02 END, i%1000,
          CASE WHEN i<=100 THEN i%10+1 WHEN i<=100100 THEN (i-101)%1000+11 ELSE 1011 END
        FROM generate_series(1,150000) i;
      CREATE INDEX uid_time ON usage_logs(user_id, created_at);
      CREATE INDEX key_time ON usage_logs(api_key_id, created_at);
      CREATE TABLE api_keys(user_id bigint, status text, deleted_at timestamptz);
      INSERT INTO api_keys
        SELECT CASE WHEN i<=10 THEN 1 ELSE 2 END, CASE WHEN i%2=0 THEN 'active' ELSE 'disabled' END,
          CASE WHEN i%11=0 THEN now() ELSE NULL END FROM generate_series(1,1010) i;
      CREATE INDEX uid ON api_keys(user_id);
      ANALYZE;`)
    const from = '2025-12-02T00:00:01Z'
    const until = '2026-01-01T00:00:01Z'
    const today = '2025-12-31T16:00:00Z'
    const keyTotal = "SELECT COUNT(*) AS all_keys FROM api_keys WHERE user_id=$1 AND deleted_at IS NULL"
    const keyActive = "SELECT COUNT(*) AS active FROM api_keys WHERE user_id=$1 AND status='active' AND deleted_at IS NULL"
    const keyBoth = "SELECT COUNT(*) AS all_keys, COUNT(*) FILTER (WHERE status='active') AS active FROM api_keys WHERE user_id=$1 AND deleted_at IS NULL"
    const row = async (query, args) => (await db.query(query, args)).rows[0]
    for (const id of [0, 1, 2]) {
      deepStrictEqual(await row(combined, [id, today]), { ...await row(total, [id]), ...await row(daily, [id, today]) })
      deepStrictEqual(await row(keyBoth, [id]), { ...await row(keyTotal, [id]), ...await row(keyActive, [id]) })
      await measure(db, id, 'separateUsage', [[total, [id]], [daily, [id, today]]])
      await measure(db, id, 'combinedUsage', [[combined, [id, today]]])
      await measure(db, id, 'separateKeys', [[keyTotal, [id]], [keyActive, [id]]])
      await measure(db, id, 'combinedKeys', [[keyBoth, [id]]])
      await measure(db, id, 'hourly', [[trend, [id, from, until]]])
      if (!id) continue
      const ids = Array.from({ length: id === 1 ? 10 : 500 }, (_, n) => n + (id === 1 ? 1 : 11))
      const statements = []
      for (let i = 0; i < ids.length; i += 100) statements.push([batch, [ids.slice(i, i+100), from, until, today]])
      await measure(db, id, 'perKey' + ids.length, statements)
    }
  } finally {
    await db.close()
  }
}
run().catch(error => { console.error(error.message); process.exitCode = 1 })
