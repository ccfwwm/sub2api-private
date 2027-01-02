<template>
  <button
    v-if="enabled"
    type="button"
    class="flex shrink-0 items-center gap-1.5 rounded-lg p-2 text-sm font-medium text-emerald-700 hover:bg-emerald-50 dark:text-emerald-300 dark:hover:bg-emerald-900/25 sm:px-2.5"
    :title="t('common.wechatSupport.contact')"
    :aria-label="t('common.wechatSupport.contact')"
    aria-haspopup="dialog"
    @click="show = true"
  >
    <svg aria-hidden="true" viewBox="0 0 32 28" class="h-5 w-5 text-[#07b75c]" fill="currentColor">
      <path d="M13 17c0-5 4.6-9 10.5-9C22.1 3.8 17.7 1 12.4 1 6.1 1 1 5.1 1 10.3c0 3 1.7 5.6 4.3 7.3l-1.1 4 4.6-2.4c1.3.3 2.7.5 4.5.4A10 10 0 0 1 13 17Z" />
      <path d="M31 17c0-4.3-3.8-7.6-8.6-7.6S14 12.7 14 17s3.8 7.7 8.4 7.7c1 0 2-.1 3-.4l3.7 2-1-3.4C29.9 21.5 31 19.4 31 17Z" />
      <g fill="white">
        <circle cx="8.4" cy="8" r="1.4" /><circle cx="16" cy="8" r="1.4" />
        <circle cx="19.5" cy="15" r="1.2" /><circle cx="25.4" cy="15" r="1.2" />
      </g>
    </svg>
    <span class="hidden sm:inline">{{ t('common.wechatSupport.contact') }}</span>
  </button>
  <BaseDialog :show="show" :title="t('common.wechatSupport.contact')" width="narrow" close-on-click-outside @close="show = false">
    <div v-if="contact" class="space-y-4 text-center">
      <p class="text-sm text-gray-600 dark:text-dark-300">{{ t('common.wechatSupport.scan') }}</p>
      <div class="mx-auto w-fit max-w-full rounded-2xl bg-white p-3 ring-1 ring-gray-200">
        <img :src="contact.qr_code" :alt="t('common.wechatSupport.qr')" class="max-h-[48dvh] w-64 max-w-full object-contain" />
      </div>
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl bg-gray-50 p-3 text-left dark:bg-dark-700">
        <div class="min-w-0">
          <p class="mb-1 text-xs text-gray-500 dark:text-dark-300">{{ t('common.wechatSupport.id') }}</p>
          <span class="select-all break-all font-mono font-semibold text-gray-900 dark:text-white">{{ contact.wechat_id }}</span>
        </div>
        <button type="button" class="btn btn-primary btn-sm" @click="copyToClipboard(contact.wechat_id, t('common.wechatSupport.copied'))">
          <Icon name="copy" size="sm" /> {{ t(copied ? 'common.copied' : 'common.copy') }}
        </button>
      </div>
    </div>
    <p v-else-if="failed" role="alert" class="text-center text-sm text-red-500">{{ t('common.wechatSupport.failed') }}</p>
    <div v-else class="flex justify-center py-8"><LoadingSpinner /></div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { wechatSupportAPI, type WeChatSupport } from '@/api/wechatSupport'
import { useClipboard } from '@/composables/useClipboard'
import BaseDialog from './BaseDialog.vue'
import LoadingSpinner from './LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const { copyToClipboard, copied } = useClipboard()
const enabled = ref(false)
const show = ref(false)
const failed = ref(false)
const contact = ref<WeChatSupport>()
async function checkAvailability() {
  enabled.value = await wechatSupportAPI.enabled().catch(() => false)
  if (!enabled.value) show.value = false
}
let timer: ReturnType<typeof setTimeout>
onMounted(() => {
  // Optional contact details can wait until the primary content is usable.
  timer = setTimeout(checkAvailability, 1200)
  window.addEventListener('wechat-support-updated', checkAvailability)
})
onUnmounted(() => {
  clearTimeout(timer)
  window.removeEventListener('wechat-support-updated', checkAvailability)
})
watch(show, async (open, _, onCleanup) => {
  contact.value = undefined
  failed.value = false
  if (!open) return
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  try {
    const data = await wechatSupportAPI.details(controller.signal)
    if (controller.signal.aborted) return
    if (data.enabled) contact.value = data
    else show.value = enabled.value = false
  } catch {
    if (!controller.signal.aborted) failed.value = true
  }
})
</script>
