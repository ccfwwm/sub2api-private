import { firstLoad } from './firstLoad'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { formatDateLocalInput } from '@/utils/format'
import type { keysAPI } from '@/api/keys'
import type { usageAPI } from '@/api/usage'
import type { UsageQueryParams } from '@/types'

export const initialKeys = firstLoad<Awaited<ReturnType<typeof keysAPI.list>>>()
export const initialRecent = firstLoad<Awaited<ReturnType<typeof usageAPI.query>>>()

export const initialLogs = firstLoad<Awaited<ReturnType<typeof usageAPI.query>>>()
export const initialStats = firstLoad<Awaited<ReturnType<typeof usageAPI.getStats>>>()

export function getLast24HoursRangeDates() {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return { start: formatDateLocalInput(start), end: formatDateLocalInput(end) }
}

export function defaultUsageFilters(range = getLast24HoursRangeDates()): UsageQueryParams {
  return {
    start_date: range.start,
    end_date: range.end,
    request_type: undefined,
    native_compaction_v2: null,
    billing_type: null,
    billing_mode: null,
  }
}

export function recentParams() {
  const now = new Date()
  const start = new Date(now)
  start.setDate(start.getDate() - 6)
  return { start_date: formatDateLocalInput(start), end_date: formatDateLocalInput(now), page: 1, page_size: 5 }
}

export function clearInitialData() {
  initialKeys.clear()
  initialRecent.clear()
  initialLogs.clear()
  initialStats.clear()
}

export function prepareInitialData(
  path: string,
  apiKeys: typeof keysAPI,
  usage: typeof usageAPI
) {
  if (path === '/keys') {
    const size = getPersistedPageSize()
    initialKeys.start(String(size), signal =>
      apiKeys.list(1, size, { sort_by: 'created_at', sort_order: 'desc' }, { signal }))
  } else if (path === '/usage') {
    const filters = defaultUsageFilters()
    const params = {
      page: 1, page_size: getPersistedPageSize(), ...filters,
      sort_by: 'created_at', sort_order: 'desc' as const,
    }
    initialLogs.start(JSON.stringify(params), signal => usage.query(params, { signal }))
    initialStats.start(JSON.stringify(filters), signal => usage.getStats(filters, undefined, signal))
  } else if (path === '/dashboard') {
    const params = recentParams()
    initialRecent.start(JSON.stringify(params), signal => usage.query(params, { signal }))
  }
}
