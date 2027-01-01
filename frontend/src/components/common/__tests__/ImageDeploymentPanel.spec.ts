import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ImageDeploymentPanel from '../ImageDeploymentPanel.vue'
const api = vi.hoisted(() => ({ default: {}, getImageDeployment: vi.fn(), getImageReleases: vi.fn(), requestImageDeployment: vi.fn() }))
vi.mock('@/api/admin/system', () => api)
vi.mock('@/stores', () => ({ useAppStore: () => ({ showInfo: vi.fn(), showError: vi.fn() }) }))
vi.mock('@/composables/useStepUp', () => ({ StepUpCancelledError: class extends Error {}, useStepUp: () => ({ run: (fn: () => unknown) => fn() }) }))

function mountPanel() {
  return mount(ImageDeploymentPanel, { props: { version: '1.5.0' }, global: { stubs: {
    TotpStepUpDialog: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }
  } } })
}

async function openPanel() {
  const wrapper = mountPanel()
  await wrapper.get('button').trigger('click')
  await flushPromises()
  return wrapper
}

describe('ImageDeploymentPanel', () => {
  let now = Date.now()
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    vi.setSystemTime(now += 60 * 60_000)
    api.getImageReleases.mockResolvedValue({ versions: [] })
    api.getImageDeployment.mockResolvedValue({ enabled: true, current: 'v1.5.0', releases: [], rollbacks: [], job: null })
  })
  afterEach(() => { vi.useRealTimers() })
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
    api.getImageReleases.mockResolvedValue({ versions: [{ version: 'v1.5.12' }] })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('无法检查部署状态')
    expect(wrapper.text()).toContain('v1.5.12 已发布')
    expect(wrapper.text()).toContain('暂时无法确认')
    expect(wrapper.find('select').exists()).toBe(false)
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('resumes a running job without re-submitting after reopening', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, releases: [], rollbacks: [],
      job: { action: 'deploy', version: 'v1.6.0', status: 'running', phase: 'draining_previous' } })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('等待原有请求完成')
    await vi.advanceTimersByTimeAsync(5000)
    expect(api.getImageDeployment).toHaveBeenCalledTimes(2)
    expect(api.getImageReleases).toHaveBeenCalledTimes(1)
    expect(wrapper.find('select').exists()).toBe(false)
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it.each(['failed_needs_inspection', 'unknown'])('does not allow deployment after %s', async status => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, current: 'v1.5.0',
      releases: [{ version: 'v1.5.1' }], rollbacks: ['v1.4.0'],
      job: { action: 'deploy', version: 'v1.5.1', status } })
    const wrapper = await openPanel()
    const actions = wrapper.findAll('button').filter(button => ['在线更新', '回退版本'].includes(button.text()))
    expect(actions.every(button => button.attributes('disabled') !== undefined)).toBe(true)
    expect(wrapper.text()).toContain(status === 'unknown' ? '无法检查部署状态' : '请先检查服务器部署状态')
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('announces a formal release even if it is not eligible and never offers it as an action', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, current: 'v1.5.9', job: null,
      releases: [{ version: 'v1.5.10', notes: 'ready' }], rollbacks: ['v1.4.0'] })
    api.getImageReleases.mockResolvedValue({ versions: [{ version: 'v1.5.11' }] })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('v1.5.11 已发布')
    expect(wrapper.text()).toContain('暂不可在线更新')
    expect(wrapper.get('#release-version').text()).toContain('v1.5.10')
    expect(wrapper.get('#release-version').text()).not.toContain('v1.5.11')
    expect(wrapper.get('#rollback-version').text()).toContain('v1.4.0')
    await wrapper.findAll('button').find(b => b.text() === '回退版本')!.trigger('click')
    expect(wrapper.text()).toContain('此版本没有新版在线更新面板')
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('does not delay or disable host actions when the release check is slow or fails', async () => {
    api.getImageDeployment.mockResolvedValue({ enabled: true, current: 'v1.5.0', job: null,
      releases: [{ version: 'v1.5.1' }], rollbacks: [] })
    let fail!: () => void
    api.getImageReleases.mockImplementationOnce(() => new Promise((_, reject) => { fail = reject }))
    const wrapper = await openPanel()
    await wrapper.findAll('button').find(b => b.text() === '在线更新')!.trigger('click')
    fail()
    await flushPromises()
    expect(wrapper.text()).toContain('暂时无法检查 GitHub 正式版')
    api.requestImageDeployment.mockResolvedValue({ job: { action: 'deploy', version: 'v1.5.1', status: 'queued' } })
    await wrapper.findAll('button').find(b => b.text() === '确认执行')!.trigger('click')
    await flushPromises()
    expect(api.requestImageDeployment).toHaveBeenCalledWith({ action: 'deploy', version: 'v1.5.1', current_version: 'v1.5.0', confirm: true })
    expect(api.getImageReleases).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
  it('defers automatic checks, shares the public request and refreshes host eligibility on demand', async () => {
    let finish!: (data: unknown) => void
    api.getImageReleases.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const first = mountPanel()
    expect(api.getImageReleases).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1500)
    expect(api.getImageDeployment).not.toHaveBeenCalled()
    first.unmount()
    const wrapper = await openPanel()
    finish({ versions: [{ version: 'v1.5.0' }] })
    await flushPromises()
    expect(api.getImageReleases).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[aria-label="有新版本"]').exists()).toBe(false)
    await wrapper.findAll('button').find(b => b.text() === '检查更新')!.trigger('click')
    await flushPromises()
    expect(api.getImageReleases).toHaveBeenCalledTimes(2)
    expect(api.getImageDeployment).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('rechecks host eligibility immediately before posting', async () => {
    api.getImageDeployment.mockResolvedValueOnce({ enabled: true, current: 'v1.5.0', job: null,
      releases: [{ version: 'v1.5.1' }], rollbacks: [] })
    const wrapper = await openPanel()
    await wrapper.findAll('button').find(b => b.text() === '在线更新')!.trigger('click')
    await wrapper.findAll('button').find(b => b.text() === '确认执行')!.trigger('click')
    await flushPromises()
    expect(api.getImageDeployment.mock.calls.length).toBeGreaterThan(1)
    expect(api.requestImageDeployment).not.toHaveBeenCalled()
    expect(wrapper.find('#release-version').exists()).toBe(false)
    wrapper.unmount()
  })

  it('only declares the current version latest after checking both sources', async () => {
    api.getImageReleases.mockResolvedValueOnce({ versions: [{ version: '1.5.0' }] })
    const wrapper = await openPanel()
    expect(wrapper.text()).toContain('当前已是最新版本')
    wrapper.unmount()
  })
})
