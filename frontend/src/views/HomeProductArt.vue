<template>
  <div ref="scene" class="product-scene" :class="state" aria-hidden="true">
    <slot />
    <img
      :src="state === 'idle' ? undefined : src"
      alt="" width="1200" height="800" loading="lazy" fetchpriority="low" decoding="async"
      @load="state = 'loaded'"
      @error="state = 'failed'"
    />
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

defineProps<{ src: string }>()

const scene = ref<HTMLElement>()
const state = ref<'idle' | 'pending' | 'loaded' | 'failed'>('idle')
let observer: IntersectionObserver | undefined

// Native lazy loading alone can fetch several sections ahead of the globe on slow phones.
onMounted(() => {
  if (!scene.value || typeof IntersectionObserver === 'undefined') {
    state.value = 'pending'
    return
  }
  observer = new IntersectionObserver(([entry]) => {
    if (!entry.isIntersecting) return
    state.value = 'pending'
    observer?.disconnect()
  }, { rootMargin: '48px 0px' })
  observer.observe(scene.value)
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<style scoped>
.product-scene {
  display: grid;
  place-items: center;
  isolation: isolate;
  position: relative;
  overflow: hidden;
  aspect-ratio: 3 / 2;
  border-radius: clamp(16px, 1.6vw, 24px);
  background: radial-gradient(ellipse at 55% 36%, #174e7b, #081830 75%);
  color: #9fdcff;
  box-shadow: 0 14px 36px -16px #03173554;
}
.product-scene :slotted(svg) { width: 15%; height: auto; }
.pending :slotted(svg) { animation: art-pulse 1s ease-in-out 4 alternate; }
@keyframes art-pulse { to { opacity: .4; transform: scale(.92); } }
img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0;
  transition: opacity .24s ease;
}
.loaded img { opacity: 1; }
</style>
