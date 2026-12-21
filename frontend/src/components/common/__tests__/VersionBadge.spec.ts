import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import VersionBadge from '../VersionBadge.vue'

const mocks = vi.hoisted(() => ({
  auth: { isAdmin: true }, get: vi.fn(), request: vi.fn(), info: vi.fn()
}))
vi.mock('@/stores', () => ({
  useAuthStore: () => mocks.auth,
  useAppStore: () => ({ showInfo: mocks.info, showError: vi.fn() })
}))
vi.mock('@/api/admin/system', () => ({
  default: {}, getImageDeployment: mocks.get, requestImageDeployment: mocks.request
}))
vi.mock('@/composables/useStepUp', () => ({ useStepUp: () => ({ run: (fn: () => unknown) => fn() }) }))

function mountBadge() {
  return mount(VersionBadge, {
    props: { version: '1.5.0' },
    global: { stubs: {
      TotpStepUpDialog: true,
      BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }
    } }
  })
}
describe('VersionBadge', () => {
  beforeEach(() => {
    mocks.auth.isAdmin = true
    mocks.get.mockResolvedValue({ enabled: true, current: 'v1.5.0', job: null,
      releases: [{ version: 'v1.6.0', notes: 'release notes' }, { version: 'v1.5.1' }],
      rollbacks: ['v1.4.4', 'v1.4.3'] })
    mocks.request.mockResolvedValue({ job: { id: 'test', status: 'queued', phase: 'received' } })
  })
  afterEach(() => { vi.clearAllMocks() })
  it('shows only the version to non-admins', () => {
    mocks.auth.isAdmin = false
    const wrapper = mountBadge()
    expect(wrapper.text()).toBe('v1.5.0')
    expect(mocks.get).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it.each([
    ['deploy', 'release-version', 'v1.5.1', '在线更新'],
    ['rollback', 'rollback-version', 'v1.4.3', '回退版本']
  ])('confirms the selected target before %s', async (action, select, version, label) => {
    const wrapper = mountBadge()
    await flushPromises()
    expect(wrapper.text()).toBe('v1.5.0')
    expect(wrapper.find('[aria-label="有新版本"]').exists()).toBe(true)
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('release notes')
    await wrapper.get('#' + select).setValue(version)
    await wrapper.findAll('button').find(b => b.text() === label)!.trigger('click')
    expect(mocks.request).not.toHaveBeenCalled()
    await wrapper.findAll('button').find(b => b.text() === '确认执行')!.trigger('click')
    await flushPromises()
    expect(mocks.request).toHaveBeenCalledWith({ action, version, current_version: 'v1.5.0', confirm: true })
    wrapper.unmount()
  })
})
