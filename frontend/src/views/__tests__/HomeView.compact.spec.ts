import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'

import HomeView from '../HomeView.vue'
import zhLanding from '@/i18n/locales/zh/landing'
import enLanding from '@/i18n/locales/en/landing'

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
  return wrapper.get('[data-testid="compact-home"] main').getComponent(RouterLinkStub).props('to')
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

  it('shows both login and the dashboard for compact visitors', () => {
    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/login')
    expect(wrapper.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toContain('/dashboard')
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
    [false, false, '/dashboard', '/login'],
    [true, false, '/dashboard', '/keys'],
    [true, true, '/admin/dashboard', '/keys'],
  ] as const)('keeps the key action primary regardless of auth=%s admin=%s', (signedIn, admin, consolePath, action) => {
    authStore.isAuthenticated = signedIn
    authStore.isAdmin = admin
    const wrapper = mountHome({ model_plaza_enabled: true, model_plaza_require_auth: false })
    expect(wrapper.get('nav').attributes('aria-label')).toBe('home.landing.navigation')
    expect(wrapper.get('header').findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/', consolePath, '/model-plaza', '/docs', action])
    expect(wrapper.get('header nav').text()).toContain('home.dashboard')
    expect(wrapper.get('header nav').text()).toContain('home.orbit.models')
    expect(wrapper.get('header nav a[href="#products"]').exists()).toBe(true)
    expect(wrapper.get('header .login').text()).toBe(signedIn ? 'home.orbit.myKeys' : 'home.login')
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
    expect(wrapper.get('header nav').text().includes('home.orbit.models')).toBe(visible)
    const links = wrapper.get('.hero-map').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(links).toEqual(visible ? Array(9).fill('/model-plaza?embedded=1') : [])
  })

  it.each([true, false])('keeps the three product shortcuts in the introductory section (compact=%s)', (compact) => {
    const wrapper = mountHome({ compact_home_enabled: compact })
    const hero = wrapper.get(compact ? '[data-testid="compact-home"] main' : '.hero-content')
    expect(hero.get('.product-shortcuts').findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/creative-studio?application=canvas', '/presentations', '/zerowallscience'])
    expect(wrapper.find('iframe').exists()).toBe(false)
  })

  it.each([false, true])('gives all four products their own sections and working links for signed-in=%s', (signedIn) => {
    authStore.isAuthenticated = signedIn
    const wrapper = mountHome({})
    const products = wrapper.get('.hero + #products')
    const sections = products.findAll('section.product')
    const jumps = products.findAll('nav a')
    expect(sections.map(section => section.get('h2').text())).toEqual([
      'home.orbit.coding', 'home.orbit.creativeStudio', 'home.orbit.studio', 'home.orbit.science',
    ])
    expect(jumps).toHaveLength(4)
    sections.forEach((section, index) => {
      expect(jumps[index].attributes('href')).toBe('#' + section.attributes('id'))
      expect(jumps[index].text()).toBe(section.get('h2').text())
      expect(section.attributes('aria-labelledby')).toBe(section.get('h2').attributes('id'))
      expect(section.findAll('li')).toHaveLength(3)
      expect(section.findAll('.product-action')).toHaveLength(1)
      expect(section.find('.product-scene').exists()).toBe(true)
    })
    expect(products.get('#creative-studio').findAll('li').map(tool => tool.text())).toEqual([
      'home.orbit.createImages', 'home.orbit.createVideo', 'home.orbit.createAudio',
    ])
    expect(products.get('#coding').findAll('li').map(tool => tool.text())).toEqual([
      'home.orbit.codex', 'home.orbit.claudeCode', 'home.orbit.science',
    ])
    expect(products.findAllComponents(RouterLinkStub).map(link => link.props('to')))
      .toEqual(['/keys', '/creative-studio?application=canvas', '/presentations', '/zerowallscience'])
    expect(products.get('#science .product-type').text()).toBe('home.orbit.scienceCategory')
    expect(products.get('#science .product-description').text()).toBe('home.orbit.scienceSummary')
    expect(products.get('#science').getComponent(RouterLinkStub).props('to')).toBe('/zerowallscience')
    wrapper.unmount()
  })

  it('switches the three client examples locally and keeps the key link available', async () => {
    const wrapper = mountHome()
    const tools = wrapper.findAll('#coding .clients button')
    expect(tools).toHaveLength(3)
    const example = wrapper.get('#client-example')
    expect(example.text()).toContain('home.orbit.codexExample')
    for (const [i, name] of ['codex', 'claude', 'science'].entries()) {
      await tools[i].trigger('click')
      expect(example.text()).toContain('home.orbit.' + name + 'Example')
      expect(tools[i].attributes('aria-pressed')).toBe('true')
      expect(wrapper.findAll('#coding [aria-pressed="true"]')).toHaveLength(1)
      expect(wrapper.get('#coding').findComponent(RouterLinkStub).props('to')).toBe('/keys')
    }
    for (const locale of [zhLanding, enLanding]) {
      expect(JSON.stringify(locale.home.orbit)).not.toMatch(/opencode/i)
    }
    wrapper.unmount()
  })

  it('names ZeroWall Science consistently and describes its research workspace', () => {
    expect(zhLanding.home.orbit.science).toBe('ZeroWall Science')
    expect(enLanding.home.orbit.science).toBe('ZeroWall Science')
    expect(zhLanding.home.orbit.scienceCategory).toContain('医学与生命科学')
    expect(enLanding.home.orbit.scienceCategory).toContain('medicine and life sciences')
  })

  it('uses separate animated product marks and pauses each section outside the viewport', async () => {
    const seen = new Map<Element, (visible: boolean) => void>()
    vi.stubGlobal('IntersectionObserver', class {
      constructor(private callback: (entries: { target: Element; isIntersecting: boolean }[]) => void) {}
      observe(target: Element) {
        seen.set(target, visible => this.callback([{ target, isIntersecting: visible }]))
      }
      disconnect() {}
    })
    const network = Object.assign(new EventTarget(), { saveData: false })
    vi.stubGlobal('navigator', { connection: network, onLine: true })
    const wrapper = mountHome()
    try {
      const products = wrapper.get('#products')
      const marks = products.findAll('.product-mark')
      expect(marks).toHaveLength(4)
      expect(new Set(marks.map(mark => mark.html())).size).toBe(4)
      expect(products.attributes('data-motion')).toBe('')
      const targets = products.findAll('.product-nav, section.product')
      expect(targets).toHaveLength(5)
      for (const target of targets) {
        seen.get(target.element)!(true)
        expect(target.attributes('data-visible')).toBe('')
        seen.get(target.element)!(false)
        expect(target.attributes('data-visible')).toBeUndefined()
      }
      for (const scene of products.findAll('.product-scene')) {
        expect(scene.find('img').exists()).toBe(false)
        seen.get(scene.element)!(true)
        await nextTick()
        expect(scene.get('img').attributes()).toMatchObject({
          loading: 'lazy', fetchpriority: 'low', width: '1200', height: '800',
        })
        await scene.get('img').trigger('load')
        expect(scene.find('svg.details').exists()).toBe(true)
      }
      network.saveData = true
      network.dispatchEvent(new Event('change'))
      expect(products.attributes('data-motion')).toBeUndefined()
      network.saveData = false
      network.dispatchEvent(new Event('change'))
      expect(products.attributes('data-motion')).toBe('')
    } finally {
      wrapper.unmount()
      vi.unstubAllGlobals()
    }
  })

  it('defers each illustration separately and keeps actions usable if an image fails', async () => {
    const observers: ((visible: boolean) => void)[] = []
    const disconnect = vi.fn()
    vi.stubGlobal('IntersectionObserver', class {
      constructor(private callback: (entries: { isIntersecting: boolean }[]) => void) {}
      observe(element: Element) {
        if (element.matches('.product-scene')) {
          observers.push(visible => this.callback([{ isIntersecting: visible }]))
        }
      }
      disconnect = disconnect
    })
    const wrapper = mountHome({})
    try {
      const scenes = wrapper.findAll('.product-scene')
      expect(observers).toHaveLength(4)
      observers.forEach(show => show(false))
      await nextTick()
      expect(wrapper.findAll('.product-scene img[src]')).toHaveLength(0)

      observers[3](true)
      await nextTick()
      expect(wrapper.findAll('.product-scene img[src]')).toHaveLength(1)
      await scenes[3].get('img').trigger('load')
      expect(scenes[3].classes()).toContain('loaded')

      observers[0](true)
      await nextTick()
      expect(scenes[0].get('img').attributes('src')).toBeTruthy()
      expect(disconnect).toHaveBeenCalledTimes(2)
      await scenes[0].get('img').trigger('error')
      expect(scenes[0].classes()).toContain('failed')
      expect(scenes[0].find('img').exists()).toBe(false)
      expect(wrapper.get('#creative-studio .product-action').text()).toBe('home.orbit.enterStudio')
      expect(scenes[3].classes()).toContain('loaded')
    } finally {
      wrapper.unmount()
      vi.unstubAllGlobals()
    }
  })

  it('keeps the API example expandable below the products', async () => {
    const wrapper = mountHome({ api_base_url: 'https://gateway.example.com/v1/' })
    const landing = wrapper.get('[data-testid="default-home"]')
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
      routes: ['/', '/home', '/dashboard', '/login', '/keys', '/creative-studio', '/presentations', '/docs', '/zerowallscience']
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
