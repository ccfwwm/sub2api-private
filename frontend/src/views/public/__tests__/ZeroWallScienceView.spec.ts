import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import ZeroWallScienceView from '../ZeroWallScienceView.vue'

const locale = ref('zh')
const auth = { isAuthenticated: false, token: 'private-token', user: { id: 99 } }
vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale, t: (key: string) => key }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/components/layout/AppLayout.vue', () => ({
  __esModule: true,
  default: { template: '<main class="console"><slot /></main>' },
}))

enableAutoUnmount(afterEach)
beforeEach(() => {
  locale.value = 'zh'
  auth.isAuthenticated = false
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

function render(origin: string) {
  vi.stubGlobal('location', { origin, href: origin + '/zerowallscience?token=private-token' })
  return mount(ZeroWallScienceView, {
    attachTo: document.body,
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
}

describe('ZeroWall Science', () => {
  it.each(['https://code.aicodeme.xyz', 'https://code.aicodeme.cn', 'https://hkcode.aicodeme.xyz'])(
    'embeds only the public website on %s and lets visitors choose the overview',
    async origin => {
      const page = render(origin)
      expect(page.getComponent(RouterLinkStub).props('to')).toBe('/home')
      expect(page.get('iframe').attributes()).toMatchObject({
        src: 'https://zerowallscience.org/',
        referrerpolicy: 'origin',
      })
      expect(page.html()).not.toContain('private-token')
      expect(page.get('.download').attributes('href')).toBe('https://zerowallscience.org/#download')
      expect(page.get('.external').attributes('rel')).toBe('noopener noreferrer')
      const buttons = page.findAll('.switch button')
      await buttons[1].trigger('click')
      expect(page.find('iframe').exists()).toBe(false)
      expect(page.find('.overview').exists()).toBe(true)
      await buttons[0].trigger('click')
      expect(page.get('iframe').attributes('src')).toBe('https://zerowallscience.org/')
    },
  )

  it.each(['https://other.example.org', 'https://hkcode.aicodeme.xyz.example.org', 'http://code.aicodeme.cn'])(
    'offers the overview and download without loading any external frame on %s',
    origin => {
      locale.value = 'en'
      const page = render(origin)
      expect(page.find('iframe').exists()).toBe(false)
      expect(page.find('.switch').exists()).toBe(false)
      expect(page.get('.overview h2').text()).toBe('home.orbit.science')
      expect(page.get('.download').attributes('href')).toBe('https://zerowallscience.org/en/#download')
      expect(page.get('.visit').attributes('href')).toBe('https://zerowallscience.org/en/')
    },
  )

  it('keeps the console for signed-in visitors and only accepts messages from the live site and frame', async () => {
    auth.isAuthenticated = true
    const page = render('https://hkcode.aicodeme.xyz')
    await flushPromises()
    expect(page.find('.console').exists()).toBe(true)
    const frame = page.get<HTMLIFrameElement>('iframe')
    const source = frame.element.contentWindow
    const ready = (origin: string, sender: Window | null) => {
      window.dispatchEvent(new MessageEvent('message', {
        source: sender, origin, data: { type: 'zerowallscience:ready' },
      }))
    }
    await frame.trigger('load')
    ready('https://example.org', source)
    ready('https://zerowallscience.org', window)
    await vi.advanceTimersByTimeAsync(11000)
    expect(page.find('.notice').exists()).toBe(true)
    expect(page.get('iframe').element).toBe(frame.element)
    ready('https://zerowallscience.org', source)
    await nextTick()
    expect(page.find('.notice').exists()).toBe(false)
    locale.value = 'en'
    await nextTick()
    expect(page.get('iframe').attributes('src')).toBe('https://zerowallscience.org/en/')
    await page.get('iframe').trigger('error')
    expect(page.find('.notice').exists()).toBe(true)
    const failed = page.get('iframe').element
    await page.get('.notice button').trigger('click')
    expect(page.get('iframe').element).not.toBe(failed)
    expect(page.find('.notice').exists()).toBe(false)
  })
})
