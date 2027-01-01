<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" @retry="reload" embedded />
  </AppLayout>

  <!-- 独立形态:自带导航条(logo/站名 + 登录/回后台) -->
  <div v-else class="min-h-screen bg-gray-50 dark:bg-dark-950">
    <PlazaNavBar />
    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
      <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" @retry="reload" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import PlazaNavBar from '@/components/modelPlaza/PlazaNavBar.vue'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

// embedded=1 但未登录(如转发的链接)自动降级为独立形态。
const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)

const data = shallowRef<ModelPlazaResponse | null>(null)
const loading = ref(true)
const loadFailed = ref(false)

const { locale } = useI18n()
let current: AbortController | undefined

async function reload() {
  current?.abort()
  const request = new AbortController()
  current = request
  data.value = null
  loading.value = true
  loadFailed.value = false
  try {
    const result = await getModelPlaza({ signal: request.signal })
    if (!request.signal.aborted) data.value = result
  } catch {
    if (!request.signal.aborted) loadFailed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

// Prices and group visibility are personal. Never reuse a response across
// accounts, privilege changes, or languages, even if the old request wins.
watch([
  locale,
  () => authStore.user?.id,
  () => authStore.user?.role,
  () => JSON.stringify(authStore.user?.allowed_groups),
  () => JSON.stringify(authStore.user?.group_grant_expiries),
  () => JSON.stringify(authStore.user?.business_roles)
], reload, { immediate: true })
onMounted(() => { void appStore.fetchPublicSettings() })
onBeforeUnmount(() => current?.abort())
</script>
