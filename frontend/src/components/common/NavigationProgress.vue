<script setup lang="ts">
/**
 * 导航进度条组件
 * 在页面顶部显示加载进度，提供导航反馈
 */
import { ref, watch } from 'vue'
import LoadingSpinner from './LoadingSpinner.vue'
import { useNavigationLoadingState } from '@/composables/useNavigationLoading'

const { isLoading: isVisible } = useNavigationLoadingState()

const showStatus = ref(false)
const delayed = ref(false)
watch(isVisible, (visible, _previous, onCleanup) => {
  showStatus.value = false
  delayed.value = false
  if (!visible) return
  // The progress bar already covers brief route changes. Keep the old page
  // usable and add a compact status only when the route takes longer.
  const status = window.setTimeout(() => { showStatus.value = true }, 300)
  const timeout = window.setTimeout(() => { delayed.value = true }, 8000)
  onCleanup(() => {
    window.clearTimeout(status)
    window.clearTimeout(timeout)
  })
}, { immediate: true })
</script>

<template>
  <Transition name="progress-fade">
    <div
      v-show="isVisible"
      class="navigation-progress"
      role="progressbar"
      aria-label="Loading"
      aria-valuemin="0"
      aria-valuemax="100"
    >
      <div class="navigation-progress-bar" />
    </div>
  </Transition>
  <div v-if="showStatus" role="status" class="route-status">
    <LoadingSpinner color="white" aria-hidden="true" />
    <span>{{ delayed ? $t('recovery.slow') : $t('common.loading') }}</span>
  </div>
</template>

<style scoped>
.route-status {
  display: flex;
  align-items: center;
  gap: 10px;
  position: fixed;
  top: calc(env(safe-area-inset-top, 0px) + 12px);
  inset-inline: 0;
  z-index: 9999;
  width: fit-content;
  max-width: 92vw;
  margin: auto;
  padding: 8px 16px 8px 10px;
  color: #e3f2ff;
  font-size: 14px;
  background: #0a1b32f5;
  border: 1px solid #8cc7ff59;
  border-radius: 22px;
  box-shadow: 0 4px 20px #07132726;
  pointer-events: none;
}
.route-status .spinner { width: 24px; height: 24px; flex: none; }
.navigation-progress {
  pointer-events: none;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  z-index: 9999;
  overflow: hidden;
  background: transparent;
}

.navigation-progress-bar {
  height: 100%;
  width: 100%;
  background: linear-gradient(
    90deg,
    transparent 0%,
    theme('colors.primary.400') 20%,
    theme('colors.primary.500') 50%,
    theme('colors.primary.400') 80%,
    transparent 100%
  );
  animation: progress-slide 1.5s ease-in-out infinite;
}

/* 暗色模式下的进度条颜色 */
:root.dark .navigation-progress-bar {
  background: linear-gradient(
    90deg,
    transparent 0%,
    theme('colors.primary.500') 20%,
    theme('colors.primary.400') 50%,
    theme('colors.primary.500') 80%,
    transparent 100%
  );
}

/* 进度条滑动动画 */
@keyframes progress-slide {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(100%);
  }
}

/* 淡入淡出过渡 */
.progress-fade-enter-active {
  transition: opacity 0.15s ease-out;
}

.progress-fade-leave-active {
  transition: opacity 0.3s ease-out;
}

.progress-fade-enter-from,
.progress-fade-leave-to {
  opacity: 0;
}

/* 减少动画模式 */
@media (prefers-reduced-motion: reduce) {
  .navigation-progress-bar {
    animation: none;
  }
}
</style>
