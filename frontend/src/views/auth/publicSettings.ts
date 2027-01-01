import type { PublicSettings } from '@/types'
import type { useAppStore } from '@/stores/app'

export function usableLoginSettings(settings?: PublicSettings | null): settings is PublicSettings {
  if (!settings) return false
  return [
    settings.registration_enabled, settings.backend_mode_enabled, settings.password_reset_enabled,
    settings.turnstile_enabled, settings.tencent_captcha_enabled, settings.aliyun_captcha_enabled,
    settings.login_agreement_enabled, settings.passkey_enabled, settings.linuxdo_oauth_enabled,
    settings.oidc_oauth_enabled, settings.github_oauth_enabled, settings.google_oauth_enabled,
    settings.dingtalk_oauth_enabled, settings.wechat_oauth_enabled
  ].every(value => typeof value === 'boolean') &&
    (!settings.login_agreement_enabled || !!settings.login_agreement_documents?.some(doc => doc.title?.trim())) &&
    (!settings.turnstile_enabled || !!settings.turnstile_site_key?.trim()) &&
    (!settings.tencent_captcha_enabled || !!settings.tencent_captcha_app_id?.trim()) &&
    (!settings.aliyun_captcha_enabled || !!(settings.aliyun_captcha_scene_id?.trim() && settings.aliyun_captcha_prefix?.trim()))
}

export function usableRegistrationSettings(settings?: PublicSettings | null): settings is PublicSettings {
  return usableLoginSettings(settings) && [
    settings.email_verify_enabled, settings.promo_code_enabled, settings.invitation_code_enabled,
    settings.affiliate_enabled, settings.registration_email_domain_quota_enabled
  ].every(value => typeof value === 'boolean')
}

// The settings embedded by older servers may omit captcha or registration
// fields. Force one shared refresh before using such a configuration.
export async function readAuthSettings(store: ReturnType<typeof useAppStore>, retry = false) {
  const cached = store.cachedPublicSettings
  const complete = usableRegistrationSettings(cached)
  const settings = await store.fetchPublicSettings(retry || (store.publicSettingsLoaded && !complete))
  if (!settings) throw new Error('Public settings unavailable')
  return settings
}
