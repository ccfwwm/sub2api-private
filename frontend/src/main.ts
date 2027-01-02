import { createApp, watch } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { clearInitialData, prepareInitialData } from './router/initialData'
import { clearUsagePreviews } from './views/user/usagePreview'
import { useAuthStore } from '@/stores/auth'
import { keysAPI } from '@/api/keys'
import { usageAPI } from '@/api/usage'
import i18n, { initI18n } from './i18n'
import { useAppStore } from '@/stores/app'
import { consoleBrandLogo, updateFavicon } from '@/utils/branding'
import { isIOSDevice } from '@/utils/device'
import { initTheme } from '@/composables/useTheme'
import './style.css'

function initIOSViewportZoomFix() {
  // iOS Safari 在输入框字号小于 16px 时聚焦会自动放大页面，且失焦后不会恢复。
  // 限制 maximum-scale 可阻止该行为；iOS 10+ 用户仍可双指手动缩放，不影响可访问性。
  // 仅在 iOS 设备上注入，避免影响 Android Chrome 的手动缩放能力。
  if (!isIOSDevice()) return

  const viewport = document.querySelector('meta[name="viewport"]')
  if (!viewport) return

  const content = viewport.getAttribute('content') || ''
  if (/maximum-scale/i.test(content)) return
  viewport.setAttribute('content', `${content}, maximum-scale=1.0`)
}

async function bootstrap() {
  // A failed link can still have a sheet in Chromium. Verify the applied CSS,
  // then restore the normal cascade order before Vite appends lazy route styles.
  const initialStyles = document.querySelectorAll('body > link[rel="stylesheet"]')
  if (initialStyles.length) {
    if (!getComputedStyle(document.documentElement).getPropertyValue('--app-css-ready')) {
      throw new Error('App stylesheet unavailable')
    }
    document.head.append(...initialStyles)
  }
  // Apply theme class globally before app mount to keep all routes consistent.
  initTheme()
  initIOSViewportZoomFix()

  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)

  // Initialize settings from injected config BEFORE mounting (prevents flash)
  // This must happen after pinia is installed but before router and i18n
  const appStore = useAppStore()
  appStore.initFromInjectedConfig()

  // Set document title immediately after config is loaded
  if (appStore.siteName && appStore.siteName !== 'Sub2API') {
    document.title = `${appStore.siteName} - AI API Gateway`
  }
  updateFavicon(consoleBrandLogo(appStore.siteName, window.location.origin, appStore.siteLogo))

  // Start locale and route downloads together. Await the messages for the
  // final route (including auth redirects) before its components render.
  app.use(i18n)
  const auth = useAuthStore()
  const resetPrivateData = () => {
    clearInitialData()
    clearUsagePreviews()
  }
  watch([() => auth.user?.id, () => auth.user?.role, () => auth.token], resetPrivateData, { flush: 'sync' })
  window.addEventListener('storage', ({ key }) => {
    if (key === null || key === 'auth_token' || key === 'auth_user') resetPrivateData()
  })
  window.addEventListener('pagehide', resetPrivateData)
  router.onError(clearInitialData)
  router.afterEach((_to, _from, failure) => { if (failure) clearInitialData() })
  // Runs after the access/feature/compliance guards in router/index.ts.
  router.beforeEach(async (to, from) => {
    clearInitialData()
    if (auth.isAuthenticated && to.path !== from.path && to.meta.requiresAuth === true) {
      prepareInitialData(to.path, keysAPI, usageAPI)
    }
    // beforeResolve handles an import failure on the foreground navigation.
    void initI18n(to.path).catch(() => {})
    // Allow Axios interceptors to dispatch the first page before module
    // preloads consume the connection pool on HTTP/1.1.
    if (['/keys', '/usage'].includes(to.path) && to.path !== from.path && auth.isAuthenticated) {
      await new Promise(resolve => setTimeout(resolve, 4))
    }
  })
  router.beforeResolve(to => initI18n(to.path))
  app.use(router)

  // 等待路由器完成初始导航后再挂载，避免竞态条件导致的空白渲染
  await router.isReady()
  app.mount('#app')
}

void bootstrap().catch(() => {
  // The inline fallback also works when the entry script itself is missing.
  document.getElementById('boot')?.classList.add('failed')
})
