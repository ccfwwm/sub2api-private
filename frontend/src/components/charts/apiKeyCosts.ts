import type { ApiKeyCostPoint } from '@/api/usage'

const colors = ['#3b82f6', '#14b8a6', '#8b5cf6', '#f59e0b', '#06b6d4', '#f43f5e', '#6366f1', '#84cc16', '#94a3b8']
const topCount = 8

type KeyTotal = Pick<ApiKeyCostPoint, 'api_key_id' | 'key_name' | 'masked_key' | 'deleted' | 'actual_cost' | 'tokens' | 'requests'>

// Include quiet days at either end of the selected range, independent of DST.
function dailyLabels(points: ApiKeyCostPoint[], start?: string, end?: string) {
  const day = 86400000
  const first = Date.parse(start || points[0]?.date)
  const count = (Date.parse(end || points[points.length - 1]?.date) - first) / day + 1
  if (!Number.isInteger(count) || count < 1 || count > 31) return []
  return Array.from({ length: count }, (_, i) => new Date(first + day * i).toISOString().slice(0, 10))
}

export function summarizeKeyCosts(points: ApiKeyCostPoint[], deleted: string, other: string, start?: string, end?: string) {
  const keys = new Map<number, KeyTotal>()
  const totals = { actual_cost: 0, tokens: 0, requests: 0 }
  for (const point of points) {
    const row = keys.get(point.api_key_id)
    if (!row) keys.set(point.api_key_id, { ...point })
    else {
      row.actual_cost += point.actual_cost
      row.tokens += point.tokens
      row.requests += point.requests
    }
    totals.actual_cost += point.actual_cost
    totals.tokens += point.tokens
    totals.requests += point.requests
  }
  const rows = [...keys.values()]
    .sort((a, b) => b.actual_cost - a.actual_cost || a.api_key_id - b.api_key_id)
    .map((row, i) => ({
      ...row,
      label: row.deleted ? deleted + ' #' + row.api_key_id : (row.key_name || 'Key #' + row.api_key_id),
      share: totals.actual_cost ? row.actual_cost / totals.actual_cost : 0,
      color: colors[Math.min(i, topCount)]
    }))
  const labels = dailyLabels(points, start, end)
  const buckets = new Map(labels.map((date, index) => [date, index]))
  const series = new Map(rows.map((row, i) => [row.api_key_id, Math.min(i, topCount)]))
  const datasets = rows.slice(0, topCount + 1).map((row, i) => ({
    label: i === topCount ? other : [row.label, row.masked_key].filter(Boolean).join('  '),
    backgroundColor: row.color,
    maxBarThickness: 48,
    data: Array<number>(labels.length).fill(0)
  }))
  for (const point of points) {
    const index = series.get(point.api_key_id)
    const bucket = buckets.get(point.date)
    if (index !== undefined && bucket !== undefined) datasets[index].data[bucket] += point.actual_cost
  }
  return { rows, totals, chart: { labels, datasets } }
}
