<template>
  <AppLayout v-if="embedded" :flush="true">
    <div v-if="error" class="flex flex-wrap items-center justify-between gap-2 border-b p-3">
      <p role="alert">{{ error }}</p>
      <button type="button" class="btn btn-secondary btn-sm" @click="launch">重试</button>
    </div>
    <div v-if="frameUrl && !frameReady" class="creative-studio-loader" role="status" :aria-label="studioName + '正在加载'">
      <div class="creative-studio-loader-orbit orbit-one"></div><div class="creative-studio-loader-orbit orbit-two"></div>
      <div class="creative-studio-loader-card"><div class="creative-studio-loader-mark"><span></span><span></span><span></span></div><p>{{ studioName }}正在启动</p><div class="creative-studio-loader-dots"><i></i><i></i><i></i></div></div>
    </div>
    <iframe
      v-if="frameUrl"
      :key="frameRevision"
      ref="frame"
      @load="onFrameLoad"
      name="creative-studio-workbench"
      :title="studioName"
      :src="frameUrl"
      class="min-h-0 w-full flex-1 border-0"
      sandbox="allow-scripts allow-same-origin allow-forms allow-downloads allow-popups allow-popups-to-escape-sandbox"
      allow="clipboard-read; clipboard-write; fullscreen"
      referrerpolicy="no-referrer"
    />
  </AppLayout>
  <main v-else class="creative-studio-loader min-h-screen" role="status" :aria-label="studioName + '正在启动'">
    <div class="creative-studio-loader-orbit orbit-one"></div><div class="creative-studio-loader-orbit orbit-two"></div>
    <div class="creative-studio-loader-card">
      <div class="creative-studio-loader-mark"><span></span><span></span><span></span></div>
      <p>{{ error || studioName + '正在启动' }}</p>
      <div v-if="!error" class="creative-studio-loader-dots"><i></i><i></i><i></i></div>
      <button v-else type="button" class="creative-studio-retry" @click="launch">重新连接</button>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getAuthToken, getRefreshToken } from '@/api/auth'
import { getCreativeStudioConfig, requestCreativeStudioHandoff } from '@/api/creativeStudio'
import { useAuthStore } from '@/stores/auth'
import AppLayout from '@/components/layout/AppLayout.vue'

const route = useRoute()
const router = useRouter()
const error = ref('')
const embedded = computed(() => route.query.state === undefined)
const isPpt = computed(() => route.query.application === 'presenton')
const studioName = computed(() => isPpt.value ? '词元PPT' : '词元创意坊')
watch(studioName, title => { route.meta.title = title }, { immediate: true })
const frame = ref<HTMLIFrameElement>()
const frameUrl = ref('')
const frameRevision = ref(0)
const frameLoadCount = ref(0)
const frameReady = ref(false)
let frameOrigin = ''
let currentState = ''

function onFrameLoad() {
  frameLoadCount.value += 1
  if (frameLoadCount.value >= 2) frameReady.value = true
}

async function submitHandoff(state: string, origin: string, target = '') {
  const application = typeof route.query.application === 'string' ? route.query.application : undefined
  const callbackPath = isPpt.value ? '/api/v1/auth/sub2api/callback' : '/api/studio/callback'
  if (route.query.callback_path && route.query.callback_path !== callbackPath) throw new Error('Invalid callback path')
  const revision = frameRevision.value
  const handoff = await requestCreativeStudioHandoff(state, application, callbackPath)
  if (revision !== frameRevision.value) return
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
  const redirect = route.query.switch_account === '1'
    ? router.resolve({ path: route.path, query: { ...route.query, switch_account: undefined } }).fullPath
    : route.fullPath
  return router.replace({ path: '/login', query: { redirect } })
}

async function onFrameMessage(event: MessageEvent) {
  if (event.origin !== frameOrigin || event.source !== frame.value?.contentWindow) return
  if (isPpt.value && event.data?.type === 'creative-studio:purchase') {
    await router.push('/purchase')
    return
  }
  if (isPpt.value && event.data?.type === 'creative-studio:workbench') {
    await router.push('/creative-studio')
    return
  }
  if (isPpt.value && event.data?.type === 'creative-studio:logout') {
    frameUrl.value = ''
    frameLoadCount.value = 0
    frameReady.value = false
    await useAuthStore().logout()
    await login()
    return
  }
  const state = event.data?.state
  if (event.data?.type !== 'creative-studio:authorize' || typeof state !== 'string' || !/^[\w-]{43}$/.test(state) || state === currentState) return
  currentState = state
  try {
    await submitHandoff(state, frameOrigin, 'creative-studio-workbench')
  } catch (cause) {
    if (!frame.value || currentState !== state) return
    if ((cause as { status?: number }).status === 401) await login()
    else error.value = studioName.value + '授权失败，请重试。'
  }
}

async function launch() {
  const revision = ++frameRevision.value
  frameUrl.value = ''
  frameLoadCount.value = 0
  frameReady.value = false
  frameOrigin = ''
  currentState = ''
  error.value = ''
  try {
    if (!getAuthToken() && !getRefreshToken()) {
      await login()
      return
    }
    const config = await getCreativeStudioConfig()
    if (revision !== frameRevision.value) return
    if (!config.enabled) throw new Error('Creative studio disabled')
    const application = typeof route.query.application === 'string' ? route.query.application : 'canvas'
    const requestedOrigin = application === 'canvas' ? config.origin : config.origins?.[application]
    if (!requestedOrigin || (route.query.target_origin && route.query.target_origin !== requestedOrigin)) {
      throw new Error('Creative studio origin is not configured')
    }
    if (application !== 'canvas' && application !== 'presenton') throw new Error('Invalid application')
    if (embedded.value) {
      frameOrigin = new URL(requestedOrigin).origin
      const embedPath = isPpt.value ? '/api/v1/auth/sub2api/embed' : '/api/studio/embed'
      frameUrl.value = new URL(embedPath, frameOrigin).href
      return
    }
    const state = route.query.state
    if (typeof state !== 'string' || !/^[\w-]{43}$/.test(state)) {
      throw new Error('Invalid authorization state')
    }
    if (route.query.switch_account === '1') {
      await useAuthStore().logout()
      await login()
      return
    }
    try {
      await submitHandoff(state, new URL(requestedOrigin).origin)
    } catch (cause) {
      if (revision !== frameRevision.value) return
      if ((cause as { status?: number }).status !== 401) throw cause
      await login()
    }
  } catch {
    if (revision !== frameRevision.value) return
    error.value = '暂时无法打开' + studioName.value + '，请重试。'
  }
}

watch(() => route.fullPath, () => {
  if (route.name === 'CreativeStudio') void launch()
})

onMounted(() => {
  window.addEventListener('message', onFrameMessage)
  void launch()
})
onUnmounted(() => {
  frameRevision.value++
  window.removeEventListener('message', onFrameMessage)
})
</script>

<style scoped>
.creative-studio-loader{position:absolute;inset:0;z-index:2;display:grid;place-items:center;overflow:hidden;background:radial-gradient(circle at 50% 35%,#303a8c,#11172d 42%,#080b16);color:#eef2ff}.creative-studio-loader-orbit{position:absolute;width:34vmax;height:34vmax;border:1px solid #9ca8ff55;border-radius:42% 58% 63% 37%;animation:creative-spin 14s linear infinite}.orbit-two{width:24vmax;height:24vmax;border-color:#e879f955;animation-direction:reverse;animation-duration:10s}.creative-studio-loader-card{text-align:center;animation:creative-float 2.2s ease-in-out infinite}.creative-studio-loader-mark{display:flex;align-items:end;justify-content:center;gap:5px;width:74px;height:54px;margin:auto;padding:0 15px;border-radius:14px;background:linear-gradient(135deg,#8b5cf6,#22d3ee);box-shadow:0 16px 50px #8b5cf655}.creative-studio-loader-mark span{width:7px;height:24px;border-radius:4px;background:#fff;animation:creative-bars 1s ease-in-out infinite}.creative-studio-loader-mark span:nth-child(2){height:34px;animation-delay:.12s}.creative-studio-loader-mark span:nth-child(3){height:18px;animation-delay:.24s}.creative-studio-loader-card p{margin-top:24px;font-size:15px;font-weight:600}.creative-studio-loader-dots{display:flex;justify-content:center;gap:7px;margin-top:12px}.creative-studio-loader-dots i{width:7px;height:7px;border-radius:50%;background:#c4b5fd;animation:creative-bounce 1s infinite}.creative-studio-loader-dots i:nth-child(2){animation-delay:.15s}.creative-studio-loader-dots i:nth-child(3){animation-delay:.3s}.creative-studio-retry{margin-top:16px;padding:9px 18px;border:1px solid #ffffff55;border-radius:999px;color:#fff;background:#ffffff14}.creative-studio-retry:hover{background:#ffffff26}@keyframes creative-spin{to{transform:rotate(360deg)}}@keyframes creative-float{50%{transform:translateY(-8px)}}@keyframes creative-bars{50%{transform:scaleY(.55)}}@keyframes creative-bounce{0%,80%,100%{transform:scale(.6);opacity:.5}40%{transform:scale(1);opacity:1}}@media(prefers-reduced-motion:reduce){.creative-studio-loader *{animation:none!important}}
</style>

