import { createI18n } from 'vue-i18n'

type LocaleCode = 'en' | 'zh'

type LocaleMessages = Record<string, any>

const LOCALE_KEY = 'sub2api_locale'
const DEFAULT_LOCALE: LocaleCode = 'en'

const localeLoaders: Record<LocaleCode, () => Promise<{ default: LocaleMessages }>> = {
  en: () => import('./locales/en'),
  zh: () => import('./locales/zh')
}

const publicLoaders = {
  en: () => import('./locales/en/public'),
  zh: () => import('./locales/zh/public')
}

const consoleLoaders = {
  en: () => import('./locales/en/console'),
  zh: () => import('./locales/zh/console')
}

function isLocaleCode(value: string): value is LocaleCode {
  return value === 'en' || value === 'zh'
}

function getDefaultLocale(): LocaleCode {
  const saved = localStorage.getItem(LOCALE_KEY)
  if (saved && isLocaleCode(saved)) {
    return saved
  }

  const browserLang = navigator.language.toLowerCase()
  if (browserLang.startsWith('zh')) {
    return 'zh'
  }

  return DEFAULT_LOCALE
}

export const i18n = createI18n({
  legacy: false,
  locale: getDefaultLocale(),
  fallbackLocale: DEFAULT_LOCALE,
  messages: {},
  // 禁用 HTML 消息警告 - 引导步骤使用富文本内容（driver.js 支持 HTML）
  // 这些内容是内部定义的，不存在 XSS 风险
  warnHtmlMessage: false
})

// Each level contains every key of the previous one. Never downgrade a
// locale if a slow public import finishes after a redirect to the console.
const loaders = [publicLoaders, consoleLoaders, localeLoaders]
const loaded = new Map<LocaleCode, number>()
const inFlight = new Map<string, Promise<void>>()

export function loadLocaleMessages(locale: LocaleCode, level = 2): Promise<void> {
  if ((loaded.get(locale) ?? -1) >= level) return Promise.resolve()
  const key = locale + level
  const previous = inFlight.get(key)
  if (previous) return previous
  const pending = loaders[level][locale]().then(module => {
    if ((loaded.get(locale) ?? -1) < level) {
      i18n.global.setLocaleMessage(locale, module.default)
      loaded.set(locale, level)
    }
  }).finally(() => inFlight.delete(key))
  inFlight.set(key, pending)
  return pending
}

const publicRoutes = new Set(['/', '/home', '/login', '/register', '/forgot-password', '/reset-password', '/email-verify', '/key-usage'])
function localeLevel(path: string) {
  if (path === '/admin' || path.startsWith('/admin/')) return 2
  return publicRoutes.has(path) ? 0 : 1
}

export async function initI18n(path: string): Promise<void> {
  await loadLocaleMessages(getLocale(), localeLevel(path))
  document.documentElement.setAttribute('lang', getLocale())
}

export async function setLocale(locale: string): Promise<void> {
  if (!isLocaleCode(locale)) {
    return
  }

  const { default: router } = await import('@/router')
  await loadLocaleMessages(locale, localeLevel(router.currentRoute.value.path))
  i18n.global.locale.value = locale
  localStorage.setItem(LOCALE_KEY, locale)
  document.documentElement.setAttribute('lang', locale)

  // 同步更新浏览器页签标题，使其跟随语言切换
  const { resolveRouteDocumentTitle } = await import('@/router/title')
  const { useAppStore } = await import('@/stores/app')
  const { useAuthStore } = await import('@/stores/auth')
  const { useAdminSettingsStore } = await import('@/stores/adminSettings')
  const route = router.currentRoute.value
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const adminSettingsStore = useAdminSettingsStore()
  const customMenuItems = [
    ...(appStore.cachedPublicSettings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  document.title = resolveRouteDocumentTitle(route, appStore.siteName, customMenuItems)
}

export function getLocale(): LocaleCode {
  const current = i18n.global.locale.value
  return isLocaleCode(current) ? current : DEFAULT_LOCALE
}

export const availableLocales = [
  { code: 'en', name: 'English', flag: '🇺🇸' },
  { code: 'zh', name: '中文', flag: '🇨🇳' }
] as const

export default i18n
