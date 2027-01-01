import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'

import HomeView from '../HomeView.vue'

const { appStore, authStore } = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteName: 'Fallback site',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null as { email?: string } | null,
    checkAuth: vi.fn(),
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string, params?: { site: string }) => params?.site || key }),
  }
})

function mountHome(settings: Record<string, unknown> = {}, router?: Router) {
  appStore.cachedPublicSettings = {
    site_name: 'Test site',
    site_subtitle: 'Test subtitle',
    ...settings,
  }

  return mount(HomeView, {
    global: {
      plugins: router ? [router] : [],
      stubs: {
        ...(router ? {} : { RouterLink: RouterLinkStub }),
        LocaleSwitcher: { template: '<div data-testid="locale-switcher" />' },
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

function compactDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper.get('[data-testid="compact-home"]').findAllComponents(RouterLinkStub).find(link => ['/login', '/dashboard', '/admin/dashboard'].includes(String(link.props('to'))))?.props('to')
}

function modelPlazaDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper
    .findAllComponents(RouterLinkStub)
    .find((link) => link.props('to') === '/model-plaza')
    ?.props('to')
}

describe('HomeView compact mode', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it('renders custom HTML ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
    })

    expect(wrapper.get('#custom-home').text()).toBe('Custom home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('shows a loading globe until custom URL content is ready', async () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
    expect(wrapper.find('.orbit-seed').exists()).toBe(true)
    await wrapper.get('iframe').trigger('load')
    expect(wrapper.find('.orbit-seed').exists()).toBe(false)
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('treats whitespace-only custom content as empty and selects compact mode', () => {
    const wrapper = mountHome({ compact_home_enabled: true, home_content: ' \n\t ' })

    expect(wrapper.get('[data-testid="compact-home"]').text()).toContain('Test site')
  })

  it.each([undefined, false])('selects the default home when compact mode is %s', (enabled) => {
    const settings = enabled === undefined ? {} : { compact_home_enabled: enabled }
    const wrapper = mountHome(settings)

    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="default-home"]').exists()).toBe(true)
  })

  it('links unauthenticated visitors to login', () => {
    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/login')
  })

  it('links authenticated users to their dashboard', () => {
    authStore.isAuthenticated = true

    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/dashboard')
  })

  it('links administrators to the admin dashboard', () => {
    authStore.isAuthenticated = true
    authStore.isAdmin = true

    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/admin/dashboard')
    expect(authStore.checkAuth).not.toHaveBeenCalled()
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })

  it('shows the model plaza link to anonymous visitors when public access is enabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link from anonymous visitors when sign-in is required', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })

  it('shows the model plaza link to authenticated visitors when sign-in is required', () => {
    authStore.isAuthenticated = true

    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it.each([
    [false, false, '/login'],
    [true, false, '/dashboard'],
    [true, true, '/admin/dashboard'],
  ] as const)('keeps the key action primary regardless of auth=%s admin=%s', (signedIn, admin, target) => {
    authStore.isAuthenticated = signedIn
    authStore.isAdmin = admin
    const wrapper = mountHome({ model_plaza_enabled: true, model_plaza_require_auth: false })
    expect(wrapper.get('nav').attributes('aria-label')).toBe('home.landing.navigation')
    expect(wrapper.get('header').findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/', '/docs', target])
    expect(wrapper.get('.hero-actions').findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/keys', '/model-plaza'])
    expect(wrapper.findAll('h1')).toHaveLength(1)
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })

  it.each([
    [false, false, false, false],
    [true, true, false, false],
    [true, true, true, true],
  ])('honors plaza enabled=%s requireAuth=%s authenticated=%s', (enabled, requiresAuth, signedIn, visible) => {
    authStore.isAuthenticated = signedIn
    const wrapper = mountHome({ model_plaza_enabled: enabled, model_plaza_require_auth: requiresAuth })
    expect(Boolean(modelPlazaDestination(wrapper))).toBe(visible)
    const links = wrapper.get('.hero-map').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(links.filter(link => link === '/model-plaza?embedded=1')).toHaveLength(visible ? 8 : 0)
    expect(links).toContain('/media-capabilities')
  })

  it('groups the three product links after the hero and keeps the example expandable', async () => {
    const wrapper = mountHome({ api_base_url: 'https://gateway.example.com/v1/' })
    const landing = wrapper.get('[data-testid="default-home"]')
    expect(landing.findAll('.hero + #products .product h3').map(heading => heading.text())).toEqual([
      'home.orbit.studio', 'home.orbit.science', 'home.orbit.media',
    ])
    expect(landing.get('#products').findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/presentations', '/media-capabilities'])
    expect(landing.get('#science').attributes('href')).toBe('https://zerowallscience.org/')
    expect(landing.get('#quickstart details').attributes('open')).toBeUndefined()
    await landing.get('#quickstart summary').trigger('click')
    expect(landing.get('#quickstart details').attributes('open')).toBeDefined()
    expect(landing.get('#quickstart pre').text()).toContain('https://gateway.example.com/v1/models')
    expect(landing.get('#quickstart pre').text()).toContain('$SUB2API_KEY')
    wrapper.unmount()
  })

  it.each(['', 'https://docs.example.com/'])('renders usable documentation links with doc_url=%s', async (docUrl) => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: ['/', '/home', '/dashboard', '/login', '/keys', '/presentations', '/media-capabilities', '/docs']
        .map(path => ({ path, component: { template: '<div />' } })),
    })
    await router.push('/home')
    const wrapper = mountHome({ doc_url: docUrl, model_plaza_enabled: false }, router)

    const links = wrapper.findAll('a').filter(link => link.text() === 'home.orbit.docs')
    expect(links.map(link => link.attributes('href'))).toEqual([docUrl || '/docs'])
    expect(links[0].attributes('target')).toBe(docUrl ? '_blank' : undefined)
    wrapper.unmount()
  })

  it('hides the model plaza link when the feature is disabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: false,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })
})
