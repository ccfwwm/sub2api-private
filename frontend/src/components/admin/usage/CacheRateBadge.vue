<template>
  <span
    data-testid="cache-rate"
    class="inline-flex shrink-0 items-center whitespace-nowrap rounded px-1.5 py-0.5 text-xs font-medium leading-4 tabular-nums"
    :class="color"
    :title="label"
    :aria-label="label"
  >{{ value }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ rate: number | null }>()
const { t } = useI18n()
// Match the color band to the percentage shown, including at rounding boundaries.
const rounded = computed(() => props.rate?.toFixed(1))
const value = computed(() => rounded.value == null ? '—' : rounded.value + '%')
const label = computed(() => t('admin.usage.cacheRate') + ' ' + value.value)
const color = computed(() => {
  const rate = Number(rounded.value)
  if (rate >= 70) return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300'
  if (rate >= 40) return 'bg-blue-100 text-blue-800 dark:bg-blue-500/15 dark:text-blue-300'
  if (rate >= 10) return 'bg-orange-100 text-orange-800 dark:bg-orange-500/15 dark:text-orange-300'
  return 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-200'
})
</script>
