<template>
  <div class="mt-4" aria-live="polite">
    <div v-if="loading" class="flex justify-center py-8"><LoadingSpinner /></div>
    <UserReadError v-else-if="failed" data-testid="costs-failed" :message="t('usage.keyCosts.failed')" @retry="retry++" />
    <p v-else-if="!points.length" class="py-6 text-center text-sm text-gray-500">{{ t('common.noData') }}</p>
    <template v-else>
      <dl class="grid gap-2 text-xs text-gray-500 dark:text-dark-300 sm:grid-cols-3 sm:gap-4">
        <div v-for="item in metrics" :key="item.label" class="flex items-center justify-between rounded-xl bg-gray-50 px-4 py-3 dark:bg-dark-700 sm:block">
          <dt>{{ item.label }}</dt>
          <dd class="text-lg font-semibold tabular-nums sm:mt-1" :class="item.color">{{ item.value }}</dd>
        </div>
      </dl>
      <div class="relative my-5 h-64">
        <Bar :data="summary.chart" :options="options" :aria-label="t('usage.keyCosts.trend')" />
      </div>
      <div class="max-h-72 overflow-auto">
        <table class="w-full whitespace-nowrap text-right text-xs tabular-nums text-gray-700 dark:text-dark-200">
          <thead class="sticky top-0 bg-white text-gray-500 dark:bg-dark-800 dark:text-dark-300">
            <tr>
              <th class="py-2 text-left">API Key</th>
              <th class="hidden px-3 sm:table-cell">{{ t('usage.totalRequests') }}</th>
              <th class="hidden px-3 sm:table-cell">Token</th>
              <th class="px-3">{{ t('usage.keyCosts.actual') }}</th>
              <th class="hidden sm:table-cell">{{ t('usage.keyCosts.share') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
            <tr v-for="row in summary.rows" :key="row.api_key_id">
              <td class="py-2 text-left">
                <span class="mr-2 inline-block h-2 w-2 rounded-full" :style="{ backgroundColor: row.color }"></span>
                <span class="inline-block max-w-32 truncate align-middle sm:max-w-52" :title="row.label">{{ row.label }}</span>
                <span class="ml-4 block font-mono sm:ml-2 sm:inline text-gray-500 dark:text-dark-300">{{ row.masked_key }}</span>
                <span class="ml-4 block text-gray-500 dark:text-dark-300 sm:hidden">
                  {{ t('usage.totalRequests') }} {{ row.requests.toLocaleString() }} · {{ formatCompactNumber(row.tokens) }} Token
                </span>
              </td>
              <td class="hidden px-3 sm:table-cell">{{ row.requests.toLocaleString() }}</td>
              <td class="hidden px-3 sm:table-cell">{{ row.tokens.toLocaleString() }}</td>
              <td class="font-medium text-emerald-600 dark:text-emerald-400 sm:px-3">
                {{ money(row.actual_cost) }}
                <span class="block text-gray-500 dark:text-dark-300 sm:hidden">{{ (100 * row.share).toFixed(2) }}%</span>
              </td>
              <td class="hidden sm:table-cell">{{ (100 * row.share).toFixed(2) }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Bar } from 'vue-chartjs'
import { Chart as ChartJS, BarElement, CategoryScale, LinearScale, Tooltip, type ChartOptions } from 'chart.js'
import { usageAPI } from '@/api'
import type { ApiKeyCostPoint } from '@/api/usage'
import type { UsageQueryParams } from '@/types'
import { useTheme } from '@/composables/useTheme'
import { formatCompactNumber } from '@/utils/format'
import UserReadError from '@/components/user/UserReadError.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { summarizeKeyCosts } from './apiKeyCosts'

ChartJS.register(BarElement, CategoryScale, LinearScale, Tooltip)
const props = defineProps<{ filters: UsageQueryParams; refreshId: number }>()
const { t } = useI18n()
const { isDark } = useTheme()
const points = ref<ApiKeyCostPoint[]>([])
const loading = ref(false)
const failed = ref(false)
const retry = ref(0)
const summary = computed(() => summarizeKeyCosts(
  points.value, t('usage.keyCosts.deleted'), t('usage.keyCosts.other'), props.filters.start_date, props.filters.end_date
))
const money = (value: number) => '$' + value.toFixed(4)
const metrics = computed(() => {
  const { totals } = summary.value
  const neutral = 'text-gray-900 dark:text-white'
  return [
    { label: t('usage.keyCosts.actual'), value: money(totals.actual_cost), color: 'text-emerald-600 dark:text-emerald-400' },
    { label: t('usage.totalRequests'), value: totals.requests.toLocaleString(), color: neutral },
    { label: t('usage.totalTokens'), value: formatCompactNumber(totals.tokens), color: neutral }
  ]
})
const options = computed<ChartOptions<'bar'>>(() => {
  const color = isDark.value ? '#cbd5e1' : '#64748b'
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: { mode: 'index', intersect: false },
    scales: {
      x: { stacked: true, grid: { display: false }, ticks: { color, maxTicksLimit: 10, maxRotation: 0,
        callback(_, i) { return summary.value.chart.labels[i]?.slice(5) }
      } },
      y: { stacked: true, beginAtZero: true, grid: { color: isDark.value ? '#334155' : '#edf2f7' },
        ticks: { color, callback: value => '$' + value } }
    },
    plugins: {
      legend: { display: false },
      tooltip: {
        backgroundColor: isDark.value ? '#1e293b' : '#fff',
        titleColor: isDark.value ? '#fff' : '#0f172a',
        bodyColor: isDark.value ? '#e2e8f0' : '#334155',
        borderColor: isDark.value ? '#475569' : '#e2e8f0',
        borderWidth: 1,
        padding: 12,
        cornerRadius: 12,
        bodySpacing: 5,
        filter: item => item.parsed.y !== 0,
        callbacks: {
          title: items => items.length ? items[0].label + '    ' + money(items.reduce((sum, item) => sum + (item.parsed.y ?? 0), 0)) : '',
          label: item => ' ' + item.dataset.label + '    ' + money(item.parsed.y ?? 0)
        }
      }
    }
  }
})

watch([() => props.filters, () => props.refreshId, retry], async (_, __, onCleanup) => {
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  loading.value = true
  points.value = []
  failed.value = false
  try {
    const data = await usageAPI.getApiKeyCosts({ ...props.filters, granularity: 'day' }, controller.signal)
    if (!controller.signal.aborted) points.value = data
  } catch {
    if (!controller.signal.aborted) failed.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}, { immediate: true })
</script>
