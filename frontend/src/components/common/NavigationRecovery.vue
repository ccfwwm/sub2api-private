<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { navigationProblem, clearNavigationProblem } from '@/router/recovery'

const { t } = useI18n()
const router = useRouter()

function retry() {
  const failed = navigationProblem.value
  if (failed) void router.push(failed.to).catch(() => { /* handled by router.onError */ })
}

function reload() {
  window.location.reload()
}
</script>

<template>
  <div v-if="navigationProblem" role="alert" class="fixed inset-x-3 top-4 z-[10000] mx-auto flex max-w-xl flex-wrap items-center gap-3 rounded-xl border border-amber-300 bg-white p-4 text-sm text-gray-900 shadow-lg dark:bg-dark-800 dark:text-gray-100">
    <p class="w-full">{{ t(navigationProblem.versionChanged ? 'recovery.changed' : 'recovery.network') }}</p>
    <button class="btn btn-primary" type="button" @click="retry">{{ t('recovery.retry') }}</button>
    <button class="btn btn-secondary" type="button" @click="reload">{{ t('recovery.reload') }}</button>
    <button class="ml-auto underline" type="button" @click="clearNavigationProblem">{{ t('recovery.dismiss') }}</button>
  </div>
</template>
