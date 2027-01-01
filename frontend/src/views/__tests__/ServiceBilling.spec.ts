import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import ServiceBilling from '../ServiceBilling.vue'

const get = vi.fn()
vi.mock('vue-router', () => ({ useRoute: () => ({ meta: {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/client', () => ({ apiClient: { get: (...args: unknown[]) => get(...args) } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))

it('starts independent reads together and cancels the billing view on unmount', async () => {
  let resolve!: (value: unknown) => void
  get.mockReturnValueOnce(new Promise(done => { resolve = done }))
    .mockResolvedValueOnce({ data: [] })
    .mockResolvedValueOnce({ data: { authorizations: [], balance: 1111 } })
  const wrapper = mount(ServiceBilling)
  expect(get.mock.calls.map(([path]) => path)).toEqual([
    '/service-billing/products', '/service-billing/orders', '/service-billing/account'
  ])
  resolve({ data: [] })
  await flushPromises()
  expect(wrapper.text()).toContain('1111')
  wrapper.unmount()
  for (const [, options] of get.mock.calls) expect(options.signal.aborted).toBe(true)
})
