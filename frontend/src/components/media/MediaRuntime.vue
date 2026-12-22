<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp } from '@/composables/useStepUp'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'

const stepUp = useStepUp()
const props = defineProps<{ settings: boolean }>()
const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
type Values = Record<string, number>
type Revision = { values: Values; actor: number; updated_at: string; version: number; sources?: Record<string, string> }
type Stats = {
  used: Values; waiting: Values; oldest_ms: Values; counts: Values; accounts: Values[]
  latency_ms: Record<string, number[]>; config: Values; sync_error: boolean; version: number
}
const fields = [
  ['workers', '后台工作并发', 'Workers', 16, 256, 'workers'],
  ['small_reserved', '小请求保留工作位', 'Reserved for small requests', 1, 128, 'small'],
  ['recovery_reserved', '查询与恢复保留位', 'Reserved for recovery', 1, 64, 'recovery'],
  ['threshold_mib', '大请求阈值 · MiB', 'Large threshold · MiB', 1, 64, ''],
  ['submissions', '大请求提交并发', 'Large submissions', 1, 256, 'submissions'],
  ['budget_mib', '提交内存预算 · MiB', 'Submission budget · MiB', 128, 8192, 'bytes'],
  ['transfer', '成品下载并发', 'Artifact transfers', 1, 256, 'transfer'],
  ['image', '图片解码与校验', 'Image validation', 1, 128, 'image'],
  ['probe', '音视频探测', 'Audio/video probes', 1, 128, 'probe'],
  ['retention_days', '文件留存 · 天', 'Retention · days', 1, 3650, '']
] as const
const titles = computed<Record<string,string>>(() => ({
  workers: tr('后台调度','Scheduling'), threshold_mib: tr('大请求控制','Large requests'),
  transfer: tr('成品处理','Artifacts'), retention_days: tr('文件与直链','Files and direct links')
}))
const metrics = computed<Record<string,string>>(() => ({
  small_queue: tr('小请求排队','Small queue'), large_queue: tr('大请求排队','Large queue'),
  request: tr('上游响应头','Upstream headers'), poll: tr('查询','Polling'), transfer: tr('成品下载','Download'),
  image: tr('图片校验','Image check'), probe: tr('音视频探测','Probe'), settling: tr('结算','Settlement')
}))
const labels = computed<Record<string,string>>(() => ({
  queued: tr('等待调度','Queued'), submitting: tr('提交阶段','Submitting'), running: tr('处理中','Running'), manual: tr('人工核对','Manual review')
}))
const stats = ref<Stats>()
const current = ref<Revision>()
const defaults = ref<Values>({})
const draft = ref<Values>({})
const history = ref<Revision[]>([])
const message = ref(''), error = ref(''), saving = ref(false), offline = ref(false)
const base = '/admin/media/runtime-settings'
const valid = computed(() => fields.every(([key,,,min,max]) => Number.isInteger(draft.value[key]) && draft.value[key] >= min && draft.value[key] <= max)
  && draft.value.workers > draft.value.small_reserved + draft.value.recovery_reserved)
const dirty = computed(() => fields.some(([key]) => draft.value[key] !== current.value?.values[key]))
const usage = (key: string) => key === 'bytes' ? Math.ceil((stats.value?.used.bytes || 0) / 1048576) : stats.value?.used[key] || 0
let timer: ReturnType<typeof setInterval>
let pending = false
async function refresh() {
  if (document.hidden || pending) return
  pending = true
  try {
    stats.value = (await apiClient.get<Stats>('/admin/media/runtime-stats')).data
    offline.value = false
  } catch { offline.value = true } finally { pending = false }
}
async function load() {
  try {
    const result = (await apiClient.get<{current: Revision; defaults: Values}>(base)).data
    current.value = result.current
    defaults.value = result.defaults
    draft.value = { ...result.current.values }
    history.value = (await apiClient.get<Revision[]>(base + '/history')).data
    error.value = ''
  } catch { error.value = tr('读取运行配置失败','Failed to load settings') }
}
async function save() {
  if (!current.value || !valid.value || saving.value) return
  if (!window.confirm(tr('立即应用新限制？降低并发不会中断进行中的请求。缩短留存期可能使已分享的链接立即失效。','Apply now? Running work will drain. Shorter retention may invalidate shared links.'))) return
  saving.value = true
  message.value = ''
  try {
    const body = { version: current.value.version, values: { ...draft.value } }
    await stepUp.run(() => apiClient.put(base, body))
    await load()
    await refresh()
    message.value = tr('已保存并应用至当前实例','Applied to this instance')
  } catch { error.value = tr('保存失败，请检查权限或重新加载最新版本。','Save failed. Check access or reload the latest revision.') }
  finally { saving.value = false }
}
onMounted(() => {
  if (props.settings) void load()
  void refresh()
  timer = setInterval(refresh, 5000)
  document.addEventListener('visibilitychange', refresh)
})
onUnmounted(() => { clearInterval(timer); document.removeEventListener('visibilitychange', refresh) })
</script>

<template>
  <section class="space-y-4 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">{{ settings ? tr('媒体运行配置','Runtime settings') : tr('运行概览','Overview') }}</h2>
      <span :class="offline || stats?.sync_error ? 'text-rose-600' : 'text-emerald-600'">{{ offline || stats?.sync_error ? tr('同步异常，显示上次有效值','Sync error · last known values') : stats ? tr('当前实例 · 每 5 秒刷新','Local instance · 5s refresh') + ' · v' + stats.version : '…' }}</span>
    </div>
    <p v-if="error" role="alert" class="text-red-600">{{ error }} <button class="btn btn-secondary" @click="load">{{ tr('重新加载','Reload') }}</button></p>
    <template v-if="!settings && stats">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div v-for="(label,key) in labels" :key="key" class="card p-4">
          <p class="text-gray-500">{{ label }}</p><strong class="mt-2 block text-2xl tabular-nums">{{ stats.accounts.reduce((sum,item) => sum + item[key], 0) }}</strong>
        </div>
      </div>
      <div class="card grid gap-5 p-5 sm:grid-cols-2">
        <template v-for="[key,zh,en,,,resource] in fields" :key="key">
          <div v-if="resource">
            <div class="flex justify-between gap-3"><span>{{ tr(zh,en) }}</span><b>{{ usage(resource) }} / {{ stats.config[key] }}{{ key.endsWith('reserved') ? tr(' 保留',' reserved') : '' }}</b></div>
            <div class="my-2 h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700"><div class="h-full rounded-full bg-primary-500" :style="{ width: Math.min(100,usage(resource)*100/stats.config[key]) + '%' }" /></div>
            <small v-if="stats.waiting[resource]">{{ tr('等待','Waiting') }} {{ stats.waiting[resource] }} · {{ stats.oldest_ms[resource] }} ms</small>
          </div>
        </template>
      </div>
      <div class="grid gap-4 xl:grid-cols-2">
        <div class="card space-y-3 p-4">
          <h3 class="font-semibold">{{ tr('请求与延迟 · 最近 1024 次','Latency · last 1024 samples') }}</h3>
          <p>{{ tr('提交 / HTTP 成功','Requests / HTTP success') }} {{ stats.counts.request || 0 }} / {{ stats.counts.request_ok || 0 }} · 429: {{ stats.counts['429'] || 0 }} · 5xx: {{ stats.counts['5xx'] || 0 }} · {{ tr('超时','Timeouts') }} {{ stats.counts.timeout || 0 }}</p>
          <table class="w-full text-right tabular-nums"><thead><tr><th class="text-left">ms</th><th>P50</th><th>P95</th><th>P99</th></tr></thead>
            <tbody><tr v-for="(name,key) in metrics" :key="key" class="border-t dark:border-dark-600"><td class="py-2 text-left">{{ name }}</td><td v-for="index in 3" :key="index">{{ stats.latency_ms[key]?.[index-1] ?? '—' }}</td></tr></tbody>
          </table>
        </div>
        <div class="card max-h-96 overflow-auto p-4">
          <h3 class="mb-4 font-semibold">{{ tr('账号任务 · 全部实例','Account tasks · all instances') }}</h3>
          <table class="w-full whitespace-nowrap text-right tabular-nums"><thead><tr><th>ID</th><th v-for="name in labels" :key="name" class="pl-3">{{ name }}</th><th class="pl-3">{{ tr('最长等待','Oldest') }}</th></tr></thead>
            <tbody><tr v-for="item in stats.accounts" :key="item.account" class="border-t dark:border-dark-600"><td class="py-2">{{ item.account }}</td><td v-for="(_,key) in labels" :key="key">{{ item[key] }}</td><td>{{ item.oldest }}s</td></tr></tbody>
          </table>
        </div>
      </div>
    </template>
    <form v-if="settings && current" class="space-y-4" @submit.prevent="save">
      <p class="text-gray-500">{{ tr('小请求与恢复任务可以使用公共工作位。增大并发会增加 CPU、内存和上游压力。','Reserved lanes can also use shared workers. Higher limits increase CPU, memory and provider load.') }}</p>
      <div class="card space-y-3 p-5">
        <template v-for="[key,zh,en,min,max,resource] in fields" :key="key">
          <h3 v-if="titles[key]" class="pt-3 font-semibold text-primary-600">{{ titles[key] }}</h3>
          <label class="grid items-center gap-2 border-b border-gray-100 pb-3 sm:grid-cols-[minmax(12rem,1fr)_7rem_2fr] dark:border-dark-700">
            <span>{{ tr(zh,en) }} <small class="block text-gray-500">{{ min }} – {{ max }} · {{ tr('默认','Default') }} {{ defaults[key] }}</small></span>
            <input v-model.number="draft[key]" class="input" type="number" required :min="min" :max="max" step="1" />
            <span class="text-xs text-gray-500">{{ tr('生效','Live') }} {{ current.values[key] }} · {{ current.version || current.sources?.[key] === 'db' ? 'Web' : current.sources?.[key] === 'env' ? 'ENV' : tr('默认','Default') }}
              <span v-if="resource"> · {{ tr('使用','Used') }} {{ usage(resource) }}</span>
              <button v-for="value in key==='workers' ? [150,192,256] : []" :key="value" class="ml-2 text-primary-600" type="button" @click="draft.workers=value">{{ value }}</button>
            </span>
          </label>
        </template>
        <p>{{ tr('直链与文件同期失效，从首次可交付时起算。修改留存期影响存量文件，已清理文件不可恢复。','Direct links expire with files from first delivery. Changes apply to existing files. Deleted files cannot be recovered.') }}</p>
      </div>
      <details class="card p-4"><summary class="cursor-pointer">{{ tr('变更记录及恢复','Revision history') }} · v{{ current.version }}</summary>
        <div v-for="record in history" :key="record.version" class="mt-3 flex flex-wrap items-center gap-3">
          <span>v{{ record.version }} · #{{ record.actor }} · {{ new Date(record.updated_at).toLocaleString() }}</span>
          <button type="button" class="btn btn-secondary" @click="draft={...record.values}">{{ tr('载入此版本','Load revision') }}</button>
        </div>
      </details>
      <div class="sticky bottom-2 flex flex-wrap items-center justify-end gap-2 rounded-xl bg-white p-3 shadow dark:bg-dark-800">
        <span v-if="!valid" class="mr-auto text-red-500">{{ tr('检查范围及工作位保留总数','Check ranges and reserved capacity') }}</span>
        <span v-else-if="!dirty" class="mr-auto text-emerald-600" role="status">{{ message }}</span>
        <button type="button" class="btn btn-secondary" @click="draft={...defaults}">{{ tr('恢复默认值','Defaults') }}</button>
        <button type="button" class="btn btn-secondary" @click="draft={...current.values}">{{ tr('取消修改','Cancel') }}</button>
        <button class="btn btn-primary" :disabled="!valid || !dirty || saving">{{ tr('保存并立即生效','Apply now') }}</button>
      </div>
    </form>
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>
