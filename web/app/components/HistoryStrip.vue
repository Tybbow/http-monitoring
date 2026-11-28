<script setup lang="ts">
// Historique façon page de statut : une barre par tranche de temps, colorée par état.
import type { Bucket } from '~/utils/types'
const props = withDefaults(defineProps<{ buckets: Bucket[]; height?: number; fit?: boolean }>(), { height: 22 })
const mounted = useMounted() // infobulles en heure locale : calculées dans le navigateur

const segments = computed(() => props.buckets.map(b => {
  const st = bucketStatus(b)
  const fails = b.checks - b.successes
  let detail = 'aucun check'
  if (b.checks) {
    detail = `${plural(b.checks, 'check', 'checks')}`
    if (fails) detail += `, ${plural(fails, 'échec', 'échecs')}`
    if (b.violations) detail += `, ${b.violations} au-delà du seuil`
  }
  return { st, title: mounted.value ? `${fmtDateTime(b.t)} : ${detail}` : undefined }
}))
const summary = computed(() => {
  const c = { down: 0, degraded: 0 }
  for (const s of segments.value) if (s.st === 'down' || s.st === 'degraded') c[s.st]++
  return `Historique : ${c.down} périodes avec échecs, ${c.degraded} périodes lentes sur ${segments.value.length}`
})
</script>

<template>
  <div class="strip" :class="{ fit }" role="img" :aria-label="summary" :style="{ height: `${height}px` }">
    <span v-for="(s, i) in segments" :key="i" class="seg" :class="s.st" :title="s.title" />
  </div>
</template>

<style scoped>
.strip { display: flex; gap: 2px; align-items: stretch; min-width: 120px; }
.strip.fit { gap: 1px; min-width: 0; }
.strip.fit .seg { min-width: 0; border-radius: 1px; }
.seg { flex: 1 1 0; min-width: 2px; border-radius: 1px; background: var(--up-dim); } /* tout va bien : présent, sans briller */
.seg.degraded { background: var(--degraded); }
.seg.down { background: var(--down); box-shadow: 0 0 6px rgb(255 93 93 / 0.45); }
.seg.nodata { background: var(--nodata-soft); }
</style>
