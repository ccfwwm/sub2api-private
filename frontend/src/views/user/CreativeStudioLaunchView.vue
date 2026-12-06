<template>
  <main class="grid min-h-screen place-items-center p-6">
    <div class="space-y-4 text-center">
      <p role="status">{{ error || '正在打开词元创意坊…' }}</p>
      <button v-if="error" type="button" class="btn btn-primary" @click="launch">重试</button>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getAuthToken, getRefreshToken } from '@/api/auth'
import { getCreativeStudioConfig, requestCreativeStudioHandoff } from '@/api/imageStudio'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const error = ref('')

async function launch() {
  error.value = ''
  try {
    const config = await getCreativeStudioConfig()
    if (!config.enabled) throw new Error('Creative studio disabled')
    const state = route.query.state
    if (typeof state !== 'string' || !/^[\w-]{43}$/.test(state)) {
      window.location.replace(new URL('/api/studio/login', config.origin))
      return
    }
    const login = () => router.replace({ path: '/login', query: { redirect: route.fullPath } })
    if (route.query.switch_account === '1') {
      const resume = router.resolve({ path: route.path, query: { state } }).fullPath
      await useAuthStore().logout()
      await router.replace({ path: '/login', query: { redirect: resume } })
      return
    }
    if (!getAuthToken() && !getRefreshToken()) {
      await login()
      return
    }
    try {
      const handoff = await requestCreativeStudioHandoff(state)
      const callback = new URL('/api/studio/callback', config.origin)
      if (handoff.callback_url !== callback.href) throw new Error('Invalid creative studio callback')
      const form = document.createElement('form')
      form.method = 'POST'
      form.action = callback.href
      for (const [name, value] of Object.entries({ code: handoff.code, state })) {
        const input = document.createElement('input')
        input.type = 'hidden'
        input.name = name
        input.value = value
        form.append(input)
      }
      document.body.append(form)
      form.submit()
    } catch (cause) {
      if ((cause as { status?: number }).status !== 401) throw cause
      await login()
    }
  } catch {
    error.value = '暂时无法打开词元创意坊，请重试。'
  }
}

onMounted(launch)
</script>
