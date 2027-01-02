import {beforeEach,describe,it,expect,vi} from 'vitest'
import {flushPromises,mount} from '@vue/test-utils'
import {accountMediaCapabilities,mergeDiscoveredMediaModels,newMediaCapability} from '@/types/media'
import MediaAccountModelsEditor from '../MediaAccountModelsEditor.vue'

const templateAPI = vi.hoisted(() => ({list:vi.fn(),effective:vi.fn()}))
vi.mock('@/api/media-protocols',()=>({mediaProtocolsAPI:templateAPI}))
const accountAPI = vi.hoisted(() => ({ syncUpstreamModels: vi.fn(), syncUpstreamModelsPreview: vi.fn() }))
vi.mock('@/api/admin',()=>({adminAPI:{accounts:accountAPI}}))
const mediaAPI = vi.hoisted(() => ({ pricingStatus: vi.fn().mockResolvedValue([]) }))
vi.mock('@/api/media',()=>({ mediaAPI }))
vi.mock('vue-i18n',async original=>({...await original<Record<string,unknown>>(),useI18n:()=>({locale:{value:'zh'}})}))

describe('动态媒体模板配置',()=>{
 it('defaults new model concurrency to 100 and polling to 10 seconds',()=>{const c=newMediaCapability('new');expect(c.limits.max_concurrent_tasks).toBe(100);expect(c.delivery.poll_seconds).toBe(10)})
 it('merges every discovered model idempotently and preserves existing settings',()=>{
  const existing = newMediaCapability('public'); existing.template_ref={id:'pinned',version:3};existing.enabled=true;existing.operations=['video'];existing.template_rules=[{phase:'semantic',op:'fixed',target:'quality',value:0}]
  const merged=mergeDiscoveredMediaModels([existing],['public',' new ','new','','NEW'])
  expect(merged).toHaveLength(3)
  expect(merged[0]).toEqual(existing)
  expect(merged[1]).toMatchObject({model:'new',enabled:false,adapter:'',operations:[]})
  expect(merged[1].template_ref).toBeUndefined()
  expect(mergeDiscoveredMediaModels(merged,['new','public','NEW'])).toEqual(merged)
 })
 it('does not infer a protocol from model names or upstream domains',()=>{
  const named = newMediaCapability('veo-3.1-fast')
  const renamed = newMediaCapability('veo-3.1-fast-copy')
  expect(named.adapter).toBe(''); expect(renamed.adapter).toBe('')
  expect(named.enabled).toBe(false); expect(named.duration.values).toEqual([])
  expect(accountMediaCapabilities({media_models:[named]}, {base_url:'https://img.yunfei.best'})[0].adapter).toBe('')
 })
 it('keeps explicit template references and user overrides unchanged',()=>{
  const cap=newMediaCapability('public-video'); cap.adapter='admin_template'; cap.template_ref={id:'generic-video-array',version:3}; cap.enabled=true; cap.limits.max_concurrent_tasks=7
  const [updated]=accountMediaCapabilities({media_models:[cap]}, {base_url:'https://another-upstream.invalid'})
  expect(updated).toMatchObject({adapter:'admin_template',template_ref:{id:'generic-video-array',version:3},enabled:true})
  expect(updated.limits.max_concurrent_tasks).toBe(7)
 })
 it('preserves explicit model mappings without selecting a provider adapter',()=>{
  expect(accountMediaCapabilities({media_models:[]},{model_mapping:{alias:'upstream-model'}})).toEqual([])
  const [mapped]=accountMediaCapabilities({}, {model_mapping:{alias:'upstream-model'}})
  expect(mapped).toMatchObject({model:'alias',upstream_model:'upstream-model',adapter:'',enabled:false})
 })
})

describe('账号模板输出配置',()=>{
 beforeEach(()=>{
  templateAPI.effective.mockResolvedValue([])
  templateAPI.list.mockImplementation(async (kind: string) => kind === 'bindings' ? [] : [
   {id:'multi-parts',published_version:2,config:{name:'Mixed parts',media_types:['image','audio'],operations:['image','audio']},published_config:{name:'Mixed parts',media_types:['image','audio'],operations:['image','audio']}},
   {id:'gemini-audio-parts',published_version:1,config:{name:'Audio parts',media_types:['audio'],operations:['audio']}}
  ])
 })
 async function editor(cap=newMediaCapability('arbitrary-model')) {
  const wrapper=mount(MediaAccountModelsEditor,{props:{modelValue:[cap],baseUrl:'https://example.invalid'},global:{stubs:{teleport:true, AccountTestModal:true}}})
  await flushPromises()
  return wrapper
 }
 it('requires explicit output type and operations for a multi-type template',async()=>{
  const wrapper=await editor()
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  await wrapper.get('[role="dialog"] [aria-label="协议模板"]').setValue('multi-parts')
  const selected=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(selected[0]).toMatchObject({media_type:'',operations:[],template_ref:{id:'multi-parts',version:2},enabled:false})
  await wrapper.setProps({modelValue:selected})
  await wrapper.get('[role="dialog"] [aria-label="输出媒体类型"]').setValue('audio')
  const audio=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(audio[0].media_type).toBe('audio')
  expect(audio[0].operations).toEqual([])
  await wrapper.setProps({modelValue:audio})
  await wrapper.get('[role="dialog"] [aria-label="启用操作 audio"]').setValue(true)
  const enabled=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(enabled[0]).toMatchObject({media_type:'audio',operations:['audio'],model:'arbitrary-model',upstream_model:'arbitrary-model'})
  expect(wrapper.find('[aria-label="启用操作 speech"]').exists()).toBe(false)
  wrapper.unmount()
 })
 it('uses the explicit audio-only template and preserves administrator rules',async()=>{
  const cap=newMediaCapability('looks-like-an-image-model')
  cap.template_rules=[{phase:'wire',op:'default',target:'generationConfig.speechConfig',value:{voice:'chosen'}}]
  const wrapper=await editor(cap)
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  await wrapper.get('[role="dialog"] [aria-label="协议模板"]').setValue('gemini-audio-parts')
  const selected=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(selected[0]).toMatchObject({media_type:'audio',operations:['audio'],template_ref:{id:'gemini-audio-parts',version:1},template_rules:cap.template_rules})
  await wrapper.setProps({modelValue:selected})
  await wrapper.get('[role="dialog"] [aria-label="账号模板规则覆盖"]').setValue('[{"phase":"wire","op":"default","target":"optional","value":false}]')
  const changed=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(changed[0].template_rules).toEqual([{phase:'wire',op:'default',target:'optional',value:false}])
  wrapper.unmount()
 })
 it('retains compatible explicit selections when choosing another template',async()=>{
  const cap=newMediaCapability('public')
  cap.media_type='audio';cap.operations=['audio']
  const wrapper=await editor(cap)
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  await wrapper.get('[role="dialog"] [aria-label="协议模板"]').setValue('multi-parts')
  const selected=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(selected[0]).toMatchObject({media_type:'audio',operations:['audio']})
  wrapper.unmount()
 })
 it('uses the current template for legacy references without loading history',async()=>{
  const cap=newMediaCapability('public');cap.adapter='template';cap.template_ref={id:'multi-parts',version:1};cap.media_type='audio';cap.operations=['speech']
  const wrapper=await editor(cap)
  await wrapper.findAll('button').find(button=>button.text()==='配置请求能力')!.trigger('click')
  expect(templateAPI).not.toHaveProperty('history')
  expect(wrapper.find('[aria-label="启用操作 speech"]').exists()).toBe(false)
  expect(wrapper.find('[aria-label="启用操作 image"]').exists()).toBe(true)
  expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  wrapper.unmount()
 })
 it('shows the current template and the binding that supplies it',async()=>{
  templateAPI.effective.mockResolvedValueOnce([{
   model:'arbitrary-model',account_ids:[7],template_ref:{id:'multi-parts',version:2},
   execution_template:{name:'Mixed parts',status:'enabled'},
   binding_versions:[{id:'account-model-binding',version:4}]
  }])
  templateAPI.list.mockImplementation(async (kind: string) => kind === 'bindings'
   ? [{id:'account-model-binding',config:{account_id:7,model:'arbitrary-model'}}]
   : [{id:'multi-parts',published_version:2,config:{name:'Mixed parts'},published_config:{name:'Mixed parts'}}])
  const wrapper=mount(MediaAccountModelsEditor,{props:{modelValue:[newMediaCapability('arbitrary-model')],accountId:7,account:{id:7,group_ids:[19]} as never,baseUrl:'https://example.invalid'},global:{stubs:{teleport:true, AccountTestModal:true}}})
  await flushPromises()
  expect(templateAPI.effective).toHaveBeenCalledWith(19)
  expect(wrapper.text()).toContain('Mixed parts')
  wrapper.unmount()
 })
 it('refreshes candidates without writing models until selected',async()=>{
  accountAPI.syncUpstreamModelsPreview.mockResolvedValue({models:['arbitrary-model','new-video','new-image','new-video']})
  const cap=newMediaCapability('arbitrary-model');cap.template_ref={id:'multi-parts',version:2};cap.enabled=true
  const wrapper=await editor(cap)
  await wrapper.findAll('button').find(button=>button.text()==='一键拉取全部模型')!.trigger('click')
  await flushPromises()
  expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  expect(wrapper.get('[role="status"]').text()).toContain('候选列表已刷新')
  const candidate = wrapper.get('[aria-label="模型候选"]')
  await candidate.setValue('new-video')
  await wrapper.findAll('button').find(button=>button.text()==='添加到账号')!.trigger('click')
  const added=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(added.map(item=>item.model)).toEqual(['arbitrary-model','new-video'])
  expect(added[0]).toEqual(cap)
  expect(added[1]).toMatchObject({model:'new-video',enabled:false})
  wrapper.unmount()
 })
 it('keeps bulk selection stable across renames and binds the selected models only',async()=>{
  const first=newMediaCapability('first-model'), second=newMediaCapability('second-model')
  const wrapper=await editor(first)
  await wrapper.setProps({modelValue:[first,second]})
  const modelCheckbox = wrapper.get('[aria-label="选择模型 first-model"]')
  await modelCheckbox.setValue(true)
  expect((modelCheckbox.element as HTMLInputElement).checked).toBe(true)
  expect(wrapper.text()).toContain('已选 1 个')
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  await wrapper.get('[aria-label="模型名称"]').setValue('renamed-model')
  const renamed=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(renamed[0].model).toBe('renamed-model')
  await wrapper.setProps({modelValue:renamed})
  expect(wrapper.text()).toContain('已选 1 个')
  await wrapper.get('[aria-label="批量协议模板"]').setValue('multi-parts')
  await wrapper.findAll('button').find(button=>button.text().includes('绑定所选'))!.trigger('click')
  const updated=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(updated[0]).toMatchObject({model:'renamed-model',template_ref:{id:'multi-parts',version:2},enabled:false})
  expect(updated[1].template_ref).toBeUndefined()
  expect(wrapper.text()).toContain('已选 0 个')
  wrapper.unmount()
 })
 it('allows selecting multiple models from the active media group directory',async()=>{
  templateAPI.effective.mockResolvedValueOnce([
   {model:'group-image',upstream_model:'upstream-image',media_type:'image',operations:['image'],template_ref:{id:'multi-parts',version:2},execution_template:{name:'Mixed parts',status:'enabled'}},
   {model:'group-audio',upstream_model:'upstream-audio',media_type:'audio',operations:['audio'],template_ref:{id:'gemini-audio-parts',version:1},execution_template:{name:'Audio parts',status:'enabled'}}
  ])
  mediaAPI.pricingStatus.mockResolvedValueOnce([
   {model:'group-image',operation:'image',matched:true},
   {model:'group-audio',operation:'audio',matched:true}
  ])
  const wrapper=mount(MediaAccountModelsEditor,{props:{modelValue:[],accountId:7,account:{id:7,group_ids:[19]} as never,baseUrl:'https://example.invalid'},global:{stubs:{teleport:true, AccountTestModal:true}}})
  await flushPromises()
  await wrapper.get('[aria-label="按分组选择模型 group-image"]').setValue(true)
  await wrapper.get('[aria-label="按分组选择模型 group-audio"]').setValue(true)
  await wrapper.findAll('button').find(button=>button.text().includes('添加选中'))!.trigger('click')
  const added=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(added.map(item=>item.model)).toEqual(['group-image','group-audio'])
  expect(added[0]).toMatchObject({media_type:'image',operations:['image'],enabled:false})
  expect(added[1]).toMatchObject({media_type:'audio',operations:['audio'],enabled:false})
  wrapper.unmount()
 })
 it('adds a manual public model with an upstream mapping and opens its editor',async()=>{
  const wrapper=mount(MediaAccountModelsEditor,{props:{modelValue:[],baseUrl:'https://example.invalid'},global:{stubs:{teleport:true, AccountTestModal:true}}})
  await flushPromises()
  await wrapper.get('[placeholder="手动输入公开模型 ID"]').setValue('public-alias')
  await wrapper.get('[placeholder="上游模型 ID（可选）"]').setValue('provider-model')
  await wrapper.findAll('button').find(button=>button.text()==='手动添加')!.trigger('click')
  const added=wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(added[0]).toMatchObject({model:'public-alias',upstream_model:'provider-model',enabled:false})
  await wrapper.setProps({modelValue:added})
  expect(wrapper.get('[role="dialog"]').text()).toContain('public-alias')
  wrapper.unmount()
 })
 it('rejects duplicate public model names without changing the mapping',async()=>{
  const first=newMediaCapability('first'), second=newMediaCapability('second')
  const wrapper=await editor(first)
  await wrapper.setProps({modelValue:[first,second]})
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  const renameInput=wrapper.get('[aria-label="模型名称"]')
  const renameElement=renameInput.element as HTMLInputElement
  renameElement.value='second'
  await renameInput.trigger('change')
  expect(wrapper.text()).toContain('公开模型名称不能重复')
  expect((wrapper.emitted('update:modelValue') || []).some(event => (event[0] as ReturnType<typeof newMediaCapability>[])[0].model === 'second')).toBe(false)
  wrapper.unmount()
 })
 it('applies only a confirmed suggestion, checks the latest publication, and reverses the draft', async () => {
  const cap = newMediaCapability('my-audio')
  cap.upstream_model = 'custom'
  const wrapper = await editor(cap)
  await wrapper.find('[data-testid="media-model-edit"]').trigger('click')
  await wrapper.get('[data-testid="advice-operation"]').setValue('audio')
  expect(wrapper.text()).toContain('多个已发布模板')
  expect(wrapper.find('[data-testid="advice-apply"]').exists()).toBe(false)
  await wrapper.get('[name="advice-template"][value="gemini-audio-parts"]').setValue(true)
  expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  await wrapper.get('[data-testid="advice-apply"]').trigger('click')
  const draft = wrapper.emitted('update:modelValue')!.at(-1)![0] as ReturnType<typeof newMediaCapability>[]
  expect(draft[0]).toMatchObject({ upstream_model: 'custom', enabled: false, template_ref: { id: 'gemini-audio-parts' } })
  await wrapper.setProps({ modelValue: draft })
  await wrapper.vm.verifyBindings(draft)
  templateAPI.list.mockResolvedValueOnce([{ id: 'gemini-audio-parts', published_version: 1, config: { name: 'changed' } }])
  await expect(wrapper.vm.verifyBindings(draft)).rejects.toThrow('模板已变更')
  await wrapper.get('[data-testid="advice-undo"]').trigger('click')
  expect(wrapper.emitted('update:modelValue')!.at(-1)![0]).toEqual([cap])
  wrapper.unmount()
 })

})
