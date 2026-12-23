import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import VersionBadge from '../VersionBadge.vue'

const auth = vi.hoisted(() => ({ isAdmin: true }))

vi.mock('@/stores', () => ({
  useAuthStore: () => auth
}))

vi.mock('../ImageDeploymentPanel.vue', () => ({
  default: {
    props: ['version'],
    template: '<button data-testid="image-deployment-panel">镜像部署 {{ version }}</button>'
  }
}))

describe('VersionBadge', () => {
  beforeEach(() => {
    auth.isAdmin = true
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('uses the image deployment panel for administrators', () => {
    const wrapper = mount(VersionBadge, { props: { version: '1.5.12' } })

    expect(wrapper.get('[data-testid="image-deployment-panel"]').text()).toContain('1.5.12')
    expect(wrapper.text()).not.toContain('更新失败')
    wrapper.unmount()
  })

  it('shows only the static version to non-admins', () => {
    auth.isAdmin = false

    const wrapper = mount(VersionBadge, { props: { version: 'v1.5.12' } })

    expect(wrapper.text()).toBe('v1.5.12')
    expect(wrapper.find('[data-testid="image-deployment-panel"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('still exposes the image deployment panel when no version is available', () => {
    const wrapper = mount(VersionBadge)

    expect(wrapper.get('[data-testid="image-deployment-panel"]').exists()).toBe(true)
    wrapper.unmount()
  })
})
