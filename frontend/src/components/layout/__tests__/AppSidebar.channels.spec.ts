import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import AppSidebar from '../AppSidebar.vue'

const auth = reactive({ isAdmin: true, isSimpleMode: true })
const customMenuItems = reactive<{ id: string; url: string; visibility: string; label: string }[]>([])
const app = reactive({
  sidebarScrollTop: 0,
  publicSettingsLoaded: true,
  cachedPublicSettings: {
    available_channels_enabled: true,
    channel_monitor_enabled: true,
    custom_menu_items: customMenuItems,
  }
})

vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => ({ customMenuItems, fetch: vi.fn() })
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/admin/channels/monitor' }),
  useRouter: () => ({})
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))

enableAutoUnmount(afterEach)

function renderLinks() {
  const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
  return () => wrapper.findAllComponents(RouterLinkStub).map((link) => link.props('to'))
}

describe('channel navigation', () => {
  beforeEach(() => {
    auth.isAdmin = true
    auth.isSimpleMode = true
    customMenuItems.length = 0
    app.cachedPublicSettings = { available_channels_enabled: true, channel_monitor_enabled: true, custom_menu_items: customMenuItems }
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it.each([
    [false, false], [false, true], [true, false], [true, true],
  ])('keeps studio and task history without duplicate media navigation (admin=%s, simple=%s)', (admin, simple) => {
    auth.isAdmin = admin
    auth.isSimpleMode = simple
    const paths = renderLinks()()
    expect(paths).not.toContain('/media-capabilities')
    // The logo and the brand name precede the navigation links.
    expect(paths[0]).toBe('/home')
    expect(paths.slice(2)).not.toContain('/home')
    expect(paths.slice(2, 6)).toEqual([
      admin ? '/admin/dashboard' : '/dashboard', '/creative-studio?application=canvas', '/presentations', '/zerowallscience',
    ])
    for (const path of ['/media-tasks', '/docs', '/creative-studio?application=canvas', '/presentations', '/zerowallscience']) {
      expect(paths.filter(link => link === path)).toHaveLength(1)
    }
    if (!admin && !simple) {
      expect(paths.indexOf('/keys')).toBeLessThan(paths.indexOf('/media-tasks'))
      expect(paths.indexOf('/media-tasks')).toBeLessThan(paths.indexOf('/profile'))
    }
  })

  it.each([true, false])('keeps icon colors stable when optional features change (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    auth.isSimpleMode = false
    const wrapper = mount(AppSidebar, { global: { stubs: { RouterLink: RouterLinkStub } } })
    const color = (path: string) => wrapper.findAllComponents(RouterLinkStub)
      .find(link => link.props('to') === path)?.get('.sidebar-icon').classes().find(name => name.startsWith('sidebar-icon-'))
    expect(color('/keys')).toBe('sidebar-icon-violet')
    expect(color('/docs')).toBe('sidebar-icon-cyan')
    expect(color('/available-channels')).toBe('sidebar-icon-purple')
    expect(color('/media-tasks')).toBe('sidebar-icon-violet')
    expect(color('/purchase')).toBe('sidebar-icon-amber')
    app.cachedPublicSettings.available_channels_enabled = false
    await nextTick()
    expect(color('/monitor')).toBe('sidebar-icon-green')
    expect(color('/media-tasks')).toBe('sidebar-icon-violet')
    expect(color('/purchase')).toBe('sidebar-icon-amber')
  })

  it.each([false, true])('only deduplicates custom links to the Science homepage (admin=%s)', (admin) => {
    auth.isAdmin = admin
    auth.isSimpleMode = false
    const visibility = admin ? 'admin' : 'user'
    customMenuItems.push(
      { id: 'old', url: 'https://zerowallscience.org', visibility, label: 'Research' },
      { id: 'docs', url: 'https://zerowallscience.org/docs/', visibility, label: 'Science Docs' },
      { id: 'other', url: 'https://zerowallscience.org.example.org/', visibility, label: 'ZeroWall Science' },
    )
    const paths = renderLinks()()
    expect(paths).not.toContain('/custom/old')
    expect(paths).toContain('/custom/docs')
    expect(paths).toContain('/custom/other')
  })

  it.each([true, false])('honors both public switches independently in simple mode (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    const links = renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
    expect(links()).not.toContain('/admin/channels/pricing')
    expect(links()).not.toContain('/subscriptions')

    app.cachedPublicSettings.channel_monitor_enabled = false
    await nextTick()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links()).not.toContain('/admin/channels/monitor')

    app.cachedPublicSettings = { available_channels_enabled: false, channel_monitor_enabled: true, custom_menu_items: customMenuItems }
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
  })

  it('keeps one copy of each link in the full admin sidebar', () => {
    auth.isSimpleMode = false
    const links = renderLinks()
    for (const path of ['/available-channels', '/monitor', '/admin/channels/monitor', '/admin/channels/pricing']) {
      expect(links().filter((link) => link === path)).toHaveLength(1)
    }
  })
})
