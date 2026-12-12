<script setup lang="ts">
// Dernière requête découpée en phases. `scale` = durée représentée par toute la largeur,
// pour comparer plusieurs URL entre elles sur la même échelle.
import type { Check } from '~/utils/types'
const props = withDefaults(defineProps<{ check: Check | null; scale?: number; height?: number }>(), { height: 10 })

const parts = computed(() => {
  const c = props.check
  if (!c) return []
  const total = props.scale || c.total_ms || 1
  return phasesWith((c.proxy_ms ?? 0) > 0).map(p => ({ ...p, ms: p.check(c), pct: (p.check(c) / total) * 100 }))
})
const label = computed(() => parts.value.map(p => `${p.label} ${fmtMs(p.ms)}`).join(', '))
</script>

<template>
  <div v-if="check && check.status_code > 0" class="bar" role="img" :aria-label="label" :style="{ height: `${height}px` }">
    <span v-for="p in parts" :key="p.key" :style="{ width: `${p.pct}%`, background: p.color }" :title="`${p.label} : ${fmtMs(p.ms)}`" />
  </div>
  <div v-else class="bar none" :style="{ height: `${height}px` }" aria-hidden="true" />
</template>

<style scoped>
.bar { display: flex; width: 100%; border-radius: 2px; overflow: hidden; background: var(--line-soft); }
.bar span { display: block; min-width: 0; }
.bar span + span { box-shadow: inset 1px 0 0 var(--paper); }
.none { background: repeating-linear-gradient(90deg, var(--line-soft) 0 4px, transparent 4px 8px); }
</style>
