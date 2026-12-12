<template>
  <BaseDialog
    :show="show"
    :title="editing ? t('admin.channelMonitor.editTitle') : t('admin.channelMonitor.createTitle')"
    width="wide"
    @close="$emit('close')"
  >
    <form id="channel-monitor-form" @submit.prevent="handleSubmit" class="space-y-5">
      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.name') }} <span class="text-red-500">*</span></label>
        <input v-model="form.name" type="text" required class="input" :placeholder="t('admin.channelMonitor.form.namePlaceholder')" />
      </div>

      <!-- 检测模式：probe（探活）/ quota（仅配额）/ quota_probe（探活+配额） -->
      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.checkMode') }}</label>
        <div class="grid gap-3 sm:grid-cols-3" data-testid="monitor-check-mode">
          <button
            v-for="opt in checkModeOptions"
            :key="opt.value"
            type="button"
            :data-testid="`monitor-check-mode-${opt.value}`"
            :aria-pressed="form.check_mode === opt.value"
            :disabled="opt.disabled"
            class="rounded-lg border-2 px-3 py-2 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-50"
            :class="checkModeButtonClass(opt.value)"
            @click="selectCheckMode(opt.value)"
          >
            <span class="block text-sm font-semibold">{{ opt.label }}</span>
            <span class="mt-0.5 block text-xs opacity-80">{{ opt.hint }}</span>
          </button>
        </div>
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.provider') }} <span class="text-red-500">*</span></label>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <button
            v-for="opt in providerOptions"
            :key="opt.value"
            type="button"
            :data-testid="`monitor-provider-${opt.value}`"
            :aria-pressed="form.provider === opt.value"
            class="flex items-center justify-center gap-2 rounded-lg border-2 px-3 py-2.5 text-sm font-medium transition-colors"
            :class="providerPickerClass(opt.value, form.provider === opt.value)"
            @click="selectProvider(opt.value)"
          >
            <ProviderIcon :provider="opt.value" :size="18" />
            <span>{{ opt.label }}</span>
          </button>
        </div>
      </div>

      <!-- 配额模式数据源：关联账号（复用账号侧用量/余额服务） -->
      <div v-if="usesQuotaMode">
        <label class="input-label">
          {{ t('admin.channelMonitor.form.linkedAccount') }} <span class="text-red-500">*</span>
        </label>
        <div data-testid="monitor-linked-account">
          <Select
            v-model="accountSelectValue"
            :options="accountOptions"
            :placeholder="t('admin.channelMonitor.form.linkedAccountPlaceholder')"
            remote
            :loading="accountsLoading"
            @search="onAccountSearch"
          />
        </div>
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.linkedAccountHint') }}</p>
        <p v-if="form.provider === PROVIDER_OPENAI" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
          {{ t('admin.channelMonitor.form.openAIQuotaProbeHint') }}
        </p>
        <p v-if="accountHydrationFailed" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
          {{ t('admin.channelMonitor.form.linkedAccountMissing') }}
        </p>
        <p v-if="accountOptions.length === 0 && !accountsLoading && !accountSearchQuery" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
          {{ t('admin.channelMonitor.form.linkedAccountEmpty') }}
        </p>
      </div>

      <MonitorProbeConfig v-if="usesProbePart && form.provider !== PROVIDER_IMAGEVIDEO" v-model="form.probe" :provider="form.provider" labeled-execution @validity="probeConfigValid = $event" />

      <div v-if="form.provider === PROVIDER_OPENAI && usesProbePart && form.probe.probe_type === 'text'" class="rounded-lg border border-blue-100 bg-blue-50/50 p-3 dark:border-blue-500/20 dark:bg-blue-500/10">
        <label class="input-label">{{ t('admin.channelMonitor.form.apiMode') }}</label>
        <div class="grid gap-3 sm:grid-cols-2">
          <button
            v-for="opt in apiModeOptions"
            :key="opt.value"
            type="button"
            :aria-pressed="form.api_mode === opt.value"
            class="rounded-lg border-2 px-3 py-2 text-left transition-colors"
            :class="apiModeButtonClass(opt.value)"
            @click="form.api_mode = opt.value"
          >
            <span class="block text-sm font-semibold">{{ opt.label }}</span>
            <span class="mt-0.5 block text-xs opacity-80">{{ opt.hint }}</span>
          </button>
        </div>
      </div>

      <section v-if="usesProbePart" class="space-y-2">
        <div class="grid items-end gap-3 sm:grid-cols-2">
          <div>
            <label for="monitor-key-group" class="input-label">{{ t('admin.channelMonitor.form.keyGroup') }}</label>
            <Select
              id="monitor-key-group"
              :model-value="keyGroupID"
              :options="keyGroupOptions"
              :placeholder="t('admin.channelMonitor.form.selectKeyGroup')"
              :aria-label="t('admin.channelMonitor.form.keyGroup')"
              :loading="groupsLoading"
              :disabled="creatingKey"
              searchable
              clearable
              @update:model-value="selectKeyGroup"
            />
          </div>
          <div>
            <label for="monitor-group-key" class="input-label">{{ t('admin.channelMonitor.form.useMyKey') }}</label>
            <div class="flex gap-2">
              <Select
                id="monitor-group-key"
                class="min-w-0 flex-1"
                :model-value="selectedKeyID"
                :options="keyOptions"
                :placeholder="t('admin.channelMonitor.form.selectKeyTitle')"
                :aria-label="t('admin.channelMonitor.form.selectKeyTitle')"
                :empty-text="t('admin.channelMonitor.form.noActiveKey')"
                :loading="keysLoading"
                :disabled="keyGroupID === null || creatingKey"
                searchable
                clearable
                @update:model-value="selectKey"
              />
              <button type="button" class="btn btn-secondary shrink-0" :disabled="keyGroupID === null || creatingKey || submitting" @click="createGroupKey">
                {{ t(creatingKey ? 'common.submitting' : 'admin.channelMonitor.form.createGroupKey') }}
              </button>
            </div>
          </div>
        </div>
        <p v-if="groupsError || keysError" role="alert" class="flex items-center gap-2 text-xs text-red-600 dark:text-red-400">
          {{ t(groupsError ? 'admin.channelMonitor.form.loadKeyGroupsFailed' : 'admin.channelMonitor.form.loadKeysFailed') }}
          <button type="button" class="underline" @click="groupsError ? loadKeyGroups() : loadGroupKeys()">{{ t('admin.channelMonitor.form.retry') }}</button>
        </p>
      </section>

      <div v-if="usesProbePart">
        <label class="input-label">{{ t('admin.channelMonitor.form.endpoint') }} <span class="text-red-500">*</span></label>
        <div class="flex gap-2">
          <input v-model="form.endpoint" data-testid="monitor-endpoint" type="text" required :readonly="selectedKeyID !== null" class="input flex-1" :placeholder="t('admin.channelMonitor.form.endpointPlaceholder')" />
          <button v-if="selectedKeyID === null" type="button" @click="useCurrentDomain" class="btn btn-secondary whitespace-nowrap">
            {{ t('admin.channelMonitor.form.useCurrentDomain') }}
          </button>
        </div>
      </div>

      <div v-if="usesProbePart && selectedKeyID === null">
        <label class="input-label">
          {{ t('admin.channelMonitor.form.apiKey') }}<span v-if="!editing" class="text-red-500"> *</span>
        </label>
        <input
          v-model="form.api_key"
          type="password"
          autocomplete="new-password"
          :required="!hasSavedKey"
          class="input"
          :placeholder="hasSavedKey ? t('admin.channelMonitor.form.apiKeyEditPlaceholder') : t('admin.channelMonitor.form.apiKeyPlaceholder')"
        />
        <p v-if="editing && editing.api_key_masked" class="mt-1 text-xs text-gray-400">{{ editing.api_key_masked }}</p>
      </div>

      <div v-if="usesProbePart" class="space-y-2">
        <label class="input-label">{{ t('admin.channelMonitor.form.primaryModel') }} <span v-if="form.probe.probe_type !== 'custom'" class="text-red-500">*</span></label>
        <div class="flex gap-2">
          <Select
            :model-value="form.primary_model"
            data-testid="monitor-primary-model"
            class="min-w-0 flex-1"
            :options="primaryModelOptions"
            :loading="modelsLoading"
            :placeholder="t('admin.channelMonitor.form.chooseModel')"
            :aria-label="t('admin.channelMonitor.form.primaryModel')"
            :creatable="discoveredModels === null"
            :creatable-prefix="t('admin.channelMonitor.form.useModelID')"
            searchable
            clearable
            @update:model-value="selectPrimaryModel"
          />
          <button v-if="form.probe.probe_type !== 'custom'" type="button" class="btn btn-secondary shrink-0" :disabled="!canDiscoverModels || modelsLoading" @click="loadModels">
            {{ t(modelsLoading ? 'common.loading' : 'admin.channelMonitor.form.loadModels') }}
          </button>
        </div>
        <p v-if="modelListError || discoveredModels?.length === 0" role="status" class="text-xs text-amber-600 dark:text-amber-400">
          {{ t(modelListError ? 'admin.channelMonitor.form.loadModelsFailed' : 'admin.channelMonitor.form.noModels') }}
        </p>
      </div>

      <div v-if="usesProbePart && form.probe.probe_type !== 'custom'">
        <label class="input-label">{{ t('admin.channelMonitor.form.extraModels') }}</label>
        <Select
          :model-value="null"
          data-testid="monitor-extra-model"
          :options="extraModelOptions"
          :loading="modelsLoading"
          :placeholder="t('admin.channelMonitor.form.chooseExtraModel')"
          :aria-label="t('admin.channelMonitor.form.extraModels')"
          :creatable="discoveredModels === null"
          :creatable-prefix="t('admin.channelMonitor.form.useModelID')"
          searchable
          @update:model-value="addExtraModel"
        />
        <div v-if="form.extra_models.length" class="mt-2 flex flex-wrap gap-2">
          <button v-for="model in form.extra_models" :key="model" type="button" class="rounded-md px-2 py-1 text-xs" :class="getPlatformTagClass(form.provider)" :aria-label="t('admin.channelMonitor.form.removeModel', { model })" @click="form.extra_models = form.extra_models.filter(item => item !== model)">
            {{ model }} <span aria-hidden="true">×</span>
          </button>
        </div>
      </div>

      <MonitorMediaConfig v-if="usesProbePart && form.provider === PROVIDER_IMAGEVIDEO" v-model="form.body_override" :models="[form.primary_model, ...form.extra_models]" :gateway-platform="selectedKeyID !== null ? selectedKeyGroup?.platform : undefined" @validity="mediaConfigValid = $event" />

      <MonitorPolicyConfig v-if="usesProbePart" v-model="form.probe.probe_config" :models="[form.primary_model, ...form.extra_models]" :provider="form.provider" :probe-type="form.probe.probe_type" :body="form.body_override" :body-mode="form.body_override_mode" @validity="policyConfigValid = $event" />

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.groupName') }}</label>
        <input v-model="form.group_name" type="text" class="input" :placeholder="t('admin.channelMonitor.form.groupNamePlaceholder')" />
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.intervalSeconds') }} <span class="text-red-500">*</span></label>
        <input v-model.number="form.interval_seconds" type="number" min="15" max="3600" required class="input" />
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.intervalSecondsHint') }}</p>
      </div>

      <div>
        <label class="input-label">{{ t('admin.channelMonitor.form.jitterSeconds') }}</label>
        <input v-model.number="form.jitter_seconds" type="number" min="0" :max="maxJitterSeconds" class="input" />
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.form.jitterSecondsHint') }}</p>
      </div>

      <div class="flex items-center justify-between">
        <label class="input-label mb-0">{{ t('admin.channelMonitor.form.enabled') }}</label>
        <Toggle v-model="form.enabled" />
      </div>

      <!-- 高级设置区：请求模板 + 自定义 headers/body（仅探活模式有意义） -->
      <details v-if="usesProbePart" class="rounded-lg border border-gray-200 bg-gray-50/50 p-3 dark:border-dark-700 dark:bg-dark-900/30">
        <summary class="cursor-pointer text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.channelMonitor.advanced.section') }}
        </summary>
        <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.advanced.sectionHint') }}</p>

        <div class="mt-4 space-y-4">
          <div>
            <label class="input-label">{{ t('admin.channelMonitor.templateField.label') }}</label>
            <Select
              v-model="templateSelectValue"
              :options="templateOptions"
              :placeholder="t('admin.channelMonitor.templateField.placeholder')"
            />
            <p class="mt-1 text-xs text-gray-400">{{ t('admin.channelMonitor.templateField.applyHint') }}</p>
          </div>

          <MonitorAdvancedRequestConfig
            v-if="form.provider !== PROVIDER_IMAGEVIDEO"
            :provider="form.provider"
            :api-mode="form.api_mode"
            :extra-headers="form.extra_headers"
            :body-override-mode="form.body_override_mode"
            :body-override="form.body_override"
            :headers-only="form.probe.probe_type === 'custom'"
            @update:extra-headers="form.extra_headers = $event"
            @update:body-override-mode="form.body_override_mode = $event"
            @update:body-override="form.body_override = $event"
          />
        </div>
      </details>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button @click="$emit('close')" type="button" class="btn btn-secondary">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="channel-monitor-form"
          :disabled="submitting || creatingKey || !policyConfigValid || (usesProbePart && form.provider !== PROVIDER_IMAGEVIDEO && !probeConfigValid) || (form.provider === PROVIDER_IMAGEVIDEO && !mediaConfigValid)"
          class="btn btn-primary"
        >
          {{ submitting
            ? t('common.submitting')
            : editing ? t('common.update') : t('common.create') }}
        </button>
      </div>
    </template>
  </BaseDialog>

</template>

<script setup lang="ts">
import MonitorPolicyConfig from './MonitorPolicyConfig.vue'
import MonitorProbeConfig from './MonitorProbeConfig.vue'
import { discoverModels, monitorProbeDefaults, type MonitorProbeSettings } from '@/api/admin/channelMonitor'
import { ref, reactive, computed, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { adminAPI } from '@/api/admin'
import { keysAPI } from '@/api/keys'
import { userGroupsAPI } from '@/api/groups'
import type {
  BodyOverrideMode,
  ChannelMonitor,
  CreateParams,
  APIMode,
  CheckMode,
  Provider,
  UpdateParams,
} from '@/api/admin/channelMonitor'
import type { ChannelMonitorTemplate } from '@/api/admin/channelMonitorTemplate'
import type { ApiKey, Group } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import { getPlatformTagClass } from '@/components/admin/channel/types'
import { getModelsByPlatform } from '@/composables/useModelWhitelist'
import { maskApiKey } from '@/utils/maskApiKey'
import MonitorMediaConfig from '@/components/admin/monitor/MonitorMediaConfig.vue'
import MonitorAdvancedRequestConfig from '@/components/admin/monitor/MonitorAdvancedRequestConfig.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import {
  PROVIDER_IMAGEVIDEO,
  PROVIDER_OPENAI,
  PROVIDER_ANTHROPIC,
  PROVIDER_GEMINI,
  PROVIDER_GROK,
  PROVIDER_ANTIGRAVITY,
  PROVIDER_KIMI,
  PROVIDER_ZHIPU,
  PROVIDER_DEEPSEEK,
  PROVIDER_MINIMAX,
  PROVIDER_OPENCODE_GO,
  PROVIDER_OLLAMA_CLOUD,
  API_MODE_CHAT_COMPLETIONS,
  API_MODE_RESPONSES,
  CHECK_MODE_PROBE,
  CHECK_MODE_QUOTA,
  CHECK_MODE_QUOTA_PROBE,
  DEFAULT_GROK_ENDPOINT,
  DEFAULT_GROK_MODEL,
  DEFAULT_KIMI_ENDPOINT,
  DEFAULT_ZHIPU_ENDPOINT,
  DEFAULT_DEEPSEEK_ENDPOINT,
  DEFAULT_MINIMAX_ENDPOINT,
  DEFAULT_OPENCODE_GO_ENDPOINT,
  DEFAULT_OLLAMA_CLOUD_ENDPOINT,
  DEFAULT_INTERVAL_SECONDS,
} from '@/constants/channelMonitor'

const props = defineProps<{
  show: boolean
  monitor: ChannelMonitor | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { providerPickerClass } = useChannelMonitorFormat()

// System-configured default interval for new monitors. Falls back to the static
// constant when public settings haven't loaded yet or store the legacy 0 value.
const systemDefaultInterval = computed<number>(() => {
  const configured = appStore.cachedPublicSettings?.channel_monitor_default_interval_seconds
  return configured && configured > 0 ? configured : DEFAULT_INTERVAL_SECONDS
})

// editing is true when we have an existing monitor
const editing = computed<ChannelMonitor | null>(() => props.monitor)

const submitting = ref(false)
const mediaConfigValid = ref(true)
const probeConfigValid = ref(true)
const policyConfigValid = ref(true)

interface MonitorForm {
  name: string
  provider: Provider
  api_mode: APIMode
  probe: MonitorProbeSettings
  check_mode: CheckMode
  account_id: number | null
  endpoint: string
  api_key: string
  primary_model: string
  extra_models: string[]
  group_name: string
  interval_seconds: number
  jitter_seconds: number
  enabled: boolean
  // 高级设置快照
  template_id: number | null
  extra_headers: Record<string, string>
  body_override_mode: BodyOverrideMode
  body_override: Record<string, unknown> | null
}

const form = reactive<MonitorForm>({
  name: '',
  provider: PROVIDER_ANTHROPIC,
  api_mode: API_MODE_CHAT_COMPLETIONS,
  probe: monitorProbeDefaults(),
  check_mode: CHECK_MODE_PROBE,
  account_id: null,
  endpoint: '',
  api_key: '',
  primary_model: '',
  extra_models: [],
  group_name: '',
  interval_seconds: systemDefaultInterval.value,
  jitter_seconds: 0,
  enabled: true,
  template_id: null,
  extra_headers: {},
  body_override_mode: 'off',
  body_override: null,
})

// quota / quota_probe 需要关联账号；probe / quota_probe 需要探活字段。
const usesQuotaMode = computed(() => form.check_mode !== CHECK_MODE_PROBE)
const usesProbePart = computed(() => form.check_mode !== CHECK_MODE_QUOTA)

const keyGroups = ref<Group[]>([])
const keyGroupID = ref<number | null>(null)
const selectedKeyID = ref<number | null>(null)
const groupKeys = ref<ApiKey[]>([])
const groupsLoading = ref(false)
const keysLoading = ref(false)
const creatingKey = ref(false)
const groupsError = ref(false)
const keysError = ref(false)
let dialogSession = 0
let keysRequest: AbortController | undefined
let manualCredentials: { endpoint: string; apiKey: string } | undefined

const matchingKeyGroups = computed(() => keyGroups.value.filter(group => group.platform === form.provider || (
  form.provider === PROVIDER_IMAGEVIDEO && (group.platform === PROVIDER_OPENAI || group.platform === PROVIDER_GROK)
)))
const selectedKeyGroup = computed(() => matchingKeyGroups.value.find(group => group.id === keyGroupID.value))
const keyGroupOptions = computed(() => matchingKeyGroups.value.map(group => ({
  value: group.id,
  label: group.platform === form.provider ? group.name : `${group.name} · ${t(`monitorCommon.providers.${group.platform}`)}`,
})))
const keyOptions = computed(() => groupKeys.value.map(key => ({
  value: key.id,
  label: `${key.name} · ${maskApiKey(key.key)}`,
})))

async function loadKeyGroups() {
  if (groupsLoading.value) return
  const session = dialogSession
  groupsLoading.value = true
  groupsError.value = false
  try {
    const groups = await userGroupsAPI.getAvailable()
    if (session === dialogSession) keyGroups.value = groups.filter(group => group.status === 'active')
  } catch {
    if (session === dialogSession) groupsError.value = true
  } finally {
    if (session === dialogSession) groupsLoading.value = false
  }
}

async function loadGroupKeys() {
  const group = keyGroupID.value
  if (group === null) return
  keysRequest?.abort()
  const request = new AbortController()
  keysRequest = request
  keysLoading.value = true
  keysError.value = false
  try {
    const active: ApiKey[] = []
    let page = 1
    const now = Date.now()
    while (!request.signal.aborted) {
      const result = await keysAPI.list(page, 100, { group_id: group, status: 'active' }, { signal: request.signal })
      active.push(...result.items.filter(key => key.group_id === group && key.status === 'active' && (!key.expires_at || Date.parse(key.expires_at) > now)))
      if (!(page < result.pages)) break
      page++
    }
    if (!request.signal.aborted) {
      const selected = groupKeys.value.find(key => key.id === selectedKeyID.value)
      groupKeys.value = selected && !active.some(key => key.id === selected.id) ? [selected, ...active] : active
    }
  } catch {
    if (!request.signal.aborted) keysError.value = true
  } finally {
    if (keysRequest === request) keysLoading.value = false
  }
}

function selectKeyGroup(value: unknown) {
  const group = typeof value === 'number' ? value : null
  if (group === keyGroupID.value) return
  keysRequest?.abort()
  keysLoading.value = false
  keysError.value = false
  restoreManualCredentials()
  keyGroupID.value = group
  groupKeys.value = []
  if (group !== null) void loadGroupKeys()
}

function restoreManualCredentials() {
  selectedKeyID.value = null
  if (!manualCredentials) return
  form.endpoint = manualCredentials.endpoint
  form.api_key = manualCredentials.apiKey
  manualCredentials = undefined
}

function selectKey(value: unknown) {
  const key = groupKeys.value.find(item => item.id === value)
  if (key) {
    manualCredentials ??= { endpoint: form.endpoint, apiKey: form.api_key }
    selectedKeyID.value = key.id
    form.api_key = key.key
    useCurrentDomain()
  } else {
    restoreManualCredentials()
  }
  void loadModels()
}

async function createGroupKey() {
  const group = selectedKeyGroup.value
  if (!group || creatingKey.value) return
  const session = dialogSession
  creatingKey.value = true
  try {
    const key = await keysAPI.create(t('admin.channelMonitor.form.newGroupKeyName', { name: (form.name.trim() || group.name).slice(0, 80) }), group.id)
    appStore.showSuccess(t('admin.channelMonitor.form.groupKeyCreated'))
    if (session === dialogSession && selectedKeyGroup.value?.id === group.id) {
      groupKeys.value = [key, ...groupKeys.value.filter(item => item.id !== key.id)]
      selectKey(key.id)
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('admin.channelMonitor.form.createGroupKeyFailed')))
  } finally {
    if (session === dialogSession) creatingKey.value = false
  }
}

const hasSavedKey = computed(() => !!editing.value?.api_key_masked && !editing.value.api_key_decrypt_failed)
const canUseSavedKey = computed(() => hasSavedKey.value && editing.value?.provider === form.provider
  && editing.value.endpoint.replace(/\/+$/, '') === form.endpoint.trim().replace(/\/+$/, ''))
const canDiscoverModels = computed(() => !!form.endpoint.trim() && (!!form.api_key.trim() || canUseSavedKey.value))
const discoveredModels = ref<string[] | null>(null)
const modelsLoading = ref(false)
const modelListError = ref(false)
let modelsRequest: AbortController | undefined

const modelChoices = computed(() => discoveredModels.value ?? (selectedKeyID.value === null && !modelsLoading.value ? getModelsByPlatform(form.provider) : []))
const primaryModelOptions = computed(() => {
  const options = modelChoices.value.map(model => ({ value: model, label: model }))
  if (form.primary_model && !modelChoices.value.includes(form.primary_model)) {
    options.unshift({ value: form.primary_model, label: discoveredModels.value === null ? form.primary_model : t('admin.channelMonitor.form.unlistedModel', { model: form.primary_model }) })
  }
  return options
})
const extraModelOptions = computed(() => modelChoices.value
  .filter(model => model !== form.primary_model && !form.extra_models.includes(model))
  .map(model => ({ value: model, label: model })))

function selectPrimaryModel(value: unknown) {
  form.primary_model = typeof value === 'string' ? value.trim() : ''
  form.extra_models = form.extra_models.filter(model => model !== form.primary_model)
}

function addExtraModel(value: unknown) {
  const model = typeof value === 'string' ? value.trim() : ''
  if (model && model !== form.primary_model && !form.extra_models.includes(model)) form.extra_models.push(model)
}

function resetModels() {
  modelsRequest?.abort()
  modelsLoading.value = false
  modelListError.value = false
  discoveredModels.value = null
}

async function loadModels() {
  if (!props.show || !usesProbePart.value || !canDiscoverModels.value || form.probe.probe_type === 'custom') return
  resetModels()
  const request = new AbortController()
  modelsRequest = request
  modelsLoading.value = true
  try {
    const models = await discoverModels({
      provider: form.provider,
      endpoint: form.endpoint.trim(),
      ...(form.api_key.trim() ? { api_key: form.api_key.trim() } : { monitor_id: editing.value?.id }),
    }, request.signal)
    if (!request.signal.aborted) discoveredModels.value = models
  } catch {
    if (!request.signal.aborted) modelListError.value = true
  } finally {
    if (!request.signal.aborted) modelsLoading.value = false
  }
}

watch(() => [form.provider, form.endpoint, form.api_key, usesProbePart.value], resetModels, { flush: 'sync' })

// jitter 上限与后端校验一致：interval - jitter 不得低于最小检测间隔 15 秒。
const maxJitterSeconds = computed<number>(() => Math.max(0, (form.interval_seconds || 0) - 15))

let suppressFormWatchers = false

// 可用模板列表（进入 dialog 时一次性拉取 cache；按 provider / api mode 过滤）。
const templatesCache = ref<ChannelMonitorTemplate[]>([])
const templatesLoading = ref(false)

const templateOptions = computed(() => {
  const items = templatesCache.value.filter((t) => {
    if (t.provider !== form.provider) return false
    if (form.provider !== PROVIDER_OPENAI) return true
    return normalizeAPIMode(t.api_mode) === form.api_mode
  })
  return [
    { value: '', label: t('admin.channelMonitor.templateField.none') },
    ...items.map((t) => ({ value: String(t.id), label: templateOptionLabel(t) })),
  ]
})

async function loadTemplates() {
  if (templatesCache.value.length > 0) return
  templatesLoading.value = true
  try {
    const { items } = await adminAPI.channelMonitorTemplate.list()
    templatesCache.value = items
  } catch (err: unknown) {
    // 模板拉取失败不阻塞监控表单，用户可以不选模板
    console.warn('load monitor templates failed', err)
  } finally {
    templatesLoading.value = false
  }
}

// 模板下拉绑定：value 是 string（Select 组件约束），需要与 number | null 互转。
const templateSelectValue = computed<string>({
  get: () => (form.template_id == null ? '' : String(form.template_id)),
  set: (raw: string) => {
    if (raw === '') {
      form.template_id = null
      return
    }
    const id = Number(raw)
    if (!Number.isFinite(id)) return
    form.template_id = id
    // 应用模板 = 拷贝快照
    const tpl = templatesCache.value.find((t) => t.id === id)
    if (tpl) {
      suppressFormWatchers = true
      form.api_mode = normalizeAPIMode(tpl.api_mode)
      form.probe = monitorProbeDefaults(tpl)
      form.template_id = id
      form.extra_headers = { ...(tpl.extra_headers || {}) }
      form.body_override_mode = tpl.body_override_mode
      form.body_override = tpl.body_override ? { ...tpl.body_override } : null
      suppressFormWatchers = false
    }
  },
})

const apiModeOptions = computed<{ value: APIMode; label: string; hint: string }[]>(() => [
  {
    value: API_MODE_CHAT_COMPLETIONS,
    label: t('admin.channelMonitor.form.apiModeChatCompletions'),
    hint: t('admin.channelMonitor.form.apiModeChatCompletionsHint'),
  },
  {
    value: API_MODE_RESPONSES,
    label: t('admin.channelMonitor.form.apiModeResponses'),
    hint: t('admin.channelMonitor.form.apiModeResponsesHint'),
  },
])

function normalizeAPIMode(mode: APIMode | undefined | null): APIMode {
  return mode === API_MODE_RESPONSES ? API_MODE_RESPONSES : API_MODE_CHAT_COMPLETIONS
}

function apiModeButtonClass(mode: APIMode): string {
  const active = form.api_mode === mode
  if (active) {
    return 'border-primary-500 bg-white text-primary-700 shadow-sm dark:border-primary-400 dark:bg-primary-500/15 dark:text-primary-300'
  }
  return 'border-blue-100 bg-white/70 text-gray-600 hover:border-primary-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-400'
}

function templateOptionLabel(tpl: ChannelMonitorTemplate): string {
  if (tpl.provider !== PROVIDER_OPENAI) return tpl.name
  const labelKey = normalizeAPIMode(tpl.api_mode) === API_MODE_RESPONSES
    ? 'admin.channelMonitor.form.apiModeResponses'
    : 'admin.channelMonitor.form.apiModeChatCompletions'
  return `${tpl.name} · ${t(labelKey)}`
}

function clearRequestSnapshot() {
  form.template_id = null
  form.extra_headers = {}
  form.body_override_mode = 'off'
  form.body_override = null
}

interface ProviderOption {
  value: Provider
  label: string
}

const providerOptions = computed<ProviderOption[]>(() => [
  { value: PROVIDER_IMAGEVIDEO, label: t('monitorCommon.providers.imagevideo') },
  { value: PROVIDER_ANTHROPIC, label: t('monitorCommon.providers.anthropic') },
  { value: PROVIDER_OPENAI, label: t('monitorCommon.providers.openai') },
  { value: PROVIDER_GEMINI, label: t('monitorCommon.providers.gemini') },
  { value: PROVIDER_GROK, label: t('monitorCommon.providers.grok') },
  { value: PROVIDER_ANTIGRAVITY, label: t('monitorCommon.providers.antigravity') },
  { value: PROVIDER_KIMI, label: t('monitorCommon.providers.kimi') },
  { value: PROVIDER_ZHIPU, label: t('monitorCommon.providers.zhipu') },
  { value: PROVIDER_DEEPSEEK, label: t('monitorCommon.providers.deepseek') },
  { value: PROVIDER_MINIMAX, label: t('monitorCommon.providers.minimax') },
  { value: PROVIDER_OPENCODE_GO, label: t('monitorCommon.providers.opencode_go') },
  { value: PROVIDER_OLLAMA_CLOUD, label: t('monitorCommon.providers.ollama_cloud') },
])

// 国产 provider 预填的官方 endpoint（仅探活侧；配额模式 endpoint 可留空）。
const PROVIDER_DEFAULT_ENDPOINTS: Partial<Record<Provider, string>> = {
  [PROVIDER_KIMI]: DEFAULT_KIMI_ENDPOINT,
  [PROVIDER_ZHIPU]: DEFAULT_ZHIPU_ENDPOINT,
  [PROVIDER_DEEPSEEK]: DEFAULT_DEEPSEEK_ENDPOINT,
  [PROVIDER_MINIMAX]: DEFAULT_MINIMAX_ENDPOINT,
  [PROVIDER_OPENCODE_GO]: DEFAULT_OPENCODE_GO_ENDPOINT,
  [PROVIDER_OLLAMA_CLOUD]: DEFAULT_OLLAMA_CLOUD_ENDPOINT,
}

interface CheckModeOption {
  value: CheckMode
  label: string
  hint: string
  disabled: boolean
}

const checkModeOptions = computed<CheckModeOption[]>(() => [
  {
    value: CHECK_MODE_PROBE,
    label: t('admin.channelMonitor.form.checkModeProbe'),
    hint: t('admin.channelMonitor.form.checkModeProbeHint'),
    // antigravity 无探活 adapter，仅配额模式。
    disabled: form.provider === PROVIDER_ANTIGRAVITY,
  },
  {
    value: CHECK_MODE_QUOTA,
    label: t('admin.channelMonitor.form.checkModeQuota'),
    hint: t('admin.channelMonitor.form.checkModeQuotaHint'),
    disabled: form.provider === PROVIDER_IMAGEVIDEO,
  },
  {
    value: CHECK_MODE_QUOTA_PROBE,
    label: t('admin.channelMonitor.form.checkModeQuotaProbe'),
    hint: t('admin.channelMonitor.form.checkModeQuotaProbeHint'),
    // antigravity 无探活 adapter，只支持配额模式。
    disabled: form.provider === PROVIDER_ANTIGRAVITY || form.provider === PROVIDER_IMAGEVIDEO,
  },
])

function checkModeButtonClass(mode: CheckMode): string {
  const active = form.check_mode === mode
  if (active) {
    return 'border-primary-500 bg-white text-primary-700 shadow-sm dark:border-primary-400 dark:bg-primary-500/15 dark:text-primary-300'
  }
  return 'border-blue-100 bg-white/70 text-gray-600 hover:border-primary-300 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-400'
}

function selectCheckMode(mode: CheckMode) {
  if (checkModeOptions.value.find((opt) => opt.value === mode)?.disabled) return
  form.check_mode = mode
  if (!usesQuotaMode.value) form.account_id = null
}

// --- 关联账号选择器 ---

interface LinkedAccount {
  id: number
  name: string
}

const linkedAccounts = ref<LinkedAccount[]>([])
const accountsLoading = ref(false)
// 当前搜索词（用于空态文案区分「平台无账号」与「搜索无命中」）。
const accountSearchQuery = ref('')
// 已绑定账号回填失败（getById 失败或平台失配）时提示用户重新选择。
const accountHydrationFailed = ref(false)
// 固定选项：已绑定/已选中但不在当前结果页里的账号，保证搜索后 label 仍可见。
const pinnedAccount = ref<LinkedAccount | null>(null)
let accountSearchSeq = 0
let accountSearchAbort: AbortController | null = null
const hydrationAttempted = new Set<number>()

const accountOptions = computed(() => {
  const opts = linkedAccounts.value.map((a) => ({
    value: String(a.id),
    label: `${a.name} (#${a.id})`,
  }))
  const pinned = pinnedAccount.value
  if (pinned && !linkedAccounts.value.some((a) => a.id === pinned.id)) {
    opts.unshift({ value: String(pinned.id), label: `${pinned.name} (#${pinned.id})` })
  }
  return opts
})

// Select 组件绑定 string，与 number | null 互转。
const accountSelectValue = computed<string>({
  get: () => (form.account_id == null ? '' : String(form.account_id)),
  set: (raw: string) => {
    if (raw === '') {
      form.account_id = null
      pinnedAccount.value = null
      accountHydrationFailed.value = false
      return
    }
    const id = Number(raw)
    if (Number.isFinite(id)) {
      form.account_id = id
      pinnedAccount.value = linkedAccounts.value.find((a) => a.id === id) ?? pinnedAccount.value
    }
  },
})

// 服务端搜索当前 provider 平台的账号（支持关键字，避免大分页截断取不齐）。
// seq + abort 防止快速切换 provider / 连续输入时乱序响应覆盖新结果。
// 失败不阻塞表单：下拉为空 + 空态提示。
async function loadLinkedAccounts(search = '') {
  if (!usesQuotaMode.value || !props.show) return
  accountSearchQuery.value = search
  const seq = ++accountSearchSeq
  accountSearchAbort?.abort()
  const controller = new AbortController()
  accountSearchAbort = controller
  accountsLoading.value = true
  try {
    const res = await adminAPI.accounts.list(
      1,
      50,
      { platform: form.provider, ...(search ? { search } : {}) },
      { signal: controller.signal },
    )
    if (seq !== accountSearchSeq) return
    linkedAccounts.value = (res.items || []).map((a) => ({ id: a.id, name: a.name }))
    await ensureSelectedAccountHydrated()
  } catch (err: unknown) {
    if (controller.signal.aborted) return
    console.warn('load linked accounts failed', err)
    if (!search) linkedAccounts.value = []
  } finally {
    if (seq === accountSearchSeq) accountsLoading.value = false
  }
}

// 编辑已有 quota 监控时，已绑定账号可能不在搜索结果第一页：用 getById
// 回填为固定选项，绑定不因分页截断而丢失。仅当账号确实无法加载或平台
// 失配时才清空绑定（带可见提示），否则绑定只在用户显式切换 provider 时清空。
async function ensureSelectedAccountHydrated() {
  const id = form.account_id
  if (id == null || !usesQuotaMode.value) return
  if (linkedAccounts.value.some((a) => a.id === id) || pinnedAccount.value?.id === id) return
  if (hydrationAttempted.has(id)) return
  hydrationAttempted.add(id)
  try {
    const account = await adminAPI.accounts.getById(id)
    if (form.account_id !== id) return
    if (String(account.platform) !== form.provider) {
      form.account_id = null
      pinnedAccount.value = null
      accountHydrationFailed.value = true
      return
    }
    pinnedAccount.value = { id: account.id, name: account.name }
  } catch {
    if (form.account_id === id) {
      form.account_id = null
      pinnedAccount.value = null
      accountHydrationFailed.value = true
    }
  }
}

function onAccountSearch(query: string) {
  void loadLinkedAccounts(query)
}

watch(
  () => [props.show, form.provider, form.check_mode] as const,
  ([show, provider], prev) => {
    const [prevShow, prevProvider] = prev ?? []
    if (!show) {
      accountSearchAbort?.abort()
      return
    }
    // 弹窗重开 / provider 真正变化时重置回填状态（check_mode 变化不重置，
    // 避免 probe↔quota 切换时无谓地重拉列表）。
    if (show !== prevShow || provider !== prevProvider) {
      hydrationAttempted.clear()
      accountHydrationFailed.value = false
      pinnedAccount.value = null
    }
    void loadLinkedAccounts()
  },
  { immediate: true },
)

function selectProvider(provider: Provider) {
  if (form.provider === provider) return
  selectKeyGroup(null)
  const previousProvider = form.provider
  const clearGrokEndpoint =
    previousProvider === PROVIDER_GROK && form.endpoint === DEFAULT_GROK_ENDPOINT
  const clearGrokModel =
    previousProvider === PROVIDER_GROK && form.primary_model === DEFAULT_GROK_MODEL
  const clearPrevDefaultEndpoint =
    !!PROVIDER_DEFAULT_ENDPOINTS[previousProvider] && form.endpoint === PROVIDER_DEFAULT_ENDPOINTS[previousProvider]
  form.provider = provider
  if (provider === PROVIDER_IMAGEVIDEO) form.check_mode = CHECK_MODE_PROBE
  // 关联账号与平台绑定：切换 provider 时显式清空（这是唯一主动清空的入口）。
  form.account_id = null
  pinnedAccount.value = null
  accountHydrationFailed.value = false
  // antigravity 仅配额模式：切到它时强制 quota（checkModeOptions 同步禁用其余项）。
  if (provider === PROVIDER_ANTIGRAVITY && form.check_mode !== CHECK_MODE_QUOTA) {
    form.check_mode = CHECK_MODE_QUOTA
  }
  // 对称还原：从 antigravity 切走时撤掉强制 quota，否则编辑存量 antigravity
  // 监控换平台后仍停留在 quota（目标平台未必支持），update 会携带残留配置。
  // 同步清掉 quota 占位模型（loadFromMonitor 回填的 'quota'），否则切回
  // probe 后拿 'quota' 当探活模型（与离开 grok 清 DEFAULT_GROK_MODEL 同理）。
  if (previousProvider === PROVIDER_ANTIGRAVITY && form.check_mode === CHECK_MODE_QUOTA) {
    form.check_mode = CHECK_MODE_PROBE
    if (form.primary_model.trim() === 'quota') form.primary_model = ''
  }
  if (provider === PROVIDER_GROK) {
    if (!form.endpoint.trim()) form.endpoint = DEFAULT_GROK_ENDPOINT
    if (!form.primary_model.trim()) form.primary_model = DEFAULT_GROK_MODEL
    return
  }
  if (clearGrokEndpoint || clearPrevDefaultEndpoint) form.endpoint = ''
  if (clearGrokModel) form.primary_model = ''
  const defaultEndpoint = PROVIDER_DEFAULT_ENDPOINTS[provider]
  if (defaultEndpoint && !form.endpoint.trim()) form.endpoint = defaultEndpoint
}

// Clear api_key whenever provider changes to avoid cross-provider key mismatch.
// Editing mode loads api_key='' via loadFromMonitor and only sets it on user
// typing, so clearing on provider change is always a safe no-op until the user
// picks a new key.
// 同时清空 template_id（模板有 provider 归属，跨平台不通用）。
watch(() => form.provider, () => {
  if (suppressFormWatchers) return
  form.probe = monitorProbeDefaults()
  probeConfigValid.value = true
  form.api_key = ''
  if (form.provider !== PROVIDER_OPENAI) {
    form.api_mode = API_MODE_CHAT_COMPLETIONS
  }
  clearRequestSnapshot()
}, { flush: 'sync' })

watch(() => form.api_mode, () => {
  if (suppressFormWatchers) return
  if (form.provider === PROVIDER_OPENAI) {
    clearRequestSnapshot()
  }
}, { flush: 'sync' })

function resetForm() {
  suppressFormWatchers = true
  form.name = ''
  form.probe = monitorProbeDefaults()
  form.provider = PROVIDER_ANTHROPIC
  form.api_mode = API_MODE_CHAT_COMPLETIONS
  form.check_mode = CHECK_MODE_PROBE
  form.account_id = null
  pinnedAccount.value = null
  accountHydrationFailed.value = false
  form.endpoint = ''
  form.api_key = ''
  form.primary_model = ''
  form.extra_models = []
  form.group_name = ''
  form.interval_seconds = systemDefaultInterval.value
  form.jitter_seconds = 0
  form.enabled = true
  form.template_id = null
  form.extra_headers = {}
  form.body_override_mode = 'off'
  form.body_override = null
  suppressFormWatchers = false
}

function loadFromMonitor(m: ChannelMonitor) {
  suppressFormWatchers = true
  form.name = m.name
  form.provider = m.provider
  form.api_mode = normalizeAPIMode(m.api_mode)
  form.probe = monitorProbeDefaults(m)
  form.check_mode = m.check_mode || CHECK_MODE_PROBE
  form.account_id = m.account_id ?? null
  form.endpoint = m.endpoint
  form.api_key = ''
  form.primary_model = m.primary_model
  form.extra_models = [...(m.extra_models || [])]
  form.group_name = m.group_name || ''
  form.interval_seconds = m.interval_seconds || systemDefaultInterval.value
  form.jitter_seconds = m.jitter_seconds || 0
  form.enabled = m.enabled
  form.template_id = m.template_id ?? null
  form.extra_headers = { ...(m.extra_headers || {}) }
  form.body_override_mode = m.body_override_mode || 'off'
  form.body_override = m.body_override ? { ...m.body_override } : null
  suppressFormWatchers = false
}

// Re-sync form whenever the dialog is opened or the target monitor changes.
// 同时拉取模板列表（cache 过的话一次性返回）。
watch(
  () => [props.show, props.monitor] as const,
  ([show, m]) => {
    dialogSession++
    selectKeyGroup(null)
    resetModels()
    groupsLoading.value = false
    creatingKey.value = false
    keyGroups.value = []
    groupsError.value = false
    if (!show) return
    void loadTemplates()
    if (m) loadFromMonitor(m)
    else resetForm()
    if (usesProbePart.value) void loadKeyGroups()
    void loadModels()
  },
  { immediate: true },
)

watch(usesProbePart, (probing) => {
  if (probing && props.show && !keyGroups.value.length) void loadKeyGroups()
})

onUnmounted(() => {
  dialogSession++
  keysRequest?.abort()
  modelsRequest?.abort()
})

function useCurrentDomain() {
  form.endpoint = window.location.origin
}

function buildPayload(): CreateParams {
  return {
    ...(usesProbePart.value ? form.probe : monitorProbeDefaults()),
    name: form.name.trim(),
    provider: form.provider,
    api_mode: form.provider === PROVIDER_OPENAI ? form.api_mode : API_MODE_CHAT_COMPLETIONS,
    check_mode: form.check_mode,
    account_id: usesQuotaMode.value ? form.account_id : null,
    endpoint: usesProbePart.value ? form.endpoint.trim() : '',
    api_key: usesProbePart.value ? form.api_key.trim() : '',
    primary_model: usesProbePart.value ? (form.primary_model.trim() || (form.probe.probe_type === 'custom' ? 'custom' : '')) : 'quota',
    extra_models: usesProbePart.value && form.probe.probe_type !== 'custom' ? form.extra_models : [],
    group_name: form.group_name.trim(),
    enabled: form.enabled,
    interval_seconds: form.interval_seconds,
    jitter_seconds: form.jitter_seconds || 0,
    template_id: usesProbePart.value ? form.template_id : null,
    extra_headers: form.extra_headers,
    body_override_mode: form.provider === PROVIDER_IMAGEVIDEO ? (form.body_override ? 'merge' : 'off') : form.body_override_mode,
    body_override: form.body_override,
  }
}

async function handleSubmit() {
  if (submitting.value || creatingKey.value || !policyConfigValid.value || (usesProbePart.value && form.provider !== PROVIDER_IMAGEVIDEO && !probeConfigValid.value)) return
  if (form.provider === PROVIDER_IMAGEVIDEO && !mediaConfigValid.value) return
  if (!form.name.trim()) {
    appStore.showError(t('admin.channelMonitor.nameRequired'))
    return
  }
  if (usesQuotaMode.value && form.account_id == null) {
    appStore.showError(t('admin.channelMonitor.linkedAccountRequired'))
    return
  }
  if (usesProbePart.value && form.probe.probe_type !== 'custom' && !form.primary_model.trim()) {
    appStore.showError(t('admin.channelMonitor.primaryModelRequired'))
    return
  }

  submitting.value = true
  try {
    const target = editing.value
    if (target) {
      const { api_key, ...rest } = buildPayload()
      const req: UpdateParams = { ...rest }
      // Only send api_key if user typed a new value
      if (api_key) req.api_key = api_key
      // template_id=null 用 clear_template=true 明确告诉后端清空（pointer 语义）
      if (usesProbePart.value && form.template_id == null) {
        req.clear_template = true
        delete req.template_id
      }
      // account_id 同理：probe 模式不带账号，update 发 0 显式解绑存量关联
      // （后端 0=清空、null=不动）。仅 update——create 发 0 会落 &0 触发 FK 违约。
      if (!usesQuotaMode.value) req.account_id = 0
      await adminAPI.channelMonitor.update(target.id, req)
      appStore.showSuccess(t('admin.channelMonitor.updateSuccess'))
    } else {
      await adminAPI.channelMonitor.create(buildPayload())
      appStore.showSuccess(t('admin.channelMonitor.createSuccess'))
    }
    emit('saved')
    emit('close')
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    submitting.value = false
  }
}
</script>
