<template>
  <figure ref="map" class="hero-map" :class="{ compact, dashboard, animated: motionAllowed }" :data-ready="ready ? '' : undefined" :aria-label="t('home.orbit.orbitLabel')">
    <div ref="stage" class="map-stage">
      <span class="orbit-stars" aria-hidden="true"></span>
      <div v-if="!compact" class="meteors" aria-hidden="true"><i></i><i></i><i></i></div>
      <div
        class="earth"
        :data-dragging="dragging ? '' : undefined"
        :aria-hidden="ready ? undefined : true"
        :tabindex="ready ? 0 : undefined"
        :role="ready ? 'group' : undefined"
        :aria-label="ready ? t('home.orbit.globeKeyboard') : undefined"
        @pointerdown="startDrag"
        @pointermove="moveDrag"
        @pointerup="endDrag"
        @pointercancel="endDrag"
        @lostpointercapture="endDrag"
        @keydown="turnWithKeys"
      >
        <span class="orbit-seed" aria-hidden="true"></span>
        <img
          v-if="!dashboard || !limitedConnection()"
          class="earth-poster" :class="{ loaded: posterReady }" :src="poster"
          width="384" height="384" alt="" draggable="false" fetchpriority="low" decoding="async"
          @load="posterReady = true" @error="posterReady = false"
        >
        <canvas ref="canvas" class="earth-canvas" width="0" height="0" aria-hidden="true"></canvas>
        <svg v-if="!compact" class="earth-routes" viewBox="0 0 1000 1000" aria-hidden="true">
          <path class="routes" />
          <path class="beacons" />
          <path class="signals" />
        </svg>
        <span class="earth-loader" aria-hidden="true"></span>
      </div>
      <svg class="map-orbits" viewBox="0 0 1000 400" preserveAspectRatio="none" aria-hidden="true">
        <ellipse cx="500" cy="200" rx="440" ry="170" class="orbit-main"/>
        <ellipse cx="500" cy="200" rx="463" ry="178" class="dotted-orbit"/>
        <ellipse cx="500" cy="200" rx="391" ry="127" transform="rotate(8 500 200)"/>
        <ellipse cx="500" cy="200" rx="344" ry="117" transform="rotate(-10 500 200)"/>
        <ellipse cx="500" cy="200" rx="259" ry="61" class="inner-ring"/>
      </svg>
      <svg class="front-orbit" viewBox="0 0 1000 400" preserveAspectRatio="none" aria-hidden="true">
        <path d="M241 200a259 61 0 1 0 518 0" class="orbit-light"/>
        <path d="M241 200a259 61 0 1 0 518 0" class="orbit-comet" pathLength="100"/>
      </svg>
      <span class="orbit-moon orbit-moon-main" aria-hidden="true"></span>
      <span class="orbit-moon orbit-moon-inner" aria-hidden="true"></span>
      <component
        :is="!compact && showModelPlazaEntry ? RouterLink : 'span'"
        v-for="(model, index) in models"
        :key="model.id"
        class="satellite"
        :class="[model.id, { 'satellite-extra': dashboard && index >= 4 }]"
        :role="dashboard ? 'img' : undefined"
        :aria-label="model.name"
        :title="model.name"
        :data-angle="model.angle"
        :style="model.position"
        :to="!compact && showModelPlazaEntry ? '/model-plaza?embedded=1' : undefined"
      >
        <span class="satellite-mark" aria-hidden="true"><span class="satellite-halo"></span><span class="satellite-glyph"></span></span>
        <span class="satellite-name">{{ model.name }}</span>
      </component>
    </div>
    <figcaption v-if="ready" class="sr-only">{{ t('home.orbit.dragGlobe') }}</figcaption>
  </figure>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { limitedConnection } from '@/utils/network'
import poster from '@/assets/landing/orbit/globe-poster-mobile.webp'
import type { Globe } from './home-orbit-renderer'

const props = defineProps<{ showModelPlazaEntry?: boolean; compact?: boolean; dashboard?: boolean }>()

const { t } = useI18n()
const map = ref<HTMLElement | null>(null)
const stage = ref<HTMLElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const ready = ref(false)
const posterReady = ref(false)
const failed = ref(false)
const dragging = ref(false)
const paused = ref(false)
const motionAllowed = ref(false)
const modelList = [
  ['openai', 'OpenAI', 207], ['claude', 'Claude', 247], ['deepseek', 'DeepSeek', 287],
  ['gemini', 'Gemini', 327], ['kimi', 'Kimi', 7], ['glm', 'GLM', 47],
  ['seedance', 'Seedance', 87], ['grok', 'Grok', 127], ['qwen', 'Qwen', 167],
] as const
const models = modelList.map(([id, name, initialAngle], index) => {
  // Leave the four marks retained on smaller dashboards evenly separated.
  const angle = props.dashboard ? 207 + ((index * 2) % modelList.length) * 40 : initialAngle
  const radians = angle * Math.PI / 180
  const sine = Math.sin(radians)
  const depth = (sine + 1) / 2
  return {
    id, name, angle,
    position: {
      '--arrival': index * 48 + 'ms',
      '--x': (50 + 44 * Math.cos(radians)) + '%',
      '--y': (50 + 42.5 * sine) + '%',
      '--depth': .87 + depth * .22,
      '--tone': .85 + depth * .15,
      zIndex: sine < 0 ? 1 : 4 + Math.round(depth * 5),
    },
  }
})

const preference = window.matchMedia('(prefers-reduced-motion: reduce)')
const connection = (navigator as Navigator & {
  connection?: EventTarget & { saveData?: boolean; effectiveType?: string }
}).connection
let globe: Globe | undefined
let observer: IntersectionObserver | undefined
let loading = false
let disposed = false
let visible = false
let cancelStart: (() => void) | undefined
let pointer: { id: number; x: number; y: number; sensitivity: number } | undefined

function sync() {
  const saveData = connection?.saveData || ['2g', 'slow-2g'].includes(connection?.effectiveType ?? '')
  motionAllowed.value = !preference.matches && !saveData && !(props.dashboard && limitedConnection())
  const visibleNow = visible && !disposed && !document.hidden
  const animate = visibleNow && motionAllowed.value && !paused.value && !dragging.value
  const run = animate && ready.value
  const preparing = animate && !ready.value && !failed.value && navigator.onLine
  map.value?.toggleAttribute('data-preparing', preparing)
  map.value?.toggleAttribute('data-running', run)
  globe?.setRunning(run)
  if (!preparing) {
    cancelStart?.()
    cancelStart = undefined
    return
  }
  if (globe || loading || cancelStart) return

  // Let the form and the primary link paint before scheduling WebGL or texture downloads.
  const frame = requestAnimationFrame(() => {
    if (typeof window.requestIdleCallback === 'function') {
      const id = window.requestIdleCallback(load, { timeout: 700 })
      cancelStart = () => window.cancelIdleCallback(id)
    } else {
      const id = window.setTimeout(load, 80)
      cancelStart = () => window.clearTimeout(id)
    }
  })
  cancelStart = () => cancelAnimationFrame(frame)
}

async function load() {
  cancelStart = undefined
  loading = true
  try {
    const { createGlobe } = await import('./home-orbit-renderer')
    if (disposed || !visible || document.hidden || paused.value || !motionAllowed.value || !navigator.onLine || !canvas.value || !stage.value) return
    const instance = await createGlobe(canvas.value, stage.value, (available) => {
      if (disposed) return
      ready.value = available
      failed.value = !available
      sync()
    })
    if (disposed) instance.dispose()
    else globe = instance
  } catch {
    failed.value = true
  } finally {
    loading = false
    if (!disposed) sync()
  }
}

function startDrag(event: PointerEvent) {
  if (!ready.value || pointer || !event.isPrimary || event.button !== 0) return
  const target = event.currentTarget as HTMLElement
  try {
    target.setPointerCapture(event.pointerId)
  } catch {
    // The browser may already have cancelled a touch gesture.
    return
  }
  pointer = { id: event.pointerId, x: event.clientX, y: event.clientY, sensitivity: 3 / Math.max(1, target.clientWidth) }
  dragging.value = true
  sync()
}

function moveDrag(event: PointerEvent) {
  if (!pointer || event.pointerId !== pointer.id) return
  event.preventDefault()
  const yaw = (event.clientX - pointer.x) * pointer.sensitivity
  const pitch = (event.clientY - pointer.y) * pointer.sensitivity
  pointer.x = event.clientX
  pointer.y = event.clientY
  globe?.turn(yaw, pitch)
}

function endDrag(event: PointerEvent) {
  if (!pointer || event.pointerId !== pointer.id) return
  const target = event.currentTarget as HTMLElement
  const id = pointer.id
  cancelDrag()
  if (target.hasPointerCapture?.(id)) target.releasePointerCapture(id)
}

function cancelDrag() {
  if (!pointer) return
  pointer = undefined
  dragging.value = false
  sync()
}

function turnWithKeys(event: KeyboardEvent) {
  if (!ready.value) return
  if (event.key === ' ') {
    event.preventDefault()
    if (!event.repeat) {
      paused.value = !paused.value
      sync()
    }
    return
  }
  const yaw = event.key === 'ArrowRight' ? .16 : event.key === 'ArrowLeft' ? -.16 : 0
  const pitch = event.key === 'ArrowDown' ? .16 : event.key === 'ArrowUp' ? -.16 : 0
  if (!yaw && !pitch) return
  event.preventDefault()
  globe?.turn(yaw, pitch)
}

function onVisibilityChange() {
  if (document.hidden) cancelDrag()
  sync()
}

onMounted(() => {
  visible = true
  preference.addEventListener?.('change', sync)
  connection?.addEventListener?.('change', sync)
  window.addEventListener('online', sync)
  window.addEventListener('offline', sync)
  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('blur', cancelDrag)
  if (map.value && 'IntersectionObserver' in window) {
    visible = false
    observer = new IntersectionObserver(([entry]) => {
      visible = entry.intersectionRatio >= .13
      sync()
    }, { threshold: .13 })
    observer.observe(map.value)
  }
  sync()
})
onBeforeUnmount(() => {
  disposed = true
  observer?.disconnect()
  cancelStart?.()
  window.removeEventListener('blur', cancelDrag)
  globe?.dispose()
  preference.removeEventListener?.('change', sync)
  connection?.removeEventListener?.('change', sync)
  window.removeEventListener('online', sync)
  window.removeEventListener('offline', sync)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<style scoped src="./home-orbit.css"></style>
