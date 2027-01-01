import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import UsageView from '../UsageView.vue'
import { clearUsagePreviews, usagePreview } from '../usagePreview'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import UsageTable from '@/components/admin/usage/UsageTable.vue'

vi.mock('@/api/media', () => ({ mediaAPI: { tasks: vi.fn().mockResolvedValue([]) } }))

const {
  query,
  getStats,
  getDashboardModels,
  getDashboardSnapshotV2,
  getApiKeyCosts,
  listMyErrorRequests,
  list,
  getAvailable,
  showError,
  showWarning,
  showSuccess,
  showInfo,
} = vi.hoisted(() => ({
  query: vi.fn(),
  getStats: vi.fn(),
  getDashboardModels: vi.fn(),
  getDashboardSnapshotV2: vi.fn(),
  getApiKeyCosts: vi.fn(),
  listMyErrorRequests: vi.fn(),
  list: vi.fn(),
  getAvailable: vi.fn(),
  showError: vi.fn(),
  showWarning: vi.fn(),
  showSuccess: vi.fn(),
  showInfo: vi.fn(),
}))

const messages: Record<string, string> = {
  'admin.dashboard.timeRange': 'Time range',
  'admin.dashboard.granularity': 'Granularity',
  'admin.dashboard.day': 'Day',
  'admin.dashboard.hour': 'Hour',
  'admin.users.columnSettings': 'Columns',
  'admin.usage.group': 'Group',
  'admin.usage.billingType': 'Billing type',
  'admin.usage.billingMode': 'Billing mode',
  'admin.usage.allTypes': 'All types',
  'admin.usage.allBillingTypes': 'All billing types',
  'admin.usage.billingTypeBalance': 'Balance',
  'admin.usage.billingTypeSubscription': 'Subscription',
  'admin.usage.allBillingModes': 'All billing modes',
  'admin.usage.billingModeToken': 'Token',
  'admin.usage.billingModePerRequest': 'Per request',
  'admin.usage.billingModeImage': 'Image',
  'admin.usage.allGroups': 'All groups',
  'admin.usage.allModels': 'All models',
  'usage.allApiKeys': 'All API Keys',
  'usage.errors.allKeys': 'All API Keys',
  'usage.tabs.usage': 'Usage records',
  'usage.tabs.errors': 'Error records',
  'usage.apiKeyFilter': 'API Key',
  'usage.model': 'Model',
  'usage.type': 'Type',
  'usage.ws': 'WS',
  'usage.stream': 'Stream',
  'usage.sync': 'Sync',
  'usage.compactionFilter': 'Request Kind',
  'usage.allCompactionTypes': 'All Requests',
  'usage.compactionOnly': 'Compaction Only',
  'usage.exporting': 'Exporting',
  'usage.exportCsv': 'Export CSV',
  'usage.failedToLoad': 'Failed to load',
  'usage.noDataToExport': 'No data',
  'usage.preparingExport': 'Preparing export',
  'usage.exportSuccess': 'Export success',
  'usage.exportFailed': 'Export failed',
  'usage.exportRateLimited': 'Rate limited',
  'common.refresh': 'Refresh',
  'common.reset': 'Reset',
}

vi.mock('@/api', () => ({
  usageAPI: {
    query,
    getStats,
    getDashboardModels,
    getDashboardSnapshotV2,
    getApiKeyCosts,
    listMyErrorRequests,
  },
  keysAPI: {
    listOptions: list,
  },
  userGroupsAPI: {
    getAvailable,
  },
}))

const appStoreState = vi.hoisted(() => ({
  cachedPublicSettings: { allow_user_view_error_requests: true } as Record<string, unknown>,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError, showWarning, showSuccess, showInfo,
    get cachedPublicSettings() {
      return appStoreState.cachedPublicSettings
    },
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

const simpleStub = { template: '<div><slot /></div>' }
const chartStub = { template: '<div />' }

const usageLog = {
  id: 1,
  request_id: 'req-user-export',
  actual_cost: 0.092883,
  total_cost: 0.092883,
  rate_multiplier: 1,
  service_tier: 'priority',
  input_cost: 0.020285,
  output_cost: 0.00303,
  cache_creation_cost: 0.000001,
  cache_read_cost: 0.069568,
  input_tokens: 4057,
  output_tokens: 101,
  cache_creation_tokens: 4,
  cache_read_tokens: 278272,
  cache_creation_5m_tokens: 0,
  cache_creation_1h_tokens: 0,
  image_count: 0,
  image_size: null,
  first_token_ms: 12,
  duration_ms: 345,
  created_at: '2026-03-08T00:00:00Z',
  model: 'gpt-5.4',
  reasoning_effort: null,
  ip_address: '203.0.113.10',
  api_key: { name: 'demo-key' },
  billing_mode: 'token',
  request_type: 'sync',
  stream: false,
  native_compaction_v2: false,
}

function mountUsageView() {
  return mount(UsageView, {
    global: {
      stubs: {
        AppLayout: simpleStub,
        RouterLink: true,
        Pagination: true,
        Select: true,
        DateRangePicker: true,
        Icon: true,
        UsageStatsCards: { name: 'UsageStatsCards', props: ['stats'], template: '<div />' },
        UsageTable: { ...chartStub, props: ['columns', 'data', 'loading'] },
        UserErrorRequestsTable: { name: 'UserErrorRequestsTable', props: ['rows', 'total', 'loading'], template: '<div />' },
        ModelDistributionChart: { ...chartStub, name: 'ModelDistributionChart', props: ['modelStats', 'loading'] },
        GroupDistributionChart: chartStub,
        EndpointDistributionChart: chartStub,
        TokenUsageTrend: { ...chartStub, name: 'TokenUsageTrend', props: ['trendData', 'loading'] },
      },
    },
  })
}

describe('user UsageView', () => {
  beforeEach(() => {
    localStorage.removeItem('user-usage-charts-expanded')
    query.mockReset()
    getStats.mockReset()
    getDashboardModels.mockReset()
    getDashboardSnapshotV2.mockReset()
    getApiKeyCosts.mockReset().mockResolvedValue([])
    listMyErrorRequests.mockReset()
    list.mockReset()
    getAvailable.mockReset()
    showError.mockReset()
    showWarning.mockReset()
    showSuccess.mockReset()
    showInfo.mockReset()

    query.mockResolvedValue({ items: [usageLog], total: 1, pages: 1 })
    getStats.mockResolvedValue({
      total_requests: 1,
      total_input_tokens: 10,
      total_output_tokens: 20,
      total_cache_tokens: 0,
      total_tokens: 30,
      total_cost: 0.1,
      total_actual_cost: 0.08,
      average_duration_ms: 12,
      endpoints: [],
      upstream_endpoints: [],
      endpoint_paths: [],
    })
    getDashboardModels.mockResolvedValue({
      models: [{ model: 'gpt-5.4', requests: 1, input_tokens: 10, output_tokens: 20, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 30, cost: 0.1, actual_cost: 0.08 }],
      start_date: '2026-03-08',
      end_date: '2026-03-08',
    })
    getDashboardSnapshotV2.mockResolvedValue({
      generated_at: '2026-03-08T00:00:00Z',
      start_date: '2026-03-08',
      end_date: '2026-03-08',
      granularity: 'hour',
      trend: [],
      groups: [],
    })
    listMyErrorRequests.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    list.mockResolvedValue({ items: [{ id: 1, name: 'demo-key' }], next_before_id: 0 })
    getAvailable.mockResolvedValue([{ id: 1, name: 'default' }])
  })

  describe('short-lived in-memory previews', () => {
    beforeEach(() => {
      localStorage.setItem('auth_user', JSON.stringify({ id: 17 }))
      localStorage.setItem('auth_token', 'test-session')
    })
    afterEach(() => {
      clearUsagePreviews()
      localStorage.removeItem('auth_token')
      localStorage.removeItem('auth_user')
      vi.useRealTimers()
    })

    it('shows the last matching page while revalidating, then renders fresh data', async () => {
      const first = mountUsageView()
      await flushPromises()
      first.unmount()
      let finish!: (response: unknown) => void
      query.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
      const returning = mountUsageView()
      await flushPromises()
      expect(query).toHaveBeenCalledTimes(2)
      expect(getStats).toHaveBeenCalledTimes(2)
      expect(returning.find('[data-testid="usage-preview"]').exists()).toBe(true)
      const table = () => returning.findComponent(UsageTable)
      expect(table().props('data')).toEqual([usageLog])
      expect(table().props('loading')).toBe(false)
      finish({ items: [{ ...usageLog, id: 2 }], total: 1 })
      await flushPromises()
      expect(returning.find('[data-testid="usage-preview"]').exists()).toBe(false)
      expect(table().props('data')).toEqual([expect.objectContaining({ id: 2 })])
      returning.unmount()
    })

    it('does not reuse a failed refresh or show a page under different filters', async () => {
      const first = mountUsageView()
      await flushPromises()
      first.unmount()
      const filters = query.mock.calls[0][0]
      expect(usagePreview({ ...filters, model: 'other' }).page).toBeUndefined()
      expect(usagePreview({ ...filters, page: 2 }).page).toBeUndefined()
      query.mockRejectedValueOnce({ status: 403 })
      const returning = mountUsageView()
      await flushPromises()
      expect(returning.find('[data-testid="logs-failed"]').exists()).toBe(true)
      expect(usagePreview(filters).page).toBeUndefined()
      returning.unmount()
    })

    it('drops all snapshots on session reset and rejects late responses', async () => {
      const first = mountUsageView()
      await flushPromises()
      const params = query.mock.calls[0][0]
      const old = usagePreview(params)
      const page = old.page!
      expect(page).toBeDefined()
      localStorage.setItem('auth_user', JSON.stringify({ id: 99 }))
      expect(usagePreview(params).page).toBeUndefined()
      expect(old.page).toBeUndefined()
      localStorage.setItem('auth_user', JSON.stringify({ id: 17 }))
      clearUsagePreviews()
      old.remember(page)
      expect(usagePreview(params).page).toBeUndefined()
      first.unmount()
    })

    it('expires after 30 seconds, keeps at most three pages and excludes large pages', async () => {
      const first = mountUsageView()
      await flushPromises()
      const params = query.mock.calls[0][0]
      const data = usagePreview(params).page!
      expect(data).toBeDefined()
      first.unmount()
      vi.useFakeTimers()
      for (const page of [2, 3, 4]) usagePreview({ ...params, page }).remember(data)
      expect(usagePreview(params).page).toBeUndefined()
      const large = { ...params, page_size: 100 }
      usagePreview(large).remember(data)
      expect(usagePreview(large).page).toBeUndefined()
      const latest = usagePreview({ ...params, page: 4 })
      expect(latest.page).toBeDefined()
      vi.advanceTimersByTime(30_000)
      expect(latest.page).toBeUndefined()
    })
  })

  it('only queries spending when open, follows filters and aborts on collapse', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const toggle = wrapper.get('[data-testid="key-costs-toggle"]')
    expect(getApiKeyCosts).not.toHaveBeenCalled()
    await toggle.trigger('click')
    await flushPromises()
    await vi.waitFor(() => expect(getApiKeyCosts).toHaveBeenCalledTimes(1))
    const selects = wrapper.findAllComponents(Select).filter(s =>
      s.props('options').some((option: SelectOption) => option.label === 'All API Keys'))
    expect(selects).toHaveLength(2)
    selects[0].vm.$emit('update:modelValue', 1)
    selects[0].vm.$emit('change', 1)
    await flushPromises()
    expect(getApiKeyCosts).toHaveBeenLastCalledWith(expect.objectContaining({ api_key_id: 1, granularity: 'day' }), expect.anything())
    expect(query).toHaveBeenLastCalledWith(expect.objectContaining({ api_key_id: 1 }), expect.anything())
    expect(selects[1].props('modelValue')).toBe(1)
    getApiKeyCosts.mockReturnValueOnce(new Promise(() => {}))
    await wrapper.findAll('button').find(btn => btn.text() === 'Refresh')!.trigger('click')
    await flushPromises()
    expect(getApiKeyCosts).toHaveBeenCalledTimes(3)
    const signal = getApiKeyCosts.mock.calls[2][1]
    expect(signal.aborted).toBe(false)
    await toggle.trigger('click')
    expect(signal.aborted).toBe(true)
    await wrapper.findAll('button').find(btn => btn.text() === 'Refresh')!.trigger('click')
    await flushPromises()
    expect(getApiKeyCosts).toHaveBeenCalledTimes(3)
    wrapper.unmount()
  })

  it('shares dates with usage, limits only key spending and ignores hourly chart settings', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const global = wrapper.getComponent(DateRangePicker)
    global.vm.$emit('change', { startDate: '2026-01-01', endDate: '2026-03-31', preset: null })
    await flushPromises()
    expect(getApiKeyCosts).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="key-costs-toggle"]').trigger('click')
    await flushPromises()
    const picker = wrapper.findAllComponents(DateRangePicker)[1]
    expect(picker.props()).toMatchObject({ limitToMonth: true, startDate: '2026-03-01', endDate: '2026-03-31' })
    expect(wrapper.text()).toContain('usage.keyCosts.limited')
    expect(getApiKeyCosts.mock.calls[0][0]).toMatchObject({ start_date: '2026-03-01', end_date: '2026-03-31', granularity: 'day' })
    expect(query).toHaveBeenLastCalledWith(expect.objectContaining({ start_date: '2026-01-01' }), expect.anything())
    picker.vm.$emit('change', { startDate: '2026-02-27', endDate: '2026-02-28', preset: null })
    await flushPromises()
    expect(wrapper.text()).not.toContain('usage.keyCosts.limited')
    const dates = { start_date: '2026-02-27', end_date: '2026-02-28' }
    expect(query).toHaveBeenLastCalledWith(expect.objectContaining(dates), expect.anything())
    expect(getApiKeyCosts).toHaveBeenLastCalledWith(expect.objectContaining({ ...dates, granularity: 'day' }), expect.anything())
    await wrapper.get('[data-testid="usage-charts-toggle"]').trigger('click')
    const grain = wrapper.getComponent(Select)
    expect(grain.props('modelValue')).toBe('hour')
    grain.vm.$emit('update:modelValue', 'day')
    await flushPromises()
    expect(getApiKeyCosts).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('invalidates the summary when the key changes and recovers on refresh', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const cards = () => wrapper.findComponent({ name: 'UsageStatsCards' })
    expect(cards().props('stats').total_actual_cost).toBe(0.08)

    let rejectStats!: (error: Error) => void
    getStats.mockReturnValueOnce(new Promise((_, reject) => { rejectStats = reject }))
    const select = wrapper.findAllComponents(Select).find((item) =>
      item.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    select.vm.$emit('update:modelValue', 1)
    select.vm.$emit('change', 1)
    await flushPromises()
    expect(cards().exists()).toBe(false)

    rejectStats(new Error('timeout'))
    await flushPromises()
    expect(wrapper.text()).toContain('usage.statsUnavailable')
    getStats.mockResolvedValueOnce({ total_actual_cost: 0 })
    await wrapper.findAll('button').find((button) => button.text() === 'Refresh')!.trigger('click')
    await flushPromises()
    expect(cards().props('stats').total_actual_cost).toBe(0)
    wrapper.unmount()
  })

  it('only accepts the current error page response and loading state', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    let resolveFirst!: (result: unknown) => void
    let rejectSecond!: (error: Error) => void
    let resolveLatest!: (result: unknown) => void
    listMyErrorRequests
      .mockReturnValueOnce(new Promise((resolve) => { resolveFirst = resolve }))
      .mockReturnValueOnce(new Promise((_, reject) => { rejectSecond = reject }))
      .mockReturnValueOnce(new Promise((resolve) => { resolveLatest = resolve }))
    await wrapper.findAll('button').find((button) => button.text() === 'Error records')!.trigger('click')
    await vi.waitFor(() => expect(wrapper.findComponent({ name: 'UserErrorRequestsTable' }).exists()).toBe(true))
    const table = wrapper.getComponent({ name: 'UserErrorRequestsTable' })
    table.vm.$emit('update:page', 2)
    table.vm.$emit('update:page', 3)
    rejectSecond(new Error('obsolete request'))
    await flushPromises()
    expect(table.props('loading')).toBe(true)
    expect(showError).not.toHaveBeenCalled()

    resolveLatest({ items: [{ id: 3 }], total: 55 })
    await flushPromises()
    resolveFirst({ items: [{ id: 1 }], total: 10 })
    await flushPromises()
    expect(table.props()).toMatchObject({ rows: [{ id: 3 }], total: 55, loading: false })
    wrapper.unmount()
  })

  it('loads only logs and summary on first render and shares lazy model data with the chart', async () => {
    const wrapper = mountUsageView()
    await flushPromises()

    expect(wrapper.findComponent(UsageTable).props('columns').map((column: { key: string }) => column.key)).toContain('latency')
    expect(query).toHaveBeenCalled()
    expect(getStats).toHaveBeenCalled()
    expect(getDashboardModels).not.toHaveBeenCalled()
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()
    expect(listMyErrorRequests).not.toHaveBeenCalled()
    const modelSelect = wrapper.findAllComponents(Select).find(item =>
      item.props('options').some((option: SelectOption) => option.label === 'All models'))!
    modelSelect.vm.$emit('open')
    modelSelect.vm.$emit('open')
    expect(getDashboardModels).toHaveBeenCalledTimes(1)
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="usage-charts-toggle"]').trigger('click')
    await flushPromises()
    expect(getDashboardModels).toHaveBeenCalledTimes(1)
    expect(modelSelect.props('options')).toContainEqual({ value: 'gpt-5.4', label: 'gpt-5.4' })
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({
      include_trend: true,
      include_model_stats: false,
      include_group_stats: true,
    }), expect.any(AbortSignal))
    expect(list).not.toHaveBeenCalled()
    expect(getAvailable).not.toHaveBeenCalled()
    const groupSelect = wrapper.findAllComponents(Select).find(select =>
      select.props('options').some((option: SelectOption) => option.label === 'All groups'))!
    groupSelect.vm.$emit('open')
    groupSelect.vm.$emit('open')
    await flushPromises()
    expect(getAvailable).toHaveBeenCalledTimes(1)
    expect(groupSelect.props('options')).toContainEqual({ value: 1, label: 'default' })
    expect(list).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('retries a failed group lookup without refreshing the table', async () => {
    getAvailable.mockRejectedValueOnce(new Error('groups unavailable'))
    const wrapper = mountUsageView()
    const group = wrapper.findAllComponents(Select).find(select =>
      select.props('options').some((option: SelectOption) => option.label === 'All groups'))!
    group.vm.$emit('open')
    await flushPromises()
    await wrapper.get('[data-testid="groups-failed"] button').trigger('click')
    await flushPromises()
    expect(getAvailable).toHaveBeenCalledTimes(2)
    expect(group.props('options')).toContainEqual({ value: 1, label: 'default' })
    expect(query).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('stores only the chart preference, cancels on collapse and reuses groups across time buckets', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const toggle = wrapper.get('[data-testid="usage-charts-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    let finish!: (data: unknown) => void
    getDashboardSnapshotV2.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await toggle.trigger('click')
    await toggle.trigger('click')
    expect(getDashboardSnapshotV2.mock.calls[0][1].aborted).toBe(true)
    expect(localStorage.getItem('user-usage-charts-expanded')).toBe('0')
    finish({ trend: [{ date: 'obsolete' }], groups: [] })
    await toggle.trigger('click')
    await flushPromises()
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(2)
    expect(localStorage.getItem('user-usage-charts-expanded')).toBe('1')
    const grain = wrapper.getComponent(Select)
    grain.vm.$emit('update:modelValue', 'day')
    grain.vm.$emit('change', 'day')
    await flushPromises()
    expect(getDashboardSnapshotV2.mock.calls[2][0]).toMatchObject({ granularity: 'day', include_group_stats: false })
    expect(getStats).toHaveBeenCalledTimes(1)
    expect(query).toHaveBeenCalledTimes(1)
    wrapper.unmount()
    const revisit = mountUsageView()
    await flushPromises()
    expect(revisit.get('[data-testid="usage-charts-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(4)
    revisit.unmount()
  })

  it('isolates aggregation failures and retries each section independently while rows are available', async () => {
    localStorage.setItem('user-usage-charts-expanded', '1')
    let rejectSummary!: (error: Error) => void
    getStats.mockReturnValueOnce(new Promise((_, reject) => { rejectSummary = reject }))
    getDashboardModels.mockRejectedValueOnce(new Error('models'))
    getDashboardSnapshotV2.mockRejectedValueOnce(new Error('trend'))
    const wrapper = mountUsageView()
    await flushPromises()
    expect(wrapper.getComponent(UsageTable).props('data')).toEqual([usageLog])
    expect(wrapper.find('[data-testid="stats-failed"]').exists()).toBe(false)
    await wrapper.get('[data-testid="models-failed"] button').trigger('click')
    await flushPromises()
    expect(getDashboardModels).toHaveBeenCalledTimes(2)
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(1)
    rejectSummary(new Error('summary'))
    await flushPromises()
    await wrapper.get('[data-testid="charts-failed"] button').trigger('click')
    await flushPromises()
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(2)
    expect(getStats).toHaveBeenCalledTimes(1)
    await wrapper.get('[data-testid="stats-failed"] button').trigger('click')
    await flushPromises()
    expect(getStats).toHaveBeenCalledTimes(2)
    expect(wrapper.findAll('[data-testid$="-failed"]')).toHaveLength(0)
    expect(query).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('clears rows after a page change and retries that same page without reloading the summary', async () => {
    query.mockResolvedValueOnce({ items: [usageLog], total: 120, pages: 6 })
      .mockRejectedValueOnce(new Error('failed'))
      .mockResolvedValueOnce({ items: [{ ...usageLog, id: 43 }], total: 120, pages: 6 })
    const wrapper = mountUsageView()
    await flushPromises()
    wrapper.getComponent(Pagination).vm.$emit('update:page', 3)
    await flushPromises()
    expect(wrapper.findComponent(UsageTable).exists()).toBe(false)
    await wrapper.get('[data-testid="logs-failed"] button').trigger('click')
    await flushPromises()
    expect(query.mock.calls.map(([params]) => params.page)).toEqual([1, 3, 3])
    expect(wrapper.getComponent(UsageTable).props('data')).toMatchObject([{ id: 43 }])
    expect(getStats).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('retries only errors, caches empty pages, and resets errors once without fetching hidden logs', async () => {
    listMyErrorRequests.mockRejectedValueOnce(new Error('errors unavailable'))
    const wrapper = mountUsageView()
    await flushPromises()
    const click = async (name: string) => {
      await wrapper.findAll('button').find(btn => btn.text() === name)!.trigger('click')
      await flushPromises()
    }
    await click('Error records')
    await wrapper.get('[data-testid="errors-failed"] button').trigger('click')
    await flushPromises()
    expect(listMyErrorRequests).toHaveBeenCalledTimes(2)
    await click('Usage records')
    await click('Error records')
    expect(listMyErrorRequests).toHaveBeenCalledTimes(2)
    await click('Refresh')
    expect(listMyErrorRequests).toHaveBeenCalledTimes(3)
    expect(query).toHaveBeenCalledTimes(1)
    expect(getStats).toHaveBeenCalledTimes(1)
    await click('Reset')
    expect(listMyErrorRequests).toHaveBeenCalledTimes(4)
    expect(query).toHaveBeenCalledTimes(1)
    await click('Usage records')
    expect(query).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('retries key spending without reloading records or analytics', async () => {
    getApiKeyCosts.mockRejectedValueOnce(new Error('costs'))
    const wrapper = mountUsageView()
    await wrapper.get('[data-testid="key-costs-toggle"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="costs-failed"]').exists()).toBe(true))
    await wrapper.get('[data-testid="costs-failed"] button').trigger('click')
    await flushPromises()
    expect(getApiKeyCosts).toHaveBeenCalledTimes(2)
    expect(query).toHaveBeenCalledTimes(1)
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('includes API keys after the first page in both record filters and queries by the selected key', async () => {
    const firstPageKeys = Array.from({ length: 100 }, (_, index) => ({
      id: index + 1,
      name: `key-${index + 1}`,
    }))
    const laterKey = { id: 101, name: 'key-from-second-page' }
    list
      .mockResolvedValueOnce({ items: firstPageKeys, next_before_id: 100 })
      .mockResolvedValueOnce({ items: [laterKey], next_before_id: 0 })

    const wrapper = mountUsageView()
    await flushPromises()

    const usageKeySelect = wrapper.findAllComponents(Select).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    usageKeySelect.vm.$emit('open')
    await flushPromises()
    expect(list).toHaveBeenCalledTimes(1)
    expect(list).toHaveBeenCalledWith('', 0, expect.any(AbortSignal))
    expect(usageKeySelect.props('options')).toHaveLength(101)
    usageKeySelect.vm.$emit('loadMore')
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith('', 100, expect.any(AbortSignal))
    expect(usageKeySelect.props('options')).toHaveLength(102)
    expect(usageKeySelect.props('options')).toContainEqual({ value: laterKey.id, label: laterKey.name })

    query.mockClear()
    usageKeySelect.vm.$emit('update:modelValue', laterKey.id)
    usageKeySelect.vm.$emit('change', laterKey.id)
    await flushPromises()

    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ api_key_id: laterKey.id, page: 1 }),
      expect.anything()
    )

    await wrapper.findAll('button').find((button) => button.text() === 'Error records')!.trigger('click')
    await flushPromises()

    const errorKeySelect = wrapper.findAllComponents(Select).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    errorKeySelect.vm.$emit('open')
    await flushPromises()
    expect(errorKeySelect.props('options')).toHaveLength(102)
    expect(errorKeySelect.props('options')).toContainEqual({ value: laterKey.id, label: laterKey.name })

    listMyErrorRequests.mockClear()
    errorKeySelect.vm.$emit('update:modelValue', laterKey.id)
    errorKeySelect.vm.$emit('change', laterKey.id)
    await flushPromises()

    expect(listMyErrorRequests).toHaveBeenCalledWith(
      expect.objectContaining({ api_key_id: laterKey.id, page: 1 }),
      expect.any(AbortSignal)
    )
    expect(list).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('does not request another API key page when the user has no keys', async () => {
    list.mockResolvedValue({ items: [], next_before_id: 0 })

    const wrapper = mountUsageView()
    await flushPromises()

    const keySelect = wrapper.findAllComponents(Select).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    keySelect.vm.$emit('open')
    await flushPromises()
    keySelect.vm.$emit('open')
    keySelect.vm.$emit('loadMore')
    await flushPromises()
    expect(list).toHaveBeenCalledTimes(1)
    expect(keySelect.props('options')).toEqual([{ value: null, label: 'All API Keys' }])
    expect(getAvailable).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('cancels stale key lookups and retries only the failed cursor', async () => {
    let resolveFirst!: (value: unknown) => void
    list.mockReturnValueOnce(new Promise(resolve => { resolveFirst = resolve }))
      .mockResolvedValueOnce({ items: [{ id: 10, name: 'new' }], next_before_id: 10 })
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce({ items: [{ id: 3, name: 'new-2' }], next_before_id: 0 })
    const wrapper = mountUsageView()
    await flushPromises()
    const select = wrapper.findAllComponents(Select).find(item =>
      item.props('options').some((option: SelectOption) => option.label === 'All API Keys'))!
    select.vm.$emit('open')
    select.vm.$emit('search', 'new')
    await flushPromises()
    expect(list.mock.calls[0][2].aborted).toBe(true)
    resolveFirst({ items: [{ id: 99, name: 'old' }], next_before_id: 0 })
    await flushPromises()
    expect(select.props('options')).not.toContainEqual({ value: 99, label: 'old' })
    select.vm.$emit('loadMore')
    await flushPromises()
    expect(select.props('moreLabel')).toContain('userLoading.retry')
    select.vm.$emit('loadMore')
    await flushPromises()
    expect(list.mock.calls.slice(2).map(args => args.slice(0, 2))).toEqual([['new', 10], ['new', 10]])
    expect(select.props('options')).toHaveLength(3)
    select.vm.$emit('update:modelValue', 3)
    select.vm.$emit('search', 'different')
    await flushPromises()
    expect(select.props('options')).toContainEqual({ value: 3, label: 'new-2' })
    select.vm.$emit('search', 'last')
    wrapper.unmount()
    expect(list.mock.calls[5][2].aborted).toBe(true)
  })

  it('cancels obsolete log and aggregation requests on filter change and unmount', async () => {
    localStorage.setItem('user-usage-charts-expanded', '1')
    const wrapper = mountUsageView()
    await flushPromises()
    const select = wrapper.findAllComponents(Select).find(item =>
      item.props('options').some((option: SelectOption) => option.label === 'All API Keys'))!
    select.vm.$emit('update:modelValue', 1)
    select.vm.$emit('change', 1)
    await flushPromises()
    const signals = (index: number): AbortSignal[] => [
      query.mock.calls[index][1].signal,
      getStats.mock.calls[index][2],
      getDashboardModels.mock.calls[index][1],
      getDashboardSnapshotV2.mock.calls[index][1],
    ]
    expect(signals(0).every(signal => signal.aborted)).toBe(true)
    expect(signals(1).every(signal => !signal.aborted)).toBe(true)
    wrapper.unmount()
    expect(signals(1).every(signal => signal.aborted)).toBe(true)
  })

  it('propagates and resets the native compaction filter across page requests', async () => {
    localStorage.setItem('user-usage-charts-expanded', '1')
    const wrapper = mountUsageView()
    await flushPromises()

    expect((wrapper.vm as any).compactionOptions).toEqual([
      { value: null, label: 'All Requests' },
      { value: true, label: 'Compaction Only' },
    ])

    query.mockClear()
    getStats.mockClear()
    getDashboardModels.mockClear()
    getDashboardSnapshotV2.mockClear()

    ;(wrapper.vm as any).filters.native_compaction_v2 = true
    ;(wrapper.vm as any).applyFilters()
    await flushPromises()

    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ native_compaction_v2: true }),
      expect.anything()
    )
    expect(getStats).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }), undefined, expect.any(AbortSignal))
    expect(getDashboardModels).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }), expect.any(AbortSignal))
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }), expect.any(AbortSignal))

    query.mockClear()
    getStats.mockClear()
    getDashboardModels.mockClear()
    getDashboardSnapshotV2.mockClear()

    ;(wrapper.vm as any).resetFilters()
    await flushPromises()

    expect((wrapper.vm as any).filters.native_compaction_v2).toBeNull()
    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ native_compaction_v2: null }),
      expect.anything()
    )
    expect(getStats).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }), undefined, expect.any(AbortSignal))
    expect(getDashboardModels).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }), expect.any(AbortSignal))
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }), expect.any(AbortSignal))
  })

  it('exports csv with current filters and without admin-only fields', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    ;(wrapper.vm as any).filters.native_compaction_v2 = true

    let exportedBlob: Blob | null = null
    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn((blob: Blob | MediaSource) => {
      exportedBlob = blob as Blob
      return 'blob:usage-export'
    }) as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(exportedBlob).not.toBeNull()
    expect(query).toHaveBeenCalledWith(expect.objectContaining({
      page_size: 1000,
      sort_by: 'created_at',
      sort_order: 'desc',
      native_compaction_v2: true,
    }), expect.objectContaining({ signal: expect.any(AbortSignal) }))
    expect(clickSpy).toHaveBeenCalled()
    expect(showSuccess).toHaveBeenCalled()
    expect(csvContent.startsWith('\uFEFF')).toBe(true)
    expect(csvContent.slice(1)).toBe([
      'Time,API Key Name,Model,Reasoning Effort,Inbound Endpoint,IP Address,Type,Billing Mode,Input Tokens,Output Tokens,Cache Read Tokens,Cache Creation Tokens,Rate Multiplier,Billed Cost,Original Cost,First Token (ms),Duration (ms)',
      '2026-03-08T00:00:00Z,demo-key,gpt-5.4,-,,203.0.113.10,Sync,Token,4057,101,278272,4,1,0.09288300,0.09288300,12,345',
    ].join('\n'))
    expect(csvContent).toContain('IP Address')
    expect(csvContent).toContain('203.0.113.10')
    expect(csvContent).toContain('Billed Cost')
    expect(csvContent).toContain('Original Cost')
    expect(csvContent).not.toContain('Upstream Endpoint')
    expect(csvContent).not.toContain('account_cost')
    expect(csvContent).not.toContain('account_rate_multiplier')

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
  })

  it('keeps formula-injection protection for dangerous exported values', async () => {
    query.mockResolvedValue({
      items: [{ ...usageLog, api_key: { name: '-1+1' } }],
      total: 1,
      pages: 1,
    })
    const wrapper = mountUsageView()
    await flushPromises()

    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(csvContent).toContain(',"\'-1+1",gpt-5.4,-,')
    expect(showSuccess).toHaveBeenCalled()

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
    wrapper.unmount()
  })

  it('keeps the initial filters, sort, and filename while exporting multiple pages', async () => {
    const pageResponse = { items: [usageLog], total: 1001, pages: 2 }
    query.mockResolvedValue(pageResponse)
    const wrapper = mountUsageView()
    await flushPromises()

    const datePicker = wrapper.findComponent(DateRangePicker)
    datePicker.vm.$emit('change', { startDate: '2026-03-01', endDate: '2026-03-08', preset: null })
    await flushPromises()

    let resolveFirstPage!: (value: typeof pageResponse) => void
    const firstPage = new Promise<typeof pageResponse>((resolve) => { resolveFirstPage = resolve })
    query.mockClear()
    query.mockImplementation(params =>
      params.page_size === 1000 && params.page === 1 ? firstPage : Promise.resolve(pageResponse)
    )
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export')
    window.URL.revokeObjectURL = vi.fn()
    let filename = ''
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function () {
      filename = this.download
    })

    try {
      await wrapper.findAll('button').find((button) => button.text() === 'Export CSV')!.trigger('click')
      const initialParams = { ...query.mock.calls[0][0] }
      expect(initialParams).toMatchObject({
        page: 1, page_size: 1000, start_date: '2026-03-01', end_date: '2026-03-08',
        sort_by: 'created_at', sort_order: 'desc',
      })

      const keySelect = wrapper.findAllComponents(Select).find((select) =>
        select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
      )!
      keySelect.vm.$emit('update:modelValue', 1)
      keySelect.vm.$emit('change', 1)
      datePicker.vm.$emit('change', { startDate: '2026-04-01', endDate: '2026-04-08', preset: null })
      wrapper.findComponent(UsageTable).vm.$emit('sort', 'actual_cost', 'asc')
      await flushPromises()
      expect(query).toHaveBeenCalledWith(expect.objectContaining({
        api_key_id: 1, start_date: '2026-04-01', end_date: '2026-04-08',
        sort_by: 'actual_cost', sort_order: 'asc',
      }), expect.anything())

      resolveFirstPage(pageResponse)
      await flushPromises()

      const exportCalls = query.mock.calls.filter(([params]) => params.page_size === 1000).map(([params]) => [params])
      expect.soft(exportCalls).toEqual([[initialParams], [{ ...initialParams, page: 2 }]])
      expect.soft(filename).toBe('usage_2026-03-01_to_2026-03-08.csv')
      expect(showSuccess).toHaveBeenCalledWith('Export success')
      expect(showError).not.toHaveBeenCalled()
    } finally {
      window.URL.createObjectURL = originalCreateObjectURL
      window.URL.revokeObjectURL = originalRevokeObjectURL
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('cancels export retries when leaving the signed-in view', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    query.mockClear().mockRejectedValueOnce({ status: 429, retry_after_seconds: 60 })
    const pending = (wrapper.vm as any).exportToCSV()
    await flushPromises()
    const signal = query.mock.calls[0][1].signal
    wrapper.unmount()
    await pending
    expect(signal.aborted).toBe(true)
    expect(query).toHaveBeenCalledTimes(1)
    expect(showSuccess).not.toHaveBeenCalled()
    expect(showError).not.toHaveBeenCalled()
  })

  it('waits for Retry-After and retries the same page when export is rate limited', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    query.mockClear()
    query.mockRejectedValueOnce({ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 2 })
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.useFakeTimers()

    try {
      const exporting = (wrapper.vm as any).exportToCSV()
      await vi.advanceTimersByTimeAsync(1999)
      expect(query).toHaveBeenCalledTimes(1)
      expect(showInfo).toHaveBeenCalledWith('Rate limited')

      await vi.advanceTimersByTimeAsync(1)
      await exporting
      expect(query).toHaveBeenCalledTimes(2)
      expect(query.mock.calls[1]).toEqual(query.mock.calls[0])
      expect(clickSpy).toHaveBeenCalled()
      expect(showSuccess).toHaveBeenCalledWith('Export success')
      expect(showError).not.toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
      window.URL.createObjectURL = originalCreateObjectURL
      window.URL.revokeObjectURL = originalRevokeObjectURL
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('fails the export after repeated rate limiting', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    query.mockClear()
    query.mockRejectedValue({ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 1 })
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.useFakeTimers()

    try {
      const exporting = (wrapper.vm as any).exportToCSV()
      await vi.advanceTimersByTimeAsync(3000)
      await exporting
      expect(query).toHaveBeenCalledTimes(4)
      expect(clickSpy).not.toHaveBeenCalled()
      expect(showError).toHaveBeenCalledWith('Export failed')
      expect((wrapper.vm as any).exporting).toBe(false)
    } finally {
      vi.useRealTimers()
      vi.mocked(console.error).mockRestore()
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('exports historical image rows with image billing mode derived from image_count', async () => {
    query.mockResolvedValue({
      items: [
        {
          ...usageLog,
          request_id: 'req-user-export-legacy-image',
          actual_cost: 0.2,
          total_cost: 0.2,
          input_cost: 0,
          output_cost: 0,
          cache_creation_cost: 0,
          cache_read_cost: 0,
          input_tokens: 0,
          output_tokens: 0,
          cache_creation_tokens: 0,
          cache_read_tokens: 0,
          image_count: 1,
          model: 'gpt-image-2',
          billing_mode: null,
          ip_address: null,
        },
      ],
      total: 1,
      pages: 1,
    })

    const wrapper = mountUsageView()
    await flushPromises()

    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(csvContent).toContain('Billing Mode')
    expect(csvContent).toContain('Image')
    expect(csvContent).not.toContain(',Token,0,0,0,0,')

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
  })
})

describe('UsageView subscription feature flag', () => {
  afterEach(() => {
    appStoreState.cachedPublicSettings = { allow_user_view_error_requests: true }
  })

  function billingTypeSelect(wrapper: ReturnType<typeof mountUsageView>) {
    return wrapper.findAllComponents(Select).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'Subscription')
    )
  }

  it('offers the balance / subscription billing-type filter by default', async () => {
    const wrapper = mountUsageView()
    await flushPromises()

    expect(billingTypeSelect(wrapper)).toBeDefined()
    expect(wrapper.text()).toContain('Billing type')
    wrapper.unmount()
  })

  it('hides the billing-type filter entirely when subscriptions are disabled', async () => {
    appStoreState.cachedPublicSettings = { allow_user_view_error_requests: true, subscription_enabled: false }

    const wrapper = mountUsageView()
    await flushPromises()

    expect(billingTypeSelect(wrapper)).toBeUndefined()
    expect(wrapper.text()).not.toContain('Billing type')
    wrapper.unmount()
  })
})
