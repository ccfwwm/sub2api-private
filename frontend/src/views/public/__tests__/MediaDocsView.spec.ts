import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import MediaDocsView from '../MediaDocsView.vue'

vi.mock('vue-router', () => ({ useRoute: () => ({ hash: '#examples' }) }))
vi.mock('@/components/media/MediaPublicLayout.vue', () => ({ default: { template: '<slot />' } }))

it('keeps the embedded document intact while offering a slow-load fallback with its section', async () => {
  vi.useFakeTimers()
  const w = mount(MediaDocsView)
  try {
    const frame = w.get('iframe')
    expect(frame.attributes('src')).toContain('?embedded=1#examples')
    expect(w.find('a').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(8000)
    expect(w.get('a').attributes('href')).toMatch(/index\.html#examples$/)
    expect(w.get('iframe').element).toBe(frame.element)
    await frame.trigger('load')
    expect(w.find('[role="status"]').exists()).toBe(false)
  } finally { w.unmount(); vi.useRealTimers() }
})
