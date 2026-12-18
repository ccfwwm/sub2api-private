<template>
  <aside class="auth-nebula" :aria-label="siteName">
    <div class="auth-nebula-space" aria-hidden="true"></div>
    <div class="auth-nebula-orbit">
      <img class="auth-nebula-logo" :src="siteLogo" alt="" width="56" height="56" />
      <HomeOrbit :show-model-plaza-entry="false" />
    </div>
    <div class="auth-nebula-copy">
      <p class="auth-nebula-label">{{ t('home.landing.gatewayLabel') }}</p>
      <p class="auth-nebula-headline">{{ t('auth.portal.headline') }}</p>
      <p class="auth-nebula-caption">{{ subtitle || t('auth.portal.caption') }}</p>
    </div>

  </aside>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import HomeOrbit from '@/views/HomeOrbit.vue'

defineProps<{ siteName: string; siteLogo: string; subtitle?: string }>()

const { t } = useI18n()
</script>

<style scoped>
.auth-nebula {
  position: relative;
  isolation: isolate;
  display: flex;
  min-height: 560px;
  align-items: end;
  overflow: hidden;
  padding: clamp(29px, 4.8vw, 68px);
  border: 1px solid #294568;
  border-radius: 24px;
  color: #f1f7ff;
  background: radial-gradient(ellipse at 48% 32%, #143859, transparent 70%), #071428;
}

.auth-nebula-space,
.auth-nebula-space::after {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.auth-nebula-space { z-index: -1; background: radial-gradient(circle at 48% 36%, #1c5f8b70, transparent 42%), radial-gradient(circle at 85% 16%, #4f8fff20, transparent 32%), #071428; }

.auth-nebula-space::after {
  background: linear-gradient(0deg, #071428 1%, #071428ef 16%, transparent 47%);
  content: '';
}

.auth-nebula-orbit { position: absolute; inset: 20px 0 220px; display: grid; place-items: center; }
.auth-nebula-orbit :deep(.hero-map) { width: 100%; margin: 0; }
.auth-nebula-orbit :deep(.map-stage) { height: 100%; min-height: 360px; }
.auth-nebula-orbit :deep(.earth) { width: min(55%, 300px); }
.auth-nebula-orbit :deep(.satellite-name) { font-size: clamp(12px, 1.1vw, 17px); }
.auth-nebula-orbit :deep(.satellite-details) { display: none; }
.auth-nebula-logo { position: absolute; z-index: 6; top: 12px; left: 50%; width: 56px; height: 56px; transform: translateX(-50%); border: 1px solid #9fdcff99; border-radius: 16px; background: #f7fcff; box-shadow: 0 0 32px #62dfff80; object-fit: contain; }

.auth-nebula-copy { position: relative; max-width: 460px; }
.auth-nebula-label { color: #9fecf7; font-size: 13px; font-weight: 750; letter-spacing: .13em; text-transform: uppercase; }
.auth-nebula-headline { margin: 8px 0 12px; font-size: clamp(30px, 4.1vw, 60px); font-weight: 800; line-height: 1.13; letter-spacing: -.04em; text-wrap: balance; }
.auth-nebula-caption { max-width: 350px; color: #b9cbe1; font-size: 14px; line-height: 1.7; overflow-wrap: anywhere; }

@media (max-width: 800px) {
  .auth-nebula { min-height: 350px; padding: 22px 22px 24px; border-radius: 16px; }
  .auth-nebula-orbit { inset: 10px 0 120px; }
  .auth-nebula-orbit :deep(.map-stage) { min-height: 220px; }
  .auth-nebula-orbit :deep(.earth) { width: min(48%, 220px); }
  .auth-nebula-logo { width: 42px; height: 42px; border-radius: 12px; }
  .auth-nebula-space::after { background: linear-gradient(90deg, #071428 3%, #071428a8 41%, transparent 81%); }
  .auth-nebula-copy { max-width: min(240px, 83%); }
  .auth-nebula-headline { margin-bottom: 0; font-size: clamp(23px, 5.3vw, 31px); }
  .auth-nebula-caption { display: none; }
}

@media (prefers-reduced-motion: reduce) {
  .auth-nebula :deep(*) { animation: none !important; }
}
</style>
