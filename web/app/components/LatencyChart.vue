<script setup lang="ts">
// Latence par intervalle : moyenne empilée par phase, et/ou lignes du temps total
// (minimum, maximum, p95, moyenne tronquée), plus le seuil total.
import VChart from 'vue-echarts'
import '~/utils/echarts-setup'
import type { Bucket } from '~/utils/types'

const props = defineProps<{
  buckets: Bucket[]
  threshold?: number | null
  height?: number
  avg?: boolean; min?: boolean; max?: boolean; p95?: boolean; trim?: boolean
  highlight?: string | null // nom de la série à mettre en surbrillance
  only?: string[] // si non vide : n'afficher que ces séries
}>()
const c = useChartColors()

const option = computed(() => {
  const col = c.value
  if (!col['--ink']) return null
  const base = baseOption(col)
  const hl = props.highlight
  const dim = (name: string) => !!hl && hl !== name

  const series: any[] = []
  if (props.avg) {
    PHASES.forEach((p, i) => series.push({
      name: p.label, type: 'line', stack: 'phases', symbol: 'circle', symbolSize: 0, connectNulls: false,
      lineStyle: { width: 0 }, itemStyle: { color: col[`--phase-${p.key}`] },
      areaStyle: { color: col[`--phase-${p.key}`], opacity: dim(p.label) ? 0.15 : 1 },
      emphasis: { disabled: true },
      data: withDots(props.buckets.map(b => [b.t, b.checks ? p.bucket(b) : null] as [string, number | null])),
      z: 2 + i,
    }))
  }
  const line = (name: string, color: string, width: number, type: any, value: (b: Bucket) => number | null, z: number) =>
    series.push({
      name, type: 'line', symbol: 'circle', symbolSize: 0, connectNulls: false, emphasis: { disabled: true },
      itemStyle: { color },
      lineStyle: { color, width: hl === name ? width + 2 : width, type, opacity: dim(name) ? 0.2 : 1 },
      data: withDots(props.buckets.map(b => [b.t, value(b)] as [string, number | null])), z,
    })
  if (props.min) line('Minimum', col['--ink-2'], 1.5, 'solid', b => b.min_total_ms, 8)
  if (props.max) line('Maximum', col['--ink'], 1.5, 'solid', b => b.max_total_ms, 8)
  if (props.trim) line('Moyenne tronquée', col['--ink-2'], 3, [2, 3], b => b.trim_mean_total_ms, 9)
  if (props.p95) line('p95', col['--ink'], 1.5, [4, 3], b => b.p95_total_ms, 10)

  if (props.only?.length) {
    const kept = series.filter(s => props.only!.includes(s.name))
    if (kept.length) series.splice(0, series.length, ...kept)
  }

  // Le seuil est attaché à la première série existante.
  if (props.threshold && series.length) {
    series[0].markLine = {
      silent: true, symbol: 'none',
      lineStyle: { color: col['--degraded'], width: 1.5, type: 'solid' },
      label: { formatter: `Seuil ${fmtMs(props.threshold)}`, color: col['--degraded'], position: 'insideEndTop' },
      data: [{ yAxis: props.threshold }],
    }
  }
  return {
    ...base,
    tooltip: {
      ...base.tooltip,
      formatter: (items: any[]) => {
        const b = props.buckets[items[0]?.dataIndex]
        if (!b) return ''
        const head = `<strong>${fmtDateTime(b.t)}</strong>`
        if (!b.checks) return `${head}<br>Aucun check`
        const rows = items.filter(i => i.value[1] != null).map(i =>
          `${i.marker} ${i.seriesName} <span style="float:right;margin-left:16px">${fmtMs(i.value[1])}</span>`)
        const fails = b.checks - b.successes
        return [head, ...rows, `<span style="color:${col['--ink-2']}">${plural(b.checks, 'check', 'checks')}${fails ? `, ${plural(fails, 'échec', 'échecs')}` : ''}</span>`].join('<br>')
      },
    },
    yAxis: { ...base.yAxis, axisLabel: { color: col['--ink-2'], formatter: (v: number) => fmtMs(v) } },
    series,
  }
})
</script>

<template>
  <div class="chart" :style="{ height: `${height ?? 280}px` }">
    <ClientOnly>
      <VChart v-if="option" :option="option" autoresize />
    </ClientOnly>
  </div>
</template>

<style scoped>
.chart { width: 100%; }
</style>
