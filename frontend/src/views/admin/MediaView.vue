<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import MediaAccountsManager from '@/components/media/MediaAccountsManager.vue'
import MediaProtocolManager from '@/components/media/MediaProtocolManager.vue'
import MediaDiagnostics from '@/components/media/MediaDiagnostics.vue'
import MediaRuntime from '@/components/media/MediaRuntime.vue'
import MediaTaskHistory from '@/components/media/MediaTaskHistory.vue'
const route = useRoute(), router = useRouter(), { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const tabs = computed(() => [
  { id: 'overview', name: tr('运行概览', 'Overview') },
  { id: 'accounts', name: tr('账号与模型', 'Account models') },
  { id: 'templates', name: tr('协议模板', 'Protocol templates') },
  { id: 'diagnostics', name: tr('测试与诊断', 'Diagnostics') },
  { id: 'tasks', name: tr('任务记录', 'Tasks') },
  { id: 'settings', name: tr('运行配置', 'Runtime settings') }
])
// Keep legacy group/account links working. Binding stays in the account model
// editor so administrators do not get a second, conflicting binding surface.
const tab = computed(() => route.query.tab === 'bindings' ? 'accounts' : tabs.value.some(item => item.id === route.query.tab) ? String(route.query.tab) : 'accounts')
function navigate(id: string) { void router.replace({ query: { ...route.query, tab: id } }) }
</script>
<template>
  <AppLayout>
    <div class="media-admin min-w-0 space-y-4 p-3 sm:p-5">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div><h1 class="text-2xl font-semibold">{{ tr('媒体管理', 'Media management') }}</h1><p class="mt-2 text-sm text-gray-500">{{ tr('拉取账号模型 → 绑定协议模板 → 配置请求能力 → 测试并启用。价格按公开模型名匹配渠道定价。', 'Discover models, bind templates, configure request capabilities, then test and enable. Public model names match channel pricing.') }}</p></div>
        <RouterLink class="btn btn-secondary" to="/admin/channels/pricing">{{ tr('渠道定价', 'Channel pricing') }}</RouterLink>
      </header>
      <div class="min-w-0 space-y-4">
        <nav :aria-label="tr('媒体管理分区', 'Media sections')" class="flex gap-1 overflow-x-auto border-b border-gray-200 dark:border-dark-600">
          <button v-for="item in tabs" :key="item.id" class="shrink-0 border-b-2 px-2 py-2.5 text-sm font-medium transition-colors sm:px-4" :class="tab === item.id ? 'border-primary-500 text-primary-700 dark:text-primary-300' : 'border-transparent text-gray-500 hover:text-primary-600 dark:text-gray-400'" :aria-current="tab === item.id ? 'page' : undefined" @click="navigate(item.id)">{{ item.name }}</button>
        </nav>
        <main :key="tab" class="min-w-0 media-panel">
          <MediaAccountsManager v-if="tab === 'accounts'" />
          <MediaProtocolManager v-else-if="tab === 'templates'" />
          <MediaDiagnostics v-else-if="tab === 'diagnostics'" />
          <div v-else-if="tab === 'tasks'" class="card"><MediaTaskHistory admin /></div>
          <MediaRuntime v-else :settings="tab === 'settings'" />
        </main>
      </div>
    </div>
  </AppLayout>
</template>

<style scoped>
.media-panel { animation: media-in 210ms cubic-bezier(.22,1,.36,1); }
@keyframes media-in { from { opacity: 0; transform: translateY(5px); } }
@media (prefers-reduced-motion: reduce) {
  .media-panel { animation: media-fade 150ms ease-out; }
  @keyframes media-fade { from { opacity: 0; } }
}
</style>
