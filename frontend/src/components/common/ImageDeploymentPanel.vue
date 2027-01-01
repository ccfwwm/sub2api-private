<template>
  <button
    type="button" class="inline-flex items-center gap-1.5 text-xs text-gray-500 hover:text-primary-600 dark:text-dark-400"
    :title="latest ? '新版本 ' + latest : '系统版本'" @click="show"
  >
    {{ current || '…' }}
    <span v-if="latest" class="h-2 w-2 rounded-full bg-red-500" aria-label="有新版本"></span>
  </button>
  <BaseDialog :show="open" title="系统版本" @close="close">
    <div class="space-y-5 text-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <div class="text-xs text-gray-500 dark:text-dark-400">当前版本</div>
          <strong class="text-xl tabular-nums">{{ current || '…' }}</strong>
        </div>
        <button class="btn btn-secondary btn-sm" :disabled="loading || checkingRelease || busy" @click="checkUpdates(true)">
          {{ loading || checkingRelease ? '正在检查…' : '检查更新' }}
        </button>
      </div>
      <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-if="releaseError" role="status" class="text-amber-700 dark:text-amber-400">暂时无法检查 GitHub 正式版，请稍后重试。</p>
      <div v-if="showPublished && !running" class="space-y-1 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
        <a :href="'https://github.com/ccfwwm/sub2api-private/releases/tag/' + published"
           target="_blank" rel="noopener noreferrer" class="text-primary-600">{{ published }} 已发布，查看更新日志 ↗</a>
        <p v-if="loading">正在核对主机状态…</p>
        <p v-else-if="error || !state?.current">暂时无法确认此版本能否在线更新。</p>
        <p v-else>
          暂不可在线更新。请核对版本暂存和迁移清单。如有新增迁移，请按原流程独立审核并通过 GitHub Actions 演练和升级。
        </p>
      </div>
      <button v-if="changed && !running && !error" class="btn btn-primary btn-sm" @click="reload">刷新页面加载当前版本</button>
      <div v-if="job" role="status" class="space-y-1 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
        <div class="flex items-center justify-between gap-2">
          <strong>{{ job.action === 'rollback' ? '回退' : '更新' }}至 {{ job.version }}</strong>
          <span :class="{ 'text-red-600': job.status.startsWith('failed') }">{{ statusText }}</span>
        </div>
        <p v-if="running" class="text-xs">关闭窗口后任务仍会继续。</p>
      </div>
      <template v-if="state?.enabled && !running && !error">
        <div class="space-y-3">
          <div v-if="!available && !releaseError && !checkingRelease && published && !publishedUpdate && !job?.status.startsWith('failed')">
            当前已是最新版本
          </div>
          <div v-else-if="!available" class="text-gray-500 dark:text-dark-400">暂无可在线更新的版本</div>
          <template v-else>
            <label class="block font-medium" for="release-version">在线更新</label>
            <select id="release-version" v-model="target" class="input w-full" :disabled="busy" @change="pending = null">
              <option v-for="(release, i) in state.releases" :key="release.version" :value="release.version">
                {{ release.version }}{{ i === 0 ? ' · 最新可在线更新版本' : '' }}
              </option>
            </select>
            <div v-if="selected?.notes" class="max-h-48 overflow-auto whitespace-pre-wrap break-words text-gray-600 dark:text-dark-300">{{ selected.notes }}</div>
            <a :href="'https://github.com/ccfwwm/sub2api-private/releases/tag/' + target"
               target="_blank" rel="noopener noreferrer" class="text-primary-600">查看完整更新日志 ↗</a>
            <button class="btn btn-primary w-full" :disabled="disabled || !target" @click="pending = 'deploy'">在线更新</button>
          </template>
        </div>
        <div class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
          <label for="rollback-version" class="block font-medium">版本回退</label>
          <div v-if="state.rollbacks.length" class="flex gap-2">
            <select id="rollback-version" v-model="previous" class="input min-w-0 flex-1" :disabled="busy" @change="pending = null">
              <option v-for="(tag, i) in state.rollbacks" :key="tag" :value="tag">{{ tag }}{{ i === 0 ? ' · 最近可用' : '' }}</option>
            </select>
            <button class="btn btn-secondary" :disabled="disabled || !previous" @click="pending = 'rollback'">回退版本</button>
          </div>
          <p v-else class="text-gray-500">暂无兼容的历史镜像</p>
        </div>
        <div v-if="pending" class="space-y-3 rounded-lg bg-amber-50 p-4 dark:bg-amber-900/20">
          <strong>确认{{ pending === 'deploy' ? '更新' : '回退' }} {{ current }} → {{ destination }}？</strong>
          <p>目标版本通过健康检查后将切换流量。版本回退会保留数据库写入。</p>
          <p v-if="legacy">此版本没有新版在线更新面板，后续升级需通过 GitHub Actions 操作。</p>
          <div class="flex justify-end gap-2">
            <button class="btn btn-secondary" :disabled="busy" @click="pending = null">取消</button>
            <button class="btn btn-primary" :disabled="disabled" @click="submit">{{ busy ? '提交中…' : '确认执行' }}</button>
          </div>
        </div>
      </template>
    </div>
  </BaseDialog>
  <Teleport to="body"><TotpStepUpDialog :controller="stepUp" /></Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { getImageDeployment, requestImageDeployment, type ImageDeploymentState } from '@/api/admin/system'
import { useStepUp, StepUpCancelledError } from '@/composables/useStepUp'
import { useAppStore } from '@/stores'
import BaseDialog from './BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { checkPublishedRelease, newerVersion, releaseCheckInterval } from './imageReleaseCheck'

const props = defineProps<{ version?: string }>()
const app = useAppStore()
const stepUp = useStepUp()
const open = ref(false)
const target = ref('')
const previous = ref('')
const pending = ref<'deploy' | 'rollback' | null>(null)
const loading = ref(false)
const checkingRelease = ref(false)
const releaseError = ref(false)
const published = ref<string>()
const busy = ref(false)
const error = ref('')
const state = ref<ImageDeploymentState | null>(null)
const job = computed(() => state.value?.job)
const running = computed(() => ['queued', 'running'].includes(job.value?.status || ''))
const disabled = computed(() => busy.value || loading.value || running.value || !!error.value || !state.value?.current || job.value?.status === 'failed_needs_inspection')
const original = computed(() => props.version ? 'v' + props.version.replace(/^v/, '') : '')
const current = computed(() => state.value?.current || original.value)
const changed = computed(() => original.value && current.value !== original.value)
const available = computed(() => error.value ? undefined : state.value?.releases[0]?.version)
const publishedUpdate = computed(() => newerVersion(published.value, current.value) ? published.value : undefined)
const showPublished = computed(() => current.value
  ? newerVersion(published.value, available.value || current.value)
  : !!published.value)
const latest = computed(() => showPublished.value ? publishedUpdate.value : available.value)
const selected = computed(() => state.value?.releases.find(r => r.version === target.value))
const destination = computed(() => pending.value === 'deploy' ? target.value : previous.value)
const legacy = computed(() => /^v(0\.|1\.[0-4]\.)/.test(destination.value))
const labels: Record<string, string> = {
  received: '等待执行', validating: '校验版本', pulling_validated_images: '拉取镜像',
  starting_candidate: '启动并检查新版本', switching_ingress: '切换流量',
  draining_previous: '等待原有请求完成', application_rollback: '正在恢复原版本',
  succeeded: '已完成', failed_rolled_back: '切换失败，已恢复原版本',
  failed: '任务失败，请检查部署记录', failed_needs_inspection: '请先检查服务器部署状态'
}
const statusText = computed(() => labels[(running.value ? job.value?.phase : job.value?.status) || ''] || '执行中')
let hostTimer: ReturnType<typeof setTimeout>
let releaseTimer: ReturnType<typeof setTimeout>
let disposed = false

async function refreshRelease(force: boolean) {
  if (disposed || checkingRelease.value) return
  clearTimeout(releaseTimer)
  checkingRelease.value = true
  try {
    const tag = await checkPublishedRelease(force)
    if (disposed) return
    published.value = tag
    releaseError.value = false
  } catch {
    published.value = undefined
    releaseError.value = true
  } finally {
    checkingRelease.value = false
    if (!disposed && !document.hidden) {
      releaseTimer = setTimeout(() => refreshRelease(false), releaseCheckInterval)
    }
  }
  if (disposed || !publishedUpdate.value || running.value) return
  try {
    if (sessionStorage.getItem('notified_release') === publishedUpdate.value) return
    sessionStorage.setItem('notified_release', publishedUpdate.value)
  } catch {
    // The version indicator still works when session storage is unavailable.
    return
  }
  if (!open.value) app.showInfo('发现新版本 ' + publishedUpdate.value + '，点击左上角版本号查看详情')
}

async function readHost() {
  const next = await getImageDeployment()
  if (!next.enabled || !Array.isArray(next.releases) || !Array.isArray(next.rollbacks)) throw new Error()
  if (next.job && !['queued', 'running', 'succeeded', 'failed', 'failed_rolled_back', 'failed_needs_inspection'].includes(next.job.status)) throw new Error()
  if (!next.current && !['queued', 'running'].includes(next.job?.status || '')) throw new Error()
  return next
}

async function refreshHost() {
  if (busy.value || loading.value || disposed || !open.value || document.hidden) return
  clearTimeout(hostTimer)
  loading.value = true
  try {
    const next = await readHost()
    if (disposed) return
    if (next.current !== state.value?.current || next.job?.id !== job.value?.id || next.job?.status !== job.value?.status) pending.value = null
    state.value = next
    error.value = ''
    if (!selected.value) {
      target.value = next.releases[0]?.version || ''
      if (pending.value === 'deploy') pending.value = null
    }
    if (!next.rollbacks.includes(previous.value)) {
      previous.value = next.rollbacks[0] || ''
      if (pending.value === 'rollback') pending.value = null
    }
  } catch {
    error.value = '无法检查部署状态，请稍后重试。'
    pending.value = null
  } finally {
    loading.value = false
    if (!disposed && open.value && !document.hidden) {
      hostTimer = setTimeout(refreshHost, running.value ? 5000 : releaseCheckInterval)
    }
  }
}
function checkUpdates(force = false) {
  void refreshRelease(force)
  void refreshHost()
}
function visibilityChanged() {
  if (document.hidden) {
    clearTimeout(hostTimer)
    clearTimeout(releaseTimer)
    pending.value = null
  } else {
    checkUpdates()
  }
}
function show() {
  open.value = true
  checkUpdates()
}
function close() {
  open.value = false
  pending.value = null
  clearTimeout(hostTimer)
}
function reload() {
  app.clearVersionCache()
  window.location.reload()
}
async function submit() {
  if (!pending.value || disabled.value || !state.value || !destination.value) return
  if (pending.value === 'deploy' ? !selected.value : !state.value.rollbacks.includes(destination.value)) return
  const payload = { action: pending.value, version: destination.value, current_version: current.value, confirm: true }
  busy.value = true
  clearTimeout(hostTimer)
  try {
    const result = await stepUp.run(async () => {
      // Recheck immediately before POST, including a replay after TOTP.
      const host = await readHost()
      const allowed = payload.action === 'deploy'
        ? host.releases.some(release => release.version === payload.version)
        : host.rollbacks.includes(payload.version)
      if (disposed || !open.value || document.hidden || pending.value !== payload.action ||
          destination.value !== payload.version || host.current !== payload.current_version ||
          host.job?.id !== job.value?.id || host.job?.status !== job.value?.status || !allowed) {
        throw new Error('Deployment state changed')
      }
      return requestImageDeployment(payload)
    })
    state.value.job = result.job
  } catch (err) {
    if (!(err instanceof StepUpCancelledError)) app.showError('提交未确认，请核对权限和部署状态后重试。')
  } finally {
    busy.value = false
    pending.value = null
    await refreshHost()
  }
}
onMounted(() => {
  document.addEventListener('visibilitychange', visibilityChanged)
  if (!document.hidden) releaseTimer = setTimeout(() => refreshRelease(false), 1500)
})
onBeforeUnmount(() => {
  disposed = true
  clearTimeout(hostTimer)
  clearTimeout(releaseTimer)
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>
