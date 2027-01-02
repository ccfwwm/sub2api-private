<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { mediaPhase } from './mediaPhase'
import MediaTaskState from './MediaTaskState.vue'
import MediaTaskBilling from './MediaTaskBilling.vue'
import MediaTaskFiles from './MediaTaskFiles.vue'
import Icon from '@/components/icons/Icon.vue'
import { useMediaTaskDisplay, iconForArtifact, money, netChargeText } from './mediaTaskDisplay'
import { amountText, ledgerUnits, netUnits } from './mediaBilling'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { mediaAPI, type MediaTaskReview, type MediaTaskRecord } from '@/api/media'
const props = defineProps<{ record: MediaTaskRecord | null; taskId?: string; admin?: boolean }>()
const emit = defineEmits<{ close: []; updated: [] }>()
const { tr, mediaType, dateTime, settlementLabel, statusLabel } = useMediaTaskDisplay()
const panel = ref<'overview' | 'evidence' | 'accounting'>('overview')
const evidenceMounted = ref(false)
const panels = computed(() => [
  { id: 'overview', name: tr('产物与费用', 'Overview') },
  { id: 'evidence', name: tr('执行与证据', 'Evidence') },
  { id: 'accounting', name: tr('人工核对', 'Review') }
] as const)
watch(panel, value => { if (value === 'evidence') evidenceMounted.value = true })
const error = ref(''), notice = ref(''), busy = ref(false), action = ref('review'), amount = ref(''), reason = ref(''), decision = ref('failed'), upstream = ref('')
const disposition = ref('refund')
const operationKey = ref(crypto.randomUUID())
const netCharge = (task: MediaTaskRecord['task']) => amountText(netUnits(task), false)
const review = ref<MediaTaskReview | null>(null), loading = ref(false)
const current = computed(() => review.value?.record || props.record)
const latestResponse = computed(() => review.value?.upstream_response ?? review.value?.response)

const targetCharge = computed(() => {
  if (!current.value || !['review', 'refund'].includes(action.value)) return
  const old = netUnits(current.value.task)
  if (action.value === 'review' && disposition.value !== 'charge') return disposition.value === 'keep' ? old : 0n
  if (!/^\d+(?:\.\d{1,8})?$/.test(amount.value.trim())) return
  const input = ledgerUnits(amount.value.trim())
  return action.value === 'refund' ? old - input : input
})
async function copyTaskID(id: string) {
  try {
    await navigator.clipboard.writeText(id)
    notice.value = tr('任务 ID 已复制', 'Task ID copied')
  } catch {
    error.value = tr('复制失败，请手动选择任务 ID', 'Copy failed. Select the task ID manually.')
  }
}
function recordedUpstreamID(value: unknown, depth = 0): string {
  if (!value || typeof value !== 'object' || Array.isArray(value) || depth > 3) return ''
  const object = value as Record<string, unknown>
  for (const field of ['upstream_task_id', 'task_id', 'job_id', 'id']) {
    const candidate = object[field]
    if ((typeof candidate === 'string' || typeof candidate === 'number') && String(candidate).trim()) return String(candidate).trim()
  }
  for (const field of ['task', 'job', 'data', 'result', 'output']) {
    const candidate = recordedUpstreamID(object[field], depth + 1)
    if (candidate) return candidate
  }
  return ''
}
const upstreamTaskID = computed(() => review.value?.upstream_id || recordedUpstreamID(review.value?.submission?.response) || recordedUpstreamID(review.value?.upstream_response))
const canQuickReconcile = computed(() => !!props.admin && !!current.value && ['unknown', 'failed'].includes(current.value.task.status) && current.value.task.billing.state === 'manual_review' && !!upstreamTaskID.value)
const copied = ref('')
async function copyEvidence(id: string, value: unknown) {
  try { await navigator.clipboard.writeText(JSON.stringify(value, null, 2)); copied.value = id }
  catch { error.value = tr('复制失败，请在下方选中内容手动复制。','Copy failed. Select the content below to copy it manually.') }
}
let sequence = 0
let detailVersion = 0
let refreshTimer: ReturnType<typeof setTimeout> | undefined
let pendingVersion = 0
function needsRefresh() {
  return !!(props.taskId || props.record) && ['queued','submitting','in_progress','upstream_accepted','reconciling'].includes(current.value?.task.status ?? '')
}
function onVisibilityChange() {
  clearTimeout(refreshTimer)
  if (document.hidden || !needsRefresh() || pendingVersion) return
  if (busy.value) scheduleRefresh()
  else void loadDetails()
}
onMounted(() => document.addEventListener('visibilitychange', onVisibilityChange))
onBeforeUnmount(() => {
  sequence++
  clearTimeout(refreshTimer)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
async function loadDetails(initial = false) {
  const taskID = props.taskId || props.record?.task.id
  if (!taskID) return
  const generation = sequence, version = ++detailVersion, id = taskID
  pendingVersion = version
  if (initial) loading.value = true
  try {
    const result = props.admin ? await mediaAPI.detail(id) : await mediaAPI.userDetail(id)
    if (generation === sequence && version === detailVersion) { review.value = result; error.value = '' }
  } catch (e) { if (generation === sequence && version === detailVersion) error.value = (e as Error).message || tr('读取最新任务失败','Failed to read latest task') }
  finally {
    if (pendingVersion === version) pendingVersion = 0
    if (generation === sequence) {
      loading.value = false
      clearTimeout(refreshTimer)
      scheduleRefresh()
    }
  }
}
function scheduleRefresh() {
  clearTimeout(refreshTimer)
  if (document.hidden || !needsRefresh()) return
  refreshTimer = setTimeout(() => { if (!busy.value && !document.hidden) void loadDetails(); else scheduleRefresh() }, 3000)
}
watch([() => props.taskId || props.record?.task.id, () => props.admin], async () => {
  const generation = ++sequence
  clearTimeout(refreshTimer); detailVersion++
  review.value = null; copied.value = ''; error.value = ''; notice.value = ''; amount.value = ''; reason.value = ''; decision.value = 'failed'; upstream.value = ''; action.value = 'review'; disposition.value = 'refund'; operationKey.value = crypto.randomUUID(); busy.value = false; loading.value = false
  panel.value = 'overview'
  evidenceMounted.value = false
  if (!(props.taskId || props.record) || generation !== sequence) return
  await loadDetails(true)
}, { immediate: true })

function refreshRetention() {
  // A file's first response can change its expiry. Never fetch the file on dialog open.
  if (!busy.value && !pendingVersion) void loadDetails()
  emit('updated')
}
async function exportReview() {
  if (!current.value) return
  const generation = sequence, id = current.value.task.id
  try {
    const blob = await mediaAPI.exportTask(id)
    if (generation !== sequence) return
    const url = URL.createObjectURL(blob), link = document.createElement('a')
    link.href = url; link.download = `${id}.json`; link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (e) { if (generation === sequence) error.value = (e as Error).message || String(e) }
}

async function run(record: MediaTaskRecord) {
  if (!props.admin || busy.value || loading.value) return
  if (!reason.value.trim()) { error.value = tr('请填写原因或核对凭据','Enter a reason or reconciliation evidence'); return }
  busy.value = true; error.value = ''; notice.value = ''
  detailVersion++
  const generation = sequence
  try {
    const { task } = record
    if (action.value === 'review') {
      const net = netCharge(task)
      await mediaAPI.review(task.id, decision.value, disposition.value === 'refund' ? '0' : disposition.value === 'keep' ? net : amount.value, reason.value, task.billing.version, operationKey.value)
    }
    else if (action.value === 'refund') await mediaAPI.refund(task.id,amount.value,reason.value,task.billing.version,crypto.randomUUID())
    else if (action.value === 'cost') await mediaAPI.verifyCost(task.id,amount.value,reason.value,task.billing.version,crypto.randomUUID())
    else await mediaAPI.reconcile(task.id,'query',upstream.value,reason.value,task.billing.version)
    emit('updated')
    if (generation !== sequence) return
    operationKey.value = crypto.randomUUID()
    const latest = await mediaAPI.detail(task.id)
    if (generation !== sequence) return
    review.value = latest; amount.value = ''; reason.value = ''
  } catch (e) {
    if (generation !== sequence) return
    const failure = e as {message?:string; status?:number; error?:{message?:string}; response?:{data?:{error?:{message?:string}}}}
    error.value = failure.error?.message || failure.response?.data?.error?.message || failure.message || String(e)
    if (failure.status === 409 || error.value.includes('409') || error.value.includes('version_conflict')) {
      try { const latest = await mediaAPI.detail(record.task.id); if (generation !== sequence) return; review.value = latest; error.value = tr('任务状态已更新，已刷新最新数据。请核对后重新执行。','Task changed. Latest data loaded; review before retrying.'); operationKey.value = crypto.randomUUID() } catch { /* Keep the original error. */ }
    }
  }
  finally { if (generation === sequence) busy.value = false }
}

async function reconcileRecordedTask() {
  const record = current.value
  const upstreamID = upstreamTaskID.value
  if (!record || !upstreamID || busy.value) return
  busy.value = true; error.value = ''; notice.value = ''
  const generation = sequence
  try {
    await mediaAPI.reconcile(record.task.id, 'query', upstreamID, '一键核对：仅查询已记录的上游受理任务。', record.task.billing.version)
    emit('updated')
    const latest = await mediaAPI.detail(record.task.id)
    if (generation !== sequence) return
    review.value = latest
    notice.value = tr('已安排查询原上游任务，后台会更新任务状态与账务；本操作没有重新提交生成。','The original upstream task is queued for status and billing reconciliation. No generation request was resubmitted.')
  } catch (cause) {
    if (generation !== sequence) return
    const failure = cause as { message?: string; response?: { data?: { error?: { message?: string } } } }
    error.value = failure.response?.data?.error?.message || failure.message || String(cause)
  } finally { if (generation === sequence) busy.value = false }
}
</script>

<template>
  <BaseDialog :show="!!record || !!taskId" :width="admin ? 'extra-wide' : 'wide'" :title="tr('媒体任务详情', 'Media task details')" @close="emit('close')">
    <p v-if="loading" class="mb-3 text-sm text-gray-500 dark:text-gray-400">{{ tr('正在读取最新状态…', 'Loading latest status…') }}</p>
    <p v-if="error" role="alert" class="mb-3 break-words rounded-lg bg-rose-50 p-3 text-sm text-rose-700 dark:bg-rose-500/10 dark:text-rose-300">{{ error }}</p>
    <p v-if="notice" role="status" class="mb-3 text-sm text-primary-700 dark:text-primary-300">{{ notice }}</p>
    <div v-if="current" :key="current.task.id" class="min-w-0 space-y-5 text-sm text-gray-900 [overflow-wrap:anywhere] dark:text-gray-100">
      <header class="space-y-4 rounded-2xl border border-primary-100 bg-gradient-to-br from-primary-50 via-white to-sky-50 p-4 dark:border-primary-400/20 dark:from-primary-500/10 dark:via-dark-800 dark:to-sky-500/10 sm:p-5">
        <div class="flex items-start justify-between gap-3">
          <div class="flex min-w-0 items-center gap-3">
            <div class="grid h-11 w-11 shrink-0 place-items-center rounded-xl bg-gradient-to-br from-primary-500 to-indigo-600 text-white shadow-sm">
              <Icon :name="iconForArtifact(current.media_type)" size="lg" />
            </div>
            <div class="min-w-0 space-y-1">
              <h4 class="text-lg font-semibold">{{ current.task.model }}</h4>
              <p class="text-xs text-gray-600 dark:text-gray-300">
                {{ mediaType(current.media_type) }} · {{ dateTime(current.task.created_at * 1000) }}
              </p>
            </div>
          </div>
          <button class="btn btn-secondary btn-sm" :disabled="loading || busy" @click="loadDetails()">
            <Icon name="refresh" size="sm" /><span class="sr-only sm:not-sr-only">{{ tr('刷新详情', 'Refresh') }}</span>
          </button>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="min-w-0 space-y-2">
            <MediaTaskState :task="current.task" />
            <button class="flex max-w-full items-center gap-1.5 text-left text-xs text-gray-600 hover:text-primary-700 dark:text-gray-300 dark:hover:text-primary-300"
              :title="tr('复制任务 ID', 'Copy task ID')" @click="copyTaskID(current.task.id)">
              <code class="select-text break-all">{{ current.task.id }}</code><Icon name="copy" size="sm" class="shrink-0" />
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-x-3 max-sm:w-full max-sm:justify-between sm:block sm:text-right">
            <p class="text-xs text-gray-600 dark:text-gray-300">
              {{ settlementLabel(current.task.billing.state) }} · {{ tr('实付', 'Net charge') }}
            </p>
            <strong class="text-2xl font-semibold tabular-nums" data-testid="net-charge">{{ netChargeText(current.task) }}</strong>
            <p v-if="['held', 'pending_usage', 'manual_review'].includes(current.task.billing.state) && current.task.billing.reserved" class="text-xs text-gray-500 dark:text-gray-400">
              {{ tr('原预留', 'Original hold') }} {{ money(current.task.billing.reserved) }}
            </p>
          </div>
        </div>
        <p v-if="current.task.submission_phase === 'reconciling'" class="text-amber-700 dark:text-amber-300">
          {{ tr('正在核对受理结果，请勿重复提交。', 'Checking acceptance. Please do not resubmit.') }}
        </p>
        <p v-if="current.task.diagnostic" class="text-amber-700 dark:text-amber-300">{{ current.task.diagnostic }}</p>
        <dl v-if="admin" class="grid grid-cols-2 gap-3 border-t border-primary-100 pt-3 text-xs dark:border-dark-600 sm:grid-cols-4">
          <div><dt>{{ tr('用户', 'User') }}</dt><dd>{{ current.user_email || '—' }} <span v-if="current.user_id">#{{ current.user_id }}</span></dd></div>
          <div><dt>{{ tr('账号', 'Account') }}</dt><dd>{{ current.account_name || '—' }} <span v-if="current.account_id">#{{ current.account_id }}</span></dd></div>
          <div><dt>{{ tr('账号成本', 'Cost') }}</dt><dd>{{ money(current.cost_amount) }} · {{ current.cost_status || tr('未知', 'Unknown') }}</dd></div>
          <div><dt>{{ tr('毛利', 'Margin') }}</dt><dd>{{ money(current.margin_amount) }}</dd></div>
        </dl>
      </header>

      <nav v-if="admin" :aria-label="tr('任务详情分区', 'Task detail sections')" class="flex flex-wrap gap-1 border-b border-gray-200 dark:border-dark-700">
        <button v-for="item in panels" :key="item.id" :data-testid="'task-panel-' + item.id"
          :aria-pressed="panel === item.id" :disabled="busy" class="border-b-2 px-2 py-2.5 text-xs font-medium sm:px-4 sm:text-sm"
          :class="panel === item.id ? 'border-primary-600 text-primary-700 dark:border-primary-400 dark:text-primary-300' : 'border-transparent text-gray-600 hover:text-primary-600 dark:text-gray-300'"
          @click="panel = item.id">
          {{ item.name }}
        </button>
      </nav>
      <div v-show="panel === 'overview'" class="space-y-5">
        <MediaTaskFiles v-if="panel === 'overview'" :record="current" :admin="!!admin" @accessed="refreshRetention" />
        <MediaTaskBilling :billing="current.task.billing" />
      </div>
      <div v-if="admin && evidenceMounted" v-show="panel === 'evidence'" class="evidence space-y-4">
        <div v-if="admin" class="flex flex-wrap gap-3"><button class="btn btn-secondary" @click="exportReview">{{ tr('导出审查 JSON','Export review JSON') }}</button><RouterLink to="/admin/media?tab=diagnostics" class="btn btn-secondary" data-testid="fresh-retest" @click="emit('close')">{{ tr('重新测试','Retest') }}</RouterLink></div>
        <details v-if="admin && review" class="rounded-lg border p-3 dark:border-dark-700">
          <summary class="cursor-pointer font-medium">{{ tr('执行时间线','Execution timeline') }}</summary>
          <dl class="my-3 grid gap-3 rounded-lg bg-gray-50 p-3 text-xs dark:bg-dark-900 sm:grid-cols-2">
            <div><dt>{{ tr('请求模型 → 上游模型', 'Requested → upstream model') }}</dt><dd>{{ current.task.model }} → {{ review.upstream_model || '—' }}</dd></div>
            <div><dt>{{ tr('协议模板', 'Protocol template') }}</dt><dd>{{ review.protocol?.name || '—' }} {{ review.protocol?.version }} {{ review.protocol?.mode }}</dd></div>
            <div><dt>{{ tr('上游任务 ID', 'Upstream task ID') }}</dt><dd>{{ review.upstream_id || '—' }}</dd></div>
            <div><dt>{{ tr('请求大小', 'Request size') }}</dt><dd>{{ review.request_bytes ?? '—' }} B</dd></div>
          </dl>
          <p v-if="!review.timeline?.length">{{ tr('暂无阶段记录','No stage history available') }}</p>
          <p v-for="(event,index) in review.timeline" :key="index" class="border-l-2 border-primary-300 px-3 py-1.5 text-xs tabular-nums dark:border-primary-700">{{ new Date(event.at).toLocaleTimeString() }}.{{ new Date(event.at).getMilliseconds().toString().padStart(3,'0') }} · {{ mediaPhase(event.name,tr) || event.name }}</p>
        </details>
        <details v-if="admin && review?.submission_attempts?.length" open class="rounded-lg border p-3 dark:border-dark-600">
          <summary class="cursor-pointer">{{ tr('上游提交记录', 'Upstream submission attempts') }}</summary>
          <ol class="mt-2 space-y-2">
            <li v-for="attempt in review.submission_attempts" :key="attempt.lease_epoch">
              <span>#{{ attempt.account_id }} · {{ attempt.outcome }}</span>
              <span v-if="attempt.upstream_status"> · HTTP {{ attempt.upstream_status }}</span>
              <span v-if="attempt.upstream_code"> · {{ attempt.upstream_code }}</span>
              <span v-if="attempt.reason"> · {{ attempt.reason }}</span>
              <span v-if="attempt.account_id === current.account_id && ['in_progress', 'completed'].includes(attempt.outcome)"> · {{ tr('接手账号', 'Accepted by upstream') }}</span>
              <div v-if="attempt.terminal" class="text-sm text-gray-500">
                {{ tr('查询终态', 'Final status from polling') }} · {{ attempt.terminal.outcome }} · HTTP {{ attempt.terminal.upstream_status }}
                <span v-if="attempt.terminal.upstream_code"> · {{ attempt.terminal.upstream_code }}</span>
                <span v-if="attempt.terminal.reason"> · {{ attempt.terminal.reason }}</span>
              </div>
            </li>
          </ol>
        </details>
        <p v-if="admin && review" data-testid="submission-stage">{{ tr('实际上游提交','Upstream submission') }}: {{ review.submission?.stage === 'accepted' ? tr('上游已受理','Accepted') : review.submission?.stage === 'attempted' ? tr('已尝试发送','Attempted') : review.submission?.stage === 'prepared' ? tr('准备发送','Prepared') : tr('未记录','Not recorded') }}<span v-if="review.submission"> · {{ JSON.stringify(review.submission.references) }}</span></p>
        <section v-if="admin && review" class="space-y-3 rounded-lg border p-3 dark:border-dark-600" :aria-label="tr('管理员请求与响应证据', 'Admin request and response evidence')">
          <div><h4 class="font-medium">{{ tr('请求与响应证据','Request and response evidence') }}</h4><p class="mt-1 text-xs text-gray-500">{{ tr('按阶段分开显示：用户入站、归一化参数、模板生成的准备请求、实际发给上游的请求，以及上游响应。编码媒体正文在此省略，素材 URL 完整显示；完整媒体证据可通过导出审查 JSON 获取。账号认证密钥和本地文件路径仍会保护。','Stages remain separate while encoded media is summarized. Signed URLs stay readable; use the review export for complete media evidence. Credentials and local paths stay protected.') }}</p></div>
          <details class="rounded border p-3"><summary class="cursor-pointer font-medium">{{ tr('1. 用户入站请求','1. Incoming request') }}</summary><button type="button" class="btn btn-secondary mt-2" data-testid="copy-incoming" @click="copyEvidence('incoming', review.incoming_request ?? {})">{{ copied === 'incoming' ? tr('已复制','Copied') : tr('复制 JSON','Copy JSON') }}</button><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all text-xs">{{ JSON.stringify(review.incoming_request ?? {}, null, 2) }}</pre></details>
          <details class="rounded border p-3"><summary class="cursor-pointer font-medium">{{ tr('2. 归一化与计费前参数','2. Normalized parameters') }}</summary><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all text-xs">{{ JSON.stringify(review.normalized_request ?? review.request ?? {}, null, 2) }}</pre></details>
          <details class="rounded border p-3"><summary class="cursor-pointer font-medium">{{ tr('3. 模板准备请求','3. Template prepared request') }}</summary><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all text-xs">{{ JSON.stringify(review.prepared_request ?? {}, null, 2) }}</pre></details>
          <details class="rounded border p-3"><summary class="cursor-pointer font-medium">{{ tr('4. 实际上游请求','4. Actual upstream request') }}</summary><button type="button" class="btn btn-secondary mt-2" data-testid="copy-outgoing" @click="copyEvidence('outgoing', review.upstream_request?.body ?? review.submission?.request ?? {})">{{ copied === 'outgoing' ? tr('已复制','Copied') : tr('复制 JSON','Copy JSON') }}</button><div class="mt-2 text-xs"><p>{{ review.upstream_request?.method || review.submission?.method || '—' }} {{ review.upstream_request?.path || review.submission?.path || '—' }} · {{ review.upstream_request?.encoding || review.submission?.encoding || '—' }}</p><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all">{{ JSON.stringify({ body: review.upstream_request?.body ?? review.submission?.request ?? {}, files: review.upstream_request?.files ?? review.submission?.files ?? [] }, null, 2) }}</pre></div></details>
          <details class="rounded border p-3"><summary class="cursor-pointer font-medium">{{ tr('5. 上游提交与响应','5. Upstream submission and response') }}</summary><button type="button" class="btn btn-secondary mt-2" data-testid="copy-response" @click="copyEvidence('response', review.submission?.response ?? review.upstream_response ?? review.response ?? {})">{{ copied === 'response' ? tr('已复制','Copied') : tr('复制 JSON','Copy JSON') }}</button><div class="mt-2 text-xs"><p>{{ tr('提交状态','Submission stage') }}: {{ review.submission?.stage || tr('未记录','Not recorded') }} · HTTP {{ review.submission?.response_status_code || '—' }} · {{ review.submission?.response_content_type || '—' }}</p><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all">{{ JSON.stringify(review.submission?.response ?? review.upstream_response ?? review.response ?? {}, null, 2) }}</pre></div></details>
          <details v-if="latestResponse" :open="current.task.status === 'failed'" class="rounded border p-3" data-testid="latest-response"><summary class="cursor-pointer font-medium">{{ tr('6. 最新上游任务响应','6. Latest upstream task response') }}</summary><p class="mt-2 text-xs">{{ tr('当前任务状态','Current task status') }}: {{ statusLabel(current.task.status) }}</p><button type="button" class="btn btn-secondary mt-2" data-testid="copy-latest-response" @click="copyEvidence('latest-response', latestResponse)">{{ copied === 'latest-response' ? tr('已复制','Copied') : tr('复制 JSON','Copy JSON') }}</button><pre class="mt-2 max-h-72 overflow-auto whitespace-pre-wrap break-all text-xs">{{ JSON.stringify(latestResponse, null, 2) }}</pre></details>
        </section>

      </div>
      <section v-if="admin" v-show="panel === 'accounting'" class="space-y-4" data-testid="accounting-panel">
          <div v-if="canQuickReconcile" class="mt-3 flex flex-wrap items-center gap-3"><button type="button" class="btn btn-secondary" data-testid="quick-reconcile" :disabled="busy || loading" @click="reconcileRecordedTask">{{ busy ? tr('正在核对原任务…','Checking original task…') : tr('一键核对原任务','Reconcile original task') }}</button><span class="text-xs text-gray-500">{{ tr('使用已记录的上游任务 ID，只查询原任务，不会重复生成。','Uses the recorded upstream task ID and only queries the original task.') }}</span></div>
          <p v-else-if="admin && current.task.billing.state === 'manual_review' && current.task.status === 'unknown'" class="mt-3 text-xs text-amber-700">{{ tr('当前记录没有可用的上游任务 ID，无法自动核对；请在“绑定原任务继续查询”中填写已有上游任务 ID。','No upstream task ID is recorded, so automatic reconciliation is unavailable. Enter the existing upstream task ID under “Bind existing task and resume”.') }}</p>

        <div class="rounded-xl border border-amber-200 bg-amber-50/50 p-4 dark:border-amber-400/20 dark:bg-amber-400/5">
          <h4 class="font-semibold">{{ tr('人工核对与账务操作', 'Manual review and accounting') }}</h4>
          <p class="mt-1 text-xs leading-5 text-gray-600 dark:text-gray-300">
            {{ tr('核对任务时填写最终实收总额。全额退回会释放预留并退还已扣费用。核对后停止自动处理，保留原始账务记录。', 'Review sets the final net charge. Returning all releases holds and refunds charges. Review stops automatic processing and preserves the ledger.') }}
          </p>
          <fieldset class="mt-3 grid min-w-0 gap-3 sm:grid-cols-2" :disabled="busy || loading">
            <select v-model="action" class="input" :aria-label="tr('操作类型', 'Action')"><option value="review">{{ tr('核对任务状态与费用','Review status and charge') }}</option><option value="cost">{{ tr('核实供应商成本','Verify supplier cost') }}</option><option value="reconcile">{{ tr('绑定原任务继续查询','Bind original task and resume') }}</option><option value="refund">{{ tr('部分退款（已结算任务）','Partial refund (settled tasks)') }}</option></select>
            <template v-if="action === 'review'">
              <select v-model="decision" class="input" :aria-label="tr('任务状态', 'Task status')"><option value="failed">{{ tr('失败','Failed') }}</option><option value="completed">{{ tr('已完成','Completed') }}</option></select>
              <select v-model="disposition" class="input" :aria-label="tr('账务处理', 'Billing action')"><option value="refund">{{ tr('全额退回 / 释放预留','Return all / release hold') }}</option><option value="charge">{{ tr('按核对金额扣费','Set final charge') }}</option><option value="keep">{{ tr('保留已扣费用，释放剩余预留','Keep net charge; release hold') }}</option></select>
              <input v-if="disposition === 'charge'" v-model="amount" class="input" inputmode="decimal" :placeholder="tr('最终实收金额（不超过最高收费）','Final net charge (within task maximum)')" />
            </template>
            <template v-else-if="action === 'reconcile'"><input v-model="upstream" class="input" :placeholder="tr('上游任务 ID（已受理时）','Existing upstream task ID')" /></template>
            <input v-else v-model="amount" class="input" inputmode="decimal" :placeholder="tr('金额 USD','Amount USD')" />
            <input v-model="reason" class="input sm:col-span-2" :placeholder="tr('操作原因 / 核对凭据（必填）','Reason / evidence (required)')" />

            <p v-if="targetCharge != null" class="self-center text-sm tabular-nums" data-testid="net-change">
              {{ tr('实收变更', 'Net charge') }} <strong>{{ netChargeText(current.task) }} → ${{ amountText(targetCharge) }}</strong>
            </p>
            <p v-if="targetCharge != null && targetCharge < 0n" class="text-xs text-rose-700 dark:text-rose-300">{{ tr('退款不能超过当前实收。', 'Refund exceeds the net charge.') }}</p>
            <button class="btn btn-primary" :disabled="busy || loading || !reason.trim() || (targetCharge != null && targetCharge < 0n)" data-testid="accounting-submit" @click="run(current)">
              {{ busy ? tr('正在执行…', 'Working…') : tr('执行并刷新', 'Apply and refresh') }}
            </button>
          </fieldset>
        </div>
      </section>
    </div>
  </BaseDialog>
</template>

<style scoped>
dt { @apply text-gray-500 dark:text-gray-400; }
dd { @apply mt-1 font-medium tabular-nums; }
.evidence details { @apply rounded-xl border-gray-200 dark:border-dark-600; }
.evidence summary { @apply text-sm font-medium; }
.evidence pre { @apply mt-3 rounded-lg bg-gray-50 p-3 leading-5 text-gray-700 dark:bg-dark-900 dark:text-gray-200; }
.evidence .btn { @apply rounded-lg px-3 py-2 text-xs; }
</style>
