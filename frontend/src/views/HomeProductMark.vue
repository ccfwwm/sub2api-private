<template>
  <svg class="product-mark" viewBox="0 0 48 48" fill="none" stroke="currentColor"
    stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <g v-if="product === 'coding'">
      <rect x="4" y="8" width="40" height="32" rx="7" fill="currentColor" fill-opacity=".08" />
      <path d="M5 16h38M11 12h.2m4 0h.2m4 0h.2" opacity=".65" />
      <path class="prompt" d="m13 22 7 6-7 6" />
      <path class="cursor" d="M25 33h9" stroke-width="3" />
    </g>
    <g v-else-if="product === 'creative-studio'">
      <path d="M5 25v6m6-12v18m6-24v28m6-21v16m6-11v6m6-10v15m6-11v6"
        stroke-width="3" opacity=".14" />
      <path v-for="(h,i) in [7,18,29,16,8,15,6]" :key="i" class="wave"
        :d="'M'+(5+i*6)+' '+(28-h/2)+'v'+h" :style="{ animationDelay: (-i*.57)+'s' }" stroke-width="3" />
      <path class="spark" d="M34 3q1 8 8 9-7 1-8 9-1-8-8-9 7-1 8-9Z" />
    </g>
    <g v-else-if="product === 'studio'">
      <path d="M7 7h34v23a4 4 0 0 1-4 4H11a4 4 0 0 1-4-4Z" fill="currentColor" fill-opacity=".08"/>
      <path d="M4 7h40M24 34v7m-8 2 8-5 8 5" />
      <path v-for="i in 3" :key="i" class="column" :style="{ animationDelay: (i*.21)+'s' }"
        :d="'M'+(8+i*8)+' 27v-'+(i*4+1)" stroke-width="4" />
    </g>
    <g v-else>
      <circle cx="24" cy="24" r="4.5" fill="currentColor" stroke="none" />
      <g class="atom">
        <ellipse v-for="i in 3" :key="i" cx="24" cy="24" rx="21" ry="9" :transform="'rotate('+i*60+' 24 24)'" stroke-width="1.8" />
        <circle cx="45" cy="24" r="2" fill="currentColor" />
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
defineProps<{ product: 'coding' | 'creative-studio' | 'studio' | 'science' }>()
</script>

<style scoped>
.product-mark {
  flex: none;
  width: clamp(32px, 3.4vw, 42px);
  aspect-ratio: 1;
  color: var(--accent);
  transition: transform .28s ease;
}
a:is(:hover,:focus-visible) .product-mark { transform: translateY(-2px) scale(1.09); }
@media (max-width: 740px) { .product-mark { width: 29px; } }
@media (max-width: 370px) { .product-mark { width: 24px; } }
@media (prefers-reduced-motion: no-preference) {
  .prompt { animation: prompt 3s ease-in-out infinite; }
  .cursor { animation: blink 1.4s steps(2,end) infinite; }
  .wave, .column, .spark { transform-box: fill-box; transform-origin: center; }
  .wave { animation: wave 1.25s ease-in-out infinite alternate; }
  .spark { animation: sparkle 3.8s ease-in-out infinite; }
  .column { transform-origin: center bottom; animation: grow 3.5s ease-in-out infinite; }
  .atom { transform-origin: center; animation: revolve 14s linear infinite; }
  .product-mark * { animation-play-state: var(--play, paused); }
}
@keyframes prompt { 0%, 38%, 100% { transform: translateX(0); } 18% { transform: translateX(3px); } }
@keyframes blink { 50% { opacity: .16; } }
@keyframes wave { 0% { transform: scaleY(.32); } 45% { transform: scaleY(1); } 75% { transform: scaleY(.53); } }
@keyframes sparkle { 50% { transform: scale(.75) rotate(45deg); } }
@keyframes grow { 0%, 75%, 100% { transform: scaleY(1); } 35% { transform: scaleY(.27); } }
@keyframes revolve { to { transform: rotate(1turn); } }
</style>
