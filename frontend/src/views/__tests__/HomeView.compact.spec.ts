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

  it('uses the new navigation order and links orbiting models when the model plaza is public', () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    const navigation = wrapper.get('#landing-nav')
    expect(navigation.text()).toBe('home.orbit.consolehome.orbit.studiohome.orbit.sciencehome.orbit.docs')
    expect(navigation.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toEqual([
      '/dashboard',
      '/image-studio',
      '/docs',
    ])
    const orbit = wrapper.get('.hero-map')
    expect(orbit.findAll('.satellite')).toHaveLength(9)
    expect(orbit.findAllComponents(RouterLinkStub).filter(link => link.props('to') === '/model-plaza?embedded=1')).toHaveLength(8)
    expect(orbit.get('.satellite.seedance').text()).toContain('Seedance')
  })

  it('keeps public animation and route controls free of playback buttons and example text', async () => {
    const wrapper = mountHome()
    const landing = wrapper.get('[data-testid="default-home"]')
    expect(landing.get('.hero-map').find('button').exists()).toBe(false)
    expect(landing.get('.earth').attributes('aria-hidden')).toBe('true')
    expect(landing.get('.flow-route strong').text()).toBe('Test site')

    await landing.get('.flow-controls button:last-child').trigger('click')
    expect(landing.get('#flow').attributes('data-direction')).toBe('response')
    await landing.get('[data-product="studio"]').trigger('click')
    expect(landing.get('[data-scene="studio"]').isVisible()).toBe(true)
    expect(landing.get('[data-scene="api"]').isVisible()).toBe(false)
    wrapper.unmount()
  })

  it.each(['', 'https://docs.example.com/'])('renders usable documentation links with doc_url=%s', async (docUrl) => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: ['/home', '/dashboard', '/login', '/keys', '/media-capabilities', '/image-studio', '/docs']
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

  it('keeps public animation and route controls free of playback buttons and example text', async () => {
    const wrapper = mountHome()
    const landing = wrapper.get('[data-testid="default-home"]')
    expect(landing.find('.landing-motion').exists()).toBe(false)
    expect(landing.find('.flow-summary').exists()).toBe(false)
    expect(landing.get('.flow-hub-orbit').attributes('aria-hidden')).toBe('true')
    expect(landing.get('.flow-hub-name').text()).toBe('Test site')

    await landing.get('.flow-modes button:last-child').trigger('click')
    expect(landing.get('.flow-diagram').classes()).toContain('flow-returning')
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
