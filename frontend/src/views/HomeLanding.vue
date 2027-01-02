<template>
  <div class="public-entry landing" data-testid="default-home">
    <a class="skip" href="#landing-main">{{ t('home.orbit.skip') }}</a>
    <PublicHeader class="landing-header" :name="siteName" :logo="siteLogo">
      <RouterLink :to="dashboardPath">{{ t('home.dashboard') }}</RouterLink>
      <RouterLink v-if="showModelPlazaEntry" to="/model-plaza">{{ t('home.orbit.models') }}</RouterLink>
      <a href="#products">{{ t('home.orbit.productNav') }}</a>
      <component :is="docUrl ? 'a' : RouterLink" v-bind="docsLink" class="nav-docs">
        {{ t('home.orbit.docs') }}
      </component>
      <template #action>
        <RouterLink class="login" :to="isAuthenticated ? '/keys' : '/login'">
          <Icon :name="isAuthenticated ? 'key' : 'login'" size="sm" aria-hidden="true" />
          {{ t(isAuthenticated ? 'home.orbit.myKeys' : 'home.login') }}
        </RouterLink>
      </template>
    </PublicHeader>

    <main id="landing-main" tabindex="-1">
      <section id="landing-top" class="hero" aria-labelledby="hero-title">
        <div class="hero-inner">
          <div class="hero-content">
            <p class="eyebrow">{{ t('home.orbit.gatewayLabel') }}</p>
            <h1 id="hero-title">{{ t('home.orbit.heroFirst') }}<span>{{ t('home.orbit.heroSecond') }}</span></h1>
            <p class="hero-lead">{{ t('home.orbit.heroDescription') }}</p>
          </div>
          <HomeOrbit :show-model-plaza-entry="showModelPlazaEntry" />
          <div class="hero-actions">
            <RouterLink class="button primary" to="/keys">
              {{ t('home.orbit.getKey') }} <Icon name="arrowRight" aria-hidden="true" />
            </RouterLink>
            <RouterLink v-if="showModelPlazaEntry" class="button secondary" to="/model-plaza">
              {{ t('home.orbit.viewModels') }}
            </RouterLink>
          </div>
        </div>
      </section>

      <div id="products" ref="showcase">
        <nav class="product-nav" :aria-label="t('home.orbit.products')">
          <div class="shell product-links">
            <a v-for="product in products" :key="product.id" :href="'#' + product.id" :data-product="product.id">
              <HomeProductMark :product="product.id" />
              <span>{{ t(product.title) }}</span>
              <Icon class="jump" name="arrowDown" size="sm" aria-hidden="true" />
            </a>
          </div>
        </nav>

        <section
          v-for="product in products"
          :id="product.id"
          :key="product.id"
          class="product"
          :data-product="product.id"
          :aria-labelledby="product.id + '-title'"
          tabindex="-1"
        >
          <div class="shell product-inner">
            <div class="product-copy">
              <p class="product-type">{{ t(product.category) }}</p>
              <h2 :id="product.id + '-title'">{{ t(product.title) }}</h2>
              <p class="product-description">{{ t(product.description) }}</p>
              <ul v-if="product.id === 'coding'" class="clients" :aria-label="t('home.orbit.examples')">
                <li v-for="(client, index) in clients" :key="client.name">
                  <button
                    type="button" :aria-pressed="selectedClient === index"
                    aria-controls="client-example" @click="selectedClient = index"
                  >
                    <img :src="client.logo" alt="" width="20" height="20" loading="lazy" fetchpriority="low">
                    {{ t(client.name) }}
                  </button>
                </li>
              </ul>
              <ul v-else class="product-features">
                <li v-for="feature in product.features" :key="feature">
                  <Icon name="check" size="sm" :stroke-width="2" aria-hidden="true" />
                  {{ t(feature) }}
                </li>
              </ul>
              <component
                :is="product.external ? 'a' : RouterLink"
                v-bind="product.external ? { href: product.path } : { to: product.path }"
                class="button primary product-action"
              >
                {{ t(product.action) }}
                <Icon :name="product.external ? 'externalLink' : 'arrowRight'" size="sm" aria-hidden="true" />
              </component>
            </div>
            <div class="product-visual">
              <HomeProductArt :src="product.art" :product="product.id">
                <Icon :name="product.icon" size="xl" />
              </HomeProductArt>
              <div v-if="product.id === 'coding'" id="client-example" aria-live="polite" aria-atomic="true">
                <div class="example-heading">
                  <span>{{ t('home.orbit.examples') }}</span>
                  <strong>{{ t(clients[selectedClient].name) }}</strong>
                  <i :key="selectedClient" aria-hidden="true"></i>
                  <strong>{{ siteName }}</strong>
                </div>
                <p>{{ t(clients[selectedClient].example) }}</p>
              </div>
            </div>
          </div>
        </section>
      </div>

      <section id="quickstart" class="shell quickstart">
        <details>
          <summary>
            <Icon name="terminal" aria-hidden="true" />
            <span>{{ t('home.orbit.quickTitle') }}</span>
            <code dir="ltr">GET /v1/models</code>
            <Icon name="chevronRight" class="expand-icon" aria-hidden="true" />
          </summary>
          <p>{{ t('home.orbit.quickDescription') }}</p>
          <div class="code-panel">
            <div class="code-header">
              <code>cURL</code>
              <button type="button" aria-live="polite" @click="copyToClipboard(quickstartExample)">
                <Icon :name="copied ? 'check' : 'copy'" size="sm" aria-hidden="true" />
                {{ t(copied ? 'home.landing.copied' : 'home.landing.copy') }}
              </button>
            </div>
            <pre><code>{{ quickstartExample }}</code></pre>
          </div>
        </details>
      </section>
    </main>
    <footer>&copy; {{ currentYear }} {{ siteName }}</footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import PublicHeader from '@/components/layout/PublicHeader.vue'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import { limitedConnection } from '@/utils/network'
import codexLogo from '@/assets/landing/logos/codex.webp'
import claudeLogo from '@/assets/landing/logos/claude.svg'
import scienceLogo from '@/assets/landing/logos/science.webp'
import studioArt from '@/assets/landing/product-studio.webp'
import pptArt from '@/assets/landing/product-ppt.webp'
import scienceArt from '@/assets/landing/product-research.webp'
import codingArt from '@/assets/landing/product-coding.webp'
import HomeOrbit from './HomeOrbit.vue'
import HomeProductArt from './HomeProductArt.vue'
import HomeProductMark from './HomeProductMark.vue'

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

// Only visible sections animate. Keep image loading independent so the static
// artwork and all links still work with reduced motion or no observer.
const showcase = ref<HTMLElement>()
const connection = (navigator as Navigator & { connection?: EventTarget }).connection
let motionObserver: IntersectionObserver | undefined
function syncMotion() {
  showcase.value?.toggleAttribute('data-motion', !document.hidden && !limitedConnection(true))
}
onMounted(() => {
  if (!showcase.value || typeof IntersectionObserver === 'undefined') return
  motionObserver = new IntersectionObserver(entries => {
    for (const entry of entries) entry.target.toggleAttribute('data-visible', entry.isIntersecting)
  })
  for (const section of showcase.value.children) motionObserver.observe(section)
  document.addEventListener('visibilitychange', syncMotion)
  window.addEventListener('online', syncMotion)
  window.addEventListener('offline', syncMotion)
  connection?.addEventListener?.('change', syncMotion)
  syncMotion()
})
onBeforeUnmount(() => {
  motionObserver?.disconnect()
  document.removeEventListener('visibilitychange', syncMotion)
  window.removeEventListener('online', syncMotion)
  window.removeEventListener('offline', syncMotion)
  connection?.removeEventListener?.('change', syncMotion)
})

const selectedClient = ref(0)
const clients = [
  { name: 'home.orbit.codex', logo: codexLogo, example: 'home.orbit.codexExample' },
  { name: 'home.orbit.claudeCode', logo: claudeLogo, example: 'home.orbit.claudeExample' },
  { name: 'home.orbit.science', logo: scienceLogo, example: 'home.orbit.scienceExample' },
] as const

const products = [
  {
    id: 'coding', icon: 'terminal', art: codingArt,
    title: 'home.orbit.coding', category: 'home.orbit.codingCategory', description: 'home.orbit.codingSummary',
    action: 'home.orbit.enterCoding', path: '/keys', external: false,
  },
  {
    id: 'creative-studio', icon: 'sparkles', art: studioArt,
    title: 'home.orbit.creativeStudio', category: 'home.orbit.creativeCategory', description: 'home.orbit.creativeSummary',
    features: ['home.orbit.createImages', 'home.orbit.createVideo', 'home.orbit.createAudio'],
    action: 'home.orbit.enterStudio', path: '/creative-studio?application=canvas', external: false,
  },
  {
    id: 'studio', icon: 'chartBar', art: pptArt,
    title: 'home.orbit.studio', category: 'home.orbit.pptCategory', description: 'home.orbit.pptSummary',
    features: ['home.orbit.pptOutline', 'home.orbit.pptLayout', 'home.orbit.pptExport'],
    action: 'home.orbit.enterPpt', path: '/presentations', external: false,
  },
  {
    id: 'science', icon: 'beaker', art: scienceArt,
    title: 'home.orbit.science', category: 'home.orbit.scienceCategory', description: 'home.orbit.scienceSummary',
    features: ['home.orbit.readPapers', 'home.orbit.analyzeData', 'home.orbit.makeFigures'],
    action: 'home.orbit.visitScience', path: 'https://zerowallscience.org/', external: true,
  },
] as const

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
</script>

<style scoped src="./home-landing.css"></style>
