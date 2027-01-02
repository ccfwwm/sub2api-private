<template>
  <AppLayout>
    <div class="space-y-5">
      <DashboardHero
        :title="t('dashboard.userOverview')"
        :products="!appStore.backendModeEnabled"
        :balance="authStore.isSimpleMode ? undefined : authStore.user?.balance"
        :can-recharge="showPurchase && !subscriptionOnly"
      >
        <router-link v-if="showPurchase" to="/purchase">
          <Icon name="creditCard" size="sm" />{{ t(subscriptionOnly ? 'nav.subscribe' : 'nav.recharge') }}
        </router-link>
        <router-link to="/docs"><Icon name="book" size="sm" />{{ t('nav.interfaceDocs') }}</router-link>
        <router-link to="/keys"><Icon name="key" size="sm" />{{ t('dashboard.apiKeys') }}</router-link>
        <router-link v-if="modelPlazaEnabled" to="/model-plaza?embedded=1"><Icon name="grid" size="sm" />{{ t('nav.modelPlaza') }}</router-link>
      </DashboardHero>
      <DashboardFeedback :label="t('dashboard.userOverview')" :state="stats" @retry="stats.load()" />
      <DashboardFeedback :label="t('dashboard.platformQuota.title')" :state="quotas" @retry="quotas.load()" />
      <UserDashboardStats
        :stats="stats.data" :balance="authStore.user?.balance || 0" :is-simple="authStore.isSimpleMode"
        :platform-quotas="quotas.data" :loading="stats.loading && !stats.data"
      />

      <div ref="chartSlot" class="console-chart-slot">
        <DashboardFeedback :label="t('dashboard.tokenUsageTrend')" :state="charts" @retry="charts.load()" />
        <div v-if="!chartsVisible || !plotReady" aria-hidden="true" class="card h-64 bg-gray-100 dark:bg-dark-700" />
        <UserDashboardCharts
          v-else
          v-model:start-date="startDate"
          v-model:end-date="endDate"
          v-model:granularity="granularity"
          :loading="charts.loading && !charts.data"
          :failed="charts.failed && !charts.data"
          :trend="charts.data?.trend || []"
          :models="charts.data?.models || []"
          @date-range-change="charts.load()"
          @granularity-change="charts.load()"
          @refresh="refreshAll"
        />
      </div>
      <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div class="space-y-2 lg:col-span-2">
          <DashboardFeedback :label="t('dashboard.recentUsage')" :state="recent" @retry="recent.load()" />
          <UserDashboardRecentUsage
            v-if="recent.data || !recent.failed"
            :data="recent.data || []"
            :loading="recent.loading && !recent.data"
          />
        </div>
        <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowReactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNavigationLoadingState } from '@/composables/useNavigationLoading'
import { limitedConnection } from '@/utils/network'
import { useAppStore } from '@/stores/app'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { useAuthStore } from '@/stores/auth'
import { usageAPI } from '@/api/usage'
import { getMyPlatformQuotas } from '@/api/user'
import AppLayout from '@/components/layout/AppLayout.vue'
import DashboardHero from '@/components/layout/DashboardHero.vue'
import { useLazyPanel } from '@/components/user/useLazyPanel'
import Icon from '@/components/icons/Icon.vue'
import DashboardFeedback from '@/components/user/dashboard/DashboardFeedback.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { initialRecent, recentParams } from '@/router/initialData'

const chartSlot = ref<HTMLElement>()
const chartsVisible = ref(!limitedConnection() || typeof IntersectionObserver === 'undefined')
let chartObserver: IntersectionObserver | undefined
onMounted(() => {
  if (chartsVisible.value || !chartSlot.value) return
  chartObserver = new IntersectionObserver(entries => {
    if (entries.some(entry => entry.isIntersecting)) {
      chartsVisible.value = true
      chartObserver?.disconnect()
    }
  })
  chartObserver.observe(chartSlot.value)
})
onBeforeUnmount(() => chartObserver?.disconnect())

const UserDashboardCharts = useLazyPanel(() => import('@/components/user/dashboard/UserDashboardCharts.vue'))
const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()
const showPurchase = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.payment))
const subscriptionOnly = computed(() => resolveSiteBillingMode(appStore.cachedPublicSettings) === 'subscription_only')
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const { start_date: recentStart, end_date: recentEnd } = recentParams()
const startDate = ref(recentStart)
const endDate = ref(recentEnd)
const granularity = ref<'day' | 'hour'>('day')

// Each panel owns its request. Only retain a previous result for the same user and filters.
function useSection<T>(fetch: (signal: AbortSignal) => Promise<T>, filter = () => '') {
  let active: AbortController | undefined
  let lastFilter = ''
  const section = shallowReactive({
    data: null as T | null,
    loading: false,
    failed: false,
    updatedAt: null as Date | null,
    load,
    reset
  })
  function reset() {
    active?.abort()
    section.data = null
    section.updatedAt = null
    section.failed = false
    section.loading = false
  }
  async function load() {
    const user = authStore.user?.id
    const currentFilter = filter()
    if (!user || lastFilter !== currentFilter) reset()
    if (!user) return
    active?.abort()
    active = new AbortController()
    const { signal } = active
    lastFilter = currentFilter
    section.loading = true
    section.failed = false
    try {
      const result = await fetch(signal)
      if (signal.aborted || authStore.user?.id !== user || filter() !== currentFilter) return
      section.data = result
      section.updatedAt = new Date()
    } catch {
      if (!signal.aborted) section.failed = true
    } finally {
      if (!signal.aborted) section.loading = false
    }
  }
  onBeforeUnmount(reset)
  return section
}

const stats = useSection(usageAPI.getDashboardStats)
const charts = useSection(signal => usageAPI.getDashboardSnapshotV2({
  start_date: startDate.value,
  end_date: endDate.value,
  granularity: granularity.value,
  include_trend: true,
  include_model_stats: true,
  include_group_stats: false
}, signal), () => [startDate.value, endDate.value, granularity.value].join('/'))
// Delay Chart.js until data (or the error state) is available. Keep the
// controls mounted during subsequent refreshes so keyboard focus survives.
const plotReady = ref(false)
const { isNavigating } = useNavigationLoadingState()
watch(() => !isNavigating.value && (charts.data || charts.failed), ready => {
  if (ready) plotReady.value = true
})
const recent = useSection(async signal => {
  const params = recentParams()
  const request = initialRecent.take(JSON.stringify(params), signal) ?? usageAPI.query(params, { signal })
  return (await request).items || []
})
const quotas = useSection(async signal => (await getMyPlatformQuotas(signal)).platform_quotas ?? [])

function loadDashboard() {
  void stats.load()
  void charts.load()
  void recent.load()
  if (!authStore.isSimpleMode) void quotas.load()
}

function refreshAll() {
  void authStore.refreshUser().catch((error) => console.warn('Failed to refresh dashboard balance:', error))
  loadDashboard()
}

watch(() => authStore.user?.id, id => {
  for (const section of [stats, charts, recent, quotas]) section.reset()
  if (id) loadDashboard()
}, { immediate: true, flush: 'sync' })
</script>
