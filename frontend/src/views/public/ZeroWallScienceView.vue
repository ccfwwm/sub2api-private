<template>
  <component :is="signedIn ? AppLayout : 'main'" v-bind="signedIn ? { flush: true } : { class: 'visitor' }">
    <section class="science" :aria-label="t('home.orbit.science')">
      <div class="science-bar">
        <RouterLink v-if="!signedIn" to="/home" class="home" :aria-label="t('home.tools.home')" :title="t('home.tools.home')">
          <Icon name="home" size="sm" />
          <span>{{ t('home.tools.home') }}</span>
        </RouterLink>
        <div v-if="canEmbed" class="switch">
          <button type="button" :aria-pressed="showWebsite" @click="showWebsite = true">{{ t('home.tools.scienceSite') }}</button>
          <button type="button" :aria-pressed="!showWebsite" @click="showWebsite = false">{{ t('home.tools.overview') }}</button>
        </div>
        <a class="external" :href="site" target="_blank" rel="noopener noreferrer" :aria-label="t('home.tools.newTab')" :title="t('home.tools.newTab')">
          <Icon name="externalLink" size="sm" />
          <span>{{ t('home.tools.newTab') }}</span>
        </a>
        <a class="download" :href="site + '#download'" target="_blank" rel="noopener noreferrer">
          <Icon name="download" size="sm" />
          {{ t('home.tools.download') }}
        </a>
      </div>
      <template v-if="showWebsite">
        <div v-if="delayed" role="status" class="notice">
          <span>{{ t('home.tools.delayed') }}</span>
          <button type="button" @click="revision++">{{ t('home.tools.retry') }}</button>
        </div>
        <div class="frame-wrap">
          <div v-if="loading && !delayed" class="loader" role="status">{{ t('home.tools.loading') }}</div>
          <iframe
            ref="frame" :key="site + revision" :src="site" :title="t('home.orbit.science')"
            referrerpolicy="origin" allow="clipboard-write; fullscreen"
            sandbox="allow-scripts allow-same-origin allow-forms allow-downloads allow-popups allow-popups-to-escape-sandbox"
            @load="loading = false" @error="delayed = true"
          />
        </div>
      </template>
      <div v-else class="overview">
        <div class="overview-inner">
          <div class="copy">
            <p class="category">{{ t('home.orbit.scienceCategory') }}</p>
            <h2>{{ t('home.orbit.science') }}</h2>
            <p>{{ t('home.orbit.scienceSummary') }}</p>
            <ul>
              <li v-for="label in features" :key="label"><Icon name="check" size="sm" />{{ t(label) }}</li>
            </ul>
            <a class="visit" :href="site" target="_blank" rel="noopener noreferrer">
              {{ t('home.orbit.visitScience') }} <Icon name="externalLink" size="sm" />
            </a>
            <p v-if="!canEmbed" class="unavailable">{{ t('home.tools.unavailable') }}</p>
          </div>
          <img src="@/assets/landing/product-research.webp" width="1200" height="800" alt="" decoding="async" />
        </div>
      </div>
    </section>
  </component>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { canEmbedScience, scienceOrigin } from '@/utils/productEntries'
import Icon from '@/components/icons/Icon.vue'

const AppLayout = defineAsyncComponent(() => import('@/components/layout/AppLayout.vue'))
const { t, locale } = useI18n()
const auth = useAuthStore()
const signedIn = computed(() => auth.isAuthenticated)
const features = ['home.orbit.readPapers', 'home.orbit.analyzeData', 'home.orbit.makeFigures']
const site = computed(() => scienceOrigin + (locale.value === 'en' ? '/en/' : '/'))
const canEmbed = canEmbedScience(window.location.origin)
const showWebsite = ref(canEmbed)
const frame = ref<HTMLIFrameElement>()
const revision = ref(0)
const loading = ref(true)
const delayed = ref(false)
let timeout: ReturnType<typeof setTimeout> | undefined

// Browsers may report iframe load even when framing is blocked. A missing
// acknowledgement should offer help without replacing a working older site.
watch(frame, (element, _, onCleanup) => {
  if (!element) return
  loading.value = true
  delayed.value = false
  timeout = setTimeout(() => { delayed.value = true }, 10000)
  onCleanup(() => clearTimeout(timeout))
})

function onMessage(event: MessageEvent) {
  if (!frame.value?.contentWindow || event.source !== frame.value.contentWindow ||
      event.origin !== scienceOrigin || event.data?.type !== 'zerowallscience:ready') return
  clearTimeout(timeout)
  loading.value = false
  delayed.value = false
}

onMounted(() => window.addEventListener('message', onMessage))
onBeforeUnmount(() => window.removeEventListener('message', onMessage))
</script>

<style scoped>
.visitor { display: flex; flex-direction: column; height: 100dvh; }
.science {
  --paper: #fff;
  --ink: #18314e;
  --muted: #4b637c;
  --accent: #006d63;
  --wash: #edf5f9;
  --line: #d9e4ec;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  color: var(--ink);
  background: var(--paper);
}
.dark .science {
  --paper: #111e34;
  --ink: #f1f7ff;
  --muted: #bfd0e5;
  --accent: #62ebd8;
  --wash: #1e3046;
  --line: #35475e;
}
.science-bar, .notice {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 8px clamp(10px, 2vw, 24px);
  font-size: 13px;
  border-bottom: 1px solid var(--line);
}
a, button, li { display: inline-flex; gap: 6px; align-items: center; font-weight: 600; }
a, button { min-height: 36px; padding: 6px 12px; border-radius: 9px; }
a:hover, button:hover { background: var(--wash); color: var(--accent); }
:is(a, button):focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.switch { display: inline-flex; padding: 3px; border-radius: 11px; background: var(--wash); }
.switch button { min-height: 32px; color: var(--muted); }
.switch button[aria-pressed="true"] { color: var(--accent); background: var(--paper); box-shadow: 0 1px 3px #16315220; }
.external { margin-left: auto; }
.download, .visit { background: #04786e; color: white; }
.download:hover, .visit:hover { background: #056157; color: white; }
.notice { justify-content: center; background: var(--wash); color: var(--muted); }
.notice button { color: var(--accent); text-decoration: underline; }
.frame-wrap { flex: 1; min-height: 0; position: relative; }
iframe { width: 100%; height: 100%; position: absolute; inset: 0; border: 0; }
.loader { pointer-events: none; color: var(--muted); text-align: center; padding: 12px; font-size: 14px; }
.overview {
  flex: 1;
  overflow: auto;
  display: grid;
  padding: clamp(20px, 6vw, 80px);
  background: radial-gradient(ellipse at 80% 45%, #22baa522, transparent 60%), var(--paper);
}
.overview-inner {
  margin: auto;
  display: grid;
  align-items: center;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  width: min(1080px, 100%);
  gap: clamp(24px, 4vw, 60px);
}
.copy { line-height: 1.8; color: var(--muted); }
h2 { color: var(--ink); font-size: clamp(30px, 4vw, 54px); margin: 12px 0 20px; line-height: 1.1; letter-spacing: -.045em; font-weight: 750; }
.category, li { color: var(--accent); font-weight: 600; font-size: 14px; }
ul { display: flex; flex-wrap: wrap; gap: 12px; margin: 20px 0 28px; }
.visit { padding: 10px 18px; gap: 10px; font-size: 15px; }
.unavailable { font-size: 13px; margin-top: 12px; }
.overview img { border-radius: 24px; width: 100%; height: auto; box-shadow: 0 20px 50px #082d4821; }
@media (max-width: 900px) {
  .overview-inner { grid-template-columns: minmax(0, 1fr); max-width: 560px; }
}
@media (max-width: 580px) {
  .external span, .home span { display: none; }
  .science-bar { font-size: 12px; gap: 4px; padding: 6px; }
  .science-bar :is(button, a) { padding-inline: 7px; min-height: 36px; }
  .external, .home { justify-content: center; min-width: 32px; }
}
</style>
