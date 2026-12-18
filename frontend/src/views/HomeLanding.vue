<template>
  <div class="landing" data-testid="default-home">
    <svg class="symbol-library" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <symbol id="landing-icon-arrow" viewBox="0 0 24 24"><path d="M5 12h14m-6-6 6 6-6 6"/></symbol>
      <symbol id="landing-icon-external" viewBox="0 0 24 24"><path d="M7 17 17 7M7 7h10v10"/></symbol>
      <symbol id="landing-icon-key" viewBox="0 0 24 24"><circle cx="8" cy="15" r="4"/><path d="m11 12 8-8m-3 3 3 3m-6 0 2 2"/></symbol>
      <symbol id="landing-icon-plaza" viewBox="0 0 24 24"><path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z"/></symbol>
      <symbol id="landing-icon-menu" viewBox="0 0 24 24"><path d="M4 6h16M4 12h16M4 18h16"/></symbol>
      <symbol id="landing-icon-close" viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18"/></symbol>
      <symbol id="landing-icon-copy" viewBox="0 0 24 24"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></symbol>
      <symbol id="landing-icon-check" viewBox="0 0 24 24"><path d="m5 12 4 4L19 6"/></symbol>
      <symbol id="landing-icon-book" viewBox="0 0 24 24"><path d="M12 5v15m0-15c-2-2-5-2-9-1v14c4-1 7-1 9 2 2-3 5-3 9-2V4c-4-1-7-1-9 1Z"/></symbol>
    </svg>
    <a class="skip" href="#landing-main">{{ t('home.orbit.skip') }}</a>

    <header ref="header" class="site-header">
      <div class="shell header-inner">
        <a class="brand" href="#landing-top" @click="menuOpen = false">
          <img class="brand-mark" :src="siteLogo" alt="" width="36" height="36">
          <span>{{ siteName }}</span>
        </a>
        <button type="button" class="icon-button menu-toggle" ref="menuToggle" :aria-expanded="menuOpen" aria-controls="landing-nav" :aria-label="t(menuOpen ? 'home.orbit.closeMenu' : 'home.orbit.openMenu')" @click="toggleMenu">
          <svg aria-hidden="true"><use :href="menuOpen ? '#landing-icon-close' : '#landing-icon-menu'"/></svg>
        </button>
        <nav class="nav" id="landing-nav" ref="nav" :inert="menuNarrow && !menuOpen" :data-open="menuOpen ? '' : undefined" :aria-label="t('home.landing.navigation')" @click="closeOnLink">
          <RouterLink :to="dashboardPath">{{ t('home.orbit.console') }}</RouterLink>
          <RouterLink to="/creative-studio">{{ t('home.orbit.studio') }}</RouterLink>
          <a :href="scienceUrl">{{ t('home.orbit.science') }}</a>
          <component :is="docUrl ? 'a' : RouterLink" v-bind="docsLink" class="nav-docs">
            <svg aria-hidden="true"><use href="#landing-icon-book"/></svg><span>{{ t('home.orbit.docs') }}</span>
          </component>
        </nav>
        <div class="header-actions">
          <ThemeToggle />
          <LocaleSwitcher :show-flags="false" class="landing-locale" />
          <RouterLink class="login" :to="isAuthenticated ? dashboardPath : '/login'">
            {{ t(isAuthenticated ? 'home.dashboard' : 'home.login') }}<svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg>
          </RouterLink>
        </div>
      </div>
    </header>

    <main id="landing-main" tabindex="-1">
      <div id="landing-top"></div>
      <section class="hero" aria-labelledby="hero-title">
        <div class="hero-content shell">
          <p class="eyebrow"><span class="eyebrow-mark"></span><span>{{ t('home.orbit.gatewayLabel') }}</span></p>
          <h1 id="hero-title"><span>{{ t('home.orbit.heroFirst') }}</span><span class="accent">{{ t('home.orbit.heroSecond') }}</span></h1>
          <p class="hero-lead">{{ t('home.orbit.heroDescription') }}</p>
        </div>

        <HomeOrbit :show-model-plaza-entry="showModelPlazaEntry" />
        <div class="shell hero-bottom">
          <div class="hero-actions">
            <RouterLink class="button primary" to="/keys"><svg aria-hidden="true"><use href="#landing-icon-key"/></svg><span>{{ t('home.orbit.getKey') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></RouterLink>
            <RouterLink class="button secondary" to="/model-plaza"><svg aria-hidden="true"><use href="#landing-icon-plaza"/></svg><span>{{ t('nav.modelPlaza') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></RouterLink>
          </div>
        </div>
      </section>

      <div id="products" class="shell product-chapters">
        <section id="quickstart" class="product-chapter" aria-labelledby="gateway-title">
          <div class="chapter-copy">
            <h2 id="gateway-title">{{ t('home.orbit.gateway') }}</h2>
            <p>{{ t('home.orbit.gatewayDescription') }}</p>
            <div class="chapter-actions">
              <RouterLink class="button secondary" :to="dashboardPath">
                {{ t('home.orbit.openConsole') }}<svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg>
              </RouterLink>
              <component :is="docUrl ? 'a' : RouterLink" v-bind="docsLink" class="product-link">
                {{ t('home.orbit.readDocs') }}<svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg>
              </component>
            </div>
            <details class="quickstart-example">
              <summary>
                <svg aria-hidden="true"><use href="#landing-icon-plaza"/></svg> {{ t('home.orbit.quickTitle') }}
              </summary>
              <p>{{ t('home.orbit.quickDescription') }}</p>
              <div class="code-panel">
                <div class="code-header">
                  <code>GET /v1/models</code>
                  <button type="button" class="code-copy" @click="copyToClipboard(quickstartExample)">
                    <svg aria-hidden="true"><use :href="copied ? '#landing-icon-check' : '#landing-icon-copy'"/></svg>
                    <span>{{ t(copied ? 'home.landing.copied' : 'home.landing.copy') }}</span>
                  </button>
                </div>
                <pre><code><span class="code-command">curl</span>{{ ' ' }}<span class="code-string">'{{ quickstartEndpoint }}'</span>{{ quickstartAuthHeader }}</code></pre>
              </div>
            </details>
          </div>
          <div class="chapter-art">
            <img :src="gatewayArt" width="1200" height="800" loading="lazy" decoding="async" alt="">
          </div>
        </section>

        <section id="studio" class="product-chapter chapter-studio" aria-labelledby="studio-title">
          <div class="chapter-copy">
            <h2 id="studio-title">{{ t('home.orbit.studio') }}</h2>
            <p>{{ t('home.orbit.studioDescription') }}</p>
            <RouterLink class="button secondary" to="/creative-studio">
              {{ t('home.orbit.openStudio') }}<svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg>
            </RouterLink>
          </div>
          <div class="chapter-art">
            <img :src="studioArt" width="1200" height="800" loading="lazy" decoding="async" alt="">
          </div>
        </section>

        <section id="science" class="product-chapter chapter-research" aria-labelledby="science-title">
          <div class="chapter-copy">
            <h2 id="science-title">{{ t('home.orbit.science') }}</h2>
            <p>{{ t('home.orbit.scienceDescription') }}</p>
            <a :href="scienceUrl" class="button secondary">
              {{ t('home.orbit.scienceVisit') }}<svg aria-hidden="true"><use href="#landing-icon-external"/></svg>
            </a>
          </div>
          <div class="chapter-art">
            <img :src="researchArt" width="1200" height="800" loading="lazy" decoding="async" alt="">
          </div>
        </section>
      </div>
    </main>

    <footer class="footer">
      <div class="shell footer-inner">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <nav :aria-label="t('home.landing.footerNavigation')">
          <component :is="docUrl ? 'a' : RouterLink" v-bind="docsLink">{{ t('home.orbit.footerDocs') }}</component>
        </nav>
      </div>
    </footer>
  </div>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import gatewayArt from '@/assets/landing/product-gateway.webp'
import studioArt from '@/assets/landing/product-studio.webp'
import researchArt from '@/assets/landing/product-research.webp'
import HomeOrbit from './HomeOrbit.vue'

const props = defineProps<{
  siteName: string
  siteLogo: string
  docUrl: string
  apiBaseUrl: string
  showModelPlazaEntry: boolean
  isAuthenticated: boolean
  dashboardPath: string
  currentYear: number
}>()

const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()
const scienceUrl = 'https://zerowallscience.org/'
const header = ref<HTMLElement | null>(null)
const nav = ref<HTMLElement | null>(null)
const menuToggle = ref<HTMLButtonElement | null>(null)
const menuOpen = ref(false)
const menuNarrow = ref(false)
const menuBreakpoint = window.matchMedia('(max-width: 900px)')

const docsLink = computed(() => props.docUrl
  ? { href: props.docUrl, target: '_blank', rel: 'noopener noreferrer' }
  : { to: '/docs' })

const apiAddress = computed(() => {
  const base = new URL(sanitizeUrl(props.apiBaseUrl) || window.location.origin)
  return base.origin + base.pathname.replace(/\/+$/, '')
})
const quickstartEndpoint = computed(() => {
  const address = apiAddress.value
  return (address.endsWith('/v1') ? address + '/models' : address + '/v1/models').replace(/'/g, '%27')
})
const quickstartAuthHeader = ' \\\n  -H "Authorization: Bearer $SUB2API_KEY"'
const quickstartExample = computed(() => "curl '" + quickstartEndpoint.value + "'" + quickstartAuthHeader)

async function toggleMenu(event: MouseEvent) {
  menuOpen.value = !menuOpen.value
  if (menuOpen.value && event.detail === 0) {
    await nextTick()
    nav.value?.querySelector('a')?.focus()
  }
}

function closeOnLink(event: MouseEvent) {
  if (event.target instanceof Element && event.target.closest('a')) menuOpen.value = false
}
function closeOnOutside(event: PointerEvent) {
  if (event.target instanceof Node && !header.value?.contains(event.target)) menuOpen.value = false
}
function closeOnEscape(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !menuOpen.value) return
  menuOpen.value = false
  menuToggle.value?.focus()
}
function updateBreakpoint() {
  menuNarrow.value = menuBreakpoint.matches
  menuOpen.value = false
}

onMounted(() => {
  updateBreakpoint()
  menuBreakpoint.addEventListener?.('change', updateBreakpoint)
  document.addEventListener('pointerdown', closeOnOutside)
  document.addEventListener('keydown', closeOnEscape)
})
onBeforeUnmount(() => {
  menuBreakpoint.removeEventListener?.('change', updateBreakpoint)
  document.removeEventListener('pointerdown', closeOnOutside)
  document.removeEventListener('keydown', closeOnEscape)
})
</script>

<style scoped src="./home-landing.css"></style>
