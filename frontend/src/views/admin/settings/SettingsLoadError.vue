<template>
  <div role="alert" class="flex flex-wrap items-center gap-3 py-2 text-sm text-red-600 dark:text-red-400">
    {{ t('admin.settings.failedToLoad') }}
    <button type="button" class="btn btn-secondary btn-sm" @click="$emit('retry')">
      {{ t('common.refresh') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>
