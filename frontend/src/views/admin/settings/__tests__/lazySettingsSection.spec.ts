import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createI18n } from 'vue-i18n'
import { lazySettingsSection } from '../lazySettingsSection'

afterEach(() => vi.useRealTimers())

it('lets an administrator retry an unavailable settings chunk without reloading the page', async () => {
  vi.useFakeTimers()
  const loaded = defineComponent({ setup: () => () => h('div', 'settings loaded') })
  const loader = vi.fn().mockRejectedValueOnce(new Error('Unavailable')).mockResolvedValue(loaded)
  const section = lazySettingsSection(loader)
  const wrapper = mount(defineComponent({ setup: () => () => h('section', [h(section)]) }), {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', missingWarn: false })],
    },
  })
  await vi.advanceTimersByTimeAsync(250)
  expect(loader).toHaveBeenCalledTimes(1)
  await wrapper.get('[role="alert"] button').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toBe('settings loaded')
  expect(loader).toHaveBeenCalledTimes(2)
  wrapper.unmount()
})
