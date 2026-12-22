import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import VersionBadge from '../VersionBadge.vue'

const mocks = vi.hoisted(() => ({
  auth: { isAdmin: true },
  app: {
    versionLoading: false,
    currentVersion: '1.5.0',
    latestVersion: '1.5.1',
    hasUpdate: true,
    releaseInfo: { html_url: '#' },
    buildType: 'release'
  },
  fetchVersion: vi.fn(),
  clearVersionCache: vi.fn(),
  performUpdate: vi.fn(),
  restartService: vi.fn(),
  getRollbackVersions: vi.fn(),
  rollback: vi.fn()
}))

vi.mock('@/stores', () => ({
  useAuthStore: () => mocks.auth,
  useAppStore: () => ({
    ...mocks.app,
    fetchVersion: mocks.fetchVersion,
    clearVersionCache: mocks.clearVersionCache
  })
}))

vi.mock('@/api/admin/system', () => ({
  performUpdate: mocks.performUpdate,
  restartService: mocks.restartService,
  getRollbackVersions: mocks.getRollbackVersions,
  rollback: mocks.rollback
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

function mountBadge() {
  return mount(VersionBadge, {
    props: { version: '1.5.0' }
  })
}

describe('VersionBadge', () => {
  beforeEach(() => {
    mocks.auth.isAdmin = true
    mocks.app.versionLoading = false
    mocks.app.currentVersion = '1.5.0'
    mocks.app.latestVersion = '1.5.1'
    mocks.app.hasUpdate = true
    mocks.app.releaseInfo = { html_url: '#' }
    mocks.app.buildType = 'release'
    mocks.performUpdate.mockResolvedValue({ need_restart: true })
    mocks.restartService.mockResolvedValue({ boot_id: 'new-worker' })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('shows only the static version to non-admins', () => {
    mocks.auth.isAdmin = false

    const wrapper = mountBadge()

    expect(wrapper.text()).toBe('v1.5.0')
    expect(mocks.fetchVersion).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('opens the current version panel and renders update information', async () => {
    const wrapper = mountBadge()

    expect(mocks.fetchVersion).toHaveBeenCalledWith(false)
    expect(wrapper.text()).toBe('v1.5.0')

    await wrapper.get('button').trigger('click')

    expect(wrapper.text()).toContain('version.currentVersion')
    expect(wrapper.text()).toContain('version.latestVersion: v1.5.1')
    expect(wrapper.text()).toContain('version.updateNow')
    wrapper.unmount()
  })

  it('runs the update and exposes the restart action after success', async () => {
    const wrapper = mountBadge()

    await wrapper.get('button').trigger('click')
    const updateButton = wrapper.findAll('button').find((button) =>
      button.text().includes('version.updateNow')
    )
    expect(updateButton).toBeDefined()

    await updateButton!.trigger('click')
    await flushPromises()

    expect(mocks.performUpdate).toHaveBeenCalledOnce()
    expect(mocks.clearVersionCache).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain('version.restartNow')
    wrapper.unmount()
  })

  it('does not show an update action when the instance is current', async () => {
    mocks.app.hasUpdate = false

    const wrapper = mountBadge()
    await wrapper.get('button').trigger('click')

    expect(wrapper.text()).toContain('version.upToDate')
    expect(wrapper.text()).not.toContain('version.updateNow')
    wrapper.unmount()
  })
})
