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

      <section id="products" class="shell products" aria-labelledby="products-title">
        <h2 id="products-title">{{ t('home.orbit.products') }}</h2>
        <div class="product-grid">
          <component
            :is="product.external ? 'a' : RouterLink"
            v-for="product in products"
            :id="product.id"
            :key="product.id"
            v-bind="product.external ? { href: product.path } : { to: product.path }"
            class="product"
          >
            <span class="product-icon"><Icon :name="product.icon" size="lg" aria-hidden="true" /></span>
            <h3>{{ t(product.title) }}</h3>
            <Icon :name="product.external ? 'externalLink' : 'arrowRight'" class="product-arrow" aria-hidden="true" />
            <p>{{ t(product.description) }}</p>
          </component>
        </div>
      </section>

      <section id="quickstart" class="shell quickstart">
        <details>
          <summary>
            <Icon name="chevronRight" aria-hidden="true" />
            {{ t('home.orbit.quickTitle') }}
          </summary>
          <p>{{ t('home.orbit.quickDescription') }}</p>
          <div class="code-panel">
            <div class="code-header">
              <code>GET /v1/models</code>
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
const products = [
  { id: 'studio', title: 'home.orbit.studio', description: 'home.orbit.pptSummary', path: '/presentations', icon: 'document', external: false },
  { id: 'science', title: 'home.orbit.science', description: 'home.orbit.scienceSummary', path: 'https://zerowallscience.org/', icon: 'beaker', external: true },
  { id: 'media', title: 'home.orbit.media', description: 'home.orbit.mediaSummary', path: '/media-capabilities', icon: 'video', external: false },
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
