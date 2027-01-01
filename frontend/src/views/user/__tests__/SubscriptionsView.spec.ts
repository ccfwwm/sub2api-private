import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import SubscriptionsView from '../SubscriptionsView.vue'

const getMySubscriptions = vi.hoisted(() => vi.fn())
vi.mock('@/api/subscriptions', () => ({ default: { getMySubscriptions } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({}) }))
vi.mock('vue-router', () => ({ useRouter: () => ({}) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

it('distinguishes a failed full subscription history request from no subscriptions', async () => {
  getMySubscriptions.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce([])
  const wrapper = mount(SubscriptionsView, {
    global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } },
  })
  expect(wrapper.find('[role="status"]').exists()).toBe(true)
  await flushPromises()
  expect(wrapper.text()).not.toContain('userSubscriptions.noActiveSubscriptions')
  await wrapper.get('[role="alert"] button').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('userSubscriptions.noActiveSubscriptions')
  expect(getMySubscriptions).toHaveBeenCalledTimes(2)
  wrapper.unmount()
})
