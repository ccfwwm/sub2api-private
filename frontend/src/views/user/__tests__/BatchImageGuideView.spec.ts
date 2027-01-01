import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import BatchImageGuideView from '../BatchImageGuideView.vue'

const api = vi.hoisted(() => ({ keys: vi.fn(), models: vi.fn(), jobs: vi.fn(), detail: vi.fn(), items: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ fetchPublicSettings: vi.fn(), showError: vi.fn() }) }))
vi.mock('@/api', () => ({ keysAPI: { list: api.keys } }))
vi.mock('@/api/batchImage', () => ({
  listBatchImageJobs: api.jobs, listBatchImageModels: api.models, getBatchImageJob: api.detail, listBatchImageItems: api.items,
}))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<slot />' } }))
vi.mock('@/components/layout/TablePageLayout.vue', () => ({ default: { template: '<slot name="filters" />' } }))

afterEach(() => { vi.useRealTimers(); vi.restoreAllMocks() })
it('loads models only for creation and keeps active detail refresh single-flight while visible', async () => {
  vi.useFakeTimers()
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const job = { id: 'a', status: 'running', task_name: 'example' }
  api.keys.mockResolvedValue({ items: [{ id: 1, key: 'fixture', status: 'active', group: { platform: 'gemini', allow_batch_image_generation: true } }] })
  api.jobs.mockResolvedValue({ data: [job] })
  api.detail.mockResolvedValue(job)
  api.items.mockResolvedValue({ data: [] })
  api.models.mockResolvedValue({ data: [{ id: 'example' }] })
  const w = mount(BatchImageGuideView, { global: { stubs: { BaseDialog: true, SearchInput: true, Icon: true, Select: true, Teleport: true, 'i18n-t': true } } })
  try {
    await flushPromises()
    expect(api.jobs).toHaveBeenCalledTimes(1)
    expect(api.models).not.toHaveBeenCalled()
    await w.findAll('button').find(b => b.text().includes('createJob'))!.trigger('click')
    await flushPromises()
    expect(api.models).toHaveBeenCalledTimes(1)
    const vm = w.vm as unknown as { selectJob: (id: string) => void; startPolling: () => void; closeDetail: () => void; currentJob: unknown }
    vm.selectJob('a')
    await flushPromises()
    vm.startPolling()
    hidden.mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(20000)
    expect(api.detail).toHaveBeenCalledTimes(1)
    let resolve!: (value: unknown) => void
    api.detail.mockReturnValueOnce(new Promise(r => { resolve = r }))
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(16000)
    expect(api.detail).toHaveBeenCalledTimes(2)
    vm.closeDetail()
    resolve(job)
    await flushPromises()
    expect(vm.currentJob).toBeNull()
  } finally { w.unmount() }
})
