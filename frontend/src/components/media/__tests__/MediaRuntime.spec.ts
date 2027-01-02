import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import MediaRuntime from '../MediaRuntime.vue'

const api = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn(), run: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: api }))
vi.mock('@/composables/useStepUp', () => ({ useStepUp: () => ({ run: api.run }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ locale: { value: 'zh' } })
}))

const base = '/admin/media/runtime-settings'
const values = {
  workers: 150, small_reserved: 24, recovery_reserved: 12, threshold_mib: 2,
  submissions: 64, budget_mib: 1024, transfer: 5, image: 8, probe: 4, retention_days: 7
}
async function view() {
  const wrapper = mount(MediaRuntime, { props: { settings: true }, global: { stubs: { Icon: true, TotpStepUpDialog: true } } })
  await flushPromises()
  return wrapper
}
beforeEach(() => {
  vi.resetAllMocks()
  api.run.mockImplementation(action => action())
  api.get.mockImplementation(async (url) => {
    if (url === base) return { data: { current: { version: 2, values }, defaults: values } }
    if (url === base + '/history') return { data: [{ version: 1, values: { ...values, workers: 64 } }] }
    return { data: { used: {}, version: 2, config: values } }
  })
})
afterEach(() => { vi.restoreAllMocks() })

describe('media runtime settings', () => {
  it('previews retention changes and saves the confirmed revision only', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)
    const wrapper = await view()
    expect(wrapper.findAll('fieldset')).toHaveLength(4)
    await wrapper.get('#media-retention_days').setValue('3')
    await wrapper.get('form').trigger('submit')
    expect(confirm).toHaveBeenCalledWith(expect.stringMatching(/7 → 3[\s\S]*立即失效/))
    expect(api.run).not.toHaveBeenCalled()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(api.run).toHaveBeenCalledOnce()
    expect(api.put).toHaveBeenCalledWith(base, { version: 2, values: { ...values, retention_days: 3 } })
    wrapper.unmount()
  })
  it('loads history as a draft and blocks invalid reservations', async () => {
    const wrapper = await view()
    await wrapper.get('details button').trigger('click')
    expect((wrapper.get('#media-workers').element as HTMLInputElement).value).toBe('64')
    expect(wrapper.get('[role="status"]').text()).toContain('1')
    await wrapper.get('#media-workers').setValue('36')
    expect(wrapper.get('.btn-primary').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit')
    expect(api.run).not.toHaveBeenCalled()
    expect(api.put).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
