<template>
  <AppLayout>
    <div class="space-y-6">
      <UsageStatsCards v-if="usageStats" :stats="usageStats" :show-account-cost="false" :strike-standard-cost="true" />

      <div v-else-if="endpointStatsLoading" role="status" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div v-for="n in 4" :key="n" class="card flex h-24 items-center gap-3 p-4 motion-safe:animate-pulse" aria-hidden="true">
          <span class="h-9 w-9 rounded-lg bg-gray-100 dark:bg-dark-700" />
          <div class="flex-1 space-y-2">
            <div class="h-3 w-2/3 rounded bg-gray-100 dark:bg-dark-700" />
            <div class="h-5 rounded bg-gray-100 dark:bg-dark-700" />
          </div>
        </div>
      </div>
      <UserReadError v-else class="card" data-testid="stats-failed" :message="t('usage.statsUnavailable')" @retry="loadStats" />

      <div class="space-y-4">
        <div class="card p-4">
          <div class="flex flex-wrap items-center gap-4">
            <div class="flex items-center gap-2">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.dashboard.timeRange') }}:</span>
              <DateRangePicker
                v-model:start-date="startDate"
                v-model:end-date="endDate"
                @change="onDateRangeChange"
              />
            </div>
            <button type="button" class="btn btn-secondary w-full justify-between gap-2 sm:ml-auto sm:w-auto"
              data-testid="usage-charts-toggle" :aria-expanded="showCharts" @click="toggleCharts">
              <Icon name="chart" size="sm" />
              {{ t('userLoading.usageCharts') }}
              <span>{{ showCharts ? t('common.collapse') : t('common.expand') }}</span>
              <Icon :name="showCharts ? 'chevronUp' : 'chevronDown'" size="sm" />
            </button>
            <div v-if="showCharts" class="flex items-center gap-2">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.dashboard.granularity') }}:</span>
              <div class="w-28">
                <Select v-model="granularity" :options="granularityOptions" @change="loadChartData" />
              </div>
            </div>
          </div>
        </div>

        <UserReadError
          v-if="modelStatsFailed"
          class="card"
          data-testid="models-failed"
          :message="t('userLoading.unavailable', { section: t('dashboard.modelDistribution') })"
          @retry="loadModelStats"
        />
        <UserReadError
          v-if="showCharts && chartsFailed"
          class="card"
          data-testid="charts-failed"
          :message="t('userLoading.unavailable', { section: t('dashboard.tokenUsageTrend') })"
          @retry="loadChartData"
        />
        <div v-if="showCharts" class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <ModelDistributionChart
            v-if="!modelStatsFailed"
            v-model:metric="modelDistributionMetric"
            :model-stats="requestedModelStats || []"
            :loading="modelStatsLoading"
            :show-source-toggle="false"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :show-account-cost="false"
            :start-date="startDate"
            :end-date="endDate"
          />
          <GroupDistributionChart
            v-if="groupStats || !chartsFailed"
            v-model:metric="groupDistributionMetric"
            :group-stats="groupStats || []"
            :loading="chartsLoading && !groupStats"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :show-account-cost="false"
            :start-date="startDate"
            :end-date="endDate"
          />
          <EndpointDistributionChart
            v-if="usageStats || endpointStatsLoading"
            v-model:source="endpointDistributionSource"
            v-model:metric="endpointDistributionMetric"
            :endpoint-stats="usageStats?.endpoints || []"
            :upstream-endpoint-stats="[]"
            :endpoint-path-stats="[]"
            :loading="endpointStatsLoading"
            :show-source-toggle="false"
            :show-metric-toggle="true"
            :enable-breakdown="false"
            :show-account-cost="false"
            :title="t('usage.endpointDistribution')"
            :start-date="startDate"
            :end-date="endDate"
          />
          <TokenUsageTrend v-if="!chartsFailed" :trend-data="trendData || []" :loading="chartsLoading" />
        </div>

        <section class="card min-w-0 p-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <button
              type="button"
              data-testid="key-costs-toggle"
              class="flex flex-1 items-center justify-between gap-2 text-sm"
              :aria-expanded="showKeyCosts"
              @click="showKeyCosts = !showKeyCosts"
            >
              <span class="flex items-center gap-2 font-semibold text-gray-900 dark:text-white">
                <Icon name="key" size="sm" class="text-primary-500" />
                {{ t('usage.keyCosts.title') }}
              </span>
              <span class="flex items-center gap-1 whitespace-nowrap text-primary-600 dark:text-primary-400">
                {{ showKeyCosts ? t('common.collapse') : t('usage.keyCosts.open') }}
                <Icon :name="showKeyCosts ? 'chevronUp' : 'chevronDown'" size="sm" />
              </span>
            </button>
            <div v-if="showKeyCosts" class="flex w-full flex-wrap items-center gap-2 lg:w-auto">
              <div class="flex w-full items-center gap-2 sm:w-auto">
                <DateRangePicker
                  :start-date="costFilters.start_date"
                  :end-date="costFilters.end_date"
                  limit-to-month
                  @change="onDateRangeChange"
                />
                <span class="whitespace-nowrap text-xs text-gray-500 dark:text-dark-300">{{ t('usage.keyCosts.daily') }}</span>
              </div>
              <div class="min-w-0 flex-1 sm:w-56">
                <Select v-model="filters.api_key_id" :placeholder="t('usage.allApiKeys')" :options="apiKeyOptions" v-bind="keySelector" @change="applyFilters" />
              </div>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="refreshData">
                <Icon name="refresh" size="sm" /> {{ t('common.refresh') }}
              </button>
            </div>
          </div>
          <p v-if="showKeyCosts && costFilters.start_date !== startDate" role="status" class="mt-2 text-xs text-amber-700 dark:text-amber-400">
            {{ t('usage.keyCosts.limited') }}
          </p>
          <ApiKeyCosts
            v-if="showKeyCosts"
            :filters="costFilters"
            :refresh-id="costRefreshId"
          />
        </section>
      </div>

      <div class="card overflow-hidden">
        <div class="flex flex-wrap border-b border-gray-200 px-2 dark:border-dark-700 sm:px-4">
          <router-link class="tab" to="/service-billing">{{ t('nav.serviceUsage') }}</router-link>
          <button class="tab" :class="{ 'tab-active': activeTab === 'usage' }" @click="switchTab('usage')">{{ t('usage.tabs.usage') }}</button>
          <button v-if="errorViewEnabled" class="tab" :class="{ 'tab-active': activeTab === 'errors' }" @click="switchTab('errors')">{{ t('usage.tabs.errors') }}</button>
          <button class="tab" :class="{ 'tab-active': activeTab === 'media' }" @click="switchTab('media')">{{ t('usage.tabs.media') }}</button>
        </div>
      <div v-show="activeTab !== 'media'" class="p-6">
        <div class="flex flex-wrap items-end justify-between gap-4">
          <div v-if="activeTab === 'errors'" class="flex flex-1 flex-wrap items-end gap-4">
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.errors.keyName') }}</label>
              <Select v-model="errorFilter.api_key_id" :options="errorKeyOptions" v-bind="keySelector" @change="applyErrorFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.errors.model') }}</label>
              <Select
                v-model="errorFilter.model"
                :options="errorModelOptions"
                searchable
                creatable
                clearable
                :placeholder="t('usage.errors.modelPlaceholder')"
                @change="applyErrorFilters"
              />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('usage.errors.category') }}</label>
              <Select v-model="errorFilter.category" :options="errorCategoryOptions" @change="applyErrorFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.errors.status') }}</label>
              <Select v-model="errorFilter.status_code" :options="errorStatusOptions" @change="applyErrorFilters" />
            </div>
          </div>
          <div v-else class="flex flex-1 flex-wrap items-end gap-4">
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.apiKeyFilter') }}</label>
              <Select v-model="filters.api_key_id" :placeholder="t('usage.allApiKeys')" :options="apiKeyOptions" v-bind="keySelector" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[220px]">
              <label class="input-label">{{ t('usage.model') }}</label>
              <Select v-model="filters.model" :options="modelOptions" searchable @open="loadModelStats" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.group') }}</label>
              <Select v-model="filters.group_id" :options="groupOptions" searchable @open="loadGroups" @change="applyFilters" />
              <UserReadError v-if="groupsFailed" data-testid="groups-failed" :message="t('userLoading.unavailable', { section: t('admin.usage.group') })" @retry="loadGroups" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.type') }}</label>
              <Select v-model="filters.request_type" :options="requestTypeOptions" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[180px]">
              <label class="input-label">{{ t('usage.compactionFilter') }}</label>
              <Select v-model="filters.native_compaction_v2" :options="compactionOptions" @change="applyFilters" />
            </div>
            <div v-if="subscriptionFeatureEnabled" class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.billingType') }}</label>
              <Select v-model="filters.billing_type" :options="billingTypeOptions" @change="applyFilters" />
            </div>
            <div class="w-full sm:w-auto sm:min-w-[200px]">
              <label class="input-label">{{ t('admin.usage.billingMode') }}</label>
              <Select v-model="filters.billing_mode" :options="billingModeOptions" @change="applyFilters" />
            </div>
          </div>

          <div class="flex w-full flex-wrap items-center justify-end gap-3 sm:w-auto">
            <button type="button" @click="activeTab === 'errors' ? loadErrors() : refreshData()" :disabled="activeTab === 'errors' ? errorLoading : loading" class="btn btn-secondary">
              {{ t('common.refresh') }}
            </button>
            <button type="button" @click="resetFilters" class="btn btn-secondary">
              {{ t('common.reset') }}
            </button>
            <div class="relative" ref="columnDropdownRef">
              <button
                type="button"
                data-testid="usage-column-settings"
                @click="showColumnDropdown = !showColumnDropdown"
                class="btn btn-secondary px-2 md:px-3"
                :title="t('admin.users.columnSettings')"
              >
                <Icon name="grid" size="sm" />
                <span class="hidden md:inline">{{ t('admin.users.columnSettings') }}</span>
              </button>
              <div
                v-if="showColumnDropdown"
                class="absolute right-0 top-full z-50 mt-1 max-h-80 w-48 overflow-y-auto rounded-lg border border-gray-200 bg-white py-1 shadow-lg dark:border-dark-600 dark:bg-dark-800"
              >
                <button
                  v-for="col in currentToggleableColumns"
                  :key="col.key"
                  type="button"
                  :data-testid="`usage-column-toggle-${col.key}`"
                  @click="toggleCurrentColumn(col.key)"
                  class="flex w-full items-center justify-between px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700"
                >
                  <span>{{ col.label }}</span>
                  <Icon v-if="isCurrentColumnVisible(col.key)" name="check" size="sm" class="text-primary-500" />
                </button>
              </div>
            </div>
            <button v-if="activeTab !== 'errors'" type="button" @click="exportToCSV" :disabled="exporting || loading || logsFailed" class="btn btn-primary">
              {{ exporting ? t('usage.exporting') : t('usage.exportCsv') }}
            </button>
          </div>
        </div>
      </div>

      <template v-if="activeTab === 'usage'">
        <UserReadError v-if="logsFailed" data-testid="logs-failed" :message="t('usage.failedToLoad')" @retry="loadLogs" />
        <div v-else class="relative">
          <div v-if="preview" class="absolute bottom-full right-0 flex h-6 items-center gap-2 text-xs text-gray-500 dark:text-gray-400"
            role="status" data-testid="usage-preview">
            <Icon name="refresh" size="sm" class="motion-safe:animate-spin" />
            {{ t('userLoading.refreshingUsage', { time: new Date(preview.savedAt).toLocaleTimeString() }) }}
          </div>
          <UsageTable
            flat
            :data="preview?.items ?? usageLogs"
            :loading="loading && !preview"
            :columns="visibleColumns"
            :server-side-sort="true"
            :show-account-billing="false"
            :show-upstream-endpoint="false"
            :default-sort-key="sortState.sort_by"
            :default-sort-order="sortState.sort_order"
            @sort="handleSort"
            @ipGeoBatchFailed="handleIpGeoBatchFailed"
          />
        </div>

        <Pagination
          v-if="(preview?.total ?? pagination.total) > 0"
          :page="pagination.page"
          :total="preview?.total ?? pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>

      <UserReadError
        v-else-if="activeTab === 'errors' && errorViewEnabled && errorsFailed"
        data-testid="errors-failed"
        :message="t('usage.errors.failedToLoad')"
        @retry="loadErrors"
      />
      <UserErrorRequestsTable
        v-else-if="activeTab === 'errors' && errorViewEnabled"
        :rows="errorRows"
        :total="errorTotal"
        :loading="errorLoading"
        :page="errorPage"
        :page-size="errorPageSize"
        :sort-by="errorSortBy"
        :sort-order="errorSortOrder"
        :visible-column-keys="errVisibleColumnKeys"
        @sort="onErrorSort"
        @update:page="onErrorPage"
        @update:pageSize="onErrorPageSize"
        @ipGeoBatchFailed="handleIpGeoBatchFailed"
      />
        <MediaTaskHistory v-if="mediaMounted" v-show="activeTab === 'media'" />
      </div>
    </div>
  </AppLayout>

</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usagePreview } from './usagePreview'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { keysAPI, usageAPI, userGroupsAPI } from '@/api'
import type { KeyOption } from '@/api/keys'
import UserReadError from '@/components/user/UserReadError.vue'
import { useLazyPanel } from '@/components/user/useLazyPanel'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import UsageStatsCards from '@/components/admin/usage/UsageStatsCards.vue'
import UsageTable from '@/components/admin/usage/UsageTable.vue'
import Icon from '@/components/icons/Icon.vue'
import { defaultUsageFilters, getLast24HoursRangeDates, initialLogs, initialStats } from '@/router/initialData'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { monthWindowStart } from '@/utils/monthWindow'
import { formatReasoningEffort } from '@/utils/format'
import { getBillingModeLabel, getDisplayBillingMode as resolveDisplayBillingMode } from '@/utils/billingMode'
import { resolveUsageRequestType, requestTypeToLegacyStream } from '@/utils/usageRequestType'
import type {
  Group,
  GroupStat,
  ModelStat,
  TrendDataPoint,
  UsageLog,
  UsageQueryParams,
  UsageStatsResponse,
  UserErrorRequest,
} from '@/types'
import type { Column } from '@/components/common/types'
import { COMMON_ERROR_STATUS_CODES } from '@/utils/errorBadges'

const ModelDistributionChart = useLazyPanel(() => import('@/components/charts/ModelDistributionChart.vue'))
const GroupDistributionChart = useLazyPanel(() => import('@/components/charts/GroupDistributionChart.vue'))
const EndpointDistributionChart = useLazyPanel(() => import('@/components/charts/EndpointDistributionChart.vue'))
const ApiKeyCosts = useLazyPanel(() => import('@/components/charts/ApiKeyCosts.vue'))
const TokenUsageTrend = useLazyPanel(() => import('@/components/charts/TokenUsageTrend.vue'))
const MediaTaskHistory = useLazyPanel(() => import('@/components/media/MediaTaskHistory.vue'))
const UserErrorRequestsTable = useLazyPanel(() => import('@/components/user/UserErrorRequestsTable.vue'))

const { t } = useI18n()
const appStore = useAppStore()

type DistributionMetric = 'tokens' | 'actual_cost'
type EndpointSource = 'inbound' | 'upstream' | 'path'

const usageStats = ref<UsageStatsResponse | null>(null)
const usageLogs = shallowRef<UsageLog[]>([])
const pendingPreview = shallowRef<ReturnType<typeof usagePreview>>()
const preview = computed(() => loading.value ? pendingPreview.value?.page : undefined)
const showKeyCosts = ref(false)
const costRefreshId = ref(0)
const CHARTS_PREFERENCE = 'user-usage-charts-expanded'
const showCharts = ref(false)
const trendData = ref<TrendDataPoint[] | null>(null)
const requestedModelStats = ref<ModelStat[] | null>(null)
const groupStats = ref<GroupStat[] | null>(null)
const chartsFailed = ref(false)
const modelStatsFailed = ref(false)
const logsFailed = ref(false)
const errorsFailed = ref(false)
let logsReady = false
let errorsReady = false

const loading = ref(false)
const chartsLoading = ref(false)
const modelStatsLoading = ref(false)
const endpointStatsLoading = ref(true)
const exporting = ref(false)
const errorRows = ref<UserErrorRequest[]>([])
const errorLoading = ref(false)
const errorPage = ref(1)
const errorPageSize = ref(20)
const errorSortBy = ref('created_at')
const errorSortOrder = ref<'asc' | 'desc'>('desc')
const errorTotal = ref(0)
const errorFilter = ref<{ model: string | null; category: string; api_key_id: number | null; status_code: number | null }>({
  model: '',
  category: '',
  api_key_id: null,
  status_code: null,
})

const errorKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allKeys') },
  ...apiKeys.value.map((k) => ({ value: k.id, label: k.name })),
])

// 模型候选取自当前已加载错误中出现过的模型；creatable 允许输入任意片段做后端模糊。
const errorModelOptions = computed<SelectOption[]>(() => {
  const seen = new Set<string>()
  const opts: SelectOption[] = []
  for (const r of errorRows.value) {
    if (r.model && !seen.has(r.model)) {
      seen.add(r.model)
      opts.push({ value: r.model, label: r.model })
    }
  }
  return opts
})

const errorCategoryCodes = ['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber']

const errorCategoryOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('usage.errors.allCategories') },
  ...errorCategoryCodes.map((c) => ({ value: c, label: t('usage.errors.categories.' + c) })),
])

// 状态码候选用固定常用列表(与管理端 UsageFilters 共用常量),不受当前页数据限制:
// 后端 status_code 过滤对全量生效,若只列当前页出现过的码,用户就选不到仅在后续页的码。
const errorStatusOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allStatuses') },
  ...COMMON_ERROR_STATUS_CODES.map((c) => ({ value: c, label: String(c) })),
])

const applyErrorFilters = () => {
  errorPage.value = 1
  errorTotal.value = 0
  void loadErrors()
}

let abortController: AbortController | null = null
let chartController: AbortController | undefined
let statsController: AbortController | undefined
let errorController: AbortController | undefined
let modelStatsController: AbortController | undefined

const getGranularityForRange = (start: string, end: string): 'day' | 'hour' => {
  const startTime = new Date(`${start}T00:00:00`).getTime()
  const endTime = new Date(`${end}T00:00:00`).getTime()
  return Math.ceil((endTime - startTime) / (1000 * 60 * 60 * 24)) <= 1 ? 'hour' : 'day'
}

const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)
const granularity = ref<'day' | 'hour'>(getGranularityForRange(startDate.value, endDate.value))

const modelDistributionMetric = ref<DistributionMetric>('tokens')
const groupDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionMetric = ref<DistributionMetric>('tokens')
const endpointDistributionSource = ref<EndpointSource>('inbound')
const mediaMounted = ref(false)
type UsageTab = 'usage' | 'errors' | 'media'
const activeTab = ref<UsageTab>('usage')
const errorViewEnabled = computed(() => appStore.cachedPublicSettings?.allow_user_view_error_requests ?? false)

const filters = ref<UsageQueryParams>(defaultUsageFilters(defaultRange))

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
})
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc',
})

const granularityOptions = computed<SelectOption[]>(() => [
  { value: 'day', label: t('admin.dashboard.day') },
  { value: 'hour', label: t('admin.dashboard.hour') },
])
const requestTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'ws_v2', label: t('usage.ws') },
  { value: 'live', label: t('usage.live') },
  { value: 'stream', label: t('usage.stream') },
  { value: 'sync', label: t('usage.sync') },
])
const compactionOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allCompactionTypes') },
  { value: true, label: t('usage.compactionOnly') },
])
// 订阅功能关闭后只剩余额计费，「计费类型」筛选（余额/订阅）失去意义，整块隐藏。
const subscriptionFeatureEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))
const billingTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingTypes') },
  { value: 0, label: t('admin.usage.billingTypeBalance') },
  { value: 1, label: t('admin.usage.billingTypeSubscription') },
])
const billingModeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingModes') },
  { value: 'token', label: t('admin.usage.billingModeToken') },
  { value: 'per_request', label: t('admin.usage.billingModePerRequest') },
  { value: 'image', label: t('admin.usage.billingModeImage') },
  { value: 'video', label: t('admin.usage.billingModeVideo') },
])

const apiKeys = ref<KeyOption[]>([])
const keySearch = ref<string>()
const nextBeforeId = ref(0)
const keyLoading = ref(false)
const keyFailed = ref(false)
let keyController: AbortController | undefined
const keySelector = computed(() => ({
  remote: true,
  loading: keyLoading.value,
  moreLabel: keyLoading.value ? t('userLoading.loadingKeys')
    : keyFailed.value ? `${t('userLoading.keyLookupFailed')} · ${t('userLoading.retry')}`
    : nextBeforeId.value ? t('userLoading.more') : undefined,
  onOpen: () => loadKeyOptions(''),
  onSearch: (query: string) => loadKeyOptions(query.trim()),
  onLoadMore: () => loadKeyOptions(keySearch.value ?? '', true)
}))
const groups = ref<Group[]>([])
const groupsLoading = ref(false)
const groupsFailed = ref(false)
const modelOptionValues = ref<string[]>([])

const apiKeyOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allApiKeys') },
  ...apiKeys.value.map((key) => ({ value: key.id, label: key.name })),
])
const groupOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allGroups') },
  ...groups.value.map((group) => ({ value: group.id, label: group.name })),
  ...(groupsLoading.value ? [{ value: '', label: t('common.loading'), disabled: true }] : []),
])
const modelOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allModels') },
  ...modelOptionValues.value.map((model) => ({ value: model, label: model })),
  ...(modelStatsLoading.value ? [{ value: '', label: t('common.loading'), disabled: true }] : []),
])

const normalizedFilters = computed<UsageQueryParams>(() => {
  const requestType = filters.value.request_type
  const legacyStream = requestType ? requestTypeToLegacyStream(requestType) : filters.value.stream
  return {
    ...filters.value,
    start_date: startDate.value,
    end_date: endDate.value,
    stream: legacyStream === null ? undefined : legacyStream,
  }
})

// The page can query longer ranges. Only cap the cost panel in that case.
const costFilters = computed(() => {
  const end = endDate.value || defaultRange.end
  const earliest = monthWindowStart(end)
  return {
    ...normalizedFilters.value,
    start_date: startDate.value < earliest ? earliest : startDate.value,
    end_date: end,
  }
})

const buildUsageListParams = (page: number, pageSize: number): UsageQueryParams => ({
  page,
  page_size: pageSize,
  ...normalizedFilters.value,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order,
})

const loadLogs = async () => {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  usageLogs.value = []
  logsReady = false
  logsFailed.value = false
  const params = buildUsageListParams(pagination.page, pagination.page_size)
  const page = usagePreview(params)
  pendingPreview.value = page
  loading.value = true
  try {
    const firstPage = initialLogs.take(JSON.stringify(params), controller.signal)
    const res = await (firstPage ?? usageAPI.query(params, { signal: controller.signal }))
    if (!controller.signal.aborted) {
      page.remember(res)
      usageLogs.value = res.items
      pagination.total = res.total
      logsReady = true
    }
  } catch {
    if (!controller.signal.aborted) {
      page.forget()
      logsFailed.value = true
    }
  } finally {
    if (abortController === controller) {
      pendingPreview.value = undefined
      loading.value = false
    }
  }
}

const loadStats = async () => {
  statsController?.abort()
  statsController = new AbortController()
  const { signal } = statsController
  usageStats.value = null
  endpointStatsLoading.value = true
  try {
    const params = normalizedFilters.value
    const firstStats = initialStats.take(JSON.stringify(params), signal)
    const stats = await (firstStats ?? usageAPI.getStats(params, undefined, signal))
    if (signal.aborted) return
    usageStats.value = stats
  } catch {
    if (!signal.aborted) usageStats.value = null
  } finally {
    if (!signal.aborted) endpointStatsLoading.value = false
  }
}

// The dropdown and the optional chart share this request, including an empty result.
const loadModelStats = async () => {
  if (modelStatsLoading.value || requestedModelStats.value !== null) return
  modelStatsFailed.value = false
  modelStatsController = new AbortController()
  const { signal } = modelStatsController
  modelStatsLoading.value = true
  try {
    const response = await usageAPI.getDashboardModels({
      ...normalizedFilters.value,
      model_source: 'requested',
    }, signal)
    if (signal.aborted) return
    requestedModelStats.value = response.models || []
    refreshModelOptions(response.models || [])
  } catch {
    if (!signal.aborted) modelStatsFailed.value = true
  } finally {
    if (!signal.aborted) modelStatsLoading.value = false
  }
}

const loadChartData = async () => {
  chartController?.abort()
  chartController = new AbortController()
  const { signal } = chartController
  chartsLoading.value = true
  chartsFailed.value = false
  trendData.value = null
  // Changing the time bucket leaves group totals unchanged.
  const includeGroups = groupStats.value === null
  try {
    const snapshot = await usageAPI.getDashboardSnapshotV2({
      ...normalizedFilters.value,
      granularity: granularity.value,
      include_trend: true,
      include_model_stats: false,
      include_group_stats: includeGroups,
    }, signal)
    if (signal.aborted) return
    trendData.value = snapshot.trend || []
    if (includeGroups) groupStats.value = snapshot.groups || []
  } catch {
    if (!signal.aborted) chartsFailed.value = true
  } finally {
    if (!signal.aborted) chartsLoading.value = false
  }
}

const refreshModelOptions = (models: ModelStat[]) => {
  const current = filters.value.model
  const set = new Set(modelOptionValues.value)
  models.forEach((item) => {
    if (item.model) set.add(item.model)
  })
  if (current) set.add(current)
  modelOptionValues.value = Array.from(set).sort()
}

const stopCharts = () => {
  chartController?.abort()
  modelStatsController?.abort()
  chartsLoading.value = false
  modelStatsLoading.value = false
  modelStatsFailed.value = false
  chartsFailed.value = false
}

const ensureCharts = () => {
  if (!showCharts.value) return
  void loadModelStats()
  if (!trendData.value && !chartsLoading.value) void loadChartData()
}

const toggleCharts = () => {
  showCharts.value = !showCharts.value
  try {
    localStorage.setItem(CHARTS_PREFERENCE, showCharts.value ? '1' : '0')
  } catch {
    // The current page remains usable if browser storage is disabled.
  }
  if (showCharts.value) ensureCharts()
  else stopCharts()
}

let lastModelScope = ''
const refreshUsage = () => {
  // Keep alternate model choices when picking a model, not across a different key or date.
  const scope = JSON.stringify({ ...normalizedFilters.value, model: undefined })
  if (scope !== lastModelScope) {
    modelOptionValues.value = filters.value.model ? [filters.value.model] : []
    lastModelScope = scope
  }
  stopCharts()
  requestedModelStats.value = null
  trendData.value = null
  groupStats.value = null
  logsReady = false
  if (activeTab.value === 'usage') void loadLogs()
  void loadStats()
  ensureCharts()
}

const applyFilters = () => {
  pagination.page = 1
  pagination.total = 0
  refreshUsage()
  resetErrorRows()
}

const refreshData = () => {
  if (showKeyCosts.value) costRefreshId.value++
  refreshUsage()
}

const resetFilters = () => {
  const range = getLast24HoursRangeDates()
  startDate.value = range.start
  endDate.value = range.end
  filters.value = defaultUsageFilters(range)
  granularity.value = getGranularityForRange(range.start, range.end)
  if (activeTab.value === 'errors') {
    errorFilter.value = { model: '', category: '', api_key_id: null, status_code: null }
  }
  applyFilters()
}

const onDateRangeChange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  startDate.value = range.startDate
  endDate.value = range.endDate
  filters.value.start_date = range.startDate
  filters.value.end_date = range.endDate
  granularity.value = getGranularityForRange(range.startDate, range.endDate)
  applyFilters()
}

const handlePageChange = (page: number) => {
  pagination.page = page
  void loadLogs()
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadLogs()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  void loadLogs()
}

const handleIpGeoBatchFailed = () => {
  appStore.showError(t('usage.ipGeo.batchFailed'))
}

const getRequestTypeExportText = (log: UsageLog): string => {
  const requestType = resolveUsageRequestType(log)
  if (requestType === 'cyber') return 'Cyber'
  if (requestType === 'live') return 'Live'
  if (requestType === 'ws_v2') return 'WS'
  if (requestType === 'stream') return 'Stream'
  if (requestType === 'sync') return 'Sync'
  return 'Unknown'
}

const getDisplayBillingMode = (
  row: Pick<UsageLog, 'billing_mode' | 'image_count'> | null | undefined
): string | null | undefined => resolveDisplayBillingMode(row)

const escapeCSVValue = (value: unknown): string => {
  if (value == null) return ''
  const str = String(value)
  const escaped = str.replace(/"/g, '""')
  if (str === '-') return str
  if (/^[=+\-@\t\r]/.test(str)) return `"\'${escaped}"`
  if (/[,"\n\r]/.test(str)) return `"${escaped}"`
  return str
}

// Exports keep their original filter snapshot, but must stop when this account's view is gone.
const exportController = new AbortController()
const EXPORT_PAGE_SIZE = 1000
const EXPORT_RATE_LIMIT_MAX_RETRIES = 3
const EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS = 60

// 导出逐页请求计入按用户的重查询限流；429 时按 Retry-After 等待后重试同一页。
const queryExportPage = async (params: UsageQueryParams) => {
  const { signal } = exportController
  for (let attempt = 0; ; attempt++) {
    if (signal.aborted) throw new DOMException('Export canceled', 'AbortError')
    try {
      return await usageAPI.query(params, { signal })
    } catch (error: any) {
      if (signal.aborted || error?.status !== 429 || attempt >= EXPORT_RATE_LIMIT_MAX_RETRIES) throw error
      const waitSeconds = Math.min(
        Math.max(error.retry_after_seconds ?? EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS, 1),
        EXPORT_RATE_LIMIT_MAX_WAIT_SECONDS
      )
      appStore.showInfo(t('usage.exportRateLimited', { seconds: waitSeconds }))
      await new Promise<void>(resolve => {
        const timer = setTimeout(finish, waitSeconds * 1000)
        function finish() {
          clearTimeout(timer)
          signal.removeEventListener('abort', finish)
          resolve()
        }
        signal.addEventListener('abort', finish, { once: true })
      })
    }
  }
}

const exportToCSV = async () => {
  if (pagination.total === 0) {
    appStore.showWarning(t('usage.noDataToExport'))
    return
  }
  exporting.value = true
  appStore.showInfo(t('usage.preparingExport'))
  try {
    const allLogs: UsageLog[] = []
    const exportParams = buildUsageListParams(1, EXPORT_PAGE_SIZE)
    const totalPages = Math.ceil(pagination.total / EXPORT_PAGE_SIZE)
    for (let page = 1; page <= totalPages; page++) {
      const response = await queryExportPage({ ...exportParams, page })
      if (exportController.signal.aborted) return
      allLogs.push(...response.items)
    }
    if (allLogs.length === 0) {
      appStore.showWarning(t('usage.noDataToExport'))
      return
    }
    const headers = [
      'Time',
      'API Key Name',
      'Model',
      'Reasoning Effort',
      'Inbound Endpoint',
      'IP Address',
      'Type',
      'Billing Mode',
      'Input Tokens',
      'Output Tokens',
      'Cache Read Tokens',
      'Cache Creation Tokens',
      'Rate Multiplier',
      'Billed Cost',
      'Original Cost',
      'First Token (ms)',
      'Duration (ms)',
    ]
    const rows = allLogs.map((log) => [
      log.created_at,
      log.api_key?.name || '',
      log.model,
      formatReasoningEffort(log.reasoning_effort),
      log.inbound_endpoint || '',
      log.ip_address || '',
      getRequestTypeExportText(log),
      getBillingModeLabel(getDisplayBillingMode(log), t),
      log.input_tokens,
      log.output_tokens,
      log.cache_read_tokens,
      log.cache_creation_tokens,
      log.rate_multiplier,
      log.actual_cost.toFixed(8),
      log.total_cost.toFixed(8),
      log.first_token_ms ?? '',
      log.duration_ms ?? '',
    ].map(escapeCSVValue))
    const csvContent = [
      headers.map(escapeCSVValue).join(','),
      ...rows.map((row) => row.join(',')),
    ].join('\n')
    const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `usage_${exportParams.start_date}_to_${exportParams.end_date}.csv`
    link.click()
    window.URL.revokeObjectURL(url)
    appStore.showSuccess(t('usage.exportSuccess'))
  } catch (error) {
    if (exportController.signal.aborted) return
    console.error('CSV Export failed:', error)
    appStore.showError(t('usage.exportFailed'))
  } finally {
    exporting.value = false
  }
}

const ALWAYS_VISIBLE = ['created_at']
const DEFAULT_HIDDEN_COLUMNS = ['user_agent']
const HIDDEN_COLUMNS_KEY = 'user-usage-hidden-columns'

const allColumns = computed<Column[]>(() => [
  { key: 'api_key', label: t('usage.apiKeyFilter'), sortable: false },
  { key: 'model', label: t('usage.model'), sortable: true },
  { key: 'reasoning_effort', label: t('usage.reasoningEffort'), sortable: false },
  { key: 'endpoint', label: t('usage.endpoint'), sortable: false },
  { key: 'ip_address', label: 'IP', sortable: false },
  { key: 'group', label: t('admin.usage.group'), sortable: false },
  { key: 'stream', label: t('usage.type'), sortable: false },
  { key: 'billing_mode', label: t('admin.usage.billingMode'), sortable: false },
  { key: 'tokens', label: t('usage.tokens'), sortable: false },
  { key: 'cost', label: t('usage.cost'), sortable: false },
  { key: 'latency', label: t('usage.latency'), sortable: false },
  { key: 'created_at', label: t('usage.time'), sortable: true },
  { key: 'user_agent', label: t('usage.userAgent'), sortable: false },
])

const hiddenColumns = reactive<Set<string>>(new Set())
const toggleableColumns = computed(() => allColumns.value.filter((col) => !ALWAYS_VISIBLE.includes(col.key)))
const visibleColumns = computed(() =>
  allColumns.value.filter((col) => ALWAYS_VISIBLE.includes(col.key) || !hiddenColumns.has(col.key))
)
const isColumnVisible = (key: string) => !hiddenColumns.has(key)
const toggleColumn = (key: string) => {
  if (hiddenColumns.has(key)) hiddenColumns.delete(key)
  else hiddenColumns.add(key)
  localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
}
const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    const values = saved ? JSON.parse(saved) as string[] : DEFAULT_HIDDEN_COLUMNS
    values.forEach((key) => hiddenColumns.add(key))
  } catch {
    DEFAULT_HIDDEN_COLUMNS.forEach((key) => hiddenColumns.add(key))
  }
}

// 错误请求 tab 独立列设置(机制同用量列设置,存储互不影响)
const ERR_ALWAYS_VISIBLE = ['status', 'created_at']
const ERR_DEFAULT_HIDDEN_COLUMNS = ['user_agent']
const ERR_HIDDEN_COLUMNS_KEY = 'user-usage-error-hidden-columns'

// key 须与 UserErrorRequestsTable 的 allColumns 一致
const errAllColumns = computed<Column[]>(() => [
  { key: 'key_name', label: t('usage.errors.keyName') },
  { key: 'model', label: t('usage.errors.model') },
  { key: 'endpoint', label: t('usage.errors.endpoint') },
  { key: 'client_ip', label: 'IP' },
  { key: 'group', label: t('admin.usage.group') },
  { key: 'type', label: t('usage.type') },
  { key: 'platform', label: t('usage.errors.platform') },
  { key: 'category', label: t('usage.errors.category') },
  { key: 'status', label: t('usage.errors.status') },
  { key: 'message', label: t('usage.errors.message') },
  { key: 'created_at', label: t('usage.errors.time') },
  { key: 'user_agent', label: t('usage.userAgent') },
])

const errHiddenColumns = reactive<Set<string>>(new Set())
const errToggleableColumns = computed(() =>
  errAllColumns.value.filter((col) => !ERR_ALWAYS_VISIBLE.includes(col.key))
)
const errVisibleColumnKeys = computed(() =>
  errAllColumns.value
    .filter((col) => ERR_ALWAYS_VISIBLE.includes(col.key) || !errHiddenColumns.has(col.key))
    .map((col) => col.key)
)
const isErrColumnVisible = (key: string) => !errHiddenColumns.has(key)
const toggleErrColumn = (key: string) => {
  if (errHiddenColumns.has(key)) errHiddenColumns.delete(key)
  else errHiddenColumns.add(key)
  localStorage.setItem(ERR_HIDDEN_COLUMNS_KEY, JSON.stringify([...errHiddenColumns]))
}
const loadSavedErrColumns = () => {
  try {
    const saved = localStorage.getItem(ERR_HIDDEN_COLUMNS_KEY)
    const values = saved ? (JSON.parse(saved) as string[]) : ERR_DEFAULT_HIDDEN_COLUMNS
    values.forEach((key) => errHiddenColumns.add(key))
  } catch {
    ERR_DEFAULT_HIDDEN_COLUMNS.forEach((key) => errHiddenColumns.add(key))
  }
}

// 列设置下拉按当前 tab 分发
const currentToggleableColumns = computed(() =>
  activeTab.value === 'errors' ? errToggleableColumns.value : toggleableColumns.value
)
const isCurrentColumnVisible = (key: string) =>
  activeTab.value === 'errors' ? isErrColumnVisible(key) : isColumnVisible(key)
const toggleCurrentColumn = (key: string) => {
  if (activeTab.value === 'errors') toggleErrColumn(key)
  else toggleColumn(key)
}

const showColumnDropdown = ref(false)
const columnDropdownRef = ref<HTMLElement | null>(null)
const handleColumnClickOutside = (event: MouseEvent) => {
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(event.target as HTMLElement)) {
    showColumnDropdown.value = false
  }
}

// A filter needs names, never credentials. Keep selected labels when a new search starts.
const loadKeyOptions = async (query: string, append = false) => {
  if (keySearch.value === query) {
    if (keyLoading.value || (!keyFailed.value && (!append || !nextBeforeId.value))) return
  } else {
    keyController?.abort()
    keySearch.value = query
    nextBeforeId.value = 0
    apiKeys.value = apiKeys.value.filter(key =>
      key.id === filters.value.api_key_id || key.id === errorFilter.value.api_key_id)
  }
  keyController = new AbortController()
  const { signal } = keyController
  keyLoading.value = true
  keyFailed.value = false
  try {
    const page = await keysAPI.listOptions(query, nextBeforeId.value, signal)
    if (signal.aborted) return
    const unique = new Map(apiKeys.value.map(key => [key.id, key]))
    for (const key of page.items) unique.set(key.id, key)
    apiKeys.value = [...unique.values()]
    nextBeforeId.value = page.items.length ? page.next_before_id : 0
  } catch {
    if (!signal.aborted) keyFailed.value = true
  } finally {
    if (!signal.aborted) keyLoading.value = false
  }
}

let groupController: AbortController | undefined
const loadGroups = async () => {
  if (groupController) return
  groupController = new AbortController()
  const { signal } = groupController
  groupsFailed.value = false
  groupsLoading.value = true
  try {
    const available = await userGroupsAPI.getAvailable(signal)
    if (!signal.aborted) groups.value = available
  } catch {
    if (signal.aborted) return
    groupController = undefined
    groupsFailed.value = true
  } finally {
    if (!signal.aborted) groupsLoading.value = false
  }
}

const resetErrorRows = () => {
  errorsReady = false
  errorTotal.value = 0
  errorPage.value = 1
  if (activeTab.value === 'errors') {
    void loadErrors()
  } else {
    errorController?.abort()
    errorLoading.value = false
    errorRows.value = []
    errorTotal.value = 0
  }
}

const loadErrors = async () => {
  if (!errorViewEnabled.value || activeTab.value !== 'errors') return
  errorController?.abort()
  errorRows.value = []
  errorsReady = false
  errorsFailed.value = false
  errorController = new AbortController()
  const { signal } = errorController
  errorLoading.value = true
  try {
    const resp = await usageAPI.listMyErrorRequests({
      page: errorPage.value,
      page_size: errorPageSize.value,
      start_date: startDate.value,
      end_date: endDate.value,
      model: (errorFilter.value.model ?? '').trim() || undefined,
      category: errorFilter.value.category || undefined,
      api_key_id: errorFilter.value.api_key_id ?? undefined,
      status_code: errorFilter.value.status_code ?? undefined,
      sort_by: errorSortBy.value,
      sort_order: errorSortOrder.value,
    }, signal)
    if (signal.aborted) return
    errorRows.value = resp.items
    errorTotal.value = resp.total
    errorsReady = true
  } catch {
    if (!signal.aborted) errorsFailed.value = true
  } finally {
    if (!signal.aborted) errorLoading.value = false
  }
}

const onErrorSort = (sortBy: string, sortOrder: 'asc' | 'desc') => {
  errorSortBy.value = sortBy
  errorSortOrder.value = sortOrder
  errorPage.value = 1
  void loadErrors()
}

const onErrorPage = (page: number) => {
  errorPage.value = page
  void loadErrors()
}

const onErrorPageSize = (pageSize: number) => {
  errorPageSize.value = pageSize
  errorPage.value = 1
  void loadErrors()
}

const switchTab = (tab: UsageTab) => {
  if (tab === activeTab.value || (tab === 'errors' && !errorViewEnabled.value)) return
  abortController?.abort()
  errorController?.abort()
  loading.value = false
  errorLoading.value = false
  activeTab.value = tab
  if (tab === 'usage' && !logsReady) void loadLogs()
  if (tab === 'errors' && !errorsReady) void loadErrors()
  if (tab === 'media') mediaMounted.value = true
}

watch(errorViewEnabled, enabled => {
  if (enabled) return
  if (activeTab.value === 'errors') switchTab('usage')
  resetErrorRows()
})

onMounted(() => {
  try {
    showCharts.value = localStorage.getItem(CHARTS_PREFERENCE) === '1'
  } catch {
    showCharts.value = false
  }
  loadSavedColumns()
  loadSavedErrColumns()
  document.addEventListener('click', handleColumnClickOutside)
  refreshData()
})

onUnmounted(() => {
  exportController.abort()
  keyController?.abort()
  errorController?.abort()
  chartController?.abort()
  statsController?.abort()
  modelStatsController?.abort()
  groupController?.abort()
  abortController?.abort()
  document.removeEventListener('click', handleColumnClickOutside)
})

</script>
