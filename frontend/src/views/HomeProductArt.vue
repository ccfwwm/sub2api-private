<template>
  <div ref="scene" class="product-scene" :class="state" aria-hidden="true">
    <slot />
    <!-- WebKit can emit an error on an empty image before it intersects. -->
    <img
      v-if="state === 'pending' || state === 'loaded'"
      :src="src"
      alt="" width="1200" height="800" loading="lazy" fetchpriority="low" decoding="async"
      @load="state = 'loaded'"
      @error="state = 'failed'"
    />
    <!-- Coordinates follow the 3:2 artwork. Only the visible scene moves. -->
    <svg v-if="state === 'loaded'" class="details" viewBox="0 0 410 273" fill="none"
      stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
      <g v-if="product === 'coding'" class="code">
        <g class="typing" stroke-width="2">
          <path d="M103 35l42 4m-35 5 22 2m4 0 20 2m-51 6 27 2" />
          <path d="M319 109l37-4m-35 12 20-2m5-1 13-1m-43 13 30-3" />
        </g>
        <path class="trace" pathLength="100" d="M181 71l-87 46v18l86 50v-22l-61-36 62-36Z" />
        <path class="trace" pathLength="100" d="M233 49l-51 147 20 4 51-152Z" />
        <path class="trace" pathLength="100" d="M254 78l71 43v19l-70 41v-20l51-31-52-32Z" />
      </g>
      <g v-else-if="product === 'creative-studio'" class="film">
        <g class="timeline">
          <path d="M24 194v38" stroke-width="1.6" />
          <path d="M20 193h8l-4 5Z" fill="currentColor" />
          <circle cx="24" cy="212" r="2" fill="white" />
        </g>
        <g v-for="i in 3" :key="i" class="frame" :style="{ animationDelay: ((i-1)*1.6)+'s' }">
          <rect x="27" :y="31+i*36" width="51" height="29" rx="2" />
          <rect x="349" :y="59+i*27" width="44" height="23" rx="2" />
        </g>
        <path class="trace" pathLength="100" d="M82 188V53l259 10v125Z" />
      </g>
      <g v-else-if="product === 'studio'" class="slides">
        <path class="trace" pathLength="100" d="M109 210V47q0-14 15-12l256 25q14 1 14 14v121q0 13-13 14l-256 11q-16 1-16-10Z" />
        <g stroke-width="5">
          <path v-for="i in 5" :key="i" class="bar" :style="{ animationDelay: (i*.24)+'s' }"
            :d="'M'+(280+i*18)+' 172v-'+(i*14)" />
        </g>
        <path class="trend" pathLength="100" d="M294 140l18-13 18-15 18-19 19-13m-11-2 12 1-2 12" />
      </g>
      <g v-else class="research">
        <path class="scan" d="M93 70 68 176" stroke-width="1.6" />
        <circle class="focus" cx="191" cy="142" r="22" />
        <circle class="focus" cx="191" cy="142" r="22" style="animation-delay: -1.75s" />
        <path class="trace" pathLength="100" d="M228 160l23 6 18-28 19-5 4-26 21 8 3 26 18 9 19-16m-19 16 2 21 27 9" />
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

defineProps<{ src: string; product: 'coding' | 'creative-studio' | 'studio' | 'science' }>()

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
.pending :slotted(svg) { animation: art-pulse 1s ease-in-out 4 alternate; animation-play-state: var(--play, paused); }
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
.details { display: none; }
@media (prefers-reduced-motion: no-preference) {
  .details {
    display: block;
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    color: #b8ffff;
    mix-blend-mode: screen;
  }
  .typing { color: #73dfff; stroke-dasharray: 44; animation: type 4s steps(22) infinite; }
  .trace { stroke-width: 2; stroke-dasharray: 14 86; animation: trace 4.8s linear infinite; }
  .timeline { animation: scrub 4.8s linear infinite; }
  .frame { opacity: 0; animation: frame 4.8s ease-in-out infinite; }
  .slides { color: #ffe096; }
  .bar { transform-origin: 0 172px; animation: chart 5s ease-in-out infinite; }
  .trend { stroke-width: 1.8; stroke-dasharray: 100; animation: trend 5s ease-out infinite; }
  .scan { animation: scan 4.2s ease-in-out infinite alternate; }
  .focus { transform-origin: 191px 142px; animation: focus 3.5s ease-out infinite; }
  .research .trace { color: #ffe181; stroke-width: 2.6; }
  .details * { animation-play-state: var(--play, paused); }
}
@keyframes type { 0%, 100% { stroke-dashoffset: 44; } 42%, 78% { stroke-dashoffset: 0; } }
@keyframes trace { from { stroke-dashoffset: 100; } to { stroke-dashoffset: 0; } }
@keyframes scrub { 0%, 100% { opacity: 0; } 5%, 95% { opacity: 1; } to { transform: translateX(360px); } }
@keyframes frame { 4%, 27% { opacity: 1; } 33%, 100% { opacity: 0; } }
@keyframes chart { 0%, 76%, 100% { transform: scaleY(0); opacity: 0; } 32%, 48% { transform: scaleY(1); opacity: .92; } }
@keyframes trend { 0%, 18% { stroke-dashoffset: 100; } 59%, 81% { stroke-dashoffset: 0; opacity: 1; } 100% { stroke-dashoffset: 0; opacity: 0; } }
@keyframes scan {
  0%, 100% { opacity: 0; }
  15%, 85% { opacity: .94; }
  to { transform: translate(177px, 21px); }
}
@keyframes focus { from { transform: scale(.38); opacity: 1; } to { transform: scale(1.85); opacity: 0; } }
</style>
