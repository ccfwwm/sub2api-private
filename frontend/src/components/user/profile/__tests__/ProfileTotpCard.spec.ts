import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import ProfileTotpCard from '../ProfileTotpCard.vue'

const getStatus = vi.hoisted(() => vi.fn())
vi.mock('@/api', () => ({ totpAPI: { getStatus } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({}) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('never presents TOTP as disabled on a failed status request', async () => {
  getStatus.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ enabled: true, feature_enabled: true })
  const wrapper = mount(ProfileTotpCard)
  await flushPromises()
  expect(wrapper.text()).not.toContain('profile.totp.notEnabled')
  await wrapper.get('[role="alert"] button').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('profile.totp.enabled')
  wrapper.unmount()
})
