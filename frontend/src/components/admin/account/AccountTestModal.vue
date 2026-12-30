<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.testAccountConnection')"
    :width="isMediaAccount ? 'workspace' : 'wide'"
    @close="handleClose"
  >
    <div class="space-y-4">
      <!-- Account Info Card -->
      <div
        v-if="account"
        class="flex items-center justify-between rounded-xl border border-gray-200 bg-gradient-to-r from-gray-50 to-gray-100 p-3 dark:border-dark-500 dark:from-dark-700 dark:to-dark-600"
      >
        <div class="flex items-center gap-3">
          <div
            class="flex h-10 w-10 items-center justify-center rounded-lg bg-gradient-to-br from-primary-500 to-primary-600"
          >
            <Icon name="play" size="md" class="text-white" :stroke-width="2" />
          </div>
          <div>
            <div class="font-semibold text-gray-900 dark:text-gray-100">{{ account.name }}</div>
            <div class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
              <span
                class="rounded bg-gray-200 px-1.5 py-0.5 text-[10px] font-medium uppercase dark:bg-dark-500"
              >
                {{ account.type }}
              </span>
              <span>{{ t('admin.accounts.account') }}</span>
            </div>
          </div>
        </div>
        <span
          :class="[
            'rounded-full px-2.5 py-1 text-xs font-semibold',
            account.status === 'active'
              ? 'bg-green-100 text-green-700 dark:bg-green-500/20 dark:text-green-400'
              : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'
          ]"
        >
          {{ account.status }}
        </span>
      </div>

      <div class="space-y-2">
        <label class="text-sm font-medium">{{ tr('测试类型', 'Test type') }}</label>
        <select v-model="testKind" class="input" :disabled="status === 'connecting'">
          <option value="connection">{{ tr('连接检查（不生成）', 'Connection check (no generation)') }}</option>
          <option value="discovery">{{ tr('模型发现（不生成）', 'Model discovery (no generation)') }}</option>
          <option value="minimal">{{ tr('最小生成', 'Minimum generation') }}</option>
          <option value="custom">{{ tr('自定义生成', 'Custom generation') }}</option>
        </select>
        <p class="text-xs text-gray-500">{{ tr('生成测试不扣用户余额，上游可能收费。每次仅提交一次，失败后由你决定是否再次测试。', 'Tests do not charge user balances. Upstream providers may charge. Each test submits once; you decide whether to retry.') }}</p>
      </div>
      <div v-if="isMediaAccount && testKind === 'custom'" class="space-y-2">
        <label class="text-sm">{{ tr('操作', 'Operation') }}<select v-model="testOperation" class="input"><option v-for="op in mediaCapability?.operations" :key="op">{{ op }}</option></select></label>
        <TextArea v-model="customParameters" :label="tr('参数 JSON（可选）', 'Parameters JSON (optional)')" rows="3" :disabled="status === 'connecting'" />
      </div>
      <div v-if="savedTest" class="min-w-0 space-y-1 overflow-hidden rounded-lg border p-3 text-xs">
        <div>{{ savedTest.test_kind }} · {{ tr('公开模型','Public model') }} {{ savedTest.model }} · {{ tr('上游模型','Upstream model') }} {{ savedTest.upstream_model || savedTest.request?.upstream_model || savedTest.model }} · {{ savedTest.operation }} · {{ savedTest.status }} · {{ savedTest.stage || tr('阶段未知','stage unknown') }}</div>
        <div class="break-all font-mono text-gray-500">{{ tr('测试记录 ID', 'Test record ID') }}: {{ savedTest.test_id }}</div>
        <div>{{ tr('开始时间', 'Started') }}: {{ new Date(savedTest.started_at).toLocaleString() }} · {{ Math.max(0, Math.round((new Date(savedTest.completed_at || Date.now()).getTime() - new Date(savedTest.started_at).getTime()) / 1000)) }} s</div>
        <div v-if="savedTest.upstream_task_id">{{ tr('上游任务', 'Upstream task') }}: {{ savedTest.upstream_task_id }} · {{ savedTest.upstream_status }}</div>
        <pre class="max-h-44 overflow-auto whitespace-pre-wrap break-all">{{ JSON.stringify(savedTest.request, null, 2) }}</pre>
        <div v-if="savedTest.config_changed" class="text-amber-600">{{ tr('配置已变化，结果对应旧配置。', 'Configuration changed; result belongs to previous settings.') }}</div>
        <button type="button" class="text-primary-600" @click="viewSavedTest(savedTest.test_id)">{{ tr('刷新记录', 'Refresh record') }}</button>
        <button v-if="savedTest.status === 'unknown' && savedTest.upstream_task_id" type="button" class="ml-3 text-amber-700" @click="recoverSavedTest(savedTest.test_id)">{{ tr('恢复查询', 'Recover query') }}</button>
      </div>
      <!-- Grok: mode first, then optional model / mode params -->
      <div v-if="isGrokAccount" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.grok.testMode') }}
        </label>
        <Select
          v-model="grokTestMode"
          :options="grokTestModeOptions"
          :disabled="status === 'connecting'"
        />
        <p class="text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.accounts.grok.testModeHint') }}
        </p>
      </div>

      <div v-if="showModelSelect" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.selectTestModel') }}
        </label>
        <Select
          v-model="selectedModelId"
          :options="modelOptionsForMode"
          :disabled="loadingModels || status === 'connecting'"
          value-key="id"
          label-key="display_name"
          searchable
          creatable
          :creatable-prefix="t('admin.accounts.useCustomTestModel')"
          :placeholder="loadingModels ? t('common.loading') + '...' : t('admin.accounts.selectTestModel')"
        />
        <p
          v-if="!loadingModels && modelOptionsForMode.length === 0"
          class="text-xs text-amber-600 dark:text-amber-400"
        >
          {{ t('admin.accounts.emptyTestModelsHint') }}
        </p>
      </div>

      <p v-if="isMediaAccount && mediaCapability" class="rounded-lg bg-primary-50 p-3 text-sm break-all dark:bg-primary-950">
        {{ tr('公开模型','Public model') }}：{{ mediaCapability.model }}<br />
        {{ tr('上游模型（实际发送）','Upstream model (sent)') }}：{{ mediaCapability.upstream_model || mediaCapability.model }}
      </p>
      <div v-if="isOpenAIAccount" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.openai.testMode') }}
        </label>
        <Select
          v-model="testMode"
          :options="openAITestModeOptions"
          :disabled="status === 'connecting'"
        />
      </div>

      <div v-if="supportsPromptInput" class="space-y-1.5">
        <button type="button" class="text-xs text-primary-600" :disabled="status === 'connecting'" @click="resetPrompt">{{ tr('恢复默认提示词', 'Restore default prompt') }}</button>
        <TextArea
          v-model="testPrompt"
          :label="promptInputLabel"
          :placeholder="promptInputPlaceholder"
          :hint="promptInputHint"
          :disabled="status === 'connecting'"
          rows="3"
        />
      </div>
      <p
        v-else-if="isGrokAccount && promptInputHint"
        class="text-xs text-gray-500 dark:text-gray-400"
      >
        {{ promptInputHint }}
      </p>

      <!-- Optional media uploads for real generation / transcription -->
      <div v-if="supportsImageUpload" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ imageUploadLabel }}
        </label>
        <div class="flex items-center gap-3">
          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            :disabled="status === 'connecting'"
            @click="imageFileInput?.click()"
          >
            {{ t('admin.accounts.grok.chooseImageFile') }}
          </button>
          <span class="min-w-0 truncate text-xs text-gray-500 dark:text-gray-400">
            {{
              uploadImageName
                ? t('common.selectedFile', { name: uploadImageName })
                : t('common.noFileSelected')
            }}
          </span>
          <input
            ref="imageFileInput"
            type="file"
            accept="image/png,image/jpeg,image/webp,image/gif"
            class="hidden"
            :disabled="status === 'connecting'"
            @change="onImageFileChange"
          />
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400">{{ imageUploadHint }}</p>
        <div v-if="uploadImagePreview" class="overflow-hidden rounded-lg border border-gray-200 dark:border-dark-500">
          <img
            :src="uploadImagePreview"
            :alt="t('admin.accounts.grok.uploadPreviewAlt')"
            class="max-h-40 w-full object-contain bg-gray-50 dark:bg-dark-700"
          />
        </div>
      </div>

      <div v-if="supportsAudioUpload" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.grok.audioUploadLabel') }}
        </label>
        <div class="flex items-center gap-3">
          <button
            type="button"
            class="btn btn-secondary btn-sm shrink-0"
            :disabled="status === 'connecting'"
            @click="audioFileInput?.click()"
          >
            {{ t('admin.accounts.grok.chooseAudioFile') }}
          </button>
          <span class="min-w-0 truncate text-xs text-gray-500 dark:text-gray-400">
            {{
              uploadAudioName
                ? t('common.selectedFile', { name: uploadAudioName })
                : t('common.noFileSelected')
            }}
          </span>
          <input
            ref="audioFileInput"
            type="file"
            accept="audio/*,.wav,.mp3,.m4a,.ogg,.webm"
            class="hidden"
            :disabled="status === 'connecting'"
            @change="onAudioFileChange"
          />
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.grok.audioUploadHint') }}</p>
      </div>

      <!-- Terminal Output -->
      <div class="group relative">
        <div
          ref="terminalRef"
          class="max-h-[240px] min-h-[120px] overflow-y-auto rounded-xl border border-gray-700 bg-gray-900 p-4 font-mono text-sm dark:border-gray-800 dark:bg-black"
        >
          <!-- Status Line -->
          <div v-if="status === 'idle'" class="flex items-center gap-2 text-gray-500">
            <Icon name="play" size="sm" :stroke-width="2" />
            <span>{{ t('admin.accounts.readyToTest') }}</span>
          </div>
          <div v-else-if="status === 'connecting'" class="flex items-center gap-2 text-yellow-400">
            <Icon name="refresh" size="sm" class="animate-spin" :stroke-width="2" />
            <span>{{ t('admin.accounts.connectingToApi') }}</span>
          </div>

          <!-- Output Lines -->
          <div v-for="(line, index) in outputLines" :key="index" :class="line.class">
            {{ line.text }}
          </div>

          <!-- Streaming Content -->
          <div v-if="streamingContent" class="text-green-400">
            {{ streamingContent }}<span class="animate-pulse">_</span>
          </div>

          <!-- Result Status -->
          <div
            v-if="status === 'success'"
            class="mt-3 flex items-center gap-2 border-t border-gray-700 pt-3 text-green-400"
          >
            <Icon name="check" size="sm" :stroke-width="2" />
            <span>{{ t('admin.accounts.testCompleted') }}</span>
          </div>
          <div
            v-else-if="status === 'error'"
            class="mt-3 flex items-center gap-2 border-t border-gray-700 pt-3 text-red-400"
          >
            <Icon name="x" size="sm" :stroke-width="2" />
            <span>{{ errorMessage }}</span>
          </div>
        </div>

        <!-- Copy Button -->
        <button
          v-if="outputLines.length > 0"
          @click="copyOutput"
          class="absolute right-2 top-2 rounded-lg bg-gray-800/80 p-1.5 text-gray-400 opacity-0 transition-all hover:bg-gray-700 hover:text-white group-hover:opacity-100"
          :title="t('admin.accounts.copyOutput')"
        >
          <Icon name="link" size="sm" :stroke-width="2" />
        </button>
      </div>

      <div v-if="generatedImages.length > 0" class="space-y-2">
        <div class="text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('admin.accounts.imagePreview') }}
        </div>
        <div class="flex flex-wrap justify-center gap-3">
          <div
            v-for="(image, index) in generatedImages"
            :key="`${image.source || image.url}-${index}`"
            class="group/img relative cursor-pointer overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm transition hover:border-primary-300 hover:shadow-md dark:border-dark-500 dark:bg-dark-700"
            @click="previewImageUrl = image.url"
          >
            <img
              :src="image.url"
              :alt="t('admin.accounts.imagePreviewAlt', { index: index + 1 })"
              class="max-h-[360px] w-full object-contain"
              @error="previewErrors[image.source || image.url] = true"
              @load="delete previewErrors[image.source || image.url]"
            />
            <div class="absolute inset-0 flex items-center justify-center bg-black/0 transition-colors group-hover/img:bg-black/20">
              <Icon name="eye" size="lg" class="text-white opacity-0 drop-shadow-lg transition-opacity group-hover/img:opacity-100" :stroke-width="2" />
            </div>
            <div class="border-t border-gray-100 px-3 py-1.5 text-xs text-gray-500 dark:border-dark-500 dark:text-gray-300">
              {{ image.mimeType || 'image/*' }}
              <p v-if="previewErrors[image.source || image.url]" role="alert" class="mt-2 text-orange-600 dark:text-orange-300">{{ previewErrorHint }}</p>
              <button v-if="previewErrors[image.source || image.url]" type="button" class="mr-3 text-primary-500" @click.stop="retryPreview('image', image)">{{ tr('重试预览', 'Retry preview') }}</button>
              <a v-if="previewErrors[image.source || image.url]" :href="image.url" :download="`test-image-${index + 1}`" class="text-primary-500">{{ tr('下载图片', 'Download image') }}</a>
            </div>
          </div>
        </div>
      </div>

      <div v-if="generatedAudios.length > 0" class="space-y-2">
        <div class="text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('admin.accounts.audioPreview') }}
        </div>
        <div
          v-for="(audio, index) in generatedAudios"
          :key="`audio-${index}`"
          class="rounded-xl border border-gray-200 bg-white p-3 dark:border-dark-500 dark:bg-dark-700"
        >
          <audio :src="audio.url" controls preload="metadata" class="w-full" @error="previewErrors[audio.source || audio.url] = true" @loadedmetadata="delete previewErrors[audio.source || audio.url]" />
          <div class="mt-1 text-xs text-gray-500 dark:text-gray-300">{{ audio.mimeType || 'audio/*' }}</div>
          <p v-if="previewErrors[audio.source || audio.url]" role="alert" class="mt-2 text-xs text-orange-600 dark:text-orange-300">{{ previewErrorHint }}</p>
          <button v-if="previewErrors[audio.source || audio.url]" type="button" class="mr-3 text-xs text-primary-500" @click="retryPreview('audio', audio)">{{ tr('重试预览', 'Retry preview') }}</button>
          <a v-if="previewErrors[audio.source || audio.url]" :href="audio.url" :download="`test-audio-${index + 1}`" class="text-xs text-primary-500">{{ tr('下载音频', 'Download audio') }}</a>
        </div>
      </div>

      <div v-if="generatedVideos.length > 0" class="space-y-2">
        <div class="text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('admin.accounts.videoPreview') }}
        </div>
        <div
          v-for="(video, index) in generatedVideos"
          :key="`video-${index}`"
          class="overflow-hidden rounded-xl border border-gray-200 bg-black dark:border-dark-500"
        >
          <video :src="video.url" controls preload="metadata" class="max-h-[360px] w-full" @error="previewErrors[video.source || video.url] = true" @loadedmetadata="delete previewErrors[video.source || video.url]" />
          <div class="border-t border-gray-100 bg-white px-3 py-1.5 text-xs text-gray-500 dark:border-dark-500 dark:bg-dark-700 dark:text-gray-300">
            {{ video.mimeType || 'video/*' }}
            <p v-if="previewErrors[video.source || video.url]" role="alert" class="mt-2 text-orange-600 dark:text-orange-300">{{ previewErrorHint }}</p>
            <button v-if="previewErrors[video.source || video.url]" type="button" class="mr-3 text-primary-500" @click="retryPreview('video', video)">{{ tr('重试预览', 'Retry preview') }}</button>
            <a v-if="previewErrors[video.source || video.url]" :href="video.url" :download="`test-video-${index + 1}`" class="text-primary-500">{{ tr('下载视频', 'Download video') }}</a>
          </div>
        </div>
      </div>

      <!-- Image Lightbox -->
      <Teleport to="body">
        <Transition name="fade">
          <div
            v-if="previewImageUrl"
            class="fixed inset-0 z-[100] flex items-center justify-center bg-black/80 p-4"
            @click.self="previewImageUrl = ''"
          >
            <button
              class="absolute right-4 top-4 rounded-full bg-black/50 p-2 text-white transition-colors hover:bg-black/70"
              @click="previewImageUrl = ''"
            >
              <Icon name="x" size="lg" :stroke-width="2" />
            </button>
            <img
              :src="previewImageUrl"
              :alt="t('admin.accounts.imageLightboxAlt')"
              class="max-h-[90vh] max-w-[90vw] rounded-lg object-contain shadow-2xl"
            />
          </div>
        </Transition>
      </Teleport>

      <!-- Test Info -->
      <div class="flex items-center justify-between px-1 text-xs text-gray-500 dark:text-gray-400">
        <div class="flex items-center gap-3">
          <span class="flex items-center gap-1">
            <Icon name="grid" size="sm" :stroke-width="2" />
            {{ t('admin.accounts.testModel') }}
          </span>
        </div>
        <span class="flex items-center gap-1">
          <Icon name="chat" size="sm" :stroke-width="2" />
          {{ testModeSummary }}
        </span>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button
          @click="handleClose"
          class="rounded-lg bg-gray-100 px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-200 dark:bg-dark-600 dark:text-gray-300 dark:hover:bg-dark-500"
        >
          {{ t('common.close') }}
        </button>
        <button
          @click="startTest"
          :disabled="!canStartTest"
          :class="[
            'flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition-all',
            !canStartTest
              ? 'cursor-not-allowed bg-primary-400 text-white'
              : status === 'success'
                ? 'bg-green-500 text-white hover:bg-green-600'
                : status === 'error'
                  ? 'bg-orange-500 text-white hover:bg-orange-600'
                  : 'bg-primary-500 text-white hover:bg-primary-600'
          ]"
        >
          <Icon
            v-if="status === 'connecting'"
            name="refresh"
            size="sm"
            class="animate-spin"
            :stroke-width="2"
          />
          <Icon v-else-if="status === 'idle'" name="play" size="sm" :stroke-width="2" />
          <Icon v-else name="refresh" size="sm" :stroke-width="2" />
          <span>
            {{
              status === 'connecting'
                ? t('admin.accounts.testing')
                : status === 'idle'
                  ? t('admin.accounts.startTest')
                  : t('admin.accounts.retry')
            }}
          </span>
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch, nextTick, onBeforeUnmount } from 'vue'
import { accountMediaCapabilities } from '@/types/media'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import TextArea from '@/components/common/TextArea.vue'
import { Icon } from '@/components/icons'
import { useClipboard } from '@/composables/useClipboard'
import { buildApiUrl } from '@/api/client'
import { getAPIBaseURL } from '@/api/url'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import { adminAPI } from '@/api/admin'
import type { Account, ClaudeModel } from '@/types'

const { t, locale } = useI18n()
const tr = (zh: string, en: string) => (locale?.value ?? 'zh').startsWith('zh') ? zh : en
const { copyToClipboard } = useClipboard()

interface OutputLine {
  text: string
  class: string
}

interface PreviewMedia {
  url: string
  source?: string
  mimeType?: string
}

const props = defineProps<{
  show: boolean
  account: Account | null
  initialModelId?: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const terminalRef = ref<HTMLElement | null>(null)
const status = ref<'idle' | 'connecting' | 'success' | 'error'>('idle')
const outputLines = ref<OutputLine[]>([])
const streamingContent = ref('')
const errorMessage = ref('')
const availableModels = ref<ClaudeModel[]>([])
const selectedModelId = ref('')
const testPrompt = ref('')
const testKind = ref<'connection' | 'discovery' | 'minimal' | 'custom'>('minimal')
const customParameters = ref('{}')
const testOperation = ref('')
interface SavedTest {
  test_id: string; model: string; upstream_model?: string; status: string; test_kind: string; operation: string
  stage?: string; timeout_at?: string; last_polled_at?: string; recovery_count?: number; final_diagnostic?: string
  started_at: string; completed_at?: string; error?: string; config_changed: boolean
  upstream_task_id?: string; upstream_status?: string; request: Record<string, unknown>
  artifacts: { type: string; content_url: string; mime_type?: string; available: boolean }[]
}
const savedTest = ref<SavedTest | null>(null)
const activeTestID = ref('')
const isMediaAccount = computed(() => props.account?.platform === 'imagevideo')
const mediaCapability = computed(() => accountMediaCapabilities(props.account?.extra, props.account?.credentials).find(c => c.model === selectedModelId.value))
const mediaKind = computed(() => isMediaAccount.value ? mediaCapability.value?.media_type || 'text' : supportsImageTest.value ? 'image' : supportsGrokVideoTest.value ? 'video' : 'text')
const defaultPrompt = computed(() => ({text:'请只回复 OK。', image:'A simple blue circle on a plain white background.', video:'A fixed camera watching a blue ball slowly roll across a plain white floor.', audio:'A short quiet instrumental piano melody, no vocals.'})[mediaKind.value as 'text' | 'image' | 'video' | 'audio'] || '请只回复 OK。')
const resetPrompt = () => { testPrompt.value = defaultPrompt.value }
let pollTimer: ReturnType<typeof setTimeout> | undefined
const previewURLs = new Set<string>()
const previewSources = new Set<string>()
let previewGeneration = 0
const previewErrors = ref<Record<string, boolean>>({})
const previewErrorHint = computed(() => tr('产物已生成，但浏览器无法播放。请刷新页面后重新查看记录，或下载文件播放；不会重新生成。', 'The artifact was generated, but this browser cannot play it. Refresh and reopen the record, or download the file; no new generation is submitted.'))
const clearPreviews = () => { ++previewGeneration; for (const url of previewURLs) URL.revokeObjectURL(url); previewURLs.clear(); previewSources.clear(); previewErrors.value = {} }
const stopPolling = () => { if (pollTimer) clearTimeout(pollTimer); pollTimer = undefined }
async function addPreview(type: string, url: string, mimeType?: string) {
  const generation = previewGeneration
  const source = String(url || '').trim()
  if (previewSources.has(source)) return
  const target = type === 'image' ? generatedImages : type === 'video' ? generatedVideos : generatedAudios
  if (!source) {
    const placeholder = `data:text/plain,${encodeURIComponent(tr('产物地址为空', 'The artifact URL is empty'))}`
    target.value.push({ url: placeholder, source: placeholder, mimeType })
    previewErrors.value[placeholder] = true
    return
  }
  let preview = source
  let parsed: URL | null = null
  let apiBase: URL | null = null
  try {
    apiBase = new URL(getAPIBaseURL(), window.location.origin)
    parsed = new URL(source, apiBase)
  } catch { parsed = null }
  const isAccountArtifact = parsed && apiBase && parsed.origin === apiBase.origin && (/^\/api\/v1\/admin\/accounts\//.test(parsed.pathname) || /^\/admin\/accounts\//.test(parsed.pathname))
  try {
    if (isAccountArtifact && parsed) {
      const path = `${parsed.pathname}${parsed.search}`
      const apiPath = path.startsWith('/api/v1') ? path.slice('/api/v1'.length) : path
      const token = localStorage.getItem('auth_token')
      const headers: Record<string, string> = { [ADMIN_UI_REQUEST_HEADER]: '1' }
      if (token) headers.Authorization = `Bearer ${token}`
      const response = await fetch(buildApiUrl(apiPath), { credentials: 'include', headers })
      if (!response.ok) throw new Error(tr('产物预览读取失败', 'Failed to read preview'))
      const blob = await response.blob()
      if (generation !== previewGeneration) return
      preview = URL.createObjectURL(blob); previewURLs.add(preview)
    }
    const index = target.value.findIndex(item => (item.source || item.url) === source)
    const item = {url:preview, source, mimeType}
    if (index >= 0) target.value.splice(index, 1, item)
    else target.value.push(item)
    previewSources.add(source)
    delete previewErrors.value[source]
  } catch {
    if (generation !== previewGeneration) return
    // Keep a visible artifact row when a protected preview cannot be fetched;
    // the browser error state explains the problem without resubmitting a test.
    const index = target.value.findIndex(item => (item.source || item.url) === source)
    const item = {url:source, source, mimeType}
    if (index >= 0) target.value.splice(index, 1, item)
    else target.value.push(item)
    previewErrors.value[source] = true
  }
}
async function retryPreview(type: string, item: PreviewMedia) {
  const source = item.source || item.url
  if (previewURLs.delete(item.url)) URL.revokeObjectURL(item.url)
  if (previewImageUrl.value === item.url) previewImageUrl.value = ''
  const target = type === 'image' ? generatedImages : type === 'video' ? generatedVideos : generatedAudios
  const index = target.value.findIndex(candidate => (candidate.source || candidate.url) === source)
  if (index >= 0) target.value.splice(index, 1)
  previewSources.delete(source)
  delete previewErrors.value[source]
  await addPreview(type, source, item.mimeType)
}
async function applySavedTest(result: SavedTest) {
  savedTest.value = result
  activeTestID.value = result.test_id
  status.value = ['queued', 'submitting', 'in_progress'].includes(result.status) ? 'connecting' : result.status === 'completed' ? 'success' : 'error'
  errorMessage.value = result.error || (result.status === 'unknown' ? tr('上游受理结果待核对，请使用“恢复查询”，不会自动重新提交。', 'Upstream acceptance is uncertain. Use “Recover query”. No new generation is submitted automatically.') : '')
  for (const artifact of result.artifacts || []) if (artifact.available) await addPreview(artifact.type, artifact.content_url, artifact.mime_type)
}
async function viewSavedTest(id = 'latest') {
  if (!props.account || !props.show) return
  const accountID = props.account.id
  try {
    const headers = { Authorization: `Bearer ${localStorage.getItem('auth_token')}`, [ADMIN_UI_REQUEST_HEADER]: '1' }
    if (id === 'latest' && props.initialModelId) {
      const listResponse = await fetch(buildApiUrl(`/admin/accounts/${accountID}/tests?model=${encodeURIComponent(props.initialModelId)}&page=1&page_size=1`), { headers })
      if (listResponse.ok) {
        const listBody = await listResponse.json() as { data?: { items?: SavedTest[] } }
        const latest = listBody.data?.items?.[0]
        if (latest?.test_id) id = latest.test_id
      }
    }
    const response = await fetch(buildApiUrl(`/admin/accounts/${accountID}/tests/${id}`), {headers})
    if (response.status === 404) return
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const body = await response.json()
    if (!props.show || props.account?.id !== accountID) return
    const result = body.data as SavedTest
    await applySavedTest(result)
    if (['queued','submitting','in_progress'].includes(result.status)) pollTimer = setTimeout(() => { void viewSavedTest(result.test_id) }, 3000)
  } catch { errorMessage.value = tr('测试记录读取失败，可重新查看；不会重复生成。','Failed to read test. Reopen to retry viewing; generation is not repeated.') }
}
onBeforeUnmount(() => { stopPolling(); abortStream(); clearPreviews() })
const loadingModels = ref(false)
let abortController: AbortController | null = null
const generatedImages = ref<PreviewMedia[]>([])
const generatedAudios = ref<PreviewMedia[]>([])
const generatedVideos = ref<PreviewMedia[]>([])
const previewImageUrl = ref('')
const testMode = ref<'default' | 'compact'>('default')
const grokTestMode = ref<'text' | 'image' | 'video' | 'search' | 'tts' | 'stt' | 'realtime'>('text')
const uploadImageDataURL = ref('')
const uploadImagePreview = ref('')
const uploadImageName = ref('')
const uploadAudioDataURL = ref('')
const uploadAudioName = ref('')
const imageFileInput = ref<HTMLInputElement | null>(null)
const audioFileInput = ref<HTMLInputElement | null>(null)
const isOpenAIAccount = computed(() => props.account?.platform === 'openai')
const isGrokAccount = computed(() => props.account?.platform === 'grok')
const openAITestModeOptions = computed(() => [
  { value: 'default', label: t('admin.accounts.openai.testModeDefault') },
  { value: 'compact', label: t('admin.accounts.openai.testModeCompact') }
])
const grokTestModeOptions = computed(() => [
  { value: 'text', label: t('admin.accounts.grok.testModeText') },
  { value: 'image', label: t('admin.accounts.grok.testModeImage') },
  { value: 'video', label: t('admin.accounts.grok.testModeVideo') },
  { value: 'search', label: t('admin.accounts.grok.testModeSearch') },
  { value: 'tts', label: t('admin.accounts.grok.testModeTTS') },
  { value: 'stt', label: t('admin.accounts.grok.testModeSTT') },
  { value: 'realtime', label: t('admin.accounts.grok.testModeRealtime') }
])
const prioritizedGeminiModels = ['gemini-3.1-flash-image', 'gemini-2.5-flash-image', 'gemini-3.5-flash', 'gemini-2.5-flash', 'gemini-2.5-pro', 'gemini-3-flash-preview', 'gemini-3-pro-preview', 'gemini-2.0-flash']
const defaultOpenAITextModel = 'gpt-6.3-astra'
const defaultClaudeTextModel = 'claude-opus-5-6'
const defaultAntigravityTextModel = 'gemini-4-carbon'
const supportsGeminiImageTest = computed(() => {
  const modelID = selectedModelId.value.toLowerCase()
  if (!modelID.startsWith('gemini-') || !modelID.includes('-image')) return false

  return props.account?.platform === 'gemini' || props.account?.platform === 'antigravity'
})

const supportsOpenAIImageTest = computed(() => {
  const modelID = selectedModelId.value.toLowerCase()
  if (!modelID.startsWith('gpt-image-')) return false
  return props.account?.platform === 'openai'
})

const isGrokImageModel = (id: string) => {
  const modelID = id.toLowerCase()
  return (
    modelID === 'grok-imagine' ||
    modelID === 'grok-imagine-edit' ||
    modelID.startsWith('grok-imagine-image')
  )
}
const isGrokVideoModel = (id: string) => {
  const modelID = id.toLowerCase()
  return modelID.startsWith('grok-imagine-video') || modelID.startsWith('grok-video')
}
const isGrokTextModel = (id: string) => !isGrokImageModel(id) && !isGrokVideoModel(id)

const supportsGrokImageTest = computed(
  () => isGrokAccount.value && grokTestMode.value === 'image'
)
const supportsGrokVideoTest = computed(
  () => isGrokAccount.value && grokTestMode.value === 'video'
)

const supportsImageTest = computed(
  () => supportsGeminiImageTest.value || supportsOpenAIImageTest.value || supportsGrokImageTest.value
)

// Model select only when the mode needs a model.
const showModelSelect = computed(() => {
  if (!isGrokAccount.value) return true
  return grokTestMode.value === 'text' || grokTestMode.value === 'image' || grokTestMode.value === 'video'
})

const modelOptionsForMode = computed(() => {
  if (!isGrokAccount.value) return availableModels.value
  if (grokTestMode.value === 'image') {
    return availableModels.value.filter((m) => isGrokImageModel(m.id))
  }
  if (grokTestMode.value === 'video') {
    return availableModels.value.filter((m) => isGrokVideoModel(m.id))
  }
  if (grokTestMode.value === 'text') {
    return availableModels.value.filter((m) => isGrokTextModel(m.id))
  }
  return []
})

const supportsPromptInput = computed(() => !['connection', 'discovery'].includes(testKind.value) && (!isGrokAccount.value || !['stt', 'realtime'].includes(grokTestMode.value)))

const supportsImageUpload = computed(
  () => isGrokAccount.value && (grokTestMode.value === 'image' || grokTestMode.value === 'video')
)
const supportsAudioUpload = computed(() => isGrokAccount.value && grokTestMode.value === 'stt')
const imageUploadLabel = computed(() =>
  grokTestMode.value === 'video'
    ? t('admin.accounts.grok.videoFirstFrameLabel')
    : t('admin.accounts.grok.imageUploadLabel')
)

const imageUploadHint = computed(() =>
  grokTestMode.value === 'video'
    ? t('admin.accounts.grok.videoFirstFrameHint')
    : t('admin.accounts.grok.imageUploadHint')
)

const readFileAsDataURL = (file: File): Promise<string> =>
  new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(new Error(t('admin.accounts.grok.fileReadFailed')))
    reader.readAsDataURL(file)
  })

const onImageFileChange = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    uploadImageDataURL.value = ''
    uploadImagePreview.value = ''
    uploadImageName.value = ''
    return
  }
  if (file.size > 6 * 1024 * 1024) {
    errorMessage.value = t('admin.accounts.grok.mediaTooLarge')
    status.value = 'error'
    input.value = ''
    return
  }
  try {
    const dataURL = await readFileAsDataURL(file)
    uploadImageDataURL.value = dataURL
    uploadImagePreview.value = dataURL
    uploadImageName.value = file.name
  } catch {
    uploadImageDataURL.value = ''
    uploadImagePreview.value = ''
    uploadImageName.value = ''
    errorMessage.value = t('admin.accounts.grok.fileReadFailed')
    status.value = 'error'
  }
}

const onAudioFileChange = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    uploadAudioDataURL.value = ''
    uploadAudioName.value = ''
    return
  }
  if (file.size > 6 * 1024 * 1024) {
    errorMessage.value = t('admin.accounts.grok.mediaTooLarge')
    status.value = 'error'
    input.value = ''
    return
  }
  try {
    uploadAudioDataURL.value = await readFileAsDataURL(file)
    uploadAudioName.value = file.name
  } catch {
    uploadAudioDataURL.value = ''
    uploadAudioName.value = ''
    errorMessage.value = t('admin.accounts.grok.fileReadFailed')
    status.value = 'error'
  }
}

const clearMediaUploads = () => {
  uploadImageDataURL.value = ''
  uploadImagePreview.value = ''
  uploadImageName.value = ''
  uploadAudioDataURL.value = ''
  uploadAudioName.value = ''
  if (imageFileInput.value) imageFileInput.value.value = ''
  if (audioFileInput.value) audioFileInput.value.value = ''
}

const promptInputLabel = computed(() => {
  if (supportsGrokVideoTest.value || grokTestMode.value === 'video') {
    return t('admin.accounts.videoPromptLabel')
  }
  if (supportsImageTest.value || grokTestMode.value === 'image') {
    return t('admin.accounts.imagePromptLabel')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchQueryLabel')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTextLabel')
  }
  return tr('提示词', 'Prompt')
})

const promptInputPlaceholder = computed(() => {
  if (grokTestMode.value === 'video') {
    return t('admin.accounts.videoPromptPlaceholder')
  }
  if (grokTestMode.value === 'image' || supportsImageTest.value) {
    return t('admin.accounts.imagePromptPlaceholder')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchQueryPlaceholder')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTextPlaceholder')
  }
  return ''
})

const promptInputHint = computed(() => {
  if (grokTestMode.value === 'video') {
    return t('admin.accounts.videoTestHint')
  }
  if (grokTestMode.value === 'image' || supportsImageTest.value) {
    return t('admin.accounts.imageTestHint')
  }
  if (grokTestMode.value === 'search') {
    return t('admin.accounts.grok.searchTestHint')
  }
  if (grokTestMode.value === 'tts') {
    return t('admin.accounts.grok.ttsTestHint')
  }
  if (grokTestMode.value === 'stt') {
    return t('admin.accounts.grok.sttTestHint')
  }
  if (grokTestMode.value === 'realtime') {
    return t('admin.accounts.grok.realtimeTestHint')
  }
  return ''
})

const testModeSummary = computed(() => {
  if (testKind.value === 'connection') return tr('连接检查', 'Connection check')
  if (testKind.value === 'discovery') return tr('模型发现', 'Model discovery')
  if (isMediaAccount.value) return `${tr('提示词', 'Prompt')}: ${testPrompt.value || defaultPrompt.value}`
  if (isGrokAccount.value) {
    switch (grokTestMode.value) {
      case 'video':
        return t('admin.accounts.videoTestMode')
      case 'image':
        return t('admin.accounts.imageTestMode')
      case 'search':
        return t('admin.accounts.grok.searchTestMode')
      case 'tts':
        return t('admin.accounts.grok.ttsTestMode')
      case 'stt':
        return t('admin.accounts.grok.sttTestMode')
      case 'realtime':
        return t('admin.accounts.grok.realtimeTestMode')
      default:
        return t('admin.accounts.grok.textTestMode')
    }
  }
  if (supportsImageTest.value) return t('admin.accounts.imageTestMode')
  return t('admin.accounts.testPrompt')
})

const canStartTest = computed(() => {
  if (status.value === 'connecting') return false
  if (testKind.value === 'connection' || testKind.value === 'discovery') return true
  if (isMediaAccount.value && (!mediaCapability.value?.template_ref || !mediaCapability.value?.operations?.length)) return false
  if (isGrokAccount.value) {
    if (
      grokTestMode.value === 'search' ||
      grokTestMode.value === 'tts' ||
      grokTestMode.value === 'stt' ||
      grokTestMode.value === 'realtime'
    ) {
      return true // standalone modes (prompt/model optional)
    }
    return Boolean(selectedModelId.value)
  }
  return Boolean(selectedModelId.value)
})

const sortTestModels = (models: ClaudeModel[]) => {
  const priorityMap = new Map(prioritizedGeminiModels.map((id, index) => [id, index]))

  return [...models].sort((a, b) => {
    const aPriority = priorityMap.get(a.id) ?? Number.MAX_SAFE_INTEGER
    const bPriority = priorityMap.get(b.id) ?? Number.MAX_SAFE_INTEGER
    if (aPriority !== bPriority) return aPriority - bPriority
    return 0
  })
}

// Load available models when modal opens
const applyDefaultPromptForMode = () => { if (!testPrompt.value.trim()) resetPrompt() }

const pickDefaultModelForMode = () => {
  const opts = modelOptionsForMode.value
  if (!opts.length) {
    selectedModelId.value = ''
    return
  }
  if (opts.some((m) => m.id === selectedModelId.value)) return
  if (grokTestMode.value === 'text') {
    const preferred =
      opts.find((m) => m.id.includes('grok-4.5')) ||
      opts.find((m) => m.id === 'grok') ||
      opts[0]
    selectedModelId.value = preferred.id
    return
  }
  selectedModelId.value = opts[0].id
}

watch(mediaKind, () => { resetPrompt(); testOperation.value = mediaCapability.value?.operations[0] || '' })

watch(grokTestMode, () => {
  if (!isGrokAccount.value) return
  testPrompt.value = ''
  clearMediaUploads()
  pickDefaultModelForMode()
  applyDefaultPromptForMode()
})

const loadAvailableModels = async () => {
  if (!props.account) return

  loadingModels.value = true
  selectedModelId.value = '' // Reset selection before loading
  try {
    const models = await adminAPI.accounts.getAvailableModels(props.account.id)
    availableModels.value = props.account.platform === 'gemini' || props.account.platform === 'antigravity'
      ? sortTestModels(models)
      : models
    // Default selection by platform
    if (availableModels.value.length > 0) {
      if (props.account.platform === 'gemini') {
        selectedModelId.value = availableModels.value[0].id
      } else {
        const preferredModelID = props.account.platform === 'openai'
          ? defaultOpenAITextModel
          : props.account.platform === 'anthropic'
            ? defaultClaudeTextModel
            : props.account.platform === 'antigravity'
              ? defaultAntigravityTextModel
              : ''
        const preferredModel = preferredModelID
          ? availableModels.value.find((m) => m.id === preferredModelID)
          : undefined
        const fallbackModel = props.account.platform === 'antigravity'
          ? availableModels.value.find((m) => m.id.toLowerCase().startsWith('gemini-'))
          : availableModels.value.find((m) => m.id.includes('sonnet'))
        selectedModelId.value = preferredModel?.id || fallbackModel?.id || availableModels.value[0].id
      }
    }
  } catch (error) {
    console.error('Failed to load available models:', error)
    // Fallback to empty list
    availableModels.value = []
    selectedModelId.value = ''
  } finally {
    loadingModels.value = false
  }
}

const resetState = () => {
  stopPolling()
  clearPreviews()
  savedTest.value = null
  status.value = 'idle'
  outputLines.value = []
  streamingContent.value = ''
  errorMessage.value = ''
  generatedImages.value = []
  generatedAudios.value = []
  generatedVideos.value = []
  previewImageUrl.value = ''
  activeTestID.value = ''
}

async function recoverSavedTest(id: string) {
  if (!props.account) return
  try {
    const response = await fetch(buildApiUrl(`/admin/accounts/${props.account.id}/tests/${id}/recover`), { method: 'POST', headers: { Authorization: `Bearer ${localStorage.getItem('auth_token')}`, [ADMIN_UI_REQUEST_HEADER]: '1' } })
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const body = await response.json(); await applySavedTest(body.data as SavedTest); await viewSavedTest(id)
  } catch (cause) { errorMessage.value = (cause as Error).message || tr('恢复查询失败', 'Recovery query failed') }
}

const handleClose = () => {
  stopPolling()
  abortStream()
  emit('close')
}

const abortStream = () => {
  if (abortController) {
    abortController.abort()
    abortController = null
  }
}

const addLine = (text: string, className: string = 'text-gray-300') => {
  outputLines.value.push({ text, class: className })
  scrollToBottom()
}

const scrollToBottom = async () => {
  await nextTick()
  if (terminalRef.value) {
    terminalRef.value.scrollTop = terminalRef.value.scrollHeight
  }
}

const startTest = async () => {
  if (!props.account || !canStartTest.value) return

  resetState()
  status.value = 'connecting'
  addLine(t('admin.accounts.startingTestForAccount', { name: props.account.name }), 'text-blue-400')
  addLine(t('admin.accounts.testAccountTypeLabel', { type: props.account.type }), 'text-gray-400')
  if (isGrokAccount.value) {
    const modeLabel =
      grokTestModeOptions.value.find((o) => o.value === grokTestMode.value)?.label || grokTestMode.value
    addLine(t('admin.accounts.grok.selectedTestMode', { mode: modeLabel }), 'text-gray-400')
  }
  addLine('', 'text-gray-300')

  abortStream()

  abortController = new AbortController()

  try {
    const requestBody: {
      test_kind: string
      operation?: string
      parameters?: Record<string, unknown>
      model_id: string
      prompt: string
      mode?: string
      image_data_url?: string
      audio_data_url?: string
    } = {
      test_kind: testKind.value,
      model_id: showModelSelect.value ? selectedModelId.value : '',
      prompt: supportsPromptInput.value ? testPrompt.value.trim() : ''
    }
    if (isMediaAccount.value) {
      requestBody.operation = testOperation.value
      if (testKind.value === 'custom') {
        const parsed = JSON.parse(customParameters.value)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error(tr('参数必须是 JSON 对象', 'Parameters must be a JSON object'))
        requestBody.parameters = parsed
      }
    }
    if (isOpenAIAccount.value) {
      requestBody.mode = testMode.value
    }
    if (isGrokAccount.value) {
      // Always send explicit Grok mode. search/tts/stt/realtime are standalone
      // endpoints (no free-form model select). text/image/video use optional model.
      requestBody.mode = grokTestMode.value
      if (
        grokTestMode.value === 'search' ||
        grokTestMode.value === 'tts' ||
        grokTestMode.value === 'stt' ||
        grokTestMode.value === 'realtime'
      ) {
        requestBody.model_id = ''
      }
      if (uploadImageDataURL.value && (grokTestMode.value === 'image' || grokTestMode.value === 'video')) {
        requestBody.image_data_url = uploadImageDataURL.value
      }
      if (uploadAudioDataURL.value && grokTestMode.value === 'stt') {
        requestBody.audio_data_url = uploadAudioDataURL.value
      }
    }

    // Use the configured API base; EventSource does not support POST.
    const url = buildApiUrl(`/admin/accounts/${props.account.id}/test`)

    // Use fetch with streaming for SSE since EventSource doesn't support POST
    const response = await fetch(url, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('auth_token')}`,
        'Content-Type': 'application/json',
        [ADMIN_UI_REQUEST_HEADER]: '1'
      },
      body: JSON.stringify(requestBody),
      signal: abortController.signal
    })

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }

    const reader = response.body?.getReader()
    if (!reader) {
      throw new Error(t('admin.accounts.grok.noResponseBody'))
    }

    const decoder = new TextDecoder()
    let buffer = ''

    const consume = async (line: string) => {
      if (!line.startsWith('data:')) return
      const jsonStr = line.slice(5).trim()
      if (!jsonStr) return
      try { await handleEvent(JSON.parse(jsonStr)) } catch (e) { console.error('Failed to parse SSE event:', e) }
    }

    while (true) {
      const { done, value } = await reader.read()
      if (done) {
        buffer += decoder.decode()
        for (const line of buffer.split(/\r?\n/)) await consume(line)
        break
      }

      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        await consume(line)
      }
    }
    if (activeTestID.value && savedTest.value && !['completed','failed'].includes(savedTest.value.status)) {
      await viewSavedTest(activeTestID.value)
    }
  } catch (error: unknown) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      status.value = 'idle'
      return
    }
    if (activeTestID.value) {
      status.value = 'connecting'
      addLine(tr('连接已断开，正在查询原测试记录…', 'Stream disconnected. Continuing with the original test record…'), 'text-yellow-300')
      stopPolling()
      pollTimer = setTimeout(() => { void viewSavedTest(activeTestID.value) }, 1500)
      return
    }
    status.value = 'error'
    const msg = error instanceof Error ? error.message : t('common.unknownError')
    errorMessage.value = msg
    addLine(t('admin.accounts.errorPrefix', { message: msg }), 'text-red-400')
  }
}

const handleEvent = async (event: {
  type: string
  test_id?: string
  state?: string
  stage?: string
  upstream_task_id?: string
  text?: string
  model?: string
  success?: boolean
  error?: string
  image_url?: string
  audio_url?: string
  video_url?: string
  mime_type?: string
  data?: SavedTest | { test_id?: string; test_kind?: string; public_model?: string; upstream_model?: string; status?: string; stage?: string; upstream_task_id?: string }
}) => {
  const eventTestID = event.test_id || (event.data && 'test_id' in event.data ? event.data.test_id : '')
  if (eventTestID) activeTestID.value = eventTestID
  if (event.data && 'status' in event.data && event.data.status) await applySavedTest({ ...(event.data as SavedTest), test_id: eventTestID || (event.data as SavedTest).test_id })
  else if (eventTestID && savedTest.value) savedTest.value = { ...savedTest.value, test_id: eventTestID, status: event.state || savedTest.value.status, stage: event.stage || savedTest.value.stage, upstream_task_id: event.upstream_task_id || savedTest.value.upstream_task_id }
  switch (event.type) {
    case 'test_start':
      addLine(t('admin.accounts.connectedToApi'), 'text-green-400')
      if (isMediaAccount.value) {
        const publicModel = event.data && 'public_model' in event.data
          ? event.data.public_model
          : event.model || selectedModelId.value
        const upstreamModel = event.data && 'upstream_model' in event.data
          ? event.data.upstream_model
          : mediaCapability.value?.upstream_model
        if (publicModel) addLine(`${tr('公开模型', 'Public model')}: ${publicModel}`, 'text-cyan-400')
        if (upstreamModel) addLine(`${tr('映射后实际发送到上游', 'Mapped model sent upstream')}: ${upstreamModel}`, 'text-cyan-400')
      } else if (event.model) {
        addLine(t('admin.accounts.usingModel', { model: event.model }), 'text-cyan-400')
      }
      addLine(
        testKind.value === 'connection'
          ? tr('检查接口连接', 'Checking API connectivity')
          : isMediaAccount.value
            ? `${tr('发送生成请求，提示词', 'Sending generation request, prompt')}: ${testPrompt.value || defaultPrompt.value}`
            : isGrokAccount.value
          ? grokTestMode.value === 'video'
            ? t('admin.accounts.sendingVideoRequest')
            : grokTestMode.value === 'image'
              ? t('admin.accounts.sendingImageRequest')
              : grokTestMode.value === 'search'
                ? t('admin.accounts.grok.sendingSearchRequest')
                : grokTestMode.value === 'tts'
                  ? t('admin.accounts.grok.sendingTTSRequest')
                  : grokTestMode.value === 'stt'
                    ? t('admin.accounts.grok.sendingSTTRequest')
                    : grokTestMode.value === 'realtime'
                      ? t('admin.accounts.grok.sendingRealtimeRequest')
                      : t('admin.accounts.sendingTestMessage')
          : supportsImageTest.value
            ? t('admin.accounts.sendingImageRequest')
            : t('admin.accounts.sendingTestMessage'),
        'text-gray-400'
      )
      addLine('', 'text-gray-300')
      addLine(t('admin.accounts.response'), 'text-yellow-400')
      break

    case 'content':
      if (event.text) {
        streamingContent.value += event.text
        scrollToBottom()
      }
      break

    case 'image':
      if (event.image_url) {
        await addPreview('image', event.image_url, event.mime_type)
        addLine(t('admin.accounts.imageReceived', { count: generatedImages.value.length }), 'text-purple-300')
      }
      break

    case 'audio':
      if (event.audio_url) {
        await addPreview('audio', event.audio_url, event.mime_type)
        addLine(t('admin.accounts.audioReceived', { count: generatedAudios.value.length }), 'text-purple-300')
      }
      break

    case 'video':
      if (event.video_url) {
        await addPreview('video', event.video_url, event.mime_type)
        addLine(t('admin.accounts.videoReceived', { count: generatedVideos.value.length }), 'text-purple-300')
      }
      break

    case 'status':
      if (event.text) {
        addLine(event.text, 'text-cyan-300')
      }
      break

    case 'test_complete':
      // Move streaming content to output lines
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      if (event.success) {
        status.value = 'success'
      } else {
        status.value = 'error'
        errorMessage.value = event.error || t('admin.accounts.testFailed')
      }
      break

    case 'error':
      status.value = 'error'
      errorMessage.value = event.error || t('common.unknownError')
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      break
  }
}

const copyOutput = () => {
  const text = outputLines.value.map((l) => l.text).join('\n')
  copyToClipboard(text, t('admin.accounts.outputCopied'))
}
watch(
  () => props.show,
  async (newVal) => {
    if (newVal && props.account) {
      testPrompt.value = ''
      testKind.value = 'minimal'
      savedTest.value = null
      testMode.value = 'default'
      grokTestMode.value = 'text'
      resetState()
      await loadAvailableModels()
      if (props.initialModelId) selectedModelId.value = props.initialModelId
      applyDefaultPromptForMode()
      testOperation.value = mediaCapability.value?.operations[0] || ''
      if (isMediaAccount.value || props.account.extra?.account_last_test) {
        const byModel = props.account.extra?.media_test_results as Record<string,{test_id:string}> | undefined
        const testID = props.initialModelId ? byModel?.[props.initialModelId]?.test_id : undefined
        if (!props.initialModelId || testID) await viewSavedTest(testID || 'latest')
      }
      if (isGrokAccount.value) {
        pickDefaultModelForMode()
        applyDefaultPromptForMode()
      }
    } else {
      abortStream()
      stopPolling()
      clearPreviews()
    }
  },
  { immediate: true }
)

</script>

<style>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
