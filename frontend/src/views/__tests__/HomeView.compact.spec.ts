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

  it('renders custom URL content ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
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
    expect(authStore.checkAuth).toHaveBeenCalledOnce()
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

  it('uses the production navigation and sends the studio entry to its authenticated launcher', () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    const navigation = wrapper.get('#landing-nav')
    expect(navigation.attributes('aria-label')).toBe('home.landing.navigation')
    expect(navigation.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toEqual([
      '/dashboard',
      '/creative-studio',
      '/docs',
    ])
    expect(wrapper.get('.hero-map').findAll('.satellite')).toHaveLength(9)
    expect(wrapper.findAllComponents(RouterLinkStub).filter(link => link.props('to') === '/model-plaza?embedded=1')).toHaveLength(8)
    expect(wrapper.findAllComponents(RouterLinkStub).filter(link => link.props('to') === '/creative-studio')).toHaveLength(2)
  })

  it('shows all three product sections and keeps the API example expandable', async () => {
    const wrapper = mountHome()
    const landing = wrapper.get('[data-testid="default-home"]')

    expect(landing.get('.earth').attributes('aria-hidden')).toBe('true')
    expect(landing.findAll('.product-chapter h2').map(heading => heading.text())).toEqual([
      'home.orbit.gateway', 'home.orbit.studio', 'home.orbit.science',
    ])
    expect(landing.findAll('.product-chapter img')).toHaveLength(3)
    expect(landing.get('#quickstart details').attributes('open')).toBeUndefined()
    await landing.get('#quickstart summary').trigger('click')
    expect(landing.get('#quickstart details').attributes('open')).toBeDefined()
    expect(landing.get('#quickstart pre').text()).toContain('/v1/models')
    wrapper.unmount()
  })

  it.each(['', 'https://docs.example.com/'])('renders usable documentation links with doc_url=%s', async (docUrl) => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: ['/home', '/dashboard', '/login', '/keys', '/creative-studio', '/media-capabilities', '/docs']
        .map(path => ({ path, component: { template: '<div />' } })),
    })
    await router.push('/home')
    const wrapper = mountHome({ doc_url: docUrl, model_plaza_enabled: false }, router)

    const links = wrapper.findAll('a').filter(link => [
      'home.orbit.docs',
      'home.orbit.readDocs',
      'home.orbit.footerDocs',
    ].includes(link.text()))
    expect(links.map(link => link.attributes('href'))).toEqual(Array(3).fill(docUrl || '/docs'))
    expect(links.map(link => link.attributes('target'))).toEqual(Array(3).fill(docUrl ? '_blank' : undefined))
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
