<template>
  <ChannelStatusV1View v-if="isV1" />
  <ChannelStatusV2View v-else />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { isChannelMonitorV1Mode } from '@/utils/featureFlags'
import { useLazyPanel } from '@/components/user/useLazyPanel'

const ChannelStatusV1View = useLazyPanel(() => import('./ChannelStatusV1View.vue'))
const ChannelStatusV2View = useLazyPanel(() => import('./ChannelStatusV2View.vue'))

const isV1 = computed(() => isChannelMonitorV1Mode())
</script>
