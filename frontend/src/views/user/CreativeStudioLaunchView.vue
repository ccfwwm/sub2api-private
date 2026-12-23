<template>
  <AppLayout v-if="embedded" :flush="true">
    <div v-if="error" class="flex flex-wrap items-center justify-between gap-2 border-b p-3">
      <p role="alert">{{ error }}</p>
      <button type="button" class="btn btn-secondary btn-sm" @click="launch">重试</button>
    </div>
    <iframe
      v-if="frameUrl"
      :key="frameRevision"
      ref="frame"
      name="creative-studio-workbench"
      title="词元创意坊"
      :src="frameUrl"
      class="min-h-0 w-full flex-1 border-0"
      sandbox="allow-scripts allow-same-origin allow-forms allow-downloads allow-popups allow-popups-to-escape-sandbox"
      allow="clipboard-read; clipboard-write"
      referrerpolicy="no-referrer"
    />
  </AppLayout>
  <main v-else class="grid min-h-screen place-items-center p-6">
    <div class="space-y-4 text-center">
      <p role="status">{{ error || '正在打开词元创意坊…' }}</p>
      <button v-if="error" type="button" class="btn btn-primary" @click="launch">重试</button>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getAuthToken, getRefreshToken } from '@/api/auth'
import { getCreativeStudioConfig, requestCreativeStudioHandoff } from '@/api/creativeStudio'
import { useAuthStore } from '@/stores/auth'
import AppLayout from '@/components/layout/AppLayout.vue'

const route = useRoute()
const router = useRouter()
const error = ref('')
const embedded = computed(() => route.query.state === undefined)
const frame = ref<HTMLIFrameElement>()
const frameUrl = ref('')
const frameRevision = ref(0)
let frameOrigin = ''
let currentState = ''

async function submitHandoff(state: string, origin: string, target = '') {
  const application = typeof route.query.application === 'string' ? route.query.application : undefined
  const callbackPath = typeof route.query.callback_path === 'string' ? route.query.callback_path : '/api/studio/callback'
  const handoff = await requestCreativeStudioHandoff(state, application, callbackPath)
  const callback = new URL(callbackPath, origin)
  if (handoff.callback_url !== callback.href) throw new Error('Invalid creative studio callback')
  if (target && (!frame.value || currentState !== state)) return
  const form = document.createElement('form')
  form.method = 'POST'
  form.action = callback.href
  if (target) form.target = target
  for (const [name, value] of Object.entries({ code: handoff.code, state })) {
    const input = document.createElement('input')
    input.type = 'hidden'
    input.name = name
    input.value = value
    form.append(input)
  }
  document.body.append(form)
  form.submit()
  form.remove()
}

function login() {
  return router.replace({ path: '/login', query: { redirect: route.fullPath } })
}

async function onFrameMessage(event: MessageEvent) {
  if (event.origin !== frameOrigin || event.source !== frame.value?.contentWindow) return
  const state = event.data?.state
  if (event.data?.type !== 'creative-studio:authorize' || typeof state !== 'string' || !/^[\w-]{43}$/.test(state) || state === currentState) return
  currentState = state
  try {
    await submitHandoff(state, frameOrigin, 'creative-studio-workbench')
  } catch (cause) {
    if (!frame.value || currentState !== state) return
    if ((cause as { status?: number }).status === 401) await login()
    else error.value = '词元创意坊授权失败，请重试。'
  }
}

async function launch() {
  error.value = ''
  try {
    if (!getAuthToken() && !getRefreshToken()) {
      await login()
      return
    }
    const config = await getCreativeStudioConfig()
    if (!config.enabled) throw new Error('Creative studio disabled')
    const application = typeof route.query.application === 'string' ? route.query.application : 'canvas'
    const requestedOrigin = application === 'canvas' ? config.origin : config.origins?.[application]
    if (!requestedOrigin || (route.query.target_origin && route.query.target_origin !== requestedOrigin)) {
      throw new Error('Creative studio origin is not configured')
    }
    if (application === 'presenton' && embedded.value) {
      window.location.replace(new URL('/api/v1/auth/sub2api/start', requestedOrigin).href)
      return
    }
    if (application !== 'canvas' && embedded.value) throw new Error('Invalid application')
    if (embedded.value) {
      frameOrigin = new URL(requestedOrigin).origin
      currentState = ''
      frameRevision.value++
      frameUrl.value = new URL('/api/studio/embed', frameOrigin).href
      return
    }
    const state = route.query.state
    if (typeof state !== 'string' || !/^[\w-]{43}$/.test(state)) {
      throw new Error('Invalid authorization state')
    }
    if (route.query.switch_account === '1') {
      const resume = router.resolve({ path: route.path, query: { ...route.query, switch_account: undefined } }).fullPath
      await useAuthStore().logout()
      await router.replace({ path: '/login', query: { redirect: resume } })
      return
    }
    try {
      await submitHandoff(state, new URL(requestedOrigin).origin)
    } catch (cause) {
      if ((cause as { status?: number }).status !== 401) throw cause
      await login()
    }
  } catch {
    error.value = '暂时无法打开词元创意坊，请重试。'
  }
}

onMounted(() => {
  window.addEventListener('message', onFrameMessage)
  void launch()
})
onUnmounted(() => window.removeEventListener('message', onFrameMessage))
</script>
