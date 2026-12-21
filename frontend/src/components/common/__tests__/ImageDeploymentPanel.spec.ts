import { mount, flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ImageDeploymentPanel from '../ImageDeploymentPanel.vue'
const api = vi.hoisted(() => ({ default: {}, getImageDeployment: vi.fn(), requestImageDeployment: vi.fn() }))
vi.mock('@/api/admin/system', () => api)
vi.mock('@/stores', () => ({ useAppStore: () => ({ showInfo: vi.fn() }) }))
vi.mock('@/composables/useStepUp', () => ({ useStepUp: () => ({ run: vi.fn() }) }))

async function openPanel() {
  const wrapper = mount(ImageDeploymentPanel, { props: { version: '1.5.0' }, global: { stubs: {
    TotpStepUpDialog: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }
  } } })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  return wrapper
}

describe('ImageDeploymentPanel', () => {
  beforeEach(() => { vi.clearAllMocks() })
  it('requires confirmation and never automatically submits a staged release', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, current: 'v1.5.0', job: null,
      releases: [{ version: 'v1.5.1', notes: 'ready' }], rollbacks: [] })
    const wrapper = await openPanel()
    await wrapper.findAll('button').find(b => b.text() === '在线更新')!.trigger('click')
    expect(wrapper.text()).toContain('确认更新 v1.5.0 → v1.5.1')
    await wrapper.findAll('button').find(b => b.text() === '取消')!.trigger('click')
    expect(wrapper.text()).not.toContain('确认执行')
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('disables actions when the controller is unavailable', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: false, job: null })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('无法检查部署状态')
    expect(wrapper.find('select').exists()).toBe(false)
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('resumes a running job without re-submitting after reopening', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, releases: [], rollbacks: [],
      job: { action: 'deploy', version: 'v1.6.0', status: 'running', phase: 'draining_previous' } })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('等待原有请求完成')
    expect(wrapper.find('select').exists()).toBe(false)
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
