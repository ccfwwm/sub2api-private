import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LoginView from '@/views/auth/LoginView.vue'

const { getPublicSettingsMock, loginMock, proofMock, pushMock, cache } = vi.hoisted(() => ({
  getPublicSettingsMock: vi.fn(),
  pushMock: vi.fn(),
  loginMock: vi.fn(),
  proofMock: vi.fn(),
  cache: { publicSettingsLoaded: false, cachedPublicSettings: {} }
}))

const publicSettings = {
  registration_enabled: true,
  turnstile_enabled: false,
  turnstile_site_key: '',
  tencent_captcha_enabled: false,
  tencent_captcha_app_id: '',
  aliyun_captcha_enabled: false,
  aliyun_captcha_scene_id: '',
  aliyun_captcha_prefix: '',
  linuxdo_oauth_enabled: false,
  dingtalk_oauth_enabled: false,
  wechat_oauth_enabled: false,
  backend_mode_enabled: false,
  oidc_oauth_enabled: false,
  oidc_oauth_provider_name: 'OIDC',
  github_oauth_enabled: false,
  google_oauth_enabled: false,
  password_reset_enabled: false,
  passkey_enabled: false,
  login_agreement_enabled: false,
  login_agreement_documents: []
}

const query = vi.hoisted(() => ({ redirect: '' }))
vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: pushMock,
    currentRoute: { value: { query } }
  })
}))

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    global: {
      t: (key: string) => key
    }
  }),
  useI18n: () => ({
    t: (key: string) => key
  })
}))

vi.mock('@/stores', () => ({
  useAuthStore: () => ({
    login: loginMock,
    loginWithPasskey: vi.fn(),
    login2FA: vi.fn()
  }),
  useAppStore: () => ({
    ...cache,
    fetchPublicSettings: (force: boolean) => cache.publicSettingsLoaded && !force
      ? Promise.resolve(cache.cachedPublicSettings) : getPublicSettingsMock(force),
    showError: vi.fn(),
    showSuccess: vi.fn(),
    showWarning: vi.fn()
  })
}))

vi.mock('@/api/auth', () => ({
  buildOAuthLoginStartURL: vi.fn(),
  getPublicSettings: (...args: unknown[]) => getPublicSettingsMock(...args),
  isTotp2FARequired: vi.fn(() => false),
  isWeChatWebOAuthEnabled: vi.fn(() => false),
  startOAuthLogin: vi.fn()
}))

function mountLogin() {
  return mount(LoginView, {
    global: {
      stubs: {
        AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' },
        DingTalkOAuthSection: true,
        EmailOAuthButtons: true,
        Icon: true,
        LinuxDoOAuthSection: true,
        LoginAgreementPrompt: true,
        OidcOAuthSection: true,
        RouterLink: { name: 'RouterLink', props: ['to'], template: '<a><slot /></a>' },
        TotpLoginModal: true,
        TurnstileWidget: {
          name: 'TurnstileWidget',
          template: '<div />',
          methods: { verifyAction: proofMock, reset: vi.fn() }
        },
        WechatOAuthSection: true,
        transition: false
      }
    }
  })
}

describe('LoginView registration entry', () => {
  beforeEach(() => {
    query.redirect = ''
    cache.publicSettingsLoaded = false
    cache.cachedPublicSettings = {}
    getPublicSettingsMock.mockReset()
    pushMock.mockReset()
    loginMock.mockReset()
    proofMock.mockReset()
    getPublicSettingsMock.mockResolvedValue(publicSettings)
  })

  it('locks submission during the challenge, then resumes the key page exactly once', async () => {
    query.redirect = '/keys'
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings, tencent_captcha_enabled: true, tencent_captcha_app_id: 'test'
    })
    let finish!: (result: { token: string; randstr: string }) => void
    proofMock.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = mountLogin()
    await flushPromises()
    await wrapper.get('#email').setValue('test@example.com')
    await wrapper.get('#password').setValue('test-password')
    await wrapper.get('form').trigger('submit')
    await wrapper.get('form').trigger('submit')
    expect(proofMock).toHaveBeenCalledOnce()
    expect(loginMock).not.toHaveBeenCalled()
    finish({ token: 'ticket', randstr: 'rand' })
    await flushPromises()
    expect(loginMock).toHaveBeenCalledOnce()
    expect(pushMock).toHaveBeenCalledWith('/keys')
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeUndefined()
  })

  it('shows an expired challenge and allows recovery on a new token', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: true, turnstile_site_key: 'test' })
    const wrapper = mountLogin()
    await flushPromises()
    const challenge = wrapper.getComponent({ name: 'TurnstileWidget' })
    challenge.vm.$emit('verify', 'first')
    challenge.vm.$emit('expire')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('auth.turnstileExpired')
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeDefined()
    challenge.vm.$emit('verify', 'second')
    await flushPromises()
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeUndefined()
  })

  it('reuses complete injected settings without requesting them again', async () => {
    cache.publicSettingsLoaded = true
    cache.cachedPublicSettings = publicSettings
    const wrapper = mountLogin()
    await flushPromises()
    expect(getPublicSettingsMock).not.toHaveBeenCalled()
    expect(wrapper.get('#email').attributes('disabled')).toBeUndefined()
  })

  it('refetches incomplete settings once and keeps login closed on failure until retry', async () => {
    cache.publicSettingsLoaded = true
    cache.cachedPublicSettings = { ...publicSettings, login_agreement_enabled: undefined }
    getPublicSettingsMock.mockResolvedValueOnce(null)
    const wrapper = mountLogin()
    await flushPromises()
    expect(getPublicSettingsMock).toHaveBeenCalledTimes(1)
    expect(getPublicSettingsMock).toHaveBeenCalledWith(true)
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeDefined()
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(getPublicSettingsMock).toHaveBeenCalledTimes(2)
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeUndefined()
  })

  it('does not bypass an enabled but incomplete challenge', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: true })
    const wrapper = mountLogin()
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('recovery.settings')
    expect(wrapper.get('button[type=submit]').attributes('disabled')).toBeDefined()
  })

  it.each(['/keys', '/creative-studio?application=presenton&state=abc'])('preserves %s when switching to registration', async (redirect) => {
    query.redirect = redirect
    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).toContain('auth.signUp')
    expect(wrapper.getComponent({ name: 'RouterLink' }).props('to')).toEqual({
      path: '/register', query: { redirect }
    })
  })

  it('hides the registration entry when registration is disabled', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      registration_enabled: false
    })

    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).not.toContain('auth.signUp')
  })
})
