<script setup>
import Icon from './Icon.vue'

// Stat tile: label (sentence case) + value + optional hint. The icon rides a
// vibrant gradient chip — a small saturated mark that gives each tile its colour.
const tones = {
  brand: 'bg-gradient-to-br from-brand-500 to-indigo-600 text-white shadow-sm shadow-brand-500/30',
  emerald: 'bg-gradient-to-br from-emerald-500 to-green-600 text-white shadow-sm shadow-emerald-500/30',
  blue: 'bg-gradient-to-br from-sky-500 to-blue-600 text-white shadow-sm shadow-blue-500/30',
  amber: 'bg-gradient-to-br from-amber-400 to-orange-500 text-white shadow-sm shadow-amber-500/30',
  red: 'bg-gradient-to-br from-rose-500 to-red-600 text-white shadow-sm shadow-rose-500/30',
  slate: 'bg-gradient-to-br from-slate-400 to-slate-600 text-white shadow-sm shadow-slate-500/20',
}

defineProps({
  label: String,
  value: [String, Number],
  icon: String,
  hint: String,
  tone: { type: String, default: 'brand' },
  compact: Boolean,
  // When set, the whole tile becomes a link to this route.
  to: { type: [String, Object], default: null },
})
</script>

<template>
  <component
    :is="to ? 'RouterLink' : 'div'"
    :to="to || undefined"
    class="card block p-4 transition-all duration-200 hover:-translate-y-0.5 hover:shadow-md sm:p-5"
    :class="to ? 'hover:border-brand-300 dark:hover:border-brand-600' : ''"
  >
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <div class="truncate text-sm text-slate-500 dark:text-slate-400">{{ label }}</div>
        <!-- Proportional figures: tabular-nums makes large values look loose. -->
        <div class="mt-1.5 truncate font-semibold tracking-tight" :class="compact ? 'text-xl' : 'text-2xl'">
          {{ value }}
        </div>
        <div v-if="hint" class="mt-1 truncate text-xs text-slate-400">{{ hint }}</div>
      </div>
      <span :class="tones[tone]" class="grid h-10 w-10 shrink-0 place-items-center rounded-xl">
        <Icon :name="icon" :size="20" />
      </span>
    </div>
  </component>
</template>
