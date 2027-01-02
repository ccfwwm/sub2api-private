import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { newMediaCapability } from '@/types/media'
import Manager from '../MediaAccountsManager.vue'

const api = vi.hoisted(() => ({ list: vi.fn(), getById: vi.fn(), update: vi.fn(), pricingStatus: vi.fn(), stepUp: vi.fn(), getAllIncludingInactive: vi.fn(), toggleStatus: vi.fn(), setSchedulable: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { accounts: api, groups: api } }))
vi.mock('@/api/media', () => ({ mediaAPI: api }))
const route = vi.hoisted(() => ({ query: {} as Record<string, string>, replace: vi.fn() }))
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => route }))
vi.mock('@/composables/useStepUp', () => ({ useStepUp: () => ({ run: api.stepUp }), isStepUpCancelled: () => false }))
const models = [newMediaCapability('public-video')]
const saved = () => ({ id: 2139, platform: 'imagevideo', name: 'Direct account', group_ids: [19], extra: { media_models: models, unrelated: 'keep' }, credentials: { base_url: 'https://example.invalid', api_key: '[redacted]' } })
const options = { global: { stubs: { teleport: true, MediaAccountModelsEditor: { name: 'MediaAccountModelsEditor', props: ['modelValue'], template: '<div>Model editor</div>' }, TotpStepUpDialog: true, RouterLink: true } } }
beforeEach(() => {
  vi.resetAllMocks()
  route.query = { account_id: '2139' }
  api.getAllIncludingInactive.mockResolvedValue([{ id: 19, name: 'Media group', platform: 'imagevideo', status: 'active' }, { id: 20, name: 'Other media', platform: 'imagevideo', status: 'active' }])
  api.list.mockResolvedValue({ items: [], total: 0 })
  api.getById.mockImplementation(async () => saved())
  api.pricingStatus.mockResolvedValue([{ model: 'public-video', operation: 'video', matched: false, reason: 'price_not_configured' }])
  api.stepUp.mockImplementation(action => action())
  api.update.mockImplementation(async (_id, body) => ({ ...saved(), extra: body.extra }))
  api.toggleStatus.mockImplementation(async (_id, status) => ({ ...saved(), status }))
  api.setSchedulable.mockImplementation(async (_id, schedulable) => ({ ...saved(), schedulable }))
})
describe('account model administration', () => {
  it('opens on explicit selection only, closes and reopens the same account', async () => {
    route.query = {}
    api.list.mockResolvedValue({ items: [saved()], total: 1 })
    const wrapper = mount(Manager, options); await flushPromises()
    expect(api.getById).not.toHaveBeenCalled()
    for (const button of wrapper.findAll('[aria-haspopup="dialog"]')) {
      await button.trigger('click'); await flushPromises()
      expect(wrapper.get('[role="dialog"]').text()).toContain('Model editor')
      await wrapper.get('[aria-label="Close modal"]').trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(route.replace).toHaveBeenLastCalledWith({ query: { account_id: undefined } })
    }
    wrapper.unmount()
  })
  it('loads the linked account outside the list page and explains missing pricing without step-up', async () => {
    const wrapper = mount(Manager, options); await flushPromises()
    expect(api.getById).toHaveBeenCalledWith(2139)
    expect(wrapper.text()).toContain('Direct account · #2139')
    expect(wrapper.text()).toContain('未匹配价格')
    expect(api.stepUp).not.toHaveBeenCalled()
    expect(api.list).toHaveBeenCalledWith(1, 20, expect.objectContaining({ group: '19' }))
    expect(wrapper.get('[aria-label="账号模型分组"]').findAll('option').map(option => option.text())).toContain('Media group')
    wrapper.unmount()
  })
  it('keeps the editor usable when independent list and price requests fail', async () => {
    api.list.mockRejectedValue(new Error('list failed')); api.pricingStatus.mockRejectedValue(new Error('price failed'))
    const wrapper = mount(Manager, options); await flushPromises()
    expect(wrapper.text()).toContain('Model editor')
    expect(wrapper.text()).toContain('price failed')
    expect(wrapper.text()).toContain('list failed')
    wrapper.unmount()
  })
  it('saves a snapshot with fresh unrelated extras and excludes masked credentials', async () => {
    const wrapper = mount(Manager, options); await flushPromises()
    const changed = [newMediaCapability('new-model')]
    wrapper.findComponent({ name: 'MediaAccountModelsEditor' }).vm.$emit('update:modelValue', changed)
    await flushPromises()
    api.getById.mockResolvedValueOnce({ ...saved(), extra: { ...saved().extra, unrelated: 'newer value' } })
    await wrapper.findAll('button').find(button => button.text() === '保存账号模型')!.trigger('click'); await flushPromises()
    expect(api.update).toHaveBeenCalledWith(2139, { extra: { unrelated: 'newer value', media_models: changed } })
    expect(api.stepUp).toHaveBeenCalledOnce()
    expect(wrapper.text()).toContain('账号模型已保存')
    wrapper.unmount()
  })
  it('updates account status and scheduling independently', async () => {
    const row = { ...saved(), status: 'active', schedulable: true }
    api.list.mockResolvedValue({ items: [row], total: 1 })
    const wrapper = mount(Manager, options); await flushPromises()
    const buttons = wrapper.find('[data-testid="media-account-list"]').findAll('button')
    await buttons.find(button => button.text() === '已启用')!.trigger('click'); await flushPromises()
    await buttons.find(button => button.text() === '参与调度')!.trigger('click'); await flushPromises()
    expect(api.toggleStatus).toHaveBeenCalledWith(2139, 'inactive')
    expect(api.setSchedulable).toHaveBeenCalledWith(2139, false)
    expect(wrapper.text()).toContain('已关闭')
    expect(wrapper.text()).toContain('不参与调度')
    wrapper.unmount()
  })
  it('identifies the source of each operation price without treating a free match as missing', async () => {
    api.pricingStatus.mockResolvedValue([
      { model: 'public-video', operation: 'video', matched: true, price_id: 'group:19:imagevideo:public-video:video' },
      { model: 'public-video', operation: 'image', matched: true, price_id: 'channel:33:imagevideo:public-video:image' }
    ])
    const wrapper = mount(Manager, options)
    await flushPromises()
    expect(wrapper.text()).toContain('分组价 #19')
    expect(wrapper.text()).toContain('渠道价 #33')
    expect(wrapper.text()).not.toContain('未匹配价格')
    wrapper.unmount()
  })

})
