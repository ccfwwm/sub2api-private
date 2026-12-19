<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mediaAPI } from '@/api/media'

const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const days = ref<number | ''>('')
const saved = ref<number | null>(null)
const busy = ref(false)
const message = ref('')

async function load() {
  busy.value = true
  message.value = ''
  try {
    const policy = await mediaAPI.retention()
    days.value = saved.value = policy.retention_days
  } catch {
    message.value = tr('读取保留天数失败。', 'Could not load the retention period.')
  } finally {
    busy.value = false
  }
}

async function save() {
  if (typeof days.value !== 'number' || !Number.isInteger(days.value) || days.value < 1 || days.value > 3650) return
  busy.value = true
  try {
    const policy = await mediaAPI.setRetention(days.value)
    saved.value = days.value = policy.retention_days
    message.value = tr('已保存。', 'Saved.')
  } catch {
    message.value = tr('保存失败，请重试。', 'Could not save. Please retry.')
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <form class="card flex flex-wrap items-center justify-between gap-3 p-4" @submit.prevent="save">
    <div class="space-y-1"><label for="media-retention-days" class="font-medium">{{ tr('媒体作品保留天数', 'Media retention in days') }}</label>
    <p id="media-retention-help" class="text-sm text-gray-500">{{ tr('从作品首次可下载时起算。修改后对存量作品同步生效。已清理的文件无法恢复。', 'Applies to existing works from their first delivery. Deleted files cannot be restored.') }}</p></div>
    <div class="flex flex-wrap items-center gap-2">
      <input id="media-retention-days" v-model.number="days" class="input w-28" type="number" min="1" max="3650" step="1" required aria-describedby="media-retention-help" :disabled="busy || saved === null" />
      <button type="submit" class="btn btn-primary" :disabled="busy || saved === null || days === saved">{{ tr('保存', 'Save') }}</button>
      <button v-if="!busy && saved === null" type="button" class="btn btn-secondary" @click="load">{{ tr('重新加载', 'Retry') }}</button>
      <span role="status" class="text-sm">{{ message }}</span>
    </div>
  </form>
</template>
