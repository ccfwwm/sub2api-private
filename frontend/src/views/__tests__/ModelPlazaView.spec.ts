import { flushPromises, mount } from '@vue/test-utils'
import { nextTick, reactive, ref } from 'vue'
import { expect, it, vi } from 'vitest'
import ModelPlazaView from '../ModelPlazaView.vue'

const fetchModels = vi.fn()
const auth = reactive({ user: { id: 1, allowed_groups: [1] }, isAuthenticated: true })
const locale = ref('zh')
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ fetchPublicSettings: vi.fn() }) }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: (options: unknown) => fetchModels(options) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: {} }))
vi.mock('@/components/modelPlaza/PlazaNavBar.vue', () => ({ default: { template: '<nav />' } }))
vi.mock('@/components/modelPlaza/ModelPlazaContent.vue', () => ({
  default: { props: ['response', 'error'], template: '<button @click="$emit(\'retry\')">{{ error ? "retry" : response?.name }}</button>' }
}))

it('keeps catalog pricing scoped to the user, grants and locale and supports retry', async () => {
  let resolve!: (result: unknown) => void
  fetchModels.mockReturnValueOnce(new Promise(done => { resolve = done }))
    .mockResolvedValueOnce({ name: 'second' }).mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce({ name: 'updated' }).mockResolvedValueOnce({ name: 'translated' })
  const wrapper = mount(ModelPlazaView)
  auth.user.id++
  await nextTick()
  expect(fetchModels.mock.calls[0][0].signal.aborted).toBe(true)
  resolve({ name: 'first' })
  await flushPromises()
  expect(wrapper.text()).toBe('second')
  auth.user.allowed_groups.push(2)
  await flushPromises()
  expect(wrapper.text()).toBe('retry')
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toBe('updated')
  locale.value = 'en'
  await flushPromises()
  expect(wrapper.text()).toBe('translated')
  wrapper.unmount()
  expect(fetchModels.mock.calls[4][0].signal.aborted).toBe(true)
})
