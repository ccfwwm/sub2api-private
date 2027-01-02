<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { mediaAPI, type MediaTaskRecord, type MediaTaskQuery } from '@/api/media'
import { adminAPI } from '@/api/admin'
import { keysAPI, userGroupsAPI } from '@/api'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import MediaTaskState from './MediaTaskState.vue'
import { amountText, ledgerUnits, netUnits } from './mediaBilling'
import { appendDownload, iconForArtifact, money, netChargeText, canAccessArtifact as mayAccess, useMediaTaskDisplay } from './mediaTaskDisplay'
import MediaTaskDetail from './MediaTaskDetail.vue'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
const UserBalanceHistoryModal = defineAsyncComponent(() => import('@/components/admin/user/UserBalanceHistoryModal.vue'))
const MediaBatchReview = defineAsyncComponent(() => import('./MediaBatchReview.vue'))
const catalog = ref<string[]>([])
let catalogPending = false
async function loadCatalog() {
  if (catalogPending || catalog.value.length) return
  catalogPending = true
  try {
    const { imagevideoModels } = await import('@/data/imagevideoDocs')
    catalog.value = imagevideoModels.map(model => model.id)
  } catch { /* Keep models from the current page available. */ }
  finally { catalogPending = false }
}

const props = withDefaults(defineProps<{ admin?: boolean; startDate?: string; endDate?: string }>(), { admin: false })
const { tr, dateTime, mediaType, fileState, statusLabel, settlementLabel, taskStatusLabel } = useMediaTaskDisplay()
const balanceUser = ref<AdminUser | null>(null)
const pendingUser = ref<number | null>(null)
const userError = ref('')
async function showUser(id: number) {
  if (!props.admin || !id || pendingUser.value === id) return
  pendingUser.value = id
  userError.value = ''
  try {
    const user = await adminAPI.users.getById(id, true)
    if (pendingUser.value === id) balanceUser.value = user
  } catch {
    if (pendingUser.value === id) userError.value = tr('无法读取用户信息，请重试。', 'Could not load user. Please try again.')
  } finally {
    if (pendingUser.value === id) pendingUser.value = null
  }
}
const tasks = ref<MediaTaskRecord[]>([]), total = ref(0), loading = ref(false), error = ref(''), copied = ref('')
const selected = ref<MediaTaskRecord | null>(null), selectedTaskId = ref(''), page = ref(1), pageSize = ref(getPersistedPageSize()), sortOrder = ref<'asc' | 'desc'>('desc')
type ArtifactLink = { url: string; expires_at: number }
type PreviewItem = { row: MediaTaskRecord; key: string; type: string; mimeType: string; url: string }
const artifactLinks = ref<Record<string, ArtifactLink>>({})
const artifactBusy = ref('')
const exporting = ref(false)
const previewItem = ref<PreviewItem | null>(null)
const previewFailed = ref(false)
const reviewIDs = ref<string[]>([])
const filters = reactive({ review_filter: '', template: '', min_reserve: '', max_reserve: '', task_id: '', model: '', media_type: '', status: '', settlement_state: '', api_key_id: '', group_id: '', user_id: '', account_id: '' })
const groups = ref<{ value: string; label: string }[]>([])
const names = reactive({ user: '', key: '', account: '' })
const suggestions = reactive<{ user: { id: number; label: string }[]; key: { id: number; label: string }[]; account: { id: number; label: string }[] }>({ user: [], key: [], account: [] })
const storageKey = computed(() => props.admin ? 'admin-media-hidden-columns' : 'user-media-hidden-columns')
const hidden = ref<string[]>(['cost', 'margin', 'duration', 'type', 'group'])
try { const saved = JSON.parse(localStorage.getItem(storageKey.value) || 'null'); if (Array.isArray(saved)) hidden.value = saved } catch { /* use defaults */ }
const showColumns = ref(false), showFilters = ref(false)
const filterCount = computed(() => Object.values(filters).filter(Boolean).length)
const additionalFilters = computed(() => [
  filters.user_id, filters.account_id, filters.api_key_id, filters.group_id, filters.settlement_state,
  filters.template, filters.min_reserve, filters.max_reserve
].filter(Boolean).length)
const allColumns = computed(() => [
  { key: 'model', label: tr('模型 / 任务 ID', 'Model / task ID') },
  ...(props.admin ? [{ key: 'user', label: tr('用户','User') }, { key: 'account', label: tr('账号','Account') }] : []),
  { key: 'key', label: tr('API 密钥','API key') },
  { key: 'group', label: tr('分组','Group') },
  { key: 'type', label: tr('媒体类型','Media type') },
  { key: 'status', label: tr('任务与交付','Task & delivery') },
  { key: 'preview', label: tr('预览','Preview') },
  { key: 'export', label: tr('打开文件','Open file') },
  { key: 'costs', label: tr('实付 / 账务','Net charge / billing') },
  ...(props.admin ? [{ key: 'cost', label: tr('账号成本','Account cost') }, { key: 'margin', label: tr('毛利','Margin') }] : []),
  { key: 'duration', label: tr('生成耗时','Elapsed') }, { key: 'created_at', label: tr('创建时间','Created'), sortable: true },
  { key: 'actions', label: tr('操作','Actions') }
])
const reviewing = computed(() => props.admin && filters.settlement_state === 'manual_review')
const columns = computed(() => {
  const visible = allColumns.value.filter(c => !hidden.value.includes(c.key))
  if (reviewing.value) visible.unshift({ key: 'select', label: tr('选择','Select') })
  // Keep both existing column preferences, grouping matching file actions on one row.
  const actions = visible.filter(c => c.key === 'preview' || c.key === 'export')
  if (actions.length) {
    visible.splice(visible.indexOf(actions[0]), actions.length, { key: 'files', label: tr('生成产物', 'Outputs') })
  }
  return visible
})
watch(reviewing, () => { reviewIDs.value = []; filters.review_filter = '' }, { flush: 'sync' })
const optionalColumns = computed(() => allColumns.value.filter(c => !['model', 'actions'].includes(c.key)))
const modelOptions = computed(() => [...new Set([...catalog.value, ...tasks.value.map(r => r.task.model)])])
const typeOptions = computed(() => [
  { value: '', label: tr('全部类型', 'All types') },
  ...['image','video','audio'].map(value => ({ value, label: mediaType(value) }))
])
const statusOptions = computed(() => [{ value: '', label: tr('全部状态','All statuses') }, ...['queued','in_progress','completed','failed','unknown'].map(value => ({value,label:statusLabel(value)}))])
const settlementOptions = computed(() => [{value:'',label:tr('全部账务状态','All billing states')}, ...['held','pending_usage','settled','released','manual_review'].map(value => ({value,label:settlementLabel(value)}))])
const taskNetUnits = (row: MediaTaskRecord) => netUnits(row.task)
const elapsed = (r: MediaTaskRecord) => r.task.completed_at ? `${Math.max(0,r.task.completed_at-r.task.created_at)} s` : ['failed','unknown'].includes(r.task.status) ? '—' : tr('进行中','In progress')
const artifactID = (row: MediaTaskRecord, key: string) => `${row.task.id}:${key}`
const canAccessArtifact = (row: MediaTaskRecord, file: MediaTaskRecord['task']['data'][number]) => mayAccess(row, file, props.admin)
const artifactLabel = (artifact: MediaTaskRecord['task']['data'][number]) => artifact.key || artifact.mime_type || artifact.type
const artifactPlaybackUrl = (row: MediaTaskRecord, artifact: MediaTaskRecord['task']['data'][number]) => artifact.url || `${window.location.origin}/media-playback/${encodeURIComponent(row.task.id)}/artifacts/${encodeURIComponent(artifact.key)}`
let requestVersion = 0, searchTimer: ReturnType<typeof setTimeout> | undefined
const searchVersions = { user: 0, key: 0, account: 0 }
async function loadArtifactLink(row: MediaTaskRecord, artifact: MediaTaskRecord['task']['data'][number]) {
  if (!canAccessArtifact(row, artifact)) return ''
  if (artifact.url) return artifact.url
  const id = artifactID(row, artifact.key), existing = artifactLinks.value[id]
  if (existing && existing.expires_at * 1000 > Date.now() + 10_000) return existing.url
  artifactBusy.value = id
  try {
    const access = await mediaAPI.artifactAccess(row.task.id, artifact.key, props.admin)
    artifactLinks.value = { ...artifactLinks.value, [id]: access }
    return access.url
  } catch (e) {
    error.value = (e as Error).message || tr('获取媒体链接失败','Failed to get media link')
    return ''
  } finally {
    if (artifactBusy.value === id) artifactBusy.value = ''
  }
}
function queryForPage(pageNumber: number, pageSizeValue: number, filterSnapshot = filters, sortSnapshot = sortOrder.value, startDate = props.startDate, endDate = props.endDate): MediaTaskQuery {
  const query: MediaTaskQuery = { page: pageNumber, page_size: pageSizeValue, sort_by: 'created_at', sort_order: sortSnapshot }
  for (const [key, value] of Object.entries(filterSnapshot)) if (value) (query as Record<string, unknown>)[key] = key.endsWith('_id') && key !== 'task_id' ? Number(value) : value
  if (props.admin && startDate) query.start_time = new Date(startDate + 'T00:00:00').toISOString()
  if (props.admin && endDate) { const end = new Date(endDate + 'T00:00:00'); end.setDate(end.getDate() + 1); query.end_time = end.toISOString() }
  return query
}

function csvCell(value: unknown) {
  let text = value == null ? '' : String(value)
  if (/^[=+\-@]/.test(text)) text = `'${text}`
  return /[",\n\r]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text
}

async function exportTasks() {
  if (exporting.value || total.value === 0) return
  exporting.value = true
  try {
    const filterSnapshot = { ...filters }, sortSnapshot = sortOrder.value, startDate = props.startDate, endDate = props.endDate
    const rows: MediaTaskRecord[] = []
    const exportPageSize = 1000
    let pages = Math.max(1, Math.ceil(total.value / exportPageSize))
    for (let exportPage = 1; exportPage <= pages; exportPage++) {
      const result = await mediaAPI.taskPage(props.admin, queryForPage(exportPage, exportPageSize, filterSnapshot, sortSnapshot, startDate, endDate))
      rows.push(...result.items)
      if (exportPage === 1) pages = Math.max(1, result.pages || Math.ceil(result.total / exportPageSize))
      if (result.items.length === 0) break
    }
    const headers = [tr('创建时间', 'Created at'), tr('API 密钥', 'API key'), tr('密钥 ID', 'API key ID'), tr('模型', 'Model'), tr('任务 ID', 'Task ID'), tr('产物序号', 'Artifact #'), tr('媒体类型', 'Media type'), tr('任务状态', 'Status'), tr('账务状态', 'Billing state'), tr('受理费', 'Accepted'), tr('结算费', 'Settled'), tr('退款', 'Refunded'), tr('任务净消费', 'Task net charge'), tr('媒体链接', 'Media URL')]
    const detailRows = rows.flatMap(row => {
      const artifacts = row.task.data.length ? row.task.data : [null]
      return artifacts.map((artifact, index) => [
        new Date(row.task.created_at * 1000).toISOString(), row.api_key_name || '', row.api_key_id || '', row.task.model, row.task.id, artifact ? index + 1 : '',
        artifact?.type || row.media_type || '', taskStatusLabel(row), row.task.billing.state || '', index === 0 ? amountText(ledgerUnits(row.task.billing.accepted), false) : '', index === 0 ? amountText(ledgerUnits(row.task.billing.settled), false) : '', index === 0 ? amountText(ledgerUnits(row.task.billing.refunded), false) : '', index === 0 ? amountText(taskNetUnits(row), false) : '', artifact && canAccessArtifact(row, artifact) ? artifactPlaybackUrl(row, artifact) : '',
      ])
    })
    const csv = [headers.map(csvCell).join(','), ...detailRows.map(row => row.map(csvCell).join(','))].join('\n')
    const blob = new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a'); link.href = url; link.download = `media_tasks_${new Date().toISOString().slice(0, 10)}.csv`; link.click(); URL.revokeObjectURL(url)
    const XLSX = await import('xlsx')
    const { saveAs } = await import('file-saver')
    const detailSheet = XLSX.utils.aoa_to_sheet([headers, ...detailRows])
    detailSheet['!cols'] = [18, 18, 12, 24, 34, 11, 13, 18, 15, 14, 14, 14, 16, 54].map(wch => ({ wch }))
    detailRows.forEach((row, index) => {
      const value = row[13]
      if (typeof value !== 'string' || !value) return
      const cell = detailSheet[XLSX.utils.encode_cell({ r: index + 1, c: 13 })]
      if (cell) cell.l = { Target: value, Tooltip: value }
    })
    const summary = new Map<string, { name: string; id: number | string; tasks: number; artifacts: number; accepted: bigint; settled: bigint; refunded: bigint; net: bigint }>()
    rows.forEach(row => {
      const key = `${row.api_key_id || 0}:${row.api_key_name || ''}`
      const current = summary.get(key) || { name: row.api_key_name || '', id: row.api_key_id || '', tasks: 0, artifacts: 0, accepted: 0n, settled: 0n, refunded: 0n, net: 0n }
      current.tasks += 1; current.artifacts += row.task.data.length
      current.accepted += ledgerUnits(row.task.billing.accepted); current.settled += ledgerUnits(row.task.billing.settled); current.refunded += ledgerUnits(row.task.billing.refunded); current.net += taskNetUnits(row)
      summary.set(key, current)
    })
    const summaryHeaders = [tr('API 密钥', 'API key'), tr('密钥 ID', 'API key ID'), tr('任务数', 'Tasks'), tr('产物数', 'Artifacts'), tr('受理费', 'Accepted'), tr('结算费', 'Settled'), tr('退款', 'Refunded'), tr('净消费', 'Net charge')]
    const summaryRows = [...summary.values()].map(item => [item.name, item.id, item.tasks, item.artifacts, Number(amountText(item.accepted, false)), Number(amountText(item.settled, false)), Number(amountText(item.refunded, false)), Number(amountText(item.net, false))])
    const summarySheet = XLSX.utils.aoa_to_sheet([summaryHeaders, ...summaryRows])
    summarySheet['!cols'] = [24, 12, 12, 12, 16, 16, 16, 16].map(wch => ({ wch }))
    const workbook = XLSX.utils.book_new(); XLSX.utils.book_append_sheet(workbook, detailSheet, tr('媒体任务', 'Media tasks')); XLSX.utils.book_append_sheet(workbook, summarySheet, tr('按密钥汇总', 'By API key'))
    saveAs(new Blob([XLSX.write(workbook, { bookType: 'xlsx', type: 'array', bookSST: false })], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }), `media_tasks_${new Date().toISOString().slice(0, 10)}.xlsx`)
  } catch (e) {
    error.value = (e as Error).message || tr('导出失败', 'Export failed')
  } finally { exporting.value = false }
}
async function previewArtifact(row: MediaTaskRecord, artifact: MediaTaskRecord['task']['data'][number]) {
  if (artifactBusy.value) return
  const version = requestVersion
  const url = await loadArtifactLink(row, artifact)
  if (!url || version !== requestVersion || selectedTaskId.value) return
  previewFailed.value = false
  previewItem.value = { row, key: artifact.key, type: artifact.type, mimeType: artifact.mime_type, url }
}
async function refresh() {
  const version = ++requestVersion; loading.value = true; error.value = ''
  // Personal history intentionally ignores the usage page's default date window.
  const query = queryForPage(page.value, pageSize.value)
  try {
    const result = await mediaAPI.taskPage(props.admin,query)
    if (version !== requestVersion) return
    tasks.value = result.items; total.value = result.total
    if (result.total > 0 && page.value > result.pages) { page.value = result.pages; await refresh(); return }
    if (selectedTaskId.value) selected.value = result.items.find(r => r.task.id === selectedTaskId.value) || selected.value
  } catch (e) { if (version === requestVersion) error.value = (e as {message?:string}).message || String(e) }
  finally { if (version === requestVersion) loading.value = false }
}
function apply() { page.value = 1; void refresh() }
function reset() {
  clearTimeout(searchTimer)
  keyRequest?.abort()
  keysPending.value = false
  moreKeys.value = 0
  if (!props.admin) suggestions.key = []
  Object.keys(filters).forEach(key => { (filters as Record<string,string>)[key] = '' })
  names.user = names.key = names.account = ''
  apply()
}
function toggleColumn(key: string) { hidden.value = hidden.value.includes(key) ? hidden.value.filter(k => k !== key) : [...hidden.value,key]; try { localStorage.setItem(storageKey.value,JSON.stringify(hidden.value)) } catch { /* storage may be disabled */ } }
async function copyID(id: string) { try { await navigator.clipboard.writeText(id); copied.value = id } catch { error.value = tr('复制失败，请手动选择任务 ID','Copy failed; select the task ID manually') } }
async function search(kind: 'user' | 'key' | 'account') {
  if (!props.admin) return
  const version = ++searchVersions[kind], query = names[kind]
  try {
    const rows = kind === 'user' ? await adminAPI.usage.searchUsers(query) : kind === 'key' ? await adminAPI.usage.searchApiKeys(filters.user_id ? Number(filters.user_id) : undefined, query) : (await adminAPI.accounts.list(1,20,{search:query})).items
    if (version === searchVersions[kind]) suggestions[kind] = rows.map((r: { id: number; name?: string; email?: string }) => ({ id:r.id,label:r.email || r.name || `#${r.id}` }))
  } catch { if (version === searchVersions[kind]) suggestions[kind] = [] }
}
let keyRequest: AbortController | undefined
const moreKeys = ref(0)
const keysPending = ref(false)
let keysQuery = ''
async function loadKeyOptions(append = false) {
  if (props.admin || keysPending.value) return
  const query = names.key.replace(/ #\d+$/, '').trim().slice(0, 100)
  if (!append && query === keysQuery && suggestions.key.length) return
  const request = new AbortController()
  keyRequest = request
  keysPending.value = true
  try {
    const result = await keysAPI.listOptions(query, append ? moreKeys.value : 0, request.signal)
    if (request.signal.aborted) return
    keysQuery = query
    const rows = result.items.map(k => ({ id: k.id, label: k.name || `#${k.id}` }))
    suggestions.key = append ? [...suggestions.key, ...rows] : rows
    moreKeys.value = result.next_before_id
    const selectedKey = rows.find(k => names.key === `${k.label} #${k.id}`)
    if (selectedKey && filters.api_key_id !== String(selectedKey.id)) {
      filters.api_key_id = String(selectedKey.id)
      apply()
    }
  } catch { /* An unavailable filter must not block task history. */ }
  finally { if (keyRequest === request) keysPending.value = false }
}
function onSearch(kind: 'user' | 'key' | 'account') {
  const key = kind === 'user' ? 'user_id' : kind === 'key' ? 'api_key_id' : 'account_id'
  const choice = suggestions[kind].find(s => names[kind] === `${s.label} #${s.id}`)
  if (!props.admin && kind === 'key') {
    clearTimeout(searchTimer)
    keyRequest?.abort()
    keysPending.value = false
    if (!choice) {
      moreKeys.value = 0
      keysQuery = ''
      suggestions.key = []
      if (/ #\d+$/.test(names.key)) void loadKeyOptions()
      else searchTimer = setTimeout(() => void loadKeyOptions(), 250)
    }
  }
  filters[key] = choice ? String(choice.id) : ''
  if (choice || !names[kind]) { apply(); return }
  if (props.admin) { clearTimeout(searchTimer); searchTimer = setTimeout(() => void search(kind),250) }
}
function handleSort(key: string, order: 'asc' | 'desc') { if (key === 'created_at') { sortOrder.value = order; apply() } }
watch(() => props.admin ? [props.startDate,props.endDate] : [], apply)
onMounted(async () => {
  void refresh()
  try {
    groups.value = (props.admin ? (await adminAPI.groups.list(1,1000)).items : await userGroupsAPI.getAvailable()).map(g => ({value:String(g.id),label:g.name}))
    if (props.admin) void search('key')
  } catch { /* historical identifiers remain searchable */ }
})
onUnmounted(() => { keyRequest?.abort(); ++requestVersion; clearTimeout(searchTimer) })
function openDetail(row: MediaTaskRecord) {
  selected.value = row
  selectedTaskId.value = row.task.id
}
function closePreview() {
  if (previewItem.value && previewFailed.value) {
    delete artifactLinks.value[artifactID(previewItem.value.row, previewItem.value.key)]
  }
  previewItem.value = null
  // The first response may have changed the server-side retention deadline.
  void refresh()
}
</script>

<template>
  <section data-testid="media-task-table" class="task-history min-w-0">
    <div class="space-y-3 border-b border-gray-100 p-3 dark:border-dark-700 sm:p-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
          <h2 class="flex items-center gap-2 text-base font-semibold text-gray-900 dark:text-gray-100">
            {{ reviewing ? tr('人工核对', 'Manual review') : tr('任务记录', 'Task history') }}
            <span v-if="!loading && !error" class="rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium tabular-nums text-gray-600 dark:bg-dark-700 dark:text-gray-200">{{ total }}</span>
          </h2>
          <button v-if="admin" class="btn btn-sm" :class="reviewing ? 'btn-primary' : 'btn-secondary'" :aria-pressed="reviewing"
            @click="filters.settlement_state = reviewing ? '' : 'manual_review'; apply()">
            {{ reviewing ? tr('返回全部任务','All tasks') : tr('人工核对工作台','Manual reviews') }}
          </button>
        </div>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-secondary btn-sm" :disabled="loading" @click="refresh">
            <Icon name="refresh" size="sm" />{{ tr('刷新','Refresh') }}
          </button>
          <button class="btn btn-secondary btn-sm" :aria-expanded="showColumns" @click="showColumns = !showColumns">
            <Icon name="grid" size="sm" />{{ tr('列设置','Columns') }}
          </button>
          <button class="btn btn-secondary btn-sm" :disabled="loading || exporting || total === 0" @click="exportTasks">
            <Icon name="download" size="sm" />{{ exporting ? tr('导出中…','Exporting…') : tr('导出筛选结果','Export filtered') }}
          </button>
        </div>
      </div>
      <div v-if="showColumns" class="flex flex-wrap gap-3 rounded-xl bg-gray-50 p-3 text-xs dark:bg-dark-700">
        <label v-for="c in optionalColumns" :key="c.key" class="flex cursor-pointer items-center gap-2">
          <input type="checkbox" :checked="!hidden.includes(c.key)" @change="toggleColumn(c.key)" />{{ c.label }}
        </label>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="inline-flex max-w-full flex-wrap gap-1 rounded-xl bg-gray-100 p-1 dark:bg-dark-900" role="group" :aria-label="tr('媒体类型','Media type')">
          <button v-for="type in typeOptions" :key="type.value" type="button" :aria-pressed="filters.media_type === type.value"
            class="flex items-center gap-1.5 rounded-lg px-2 py-2 text-xs font-medium sm:px-3"
            :class="filters.media_type === type.value ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-700 dark:text-primary-300' : 'text-gray-600 hover:text-primary-600 dark:text-gray-300'"
            @click="filters.media_type = type.value; apply()">
            <Icon v-if="type.value" :name="iconForArtifact(type.value)" size="sm" class="hidden sm:block" />{{ type.label }}
          </button>
        </div>
        <input v-model.trim="filters.task_id" class="input min-w-0 flex-[1_1_11rem]" :class="{ 'hidden sm:block': !showFilters }" :aria-label="tr('任务 ID','Task ID')" :placeholder="tr('完整任务 ID','Exact task ID')" @change="apply" />
        <div class="min-w-0 flex-[1_1_10rem]" :class="{ 'hidden sm:block': !showFilters }">
          <input v-model="filters.model" list="media-models" class="input" :aria-label="tr('模型','Model')" @focus="loadCatalog" :placeholder="tr('全部模型','All models')" @change="apply" />
          <datalist id="media-models"><option v-for="model in modelOptions" :key="model" :value="model" /></datalist>
        </div>
        <div class="min-w-0 flex-[1_1_9rem]" :class="{ 'hidden sm:block': !showFilters }"><Select v-model="filters.status" :aria-label="tr('任务状态', 'Task status')" :options="statusOptions" @change="apply" /></div>
        <button class="btn btn-secondary max-sm:ml-auto max-sm:px-3" :aria-expanded="showFilters" @click="showFilters = !showFilters">
          <Icon name="filter" size="sm" />
          <span class="sr-only sm:not-sr-only">{{ tr('更多筛选', 'More filters') }}</span>
          <span v-if="additionalFilters" class="hidden sm:inline">({{ additionalFilters }})</span>
          <span v-if="filterCount" class="sm:hidden">{{ filterCount }}</span>
        </button>
        <button v-if="filterCount || names.user || names.account || names.key" class="px-2 text-sm text-primary-700 dark:text-primary-300" @click="reset">{{ tr('重置','Reset') }}</button>
      </div>
      <div v-show="showFilters" class="more-filters grid gap-3 rounded-xl bg-gray-50 p-3 dark:bg-dark-900/60">
        <div v-if="admin" class="min-w-0"><label class="input-label">{{ tr('用户','User') }}</label><input :aria-label="tr('用户','User')" v-model="names.user" list="media-users" class="input" :placeholder="tr('按邮箱搜索用户…','Search by email…')" @input="onSearch('user')" /><datalist id="media-users"><option v-for="s in suggestions.user" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist></div>
        <div v-if="admin" class="min-w-0"><label class="input-label">{{ tr('账号','Account') }}</label><input :aria-label="tr('账号','Account')" v-model="names.account" list="media-accounts" class="input" :placeholder="tr('按名称搜索账号…','Search accounts…')" @input="onSearch('account')" /><datalist id="media-accounts"><option v-for="s in suggestions.account" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist></div>
        <div class="min-w-0"><label class="input-label">{{ tr('API 密钥','API key') }}</label><input :aria-label="tr('API 密钥','API key')" v-model="names.key" list="media-keys" class="input" @focus="loadKeyOptions()" :placeholder="tr('按名称搜索密钥…','Search by name…')" @input="onSearch('key')" /><datalist id="media-keys"><option v-for="s in suggestions.key" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist><button v-if="!admin && moreKeys" class="btn btn-secondary btn-sm" :disabled="keysPending" @click="loadKeyOptions(true)">{{ tr('加载更多密钥','Load more keys') }}</button></div>
        <div class="min-w-0"><label class="input-label">{{ tr('分组','Group') }}</label><Select :aria-label="tr('分组','Group')" v-model="filters.group_id" :options="[{value:'',label:tr('全部分组','All groups')},...groups]" searchable @change="apply" /></div>
        <div class="min-w-0"><label class="input-label">{{ tr('账务状态','Billing state') }}</label><Select :aria-label="tr('账务状态','Billing state')" v-model="filters.settlement_state" :options="settlementOptions" @change="apply" /></div>
        <label v-if="admin" class="min-w-0"><span class="input-label">{{ tr('模板 ID','Template ID') }}</span><input v-model.trim="filters.template" class="input" :placeholder="tr('模板 ID','Template ID')" @change="apply" /></label>
        <label v-if="admin" class="min-w-0"><span class="input-label">{{ tr('最低预留','Min reserve') }}</span><input v-model="filters.min_reserve" class="input" :placeholder="tr('最低预留','Min reserve')" @change="apply" /></label>
        <label v-if="admin" class="min-w-0"><span class="input-label">{{ tr('最高预留','Max reserve') }}</span><input v-model="filters.max_reserve" class="input" :placeholder="tr('最高预留','Max reserve')" @change="apply" /></label>
      </div>
      <div v-if="reviewing" class="flex flex-wrap items-center gap-3 text-sm">
        <span>{{ tr('核对条件','Review criteria') }}</span>
        <select v-model="filters.review_filter" class="input !w-auto" :aria-label="tr('核对条件','Review criteria')" @change="apply">
          <option value="">{{ tr('全部待核对','All pending') }}</option>
          <option value="upstream">{{ tr('有上游 ID','With upstream ID') }}</option><option value="no_upstream">{{ tr('无上游 ID','No upstream ID') }}</option>
          <option value="response">{{ tr('已有结果记录','Recorded result') }}</option><option value="unconfirmed">{{ tr('未确认发送','Unconfirmed') }}</option><option value="possible">{{ tr('可能已受理','Possibly accepted') }}</option>
          <option value="available">{{ tr('有成品','Available') }}</option><option value="unavailable">{{ tr('无可用成品','No output') }}</option>
        </select>
      </div>
    </div>
    <MediaBatchReview v-if="reviewing" :rows="tasks" :total="total" :query="queryForPage(page,pageSize)" :selected="reviewIDs" @change="reviewIDs=$event" @done="refresh" />
    <p v-if="error" role="alert" class="p-4 text-sm text-red-600">{{ error }} <button class="underline" @click="refresh">{{ tr('重试','Retry') }}</button></p>
    <p v-if="userError" role="alert" class="p-3 text-sm text-red-600">{{ userError }}</p>
    <DataTable :columns="columns" :data="tasks" :loading="loading" :row-key="r => r.task.id" :expandable-actions="false" :server-side-sort="true" default-sort-key="created_at" default-sort-order="desc" @sort="handleSort">

      <template #empty>
        <div class="flex flex-col items-center gap-3 text-center text-gray-500 dark:text-gray-400">
          <Icon name="inbox" size="xl" />
          <p>{{ filterCount ? tr('没有符合筛选条件的任务', 'No matching tasks') : tr('暂无媒体任务', 'No media tasks yet') }}</p>
          <button v-if="filterCount" class="btn btn-secondary btn-sm" @click="reset">{{ tr('清空筛选','Clear filters') }}</button>
        </div>
      </template>
      <template #cell-select="{ row }"><input v-if="row.task.billing.state==='manual_review'" v-model="reviewIDs" type="checkbox" :value="row.task.id" :aria-label="row.task.id" /></template>
      <template #cell-user="{ row }">
        <button v-if="admin && row.user_id" type="button" class="max-w-48 truncate rounded py-1 text-left font-medium text-primary-700 hover:underline focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-300"
          :title="row.user_email" aria-haspopup="dialog" :aria-busy="pendingUser === row.user_id" @click.stop="showUser(row.user_id)">
          {{ row.user_email || '#' + row.user_id }}<span v-if="pendingUser === row.user_id">…</span>
        </button>
        <span v-else>{{ row.user_email || '—' }}</span>
      </template>
      <template #cell-account="{ row }">
        <span class="block max-w-40 truncate" :title="row.account_name">{{ row.account_name || (row.account_id ? '#' + row.account_id : '—') }}</span>
      </template>
      <template #cell-key="{ row }">
        <span class="block max-w-40 truncate" :title="row.api_key_name">{{ row.api_key_name || (row.api_key_id ? '#' + row.api_key_id : '—') }}</span>
      </template>

      <template #cell-model="{ row }">
        <div class="flex max-w-full items-center gap-2.5">
          <div class="grid h-9 w-9 shrink-0 place-items-center rounded-xl"
            :class="row.media_type === 'video' ? 'bg-violet-50 text-violet-600 dark:bg-violet-400/10 dark:text-violet-300' :
              row.media_type === 'audio' ? 'bg-teal-50 text-teal-600 dark:bg-teal-400/10 dark:text-teal-300' : 'bg-sky-50 text-sky-600 dark:bg-sky-400/10 dark:text-sky-300'"
            :title="mediaType(row.media_type)">
            <Icon :name="iconForArtifact(row.media_type)" size="md" />
          </div>
          <div class="min-w-0 text-left">
            <button class="block max-w-48 truncate font-semibold hover:text-primary-600" :title="row.task.model" @click="openDetail(row)">{{ row.task.model }}</button>
            <button class="mt-1 flex items-center gap-1 font-mono text-xs text-gray-500 hover:text-primary-600 dark:text-gray-400" :title="row.task.id" @click="copyID(row.task.id)">
              <span class="max-w-28 truncate">{{ copied === row.task.id ? tr('已复制','Copied') : row.task.id }}</span>
              <Icon name="copy" size="xs" />
            </button>
          </div>
        </div>
      </template>
      <template #cell-group="{ row }"><span class="rounded bg-primary-50 px-2 py-1 text-xs text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">{{ row.group_name || (row.group_id ? '#' + row.group_id : '—') }}</span></template>
      <template #cell-type="{ row }">{{ typeOptions.find(o => o.value === row.media_type)?.label || row.media_type }}</template>

      <template #cell-files="{ row }">
        <div v-if="row.task.data.length" class="flex max-w-full flex-col gap-1.5">
          <div v-for="artifact in row.task.data" :key="artifact.key" class="space-y-1">
            <div v-if="canAccessArtifact(row, artifact)" class="flex items-center gap-2">
              <button v-if="!hidden.includes('preview')" type="button" class="media-action" :disabled="!!artifactBusy"
                :title="tr('预览会开始计算部分文件的留存时间', 'Preview may start the file retention period')" @click="previewArtifact(row, artifact)">
                <Icon name="eye" size="sm" /><span class="sr-only">{{ tr('预览','Preview') }} {{ artifactLabel(artifact) }}</span>
              </button>
              <a v-if="!hidden.includes('export')" :href="artifactPlaybackUrl(row, artifact)" target="_blank" rel="noopener noreferrer"
                referrerpolicy="no-referrer" class="media-link" :title="artifactPlaybackUrl(row, artifact)">
                <span class="max-w-28 truncate">{{ artifactLabel(artifact) }}</span><Icon name="externalLink" size="xs" />
              </a>
            </div>
            <span v-else class="text-xs text-gray-500 dark:text-gray-400">{{ artifact.available ? tr('待交付', 'Pending delivery') : fileState(artifact) }}</span>
            <p v-if="artifact.available && artifact.expires_at" class="text-xs text-gray-500 dark:text-gray-400">
              {{ tr('截止', 'Until') }} {{ dateTime(artifact.expires_at) }}
            </p>
          </div>
        </div>
        <span v-else class="text-gray-400">—</span>
      </template>
      <template #cell-status="{ row }"><MediaTaskState :task="row.task" class="max-w-44" /></template>
      <template #cell-costs="{ row }">
        <span class="font-semibold tabular-nums">{{ netChargeText(row.task) }}</span>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ settlementLabel(row.task.billing.state) }}</p>
        <p v-if="ledgerUnits(row.task.billing.refunded) !== 0n" class="mt-1 text-xs text-emerald-700 dark:text-emerald-300">
          {{ tr('退款','Refund') }} {{ money(row.task.billing.refunded) }}
        </p>
      </template>
      <template #cell-cost="{ row }">{{ money(row.cost_amount) }}<p class="text-xs text-gray-400">{{ row.cost_status || tr('未知','Unknown') }}</p></template>
      <template #cell-margin="{ row }">{{ money(row.margin_amount) }}</template>
      <template #cell-duration="{ row }">{{ elapsed(row) }}</template>

      <template #cell-created_at="{ row }">
        <span class="whitespace-nowrap text-xs tabular-nums text-gray-600 dark:text-gray-300">{{ dateTime(row.task.created_at * 1000) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <button data-testid="media-task-details" class="inline-flex items-center gap-1 rounded-lg bg-primary-50 px-3 py-2 text-xs font-medium text-primary-700 hover:bg-primary-100 dark:bg-primary-400/10 dark:text-primary-300"
          @click.stop="openDetail(row)">
          {{ tr('详情','Details') }}<Icon name="chevronRight" size="xs" />
        </button>
      </template>
    </DataTable>
    <Pagination v-if="total > 0" :page="page" :total="total" :page-size="pageSize" show-jump @update:page="page = $event; refresh()" @update:page-size="pageSize = $event; apply()" />
    <UserBalanceHistoryModal v-if="admin" :show="!!balanceUser" :user="balanceUser" hide-actions @close="balanceUser = null" />
    <MediaTaskDetail :record="selected" :task-id="selectedTaskId" :admin="admin" @close="selected = null; selectedTaskId = ''" @updated="refresh" />
    <BaseDialog :show="Boolean(previewItem)" :title="previewItem ? `${tr('媒体预览','Media preview')} · ${previewItem.key}` : tr('媒体预览','Media preview')" width="wide" close-on-click-outside @close="closePreview">
      <div v-if="previewItem" class="space-y-4">
        <img v-if="previewItem.type === 'image'" :src="previewItem.url" @error="previewFailed = true" :alt="previewItem.key" class="mx-auto max-h-[70vh] max-w-full rounded-xl object-contain" referrerpolicy="no-referrer" />
        <video v-else-if="previewItem.type === 'video'" :src="previewItem.url" @error="previewFailed = true" controls autoplay preload="metadata" class="max-h-[70vh] w-full rounded-xl bg-black" />
        <audio v-else-if="previewItem.type === 'audio'" :src="previewItem.url" @error="previewFailed = true" controls autoplay preload="metadata" class="w-full" />
        <div v-else class="rounded-lg border p-4 text-sm text-gray-500 dark:border-dark-600">{{ previewItem.mimeType }}</div>
        <p v-if="previewFailed" role="alert" class="text-sm text-rose-700 dark:text-rose-300">{{ tr('预览失败。关闭后请查看最新文件状态。', 'Preview failed. Close to refresh file availability.') }}</p>
        <div class="flex flex-wrap items-center justify-between gap-3 text-xs text-gray-500"><span>{{ previewItem.mimeType }}</span><a :href="appendDownload(previewItem.url)" target="_blank" rel="noopener noreferrer" referrerpolicy="no-referrer" class="btn btn-secondary">{{ tr('下载原文件','Download original') }}</a></div>
      </div>
    </BaseDialog>
  </section>
</template>

<style scoped>
.media-action,
.media-link {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  border-radius: .5rem;
  transition: transform .18s ease, color .18s ease, background-color .18s ease, box-shadow .18s ease;
}
.media-action { width: 2rem; height: 2rem; justify-content: center; color: #2563eb; background: #eff6ff; }
.media-action:hover:not(:disabled) { transform: translateY(-2px); color: #1d4ed8; box-shadow: 0 5px 14px #2563eb2b; }
.media-action:disabled { cursor: not-allowed; opacity: .35; }
.media-link { width: fit-content; max-width: 100%; color: #2563eb; font-size: .75rem; }
.media-link:hover { color: #1d4ed8; text-decoration: underline; text-underline-offset: 2px; }
.more-filters { grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr)); }
.task-history :deep(td) { @apply py-3; }
@media (max-width: 767px) {
  .task-history :deep([data-field="model"]) { @apply flex-col gap-1; }
  .task-history :deep([data-field="model"] > span) { display: none; }
  .task-history :deep([data-field="status"] > div > div) { @apply justify-end; }
  .task-history :deep([data-field="files"] > div) { @apply text-left; }
  .task-history :deep([data-field="model"] button) { max-width: 100%; }
}
.dark .media-action { color: #93c5fd; background: #172554; }
.dark .media-link { color: #93c5fd; }
@media (prefers-reduced-motion: reduce) { .media-action, .media-link { transition: none; } }
</style>
