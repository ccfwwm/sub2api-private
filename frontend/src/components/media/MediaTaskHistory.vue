<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { mediaAPI, type MediaTaskRecord, type MediaTaskQuery } from '@/api/media'
import { adminAPI } from '@/api/admin'
import { keysAPI, userGroupsAPI } from '@/api'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import { mediaPhase } from './mediaPhase'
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
const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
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
const reviewIDs = ref<string[]>([])
const filters = reactive({ review_filter: '', template: '', min_reserve: '', max_reserve: '', task_id: '', model: '', media_type: '', status: '', settlement_state: '', api_key_id: '', group_id: '', user_id: '', account_id: '' })
const groups = ref<{ value: string; label: string }[]>([])
const names = reactive({ user: '', key: '', account: '' })
const suggestions = reactive<{ user: { id: number; label: string }[]; key: { id: number; label: string }[]; account: { id: number; label: string }[] }>({ user: [], key: [], account: [] })
const storageKey = computed(() => props.admin ? 'admin-media-hidden-columns' : 'user-media-hidden-columns')
const hidden = ref<string[]>(['cost', 'margin'])
try { const saved = JSON.parse(localStorage.getItem(storageKey.value) || 'null'); if (Array.isArray(saved)) hidden.value = saved } catch { /* use defaults */ }
const showColumns = ref(false), showFilters = ref(false)
const allColumns = computed(() => [
  ...(props.admin ? [{ key: 'user', label: tr('用户','User') }, { key: 'account', label: tr('账号','Account') }] : []),
  { key: 'key', label: tr('API 密钥','API key') }, { key: 'model', label: tr('模型','Model') }, { key: 'task_id', label: tr('任务 ID','Task ID') },
  { key: 'group', label: tr('分组','Group') }, { key: 'type', label: tr('媒体类型','Media type') }, { key: 'preview', label: tr('媒体预览','Preview') }, { key: 'export', label: tr('导出','Export') },
  { key: 'status', label: tr('任务状态','Task status') }, { key: 'costs', label: tr('费用','Charge') },
  ...(props.admin ? [{ key: 'cost', label: tr('账号成本','Account cost') }, { key: 'margin', label: tr('毛利','Margin') }] : []),
  { key: 'duration', label: tr('生成耗时','Elapsed') }, { key: 'created_at', label: tr('创建时间','Created'), sortable: true },
  { key: 'actions', label: tr('操作','Actions') }
])
const reviewing = computed(() => props.admin && filters.settlement_state === 'manual_review')
const columns = computed(() => [
  ...(reviewing.value ? [{ key: 'select', label: tr('选择','Select') }] : []),
  ...allColumns.value.filter(c => !hidden.value.includes(c.key))
])
watch(reviewing, () => { reviewIDs.value = []; filters.review_filter = '' }, { flush: 'sync' })
const optionalColumns = computed(() => allColumns.value.filter(c => !['model','task_id','actions'].includes(c.key)))
const modelOptions = computed(() => [...new Set([...catalog.value, ...tasks.value.map(r => r.task.model)])])
const typeOptions = computed(() => [{ value: '', label: tr('全部类型','All types') }, ...['image','video','audio'].map(value => ({ value, label: ({image:tr('图片','Image'),video:tr('视频','Video'),audio:tr('音乐','Music')} as Record<string,string>)[value] }))])
const statusLabel = (status: string) => ({ queued:tr('待提交 / 提交中','Pending / submitting'), in_progress:tr('上游处理中','Upstream processing'), completed:tr('已完成','Completed'), failed:tr('失败','Failed'), unknown:tr('待核对','Unknown') }[status] || status)
const taskStatusLabel = (row: MediaTaskRecord) => mediaPhase(row.task.delivery_state || row.task.runtime_phase, tr) || legacyStatus(row)
const legacyStatus = (row: MediaTaskRecord) => row.task.status === 'queued' ? (({ local_pending:tr('本站待提交','Local pending'), submitting:tr('提交上游中','Submitting upstream'), upstream_accepted:tr('上游处理中','Upstream processing'), reconciling:tr('受理核对中','Reconciling acceptance') } as Record<string,string>)[row.task.submission_phase || 'local_pending'] || statusLabel(row.task.status)) : statusLabel(row.task.status)
const settlementLabel = (status: string) => ({ held:tr('预留中','Held'), pending_usage:tr('待结算','Pending usage'), settled:tr('已结算','Settled'), released:tr('已释放','Released'), manual_review:tr('人工核对','Manual review') }[status] || status)
const statusOptions = computed(() => [{ value: '', label: tr('全部状态','All statuses') }, ...['queued','in_progress','completed','failed','unknown'].map(value => ({value,label:statusLabel(value)}))])
const settlementOptions = computed(() => [{value:'',label:tr('全部账务状态','All billing states')}, ...['held','pending_usage','settled','released','manual_review'].map(value => ({value,label:settlementLabel(value)}))])
function ledgerUnits(value: string | null | undefined): bigint {
  const raw = String(value || '0').trim()
  const negative = raw.startsWith('-')
  const unsigned = negative ? raw.slice(1) : raw
  const [whole = '0', fraction = ''] = unsigned.split('.')
  const units = BigInt(whole || '0') * 100000000n + BigInt((fraction + '00000000').slice(0, 8))
  return negative ? -units : units
}
function amountText(units: bigint, trim = true) {
  const negative = units < 0n
  const absolute = negative ? -units : units
  const whole = absolute / 100000000n
  let fraction = String(absolute % 100000000n).padStart(8, '0')
  if (trim) fraction = fraction.replace(/0+$/, '')
  return `${negative ? '-' : ''}${whole}${fraction ? `.${fraction}` : ''}`
}
const money = (value: string | null | undefined) => value == null ? '—' : '$' + amountText(ledgerUnits(value))
const taskNetUnits = (row: MediaTaskRecord) => ledgerUnits(row.task.billing.accepted) + ledgerUnits(row.task.billing.settled) - ledgerUnits(row.task.billing.refunded)
const elapsed = (r: MediaTaskRecord) => r.task.completed_at ? `${Math.max(0,r.task.completed_at-r.task.created_at)} s` : ['failed','unknown'].includes(r.task.status) ? '—' : tr('进行中','In progress')
const artifactID = (row: MediaTaskRecord, key: string) => `${row.task.id}:${key}`
const iconForArtifact = (type: string): 'image' | 'music' | 'video' => type === 'image' ? 'image' : type === 'audio' ? 'music' : 'video'
const canAccessArtifact = (row: MediaTaskRecord, artifact: MediaTaskRecord['task']['data'][number]) => artifact.available && (props.admin || row.task.status === 'completed')
const appendDownload = (url: string) => `${url}${url.includes('?') ? '&' : '?'}download=1`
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
  const url = await loadArtifactLink(row, artifact)
  if (!url) return
  previewItem.value = { row, key: artifact.key, type: artifact.type, mimeType: artifact.mime_type, url }
}
async function refresh() {
  const version = ++requestVersion; loading.value = true; error.value = ''
  const query: MediaTaskQuery = { page: page.value, page_size: pageSize.value, sort_by: 'created_at', sort_order: sortOrder.value }
  for (const [key,value] of Object.entries(filters)) if (value) (query as Record<string,unknown>)[key] = key.endsWith('_id') && key !== 'task_id' ? Number(value) : value
  // The administrator usage page owns the date filter. User media history is
  // intentionally independent so the default 24-hour usage range cannot hide
  // older media tasks that still belong to the user.
  if (props.admin && props.startDate) query.start_time = new Date(props.startDate+'T00:00:00').toISOString()
  if (props.admin && props.endDate) { const end = new Date(props.endDate+'T00:00:00'); end.setDate(end.getDate()+1); query.end_time = end.toISOString() }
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
</script>

<template>
  <section data-testid="media-task-table" class="min-w-0">
    <div v-if="admin" class="flex flex-wrap items-center gap-2 p-3 text-sm">
      <button class="btn" :class="reviewing ? 'btn-primary' : 'btn-secondary'" @click="filters.settlement_state = reviewing ? '' : 'manual_review'; apply()">{{ reviewing ? tr('返回全部任务','All tasks') : tr('人工核对工作台','Manual reviews') }}</button>
      <template v-if="reviewing">
        <select v-model="filters.review_filter" class="input !w-auto" @change="apply">
          <option value="">{{ tr('全部待核对','All pending') }}</option>
          <option value="upstream">{{ tr('有上游 ID','With upstream ID') }}</option><option value="no_upstream">{{ tr('无上游 ID','No upstream ID') }}</option>
          <option value="response">{{ tr('已有结果记录','Recorded result') }}</option><option value="unconfirmed">{{ tr('未确认发送','Unconfirmed') }}</option><option value="possible">{{ tr('可能已受理','Possibly accepted') }}</option>
          <option value="available">{{ tr('有成品','Available') }}</option><option value="unavailable">{{ tr('无可用成品','No output') }}</option>
        </select>
      </template>
      <input v-model.trim="filters.template" class="input !w-40" :placeholder="tr('模板 ID','Template ID')" @change="apply" />
      <input v-model="filters.min_reserve" class="input !w-32" :placeholder="tr('最低预留','Min reserve')" @change="apply" />
      <input v-model="filters.max_reserve" class="input !w-32" :placeholder="tr('最高预留','Max reserve')" @change="apply" />
    </div>
    <MediaBatchReview v-if="reviewing" :rows="tasks" :total="total" :query="queryForPage(page,pageSize)" :selected="reviewIDs" @change="reviewIDs=$event" @done="refresh" />
    <div class="flex items-center justify-between gap-3 border-b border-gray-100 p-4 dark:border-dark-700/50 sm:hidden">
      <button class="btn btn-secondary" :aria-expanded="showFilters" @click="showFilters = !showFilters">{{ showFilters ? tr('收起筛选','Hide filters') : tr('筛选与列设置','Filters and columns') }}</button>
      <button class="btn btn-secondary" :disabled="loading" @click="refresh">{{ tr('刷新','Refresh') }}</button>
    </div>
    <div :class="showFilters ? 'flex' : 'hidden sm:flex'" class="flex-wrap items-end gap-3 border-b border-gray-100 p-4 dark:border-dark-700/50">
      <div v-if="admin" class="w-full sm:w-52"><label class="input-label">{{ tr('用户','User') }}</label><input v-model="names.user" list="media-users" class="input" :placeholder="tr('按邮箱搜索用户…','Search by email…')" @input="onSearch('user')" /><datalist id="media-users"><option v-for="s in suggestions.user" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist></div>
      <div class="w-full sm:w-52"><label class="input-label">{{ tr('API 密钥','API key') }}</label><input v-model="names.key" list="media-keys" class="input" @focus="loadKeyOptions()" :placeholder="tr('按名称搜索密钥…','Search by name…')" @input="onSearch('key')" /><datalist id="media-keys"><option v-for="s in suggestions.key" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist><button v-if="!admin && moreKeys" class="btn btn-secondary btn-sm" :disabled="keysPending" @click="loadKeyOptions(true)">{{ tr('加载更多密钥','Load more keys') }}</button></div>
      <div class="w-full sm:w-60"><label class="input-label">{{ tr('模型','Model') }}</label><input v-model="filters.model" list="media-models" class="input" @focus="loadCatalog" :placeholder="tr('全部模型','All models')" @change="apply" /><datalist id="media-models"><option v-for="model in modelOptions" :key="model" :value="model" /></datalist></div>
      <div v-if="admin" class="w-full sm:w-52"><label class="input-label">{{ tr('账号','Account') }}</label><input v-model="names.account" list="media-accounts" class="input" :placeholder="tr('按名称搜索账号…','Search accounts…')" @input="onSearch('account')" /><datalist id="media-accounts"><option v-for="s in suggestions.account" :key="s.id" :value="`${s.label} #${s.id}`" /></datalist></div>
      <div class="w-full sm:w-44"><label class="input-label">{{ tr('分组','Group') }}</label><Select v-model="filters.group_id" :options="[{value:'',label:tr('全部分组','All groups')},...groups]" searchable @change="apply" /></div>
      <div class="w-full sm:w-40"><label class="input-label">{{ tr('媒体类型','Media type') }}</label><Select v-model="filters.media_type" :options="typeOptions" @change="apply" /></div>
      <div class="w-full sm:w-40"><label class="input-label">{{ tr('任务状态','Task status') }}</label><Select v-model="filters.status" :options="statusOptions" @change="apply" /></div>
      <div class="w-full sm:w-40"><label class="input-label">{{ tr('账务状态','Billing state') }}</label><Select v-model="filters.settlement_state" :options="settlementOptions" @change="apply" /></div>
      <div class="w-full sm:w-60"><label class="input-label">{{ tr('任务 ID','Task ID') }}</label><input v-model="filters.task_id" class="input" :placeholder="tr('完整任务 ID','Exact task ID')" @change="apply" /></div>
      <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
        <button class="btn btn-secondary" :disabled="loading" @click="refresh">{{ tr('刷新','Refresh') }}</button>
        <button class="btn btn-secondary" :disabled="loading || exporting || total === 0" @click="exportTasks">{{ exporting ? tr('导出中…','Exporting…') : tr('导出筛选结果','Export filtered') }}</button>
        <button class="btn btn-secondary" @click="reset">{{ tr('重置','Reset') }}</button>
        <div class="relative"><button class="btn btn-secondary" @click="showColumns = !showColumns">{{ tr('列设置','Columns') }}</button><div v-if="showColumns" class="absolute right-0 top-full z-30 mt-2 w-48 rounded-lg border bg-white p-2 shadow-lg dark:border-dark-600 dark:bg-dark-800"><label v-for="c in optionalColumns" :key="c.key" class="flex cursor-pointer items-center gap-2 p-2 text-sm"><input type="checkbox" :checked="!hidden.includes(c.key)" @change="toggleColumn(c.key)" />{{ c.label }}</label></div></div>
      </div>
    </div>
    <p v-if="error" role="alert" class="p-4 text-sm text-red-600">{{ error }} <button class="underline" @click="refresh">{{ tr('重试','Retry') }}</button></p>
    <p v-if="userError" role="alert" class="p-3 text-sm text-red-600">{{ userError }}</p>
    <DataTable :columns="columns" :data="tasks" :loading="loading" :row-key="r => r.task.id" :expandable-actions="false" :server-side-sort="true" default-sort-key="created_at" default-sort-order="desc" @sort="handleSort">
      <template #cell-select="{ row }"><input v-if="row.task.billing.state==='manual_review'" v-model="reviewIDs" type="checkbox" :value="row.task.id" :aria-label="row.task.id" /></template>
      <template #cell-user="{ row }">
        <button v-if="admin && row.user_id" type="button" class="rounded py-1 text-left font-medium text-primary-700 hover:underline focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-300"
          aria-haspopup="dialog" :aria-busy="pendingUser === row.user_id" @click.stop="showUser(row.user_id)">
          {{ row.user_email || '#' + row.user_id }}<span v-if="pendingUser === row.user_id">…</span>
        </button>
        <span v-else>{{ row.user_email || '—' }}</span>
      </template>
      <template #cell-account="{ row }">{{ row.account_name || (row.account_id ? '#' + row.account_id : '—') }}</template>
      <template #cell-key="{ row }">{{ row.api_key_name || (row.api_key_id ? '#' + row.api_key_id : '—') }}</template>
      <template #cell-model="{ row }"><p class="font-medium">{{ row.task.model }}</p></template>
      <template #cell-task_id="{ row }"><button class="max-w-64 truncate text-xs text-gray-500 hover:text-primary-600 dark:text-dark-300 dark:hover:text-primary-400" :title="row.task.id" @click="copyID(row.task.id)">{{ copied === row.task.id ? tr('已复制','Copied') : row.task.id }}</button></template>
      <template #cell-group="{ row }"><span class="rounded bg-primary-50 px-2 py-1 text-xs text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">{{ row.group_name || (row.group_id ? '#' + row.group_id : '—') }}</span></template>
      <template #cell-type="{ row }">{{ typeOptions.find(o => o.value === row.media_type)?.label || row.media_type }}</template>
      <template #cell-preview="{ row }"><div class="flex flex-wrap items-center gap-1.5"><button v-for="artifact in row.task.data" :key="artifact.key" type="button" class="media-action media-action-preview" :disabled="!canAccessArtifact(row, artifact) || artifactBusy === artifactID(row, artifact.key)" :title="`${tr('预览','Preview')} ${artifactLabel(artifact)}`" @click="previewArtifact(row, artifact)"><Icon :name="iconForArtifact(artifact.type)" size="sm" /><span class="sr-only">{{ artifactLabel(artifact) }}</span></button><span v-if="!row.task.data.length" class="text-xs text-gray-400">—</span></div></template>
      <template #cell-export="{ row }"><div class="flex max-w-72 flex-col gap-1"><template v-for="artifact in row.task.data" :key="artifact.key"><a v-if="canAccessArtifact(row, artifact)" :href="artifactPlaybackUrl(row, artifact)" target="_blank" rel="noopener noreferrer" referrerpolicy="no-referrer" class="media-link" :title="artifactPlaybackUrl(row, artifact)"><Icon :name="iconForArtifact(artifact.type)" size="xs" /><span class="truncate">{{ tr('播放', 'Play') }} · {{ artifactLabel(artifact) }}</span></a><span v-else class="text-xs text-gray-400">{{ artifact.unavailable_reason === 'expired' ? tr('已到期','Expired') : tr('暂无链接','No link') }}</span></template><span v-if="!row.task.data.length" class="text-xs text-gray-400">—</span></div></template>
      <template #cell-status="{ row }"><span class="rounded px-2 py-1 text-xs" :class="row.task.status === 'completed' ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-400' : row.task.status === 'failed' ? 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-400' : 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400'">{{ taskStatusLabel(row) }}</span><p class="mt-2 text-xs text-gray-400">{{ settlementLabel(row.task.billing.state) }}</p></template>
      <template #cell-costs="{ row }"><span class="font-medium text-green-600 dark:text-green-400">{{ money(amountText(taskNetUnits(row), false)) }}</span><p v-if="ledgerUnits(row.task.billing.refunded) !== 0n" class="mt-1 text-xs text-gray-400">{{ tr('退款','Refund') }} {{ money(row.task.billing.refunded) }}</p></template>
      <template #cell-cost="{ row }">{{ money(row.cost_amount) }}<p class="text-xs text-gray-400">{{ row.cost_status || tr('未知','Unknown') }}</p></template>
      <template #cell-margin="{ row }">{{ money(row.margin_amount) }}</template>
      <template #cell-duration="{ row }">{{ elapsed(row) }}</template>
      <template #cell-created_at="{ row }"><span class="whitespace-nowrap text-xs">{{ new Date(row.task.created_at * 1000).toLocaleString() }}</span></template>
      <template #cell-actions="{ row }"><div v-for="artifact in row.task.data" :key="artifact.key" class="text-xs text-gray-500">
        <span v-if="artifact.unavailable_reason === 'missing_at_migration'">{{ tr('历史文件未迁移','File unavailable after migration') }}</span>
        <span v-else-if="artifact.unavailable_reason === 'expired'">{{ tr('已到期','Expired') }}</span>
        <span v-else-if="artifact.expires_at">{{ tr('下载截止','Download until') }} {{ new Date(artifact.expires_at).toLocaleString() }}</span>
      </div><button data-testid="media-task-details" class="text-sm text-primary-600 hover:underline dark:text-primary-400" @click.stop="selected = row; selectedTaskId = row.task.id">{{ tr('详情','Details') }}</button></template>
    </DataTable>
    <Pagination v-if="total > 0" :page="page" :total="total" :page-size="pageSize" show-jump @update:page="page = $event; refresh()" @update:page-size="pageSize = $event; apply()" />
    <UserBalanceHistoryModal v-if="admin" :show="!!balanceUser" :user="balanceUser" hide-actions @close="balanceUser = null" />
    <MediaTaskDetail :record="selected" :task-id="selectedTaskId" :admin="admin" @close="selected = null; selectedTaskId = ''" @updated="refresh" />
    <BaseDialog :show="Boolean(previewItem)" :title="previewItem ? `${tr('媒体预览','Media preview')} · ${previewItem.key}` : tr('媒体预览','Media preview')" width="wide" close-on-click-outside @close="previewItem = null">
      <div v-if="previewItem" class="space-y-4">
        <img v-if="previewItem.type === 'image'" :src="previewItem.url" :alt="previewItem.key" class="mx-auto max-h-[70vh] max-w-full rounded-xl object-contain" referrerpolicy="no-referrer" />
        <video v-else-if="previewItem.type === 'video'" :src="previewItem.url" controls autoplay preload="metadata" class="max-h-[70vh] w-full rounded-xl bg-black" />
        <audio v-else-if="previewItem.type === 'audio'" :src="previewItem.url" controls autoplay preload="metadata" class="w-full" />
        <div v-else class="rounded-lg border p-4 text-sm text-gray-500 dark:border-dark-600">{{ previewItem.mimeType }}</div>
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
.media-link-pending { border: 0; background: transparent; padding: 0; }
.dark .media-action { color: #93c5fd; background: #172554; }
.dark .media-link { color: #93c5fd; }
@media (prefers-reduced-motion: reduce) { .media-action, .media-link { transition: none; } }
</style>
