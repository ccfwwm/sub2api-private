import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import AvailableChannelsView from '../AvailableChannelsView.vue'

const api = vi.hoisted(() => ({ list: vi.fn(), rates: vi.fn(), error: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: api.error }) }))
vi.mock('@/api/channels', () => ({ default: { getAvailable: api.list } }))
vi.mock('@/api/groups', () => ({ default: { getUserGroupRates: api.rates } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<slot />' } }))
vi.mock('@/components/layout/TablePageLayout.vue', () => ({ default: { template: '<slot name="filters" /><slot name="table" />' } }))
vi.mock('@/components/channels/AvailableChannelsTable.vue', () => ({
  default: { props: ['rows', 'loading', 'userGroupRates'], template: '<div>{{ loading ? "busy" : rows[0]?.name }} {{ userGroupRates[1] }}</div>' },
}))

it('shows channels without waiting for optional rates and ignores old rates after refreshing', async () => {
  let resolve!: (data: Record<number, number>) => void
  api.rates.mockReturnValueOnce(new Promise(r => { resolve = r })).mockResolvedValueOnce({ 1: 0.5 })
  api.list.mockResolvedValue([{ name: 'A' }])
  const w = mount(AvailableChannelsView, { global: { stubs: { Icon: true } } })
  await flushPromises()
  expect(w.text()).toBe('A')
  await w.get('button').trigger('click')
  await flushPromises()
  expect(api.rates.mock.calls[0][0].aborted).toBe(true)
  resolve({ 1: 0.9 })
  await flushPromises()
  expect(w.text()).toBe('A 0.5')
  w.unmount()
  expect(api.list.mock.calls[1][0].signal.aborted).toBe(true)
})
