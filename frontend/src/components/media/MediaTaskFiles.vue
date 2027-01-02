<script setup lang="ts">
import { computed, ref } from 'vue'
import { mediaAPI, type MediaTaskRecord } from '@/api/media'
import Icon from '@/components/icons/Icon.vue'
import { appendDownload, canAccessArtifact, iconForArtifact, useMediaTaskDisplay } from './mediaTaskDisplay'

const props = defineProps<{ record: MediaTaskRecord; admin: boolean }>()
const emit = defineEmits<{ accessed: [] }>()
const { tr, dateTime, mediaType, fileState } = useMediaTaskDisplay()
const task = computed(() => props.record.task)
const files = computed(() => task.value.data)
const links = computed(() => files.value.filter(file => file.url && canAccessArtifact(props.record, file, props.admin)).map(file => file.url!))
const available = computed(() => files.value.filter(file => file.available).length)
const preview = ref<{ key: string; url: string; expires_at: number }>()
const busy = ref('')
const error = ref('')
const note = ref('')
const sizeText = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  return bytes < 1024 * 1024 ? (bytes / 1024).toFixed(1) + ' KiB' : (bytes / (1024 * 1024)).toFixed(2) + ' MiB'
}

async function copyLinks(value: string) {
  error.value = ''
  try {
    await navigator.clipboard.writeText(value)
    note.value = tr('直链已复制', 'Link copied')
  } catch {
    error.value = tr('复制失败', 'Copy failed')
  }
}

async function openPreview(key: string) {
  if (busy.value) return
  busy.value = key
  error.value = note.value = ''
  preview.value = undefined
  try {
    const link = await mediaAPI.artifactAccess(task.value.id, key, props.admin)
    preview.value = { ...link, key }
  } catch (cause) {
    error.value = (cause as Error).message || tr('获取预览链接失败', 'Could not get preview link')
    if ((cause as { status?: number }).status === 410) emit('accessed')
  } finally {
    busy.value = ''
  }
}

function previewFailed() {
  error.value = tr('预览加载失败，请更新预览链接后重试。', 'Preview failed. Renew the preview link and try again.')
}
</script>

<template>
  <section class="space-y-3">
    <div class="flex items-center justify-between gap-2">
      <h4 class="font-semibold">{{ tr('生成产物', 'Outputs') }}</h4>
      <span v-if="files.length" class="text-xs text-gray-500 dark:text-gray-400">
        {{ tr('可用', 'Available') }} {{ available }} / {{ files.length }}
      </span>
    </div>
    <div v-if="!files.length" class="rounded-xl border border-dashed border-gray-200 px-4 py-5 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400">
      {{ ['queued', 'in_progress'].includes(task.status)
        ? tr('任务正在处理，产物会显示在这里。', 'Outputs will appear here as the task progresses.')
        : tr('当前没有可下载的产物。', 'There are no files to download.') }}
    </div>
    <article v-for="file in files" :key="file.key" class="rounded-xl border border-gray-200 p-4 dark:border-dark-600">
      <div class="flex flex-wrap items-center gap-3">
        <div class="flex min-w-[min(100%,15rem)] flex-1 items-center gap-3">
          <div class="grid h-11 w-11 shrink-0 place-items-center rounded-xl"
            :class="file.available ? 'bg-primary-50 text-primary-600 dark:bg-primary-400/10 dark:text-primary-300' : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-300'">
            <Icon :name="iconForArtifact(file.type)" size="lg" />
          </div>
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <strong class="break-all font-medium">{{ file.key || mediaType(file.type) }}</strong>
              <span class="text-xs" :class="file.available ? 'text-emerald-700 dark:text-emerald-300' : 'text-amber-700 dark:text-amber-300'">{{ fileState(file) }}</span>
            </div>
            <div class="flex flex-wrap gap-x-2 gap-y-1 break-words text-xs text-gray-600 dark:text-gray-300">
              <span>{{ file.mime_type }}</span>
              <span v-if="file.size_bytes != null" :title="file.size_bytes.toLocaleString() + ' B'">{{ sizeText(file.size_bytes) }}</span>
              <span v-if="file.duration_seconds">{{ file.duration_seconds }} s</span>
              <span v-if="file.expires_at">{{ tr('下载截止', 'Download until') }} {{ dateTime(file.expires_at) }}</span>
            </div>
          </div>
        </div>
        <div v-if="canAccessArtifact(record, file, admin)" class="flex flex-wrap items-center gap-2">
          <button class="btn btn-secondary btn-sm" :disabled="!!busy" @click="openPreview(file.key)">
            <Icon name="eye" size="sm" />
            {{ busy === file.key ? tr('加载中…', 'Loading…') : preview?.key === file.key ? tr('更新预览链接', 'Renew preview') : tr('预览', 'Preview') }}
          </button>
          <button v-if="file.url" class="btn btn-secondary btn-sm" @click="copyLinks(file.url)">{{ tr('复制直链', 'Copy link') }}</button>
          <a v-if="file.url" class="btn btn-primary btn-sm" :href="appendDownload(file.url)" referrerpolicy="no-referrer">
            <Icon name="download" size="sm" />{{ tr('下载', 'Download') }}
          </a>
        </div>
      </div>
      <div v-if="preview && preview.key === file.key && canAccessArtifact(record, file, admin)" class="mt-4 space-y-3">
        <img v-if="file.type === 'image'" :src="preview.url" :alt="file.key" referrerpolicy="no-referrer" class="mx-auto max-h-96 max-w-full rounded-lg"
          @load="emit('accessed')" @error="previewFailed" />
        <video v-else-if="file.type === 'video'" :src="preview.url" controls preload="metadata" class="max-h-96 w-full rounded-lg"
          @loadedmetadata="emit('accessed')" @error="previewFailed" />
        <audio v-else-if="file.type === 'audio'" :src="preview.url" controls preload="metadata" class="w-full"
          @loadedmetadata="emit('accessed')" @error="previewFailed" />
        <div class="flex flex-wrap items-center gap-2">
          <a v-if="!file.url" class="btn btn-primary btn-sm" :href="appendDownload(preview.url)" referrerpolicy="no-referrer">{{ tr('下载原文件', 'Download original') }}</a>
          <span class="text-xs text-gray-500 dark:text-gray-400">{{ tr('预览链接有效至', 'Preview link expires') }} {{ dateTime(preview.expires_at * 1000) }}</span>
          <button class="ml-auto text-xs text-primary-700 dark:text-primary-300" @click="preview = undefined">{{ tr('收起预览', 'Close preview') }}</button>
        </div>
      </div>
    </article>
    <div v-if="available && (admin || task.status === 'completed')" class="space-y-1 text-xs text-gray-500 dark:text-gray-400">
      <p>{{ tr('部分文件从首次预览或下载开始计算留存时间，请及时保存。', 'For some files retention starts at first preview or download. Save a copy promptly.') }}</p>
      <div v-if="links.length" class="flex flex-wrap items-center gap-2">
        <span>{{ tr('文件有效期内，持有直链的人均可访问。', 'Anyone with a direct link can access the file during retention.') }}</span>
        <button v-if="links.length > 1" class="font-medium text-primary-700 dark:text-primary-300" @click="copyLinks(links.join('\n'))">{{ tr('复制全部直链', 'Copy all links') }}</button>
      </div>
    </div>
    <p v-if="error" role="alert" class="text-rose-700 dark:text-rose-300">{{ error }}</p>
    <p v-else-if="note" role="status" class="text-primary-700 dark:text-primary-300">{{ note }}</p>
  </section>
</template>
