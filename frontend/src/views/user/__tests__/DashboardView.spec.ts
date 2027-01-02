import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import DashboardView from '../DashboardView.vue'

const { stats, charts, recent, quotas, refreshUser } = vi.hoisted(() => ({
  stats: vi.fn(), charts: vi.fn(), recent: vi.fn(), quotas: vi.fn(), refreshUser: vi.fn()
}))
vi.mock('@/api/usage', () => ({
  usageAPI: { getDashboardStats: stats, getDashboardSnapshotV2: charts, query: recent }
}))
vi.mock('@/components/user/dashboard/UserDashboardCharts.vue', () => ({
  __esModule: true,
  default: {
    name: 'UserDashboardCharts',
    props: ['trend', 'failed'],
    emits: ['refresh', 'granularity-change', 'update:granularity'],
    template: '<div data-test="charts">{{ trend[0]?.date }} {{ failed }}</div>'
  },
}))
vi.mock('@/api/user', () => ({ getMyPlatformQuotas: quotas }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, args?: { section?: string }) => args?.section || key })
}))

const defaults = { payment_enabled: true, payment_balance_disabled: false, model_plaza_enabled: true }
const app = reactive({ cachedPublicSettings: { ...defaults } })
const auth = reactive({ user: { id: 1, balance: 12 }, isSimpleMode: false, refreshUser })
const view = (includeHero = false) => mount(DashboardView, {
  global: {
    stubs: {
      AppLayout: { template: '<main><slot /></main>' },
      DashboardHero: includeHero ? false : { template: '<nav><slot /></nav>' },
      HomeOrbit: true,
      Icon: true,
      RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
      UserDashboardStats: {
        props: ['stats', 'balance', 'platformQuotas', 'loading'],
        template: '<div data-test="stats">{{ balance }} {{ stats?.today_requests }} {{ platformQuotas?.[0]?.platform }} {{ loading }}</div>'
      },
      UserDashboardRecentUsage: {
        props: ['data', 'loading'],
        template: '<div data-test="recent">{{ data[0]?.model }} {{ loading }}</div>'
      },
      UserDashboardQuickActions: { template: '<div data-test="quick" />' }
    }
  }
})

beforeEach(() => {
  vi.resetAllMocks()
  app.cachedPublicSettings = { ...defaults }
  auth.user = { id: 1, balance: 12 }
  auth.isSimpleMode = false
  stats.mockResolvedValue({ today_requests: 123 })
  recent.mockResolvedValue({ items: [{ model: 'model-a' }] })
  charts.mockResolvedValue({ trend: [{ date: 'day-a' }] })
  quotas.mockResolvedValue({ platform_quotas: [{ platform: 'platform-a' }] })
  refreshUser.mockResolvedValue(null)
})

describe('DashboardView independent panels', () => {
  it('puts enabled actions first and respects billing and simple mode', async () => {
    const wrapper = view()
    const links = () => wrapper.findAll('nav a').map(a => a.attributes('href'))
    expect(links()).toEqual(['/purchase', '/docs', '/keys', '/model-plaza?embedded=1'])
    expect(wrapper.get('nav a').text()).toBe('nav.recharge')
    app.cachedPublicSettings.payment_balance_disabled = true
    await flushPromises()
    expect(wrapper.get('nav a').text()).toBe('nav.subscribe')
    auth.isSimpleMode = true
    await flushPromises()
    expect(links()).not.toContain('/purchase')
    auth.isSimpleMode = false
    app.cachedPublicSettings.payment_enabled = app.cachedPublicSettings.model_plaza_enabled = false
    await flushPromises()
    expect(links()).toEqual(['/docs', '/keys'])
    wrapper.unmount()
  })

  it('shows only available funds and reacts to balance changes without a reload', async () => {
    Object.assign(auth.user, { balance: 71.07, frozen_balance: 12 })
    const wrapper = view(true)
    const balance = () => wrapper.get('.dashboard-hero .balance').text()
    expect(balance()).toContain('$71.07')
    expect(balance()).not.toContain('dashboard.topUpHint')
    auth.user.balance = 0
    await flushPromises()
    expect(balance()).toContain('$0.00')
    expect(balance()).toContain('dashboard.topUpHint')
    expect(wrapper.get('.dashboard-hero__actions a').attributes('href')).toBe('/purchase')
    auth.user.balance = 0.0003
    await flushPromises()
    expect(balance()).toContain('$0.0003')
    expect(balance()).not.toContain('dashboard.topUpHint')
    auth.user.balance = -0.5
    await flushPromises()
    expect(balance()).toContain('-$0.50')
    expect(balance()).toContain('dashboard.topUpHint')
    wrapper.unmount()
  })

  it('never prompts for unavailable top-ups or missing balance information', async () => {
    auth.user.balance = 0
    app.cachedPublicSettings.payment_balance_disabled = true
    const wrapper = view(true)
    expect(wrapper.text()).not.toContain('dashboard.topUpHint')
    expect(wrapper.get('.dashboard-hero__actions a').text()).toBe('nav.subscribe')
    app.cachedPublicSettings.payment_balance_disabled = false
    app.cachedPublicSettings.payment_enabled = false
    await flushPromises()
    expect(wrapper.text()).not.toContain('dashboard.topUpHint')
    expect(wrapper.find('a[href="/purchase"]').exists()).toBe(false)
    app.cachedPublicSettings.payment_enabled = true
    auth.isSimpleMode = true
    await flushPromises()
    expect(wrapper.find('.dashboard-hero .balance').exists()).toBe(false)
    auth.isSimpleMode = false
    auth.user.balance = Number.NaN
    await flushPromises()
    expect(wrapper.find('.dashboard-hero .balance').exists()).toBe(false)
    wrapper.unmount()
  })

  it('renders the other sections during a slow overview and retries only that section on failure', async () => {
    let fail!: (error: Error) => void
    stats.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
    const wrapper = view()
    await vi.waitFor(() => expect(wrapper.find('[data-test="charts"]').exists()).toBe(true))
    expect(wrapper.get('[data-test="stats"]').text()).toContain('platform-a true')
    expect(wrapper.get('[data-test="recent"]').text()).toContain('model-a')
    expect(wrapper.get('[data-test="charts"]').text()).toContain('day-a')
    expect(wrapper.find('[data-test="quick"]').exists()).toBe(true)
    fail(new Error('timeout'))
    await flushPromises()
    expect(wrapper.get('[role="status"]').text()).toContain('dashboard.userOverview')
    await wrapper.get('[role="status"] button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="stats"]').text()).toContain('123')
    expect(wrapper.find('[role="status"]').exists()).toBe(false)
    expect(stats).toHaveBeenCalledTimes(2)
    for (const method of [recent, charts, quotas]) expect(method).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('retains prior values for failed refreshes and clears charts when the range changes', async () => {
    const wrapper = view()
    await vi.waitFor(() => expect(wrapper.find('[data-test="charts"]').exists()).toBe(true))
    for (const method of [stats, recent, charts, quotas]) method.mockRejectedValueOnce(new Error('offline'))
    const plot = wrapper.getComponent({ name: 'UserDashboardCharts' })
    plot.vm.$emit('refresh')
    await flushPromises()
    expect(wrapper.findAll('[role="status"]')).toHaveLength(4)
    expect(wrapper.text()).toContain('userLoading.stale')
    expect(wrapper.get('[data-test="stats"]').text()).toContain('123 platform-a')
    expect(wrapper.get('[data-test="recent"]').text()).toContain('model-a')
    expect(wrapper.get('[data-test="charts"]').text()).toContain('day-a')
    charts.mockRejectedValueOnce(new Error('offline'))
    plot.vm.$emit('update:granularity', 'hour')
    plot.vm.$emit('granularity-change')
    await flushPromises()
    expect(charts.mock.calls[2][0].granularity).toBe('hour')
    expect(wrapper.get('[data-test="charts"]').text()).not.toContain('day-a')
    expect(wrapper.get('[data-test="charts"]').text()).toContain('true')
    wrapper.unmount()
  })

  it('clears old account data and rejects late results on user changes or unmount', async () => {
    let finish!: (result: unknown) => void
    recent.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = view()
    await vi.waitFor(() => expect(wrapper.find('[data-test="charts"]').exists()).toBe(true))
    auth.user = { id: 1, balance: 13 }
    await flushPromises()
    expect(stats).toHaveBeenCalledTimes(1)
    auth.isSimpleMode = true
    stats.mockRejectedValueOnce(new Error('offline'))
    recent.mockResolvedValueOnce({ items: [{ model: 'model-b' }] })
    auth.user = { id: 2, balance: 3 }
    expect(recent.mock.calls[0][1].signal.aborted).toBe(true)
    finish({ items: [{ model: 'model-a' }] })
    await flushPromises()
    expect(quotas).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).not.toContain('platform-a')
    expect(wrapper.text()).not.toContain('123')
    expect(wrapper.get('[data-test="recent"]').text()).toContain('model-b')
    wrapper.unmount()
    expect(charts.mock.calls[1][1].aborted).toBe(true)
    expect(stats.mock.calls[1][0].aborted).toBe(true)
    expect(recent.mock.calls[1][1].signal.aborted).toBe(true)
  })
})
