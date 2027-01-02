import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import MediaTaskDetail from '../MediaTaskDetail.vue'
import type { MediaTaskRecord } from '@/api/media'
const api=vi.hoisted(()=>({review:vi.fn(),refund:vi.fn(),verifyCost:vi.fn(),reconcile:vi.fn(),detail:vi.fn(),exportTask:vi.fn(),artifactAccess:vi.fn(),userDetail:vi.fn()}))
vi.mock('@/api/media',()=>({mediaAPI:api}))
vi.mock('vue-i18n',()=>({useI18n:()=>({locale:ref('zh')})}))
const record={task:{id:'task-a',model:'MinimaxH3-2K',status:'unknown',created_at:123,billing:{version:7,quantities:{},state:'manual_review',accepted:'0',settled:'0',refunded:'0'},data:[]}} as unknown as MediaTaskRecord
const create=(admin=true)=>mount(MediaTaskDetail,{attachTo:document.body,props:{record,admin},global:{stubs:{BaseDialog:{template:'<div><slot /></div>'},RouterLink:{props:['to'],template:'<a :href="to"><slot /></a>'}}}})
describe('Media administrative review',()=>{
 beforeEach(()=>{vi.clearAllMocks();api.detail.mockResolvedValue({record,request:{},response:{}});api.userDetail.mockResolvedValue({record});api.review.mockResolvedValue({})})
 it('hides administrative actions from ordinary users',()=>{const w=create(false);expect(w.find('[data-testid="task-panel-evidence"]').exists()).toBe(false);expect(w.find('[data-testid="accounting-panel"]').exists()).toBe(false);expect(api.detail).not.toHaveBeenCalled();w.unmount()})
 it('defaults an unknown task to failed with full return without asking for a refund amount',async()=>{
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-accounting"]').trigger('click')
  await w.get('[data-testid="accounting-submit"]').trigger('click');expect(api.review).not.toHaveBeenCalled()
  expect(w.find('input[inputmode="decimal"]').exists()).toBe(false)
  await w.get('input[placeholder^="操作原因"]').setValue('上游明确返回503')
  await w.get('[data-testid="accounting-submit"]').trigger('click');await flushPromises()
  expect(api.review).toHaveBeenCalledWith('task-a','failed','0','上游明确返回503',7,expect.any(String));expect(api.refund).not.toHaveBeenCalled();expect(w.emitted('updated')).toHaveLength(1);w.unmount()
 })
 it('refreshes a version conflict and preserves the chosen charge and reason for review',async()=>{
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-accounting"]').trigger('click');api.review.mockRejectedValueOnce({status:409,error:{message:'version_conflict'}})
  api.detail.mockResolvedValue({record:{...record,task:{...record.task,billing:{...record.task.billing,version:8}}},request:{},response:{}})
  await w.get('[aria-label="任务状态"]').setValue('completed');await w.get('[aria-label="账务处理"]').setValue('charge')
  await w.get('input[inputmode="decimal"]').setValue('0.2');await w.get('input[placeholder^="操作原因"]').setValue('核对已完成')
  await w.get('[data-testid="accounting-submit"]').trigger('click');await flushPromises()
  expect(w.get('[role="alert"]').text()).toContain('已刷新最新数据');expect(w.get('input[inputmode="decimal"]').element.value).toBe('0.2')
  await w.get('[data-testid="accounting-submit"]').trigger('click');await flushPromises()
  expect(api.review).toHaveBeenLastCalledWith('task-a','completed','0.2','核对已完成',8,expect.any(String));w.unmount()
 })
 it('reconciles an unknown task using the upstream ID recorded in its acceptance response',async()=>{
  api.detail.mockResolvedValue({record,submission:{stage:'accepted',response:{data:{task_id:'provider-task-9'}}}})
  api.reconcile.mockResolvedValue({ok:true})
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-accounting"]').trigger('click')
  await w.get('[data-testid="quick-reconcile"]').trigger('click');await flushPromises()
  expect(api.reconcile).toHaveBeenCalledWith('task-a','query','provider-task-9','一键核对：仅查询已记录的上游受理任务。',7)
  expect(w.get('[role="status"]').text()).toContain('没有重新提交生成')
  expect(w.emitted('updated')).toHaveLength(1)
  w.unmount()
 })
 it('does not offer automatic reconciliation without a recorded upstream task ID',async()=>{
  api.detail.mockResolvedValue({record,submission:{stage:'attempted',response:{accepted:true}}})
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-accounting"]').trigger('click')
  expect(w.find('[data-testid="quick-reconcile"]').exists()).toBe(false)
  expect(w.text()).toContain('没有可用的上游任务 ID')
  w.unmount()
 })
 it('opens a fresh diagnostics form from a task without carrying the previous request',async()=>{
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-evidence"]').trigger('click')
  expect(w.get('[data-testid="fresh-retest"]').attributes('href')).toBe('/admin/media?tab=diagnostics')
  expect(w.get('[data-testid="fresh-retest"]').text()).toBe('重新测试')
  w.unmount()
 })
})

describe('Submission evidence', () => {
 afterEach(() => { vi.unstubAllGlobals() })
 it.each([[null,'未记录'],['prepared','准备发送'],['attempted','已尝试发送'],['accepted','上游已受理']])('distinguishes %s from actual acceptance', async (stage,label) => {
  api.detail.mockResolvedValueOnce({record,request:{images:['draft-only']},response:{},submission:stage?{stage,references:{image:4,video:1,audio:0},request_hash:'fixture-hash',request:{future_option:true}}:null})
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-evidence"]').trigger('click')
  expect(w.get('[data-testid="submission-stage"]').text()).toContain(label)
  if(stage)expect(w.get('[data-testid="submission-stage"]').text()).toContain('"video":1')
  else expect(w.get('[data-testid="submission-stage"]').text()).not.toContain('上游已受理')
  w.unmount()
 })

 it('shows incoming, normalized, prepared, upstream request and response separately with media payloads intact', async () => {
  api.detail.mockResolvedValueOnce({
   record, request: { images: ['legacy'] }, response: { status: 'in_progress' },
   incoming_request: { images: ['https://media.example.org/ref.png?variant=large'] },
   normalized_request: { images: [{ url: 'https://media.example.org/ref.png?variant=large', role: 'reference' }] },
   prepared_request: { method: 'POST', path: '/v1/videos', body: { images: ['https://media.example.org/ref.png?variant=large'] } },
   upstream_request: { method: 'POST', path: '/v1/videos', encoding: 'json', body: { images: ['https://media.example.org/ref.png?variant=large'] } },
   submission: { stage: 'attempted', response_status_code: 400, response_content_type: 'application/json', response: { error: 'invalid_request' }, references: { image: 1 }, request: {} }
  })
  const w=create();await flushPromises()
  await w.get('[data-testid="task-panel-evidence"]').trigger('click')
  expect(w.text()).toContain('1. 用户入站请求')
  expect(w.text()).toContain('2. 归一化与计费前参数')
  expect(w.text()).toContain('3. 模板准备请求')
  expect(w.text()).toContain('4. 实际上游请求')
  expect(w.text()).toContain('5. 上游提交与响应')
  expect(w.text()).toContain('HTTP 400')
  expect(w.text()).toContain('variant=large')
  const writeText = vi.fn().mockResolvedValue(undefined)
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  await w.get('[data-testid="copy-outgoing"]').trigger('click'); await flushPromises()
  expect(JSON.parse(writeText.mock.calls[0]![0])).toEqual({ images: ['https://media.example.org/ref.png?variant=large'] })
  await w.get('[data-testid="copy-response"]').trigger('click'); await flushPromises()
  expect(JSON.parse(writeText.mock.calls[1]![0])).toEqual({ error: 'invalid_request' })
  vi.unstubAllGlobals()
  w.unmount()
 })

 it('keeps the accepted submission and latest failed task response independently visible and copyable', async () => {
  const submission = { id: 'provider-task', status: 'queued' }
  const failed = { id: 'provider-task', status: 'failed', error: { code: 'internal_error', message: '生成失败', request_id: 'req-provider-failure' } }
  api.detail.mockResolvedValueOnce({
   record: { ...record, task: { ...record.task, status: 'failed' } },
   response: { status: 'stale' }, upstream_response: failed,
   submission: { stage: 'accepted', response_status_code: 200, response: submission }
  })
  const writeText = vi.fn().mockResolvedValue(undefined)
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  const w=create(); await flushPromises()
  await w.get('[data-testid="task-panel-evidence"]').trigger('click')
  const latest=w.get('[data-testid="latest-response"]')
  expect((latest.element as HTMLDetailsElement).open).toBe(true)
  expect(latest.text()).toContain('internal_error')
  expect(latest.text()).toContain('req-provider-failure')
  expect(latest.text()).not.toContain('stale')
  await w.get('[data-testid="copy-response"]').trigger('click'); await flushPromises()
  expect(JSON.parse(writeText.mock.calls[0]![0])).toEqual(submission)
  await w.get('[data-testid="copy-latest-response"]').trigger('click'); await flushPromises()
  expect(JSON.parse(writeText.mock.calls[1]![0])).toEqual(failed)
  w.unmount()
 })
})


describe('Live task details and user artifacts', () => {
 afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals(); vi.restoreAllMocks() })
 it('polls active evidence while preserving manual inputs and expanded sections, and stops at completion', async () => {
  vi.useFakeTimers(); vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const active = {...record, task:{...record.task,status:'in_progress'}} as MediaTaskRecord
  api.detail.mockResolvedValue({record:active,incoming_request:{prompt:'live'}})
  const w=create(); await flushPromises()
  await w.get('[data-testid="task-panel-accounting"]').trigger('click')
  await w.get('input[placeholder^="操作原因"]').setValue('核对草稿')
  await w.get('[data-testid="task-panel-evidence"]').trigger('click')
  const section=w.get('.evidence details').element as HTMLDetailsElement; section.open=true
  api.detail.mockResolvedValueOnce({record:{...active,task:{...active.task,status:'completed'}},incoming_request:{prompt:'updated'}})
  await vi.advanceTimersByTimeAsync(3000); await flushPromises()
  expect(w.get('input[placeholder^="操作原因"]').element.value).toBe('核对草稿')
  expect((w.get('.evidence details').element as HTMLDetailsElement).open).toBe(true)
  expect(w.text()).toContain('updated')
  const count=api.detail.mock.calls.length
  await vi.advanceTimersByTimeAsync(9000); expect(api.detail).toHaveBeenCalledTimes(count)
  w.unmount()
 })
 it('pauses user detail while hidden and resumes once without overlapping requests', async () => {
  vi.useFakeTimers()
  api.userDetail.mockClear()
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const active = {...record, task:{...record.task,status:'in_progress'}}
  api.userDetail.mockResolvedValue({record:active})
  const w=create(false); await flushPromises()
  hidden.mockReturnValue(true); document.dispatchEvent(new Event('visibilitychange'))
  await vi.advanceTimersByTimeAsync(10000)
  expect(api.userDetail).toHaveBeenCalledTimes(1)
  hidden.mockReturnValue(false); document.dispatchEvent(new Event('visibilitychange'))
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(api.userDetail).toHaveBeenCalledTimes(2)
  w.unmount()
  document.dispatchEvent(new Event('visibilitychange'))
  expect(api.userDetail).toHaveBeenCalledTimes(2)
 })
 it('stops polling when closed and ignores late responses for the old task', async () => {
  vi.useFakeTimers()
  let resolve!: (v: unknown) => void
  api.detail.mockImplementationOnce(()=>new Promise(r=>{resolve=r}))
  const w=create(); await w.setProps({record:null})
  resolve({record,incoming_request:{prompt:'stale'}}); await flushPromises()
  await vi.advanceTimersByTimeAsync(9000)
  expect(api.detail).toHaveBeenCalledTimes(1); expect(w.text()).not.toContain('stale'); w.unmount()
 })
 it.each(['image','video','audio'])('lets owners preview and download %s without an API key or admin evidence', async type => {
  const completed={...record,task:{...record.task,status:'completed',data:[{key:'result',type,mime_type:type+'/fixture',available:true}]}} as MediaTaskRecord
  api.userDetail.mockResolvedValue({record:completed})
  api.artifactAccess.mockResolvedValue({url:'/api/v1/media/playback/tasks/task-a/artifacts/result/content?access=fixture',expires_at:123})
  const w=create(false); await flushPromises()
  expect(w.find('img, audio, video').exists()).toBe(false)
  await w.findAll('button').find(b=>b.text().includes('预览'))!.trigger('click'); await flushPromises()
  expect(api.artifactAccess).toHaveBeenLastCalledWith('task-a','result',false)
  expect(w.find(type==='image'?'img':type).attributes('src')).toContain('/media/playback/')
  expect(w.get('a').attributes('href')).toContain('&download=1')
  expect(w.find('[aria-label="管理员请求与响应证据"]').exists()).toBe(false); w.unmount()
 })
})

describe('Media output and charge summary', () => {
  const completed: MediaTaskRecord = {
    media_type: 'image',
    task: {
      id: 'mt_finished', model: 'gpt-image-2', status: 'completed', delivery_state: 'expired', created_at: 1798128000,
      data: [{
        key: 'image1', type: 'image', mime_type: 'image/png', size_bytes: 694443, duration_seconds: null, content_url: '',
        available: false, unavailable_reason: 'expired', expires_at: '2026-12-31T14:05:19Z'
      }],
      billing: {
        state: 'settled', reserved: '0.04000000', accepted: '0', settled: '0.04000000', refunded: '0',
        released: '0', maximum_charge: '0.04000000', multiplier: '1', time_multiplier: '1', price_version: 'price-a',
        quantities: { successful_outputs: ['1'], task_count: ['1'] }, version: 1,
        calculation: { total: '0.04', uncapped: '0.04', items: [{ name: 'generation', unit: 'request', quantity: 1, unit_price: '0.04', raw_amount: '0.04' }] }
      }
    }
  }

  beforeEach(() => vi.clearAllMocks())

  it('distinguishes successful generation from expired output and counts a reserved charge only once', async () => {
    api.userDetail.mockResolvedValueOnce({ record: completed })
    const w = create(false)
    await flushPromises()
    expect(w.text()).toContain('生成完成')
    expect(w.get('[data-testid="media-delivery"]').classes()).toContain('attention')
    expect(w.text()).toContain('成品已过期')
    expect(w.text()).toContain('已结算')
    expect(w.get('[data-testid="net-charge"]').text()).toBe('$0.04')
    const bill = w.get('[data-testid="media-bill"]')
    expect((bill.element as HTMLDetailsElement).open).toBe(false)
    expect(bill.get('summary').text()).toContain('生成 · 1 次 × $0.04')
    expect(bill.text()).toContain('成功产物数')
    expect(w.find('a, img, video, audio').exists()).toBe(false)
    expect(api.artifactAccess).not.toHaveBeenCalled()
    expect(api.detail).not.toHaveBeenCalled()
    w.unmount()
  })

  it('only allows preview for available files, and rechecks retention when actual content is loaded', async () => {
    const file = completed.task.data[0]
    api.userDetail.mockResolvedValue({
      record: {
        ...completed,
        task: {
          ...completed.task, delivery_state: 'ready',
          data: [
            { ...file, unavailable_reason: 'expired_after_download' },
            { ...file, available: true, key: 'image2', unavailable_reason: undefined, expires_at: undefined }
          ],
          billing: { ...completed.task.billing, accepted: '0.00000001', refunded: '0.04' }
        }
      }
    })
    api.artifactAccess.mockResolvedValueOnce({ url: '/media/playback?access=fixture', expires_at: 1823456789 })
    const w = create(false)
    await flushPromises()
    expect(w.get('[data-testid="net-charge"]').text()).toBe('$0.00000001')
    expect(w.text()).toContain('下载后已到期')
    expect(w.text()).toContain('部分可用')
    expect(w.find('img').exists()).toBe(false)
    expect(api.artifactAccess).not.toHaveBeenCalled()
    const previews = w.findAll('button').filter(button => button.text() === '预览')
    expect(previews).toHaveLength(1)
    await previews[0].trigger('click')
    await flushPromises()
    expect(api.artifactAccess).toHaveBeenCalledWith('mt_finished', 'image2', false)
    await w.get('img').trigger('load')
    await flushPromises()
    expect(api.userDetail).toHaveBeenCalledTimes(2)
    expect(w.emitted('updated')).toHaveLength(1)
    w.unmount()
  })

  it('keeps evidence and billing changes separate, displaying the resulting charge before an adjustment', async () => {
    api.detail.mockResolvedValueOnce({ record: completed, incoming_request: { prompt: 'test prompt' } })
    const w = create()
    await flushPromises()
    expect(w.get('[data-testid="task-panel-overview"]').attributes('aria-pressed')).toBe('true')
    expect(w.get('[data-testid="accounting-panel"]').isVisible()).toBe(false)
    expect(w.text()).not.toContain('test prompt')
    await w.get('[data-testid="task-panel-evidence"]').trigger('click')
    expect(w.text()).toContain('test prompt')
    expect(w.get('[data-testid="accounting-panel"]').isVisible()).toBe(false)
    await w.get('[data-testid="task-panel-accounting"]').trigger('click')
    expect(w.get('[data-testid="accounting-panel"]').isVisible()).toBe(true)
    expect(w.get('[data-testid="submission-stage"]').isVisible()).toBe(false)
    await w.get('[aria-label="操作类型"]').setValue('refund')
    await w.get('[inputmode="decimal"]').setValue('0.015')
    expect(w.get('[data-testid="net-change"]').text()).toContain('$0.04 → $0.025')
    expect(api.refund).not.toHaveBeenCalled()
    expect(api.review).not.toHaveBeenCalled()
    w.unmount()
  })
})
