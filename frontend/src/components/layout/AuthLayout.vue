<template>
  <div :class="portal ? 'public-entry auth-portal space-sky' : 'relative flex min-h-screen items-center justify-center overflow-hidden p-4'">
    <PublicHeader v-if="portal" :name="portalSiteName" :logo="portalLogo" />
    <!-- Background -->
    <div
      v-if="!portal"
      class="absolute inset-0 bg-gradient-to-br from-gray-50 via-primary-50/30 to-gray-100 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950"
    ></div>

    <!-- Decorative Elements -->
    <div v-if="!portal" class="pointer-events-none absolute inset-0 overflow-hidden">
      <!-- Gradient Orbs -->
      <div
        class="absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary-400/20 blur-3xl"
      ></div>
      <div
        class="absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-primary-500/15 blur-3xl"
      ></div>
      <div
        class="absolute left-1/2 top-1/2 h-96 w-96 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary-300/10 blur-3xl"
      ></div>

      <!-- Grid Pattern -->
      <div
        class="absolute inset-0 bg-[linear-gradient(rgba(20,184,166,0.03)_1px,transparent_1px),linear-gradient(90deg,rgba(20,184,166,0.03)_1px,transparent_1px)] bg-[size:64px_64px]"
      ></div>
    </div>

    <!-- Content Container -->
    <component :is="portal ? 'main' : 'div'" :class="portal ? 'auth-portal-form' : 'relative z-10 w-full max-w-md'">
      <HomeOrbit v-if="portal" compact />
      <!-- Logo/Brand -->
      <div v-if="!portal" class="mb-8 text-center">
        <!-- Custom Logo or Default Logo -->
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl shadow-lg shadow-primary-500/30"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-gradient mb-2 text-3xl font-bold">
            {{ siteName }}
          </h1>
          <p class="text-sm text-gray-500 dark:text-dark-400">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div :class="portal ? 'auth-portal-card' : 'card-glass rounded-2xl p-8 shadow-glass'">
        <slot />
      </div>

      <!-- Footer Links -->
      <div v-if="!portal || $slots.footer" class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div v-if="!portal" class="mt-8 text-center text-xs text-gray-500 dark:text-dark-400">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </component>
    <footer v-if="portal">&copy; {{ currentYear }} {{ portalSiteName }}</footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import PublicHeader from './PublicHeader.vue'
import HomeOrbit from '@/views/HomeOrbit.vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { gatewayBrandLogo } from '@/utils/branding'

const appStore = useAppStore()
const { t } = useI18n()
const props = defineProps<{ portal?: boolean }>()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const portalSiteName = computed(() => siteName.value === 'Sub2API' ? t('home.landing.brand') : siteName.value)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const portalLogo = computed(() => gatewayBrandLogo(siteName.value, window.location.origin, siteLogo.value))
const customSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle)
const siteSubtitle = computed(() => customSubtitle.value || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  if (!props.portal && !appStore.publicSettingsLoaded) appStore.fetchPublicSettings()
})
</script>

<style scoped>
.text-gradient {
  @apply bg-gradient-to-r from-primary-600 to-primary-500 bg-clip-text text-transparent;
}

.auth-portal {
  display: flex;
  flex-direction: column;
}
.dark .auth-portal > footer { color: #bdd1ea; }
html:not(.dark) .auth-portal > footer { color: #263f63; }
.auth-portal-form {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(375px, 440px);
  grid-template-rows: minmax(550px, auto);
  align-items: center;
  gap: clamp(28px, 6vw, 90px);
  width: min(1120px, 90%);
  /* Keep the tabs stationary as validation messages and optional fields appear. */
  margin: 0 auto auto;
  padding-block: max(16px, 50svh - 274px) 16px;
}
@media (max-width: 860px) {
  .auth-portal-form {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto auto;
    width: min(440px, calc(100% - 32px));
    padding-block: clamp(0px, 50svh - 422px, 140px) 12px;
    gap: 9px;
  }
  .auth-portal > footer { padding-block: 10px 16px; }
}
.auth-portal-card {
  align-self: start;
  padding: 26px 30px 28px;
  border-radius: 20px;
  border: 1px solid var(--stroke);
  background: var(--panel);
  box-shadow: 0 18px 50px #183c7714, 0 3px 12px #183c7708;
  overflow-wrap: anywhere;
}
.auth-portal-card :deep(.auth-content),
.auth-portal-card :deep(.auth-form) {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 18px;
}
.auth-portal-card :deep(.password-label) {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 4px 10px;
}
.auth-portal-card :deep(.input-hint),
.auth-portal-card :deep(.auth-option summary),
.auth-portal-card :deep(.auth-divider) {
  font-size: .8125rem;
  color: var(--subtle);
}
/* Action-only challenges have no inline widget until invoked. */
.auth-portal-card :deep(.auth-challenge) { display: contents; }
.auth-portal-card :deep(.turnstile-wrapper > [role=alert]),
.auth-portal-card :deep(.auth-notice),
.auth-portal-card :deep(.auth-pending) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  font-size: .8125rem;
  line-height: 1.5;
  border-radius: 10px;
  background: var(--wash);
  color: var(--subtle);
}
.auth-portal-card :deep(.turnstile-wrapper > [role=alert]),
.auth-portal-card :deep(.auth-notice) {
  background: #fff1f1;
  color: #a92335;
}
.dark .auth-portal-card :deep(.turnstile-wrapper > [role=alert]),
.dark .auth-portal-card :deep(.auth-notice) { background: #501e304d; color: #ffacb4; }
.auth-portal-card :deep(.turnstile-wrapper button),
.auth-portal-card :deep(.auth-notice button) { flex-shrink: 0; }
.auth-portal-card :deep(.auth-option summary) { cursor: pointer; }
.auth-portal-card :deep(.auth-option[open] summary) { margin-bottom: 8px; }
.auth-portal-card :deep(.password-label a) {
  font-size: .875rem;
  color: var(--brand);
  font-weight: 600;
}
.auth-portal-card :deep(.auth-content a:hover) { text-decoration: underline; }
.auth-portal-card :deep(.input-label) { color: var(--ink); margin-bottom: 6px; }
.auth-portal-card :deep(.input) {
  min-height: 46px;
  background: var(--panel);
  color: var(--ink);
  border-radius: 10px;
  box-shadow: none;
}
.auth-portal-card :deep(.input:not([aria-invalid="true"])) { border-color: var(--stroke); }
.auth-portal-card :deep(.input:focus) { outline: 2px solid var(--brand); outline-offset: 1px; }
.auth-portal-card :deep(.input::placeholder) { color: var(--subtle); opacity: .82; }
.auth-portal-card :deep(button[aria-controls]) { justify-content: center; width: 44px; padding: 0; color: var(--subtle); }
.auth-portal-card :deep(.btn) {
  border-radius: 10px;
  min-height: 46px;
  white-space: normal;
  box-shadow: none;
}
.auth-portal-card :deep(.btn-primary) {
  color: var(--inverse);
  background: var(--brand);
  font-weight: 600;
}
.auth-portal-card :deep(.btn-primary:enabled:hover) { filter: brightness(.93); }
.auth-portal-card :deep(.btn-secondary) {
  background: var(--panel);
  color: var(--ink);
  border: 1px solid var(--stroke);
}
.auth-portal-card :deep(.btn-secondary:enabled:hover) { background: var(--wash); }
.auth-portal-card :deep(.auth-providers) { display: flex; flex-wrap: wrap; gap: 8px; }
.auth-portal-card :deep(.auth-providers button) {
  flex: 1 1 auto;
  width: auto;
  padding: 6px;
  min-height: 44px;
  gap: 6px;
  font-size: .8125rem;
}
.auth-portal-card :deep(.auth-providers svg) { width: 16px; height: 16px; flex: none; margin: 0; }
@media (max-width: 640px) {
  .auth-portal-card { padding: 20px 16px; border-radius: 16px; }
  .auth-portal-card :deep(.auth-content),
  .auth-portal-card :deep(.auth-form) { gap: 14px; }
  .auth-portal-card :deep(.input) { font-size: 1rem; }
  .auth-portal-card :deep(.auth-providers) { gap: 6px; }
  .auth-portal-card :deep(.auth-providers button) { gap: 4px; padding-inline: 4px; }
}
@media (max-width: 640px) and (max-height: 660px) {
  .auth-portal-card { padding-block: 12px; }
  .auth-portal-card :deep(.auth-content),
  .auth-portal-card :deep(.auth-form) { gap: 10px; }
  .auth-portal-card :deep(.input-label) { margin-bottom: 4px; }
  .auth-portal-card :deep(.input),
  .auth-portal-card :deep(.btn) { min-height: 44px; }
}
</style>
