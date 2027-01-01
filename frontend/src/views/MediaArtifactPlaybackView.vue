<template>
  <main class="flex min-h-screen items-center justify-center bg-gray-50 p-6 dark:bg-dark-950">
    <section class="card w-full max-w-lg space-y-4 p-6 text-center">
      <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
        <Icon name="externalLink" size="md" />
      </div>
      <h1 class="text-lg font-semibold text-gray-900 dark:text-white">{{ tr('正在打开媒体', 'Opening media') }}</h1>
      <p v-if="loading" class="text-sm text-gray-500 dark:text-dark-300">{{ tr('正在按当前登录权限获取最新播放地址…', 'Requesting a fresh playback URL for your session…') }}</p>
      <p v-else role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <button v-if="!loading" type="button" class="btn btn-secondary" @click="router.back()">{{ tr('返回', 'Go back') }}</button>
    </section>
  </main>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { mediaAPI } from '@/api/media'
import { buildApiUrl } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const loading = ref(true)
const error = ref('')

watch([() => route.params.taskId, () => route.params.artifactKey], async (_, __, onCleanup) => {
  let active = true
  onCleanup(() => { active = false })
  loading.value = true
  error.value = ''
  const taskId = String(route.params.taskId || '')
  const artifactKey = String(route.params.artifactKey || '')
  if (!taskId || !artifactKey) {
    error.value = tr('媒体地址不完整', 'The media address is incomplete')
    loading.value = false
    return
  }
  try {
    const access = await mediaAPI.artifactAccess(taskId, artifactKey, authStore.isAdmin)
    if (!active) return
    const target = /^https?:\/\//i.test(access.url) ? access.url : buildApiUrl(access.url)
    window.location.replace(target)
  } catch (e) {
    if (!active) return
    error.value = (e as Error).message || tr('媒体暂时不可用，请返回后刷新任务列表', 'The media is unavailable. Return and refresh the task list.')
    loading.value = false
  }
}, { immediate: true })
</script>
