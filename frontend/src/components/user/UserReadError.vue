<template>
  <div role="alert" class="flex flex-wrap items-center justify-center gap-3 rounded-xl bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
    <span>{{ message }}</span>
    <button type="button" class="btn btn-secondary btn-sm" @click="$emit('retry')">{{ t('recovery.retry') }}</button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ message: string }>()
defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>
