<template>
  <div ref="landing" class="landing" data-testid="default-home">
    <svg class="symbol-library" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <symbol id="landing-icon-arrow" viewBox="0 0 24 24"><path d="M5 12h14m-6-6 6 6-6 6"/></symbol>
      <symbol id="landing-icon-external" viewBox="0 0 24 24"><path d="M7 17 17 7M7 7h10v10"/></symbol>
      <symbol id="landing-icon-key" viewBox="0 0 24 24"><circle cx="8" cy="15" r="4"/><path d="m11 12 8-8m-3 3 3 3m-6 0 2 2"/></symbol>
      <symbol id="landing-icon-terminal" viewBox="0 0 24 24"><path d="m5 7 5 5-5 5m8 0h6"/></symbol>
      <symbol id="landing-icon-menu" viewBox="0 0 24 24"><path d="M4 6h16M4 12h16M4 18h16"/></symbol>
      <symbol id="landing-icon-close" viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18"/></symbol>
      <symbol id="landing-icon-layers" viewBox="0 0 24 24"><path d="m12 3 9 5-9 5-9-5 9-5Zm-9 9 9 5 9-5M3 16l9 5 9-5"/></symbol>
      <symbol id="landing-icon-film" viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="m10 9 5 3-5 3z"/></symbol>
      <symbol id="landing-icon-science-icon" viewBox="0 0 24 24"><path d="M9 3h6m-5 0v8l-5 7a2 2 0 0 0 2 3h10a2 2 0 0 0 2-3l-5-7V3M8 15h8"/></symbol>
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
          <RouterLink to="/image-studio">{{ t('home.orbit.studio') }}</RouterLink>
          <a :href="scienceUrl">{{ t('home.orbit.science') }}</a>
          <component :is="docUrl ? 'a' : RouterLink" :href="docUrl || undefined" :to="docUrl ? undefined : '/docs'" :target="docUrl ? '_blank' : undefined" :rel="docUrl ? 'noopener noreferrer' : undefined" class="nav-docs" ><svg aria-hidden="true"><use href="#landing-icon-book"/></svg><span>{{ t('home.orbit.docs') }}</span></component>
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
            <a class="button secondary" href="#quickstart"><svg aria-hidden="true"><use href="#landing-icon-terminal"/></svg><span>{{ t('home.orbit.quickstart') }}</span></a>
          </div>
        </div>
      </section>

      <section class="products" id="products" aria-labelledby="products-title">
        <div class="shell">
          <div class="section-heading">
            <h2 id="products-title">{{ t('home.orbit.products') }}</h2>
          </div>
          <div class="product-showcase" data-motion-region>
            <div class="product-choices"  :aria-label="t('home.orbit.chooseProduct')" role="group">
              <button type="button" data-product="api" :aria-pressed="product === 'api'" @click="product = 'api'"><span class="product-icon model-icon"><svg aria-hidden="true"><use href="#landing-icon-layers"/></svg></span><span>{{ t('home.orbit.console') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></button>
              <button type="button" data-product="studio" :aria-pressed="product === 'studio'" @click="product = 'studio'"><span class="product-icon media-icon"><svg aria-hidden="true"><use href="#landing-icon-film"/></svg></span><span>{{ t('home.orbit.studio') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></button>
              <button type="button" data-product="research" :aria-pressed="product === 'research'" @click="product = 'research'"><span class="product-icon science-icon"><svg aria-hidden="true"><use href="#landing-icon-science-icon"/></svg></span><span>{{ t('home.orbit.science') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></button>
            </div>
            <div class="product-display">
              <article class="product-scene" data-scene="api" v-show="product === 'api'">
                <div class="scene-copy">
                  <h3>{{ t('home.orbit.consoleTitle') }}</h3>
                  <p>{{ t('home.orbit.consoleDescription') }}</p>
                  <RouterLink class="product-link" :to="dashboardPath"><span>{{ t('home.orbit.openConsole') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></RouterLink>
                </div>
                <div class="scene-visual api-visual" aria-hidden="true">
                  <div class="scene-orbit"></div>
                  <span class="scene-node node-key"><svg aria-hidden="true"><use href="#landing-icon-key"/></svg><span>{{ t('home.orbit.apiKey') }}</span></span>
                  <span class="scene-node node-model"><svg aria-hidden="true"><use href="#landing-icon-layers"/></svg><span>{{ t('home.orbit.modelAccess') }}</span></span>
                  <span class="scene-node node-log"><svg aria-hidden="true"><use href="#landing-icon-terminal"/></svg><span>{{ t('home.orbit.usage') }}</span></span>
                  <span class="scene-core"><svg aria-hidden="true"><use href="#landing-icon-terminal"/></svg></span>
                </div>
              </article>
              <article class="product-scene" data-scene="studio" v-show="product === 'studio'">
                <div class="scene-copy">
                  <h3>{{ t('home.orbit.studioTitle') }}</h3>
                  <p>{{ t('home.orbit.studioDescription') }}</p>
                  <RouterLink class="product-link" to="/image-studio"><span>{{ t('home.orbit.openStudio') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></RouterLink>
                </div>
                <div class="scene-visual studio-visual" aria-hidden="true">
                  <div class="studio-sheet studio-back"></div><div class="studio-sheet studio-middle"></div>
                  <div class="studio-sheet studio-front"><svg aria-hidden="true"><use href="#landing-icon-film"/></svg></div>
                </div>
              </article>
              <article class="product-scene" data-scene="research" v-show="product === 'research'">
                <div class="scene-copy">
                  <h3>{{ t('home.orbit.researchTitle') }}</h3>
                  <p>{{ t('home.orbit.researchDescription') }}</p>
                  <a class="product-link" href="#science"><span>{{ t('home.orbit.openResearch') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></a>
                </div>
                <div class="scene-visual research-visual" aria-hidden="true">
                  <div class="research-ring"></div><div class="research-ring"></div><div class="research-ring"></div>
                  <span class="scene-core"><svg aria-hidden="true"><use href="#landing-icon-science-icon"/></svg></span>
                </div>
              </article>
            </div>
          </div>
        </div>
      </section>

      <section id="quickstart" class="shell quickstart" aria-labelledby="quick-title">
        <div class="quick-content">
          <p class="eyebrow"><span class="eyebrow-mark"></span><span>{{ t('home.orbit.quickstartLabel') }}</span></p>
          <h2 id="quick-title">{{ t('home.orbit.quickTitle') }}</h2>
          <p>{{ t('home.orbit.quickDescription') }}</p>
          <component :is="docUrl ? 'a' : RouterLink" :href="docUrl || undefined" :to="docUrl ? undefined : '/docs'" :target="docUrl ? '_blank' : undefined" :rel="docUrl ? 'noopener noreferrer' : undefined" class="product-link" ><span>{{ t('home.orbit.readDocs') }}</span><svg aria-hidden="true"><use href="#landing-icon-arrow"/></svg></component>
          <div class="endpoint">
            <span>{{ t('home.orbit.apiAddress') }}</span>
            <code>{{ apiAddress }}</code>
            <button type="button" class="icon-button copy-endpoint" @click="copyAddress(apiAddress)" :aria-label="t('home.orbit.copyAddress')" :title="t('home.orbit.copyAddress')"><svg aria-hidden="true"><use :href="addressCopied ? '#landing-icon-check' : '#landing-icon-copy'"/></svg></button>
          </div>
        </div>
        <div class="code-panel" data-motion-region>
          <div class="code-header"><span><svg aria-hidden="true"><use href="#landing-icon-terminal"/></svg><code>GET /v1/models</code></span>
            <button type="button" class="code-copy" @click="copyToClipboard(quickstartExample)"><svg aria-hidden="true"><use :href="copied ? '#landing-icon-check' : '#landing-icon-copy'"/></svg><span>{{ t(copied ? 'home.landing.copied' : 'home.landing.copy') }}</span></button>
          </div>
          <pre><code><span class="code-command">curl</span>{{ ' ' }}<span class="code-string">'{{ quickstartEndpoint }}'</span>{{ quickstartAuthHeader }}</code></pre>
          <div class="terminal-progress" aria-hidden="true"></div>
        </div>
        <div id="flow" ref="flowSection" class="flow" data-motion-region :data-direction="flow">
          <div>
            <h3>{{ t('home.orbit.flowTitle') }}</h3>
            <p>{{ t('home.orbit.flowDescription') }}</p>
          </div>
          <div class="flow-route" aria-live="polite">
            <span>{{ t(flow === 'request' ? 'home.orbit.yourApp' : 'home.orbit.model') }}</span><i class="flow-connector" aria-hidden="true"><span></span></i>
            <strong>{{ t('home.orbit.brandApi', { site: siteName }) }}</strong><i class="flow-connector" aria-hidden="true"><span></span></i>
            <span>{{ t(flow === 'request' ? 'home.orbit.model' : 'home.orbit.yourApp') }}</span>
          </div>
          <div class="flow-controls" :aria-label="t('home.orbit.flowDirection')">
            <button type="button" :aria-pressed="flow === 'request'" @click="sendFlow('request')">{{ t('home.orbit.request') }}</button>
            <button type="button" :aria-pressed="flow === 'response'" @click="sendFlow('response')">{{ t('home.orbit.response') }}</button>
          </div>
        </div>
      </section>

      <section id="science" class="shell science" aria-labelledby="science-title">
        <div class="science-inner" data-motion-region>
          <div class="science-copy">
            <p class="eyebrow"><span class="eyebrow-mark"></span><span>{{ t('home.orbit.science') }}</span></p>
            <h2 id="science-title" tabindex="-1">{{ t('home.orbit.scienceTitle') }}</h2>
            <p>{{ t('home.orbit.scienceDescription') }}</p>
            <a :href="scienceUrl" class="button secondary"><span>{{ t('home.orbit.scienceVisit') }}</span><svg aria-hidden="true"><use href="#landing-icon-external"/></svg></a>
          </div>
          <div class="science-window">
            <div class="science-window-bar" aria-hidden="true"><i></i><i></i><i></i><span>ZeroWallScience</span></div>
            <img :src="scienceWorkspace" width="1248" height="780" loading="lazy" decoding="async" :alt="t('home.orbit.scienceImageAlt')">
          </div>
        </div>
      </section>
    </main>

    <footer class="footer">
      <div class="shell footer-inner">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <nav :aria-label="t('home.landing.footerNavigation')">
          <component :is="docUrl ? 'a' : RouterLink" :href="docUrl || undefined" :to="docUrl ? undefined : '/docs'" :target="docUrl ? '_blank' : undefined" :rel="docUrl ? 'noopener noreferrer' : undefined">{{ t('home.orbit.footerDocs') }}</component>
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
import scienceWorkspace from '@/assets/landing/science-workspace.webp'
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
const { copied: addressCopied, copyToClipboard: copyAddress } = useClipboard()
const scienceUrl = 'https://zerowallscience.org/'
const landing = ref<HTMLElement | null>(null)
const header = ref<HTMLElement | null>(null)
const nav = ref<HTMLElement | null>(null)
const menuToggle = ref<HTMLButtonElement | null>(null)
const flowSection = ref<HTMLElement | null>(null)
const menuOpen = ref(false)
const menuNarrow = ref(false)
const product = ref<'api' | 'studio' | 'research'>('api')
const flow = ref<'request' | 'response'>('request')
const menuBreakpoint = window.matchMedia('(max-width: 900px)')
const motionPreference = window.matchMedia('(prefers-reduced-motion: reduce)')
let motionObserver: IntersectionObserver | undefined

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

function sendFlow(direction: 'request' | 'response') {
  flow.value = direction
  if (motionPreference.matches) return
  const packets = flowSection.value?.querySelectorAll<HTMLElement>('.flow-connector span')
  packets?.forEach((packet, index) => {
    if (typeof packet.animate !== 'function') return
    for (const animation of packet.getAnimations()) animation.cancel()
    packet.animate([{ translate: '0' }, { translate: 'var(--packet-travel)' }], {
      duration: 620,
      delay: index * 170,
      easing: 'cubic-bezier(.22,1,.36,1)',
      fill: 'both',
    })
  })
}

onMounted(() => {
  updateBreakpoint()
  menuBreakpoint.addEventListener?.('change', updateBreakpoint)
  document.addEventListener('pointerdown', closeOnOutside)
  document.addEventListener('keydown', closeOnEscape)
  if ('IntersectionObserver' in window) {
    motionObserver = new IntersectionObserver(entries => {
      for (const entry of entries) entry.target.toggleAttribute('data-visible', entry.intersectionRatio >= .2)
    }, { threshold: .2 })
    landing.value?.querySelectorAll('[data-motion-region]').forEach(element => motionObserver?.observe(element))
  }
})
onBeforeUnmount(() => {
  menuBreakpoint.removeEventListener?.('change', updateBreakpoint)
  document.removeEventListener('pointerdown', closeOnOutside)
  document.removeEventListener('keydown', closeOnEscape)
  motionObserver?.disconnect()
})
</script>

<style scoped src="./home-landing.css"></style>
