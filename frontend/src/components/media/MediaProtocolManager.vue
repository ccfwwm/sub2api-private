<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { protocolModes, englishModes, protocolName as displayName } from './protocolDisplay'
import { useRoute } from 'vue-router'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useMediaText } from './useMediaText'
import { materialFields } from './mediaAdvice'
import MediaConversionSummary from './MediaConversionSummary.vue'
import MediaFieldAdvice from './MediaFieldAdvice.vue'
import MediaParameterRulesEditor from './MediaParameterRulesEditor.vue'
import MediaMaterialsEditor from './MediaMaterialsEditor.vue'
import MediaResponseEditor from './MediaResponseEditor.vue'
import { mediaProtocolsAPI as api, mediaPreviewTimeoutMs, type ProtocolKind } from '@/api/media-protocols'
import { mediaAPI, type MediaConfigRecord, type MediaTask, type MediaTaskReview } from '@/api/media'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp, isStepUpCancelled } from '@/composables/useStepUp'

const tr = useMediaText()
const english = computed(() => tr('zh', 'en') === 'en')
const protocolName = (row: MediaConfigRecord) => displayName(row, false, english.value)
const modeNames = computed(() => english.value ? englishModes : protocolModes)
const route = useRoute(), stepUp = useStepUp()
const kind = ref<ProtocolKind>(route.query.tab === 'bindings' ? 'bindings' : 'templates')
const templates = ref<MediaConfigRecord[]>([]), bindings = ref<MediaConfigRecord[]>([])
const search = ref(''), mediaFilter = ref(''), statusFilter = ref(''), operationFilter = ref(''), modeFilter = ref('')
const listPage = ref(1), listPageSize = 20
const listTotal = ref(0), listPages = ref(1), serverPaging = ref(false), listLoaded = ref(false)
const advancedFields = [
  { path: 'query', label: '任务查询接口', hint: '异步模式必填。配置只读轮询的 GET 方法和相对路径；{task_id} 会替换成上游返回的任务 ID。' },
  { path: 'discovery', label: '模型发现接口', hint: '只用于“发现候选模型”，不会启用模型。通常选择 GET /v1/models。' },
  { path: 'model_ids', label: '模型 ID 提取路径', hint: '填写模型列表响应里模型 ID 的 JSON 路径，例如 data[].id。' },
  { path: 'artifact_list', label: '单独的成品列表接口', hint: '仅当任务状态响应不包含成品、而上游另有只读 GET 列表接口时配置。' },
  { path: 'download_auth', label: '成品下载认证', hint: '只有下载成品需要与任务查询不同的认证时配置；密钥始终引用账号凭据。' },
  { path: 'recover', label: '超时后的只读任务恢复', hint: '按幂等 ID 查询是否已受理；这里不能配置 POST，也不会自动重提生成。' },
  { path: 'body', label: '请求体映射', hint: '将统一参数重组为上游请求体；普通字段直接保留，特殊字段用 $input 或 $variable 引用。' },
  { path: 'operation_submit', label: '操作专属提交接口', hint: '仅当同一模板中的不同操作使用不同提交路径或编码时填写。' }
]
function toggleOption(path: string, option: string, checked: boolean) {
  const current = (field(path) as string[] | undefined) || []
  set(path, checked ? [...new Set([...current, option])] : current.filter(item => item !== option))
}
function statusLabel(status: string) { return ({ enabled: tr('已发布','Published'), draft: tr('草稿','Draft'), disabled: tr('已停用','Disabled'), archived: tr('已归档','Archived') } as Record<string, string>)[status] || status || '未知' }
function statusClasses(status: string) {
  return ({
    enabled: 'bg-green-50 text-green-700 dark:bg-green-950 dark:text-green-300',
    draft: 'bg-amber-50 text-amber-700 dark:bg-amber-950 dark:text-amber-300',
    disabled: 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300',
    archived: 'bg-red-50 text-red-700 dark:bg-red-950 dark:text-red-300',
  } as Record<string, string>)[status] || 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}
const selected = ref<MediaConfigRecord | null>(null)
const json = ref(''), mode = ref('form'), busy = ref(false), error = ref(''), notice = ref(''), result = ref<unknown>()
const conflict = ref(false)
const deleting = ref(false), bulkModels = ref('')
const previewInput = ref('{"model":"preview","prompt":"参考素材测试","seconds":5,"images":[]}')
const previewStage = ref<'idle' | 'preparing' | 'sending' | 'ready' | 'failed'>('idle'), previewBytes = ref(0)
const previewTimeoutMs = ref(30000)
const previewReady = ref(false)
const sample = ref('{}'), online = ref(false), operation = ref('video'), upstreamModel = ref('preview')
const previewKeyID = ref(''), previewAccountID = ref('')
const effectiveGroup=ref(String(route.query.group_id || '')), effectiveResult=ref<unknown>()
const keyID = ref(''), paid = ref(false), discoveryAccount = ref(''), discoveryGroup = ref('')
const paidTask = ref<MediaTask | null>(null), paidTaskReview = ref<MediaTaskReview | null>(null), paidTaskError = ref(''), paidTaskLoading = ref(false)
const paidArtifactAccess = ref<Record<string, { url: string; expires_at: number }>>({}), paidArtifactErrors = ref<Record<string, string>>({}), paidArtifactLoading = ref('')
const paidSubmitState = ref<'idle' | 'sending' | 'uncertain' | 'rejected'>('idle'), paidRequestBytes = ref(0)
const paidRecoveryBody = ref<Record<string, unknown> | null>(null)
let paidTaskTimer: ReturnType<typeof setTimeout> | undefined
let paidTaskGeneration = 0
// Retain the key after a timeout: clicking again cannot create another paid task.
const testKey = ref(crypto.randomUUID())
const draft = computed<Record<string, unknown> | null>(() => { try { const value = JSON.parse(json.value); return value && !Array.isArray(value) && typeof value === 'object' ? value : null } catch { return null } })
const savedJSON = ref('')
const editorOpen = ref(false)
const closePrompt = ref(false)
const deleteRow = ref<MediaConfigRecord | null>(null)
function stableValue(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(stableValue)
  if (value && typeof value === 'object') {
    return Object.fromEntries(Object.entries(value as Record<string, unknown>).sort(([a], [b]) => a.localeCompare(b)).map(([key, item]) => [key, stableValue(item)]))
  }
  return value
}
function stableJSON(value: unknown): string {
  return JSON.stringify(stableValue(value))
}
const draftSnapshot = computed(() => draft.value ? stableJSON(draft.value) : '')
const dirty = computed(() => editorOpen.value && (draft.value ? draftSnapshot.value !== savedJSON.value : json.value.trim() !== savedJSON.value))
const mediaNames = computed<Record<string, string>>(() => ({ image: tr('图片','Image'), video: tr('视频','Video'), audio: tr('音频','Audio') }))
const Diagnostics = defineAsyncComponent(() => import('./MediaDiagnostics.vue'))
const testRow = ref<MediaConfigRecord | null>(null)
const duplicate = ref<MediaConfigRecord | null>(null)
const duplicateName = ref('')
const category = ref('regular')
const pinned = ref(true)
const previewMode = ref<'draft' | 'effective'>('draft')
let previewRevision = 0
watch([pinned, previewAccountID, previewInput, operation, keyID, json], () => { paid.value = false })
watch([previewInput, previewKeyID, previewAccountID, operation, upstreamModel, json, online, sample], () => {
  previewRevision++
  previewReady.value = false
  previewStage.value = 'idle'
  result.value = undefined
})
async function duplicateTemplate() {
  if (!duplicate.value || !duplicateName.value.trim()) return
  const id = 'custom-' + crypto.randomUUID()
  const config: Record<string,unknown> = { ...duplicate.value.config, id, name: duplicateName.value.trim() }
  for (const key of ['version','status','builtin_revision','account_id','group_id','api_key','credentials']) delete config[key]
  await api.import('templates', { id, config, expected_version: 0, publish: false })
  duplicate.value = null
  notice.value = '已创建独立草稿，发布前不能用于新的模型绑定。'
  await refresh()
}
async function toggleTemplate(row: MediaConfigRecord) {
  const enabled = row.status === 'disabled'
  if (!window.confirm((enabled ? '启用' : '停用') + '「' + protocolName(row) + '」？保留模型绑定和历史任务，仅影响新请求。')) return
  await api.updateTemplate({ id: row.id, expected_version: row.version, expected_config: row.config, enabled })
  await refresh()
}
function mediaLabel(row: MediaConfigRecord) {
  const types = row.config.media_types
  return Array.isArray(types) ? types.map(type => mediaNames.value[type] || type).join(' / ') : '—'
}
function forceCloseEditor() {
  editorOpen.value = false
  closePrompt.value = false
  selected.value = null; json.value = ''; savedJSON.value = ''; error.value = ''; notice.value = ''
  deleting.value = false; conflict.value = false; mode.value = 'form'
  result.value = undefined; previewStage.value = 'idle'; previewReady.value = false; previewKeyID.value = ''
  if (!paidTaskPending.value && paidSubmitState.value !== 'uncertain') { newTest(); keyID.value = '' }
}
function closeEditor() {
  if (busy.value) return
  if (!dirty.value) {
    forceCloseEditor()
    return
  }
  closePrompt.value = true
}
async function saveAndClose() {
  await action(save, true)
}
const accountFilter = ref(String(route.query.account_id || '')), groupFilter = ref(String(route.query.group_id || ''))
const rows = computed(() => kind.value === 'templates' ? templates.value : bindings.value.filter(row => (!accountFilter.value || String(row.config.account_id) === accountFilter.value || (groupFilter.value && !Number(row.config.account_id))) && (!groupFilter.value || String(row.config.group_id) === groupFilter.value)))
const visibleRows = computed(() => {
  const base = rows.value
  if (serverPaging.value) return base
  const query = search.value.trim().toLowerCase()
  return base.filter(row => {
    const config = row.config as Record<string, unknown>
    const mediaTypes = Array.isArray(config.media_types) ? config.media_types.map(String) : []
    const operations = Array.isArray(config.operations) ? config.operations.map(String) : []
    return (!query || `${row.id} ${String(config.name || config.model || '')}`.toLowerCase().includes(query)) &&
      (!mediaFilter.value || mediaTypes.includes(mediaFilter.value)) &&
      (!statusFilter.value || row.status === statusFilter.value) &&
      (!operationFilter.value || operations.includes(operationFilter.value)) &&
      (!modeFilter.value || String(config.mode || '') === modeFilter.value)
  })
})
const pagedRows = computed(() => serverPaging.value ? visibleRows.value : visibleRows.value.slice((listPage.value - 1) * listPageSize, listPage.value * listPageSize))
watch(() => route.query.account_id, value => { accountFilter.value = String(value || '') })
watch(() => route.query.group_id, value => { groupFilter.value = String(value || ''); effectiveGroup.value = String(value || '') })
watch([kind, category, search, mediaFilter, statusFilter, operationFilter, modeFilter, accountFilter, groupFilter], () => {
  listPage.value = 1
  if (listLoaded.value) void refresh()
})
watch(listPage, (value, previous) => {
  if (listLoaded.value && value !== previous) void refresh()
})
const publishedTemplates = computed(() => templates.value.filter(row => row.published_version))
const paidTaskStage = computed(() => {
  if (!paidTask.value) return ''
  if (paidTask.value.status === 'completed') return '生成已完成'
  if (paidTask.value.status === 'failed') return '生成失败'
  if (paidTask.value.status === 'unknown') return '上游受理结果待核对'
  return ({ local_pending: '本站已受理，等待后台提交上游', submitting: '本站正在提交上游', upstream_accepted: '上游已受理，正在生成', reconciling: '正在核对上游是否已受理' } as Record<string, string>)[paidTask.value.submission_phase || ''] || (paidTask.value.status === 'queued' ? '本站任务排队中' : '任务处理中')
})
const paidTaskBilling = computed(() => {
  const bill = paidTask.value?.billing
  return bill ? `账单 ${bill.state} · 预留 ${bill.reserved} · 已接受 ${bill.accepted} · 已结算 ${bill.settled} · 已释放 ${bill.released}` : ''
})
// An unknown task is still financially unresolved; keep the operator on its
// original task instead of enabling a second paid generation.
const paidTaskPending = computed(() => !!paidTask.value && !['completed', 'failed'].includes(paidTask.value.status))
const previewSummary = computed(() => {
  if (!previewReady.value || !result.value || typeof result.value !== 'object') return ''
  const row = result.value as Record<string, unknown>
  const receipt = row.request && typeof row.request === 'object' ? row.request as Record<string, unknown> : {}
  const refs = receipt.references && typeof receipt.references === 'object' ? Object.entries(receipt.references as Record<string, unknown>).map(([kind, count]) => `${kind} ${count}`).join('、') : ''
  const route = typeof receipt.path === 'string' ? `映射接口 ${String(receipt.method || 'POST')} ${receipt.path}` : (row.mode === 'effective' ? '已解析实际绑定' : '已完成模板映射')
  return [`免费检查完成 · ${route}`, refs ? `素材：${refs}` : '', '未调用生成接口 · 未创建任务 · 未扣费'].filter(Boolean).join(' · ')
})
function field(path: string): unknown { return path.split('.').reduce<unknown>((value, key) => (value as Record<string, unknown> | undefined)?.[key], draft.value) }
function set(path: string, value: unknown) {
  if (!draft.value) return
  const object = JSON.parse(json.value) as Record<string, unknown>, parts = path.split('.'); let target = object
  for (const part of parts.slice(0, -1)) { target[part] ??= {}; target = target[part] as Record<string, unknown> }
  target[parts.at(-1)!] = value; json.value = JSON.stringify(object, null, 2)
}
function textField(path: string, event: Event) {
  const input = event.target as HTMLInputElement | HTMLTextAreaElement
  const start = input.selectionStart, end = input.selectionEnd
  set(path, input.value)
  void nextTick(() => input.setSelectionRange(start, end))
}
const value = (event: Event) => (event.target as HTMLInputElement).value
function jsonField(path: string, event: Event) { try { set(path, JSON.parse(value(event))); error.value = '' } catch { error.value = `${path} 需要有效 JSON` } }
async function action(run: () => Promise<void>, mutation = false) {
  busy.value = true; error.value = ''; notice.value = ''
  try { if (mutation) await stepUp.run(run); else await run() } catch (cause) {
    if (!isStepUpCancelled(cause)) {
      const failure = cause as { status?: number; response?: { status?: number }; message?: string }
      const status = failure.response?.status || failure.status
      conflict.value = status === 409 || String(failure.message || '').includes('version_conflict')
      error.value = conflict.value ? '模板已被其他修改覆盖。请刷新原模板，或将当前草稿另存为副本。' : failure.message || String(cause)
    }
  } finally { busy.value = false }
}
async function fetchPage(kindName: ProtocolKind, params: Record<string, string | number | undefined>) {
  if (typeof api.listPage === 'function') return api.listPage(kindName, params)
  const items = await api.list(kindName)
  return { items, total: items.length, page: 1, page_size: items.length || listPageSize, pages: 1 }
}
let listGeneration = 0
async function refresh() {
  const generation = ++listGeneration
  const common = {
    q: search.value.trim() || undefined,
    status: statusFilter.value || undefined,
    media_type: mediaFilter.value || undefined,
    operation: operationFilter.value || undefined,
    mode: modeFilter.value || undefined,
    account_id: kind.value === 'bindings' ? accountFilter.value || undefined : undefined,
    group_id: kind.value === 'bindings' ? groupFilter.value || undefined : undefined
  }
  const templateParams = kind.value === 'templates'
    ? { ...common, category: category.value, page: listPage.value, page_size: listPageSize }
    : { page: 1, page_size: 100, status: 'enabled' }
  const bindingParams = kind.value === 'bindings'
    ? { ...common, page: listPage.value, page_size: listPageSize }
    : { page: 1, page_size: 1 }
  const results = await Promise.allSettled([fetchPage('templates', templateParams), fetchPage('bindings', bindingParams)])
  if (generation !== listGeneration) return
  const failures: string[] = []
  if (results[0].status === 'fulfilled') templates.value = results[0].value.items.filter(row => row.status !== 'archived'); else failures.push('模板：' + String(results[0].reason?.message || results[0].reason))
  if (results[1].status === 'fulfilled') bindings.value = results[1].value.items; else failures.push('绑定：' + String(results[1].reason?.message || results[1].reason))
  const current = kind.value === 'templates' ? results[0] : results[1]
  if (current.status === 'fulfilled') {
    serverPaging.value = typeof api.listPage === 'function'
    listTotal.value = serverPaging.value ? current.value.total : visibleRows.value.length
    listPages.value = serverPaging.value ? Math.max(1, current.value.pages) : Math.max(1, Math.ceil(visibleRows.value.length / listPageSize))
    if (listPage.value > listPages.value) listPage.value = listPages.value
  }
  error.value = failures.join('；')
  listLoaded.value = true
}
async function select(row: MediaConfigRecord) { editorOpen.value = true; closePrompt.value = false; selected.value = row; const object = { ...row.config }; delete object.version; delete object.status; delete object.builtin_revision; json.value = JSON.stringify(object, null, 2); savedJSON.value = stableJSON(object); deleting.value = false; conflict.value = false }
async function selectRow(row: MediaConfigRecord) {
  if (dirty.value && !window.confirm('当前有未保存修改，切换模板会丢失这些修改。继续吗？')) return
  await select(row)
}
function create() {
  editorOpen.value = true
  selected.value = null; deleting.value = false; mode.value = 'form'; error.value = ''; notice.value = ''; conflict.value = false
  const object = kind.value === 'templates' ? { id: `custom-${crypto.randomUUID()}`, name: '自定义协议模板', description: '', schema_version: 1, media_types: ['video'], operations: ['video'], mode: 'async', auth: { mode: 'bearer' }, submit: { method: 'POST', path: '/v1/videos', encoding: 'json' }, query: { method: 'GET', path: '/v1/videos/{task_id}' }, response: { task_id: ['id'], status: ['status'], states: { queued: 'in_progress', completed: 'completed', failed: 'failed' }, urls: ['url'] }, poll_seconds: 10, materials: [], rules: [] } : { id: `binding-${crypto.randomUUID()}`, group_id: Number(groupFilter.value || 0), account_id: Number(accountFilter.value || 0), model: '', upstream_model: '', rules: [] }
  json.value = JSON.stringify(object, null, 2)
  savedJSON.value = stableJSON(object)
  closePrompt.value = false
}
function leaveGuard(event: BeforeUnloadEvent) { if (!dirty.value) return; event.preventDefault(); event.returnValue = '' }
onMounted(() => window.addEventListener('beforeunload', leaveGuard))
onBeforeUnmount(() => { paidTaskGeneration++; if (paidTaskTimer) clearTimeout(paidTaskTimer); window.removeEventListener('beforeunload', leaveGuard) })
function newTest() { if (paidTaskPending.value || paidSubmitState.value === 'sending') return; if (paidTaskTimer) clearTimeout(paidTaskTimer); paidTask.value=null; paidTaskReview.value=null; paidTaskError.value=''; paidArtifactAccess.value={}; paidArtifactErrors.value={}; paidRecoveryBody.value=null; paidSubmitState.value='idle'; testKey.value=crypto.randomUUID();paid.value=false }
function schedulePaidTaskRefresh(id: string) {
  if (paidTaskTimer) clearTimeout(paidTaskTimer)
  if (!paidTaskPending.value || paidTask.value?.id !== id) return
  paidTaskTimer = setTimeout(() => { void refreshPaidTask(id) }, 3000)
}
async function refreshPaidTask(id = paidTask.value?.id) {
  if (!id) return
  const version = paidTaskGeneration
  paidTaskLoading.value = true; paidTaskError.value = ''
  try {
    const review = await mediaAPI.detail(id)
    if (version !== paidTaskGeneration || paidTask.value?.id !== id) return
    paidTaskReview.value = review
    paidTask.value = review.record.task
  } catch (cause) { if (version === paidTaskGeneration) paidTaskError.value = (cause as Error).message || String(cause) }
  finally { if (version === paidTaskGeneration) { paidTaskLoading.value = false; schedulePaidTaskRefresh(id) } }
}
async function loadPaidArtifact(artifact: MediaTask['data'][number]) {
  const id = paidTask.value?.id
  if (!id || !artifact.available) return
  paidArtifactLoading.value = artifact.key
  paidArtifactErrors.value = { ...paidArtifactErrors.value, [artifact.key]: '' }
  try { paidArtifactAccess.value = { ...paidArtifactAccess.value, [artifact.key]: await mediaAPI.artifactAccess(id, artifact.key, true) } }
  catch (cause) { paidArtifactErrors.value = { ...paidArtifactErrors.value, [artifact.key]: (cause as Error).message || String(cause) } }
  finally { paidArtifactLoading.value = '' }
}
async function sendPaidTest(body: Record<string, unknown>) {
  const version = ++paidTaskGeneration
  paidSubmitState.value = 'sending'; paidTaskError.value = ''
  try {
    const task = await api.test(body, testKey.value) as MediaTask
    if (version !== paidTaskGeneration) return
    if (!task?.id) throw new Error('响应中没有任务 ID；保留当前幂等 ID，再点“恢复 / 查询原任务”，不要新建请求。')
    paidTask.value = task
    paidTaskReview.value = null
    paidSubmitState.value = 'idle'
    await refreshPaidTask(task.id)
  } catch (cause) {
    if (version === paidTaskGeneration) {
      const message = (cause as Error).message || String(cause)
      const failure = cause as { response?: { status?: number }; status?: number }
      const status = failure.response?.status || failure.status
      const definiteRejection = typeof status === 'number' && status >= 400 && status < 500 && status !== 408 && status !== 409
      paidSubmitState.value = definiteRejection ? 'rejected' : 'uncertain'
      paidTaskError.value = definiteRejection
        ? `本站拒绝了提交（HTTP ${status}）：${message}。没有返回任务 ID；修正问题后请明确开始新的测试。`
        : `本站受理结果尚未确认：${message}。已保留幂等 ID 和原请求内容；使用“恢复 / 查询原任务”安全重试同一请求，不会创建第二个任务。`
    }
    throw cause
  }
}
async function submitPaidTest() {
  if (!paid.value) throw new Error('请先确认本次真实生成可能收费。')
  if (!keyID.value.trim()) throw new Error('请输入中转 API Key。')
  if (paidTask.value) throw new Error('当前测试已经创建任务；请查询原任务或明确开始另一次测试。')
  if (pinned.value && !(Number(previewAccountID.value) > 0)) throw new Error('请输入指定账号 ID，或切换至正常路由。')
  if (!selected.value?.published_version || selected.value.status !== 'enabled' || dirty.value) throw new Error('请先保存并发布模板，再使用已发布版本测试。')
  const body = { ...(pinned.value ? { account_id: Number(previewAccountID.value) } : {}), template_id: selected.value.id, api_key: keyID.value.trim(), operation: operation.value, request: JSON.parse(previewInput.value), confirm_paid_submission: true }
  paidRequestBytes.value = new TextEncoder().encode(JSON.stringify(body)).byteLength
  paidRecoveryBody.value = body
  paidArtifactAccess.value = {}; paidArtifactErrors.value = {}
  await sendPaidTest(body)
}
async function recoverPaidTest() {
  if (!paidRecoveryBody.value) throw new Error('没有可恢复的原请求，请先提交一次真实测试。')
  await sendPaidTest(paidRecoveryBody.value)
}
function copy() {
  if (!draft.value) return
  const object: Record<string, unknown> = { ...draft.value, id: `custom-${crypto.randomUUID()}`, name: `${draft.value.name || '协议模板'}（副本）` }
  delete object.version; delete object.status
  selected.value = null; deleting.value = false; conflict.value = false; json.value = JSON.stringify(object, null, 2); savedJSON.value = ''
  closePrompt.value = false
  notice.value = '已复制为新模板，可修改名称和介绍后保存。'
}
async function save() {
  if (!draft.value) throw new Error('请输入有效的配置 JSON')
  const id = String(draft.value.id || '').trim()
  if (!id) throw new Error('请填写模板 ID')
  const existing = selected.value?.id === id ? selected.value : null
  if (kind.value === 'templates') {
    await api.updateTemplate({ id, expected_version: existing?.version || 0, expected_config: existing?.config, config: draft.value })
  } else {
    await api.save(kind.value, { id, expected_version: existing?.version || 0, config: draft.value, publish: true })
  }
  await refresh()
  // A successful save is a completed workflow. Close the editor and leave the
  // list as the single source of truth so the next edit starts from server data.
  editorOpen.value = false
  closePrompt.value = false
  selected.value = null
  json.value = ''
  savedJSON.value = ''
  deleting.value = false
  conflict.value = false
  mode.value = 'form'
  result.value = undefined
  previewStage.value = 'idle'
  previewReady.value = false
  previewKeyID.value = ''
  notice.value = '已保存，绑定模型使用当前模板。'
}
async function refreshConflict() {
  conflict.value = false
  const row = (await api.list(kind.value)).find(item => item.id === selected.value?.id)
  if (!row) throw new Error('原模板已不存在，请将当前内容另存为副本。')
  await select(row)
  notice.value = '已刷新原模板，当前草稿已丢弃。'
}
async function remove() {
  if (!selected.value) return
  if (kind.value === 'templates') await api.updateTemplate({id:selected.value.id,expected_version:selected.value.version,expected_config:selected.value.config,delete:true})
  else await api.archive(kind.value,selected.value.id,selected.value.version)
  editorOpen.value = false; selected.value = null; json.value = ''; savedJSON.value = ''; deleting.value = false
  await refresh(); notice.value = '已删除。'
}
async function removeRow(row: MediaConfigRecord) {
  if (kind.value === 'templates') {
    await api.updateTemplate({ id: row.id, expected_version: row.version, expected_config: row.config, delete: true })
  } else {
    await api.archive(kind.value, row.id, row.version)
  }
  deleteRow.value = null
  await refresh()
  notice.value = '已删除。'
}
async function download() {
  if (!draft.value) return
  const object = { ...draft.value }; delete object.version; delete object.status; delete object.builtin_revision
  const url = URL.createObjectURL(new Blob([JSON.stringify(object, null, 2)], { type: 'application/json' }))
  const link = document.createElement('a'); link.href = url; link.download = `${object.id}.json`; link.click(); URL.revokeObjectURL(url)
}
async function upload(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]; if (!file) return
  const imported = JSON.parse(await file.text()), object = imported.versions?.[0]?.config ?? imported
  if (!object || typeof object !== 'object' || !object.id) throw new Error('无效的模板或绑定文件')
  editorOpen.value = true; mode.value = 'form'
  const importedObject = { ...object, id: `${object.id}-import-${Date.now()}` }
  json.value = JSON.stringify(importedObject, null, 2); savedJSON.value = stableJSON(importedObject); selected.value = null; deleting.value = false
}
async function preview(effective = false) {
  previewStage.value = 'preparing'; previewBytes.value = 0; previewReady.value = false
  try {
    const request = JSON.parse(previewInput.value)
    let payload: Record<string, unknown>
    if (effective) {
      if (!previewKeyID.value.trim()) throw new Error('请输入中转 API Key')
      payload = { mode: 'effective', api_key: previewKeyID.value.trim(), ...(previewAccountID.value ? { account_id: Number(previewAccountID.value) } : {}), operation: operation.value, request, sample_response: JSON.parse(sample.value), measure_media: online.value }
    } else {
      payload = { template: draft.value, operation: operation.value, upstream_model: upstreamModel.value, model: request.model || 'preview', request, rules: [], sample_response: JSON.parse(sample.value), measure_media: online.value }
    }
    previewBytes.value = new TextEncoder().encode(JSON.stringify(payload)).byteLength
    previewTimeoutMs.value = mediaPreviewTimeoutMs(payload)
    previewStage.value = 'sending'
    try {
      const revision = previewRevision
      const data = await api.preview(payload)
      if (revision !== previewRevision) return
      previewMode.value = effective ? 'effective' : 'draft'
      result.value = data
      previewStage.value = 'ready'
      previewReady.value = true
    } catch (cause) {
      const failure = cause as { message?: string; code?: string; response?: unknown }
      const message = failure.message || String(cause)
      const timeout = ['ECONNABORTED', 'ETIMEDOUT'].includes(failure.code || '') || /timeout|timed out/i.test(message)
      const disconnected = !failure.response && /network error|failed to fetch|network request failed/i.test(message)
      previewStage.value = 'failed'
      throw new Error(timeout || disconnected
        ? `免费预览${timeout ? '超时' : '连接失败'}。大素材上传或网络延迟可能导致请求未完成；本次没有创建生成任务、没有扣费，可以安全重试。`
        : `免费预览失败：${message}。本次没有创建生成任务、没有扣费；修正输入后可以重新预览。`)
    }
  } catch (cause) {
    previewStage.value = 'failed'
    throw cause
  }
}
function bindTemplate(id: string) { const row = templates.value.find(item => item.id === id); set('template', row ? { id, version: row.published_version } : null) }
async function bulkBind() {
  if (!draft.value) return
  const done: string[] = []
  for (const model of [...new Set(bulkModels.value.split(/[,，\n]/).map(v => v.trim()).filter(Boolean))]) {
    const config = { ...draft.value, id: `binding-${crypto.randomUUID()}`, model, upstream_model: model }
    try {await api.save('bindings', { id: config.id, expected_version: 0, config, publish: true }); done.push(model)} catch(e) {result.value={published_models:done,failed_model:model,error:(e as Error).message};await refresh();throw e}
  }
  result.value = { published_models: done }; await refresh()
}
onMounted(() => action(refresh))
</script>

<template>
  <section class="card protocol-workspace space-y-4 border-t-2 border-t-primary-400 p-3 sm:p-5" aria-label="管理员协议模板">
    <header class="flex flex-wrap items-start justify-between gap-3"><div><h2 class="text-lg font-semibold">{{ kind === 'bindings' ? tr('媒体能力 / 模型绑定', 'Model bindings') : tr('协议模板', 'Protocol templates') }}</h2><p class="mt-1 text-sm text-gray-500">{{ kind === 'bindings' ? '查看分组和账号的有效绑定、模板与请求能力；账号模型页负责日常绑定和启用。' : tr('管理请求协议、素材映射与任务响应。模型绑定在“账号模型”中完成。', 'Define requests, material mapping and response parsing. Bind templates in Accounts and models.') }}</p></div><div class="flex gap-2"><button class="btn btn-primary" @click="create"><Icon name="plus" size="sm" />{{ tr('新建', 'New') }}</button><label class="btn btn-secondary cursor-pointer focus-within:ring-2 focus-within:ring-primary-500">{{ tr('导入', 'Import') }}<input type="file" accept="application/json,.json" class="sr-only" @change="action(() => upload($event))" /></label><button class="btn btn-secondary" :title="kind === 'bindings' ? '刷新绑定' : '刷新模板'" :aria-label="kind === 'bindings' ? '刷新绑定' : '刷新模板'" :disabled="busy" @click="action(refresh)"><Icon name="refresh" size="sm" /></button></div></header>
    <div v-if="kind === 'bindings'" class="flex flex-wrap items-end gap-3"><label class="text-sm">账号筛选<input v-model="accountFilter" type="number" min="1" class="input block" aria-label="绑定账号筛选" /></label><label class="text-sm">分组筛选<input v-model="groupFilter" type="number" min="1" class="input block" /></label><RouterLink v-if="accountFilter" class="text-sm text-primary-600" :to="{path:'/admin/media',query:{tab:'accounts',account_id:accountFilter}}">编辑账号 #{{ accountFilter }} 的模型</RouterLink></div>
    <p v-if="!editorOpen && error" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-950">{{ error }}</p><p v-if="!editorOpen && notice" role="status" class="rounded-lg bg-primary-50 p-3 text-sm text-primary-700 dark:bg-primary-950">{{ notice }}</p>
    <details v-if="kind === 'bindings'"><summary>查看分组实际继承配置</summary><input v-model="effectiveGroup" type="number" class="input" placeholder="分组 ID" /><button class="btn btn-secondary" @click="action(async()=>{effectiveResult=await api.effective(Number(effectiveGroup))})">解析当前绑定</button><pre class="max-h-96 overflow-auto text-xs">{{JSON.stringify(effectiveResult,null,2)}}</pre></details>
    <div class="min-w-0 space-y-4" data-testid="protocol-list">
      <label v-if="kind === 'templates'" class="flex flex-wrap items-center gap-2 text-sm">{{ tr('模板分类', 'Category') }}
        <select v-model="category" class="input !w-auto" aria-label="模板分类"><option value="regular">{{ tr('业务模板', 'Business templates') }}</option><option value="test">{{ tr('测试与验收', 'Testing') }}</option><option value="">{{ tr('全部模板', 'All templates') }}</option></select>
        <span class="text-xs text-gray-500">{{ tr('同步：直接返回结果 · 异步：受理后轮询', 'Sync · Direct response / Async · Poll after acceptance') }}</span>
      </label>
      <aside class="min-w-0 space-y-3">
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4 xl:grid-cols-[minmax(14rem,2fr)_repeat(4,minmax(0,1fr))]">
          <label class="col-span-full xl:col-span-1"><input v-model="search" type="search" class="input" aria-label="搜索模板" :placeholder="tr('搜索名称或 ID','Search by name or ID')" /></label>
          <select v-model="mediaFilter" class="input w-full" aria-label="模板媒体类型"><option value="">{{ tr('全部类型', 'All types') }}</option><option value="image">{{ tr('图片', 'Image') }}</option><option value="video">{{ tr('视频', 'Video') }}</option><option value="audio">{{ tr('音频', 'Audio') }}</option></select>
          <select v-model="statusFilter" class="input w-full" aria-label="协议状态"><option value="">{{ tr('全部状态', 'All statuses') }}</option><option value="enabled">{{ tr('已发布', 'Published') }}</option><option value="draft">{{ tr('草稿', 'Draft') }}</option><option value="disabled">{{ tr('已停用', 'Disabled') }}</option></select>
          <select v-model="operationFilter" class="input w-full" aria-label="协议操作"><option value="">{{ tr('全部操作', 'All operations') }}</option><option value="image">image</option><option value="image_edit">image_edit</option><option value="video">video</option><option value="audio">audio</option><option value="speech">speech</option><option value="chat_music">chat_music</option></select>
          <select v-if="kind === 'templates'" v-model="modeFilter" class="input w-full" aria-label="响应模式"><option value="">{{ tr('全部响应模式', 'All modes') }}</option><option value="async">{{ tr('异步轮询', 'Polling') }}</option><option value="sync_json">{{ tr('同步 JSON', 'Sync JSON') }}</option><option value="sync_binary">{{ tr('同步媒体', 'Sync media') }}</option></select>
        </div>
        <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-600">
          <div class="protocol-grid hidden bg-gray-50 text-xs font-medium text-gray-500 dark:bg-dark-700 dark:text-gray-300 lg:grid">
            <span>{{ tr('名称 / ID', 'Name / ID') }}</span><span>{{ tr('媒体类型', 'Media type') }}</span><span>{{ tr('响应模式', 'Response') }}</span><span>{{ tr('说明', 'Description') }}</span><span>{{ tr('状态', 'Status') }}</span><span>{{ tr('操作', 'Operation') }}</span>
          </div>
          <p v-if="!visibleRows.length" role="status" class="p-8 text-center text-sm text-gray-500">
            {{ !listLoaded ? tr('正在加载…','Loading…') : search || mediaFilter || statusFilter || operationFilter || modeFilter ? tr('没有符合筛选的模板。','No matching templates.') : tr('暂无协议模板，点击新建或导入。','Create or import a template to get started.') }}
          </p>
          <div v-for="row in pagedRows" :key="row.id" data-testid="protocol-row"
            :class="row.status==='disabled' ? 'bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-gray-400' : row.status==='draft' ? 'bg-amber-50 dark:bg-amber-950/25' : 'bg-white dark:bg-dark-900'"
            class="protocol-grid grid w-full items-center border-t border-gray-100 text-left text-sm transition-colors first-of-type:border-0 hover:bg-primary-50/60 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500 dark:border-dark-700 dark:hover:bg-dark-700"
            >
            <span class="col-span-2 min-w-0 lg:col-span-1">
              <button type="button" class="block break-words text-left font-medium hover:underline" aria-haspopup="dialog" @click="action(() => selectRow(row))">{{ protocolName(row) }}</button>
              <span class="mt-0.5 block truncate text-xs text-gray-500 dark:text-gray-400" :title="row.id">{{ row.id }}</span>
            </span>
            <span class="text-xs">{{ mediaLabel(row) }}</span>
            <span class="w-fit rounded-md px-2 py-1 text-xs font-medium" :class="row.config.mode==='async' ? 'bg-violet-100 text-violet-800' : row.config.mode==='sync_binary' ? 'bg-cyan-100 text-cyan-800' : 'bg-blue-100 text-blue-800'">{{ modeNames[String(row.config.mode)] || row.config.mode || '—' }}</span>
            <span class="col-span-2 min-w-0 break-words text-xs leading-5 text-gray-500 dark:text-gray-400 lg:col-span-1">
              <span v-if="materialFields(row.config).length" class="block truncate font-medium text-teal-700 dark:text-teal-300">{{ materialFields(row.config).map(rule => (rule.role || rule.kind) + ' → ' + rule.target).join(' · ') }}</span>
              <span class="line-clamp-2" :title="String(row.config.description || '')">{{ row.config.description || '—' }}</span>
            </span>
            <span class="w-fit rounded-md px-2 py-1 text-xs font-medium" :class="statusClasses(row.status)">{{ statusLabel(row.status) }}</span>
            <div class="col-span-2 flex flex-wrap gap-3 text-xs font-medium text-primary-700 dark:text-primary-300 lg:col-span-1">
              <button type="button" @click="action(() => selectRow(row))">{{ tr('编辑', 'Edit') }}</button>
              <template v-if="kind==='templates'">
                <button type="button" :disabled="busy" @click="duplicate=row; duplicateName=protocolName(row)+' · 副本'">{{ tr('复制', 'Copy') }}</button>
                <button v-if="row.status==='enabled'" type="button" @click="testRow=row">{{ tr('测试', 'Test') }}</button>
                <button v-if="row.published_version===row.version && ['enabled','disabled'].includes(row.status)" type="button" :disabled="busy" :class="row.status==='enabled' ? 'text-amber-700 dark:text-amber-300' : 'text-emerald-600'" @click="action(()=>toggleTemplate(row),true)">{{ row.status==='enabled' ? '停用' : '启用' }}</button>
              </template>
              <button type="button" class="text-red-600 dark:text-red-300" :disabled="busy" @click="deleteRow=row">{{ tr('删除', 'Delete') }}</button>
            </div>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500">
          <span class="mr-auto">{{ serverPaging ? listTotal : visibleRows.length }} {{ kind === 'bindings' ? tr('个绑定','bindings') : tr('个模板','templates') }}</span>
          <button class="btn btn-sm btn-secondary" :disabled="listPage <= 1" @click="listPage--">{{ tr('上一页', 'Previous') }}</button>
          <span>{{ listPage }} / {{ listPages }}</span>
          <button class="btn btn-sm btn-secondary" :disabled="listPage >= listPages" @click="listPage++">{{ tr('下一页', 'Next') }}</button>
        </div>
      </aside>
      <BaseDialog :show="!!duplicate" title="复制协议模板" @close="!busy && (duplicate=null)">
        <div v-if="duplicate" class="space-y-4 text-sm">
          <p>来源：{{ protocolName(duplicate) }} · v{{ duplicate.version }}</p>
          <label class="block">{{ tr('新模板名称', 'New template name') }}<input v-model.trim="duplicateName" aria-label="新模板名称" class="input mt-1" /></label>
          <p>复制请求、字段映射、认证方式、查询与下载规则。不会复制账号凭据、版本历史或绑定。</p>
          <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
          <button class="btn btn-primary" :disabled="busy || !duplicateName" @click="action(duplicateTemplate,true)">{{ tr('创建草稿', 'Create draft') }}</button>
        </div>
      </BaseDialog>
      <BaseDialog :show="!!deleteRow" title="确认删除" @close="!busy && (deleteRow=null)">
        <div v-if="deleteRow" class="space-y-4 text-sm">
          <p>确定删除“{{ protocolName(deleteRow) }}”？删除会保留历史任务和版本，并停用相关新请求。</p>
          <p class="text-amber-700 dark:text-amber-300">当前版本 v{{ deleteRow.version }}。如果版本已变化，操作会被拒绝并要求刷新。</p>
          <div class="flex justify-end gap-2">
            <button class="btn btn-secondary" :disabled="busy" @click="deleteRow=null">取消</button>
            <button class="btn btn-primary text-red-700" :disabled="busy" @click="action(() => removeRow(deleteRow!), true)">{{ busy ? '处理中…' : '确认删除' }}</button>
          </div>
        </div>
      </BaseDialog>
      <BaseDialog :show="!!testRow" width="extra-wide" :title="testRow ? '测试 · '+protocolName(testRow) : '测试与诊断'" @close="testRow=null">
        <Diagnostics v-if="testRow" :template-id="testRow.id" />
      </BaseDialog>
      <BaseDialog :show="editorOpen" width="full" :title="kind === 'bindings' ? '编辑模型绑定' : selected ? '编辑协议模板' : '新建协议模板'" close-on-click-outside @close="closeEditor">
      <div class="min-w-0 space-y-4 [&_label]:min-w-0">
        <div class="flex flex-wrap items-center justify-between gap-3"><div><h3 class="font-semibold">{{ draft?.name || '新模板' }}</h3><p class="text-xs text-gray-500">{{ selected ? '编辑当前协议模板' : '新模板 · 尚未保存' }}<span v-if="dirty" class="ml-2 text-amber-600">· 有未保存修改</span></p></div><div class="flex flex-wrap gap-2"><div class="flex rounded-lg border p-1 dark:border-dark-600"><button class="rounded px-3 py-1 text-sm" :class="mode === 'form' ? 'bg-primary-50 text-primary-700 dark:bg-primary-950' : ''" @click="mode = 'form'">表单</button><button class="rounded px-3 py-1 text-sm" :class="mode === 'json' ? 'bg-primary-50 text-primary-700 dark:bg-primary-950' : ''" @click="mode = 'json'">JSON</button></div><button class="btn btn-secondary" @click="copy">复制模板</button><button v-if="selected" class="btn btn-secondary" @click="action(download)">导出模板</button></div></div>
        <section v-if="draft && kind === 'templates'" class="space-y-3 rounded-xl border border-primary-200 bg-primary-50/50 p-4 text-sm dark:border-primary-800 dark:bg-primary-950/30">
          <header class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="font-semibold text-primary-800 dark:text-primary-200">{{ tr('自动转换概览', 'Conversion overview') }}</h4>
            <span class="text-xs text-gray-600 dark:text-gray-300">{{ tr('仅显示编辑中的配置', 'Editing preview') }}</span>
          </header>
          <dl class="grid gap-2 sm:grid-cols-3">
            <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
              <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('统一操作', 'Operations') }}</dt>
              <dd class="mt-1 break-all font-medium">{{ Array.isArray(draft.operations) ? draft.operations.join(' / ') : '—' }}</dd>
            </div>
            <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
              <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('素材字段 · 结构 / 编码', 'Materials · Shape / encoding') }}</dt>
              <dd v-for="(rule, index) in materialFields(draft)" :key="index" class="mt-1 break-all text-xs">
                {{ rule.role || rule.kind }} → {{ rule.target }} · {{ rule.shape || 'preserve' }} / {{ rule.encoding || 'preserve' }}
              </dd>
              <dd v-if="!materialFields(draft).length" class="mt-1">{{ tr('未设置素材映射', 'No material mappings') }}</dd>
            </div>
            <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
              <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('默认上游接口', 'Default upstream') }}</dt>
              <dd class="mt-1 break-all font-mono text-xs">{{ field('submit.method') }} {{ field('submit.path') || '—' }} · {{ field('submit.encoding') || 'json' }}</dd>
            </div>
          </dl>
          <p v-if="selected" class="text-xs leading-5 text-amber-800 dark:text-amber-200">{{ tr('保存后会影响引用此模板的账号、分组和监控。已受理任务继续使用原配置。若仅调整单个模型，请先复制模板。', 'Saving affects linked accounts, groups and monitors. Accepted tasks retain their settings. For a single model, copy the template first.') }}</p>
        </section>
        <div v-if="mode === 'form' && draft" class="grid min-w-0 gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <h4 class="border-t pt-4 font-semibold sm:col-span-2 xl:col-span-3 dark:border-dark-600">{{ tr('基础信息', 'Basics') }}</h4>
          <p class="text-xs leading-relaxed text-gray-500 sm:col-span-2 xl:col-span-3">{{ tr('先确认模板用途、媒体类型和操作范围。保存后供账号模型和分组直接使用。可复制模板创建另一套独立配置。', 'Confirm scope and operations before saving. To make an independent configuration, copy this template.') }}</p>
          <label class="text-sm" title="稳定的内部引用标识，使用小写字母、数字和连字符">{{ tr('配置 ID', 'Configuration ID') }}<input class="input w-full" :disabled="!!selected" placeholder="例如 provider-video" :value="field('id')" @change="set('id', value($event))" /></label>
          <template v-if="kind === 'templates'">
            <label class="text-sm" title="给管理员看的模板名称，不会发送给上游">{{ tr('名称', 'Name') }}<input class="input w-full" placeholder="例如 通用视频异步协议" :value="field('name')" aria-label="模板名称" @input="textField('name', $event)" /></label>
            <label class="text-sm sm:col-span-2 xl:col-span-3">{{ tr('模板介绍', 'Description') }}<textarea class="input mt-1 min-h-20 w-full" aria-label="模板介绍" placeholder="说明此协议的用途、适用渠道和注意事项" :value="String(field('description') || '')" @input="textField('description', $event)" /></label>
            <label class="text-sm" title="async 表示上游提交后轮询；sync_json 表示上游一次返回 JSON，但 Sub2API 仍以持久化任务形式向用户提供异步调用；sync_binary 读取上游媒体响应">{{ tr('响应模式', 'Response') }}<select class="input w-full" :value="field('mode')" @change="set('mode', value($event))"><option value="async">{{ tr('异步轮询', 'Polling') }}</option><option value="sync_json">上游同步 JSON · 用户异步</option><option value="sync_binary">上游同步媒体 · 用户异步</option></select></label>
            <fieldset class="text-sm"><legend class="mb-2">{{ tr('媒体类型', 'Media type') }}</legend><label v-for="item in [{id:'image',name:'图片'},{id:'video',name:'视频'},{id:'audio',name:'音频'}]" :key="item.id" class="mr-4 inline-flex items-center gap-1.5"><input type="checkbox" :checked="(field('media_types') as string[] || []).includes(item.id)" @change="toggleOption('media_types',item.id,($event.target as HTMLInputElement).checked)" />{{ mediaNames[item.id] || item.name }}</label></fieldset>
            <fieldset class="text-sm"><legend class="mb-2">{{ tr('支持的请求操作', 'Operations') }}</legend><label v-for="op in ['image','image_edit','gemini_image','video','audio','speech','chat_music']" :key="op" class="mb-2 mr-3 inline-flex items-center gap-1.5"><input type="checkbox" :checked="(field('operations') as string[] || []).includes(op)" @change="toggleOption('operations',op,($event.target as HTMLInputElement).checked)" />{{ op }}</label></fieldset>
            <h4 class="border-t pt-4 font-semibold sm:col-span-2 xl:col-span-3 dark:border-dark-600">{{ tr('提交与认证', 'Submission and auth') }}</h4>
            <p class="text-xs leading-relaxed text-gray-500 sm:col-span-2 xl:col-span-3">{{ tr('相对路径会追加到账号的 Base URL。例：Base URL 为 https://api.example.com，路径填 /v1/videos。认证密钥只从账号读取；不要把真实 Key 写入模板。', 'Paths are relative to the account base URL. Keys come from the account. Keep credentials out of templates.') }}</p>
            <label class="text-sm" title="通常使用 POST 提交生成任务">{{ tr('提交方法', 'Method') }}<select class="input w-full" :value="field('submit.method')" @change="set('submit.method', value($event))"><option>POST</option><option>PUT</option><option>GET</option></select></label>
            <label class="text-sm" title="从上游文档复制接口路径，保留开头斜杠">{{ tr('提交相对路径', 'Submission path') }}<input class="input w-full" placeholder="/v1/videos" :value="field('submit.path')" @change="set('submit.path', value($event))" /></label>
            <label class="text-sm" title="json 发送 JSON；multipart 用于文件上传；form 发送表单">{{ tr('请求编码', 'Encoding') }}<select class="input w-full" :value="field('submit.encoding')" @change="set('submit.encoding', value($event))"><option>json</option><option>multipart</option><option>form</option></select></label>
            <label class="text-sm" title="bearer 通常对应 Authorization: Bearer；header/query 用自定义名称">{{ tr('账号认证方式', 'Authentication') }}<select class="input w-full" :value="field('auth.mode')" @change="set('auth.mode', value($event))"><option>bearer</option><option>header</option><option>query</option><option>none</option></select></label>
            <label class="text-sm">{{ tr('认证头 / 查询参数名称', 'Auth header / query parameter') }}<input class="input w-full" placeholder="例如 X-API-Key" :value="field('auth.name')" @change="set('auth.name', value($event))" /></label>
            <label class="text-sm">{{ tr('认证前缀', 'Auth prefix') }}<input class="input w-full" placeholder="例如 Bearer " :value="field('auth.prefix')" @change="set('auth.prefix', value($event))" /></label>
            <label class="text-sm" title="异步模式查询任务的间隔秒数">{{ tr('轮询间隔（秒）', 'Polling interval (seconds)') }}<input type="number" min="1" max="300" class="input w-full" :value="field('poll_seconds')" @change="set('poll_seconds', Number(value($event)))" /></label>
            <label class="text-sm" title="非公开素材转为上游可访问的 R2 URL">{{ tr('素材存储', 'Material storage') }}<select class="input w-full" :value="field('material_storage.mode') || 'preserve'" @change="set('material_storage.mode', value($event) === 'r2_private' ? 'r2_private' : 'preserve')"><option value="preserve">{{ tr('保持原始素材', 'Keep original materials') }}</option><option value="r2_private">{{ tr('非公开素材转 R2', 'Use R2 for private material') }}</option></select><span class="mt-1 block text-xs text-gray-500">仅当前模板生效，公开 HTTP/HTTPS 链接保持原地址。</span></label>
            <h4 class="border-t pt-4 font-semibold sm:col-span-2 xl:col-span-3 dark:border-dark-600">{{ tr('参数规则', 'Parameter rules') }}</h4>
            <MediaFieldAdvice v-if="Array.isArray(draft.operations) && (!draft.rules || Array.isArray(draft.rules))" :key="String(draft.id)" class="sm:col-span-2 xl:col-span-3" :config="draft" :operations="draft.operations" :model-value="(draft.rules as Record<string, unknown>[]) || []" shared @update:model-value="set('rules', $event)" />
            <MediaParameterRulesEditor class="sm:col-span-2 xl:col-span-3" :model-value="(field('rules') as Record<string,unknown>[]) || []" @update:model-value="set('rules',$event)" />
            <label class="text-sm" title="上游模型字段路径；填 - 表示只把模型放进 URL 路径">{{ tr('模型写入目标', 'Target model field') }}<input class="input w-full" placeholder="model 或 model_id；仅路径填 -" :value="field('model_target')" @change="set('model_target', value($event))" /></label>
            <label class="text-sm" title="上游响应中媒体内容字段的路径，用于提取输出">{{ tr('固定内容字段路径', 'Content path') }}<input class="input w-full" placeholder="data[].url" :value="field('content_path')" @change="set('content_path', value($event))" /></label>
            <details class="border-t pt-4 sm:col-span-2 xl:col-span-3 dark:border-dark-600"><summary class="cursor-pointer font-semibold">{{ tr('素材映射：统一输入如何转换成上游字段', 'Materials · Map unified input to upstream fields') }}</summary><div class="mt-3 space-y-3"><p class="text-xs text-gray-500">例：用户统一输入 images，目标字段填 reference_images；根据接口要求选择 URL、Data URL 或 Base64，并选择字符串或对象结构。</p><MediaMaterialsEditor :model-value="(field('materials') as Record<string, unknown>[]) || []" @update:model-value="set('materials', $event)" /></div></details>
            <details class="border-t pt-4 sm:col-span-2 xl:col-span-3 dark:border-dark-600"><summary class="cursor-pointer font-semibold">{{ tr('任务响应：状态、任务 ID 和成品解析', 'Response · Status, task ID and artifact parsing') }}</summary><div class="mt-3 space-y-3"><p class="text-xs text-gray-500">异步接口至少要配置任务 ID、状态和终态映射。例：queued → in_progress，succeeded → completed；成品 URL 路径可写 data[].url。</p><MediaResponseEditor :model-value="(field('response') as Record<string, unknown>) || {}" @update:model-value="set('response', $event)" /></div></details>
            <details class="border-t pt-4 sm:col-span-2 xl:col-span-3 dark:border-dark-600"><summary class="cursor-pointer font-semibold">{{ tr('高级配置：请求体 JSON 和附加路径', 'Advanced · JSON body and additional paths') }}</summary><div class="mt-3 grid gap-4 sm:grid-cols-2"><label v-for="item in advancedFields" :key="item.path" class="min-w-0 text-sm">{{ item.label }}<span class="ml-2 text-xs text-gray-400">{{ item.path }}</span><p class="mt-1 text-xs text-gray-500">{{ item.hint }}</p><textarea class="input mt-1 min-h-28 w-full font-mono text-xs" :value="JSON.stringify(field(item.path) ?? null, null, 2)" @change="jsonField(item.path, $event)" /></label></div></details>
          </template>
          <template v-else>
            <label class="text-sm">分组 ID<input type="number" class="input w-full" :value="field('group_id')" @change="set('group_id', Number(value($event)))" /></label>
            <label class="text-sm">公开模型（留空为分组默认）<input class="input w-full" :value="field('model')" @change="set('model', value($event))" /></label>
            <label class="text-sm">账号 ID（0 为全部）<input type="number" class="input w-full" :value="field('account_id')" @change="set('account_id', Number(value($event)))" /></label>
            <label class="text-sm">{{ tr('上游模型', 'Upstream model') }}<input class="input w-full" :value="field('upstream_model')" @change="set('upstream_model', value($event))" /></label>
            <label class="text-sm">协议模板<select class="input w-full" :value="field('template.id')" @change="bindTemplate(value($event))"><option value="">继承账号模板</option><option v-for="row in publishedTemplates" :key="row.id" :value="row.id">{{ row.config.name }}</option></select></label>

            <MediaParameterRulesEditor class="sm:col-span-2" :model-value="(field('rules') as Record<string,unknown>[]) || []" @update:model-value="set('rules',$event)" />
            <p class="text-xs text-gray-500 sm:col-span-2">继承顺序：模板 → 账号模型 → 分组默认 → 分组精确模型 → 分组精确模型与账号。相同选择器冲突时禁止发布。</p>
          </template>
          <p class="text-xs text-gray-500 sm:col-span-2">建议顺序：先填写提交/查询路径，再设素材目标字段，然后用真实响应样例预览解析；保存即可更新当前模板。模板只引用账号密钥，不能填写真实密钥。</p>
        </div>
        <textarea v-if="mode === 'json' || !draft" v-model="json" class="input min-h-[460px] w-full font-mono text-xs" aria-label="完整协议配置 JSON" />

        <details v-if="kind === 'bindings'"><summary>批量发布相同模板</summary><p class="text-xs">每行一个公开模型，默认上游映射为相同 ID。每项仍独立检查账号及冲突；价格保持原设置。</p><textarea v-model="bulkModels" class="input min-h-24 w-full" /><button class="btn btn-primary" :disabled="busy || !draft" @click="action(bulkBind, true)">发布这些模型的绑定</button></details>
        <details>
          <summary>{{ tr('实际绑定、估价与发送摘要（只读）', 'Active binding, quote and request preview') }}</summary>
          <div class="space-y-3 py-3">
            <p class="text-sm">按已有 API Key 的真实分组与价格解析已发布配置，展示覆盖差异、模板和绑定配置及准备发送的摘要。当前编辑中的草稿不参与；预览不预留额度、不创建任务、不调用生成接口。</p>
            <label class="block">中转 API Key<input v-model="previewKeyID" type="password" autocomplete="off" class="input" aria-label="预览 API Key" /></label>
            <label class="block">限定候选账号 ID（可选）<input v-model="previewAccountID" type="number" min="1" class="input" aria-label="预览候选账号 ID" /></label>
            <label class="block">{{ tr('操作', 'Operation') }}<input v-model="operation" class="input" aria-label="实际绑定预览操作" /></label>
            <label class="block">{{ tr('统一输入', 'Unified request') }}<textarea v-model="previewInput" class="input min-h-28 w-full font-mono text-xs" aria-label="实际绑定预览输入" /></label>
            <label class="block text-sm"><input v-model="online" type="checkbox" /> 允许素材 GET 及可信测量；未勾选时需要测量的项目会明确列出，不推测价格。</label>
            <button class="btn btn-secondary" :disabled="busy || !previewKeyID" @click="action(() => preview(true))">{{ tr('预览实际绑定与估价', 'Check binding and price') }}</button>
          </div>
        </details>
        <MediaConversionSummary v-if="previewReady && result" :result="result" :draft="previewMode === 'draft'" />
        <p v-if="previewSummary" class="rounded border p-3 text-sm dark:border-dark-600" role="status" aria-live="polite">{{ previewSummary }}</p>
        <details v-if="kind === 'templates'"><summary>{{ tr('免费预览、模型发现与付费测试', 'Free preview, model discovery and paid tests') }}</summary><div class="space-y-3 py-3"><label class="block">{{ tr('操作', 'Operation') }}<input v-model="operation" class="input" /></label><label class="block">{{ tr('上游模型', 'Upstream model') }}<input v-model="upstreamModel" class="input" /></label><label class="block">{{ tr('统一输入', 'Unified request') }}<textarea v-model="previewInput" class="input min-h-28 w-full font-mono text-xs" /></label><label class="block">{{ tr('响应样例', 'Sample response') }}<textarea v-model="sample" class="input min-h-20 w-full font-mono text-xs" /></label><label class="block text-sm"><input v-model="online" type="checkbox" aria-label="允许素材 GET" /> 允许为编码转换执行素材 GET（不会调用生成接口）</label><button class="btn btn-secondary" :disabled="busy" @click="action(preview)">{{ tr('免费预览（不建任务、不扣费）', 'Free preview (no task or charge)') }}</button><p v-if="previewStage !== 'idle'" class="rounded border p-3 text-sm dark:border-dark-600" role="status" aria-live="polite"><strong>{{ ({ preparing: '正在准备免费预览', sending: '正在上传素材并进行免费预览', ready: '免费预览完成', failed: '免费预览未完成' } as Record<string, string>)[previewStage] }}</strong><br>请求约 {{ (previewBytes / 1048576).toFixed(2) }} MiB · 超时上限 {{ Math.round(previewTimeoutMs / 1000) }} 秒。预览只做参数/映射/估价检查，不创建任务、不扣费；超时后可以安全重试。</p><div class="flex flex-wrap gap-2"><input v-model="discoveryAccount" class="input" placeholder="账号 ID" /><input v-model="discoveryGroup" class="input" placeholder="分组 ID" /><button class="btn btn-secondary" :disabled="busy" @click="action(async () => { previewReady = false; result = await api.discover({ template: draft, account_id: Number(discoveryAccount), group_id: Number(discoveryGroup) }) })">发现候选模型（不启用）</button></div><section class="space-y-3 rounded-xl border border-amber-200 bg-amber-50/60 p-4 dark:border-amber-800 dark:bg-amber-950/20">
          <h4 class="font-semibold text-amber-800 dark:text-amber-200">{{ tr('真实测试 · 可能收费', 'Live test · Charges may apply') }}</h4>
          <p class="text-sm">{{ tr('真实测试使用 API Key 对应的已发布绑定及价格。草稿不会直接发送，HTTP 202 只表示本站已受理。', 'Live tests use published bindings and prices for this key. Drafts are excluded. HTTP 202 confirms acceptance only.') }}</p><label class="block text-sm">{{ tr('测试路由', 'Test route') }}<select v-model="pinned" aria-label="测试路由" class="input"><option :value="true">{{ tr('指定账号 · 不换号', 'Pin account') }}</option><option :value="false">{{ tr('正常路由', 'Normal route') }}</option></select></label><label v-if="pinned" class="block text-sm">{{ tr('指定账号 ID', 'Account ID') }}<input v-model="previewAccountID" type="number" min="1" class="input" aria-label="付费测试账号" /></label><input v-model="keyID" class="input" type="password" autocomplete="off" placeholder="输入中转 API Key" /><label class="block text-sm"><input v-model="paid" type="checkbox" aria-label="确认本次生成可能收费" /> {{ tr('确认本次生成可能收费','I accept possible generation charges') }}</label><p class="break-all text-xs">请求约 {{ (paidRequestBytes / 1048576).toFixed(2) }} MiB · 幂等 ID：{{ testKey }} · 恢复时重用当前请求和此 ID</p><div class="flex flex-wrap gap-2"><button class="btn btn-primary" :disabled="busy || !paid || !keyID || !!paidTask || dirty || selected?.status !== 'enabled' || paidSubmitState === 'uncertain' || paidSubmitState === 'sending'" @click="action(submitPaidTest, true)">{{ tr('提交真实生成请求', 'Submit live request') }}</button><button v-if="paidSubmitState === 'uncertain'" class="btn btn-secondary" :disabled="busy" @click="action(recoverPaidTest, true)">{{ tr('恢复 / 查询原任务', 'Recover original task') }}</button><button v-if="paidTask" class="btn btn-secondary" :disabled="paidTaskLoading" @click="action(() => refreshPaidTask())">{{ paidTaskLoading ? '正在查询…' : '查询原任务' }}</button><button class="btn btn-secondary" :disabled="paidTaskPending || paidSubmitState === 'sending' || paidSubmitState === 'uncertain'" @click="newTest">{{ tr('明确开始另一次测试', 'Start a new test') }}</button></div><p v-if="paidSubmitState === 'sending'" class="rounded border p-3 text-sm dark:border-dark-600" role="status" aria-live="polite">正在向本站标准媒体接口提交。素材较大时会按请求体大小延长传输超时；任务 ID 返回后再由后台提交上游。</p><p v-if="paidSubmitState === 'uncertain'" class="rounded border p-3 text-sm text-amber-700 dark:border-dark-600" role="status" aria-live="polite">本站受理结果不明确。不要新建请求；恢复操作会重用相同请求体和幂等 ID。</p><p v-if="paidSubmitState === 'rejected'" class="rounded border p-3 text-sm text-red-700 dark:border-dark-600" role="status" aria-live="polite">本站明确拒绝了请求；此状态没有任务 ID。修正输入或绑定后可明确开始新测试。</p><p v-if="paidTask" class="rounded border p-3 text-sm dark:border-dark-600" role="status" aria-live="polite"><strong>{{ paidTaskStage }}</strong><br>任务 ID：{{ paidTask.id }} · 状态：{{ paidTask.status }} · 阶段：{{ paidTask.submission_phase || '历史任务' }}<br>{{ paidTaskBilling }}<br>{{ paidTask.status === 'failed' ? paidTask.diagnostic || '查看失败原因与账单。' : paidTask.status === 'completed' ? '成品已就绪，请查看下方文件并核对账单。' : '本站后台会继续处理；刷新只查询原任务，不会重复提交。' }}</p><div v-if="paidTask?.data?.length" class="space-y-2 rounded border p-3 dark:border-dark-600"><h4 class="font-medium">成品与下载</h4><div v-for="artifact in paidTask.data" :key="artifact.key" class="flex flex-wrap items-center gap-2 text-sm"><span>{{ artifact.key }} · {{ artifact.mime_type }} · {{ artifact.size_bytes ?? '未知' }} B · {{ artifact.available ? '可用' : '处理中或不可用' }}</span><button v-if="artifact.available" class="btn btn-secondary" :disabled="paidArtifactLoading === artifact.key" @click="loadPaidArtifact(artifact)">{{ paidArtifactLoading === artifact.key ? '正在准备…' : paidArtifactAccess[artifact.key] ? '刷新下载链接' : '获取成品链接' }}</button><a v-if="paidArtifactAccess[artifact.key]?.url" class="btn btn-primary" :href="paidArtifactAccess[artifact.key].url" target="_blank" rel="noopener">打开 / 下载成品</a><span v-if="paidArtifactErrors[artifact.key]" class="text-red-600">{{ paidArtifactErrors[artifact.key] }}</span></div></div><p v-if="paidTaskError" role="alert" class="text-sm text-red-600">{{ paidTaskError }}</p><p v-if="paidTask?.diagnostic" class="text-sm text-amber-700">失败诊断：{{ paidTask.diagnostic }}</p></section></div></details>
        <details v-if="result || paidTaskReview" class="rounded-lg border p-3 dark:border-dark-600"><summary>预览和任务的完整 JSON / 上下游证据（默认折叠）</summary><div class="mt-3 grid gap-3"><pre v-if="result" class="max-h-96 overflow-auto rounded bg-gray-50 p-3 text-xs dark:bg-gray-900">{{ JSON.stringify(result, null, 2) }}</pre><pre v-if="paidTaskReview" class="max-h-96 overflow-auto rounded bg-gray-50 p-3 text-xs dark:bg-gray-900">{{ JSON.stringify({ incoming_request: paidTaskReview.incoming_request, normalized_request: paidTaskReview.normalized_request, prepared_request: paidTaskReview.prepared_request, upstream_request: paidTaskReview.upstream_request, submission: paidTaskReview.submission, upstream_response: paidTaskReview.upstream_response, task: paidTaskReview.record.task }, null, 2) }}</pre></div></details>
      </div>
      <template #footer>
        <div class="max-h-[35vh] w-full space-y-2 overflow-auto">
          <p v-if="error" role="alert" class="break-words text-sm text-red-600">{{ error }}</p>
          <p v-if="notice" role="status" class="text-sm text-primary-700 dark:text-primary-300">{{ notice }}</p>
        <div class="flex flex-wrap items-center gap-2">
          <button class="btn btn-primary" :disabled="busy || !draft" @click="action(save, true)">{{ busy ? tr('处理中…','Working…') : tr('保存模板','Save template') }}</button>
          <button v-if="selected" class="btn btn-secondary text-red-600" :disabled="busy" @click="deleting = true">{{ tr('删除模板', 'Delete template') }}</button>
          <span class="text-xs text-gray-500 dark:text-gray-300">{{ tr('保存后直接生效，已有任务继续使用提交时的配置。', 'Applies immediately to new requests. Existing tasks keep their settings.') }}</span>
        </div>
        <div v-if="conflict" class="flex flex-wrap items-center gap-2 rounded border border-amber-300 bg-amber-50 p-3 text-sm text-amber-800 dark:bg-amber-950 dark:text-amber-200" role="alert">
          <span>{{ tr('原模板已更新，当前输入仍保留。', 'The original template changed. Your draft is preserved.') }}</span>
          <button class="btn btn-secondary" :disabled="busy" @click="action(refreshConflict)">{{ tr('刷新原模板', 'Reload source template') }}</button>
          <button class="btn btn-secondary" :disabled="busy" @click="copy">另存为副本</button>
        </div>
        <div v-if="deleting" role="alertdialog" aria-label="确认删除模板" class="space-y-3 rounded-xl border border-red-200 bg-red-50 p-4 dark:bg-red-950">
          <p class="text-sm">确认删除“{{ selected?.config.name || selected?.id }}”？使用此模板的模型将解除绑定并停用，需重新配置后启用。已有任务不受影响。</p>
          <button class="btn btn-secondary" :disabled="busy" @click="deleting = false">取消</button>
          <button class="btn btn-primary ml-2" :disabled="busy" @click="action(remove, true)">{{ tr('确认删除', 'Confirm deletion') }}</button>
        </div>
        </div>
      </template>
      </BaseDialog>
      <BaseDialog :show="closePrompt" title="存在未保存修改" @close="!busy && (closePrompt=false)">
        <div class="space-y-4 text-sm">
          <p>当前编辑内容尚未保存，请选择下一步。</p>
          <div class="flex flex-wrap justify-end gap-2">
            <button class="btn btn-secondary" :disabled="busy" @click="closePrompt=false">{{ tr('继续编辑', 'Keep editing') }}</button>
            <button class="btn btn-secondary text-red-600" :disabled="busy" @click="forceCloseEditor">{{ tr('放弃修改', 'Discard changes') }}</button>
            <button class="btn btn-primary" :disabled="busy || !draft" @click="saveAndClose">{{ tr('保存并关闭', 'Save and close') }}</button>
          </div>
        </div>
      </BaseDialog>
    </div>
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>

<style scoped>
.protocol-grid {
  grid-template-columns: minmax(0, 1fr) auto;
  gap: .5rem 1rem;
  padding: .8rem 1rem;
}
@media (min-width: 1024px) {
  .protocol-grid { grid-template-columns: minmax(0, 1.4fr) 6rem 6rem minmax(0, 1fr) 5rem 11rem; }
}
</style>
