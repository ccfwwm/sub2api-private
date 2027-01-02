<template>
  <section class="dashboard-hero" aria-labelledby="dashboard-hero-title">
    <div class="hero-content">
      <div class="dashboard-hero__body">
        <h2 id="dashboard-hero-title">{{ title }}</h2>
        <div class="dashboard-hero__actions"><slot /></div>
      </div>
      <nav v-if="products" class="launchers" :aria-label="t('home.tools.open')">
        <RouterLink v-for="entry in productEntries" :key="entry.id" :to="entry.path" :data-tool="entry.id">
          <HomeProductMark :product="entry.id" />
          <span>
            <strong>{{ t(entry.title) }}</strong>
            <small>{{ t(subtitles[entry.id]) }}</small>
          </span>
          <Icon name="arrowRight" size="sm" aria-hidden="true" />
        </RouterLink>
      </nav>
      <HomeOrbit compact dashboard />
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import HomeOrbit from '@/views/HomeOrbit.vue'
import HomeProductMark from '@/views/HomeProductMark.vue'
import { productEntries } from '@/utils/productEntries'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ title: string; products?: boolean }>()
const { t } = useI18n()
const subtitles = {
  'creative-studio': 'dashboard.creativeTools',
  studio: 'dashboard.presentationTools',
  science: 'dashboard.researchTools'
}
</script>

<style scoped>
.dashboard-hero {
  container-type: inline-size;
  background:
    radial-gradient(ellipse at 91% 94%, #80cfff7a, transparent 47%),
    linear-gradient(112deg, #fafcff, #eaf1ff 48%, #ccddff);
}
.dark .dashboard-hero {
  background: radial-gradient(ellipse at 80% 90%, #1a438a, transparent 56%), linear-gradient(115deg,#10203c,#101839);
}
.hero-content {
  display: grid;
  grid-template-columns: minmax(0,1fr) 28%;
  gap: 22px;
  padding: clamp(22px, 2.2cqw, 42px);
  position: relative;
  align-items: center;
}
.hero-content::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: radial-gradient(#5480bf42 .8px,transparent 1px) 0 0/16px 16px;
  mask-image: linear-gradient(105deg, transparent 11%, #000 90%);
}
.dark .hero-content::before { background-image: radial-gradient(#bce5ff57 .8px,transparent 1px); }
.dashboard-hero__body { padding: 0; min-width: 0; }
.dashboard-hero h2 { max-width: none; font-size: clamp(1.4rem,2.3cqw,2.15rem); letter-spacing: -.025em; }
.hero-content .hero-map {
  grid-area: 1 / 2;
  width: min(138%, 550px);
  --diameter: min(39%, 196px);
  --muted: #5482d7;
  --accent: #2178f2;
  transform: rotate(-12deg);
}
.dark .hero-content .hero-map { --muted: #a1cbf5; --accent: #96d8ff; }
.hero-content :deep(.map-stage) { height: auto; aspect-ratio: 3.1; }
.hero-content :deep(.earth) { transform: translate(-50%, -50%) rotate(12deg); }
.hero-content :deep(.earth-loader) { display: none; }
.launchers {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: 1fr 1fr 1.17fr;
  gap: clamp(9px,1cqw,18px);
  grid-area: 2 / 1 / 3 / -1;
}
.launchers a {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: clamp(13px,1.2cqw,22px);
  border-radius: 16px;
  border: 1px solid #ffffffd9;
  background: #ffffffcf;
  box-shadow: 0 4px 18px #2454870a, 0 1px 2px #23478614;
  line-height: 1.4;
  transition: transform .2s, box-shadow .2s;
}
.dark .launchers a { border-color: #89afff36; background: #152749f0; }
[data-tool="creative-studio"] { --accent: #8342d7; }
[data-tool="studio"] { --accent: #ca5214; }
[data-tool="science"] { --accent: #008477; }
.dark [data-tool="creative-studio"] { --accent: #ccadff; }
.dark [data-tool="studio"] { --accent: #ffbd88; }
.dark [data-tool="science"] { --accent: #64e2d1; }
.launchers .product-mark {
  width: clamp(38px, 3.2cqw, 52px);
  padding: 7px;
  background: color-mix(in srgb, var(--accent) 11%, transparent);
  border-radius: 13px;
}
.launchers strong { font-size: clamp(.875rem,1cqw,1rem); overflow-wrap: anywhere; }
.launchers small { display: block; margin-top: 3px; font-size: 12px; color: #52678a; }
.dark .launchers small { color: #b6c8e8; }
.launchers a > svg:last-child { margin-left: auto; opacity: .62; flex-shrink: 0; }
.launchers a:is(:focus-visible,:hover) {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
  --play: running;
}
@media (prefers-reduced-motion: no-preference) {
  .launchers a:hover { transform: translateY(-2px); box-shadow: 0 6px 20px #1646b017; }
}
@container (min-width: 1250px) {
  .hero-content:has(.launchers) { grid-template-columns: minmax(425px, 29%) minmax(0,1fr) 20%; gap: 2cqw; }
  .launchers { grid-area: 1 / 2; }
  .hero-content:has(.launchers) .hero-map { grid-area: 1 / 3; }
  .launchers a { gap: 8px; }
  .launchers .product-mark { flex-shrink: 0; }
  .launchers a > svg:last-child { display: none; }
}
@container (min-width: 1250px) and (max-width: 1550px) {
  .launchers a { flex-direction: column; justify-content: center; text-align: center; padding: 12px 8px; }
}
@container (max-width: 820px) {
  .launchers a { gap: 8px; padding: 12px; }
  .launchers a > svg:last-child { display: none; }
}
@container (max-width: 640px) {
  .hero-content { padding: 17px 14px; gap: 15px; grid-template-columns: 1fr; }
  .dashboard-hero h2 { font-size: 1.18rem; padding-right: 76px; min-height: 35px; display: flex; align-items: center; }
  .hero-content .hero-map { width: 154px; position: absolute; right: -28px; top: 9px; grid-area: auto; }
  .dashboard-hero__actions { margin-top: 18px; gap: 6px; }
  .dashboard-hero__actions :deep(a) { flex: 1 0 auto; justify-content: center; padding: 7px; gap: 3px; font-size: 12px; }
  .launchers { gap: 6px; grid-template-columns: 1fr 1fr 1.16fr; }
  .launchers a { flex-direction: column; text-align: center; gap: 5px; padding: 10px 3px; border-radius: 12px; }
  .launchers strong { font-size: 12px; }
  .launchers small { display: none; }
  .launchers .product-mark { width: 32px; padding: 4px; border-radius: 10px; }
}
@container (max-width: 379px) {
  .dashboard-hero__actions :deep(a) { flex-basis: 45%; }
  .launchers { grid-template-columns: 1fr; }
  .launchers a { flex-direction: row; padding: 7px 10px; gap: 10px; }
  .launchers a > svg:last-child { display: block; }
}
</style>
