<template>
  <main class="grid min-h-screen place-items-center p-6">
    <div class="space-y-4 text-center">
      <p role="status">{{ error || t('nav.imageStudioOpening') }}</p>
      <button v-if="error" type="button" class="btn btn-primary" @click="launch">
        {{ t('nav.imageStudioRetry') }}
      </button>
    </div>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getAuthToken, getRefreshToken } from '@/api/auth'
import { getImageStudioConfig, requestImageStudioHandoff } from '@/api/imageStudio'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const error = ref('')

async function launch() {
  error.value = ''
  try {
    const config = await getImageStudioConfig()
    if (!config.enabled) throw new Error('Image Studio is disabled')
    const login = async () => {
      if (route.query.recover === '1') {
        window.location.replace(new URL('/login/?sso=signin', config.origin))
      } else {
        await router.replace({ path: '/login', query: { redirect: '/image-studio' } })
      }
    }
    if (!getAuthToken() && !getRefreshToken()) {
      await login()
      return
    }
    try {
      const handoff = await requestImageStudioHandoff()
      const callback = new URL('/api/auth/sub2api/callback', config.origin)
      if (new URL(handoff.callback_url).href !== callback.href) {
        throw new Error('Invalid Image Studio callback')
      }
      const form = document.createElement('form')
      form.method = 'POST'
      form.action = callback.href
      for (const [name, value] of Object.entries({
        code: handoff.code,
        retry: route.query.retry === '1' ? '1' : '0',
      })) {
        const input = document.createElement('input')
        input.type = 'hidden'
        input.name = name
        input.value = value
        form.appendChild(input)
      }
      document.body.appendChild(form)
      form.submit()
      form.remove()
    } catch (cause) {
      if ((cause as { status?: number }).status === 401) {
        await login()
        return
      }
      throw cause
    }
  } catch {
    error.value = t('nav.imageStudioUnavailable')
  }
}

onMounted(launch)
</script>
