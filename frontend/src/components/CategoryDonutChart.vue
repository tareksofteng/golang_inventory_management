<script setup>
import { computed } from 'vue'

const props = defineProps({
  // [{ category: String, count: Number }]
  data: { type: Array, default: () => [] },
})

// A calm, distinct palette that reads on both light and dark backgrounds.
const palette = [
  '#6366f1', '#10b981', '#f59e0b', '#ef4444',
  '#0ea5e9', '#8b5cf6', '#ec4899', '#14b8a6',
]

const R = 50 // ring radius
const STROKE = 18
const C = 2 * Math.PI * R // circumference

const total = computed(() =>
  props.data.reduce((sum, d) => sum + Number(d.count || 0), 0),
)

// Each slice becomes a full-circumference circle whose dash pattern shows only
// its fraction, rotated to sit after the slices before it. Starts at 12 o'clock.
const segments = computed(() => {
  if (!total.value) return []
  let acc = 0
  return props.data.map((d, i) => {
    const value = Number(d.count || 0)
    const fraction = value / total.value
    const seg = {
      category: d.category || 'Uncategorised',
      count: value,
      percent: fraction * 100,
      color: palette[i % palette.length],
      dash: fraction * C,
      rotate: acc * 360 - 90,
    }
    acc += fraction
    return seg
  })
})
</script>

<template>
  <div v-if="!total" class="py-10 text-center text-sm text-slate-400">No products yet</div>

  <div v-else class="flex flex-col items-center gap-6 sm:flex-row sm:items-center">
    <!-- Donut -->
    <svg viewBox="0 0 120 120" class="donut h-40 w-40 shrink-0 -rotate-0">
      <circle cx="60" cy="60" :r="R" fill="none" class="stroke-slate-100 dark:stroke-slate-700/60" :stroke-width="STROKE" />
      <circle
        v-for="(s, i) in segments"
        :key="s.category"
        cx="60"
        cy="60"
        :r="R"
        fill="none"
        :stroke="s.color"
        :stroke-width="STROKE"
        :stroke-dasharray="`${s.dash} ${C - s.dash}`"
        :transform="`rotate(${s.rotate} 60 60)`"
        stroke-linecap="butt"
        class="slice"
        :style="{ animationDelay: i * 90 + 'ms' }"
      />
      <!-- Center total -->
      <text x="60" y="56" text-anchor="middle" class="fill-slate-800 text-[15px] font-bold dark:fill-slate-100">{{ total }}</text>
      <text x="60" y="72" text-anchor="middle" class="fill-slate-400 text-[8px] uppercase tracking-wide">products</text>
    </svg>

    <!-- Legend -->
    <ul class="w-full space-y-2">
      <li v-for="s in segments" :key="s.category" class="flex items-center gap-2.5 text-sm">
        <span class="h-2.5 w-2.5 shrink-0 rounded-full" :style="{ backgroundColor: s.color }" />
        <span class="min-w-0 flex-1 truncate font-medium">{{ s.category }}</span>
        <span class="shrink-0 tabular-nums text-slate-400">{{ s.count }}</span>
        <span class="w-12 shrink-0 text-right tabular-nums font-semibold">{{ s.percent.toFixed(0) }}%</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
/* Each slice sweeps in from nothing. */
@keyframes sliceIn {
  from {
    stroke-dasharray: 0 999;
  }
}
.slice {
  animation: sliceIn 0.7s ease-out both;
}
@media (prefers-reduced-motion: reduce) {
  .slice {
    animation: none;
  }
}
</style>
