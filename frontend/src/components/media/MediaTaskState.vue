<script setup lang="ts">
import { computed } from 'vue'
import type { MediaTask } from '@/api/media'
import { useMediaTaskDisplay } from './mediaTaskDisplay'

const props = defineProps<{ task: MediaTask }>()
const { generationLabel, deliveryLabel } = useMediaTaskDisplay()
const deliveryTone = computed(() => {
  const { delivery_state: delivery, data, status } = props.task
  if (delivery === 'undelivered') return 'danger'
  if (delivery === 'ready' || (!delivery && status === 'completed')) {
    return data.every(file => file.available) ? 'success' : 'attention'
  }
  return ['review', 'expired', 'unavailable'].includes(delivery || '') ? 'attention' : 'active'
})
</script>

<template>
  <div class="flex flex-wrap items-center gap-1.5">
    <span class="state-label" :class="{
      success: task.status === 'completed',
      danger: task.status === 'failed',
      attention: task.status === 'unknown' || task.submission_phase === 'reconciling',
      active: ['queued', 'in_progress'].includes(task.status) && task.submission_phase !== 'reconciling'
    }">
      <span class="h-1.5 w-1.5 rounded-full bg-current" aria-hidden="true"></span>
      {{ generationLabel(task) }}
      <span v-if="task.status === 'in_progress' && task.progress && !task.delivery_state">{{ task.progress }}%</span>
    </span>
    <span v-if="deliveryLabel(task)" class="state-label" :class="deliveryTone" data-testid="media-delivery">
      {{ deliveryLabel(task) }}
    </span>
  </div>
</template>

<style scoped>
.state-label { @apply inline-flex items-center gap-1.5 whitespace-nowrap rounded-md px-2 py-1 text-xs font-medium; }
.success { @apply bg-emerald-50 text-emerald-800 dark:bg-emerald-400/10 dark:text-emerald-300; }
.danger { @apply bg-rose-50 text-rose-800 dark:bg-rose-400/10 dark:text-rose-300; }
.attention { @apply bg-amber-50 text-amber-800 dark:bg-amber-400/10 dark:text-amber-300; }
.active { @apply bg-sky-50 text-sky-800 dark:bg-sky-400/10 dark:text-sky-300; }
</style>
