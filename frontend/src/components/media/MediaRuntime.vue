<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Icon from '@/components/icons/Icon.vue'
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
const sections = computed(() => [
  { title: tr('后台调度', 'Scheduling'), icon: 'server', fields: fields.slice(0, 3) },
  { title: tr('大请求控制', 'Large requests'), icon: 'database', fields: fields.slice(3, 6) },
  { title: tr('成品处理', 'Artifact processing'), icon: 'image', fields: fields.slice(6, 9) },
  { title: tr('文件与直链', 'Files and direct links'), icon: 'clock', fields: fields.slice(9) }
] as const)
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
const valid = computed(() => fields.every(([key,,,min,max]) => inRange(draft.value[key], min, max))
  && draft.value.workers > draft.value.small_reserved + draft.value.recovery_reserved)
const changes = computed(() => fields.filter(([key]) => draft.value[key] !== current.value?.values[key]))
const dirty = computed(() => changes.value.length > 0)
const availableWorkers = computed(() => draft.value.workers - draft.value.small_reserved - draft.value.recovery_reserved)
function inRange(value: number, min: number, max: number) { return Number.isInteger(value) && value >= min && value <= max }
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
    return true
  } catch { error.value = tr('读取运行配置失败','Failed to load settings') }
}
async function save() {
  if (!current.value || !valid.value || saving.value) return
  const diff = changes.value.map(([key, zh, en]) => tr(zh, en) + '  ' + current.value?.values[key] + ' → ' + draft.value[key])
  const prompt = tr('立即应用以下修改？', 'Apply these changes now?')
  if (draft.value.retention_days < current.value.values.retention_days) {
    diff.push(tr('缩短留存期可能使已有链接立即失效。', 'Shorter retention may invalidate shared links immediately.'))
  }
  if (!window.confirm([prompt, ...diff].join('\n'))) return
  saving.value = true
  message.value = ''
  try {
    const body = { version: current.value.version, values: { ...draft.value } }
    await stepUp.run(() => apiClient.put(base, body))
    if (!await load()) {
      error.value = tr('已保存，请重新加载以核对生效值。', 'Saved. Reload to confirm effective values.')
      return
    }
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
      <div class="grid min-w-0 items-start gap-4 xl:grid-cols-2">
        <fieldset v-for="section in sections" :key="section.icon" :disabled="saving" class="card min-w-0 space-y-3 p-4 sm:p-5">
          <legend class="sr-only">{{ section.title }}</legend>
          <div class="flex items-center justify-between gap-2">
            <h3 class="flex items-center gap-2 text-base font-semibold">
              <span class="rounded-lg bg-indigo-50 p-2 text-indigo-600 dark:bg-indigo-950 dark:text-indigo-300">
                <Icon :name="section.icon" size="sm" aria-hidden="true" />
              </span>
              {{ section.title }}
            </h3>
            <span v-if="section.icon === 'server'" class="text-xs" :class="availableWorkers > 0 ? 'text-slate-500 dark:text-slate-300' : 'text-red-600'">
              {{ tr('公共工作位', 'Shared capacity') }} {{ availableWorkers }}
            </span>
          </div>
          <div v-for="[key,zh,en,min,max,resource] in section.fields" :key="key"
            class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-3 dark:border-dark-700">
            <div class="min-w-0 space-y-1">
              <label :for="'media-'+key" class="font-medium">{{ tr(zh,en) }}</label>
              <p class="text-xs text-slate-500 dark:text-slate-300">
                {{ min }} – {{ max }} · {{ tr('默认','Default') }} {{ defaults[key] }}
                <span v-if="resource && stats"> · {{ tr('使用','Used') }} {{ usage(resource) }}</span>
              </p>
              <p class="text-xs" :class="draft[key] !== current.values[key] ? 'font-medium text-indigo-700 dark:text-indigo-300' : 'text-slate-500 dark:text-slate-300'">
                {{ tr('生效','Live') }} {{ current.values[key] }}
                · {{ current.version || current.sources?.[key] === 'db' ? 'Web' : current.sources?.[key] === 'env' ? 'ENV' : tr('默认','Default') }}
                <span v-if="draft[key] !== current.values[key]"> → {{ draft[key] }}</span>
              </p>
            </div>
            <div class="w-28 shrink-0 space-y-1">
              <input :id="'media-'+key" v-model.number="draft[key]" class="input tabular-nums" type="number"
                :aria-invalid="!inRange(draft[key], min, max)" required :min="min" :max="max" step="1" />
              <div v-if="key === 'workers'" class="flex justify-between text-xs text-primary-700 dark:text-primary-300">
                <button v-for="value in [150,192,256]" :key="value" class="rounded px-1 py-1 hover:underline" type="button" @click="draft.workers=value">{{ value }}</button>
              </div>
            </div>
          </div>
          <p v-if="section.icon === 'server'" class="text-xs leading-5 text-slate-500 dark:text-slate-300">
            {{ tr('小请求和恢复任务也能使用公共工作位。增加并发会增加内存和上游负载。','Small and recovery tasks can also use shared capacity. Higher limits increase memory and provider load.') }}
          </p>
          <p v-if="section.icon === 'clock'" class="rounded-xl bg-amber-50 p-3 text-xs leading-5 text-amber-900 dark:bg-amber-950/50 dark:text-amber-200">
            {{ tr('直链随文件一起到期。缩短留存期可能使已分享的链接立即失效，已清理文件无法恢复。','Direct links expire with files. Shortening retention can immediately invalidate existing links. Deleted files cannot be restored.') }}
          </p>
        </fieldset>
      </div>
      <details class="card p-4"><summary class="cursor-pointer">{{ tr('变更记录及恢复','Revision history') }} · v{{ current.version }}</summary>
        <div v-for="record in history" :key="record.version" class="mt-3 flex flex-wrap items-center gap-3">
          <span>v{{ record.version }} · #{{ record.actor }} · {{ new Date(record.updated_at).toLocaleString() }}</span>
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="draft={...record.values}">{{ tr('载入此版本','Load revision') }}</button>
        </div>
      </details>
      <div class="sticky bottom-2 flex flex-wrap items-center justify-end gap-2 rounded-xl bg-white p-3 shadow dark:bg-dark-800">
        <span v-if="!valid" class="mr-auto text-red-500">{{ tr('检查范围及工作位保留总数','Check ranges and reserved capacity') }}</span>
        <span v-else-if="dirty" class="mr-auto text-primary-700 dark:text-primary-300" role="status">{{ tr('待保存修改', 'Pending changes') }} · {{ changes.length }}</span>
        <span v-else class="mr-auto text-emerald-600" role="status">{{ message }}</span>
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="draft={...defaults}">{{ tr('恢复默认值','Defaults') }}</button>
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="draft={...current.values}">{{ tr('取消修改','Cancel') }}</button>
        <button class="btn btn-primary" :disabled="!valid || !dirty || saving">{{ tr('保存并立即生效','Apply now') }}</button>
      </div>
    </form>
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>
