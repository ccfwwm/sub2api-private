import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import MediaArtifactPlaybackView from '../MediaArtifactPlaybackView.vue'

const api = vi.hoisted(() => ({ access: vi.fn(), buildUrl: vi.fn() }))
vi.mock('@/api/media', () => ({ mediaAPI: { artifactAccess: api.access } }))
vi.mock('@/api/client', () => ({ buildApiUrl: api.buildUrl }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'zh' } }) }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { taskId: 'job', artifactKey: 'video' } }),
  useRouter: () => ({ back: vi.fn() })
}))

it('discards a late media link after leaving playback', async () => {
  let finish!: (value: unknown) => void
  api.access.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const w = mount(MediaArtifactPlaybackView, { global: { stubs: { Icon: true } } })
  expect(api.access).toHaveBeenCalledWith('job', 'video', false)
  w.unmount()
  finish({ url: '/api/v1/old' })
  await flushPromises()
  expect(api.buildUrl).not.toHaveBeenCalled()
})
