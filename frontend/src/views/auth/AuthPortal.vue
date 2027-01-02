<template>
  <AuthLayout portal>
    <h1 :class="showTabs ? 'sr-only' : 'auth-title'">
      {{ t(registering ? 'auth.createAccount' : 'auth.signIn') }}
    </h1>
    <div
      v-if="showTabs"
      class="auth-tabs"
      :class="{ registering }"
      role="tablist"
      :aria-label="t('auth.portal.tabs')"
      @keydown.left.prevent="activate(!registering)"
      @keydown.right.prevent="activate(!registering)"
      @keydown.home.prevent="activate(false)"
      @keydown.end.prevent="activate(true)"
    >
      <RouterLink
        v-for="tab in tabs" :key="tab.name"
        v-slot="{ href, navigate }"
        :to="registrationLink(tab.path, route.query.redirect)"
        custom
      >
        <a
          :id="'auth-tab-' + tab.name"
          :href="href"
          role="tab"
          aria-controls="auth-panel"
          :aria-selected="route.name === tab.name"
          :aria-disabled="form?.busy && route.name !== tab.name ? true : undefined"
          :tabindex="route.name === tab.name ? 0 : -1"
          @click="form?.busy || route.name === tab.name ? $event.preventDefault() : navigate($event)"
          @keydown.space.prevent="activate(tab.name === 'Register')"
        >{{ t(tab.label) }}</a>
      </RouterLink>
    </div>

    <div
      id="auth-panel"
      :role="showTabs ? 'tabpanel' : undefined"
      :aria-labelledby="showTabs ? activeTabId : undefined"
    >
      <RouterView v-slot="{ Component }">
        <component :is="Component" ref="form" v-model:email="email" />
      </RouterView>
    </div>
  </AuthLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { useAppStore } from '@/stores'
import { registrationLink } from '@/utils/authRedirect'
import { usableLoginSettings } from './publicSettings'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const tabs = [
  { name: 'Login', path: '/login', label: 'auth.signIn' },
  { name: 'Register', path: '/register', label: 'auth.signUp' }
] as const
const registering = computed(() => route.name === 'Register')
const activeTabId = computed(() => registering.value ? 'auth-tab-Register' : 'auth-tab-Login')
const showTabs = computed(() => {
  const settings = appStore.cachedPublicSettings
  // A direct visit to a closed registration page still needs a way back.
  return registering.value || (usableLoginSettings(settings) && settings.registration_enabled && !settings.backend_mode_enabled)
})

// Only the email lives across tab switches. Each form owns its password and challenge.
const email = ref('')
const form = ref<{ busy: boolean } | null>(null)

// Browser history can change the selected tab while the old one still has focus.
watch(activeTabId, (id, previous) => {
  if (document.activeElement?.id === previous) document.getElementById(id)?.focus({ preventScroll: true })
}, { flush: 'post' })

function activate(register: boolean) {
  if (form.value?.busy) return
  const target = document.getElementById(register ? 'auth-tab-Register' : 'auth-tab-Login')
  target?.focus({ preventScroll: true })
  target?.click()
}
</script>

<style scoped>
.auth-title, .auth-tabs {
  margin-bottom: 22px;
  min-height: 52px;
  display: grid;
  align-items: center;
  font-weight: 650;
}
.auth-title { font-size: 1.375rem; }
.auth-tabs {
  isolation: isolate;
  position: relative;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  padding: 4px;
  border-radius: 13px;
  background: var(--wash);
  background: color-mix(in srgb, var(--wash) 68%, var(--paper));
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--stroke) 60%, transparent);
}
.auth-tabs::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 4px auto 4px 4px;
  width: calc(50% - 4px);
  border-radius: 10px;
  background: var(--panel);
  box-shadow: 0 2px 6px #0a315019, 0 0 0 1px #0a315008;
  transition: transform 200ms cubic-bezier(.2,.7,.25,1);
}
.dark .auth-tabs::before { background: #29466b; box-shadow: inset 0 0 0 1px #8dc2ff33, 0 2px 5px #040f253d; }
.auth-tabs.registering::before { transform: translateX(100%); }
.auth-tabs a {
  display: grid;
  place-items: center;
  min-height: 44px;
  color: var(--subtle);
  font-size: 1rem;
  border-radius: 10px;
  transition: color 160ms;
}
.auth-tabs a[aria-selected="true"] { color: var(--brand); font-weight: 700; }
.dark .auth-tabs a[aria-selected="true"] { color: var(--ink); }
.auth-tabs a[aria-disabled="true"] { opacity: .65; cursor: wait; }
.auth-tabs a:hover { text-decoration: none; color: var(--brand); }
@media (max-width: 640px) {
  .auth-title, .auth-tabs { margin-bottom: 16px; }
}
@media (max-width: 640px) and (max-height: 660px) {
  .auth-title, .auth-tabs { margin-bottom: 10px; }
}
@media (forced-colors: active) {
  .auth-tabs a[aria-selected="true"] { outline: 2px solid Highlight; }
}
</style>
