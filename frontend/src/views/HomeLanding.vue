<template>
  <div class="public-entry landing" data-testid="default-home">
    <a class="skip" href="#landing-main">{{ t('home.orbit.skip') }}</a>
    <PublicHeader :name="siteName" :logo="siteLogo">
      <component :is="docUrl ? 'a' : RouterLink" v-bind="docsLink" class="nav-docs">
        {{ t('home.orbit.docs') }}
      </component>
      <template #action>
        <RouterLink class="login" :to="isAuthenticated ? dashboardPath : '/login'">
          {{ t(isAuthenticated ? 'home.dashboard' : 'home.login') }}
          <Icon name="arrowRight" size="sm" aria-hidden="true" />
        </RouterLink>
      </template>
    </PublicHeader>

    <main id="landing-main" tabindex="-1">
      <section id="landing-top" class="hero space-sky" aria-labelledby="hero-title">
        <div class="shell hero-inner">
          <div class="hero-content">
            <p class="eyebrow">{{ t('home.orbit.gatewayLabel') }}</p>
            <h1 id="hero-title">{{ t('home.orbit.heroFirst') }}<span>{{ t('home.orbit.heroSecond') }}</span></h1>
            <p class="hero-lead">{{ t('home.orbit.heroDescription') }}</p>
            <div class="hero-actions">
              <RouterLink class="button primary" to="/keys">
                {{ t('home.orbit.getKey') }} <Icon name="arrowRight" aria-hidden="true" />
              </RouterLink>
              <RouterLink v-if="showModelPlazaEntry" class="button secondary" to="/model-plaza">
                {{ t('home.orbit.viewModels') }}
              </RouterLink>
            </div>
          </div>
          <HomeOrbit :show-model-plaza-entry="showModelPlazaEntry" />
        </div>
      </section>

      <div id="products">
        <nav class="product-nav" :aria-label="t('home.orbit.products')">
          <div class="shell product-links">
            <a v-for="product in products" :key="product.id" :href="'#' + product.id">
              <Icon :name="product.icon" aria-hidden="true" />
              <span>{{ t(product.title) }}</span>
            </a>
          </div>
        </nav>

        <section
          v-for="product in products"
          :id="product.id"
          :key="product.id"
          class="product"
          :aria-labelledby="product.id + '-title'"
          tabindex="-1"
        >
          <div class="shell product-inner">
            <div class="product-copy">
              <p class="product-type">{{ t(product.category) }}</p>
              <h2 :id="product.id + '-title'">{{ t(product.title) }}</h2>
              <p class="product-description">{{ t(product.description) }}</p>
              <ul class="product-features">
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
            <HomeProductArt :src="product.art">
              <Icon :name="product.icon" size="xl" />
            </HomeProductArt>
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
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import PublicHeader from '@/components/layout/PublicHeader.vue'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import studioArt from '@/assets/landing/product-studio.webp'
import pptArt from '@/assets/landing/product-ppt.webp'
import scienceArt from '@/assets/landing/product-research.webp'
import codingArt from '@/assets/landing/product-coding.webp'
import HomeOrbit from './HomeOrbit.vue'
import HomeProductArt from './HomeProductArt.vue'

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

const products = [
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
  {
    id: 'coding', icon: 'terminal', art: codingArt,
    title: 'home.orbit.coding', category: 'home.orbit.codingCategory', description: 'home.orbit.codingSummary',
    features: ['home.orbit.claudeCode', 'home.orbit.codex', 'home.orbit.openCode'],
    action: 'home.orbit.enterCoding', path: '/keys', external: false,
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
