import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { expect, it, vi } from 'vitest'
import { useLazyPanel } from '../useLazyPanel'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('retries a failed optional import in place and applies the latest parameters', async () => {
  const load = vi.fn().mockRejectedValueOnce(new Error('unavailable'))
    .mockResolvedValueOnce(defineComponent({ props: ['page'], template: '<div>{{ page }}</div>' }))
  const wrapper = mount(defineComponent({
    props: ['page'],
    setup: () => ({ Panel: useLazyPanel(load) }),
    template: '<component :is="Panel" :page="page" />',
  }), { props: { page: 3 }, global: { config: { errorHandler: vi.fn() } } })
  await flushPromises()
  expect(wrapper.text()).toContain('userLoading.panelFailed')
  await wrapper.setProps({ page: 4 })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(load).toHaveBeenCalledTimes(2)
  expect(wrapper.text()).toBe('4')
  wrapper.unmount()
})
