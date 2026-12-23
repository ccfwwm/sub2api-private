<template>
  <ImageDeploymentPanel v-if="isAdmin" :version="version" />
  <span v-else-if="version" class="text-xs text-gray-500 dark:text-dark-400">
    v{{ version.replace(/^v/, '') }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores'
import ImageDeploymentPanel from './ImageDeploymentPanel.vue'

defineOptions({ name: 'VersionBadge' })

const props = defineProps<{
  version?: string
}>()

const authStore = useAuthStore()
const isAdmin = computed(() => authStore.isAdmin)
const version = computed(() => props.version || '')
</script>
