<template>
  <!-- Custom Home Content: Full Page Mode -->
  <div v-if="hasHomeContent" class="relative min-h-screen">
    <template v-if="isHomeContentUrl">
      <div v-if="!frameReady" class="pointer-events-none absolute inset-0 grid place-items-center">
        <LoadingSpinner size="lg" />
      </div>
      <iframe
        :key="homeContent.trim()"
        :src="homeContent.trim()"
        class="h-screen w-full border-0"
        allowfullscreen
        @load="frameReady = true"
      ></iframe>
    </template>
    <div v-else v-html="homeContent"></div>
  </div>

  <!-- Compact Home Page -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-white"
  >
    <header class="border-b border-gray-200 px-3 py-2 sm:px-6 sm:py-4 dark:border-dark-800">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-2 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-2">
          <img :src="landingSiteLogo" alt="Logo" class="h-9 w-9 shrink-0 rounded-lg object-contain" />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="order-last flex w-full flex-wrap items-center justify-evenly gap-1 border-t border-gray-200 pt-1 md:order-none md:w-auto md:gap-2 md:border-0 md:pt-0 dark:border-dark-800">
          <router-link v-if="!isAuthenticated" :to="dashboardPath" class="text-sm font-medium px-2">{{ t('home.dashboard') }}</router-link>
          <router-link to="/docs" class="text-sm font-medium px-2">{{ t('nav.imagevideoDocs') }}</router-link>
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="flex h-10 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
            :title="t('home.orbit.models')"
          >
            <Icon name="grid" size="md" />
            <span>{{ t('home.orbit.models') }}</span>
          </router-link>
        </div>
        <div class="flex items-center gap-1 sm:gap-2">
          <ThemeToggle />
          <LocaleSwitcher :show-flags="false" class="compact-locale" />
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-10 shrink-0 items-center justify-center rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 dark:bg-white dark:text-gray-900 dark:hover:bg-gray-200"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-2 py-10 sm:px-6 sm:py-16">
      <div class="w-full min-w-0 max-w-2xl text-center">
        <img :src="landingSiteLogo" alt="Logo" class="mx-auto mb-6 h-20 w-20 rounded-2xl object-contain" />
        <h1 class="[overflow-wrap:anywhere] text-3xl font-bold md:text-4xl">{{ siteName }}</h1>
        <p class="mt-4 whitespace-pre-wrap [overflow-wrap:anywhere] text-base text-gray-600 dark:text-dark-300">{{ siteSubtitle }}</p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="mt-8 inline-flex min-h-10 items-center justify-center rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
        </router-link>
        <HomeProductLinks />
      </div>
    </main>

    <footer class="min-w-0 border-t border-gray-200 px-4 py-5 text-center text-sm text-gray-500 [overflow-wrap:anywhere] sm:px-6 dark:border-dark-800 dark:text-dark-400">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <HomeLanding
    v-else
    :site-name="landingSiteName"
    :site-logo="landingSiteLogo"
    :doc-url="docUrl"
    :api-base-url="landingApiBaseUrl"
    :show-model-plaza-entry="showModelPlazaEntry"
    :is-authenticated="isAuthenticated"
    :dashboard-path="dashboardPath"
    :current-year="currentYear"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import HomeLanding from './HomeLanding.vue'
import HomeProductLinks from './HomeProductLinks.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { ciyuanSiteUrl, gatewayBrandLogo, isCiyuanBrand } from '@/utils/branding'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const landingSiteName = computed(() => siteName.value === 'Sub2API' ? t('home.landing.brand') : siteName.value)
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const landingSiteLogo = computed(() => gatewayBrandLogo(siteName.value, window.location.origin, siteLogo.value))
const landingApiBaseUrl = computed(() => appStore.cachedPublicSettings?.api_base_url
  || (isCiyuanBrand(siteName.value, window.location.origin) ? ciyuanSiteUrl : ''))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const frameReady = ref(false)
watch(() => homeContent.value.trim(), () => { frameReady.value = false })
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(() => appStore.cachedPublicSettings?.model_plaza_require_auth === true)
const showModelPlazaEntry = computed(() => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value))
const dashboardPath = computed(() => authStore.isAdmin ? '/admin/dashboard' : '/dashboard')
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  if (!appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
})
</script>

<style scoped>
@media (max-width: 390px) {
  .compact-locale :deep(button[aria-expanded] svg) { display: none; }
}
</style>
