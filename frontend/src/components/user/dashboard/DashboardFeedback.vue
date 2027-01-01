<template>
  <div
    v-if="state.failed || (state.loading && state.updatedAt)"
    role="status"
    class="flex flex-wrap items-center gap-2 text-sm text-gray-600 dark:text-gray-300"
  >
    <span v-if="state.failed" class="text-amber-700 dark:text-amber-400">
      {{ t('userLoading.unavailable', { section: label }) }}
    </span>
    <span v-else>{{ label }} · {{ t('common.loading') }}</span>
    <span v-if="state.updatedAt">{{ t('userLoading.stale', { time: state.updatedAt.toLocaleTimeString() }) }}</span>
    <button v-if="state.failed" type="button" class="btn btn-secondary btn-sm" @click="$emit('retry')">
      {{ t('userLoading.retry') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  label: string
  state: { failed: boolean; loading: boolean; updatedAt: Date | null }
}>()
defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>
