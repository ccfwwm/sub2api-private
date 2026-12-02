import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import MediaRetentionSetting from '../MediaRetentionSetting.vue'

const api = vi.hoisted(() => ({ retention: vi.fn(), setRetention: vi.fn() }))
vi.mock('@/api/media', () => ({ mediaAPI: api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'en' } }) }))

describe('media retention setting', () => {
  beforeEach(() => vi.resetAllMocks())

  it('loads the stored period, saves an edit and reloads the saved value', async () => {
    let persisted = 7
    api.retention.mockImplementation(async () => ({ retention_days: persisted }))
    api.setRetention.mockImplementation(async (days: number) => ({ retention_days: persisted = days }))
    const page = mount(MediaRetentionSetting)
    await flushPromises()
    expect(page.get('input').element.value).toBe('7')
    expect(page.get('button[type=submit]').attributes('disabled')).toBeDefined()
    await page.get('input').setValue('14')
    await page.get('form').trigger('submit')
    await flushPromises()
    expect(api.setRetention).toHaveBeenCalledWith(14)
    expect(page.get('[role=status]').text()).toBe('Saved.')
    page.unmount()
    const reloaded = mount(MediaRetentionSetting)
    await flushPromises()
    expect(reloaded.get('input').element.value).toBe('14')
    await reloaded.get('input').setValue('0')
    await reloaded.get('form').trigger('submit')
    expect(api.setRetention).toHaveBeenCalledTimes(1)
  })

  it('keeps saving disabled until the stored value is known', async () => {
    api.retention.mockRejectedValueOnce(new Error()).mockResolvedValueOnce({ retention_days: 30 })
    const page = mount(MediaRetentionSetting)
    await flushPromises()
    expect(page.get('input').attributes('disabled')).toBeDefined()
    await page.get('button[type=button]').trigger('click')
    await flushPromises()
    expect(page.get('input').element.value).toBe('30')
    expect(api.setRetention).not.toHaveBeenCalled()
  })
})
