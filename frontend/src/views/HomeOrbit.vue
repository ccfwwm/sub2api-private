<template>
  <figure ref="map" class="hero-map" :data-ready="ready ? '' : undefined" :aria-label="t('home.orbit.orbitLabel')">
    <div ref="stage" class="map-stage">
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
        <picture>
          <source media="(max-width: 660px)" :srcset="mobilePoster">
          <img class="earth-poster" :src="poster" width="770" height="770" alt="" draggable="false" fetchpriority="high" decoding="async">
        </picture>
        <canvas ref="canvas" class="earth-canvas" width="0" height="0" aria-hidden="true"></canvas>
      </div>
      <svg class="map-orbits" viewBox="0 0 1000 400" preserveAspectRatio="none" aria-hidden="true">
        <ellipse cx="500" cy="192" rx="440" ry="140" class="orbit-main"/>
        <ellipse cx="500" cy="192" rx="471" ry="153" class="dotted-orbit"/>
        <ellipse cx="500" cy="191" rx="393" ry="108" transform="rotate(8 500 191)"/>
        <ellipse cx="500" cy="200" rx="351" ry="99" transform="rotate(-8 500 200)"/>
        <ellipse cx="500" cy="203" rx="238" ry="65"/>
      </svg>
      <svg class="front-orbit" viewBox="0 0 1000 400" preserveAspectRatio="none" aria-hidden="true">
        <path d="M262 203a238 65 0 1 0 476 0" class="orbit-light"/>
        <path d="M60 192a440 140 0 1 0 880 0" class="dotted-orbit"/>
      </svg>
      <span class="orbit-moon orbit-moon-main" aria-hidden="true"></span>
      <span class="orbit-moon orbit-moon-inner" aria-hidden="true"></span>
      <component
        :is="model.id === 'seedance' || showModelPlazaEntry ? RouterLink : 'span'"
        v-for="model in models"
        :key="model.id"
        class="satellite"
        :class="model.id"
        :data-angle="model.angle"
        :style="model.position"
        :to="model.id === 'seedance' ? '/media-capabilities' : showModelPlazaEntry ? '/model-plaza?embedded=1' : undefined"
      >
        <span class="satellite-mark" aria-hidden="true"><span class="satellite-halo"></span><span class="satellite-glyph"></span></span>
        <span class="satellite-name">{{ model.name }}</span>
        <span class="satellite-details">{{ t('home.orbit.models.' + model.id) }}</span>
      </component>
    </div>
    <figcaption class="orbit-controls sr-only" :aria-hidden="ready ? undefined : true">
      <span>{{ t('home.orbit.dragGlobe') }}</span>
      <button v-if="ready && autoMotion" type="button" @click="toggleMotion">
        {{ t(paused ? 'home.orbit.resumeMotion' : 'home.orbit.pauseMotion') }}
      </button>
    </figcaption>
    <p class="sr-only" :aria-hidden="ready ? undefined : true">{{ t('home.orbit.globeKeyboard') }}</p>
  </figure>
</template>
<script setup lang="ts">
import { limitedConnection } from '@/utils/network'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import poster from '@/assets/landing/orbit/globe-poster.webp'
import mobilePoster from '@/assets/landing/orbit/globe-poster-mobile.webp'
import type { Globe } from './home-orbit-renderer'

defineProps<{ showModelPlazaEntry: boolean }>()

const { t } = useI18n()
const map = ref<HTMLElement | null>(null)
const stage = ref<HTMLElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const ready = ref(false)
const dragging = ref(false)
const paused = ref(false)
const autoMotion = ref(false)
const modelList = [
  ['openai', 'OpenAI', 205], ['claude', 'Claude', 239], ['deepseek', 'DeepSeek', 276],
  ['gemini', 'Gemini', 314], ['kimi', 'Kimi', 354], ['glm', 'GLM', 34],
  ['seedance', 'Seedance', 72], ['grok', 'Grok', 116], ['qwen', 'Qwen', 161],
] as const
const models = modelList.map(([id, name, angle]) => {
  const radians = angle * Math.PI / 180
  const sine = Math.sin(radians)
  const depth = (sine + 1) / 2
  return {
    id, name, angle,
    position: {
      '--x': (50 + 44 * Math.cos(radians)) + '%',
      '--y': (48 + 35 * sine) + '%',
      '--depth': .86 + depth * .23,
      '--tone': .70 + depth * .30,
      zIndex: sine < 0 ? 1 : 4 + Math.round(depth * 5),
    },
  }
})

const preference = window.matchMedia('(prefers-reduced-motion: reduce)')
const connection = (navigator as Navigator & { connection?: EventTarget & { saveData?: boolean } }).connection
let globe: Globe | undefined
let observer: IntersectionObserver | undefined
let loading = false
let failed = false
let disposed = false
let visible = false
let cancelStart: (() => void) | undefined
let pointer: { id: number; x: number; y: number; sensitivity: number } | undefined

function sync() {
  const available = visible && !disposed && !document.hidden && !limitedConnection()
  autoMotion.value = !preference.matches && !limitedConnection()
  const run = available && ready.value && autoMotion.value && !paused.value && !dragging.value
  map.value?.toggleAttribute('data-running', run)
  globe?.setRunning(run)
  if (!available || globe || loading || failed || cancelStart) return

  const load = async () => {
    cancelStart = undefined
    if (disposed || !visible || document.hidden || limitedConnection() || !canvas.value || !stage.value) return
    const target = canvas.value
    const container = stage.value
    loading = true
    try {
      const { createGlobe } = await import('./home-orbit-renderer')
      if (disposed) return
      const instance = await createGlobe(target, container, (canRender) => {
        if (disposed) return
        ready.value = canRender
        sync()
      })
      if (disposed) instance.dispose()
      else globe = instance
    } catch {
      failed = true
    } finally {
      loading = false
      if (!disposed) sync()
    }
  }

  if (typeof window.requestIdleCallback === 'function') {
    const id = window.requestIdleCallback(load, { timeout: 700 })
    cancelStart = () => window.cancelIdleCallback(id)
  } else {
    const id = window.setTimeout(load, 100)
    cancelStart = () => window.clearTimeout(id)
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
  pointer = { id: event.pointerId, x: event.clientX, y: event.clientY, sensitivity: 3 / target.clientWidth }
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
  const yaw = event.key === 'ArrowRight' ? .16 : event.key === 'ArrowLeft' ? -.16 : 0
  const pitch = event.key === 'ArrowDown' ? .16 : event.key === 'ArrowUp' ? -.16 : 0
  if (!yaw && !pitch) return
  event.preventDefault()
  globe?.turn(yaw, pitch)
}

function toggleMotion() {
  paused.value = !paused.value
  sync()
}

function onVisibilityChange() {
  if (document.hidden) cancelDrag()
  sync()
}

onMounted(() => {
  visible = true
  preference.addEventListener?.('change', sync)
  connection?.addEventListener('change', sync)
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
  connection?.removeEventListener('change', sync)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<style scoped src="./home-orbit.css"></style>
