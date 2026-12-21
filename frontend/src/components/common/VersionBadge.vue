<template>
  <ImageDeploymentPanel v-if="isAdmin" :version="currentVersion" />
  <span v-else-if="version" class="text-xs text-gray-500 dark:text-dark-400">v{{ version }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores'
import ImageDeploymentPanel from './ImageDeploymentPanel.vue'
const props = defineProps<{ version?: string }>()
const authStore = useAuthStore()
const isAdmin = computed(() => authStore.isAdmin)
const currentVersion = computed(() => props.version || '')
</script>
