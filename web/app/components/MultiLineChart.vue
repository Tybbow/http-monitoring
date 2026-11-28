<script setup lang="ts">
// Plusieurs séries (une par URL) sur le même axe : comparer les tendances.
import VChart from 'vue-echarts'
import '~/utils/echarts-setup'

export interface Line { name: string; points: Array<[string, number | null]> }
const props = withDefaults(defineProps<{ lines: Line[]; height?: number; format?: (v: number) => string }>(), {
  height: 260, format: (v: number) => fmtMs(v),
})
const c = useChartColors()
const hl = ref<number | null>(null) // courbe survolée dans la légende
const picked = ref<number[]>([]) // courbes choisies par clic (vide = toutes)
function pick(i: number) {
  picked.value = picked.value.includes(i) ? picked.value.filter(x => x !== i) : [...picked.value, i]
}
// Teintes neutres distinctes des états ; la rampe des phases est réservée aux phases.
const PALETTE = ['#7fa6ff', '#3cc4c8', '#d987d4', '#c2d26a', '#f19a62', '#9cbfd8', '#b9a2f5', '#e3c97a'] // lisibles sur fond noir

const option = computed(() => {
  const col = c.value
  if (!col['--ink']) return null
  const base = baseOption(col)
  return {
    ...base,
    tooltip: {
      ...base.tooltip,
      valueFormatter: (v: number | null) => (v == null ? '—' : props.format(v)),
    },
    yAxis: { ...base.yAxis, axisLabel: { color: col['--ink-2'], formatter: props.format } },
    series: props.lines.flatMap((l, i) => picked.value.length && !picked.value.includes(i) ? [] : [{
      name: l.name, type: 'line', symbol: 'none', connectNulls: false, emphasis: { disabled: true },
      itemStyle: { color: PALETTE[i % PALETTE.length] },
      lineStyle: { color: PALETTE[i % PALETTE.length], width: hl.value === i ? 3.75 : 1.75, opacity: hl.value != null && hl.value !== i ? 0.15 : 1 },
      data: l.points,
    }]),
  }
})
</script>

<template>
  <div>
    <ul v-if="lines.length > 1" class="legend">
      <li v-for="(l, i) in lines" :key="l.name" tabindex="0" role="button" :aria-pressed="picked.includes(i)"
          :class="{ off: picked.length && !picked.includes(i) }" @click="pick(i)" @keydown.enter.space.prevent="pick(i)"
          @mouseenter="hl = i" @mouseleave="hl = null" @focus="hl = i" @blur="hl = null">
        <span class="sw" :style="{ background: PALETTE[i % PALETTE.length] }" aria-hidden="true" />{{ l.name }}
      </li>
    </ul>
    <div :style="{ height: `${height}px` }">
      <ClientOnly>
        <VChart v-if="option" :option="option" autoresize />
      </ClientOnly>
    </div>
  </div>
</template>

<style scoped>
.legend { display: flex; flex-wrap: wrap; gap: 6px 20px; list-style: none; margin: 0 0 8px; padding: 0; font-size: var(--step--1); color: var(--ink-2); }
.legend li { display: flex; align-items: center; gap: 6px; cursor: pointer; }
.legend li.off { opacity: 0.45; }
.legend li:hover, .legend li:focus-visible { color: var(--ink); }
.sw { width: 14px; height: 3px; border-radius: 2px; }
</style>
