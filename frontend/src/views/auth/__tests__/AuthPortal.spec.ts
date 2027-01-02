import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import AuthPortal from '../AuthPortal.vue'
import LoginView from '../LoginView.vue'
import RegisterView from '../RegisterView.vue'

const { store, login } = vi.hoisted(() => ({
  store: { cachedPublicSettings: {} as Record<string, unknown>, fetchPublicSettings: vi.fn(), showError: vi.fn() },
  login: vi.fn()
}))
vi.mock('@/stores', () => ({ useAppStore: () => store, useAuthStore: () => ({ login }) }))
vi.mock('vue-i18n', async () => ({ ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'), useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AuthLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

enableAutoUnmount(afterEach)

async function openPortal(url: string, overrides = {}) {
  store.cachedPublicSettings = {
    registration_enabled: true, backend_mode_enabled: false, password_reset_enabled: true,
    turnstile_enabled: false, tencent_captcha_enabled: false, aliyun_captcha_enabled: false,
    login_agreement_enabled: false, passkey_enabled: false, linuxdo_oauth_enabled: false,
    oidc_oauth_enabled: false, github_oauth_enabled: false, google_oauth_enabled: false,
    dingtalk_oauth_enabled: false, wechat_oauth_enabled: false, email_verify_enabled: true,
    promo_code_enabled: false, invitation_code_enabled: false, affiliate_enabled: false,
    registration_email_domain_quota_enabled: false, ...overrides
  }
  store.fetchPublicSettings.mockResolvedValue(store.cachedPublicSettings)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', component: AuthPortal, children: [
        { path: '', name: 'Login', component: LoginView },
        { path: '/register', name: 'Register', component: RegisterView }
      ] },
      { path: '/forgot-password', component: { template: '<div />' } }
    ]
  })
  await router.push(url)
  const wrapper = mount(RouterView, { attachTo: document.body, global: { plugins: [router], stubs: { Icon: true } } })
  await flushPromises()
  return { wrapper, router }
}

describe('Login and registration tabs', () => {
  it.each(['/keys', '/creative-studio?application=presenton&state=abc'])('preserves %s in both directions', async redirect => {
    const { wrapper, router } = await openPortal('/login?redirect=' + encodeURIComponent(redirect))
    const tabs = wrapper.get('[role=tablist]')
    expect(tabs.get('[aria-selected=true]').text()).toBe('auth.signIn')
    await tabs.get('#auth-tab-Register').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value).toMatchObject({ path: '/register', query: { redirect } })
    expect(tabs.get('[aria-selected=true]').text()).toBe('auth.signUp')
    expect(wrapper.get('[role=tabpanel]').attributes('aria-labelledby')).toBe('auth-tab-Register')
    await tabs.get('#auth-tab-Login').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value).toMatchObject({ path: '/login', query: { redirect } })
  })

  it('keeps the layout and email while replacing the password form on keyboard and history navigation', async () => {
    const { wrapper, router } = await openPortal('/register?redirect=//outside.invalid')
    const main = wrapper.get('main').element
    await wrapper.get('#email').setValue('user@example.invalid')
    await wrapper.get('#password').setValue('temporary')
    await wrapper.get('#auth-tab-Register').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/login')
    expect(document.activeElement?.id).toBe('auth-tab-Login')
    expect(wrapper.get('main').element).toBe(main)
    expect(wrapper.get<HTMLInputElement>('#email').element.value).toBe('user@example.invalid')
    expect(wrapper.get<HTMLInputElement>('#password').element.value).toBe('')
    expect(wrapper.find('#confirmPassword').exists()).toBe(false)
    router.back()
    await flushPromises()
    expect(document.activeElement?.id).toBe('auth-tab-Register')
    expect(wrapper.get('#auth-tab-Register').attributes('tabindex')).toBe('0')
    expect(wrapper.get<HTMLInputElement>('#password').element.value).toBe('')
    expect(wrapper.findAll('form')).toHaveLength(1)
  })

  it.each([{ registration_enabled: false }, { backend_mode_enabled: true }, { turnstile_enabled: true }])(
    'hides the registration entry for restricted or incomplete settings %o', async overrides => {
      const { wrapper } = await openPortal('/login', overrides)
      expect(wrapper.find('[role=tablist]').exists()).toBe(false)
      expect(wrapper.text()).not.toContain('auth.signUp')
      expect(wrapper.get('h1').text()).toBe('auth.signIn')
    }
  )

  it('retains a route back when registration is closed', async () => {
    const { wrapper, router } = await openPortal('/register', { registration_enabled: false })
    expect(wrapper.text()).toContain('auth.registrationDisabled')
    expect(wrapper.find('form').exists()).toBe(false)
    await wrapper.get('#auth-tab-Login').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/login')
    expect(wrapper.find('[role=tablist]').exists()).toBe(false)
  })

  it.each(['/login', '/register'])('shows one retry for a failed verification script on %s', async path => {
    store.showError.mockClear()
    const { wrapper } = await openPortal(path, { turnstile_enabled: true, turnstile_site_key: 'site-key' })
    document.querySelector('script[src*="challenges.cloudflare.com/turnstile"]')!.dispatchEvent(new Event('error'))
    await flushPromises()
    expect(wrapper.findAll('[role=alert]')).toHaveLength(1)
    expect(wrapper.get('[role=alert] button').text()).toBe('recovery.retry')
    expect(store.showError).not.toHaveBeenCalled()
    expect(wrapper.get<HTMLButtonElement>('button[type=submit]').element.disabled).toBe(true)
  })

  it('prevents switching forms during an active submission', async () => {
    const { wrapper, router } = await openPortal('/login')
    let reject!: () => void
    login.mockReturnValueOnce(new Promise((_, fail) => { reject = () => fail(new Error('login failed')) }))
    await wrapper.get('#email').setValue('user@example.invalid')
    await wrapper.get('#password').setValue('temporary')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const tab = wrapper.get('#auth-tab-Register')
    expect(tab.attributes('aria-disabled')).toBe('true')
    await tab.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/login')
    reject()
    await flushPromises()
    expect(tab.attributes('aria-disabled')).toBeUndefined()
  })
})
