<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import MediaTaskHistory from '@/components/media/MediaTaskHistory.vue'
import { useMediaTaskDisplay } from '@/components/media/mediaTaskDisplay'

const { t } = useI18n()
const { tr } = useMediaTaskDisplay()
</script>

<template>
  <AppLayout>
    <div class="min-w-0 space-y-4">
      <header class="media-banner relative isolate flex items-center justify-between overflow-hidden rounded-2xl border border-indigo-100 px-5 py-5 dark:border-indigo-400/20 sm:px-7">
        <div class="min-w-0 space-y-1.5">
          <h1 class="text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">{{ t('nav.mediaTasks') }}</h1>
          <p class="max-w-xl text-sm leading-6 text-gray-600 dark:text-gray-300">
            {{ tr('查看生成进度、下载成品并核对费用。部分文件从首次预览或下载开始计算留存时间。', 'Track generation, download files and review charges. For some files retention begins at first preview or download.') }}
          </p>
        </div>
        <svg class="ml-6 hidden h-24 w-56 shrink-0 sm:block" viewBox="0 0 224 96" fill="none" aria-hidden="true">
          <g transform="translate(14 19) rotate(-10 38 28)">
            <rect width="76" height="56" rx="10" fill="#0891b2" />
            <rect x="5" y="5" width="66" height="46" rx="6" fill="#a5f3fc" />
            <circle cx="24" cy="18" r="6" fill="white" />
            <path d="m5 44 19-14 9 7 16-19 22 19v8a6 6 0 0 1-6 6H11a6 6 0 0 1-6-6Z" fill="#06b6d4" />
          </g>
          <g transform="translate(132 22) rotate(10 38 28)">
            <rect width="76" height="56" rx="10" fill="#8b5cf6" />
            <path d="M22 24v8m7-16v24m7-16v8m7-20v32m7-26v20m7-15v10m7-8v6" stroke="white" stroke-width="3" stroke-linecap="round" />
          </g>
          <rect x="67" y="13" width="91" height="71" rx="13" fill="#1e40af" />
          <rect x="67" y="8" width="91" height="71" rx="13" fill="#3567ec" stroke="#bfdbfe" stroke-width="2" />
          <circle cx="112.5" cy="43" r="20" fill="white" fill-opacity=".16" />
          <path d="M108 32.5v21L124 43Z" fill="white" stroke="white" stroke-linejoin="round" stroke-width="2" />
          <path d="M79 68h67" stroke="white" stroke-opacity=".4" stroke-linecap="round" stroke-width="3" />
          <path d="M79 68h27" stroke="white" stroke-linecap="round" stroke-width="3" />
        </svg>
      </header>
      <div class="card min-w-0 overflow-hidden">
        <MediaTaskHistory />
      </div>
    </div>
  </AppLayout>
</template>

<style scoped>
.media-banner {
  background: radial-gradient(ellipse at 87% 110%, #d7dcff, transparent 50%), linear-gradient(100deg, #f8fbff, #e5f6ff);
}
.dark .media-banner {
  background: radial-gradient(ellipse at 87% 110%, #35386d, transparent 50%), linear-gradient(100deg, #111d34, #1d3054);
}
</style>
