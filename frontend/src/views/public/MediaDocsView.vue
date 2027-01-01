<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import MediaPublicLayout from '@/components/media/MediaPublicLayout.vue'
const route = useRoute()
const loading = ref(true)
const documentPath = import.meta.env.DEV ? '/media-docs/index.html' : '/docs/index.html'
const source = computed(() => documentPath + '?embedded=1' + route.hash)
const waiting = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined
onMounted(() => { timer = setTimeout(() => { waiting.value = true }, 8000) })
onBeforeUnmount(() => clearTimeout(timer))
function onReady() {
  clearTimeout(timer)
  loading.value = false
}
</script>
<template>
  <MediaPublicLayout>
    <div class="relative">
      <p v-if="loading" role="status" class="absolute left-4 top-4 rounded-lg bg-white px-3 py-2 text-sm text-gray-600 dark:bg-dark-800 dark:text-dark-200">
        正在加载文档…
        <a v-if="waiting" :href="documentPath + route.hash" target="_blank" rel="noopener noreferrer" class="ml-2 underline">在新窗口打开</a>
      </p>
      <iframe :src="source" title="文档" class="w-full rounded-xl border bg-white dark:border-dark-700" style="height:calc(100dvh - 116px); min-height:480px" referrerpolicy="same-origin" @load="onReady" />
    </div>
  </MediaPublicLayout>
</template>
