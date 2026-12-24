<template>
  <section class="space-y-4 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
    <div class="flex items-center justify-between gap-3">
      <h3 class="text-sm font-medium text-gray-900 dark:text-white">{{ t('common.wechatSupport.title') }}</h3>
      <Toggle v-if="form" v-model="form.enabled" :aria-label="t('common.wechatSupport.title')" :disabled="saving" />
    </div>
    <template v-if="form">
      <label class="block text-sm text-gray-700 dark:text-gray-300">
        {{ t('common.wechatSupport.id') }}
        <input v-model.trim="form.wechat_id" class="input mt-1" maxlength="64" autocomplete="off" :disabled="saving" @keydown.enter.prevent="save" />
      </label>
      <fieldset :disabled="saving">
        <legend class="mb-2 text-sm text-gray-700 dark:text-gray-300">{{ t('common.wechatSupport.qr') }}</legend>
        <ImageUpload v-model="form.qr_code" :hint="t('common.wechatSupport.hint')" :max-size="300 * 1024" />
      </fieldset>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="saving" @click="save">
        {{ t('common.wechatSupport.save') }}
      </button>
    </template>
    <div v-else-if="failed" class="flex flex-wrap items-center gap-2 text-sm text-red-500">
      {{ t('common.wechatSupport.failed') }}
      <button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('common.refresh') }}</button>
    </div>
    <LoadingSpinner v-else size="sm" />
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { wechatSupportAPI, type WeChatSupport } from '@/api/wechatSupport'
import { useAppStore } from '@/stores'
import Toggle from '@/components/common/Toggle.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import ImageUpload from '@/components/common/ImageUpload.vue'

const { t } = useI18n()
const app = useAppStore()
const form = ref<WeChatSupport>()
const saving = ref(false)
const failed = ref(false)
async function load() {
  failed.value = false
  try {
    form.value = await wechatSupportAPI.settings()
  } catch {
    failed.value = true
  }
}
async function save() {
  if (!form.value || saving.value) return
  const { enabled, wechat_id, qr_code } = form.value
  if (enabled && (!wechat_id || !qr_code)) return app.showError(t('common.wechatSupport.incomplete'))
  if (qr_code && !qr_code.startsWith('data:image/png;base64,')) return app.showError(t('common.wechatSupport.hint'))
  saving.value = true
  try {
    await wechatSupportAPI.save({ enabled, wechat_id, qr_code })
    window.dispatchEvent(new Event('wechat-support-updated'))
    app.showSuccess(t('common.saved'))
  } catch {
    app.showError(t('common.wechatSupport.saveFailed'))
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>
