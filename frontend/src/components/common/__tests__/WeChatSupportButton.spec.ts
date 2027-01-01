import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import WeChatSupportButton from '../WeChatSupportButton.vue'

const { enabled, details, copy } = vi.hoisted(() => ({ enabled: vi.fn(), details: vi.fn(), copy: vi.fn() }))
vi.mock('@/api/wechatSupport', () => ({ wechatSupportAPI: { enabled, details } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: copy }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
const options = { global: { stubs: { Teleport: true, Transition: true, Icon: true } } }

describe('private WeChat support', () => {
  beforeEach(() => { vi.useFakeTimers(); vi.clearAllMocks() })
  afterEach(() => { vi.useRealTimers() })
  it('hides the entry while disabled', async () => {
    enabled.mockResolvedValueOnce(false)
    const wrapper = mount(WeChatSupportButton, options)
    expect(enabled).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1200)
    expect(enabled).toHaveBeenCalledOnce()
    await flushPromises()
    expect(wrapper.find('button').exists()).toBe(false)
    expect(details).not.toHaveBeenCalled()
  })
  it('fetches on click, copies only the ID, and clears on Escape', async () => {
    enabled.mockResolvedValueOnce(true)
    details.mockResolvedValue({ enabled: true, wechat_id: 'sample-id', qr_code: 'data:image/png;base64,foo' })
    const wrapper = mount(WeChatSupportButton, options)
    expect(enabled).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1200)
    expect(enabled).toHaveBeenCalledOnce()
    await flushPromises()
    expect(details).not.toHaveBeenCalled()
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.get('img').attributes('src')).toBe('data:image/png;base64,foo')
    await wrapper.get('.btn-primary').trigger('click')
    expect(copy).toHaveBeenCalledWith('sample-id', 'common.wechatSupport.copied')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('sample-id')
  })
})
