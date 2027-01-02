import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import MediaTaskHistory from '../MediaTaskHistory.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import type { MediaTaskQuery } from '@/api/media'

const api = vi.hoisted(() => ({ user: vi.fn(), page: vi.fn(), artifactAccess: vi.fn(), searchKey: vi.fn(), searchUser: vi.fn(), groups: vi.fn(), keys: vi.fn(), saveAs: vi.fn(), xlsxWrite: vi.fn(() => new Uint8Array([1])) }))
vi.mock('@/api/media', () => ({ mediaAPI: { taskPage: api.page, artifactAccess: api.artifactAccess } }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: { getById: api.user }, usage: { searchApiKeys: api.searchKey, searchUsers: api.searchUser }, groups: { list: api.groups } } }))
vi.mock('@/api', () => ({ keysAPI: { listOptions: api.keys }, userGroupsAPI: { getAvailable: async () => [{ id: 66, name: '图片音频视频分组' }] } }))
vi.mock('file-saver', () => ({ saveAs: api.saveAs }))
vi.mock('xlsx', () => ({
  utils: {
    aoa_to_sheet: vi.fn(() => ({})),
    book_new: vi.fn(() => ({})),
    book_append_sheet: vi.fn(),
    encode_cell: vi.fn(() => 'N2'),
  },
  write: api.xlsxWrite,
}))
vi.mock('vue-i18n', async (importOriginal) => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ locale: ref('zh'), t: (key: string) => key }) }))
const create = (admin = false) => mount(MediaTaskHistory, { props: { admin, startDate: '2026-10-14', endDate: '2026-10-14' }, global: { stubs: { MediaTaskDetail: true, UserBalanceHistoryModal: { name: 'UserBalanceHistoryModal', props: { user: Object, show: Boolean, hideActions: Boolean }, template: '<div />' } } } })

describe('Media task table', () => {
  beforeEach(() => {
    vi.clearAllMocks(); localStorage.clear()
    api.artifactAccess.mockResolvedValue({ url: 'https://media.example.test/artifact', expires_at: 1890000000 })
    api.groups.mockResolvedValue({ items: [{ id: 66, name: '图片音频视频分组' }] })
    api.keys.mockResolvedValue({ items: [{ id: 3, name: '自己的 Key' }], next_before_id: 0 })
    api.searchKey.mockResolvedValue([])
    api.page.mockImplementation(async (_admin: boolean, query: MediaTaskQuery) => {
      const page = query.page || 1, size = query.page_size || 20
      const count = query.status === 'failed' ? 0 : 45
      const items = Array.from({ length: Math.max(0, Math.min(size, count-(page-1)*size)) }, (_, i) => ({
        task: { id: `task-${(page-1)*size+i}`, model: 'grok-imagine-video', status: 'completed', created_at: 123, completed_at: 133, data: [], billing: { state: 'settled', accepted: '0', settled: '1', refunded: '0' } },
        media_type: 'video', api_key_name: '自己的 Key', group_name: '图片音频视频分组', user_id: 82, user_email: 'owner@test', account_name: 'supplier'
      }))
      return { items, total: count, pages: Math.max(1, Math.ceil(count/size)), page, page_size: size }
    })
  })
  it('loads 3 pages, refreshes current page, resets on a filter, and hides privileged columns', async () => {
    const w = create(); await flushPromises()
    expect(w.findAll('tbody tr')).toHaveLength(20)
    expect(w.text()).not.toContain('owner@test'); expect(w.text()).not.toContain('supplier')
    w.getComponent(Pagination).vm.$emit('update:page', 3); await flushPromises()
    expect(w.findAll('tbody tr')).toHaveLength(5)
    expect(w.text()).toContain('task-40')
    await w.findAll('button').find(b => b.text() === '刷新')!.trigger('click'); await flushPromises()
    expect(api.page.mock.lastCall?.[1].page).toBe(3)
    const status = w.findAllComponents(Select).find(c => c.props('options').some((o: { value: string }) => o.value === 'failed'))!
    status.vm.$emit('update:modelValue', 'failed'); status.vm.$emit('change', 'failed'); await flushPromises()
    expect(api.page.mock.lastCall?.[1].page).toBe(1)
    expect(w.findComponent(Pagination).exists()).toBe(false)
    w.unmount()
  })
  it('keeps user media history independent of the usage date range', async () => {
    const w = create(); await flushPromises()
    expect(api.keys).not.toHaveBeenCalled()
    await w.get('input[list="media-keys"]').trigger('focus'); await flushPromises()
    expect(api.keys).toHaveBeenCalledWith('', 0, expect.any(AbortSignal))
    await w.get('input[list="media-keys"]').setValue('自己的 Key #3'); await flushPromises()
    expect(api.page.mock.lastCall?.[1].api_key_id).toBe(3)
    await w.get('input[list="media-keys"]').setValue('other key'); await flushPromises()
    expect(api.searchKey).not.toHaveBeenCalled(); expect(api.searchUser).not.toHaveBeenCalled()
    await w.setProps({ endDate: '2026-10-15' }); await flushPromises()
    const q = api.page.mock.lastCall?.[1]
    expect(q).not.toHaveProperty('start_time')
    expect(q).not.toHaveProperty('end_time')
    w.unmount()
  })
  it('loads lightweight key options by cursor only when requested', async () => {
    api.keys.mockResolvedValueOnce({ items: [{ id: 5, name: 'A' }], next_before_id: 5 })
    const w = create(); await flushPromises()
    await w.get('input[list="media-keys"]').trigger('focus'); await flushPromises()
    await w.findAll('button').find(button => button.text() === '加载更多密钥')!.trigger('click'); await flushPromises()
    expect(api.keys).toHaveBeenLastCalledWith('', 5, expect.any(AbortSignal))
    expect(w.findAll('#media-keys option').map(option => option.attributes('value'))).toEqual(['A #5', '自己的 Key #3'])
    w.unmount()
  })
  it('keeps the administrator media task date filter inclusive of the selected end date', async () => {
    const w = create(true); await flushPromises()
    await w.setProps({ endDate: '2026-10-15' }); await flushPromises()
    const q = api.page.mock.lastCall?.[1]
    expect(new Date(q.end_time).getTime()-new Date(q.start_time).getTime()).toBe(2*86400000)
    w.unmount()
  })
  it('opens read-only balance history from a media task and allows retry after failure', async () => {
    const w = create(true); await flushPromises()
    const user = { id: 82, email: 'owner@test' }
    api.user.mockRejectedValueOnce(new Error()).mockResolvedValueOnce(user)
    const button = w.get('tbody button[aria-haspopup="dialog"]')
    await button.trigger('click'); await flushPromises()
    expect(w.get('[role="alert"]').text()).toContain('无法读取用户')
    await button.trigger('click'); await flushPromises()
    expect(api.user).toHaveBeenCalledWith(82, true)
    expect(w.getComponent({ name: 'UserBalanceHistoryModal' }).props()).toMatchObject({ user, show: true, hideActions: true })
    w.unmount()
  })
  it('shows administrator names and persists optional cost columns', async () => {
    const w = create(true); await flushPromises()
    expect(w.text()).toContain('owner@test'); expect(w.text()).toContain('supplier')
    await w.findAll('button').find(b => b.text() === '列设置')!.trigger('click')
    const label = w.findAll('label').find(l => l.text() === '账号成本')!
    await label.get('input').setValue(true)
    expect(JSON.parse(localStorage.getItem('admin-media-hidden-columns')!)).not.toContain('cost')
    w.unmount()
  })
  it('distinguishes local pending, upstream submission and upstream processing', async () => {
    api.page.mockResolvedValueOnce({ items: ['local_pending','submitting','upstream_accepted','reconciling'].map((phase,i) => ({task:{id:`phase-${i}`,model:'video',status:phase==='upstream_accepted'?'in_progress':'queued',submission_phase:phase,created_at:123,data:[],billing:{state:'held'}}})),total:4,pages:1,page:1,page_size:20 })
    const w = create(); await flushPromises()
    const rows = w.findAll('tbody tr')
    expect(rows[0].text()).toContain('本站待提交')
    expect(rows[1].text()).toContain('提交上游中')
    expect(rows[2].text()).toContain('上游处理中')
    expect(rows[3].text()).toContain('受理核对中')
    w.unmount()
  })

  it('previews each media type and keeps the export link stable', async () => {
    api.page.mockResolvedValueOnce({
      items: [{
        task: { id: 'task-media', model: 'media-model', status: 'completed', created_at: 123, data: [
          { key: 'image-1', type: 'image', mime_type: 'image/png', available: true },
          { key: 'audio-1', type: 'audio', mime_type: 'audio/mpeg', available: true },
          { key: 'video-1', type: 'video', mime_type: 'video/mp4', available: true },
        ], billing: { state: 'settled', accepted: '0.10000000', settled: '0.20000000', refunded: '0.05000000' } },
        media_type: 'image', api_key_id: 8, api_key_name: '统计 Key'
      }], total: 1, pages: 1, page: 1, page_size: 20
    })
    const w = create(); await flushPromises()
    expect(w.findAll('.media-action')).toHaveLength(3)
    await w.findAll('.media-action')[0].trigger('click'); await flushPromises()
    expect(api.artifactAccess).toHaveBeenCalledWith('task-media', 'image-1', false)
    expect(document.querySelector('img[src="https://media.example.test/artifact"]')).not.toBeNull()
    const exportLink = w.find('a.media-link')
    expect(exportLink.attributes('href')).toContain('/media-playback/task-media/artifacts/image-1')
    expect(exportLink.attributes('title')).toBe(exportLink.attributes('href'))
    w.unmount()
  })

  it('exports one charge per task and requests all filtered pages without signed URLs', async () => {
    api.page.mockResolvedValue({
      items: [{ task: { id: 'task-export', model: 'image-model', status: 'completed', created_at: 123, data: [
        { key: 'one', type: 'image', mime_type: 'image/png', available: true },
        { key: 'two', type: 'image', mime_type: 'image/png', available: true },
      ], billing: { state: 'settled', accepted: '0.10000000', settled: '0.20000000', refunded: '0.05000000' } }, api_key_id: 8, api_key_name: '统计 Key' }],
      total: 1, pages: 1, page: 1, page_size: 1000
    })
    const createObjectURL = vi.fn(() => 'blob:media-export')
    Object.defineProperty(URL, 'createObjectURL', { configurable: true, value: createObjectURL })
    Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, value: vi.fn() })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
    const w = create(); await flushPromises()
    await w.findAll('button').find(button => button.text() === '导出筛选结果')!.trigger('click'); await flushPromises()
    expect(api.page).toHaveBeenLastCalledWith(false, expect.objectContaining({ page: 1, page_size: 1000 }))
    expect(api.artifactAccess).not.toHaveBeenCalled()
    expect(api.saveAs).toHaveBeenCalledOnce()
    expect(click).toHaveBeenCalled()
    click.mockRestore(); w.unmount()
  })

  it('filters media types on the server and resets the current page without reading any files', async () => {
    const w = create()
    await flushPromises()
    w.getComponent(Pagination).vm.$emit('update:page', 2)
    await flushPromises()
    await w.findAll('button').find(b => b.text() === '音频')!.trigger('click')
    await flushPromises()
    expect(api.page.mock.lastCall?.[1]).toMatchObject({ media_type: 'audio', page: 1 })
    expect(api.artifactAccess).not.toHaveBeenCalled()
    expect(w.find('img, audio, video').exists()).toBe(false)
    await w.findAll('button').find(b => b.text() === '重置')!.trigger('click')
    await flushPromises()
    expect(api.page.mock.lastCall?.[1]).not.toHaveProperty('media_type')
    w.unmount()
  })

  it('keeps expired files and financial status distinct in the task list', async () => {
    api.page.mockResolvedValueOnce({
      items: [{
        task: {
          id: 'expired', model: 'gpt-image-2', status: 'completed', delivery_state: 'expired', created_at: 123,
          data: [{ key: 'one', type: 'image', available: false, unavailable_reason: 'expired_after_download' }],
          billing: { state: 'settled', reserved: '0.04', settled: '0.04' }
        }
      }], total: 1, pages: 1
    })
    const w = create()
    await flushPromises()
    const row = w.get('tbody tr')
    expect(row.text()).toContain('生成完成')
    expect(row.text()).toContain('成品已过期')
    expect(row.text()).toContain('已结算')
    expect(row.text()).toContain('$0.04')
    expect(row.find('.media-action, .media-link').exists()).toBe(false)
    expect(row.find('[data-testid="media-task-details"]').exists()).toBe(true)
    w.unmount()
  })
})
