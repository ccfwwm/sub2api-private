<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import MediaAccountsManager from '@/components/media/MediaAccountsManager.vue'
import MediaProtocolManager from '@/components/media/MediaProtocolManager.vue'
import MediaDiagnostics from '@/components/media/MediaDiagnostics.vue'
import MediaRuntime from '@/components/media/MediaRuntime.vue'
import MediaTaskHistory from '@/components/media/MediaTaskHistory.vue'

const route = useRoute()
const router = useRouter()
const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
const tabs = computed(() => [
  {
    id: 'accounts', icon: 'cube', name: tr('账号与模型', 'Account models'),
    hint: tr('发现模型，核对协议推荐与渠道价格，测试后再启用。', 'Discover models, review suggested templates and prices, then test before enabling.')
  },
  {
    id: 'templates', icon: 'swap', name: tr('协议模板', 'Protocols'),
    hint: tr('设置参数、素材和响应转换。编辑共享模板前，请核对正在使用它的模型。', 'Map inputs, media and responses. Check which models use a shared template before editing it.')
  },
  {
    id: 'diagnostics', icon: 'beaker', name: tr('测试与诊断', 'Diagnostics'),
    hint: tr('先免费预览请求转换与响应解析，再决定是否进行真实测试。', 'Preview request mapping and response parsing for free before running a live test.')
  },
  {
    id: 'tasks', icon: 'video', name: tr('任务记录', 'Tasks'),
    hint: tr('追踪任务进度，检查成品交付、上游执行记录与实际费用。', 'Trace task progress, file delivery, provider responses and actual charges.')
  },
  {
    id: 'overview', icon: 'chartBar', name: tr('运行概览', 'Overview'),
    hint: tr('查看队列积压、实例资源与各阶段延迟。', 'Monitor queue depth, resource usage and processing latency.')
  },
  {
    id: 'settings', icon: 'cog', name: tr('运行配置', 'Runtime'),
    hint: tr('调整并发、资源预算与文件留存期限。保存后立即应用到当前实例。', 'Adjust concurrency, resource budgets and retention. Saved limits apply immediately to this instance.')
  }
] as const)
// Legacy bindings links and unknown tabs resolve to the one account editor.
const active = computed(() => tabs.value.find(item => item.id === route.query.tab) ?? tabs.value[0])
const tab = computed(() => active.value.id)
function navigate(id: string) {
  if (tab.value !== id) void router.replace({ query: { ...route.query, tab: id } })
}
</script>

<template>
  <AppLayout>
    <div class="media-admin min-w-0 space-y-4">
      <header class="media-header">
        <div class="relative flex flex-wrap items-center justify-between gap-4 px-4 py-5 sm:px-6">
          <div class="flex min-w-0 flex-1 items-center gap-4">
            <span class="media-mark hidden sm:grid"><Icon name="video" size="xl" aria-hidden="true" /></span>
            <div>
              <h1 class="text-xl font-semibold tracking-tight sm:text-2xl">{{ tr('媒体管理', 'Media management') }}</h1>
              <p class="mt-1 max-w-3xl text-sm leading-relaxed text-slate-600 dark:text-slate-300">{{ active.hint }}</p>
            </div>
          </div>
          <RouterLink class="btn btn-secondary gap-2 whitespace-nowrap" to="/admin/channels/pricing">
            <Icon name="creditCard" size="sm" aria-hidden="true" />{{ tr('渠道定价', 'Channel pricing') }}
          </RouterLink>
        </div>
        <nav :aria-label="tr('媒体管理分区', 'Media sections')" class="media-sections">
          <button
            v-for="item in tabs" :key="item.id" type="button"
            :aria-current="tab === item.id ? 'page' : undefined" @click="navigate(item.id)"
          >
            <Icon :name="item.icon" size="sm" aria-hidden="true" />{{ item.name }}
          </button>
        </nav>
      </header>
      <div :key="tab" class="min-w-0 media-panel">
        <MediaAccountsManager v-if="tab === 'accounts'" />
        <MediaProtocolManager v-else-if="tab === 'templates'" />
        <MediaDiagnostics v-else-if="tab === 'diagnostics'" />
        <div v-else-if="tab === 'tasks'" class="card min-w-0 overflow-hidden"><MediaTaskHistory admin /></div>
        <MediaRuntime v-else :settings="tab === 'settings'" />
      </div>
    </div>
  </AppLayout>
</template>

<style scoped>
.media-admin { container-type: inline-size; }
.media-header {
  overflow: hidden;
  border: 1px solid var(--console-frame);
  border-radius: 18px;
  background: radial-gradient(ellipse at 85% 0%, #d6f4fc, transparent 62%), linear-gradient(110deg, #f3f4ff, #e7efff);
  color: #142e58;
}
.dark .media-header {
  background: radial-gradient(ellipse at 85% 0%, #163957, transparent 62%), linear-gradient(120deg, #1b2746, #131e32);
  color: #eff5ff;
}
.media-mark {
  flex: none;
  place-items: center;
  border-radius: 15px;
  width: 48px;
  height: 48px;
  color: white;
  background: linear-gradient(145deg, #458dfb, #4649ce);
  box-shadow: 0 4px 12px #1f4fa932, inset 0 1px 1px #ffffff69;
}
.media-sections {
  display: grid;
  padding: 6px;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 4px;
  border-top: 1px solid var(--console-frame);
  background: var(--console-surface);
}
.media-sections button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 10px 4px;
  border-radius: 11px;
  font-weight: 500;
  font-size: 14px;
}
.media-sections button:hover { background: var(--console-nav-hover); }
.media-sections button[aria-current] {
  color: var(--console-accent-text);
  background: var(--console-nav-active);
  font-weight: 650;
}
.media-sections button:focus-visible { outline: 2px solid var(--console-accent); }
@container (max-width: 850px) {
  .media-sections { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@container (max-width: 490px) {
  .media-sections { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .media-sections button { font-size: 13px; min-height: 44px; }
  .media-header > div > div { flex-basis: 100%; }
}
@media (prefers-reduced-motion: no-preference) {
  .media-panel { animation: media-in 180ms ease-out; }
  @keyframes media-in { from { opacity: 0; transform: translateY(4px); } }
}
</style>
