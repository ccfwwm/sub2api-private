<template>
  <nav class="product-shortcuts" :aria-label="t('home.tools.open')">
    <RouterLink v-for="entry in productEntries" :key="entry.id" :to="entry.path" :data-tool="entry.id">
      <HomeProductMark :product="entry.id" />
      <span>{{ t(entry.title) }}</span>
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { productEntries } from '@/utils/productEntries'
import HomeProductMark from './HomeProductMark.vue'

const { t } = useI18n()
</script>

<style scoped>
.product-shortcuts {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: stretch;
  justify-content: center;
  width: fit-content;
  max-width: calc(100% - 24px);
  margin: 16px auto 0;
  padding: 3px;
  border: 1px solid #98b7db73;
  border-radius: 16px;
  background: #ffffffbe;
  box-shadow: 0 4px 18px #24558d0d;
  color: #1b3559;
  text-shadow: none;
}
.dark .product-shortcuts {
  border-color: #c6ddff38;
  background: #0d1e38c9;
  color: #e6f0ff;
}
a {
  display: flex;
  position: relative;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 12px;
  min-height: 40px;
  padding: 6px clamp(12px, 1.75vw, 24px);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.2;
}
a + a::before {
  position: absolute;
  content: '';
  width: 1px;
  height: 45%;
  left: 0;
  background: currentColor;
  opacity: .15;
}
[data-tool="creative-studio"] { --accent: #8345d6; }
[data-tool="studio"] { --accent: #c25b10; }
[data-tool="science"] { --accent: #027c71; }
.dark [data-tool="creative-studio"] { --accent: #c8a4ff; }
.dark [data-tool="studio"] { --accent: #ffc27f; }
.dark [data-tool="science"] { --accent: #64e2d1; }
a .product-mark { width: 22px; }
a:is(:hover, :focus-visible) {
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}
a:focus-visible { outline: 2px solid var(--accent); }
@media (max-width: 580px) {
  .product-shortcuts { width: min(96%, 400px); max-width: none; margin-top: 12px; }
  a { flex: 1; flex-direction: column; padding: 5px 2px; gap: 3px; font-size: 12px; text-wrap: balance; }
  a .product-mark { width: 20px; }
  a:last-child { flex: 1.2; }
}
@media (max-width: 370px) {
  a { font-size: 11.5px; }
  a:first-child { flex: 1.15; }
  a:last-child { flex: 1.27; }
}
</style>
