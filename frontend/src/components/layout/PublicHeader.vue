<template>
  <header class="public-header">
    <RouterLink class="public-brand" to="/">
      <span class="brand-icon" aria-hidden="true">
        <span v-if="loadedLogo !== logo || !logo" class="orbit-seed"></span>
        <img v-if="logo" :key="logo" :src="logo" alt="" width="34" height="34" decoding="async"
          fetchpriority="low" :class="{ loaded: loadedLogo === logo }" @load="loadedLogo = logo" />
      </span>
      <span>{{ name }}</span>
    </RouterLink>
    <nav v-if="$slots.default" :aria-label="t('home.landing.navigation')"><slot /></nav>
    <div class="tools">
      <ThemeToggle />
      <LocaleSwitcher :show-flags="false" />
    </div>
    <slot name="action" />
  </header>
</template>

<script setup lang="ts">
import './public-entry.css'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeToggle from '@/components/common/ThemeToggle.vue'

defineProps<{ name: string; logo: string }>()
const { t } = useI18n()
const loadedLogo = ref('')
</script>

<style scoped>
.public-header {
  position: relative;
  z-index: 5;
  width: min(1120px, 90%);
  min-height: var(--header-height);
  color: var(--ink);
  margin-inline: auto;
  gap: 20px;
  font-size: 15px;
}
.public-header, .tools, .public-brand { display: flex; align-items: center; }
.public-brand { margin-right: auto; min-width: 0; gap: 10px; font-weight: 720; font-size: 19px; }
.brand-icon { width: 34px; height: 34px; flex: none; position: relative; }
.brand-icon .orbit-seed { box-shadow: 0 0 8px #83d4ff55; }
.brand-icon img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: contain; border-radius: 9px; opacity: 0; }
.brand-icon img.loaded { opacity: 1; }
.public-brand span { overflow-wrap: anywhere; }
.tools { gap: 2px; }
.tools :deep(button) { min-height: 40px; }
.public-header .tools :deep(button:is(.theme-toggle, [aria-expanded])) { color: var(--ink); }
.public-header .tools :deep(button:is(.theme-toggle, [aria-expanded]):hover) { color: var(--brand); background: var(--wash); }
.tools :deep(button:focus-visible) { outline-color: currentColor; }
.public-header :deep(a:focus-visible) { outline: 2px solid currentColor; outline-offset: 3px; }
@media (max-width: 640px) {
  .public-header { width: calc(100% - 32px); gap: 9px; font-size: 14px; }
  .public-brand { font-size: 16px; gap: 6px; }
  .brand-icon { width: 28px; height: 28px; }
  .tools { gap: 0; }
  .tools :deep([aria-expanded] > svg) { display: none; }
}
@media (max-width: 370px) {
  .public-header { width: calc(100% - 24px); gap: 6px; font-size: 13px; }
  .public-brand { font-size: 14px; gap: 4px; }
  .brand-icon { width: 22px; height: 22px; }
}
</style>
