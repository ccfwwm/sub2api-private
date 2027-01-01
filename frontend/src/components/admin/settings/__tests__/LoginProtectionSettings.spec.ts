import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import settings from '@/i18n/locales/zh/admin/settings'
import LoginProtectionSettings from '../LoginProtectionSettings.vue'

const api = vi.hoisted(() => ({
  getSettings: vi.fn(), listBans: vi.fn(), listAllowlist: vi.fn(), addAllowlist: vi.fn(), deleteAllowlist: vi.fn(), unban: vi.fn(), syncIP: vi.fn(), retryOutstanding: vi.fn()
}))
vi.mock('@/api/admin/loginProtection', () => api)
vi.mock('@/components/auth/TotpStepUpDialog.vue', () => ({ default: { template: '<div />' } }))

const ip = '192.0.2.5'
const list = (active: boolean, firewall: string, nginx: string) => ({
  items: [{ ip, active, revision: active ? 1 : 2, reason: 'reserved_email_prefix', banned_at: '2026-01-02', updated_at: '2026-01-03', firewall_status: firewall, nginx_status: nginx }],
  total: 1,
  summary: { outstanding: Number(firewall !== 'applied' || nginx !== 'applied'), failed: Number(nginx === 'failed'), delayed: 0 }
})

function form() {
  return mount(LoginProtectionSettings, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { admin: settings } }, missingWarn: false })],
      stubs: { Toggle: true, Pagination: true, ConfirmDialog: { props: ['show'], template: '<button v-if="show" id="confirm" @click="$emit(\'confirm\')"/>' } }
    }
  })
}

describe('login ban synchronization', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.resetAllMocks()
    api.getSettings.mockResolvedValue({ auto_ban_enabled: true, cooldown_enabled: false, failure_threshold: 3, failure_retention_minutes: 60, reset_idle_minutes: 120, cooldown_minutes: [1] })
    api.listAllowlist.mockResolvedValue([])
  })
  afterEach(() => vi.useRealTimers())

  it('pauses polling when another settings tab is selected and keeps the policy draft', async () => {
    api.listBans.mockResolvedValue(list(true, 'pending', 'pending'))
    const wrapper = form()
    await flushPromises()
    await wrapper.setProps({ active: false })
    await vi.advanceTimersByTimeAsync(10000)
    expect(api.listBans).toHaveBeenCalledTimes(1)
    await wrapper.setProps({ active: true })
    await flushPromises()
    expect(api.getSettings).toHaveBeenCalledTimes(1)
    expect(api.listBans).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('waits for both layers on removal and resyncs the unblocked state', async () => {
    api.listBans.mockResolvedValueOnce(list(true, 'applied', 'applied'))
      .mockResolvedValueOnce(list(false, 'applied', 'pending'))
      .mockResolvedValue(list(false, 'applied', 'applied'))
    api.unban.mockResolvedValue(true)
    api.syncIP.mockResolvedValue(true)
    const wrapper = form()
    await flushPromises()
    await wrapper.get('[data-testid="ban-unban"]').trigger('click')
    expect(api.unban).not.toHaveBeenCalled()
    await wrapper.get('#confirm').trigger('click')
    await flushPromises()
    expect(api.unban).toHaveBeenCalledWith(ip, 1)
    expect(wrapper.text()).toContain('待解封')
    expect(wrapper.text()).not.toContain('所有记录已同步')
    await vi.advanceTimersByTimeAsync(2000)
    expect(wrapper.get('tbody').text().match(/已解封/g)).toHaveLength(2)
    expect(wrapper.text()).toContain('所有记录已同步')
    expect(wrapper.get('[data-testid="ban-sync"]').text()).toBe('同步解封')
    await wrapper.get('[data-testid="ban-sync"]').trigger('click')
    await flushPromises()
    expect(api.syncIP).toHaveBeenCalledWith(ip, 2)
    wrapper.unmount()
  })

  it('tracks partial failures and stops refreshing after leaving the page', async () => {
    api.listBans.mockResolvedValue(list(true, 'applied', 'failed'))
    api.syncIP.mockResolvedValue(true)
    const wrapper = form()
    await flushPromises()
    await wrapper.get('[data-testid="ban-sync"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('封禁失败')
    expect(wrapper.text()).not.toContain('所有记录已同步')
    await vi.advanceTimersByTimeAsync(10000)
    expect(api.listBans).toHaveBeenCalledTimes(3)
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(30000)
    expect(api.listBans).toHaveBeenCalledTimes(3)
  })

  it('does not report success when no record changed', async () => {
    api.listBans.mockResolvedValue(list(true, 'applied', 'applied'))
    api.syncIP.mockResolvedValue(false)
    const wrapper = form()
    await flushPromises()
    await wrapper.get('[data-testid="ban-sync"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('没有可提交的变更')
    expect(wrapper.text()).not.toContain('所有记录已同步')
    wrapper.unmount()
  })
})
