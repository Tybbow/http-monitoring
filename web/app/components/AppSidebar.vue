<script setup lang="ts">
// Barre de gauche : état global toujours visible, dernière mise à jour en bas.
import type { Overview } from '~/utils/types'

const { lastUpdate } = useLiveState()
const { data: o, refresh } = useApi<Overview>('/api/overview')
watch(lastUpdate, () => { refresh() }) // relue à chaque actualisation de la page affichée
</script>

<template>
  <aside class="side" aria-label="État global">
    <section v-if="o" class="health">
      <h2 class="health-title">État global</h2>
      <ul>
        <li class="down" :class="{ lit: o.counts.down > 0 }"><span class="n num">{{ o.counts.down }}</span> en panne</li>
        <li class="degraded" :class="{ lit: o.counts.degraded > 0 }"><span class="n num">{{ o.counts.degraded }}</span> {{ o.counts.degraded > 1 ? 'lentes' : 'lente' }}</li>
        <li class="up"><span class="n num">{{ o.counts.up }}</span> en ligne</li>
        <li v-if="o.counts.nodata" class="nodata"><span class="n num">{{ o.counts.nodata }}</span> sans données</li>
        <li v-if="o.counts.paused" class="paused"><span class="n num">{{ o.counts.paused }}</span> en pause</li>
      </ul>
      <p class="uptime">Disponibilité 24 h <strong class="num">{{ fmtPct(o.uptime_24h) }}</strong></p>
      <NuxtLink v-if="o.open_incidents" to="/incidents" class="incidents">
        {{ o.open_incidents }} {{ o.open_incidents > 1 ? 'incidents en cours' : 'incident en cours' }}
      </NuxtLink>
    </section>
    <LiveStatus class="live" />
  </aside>
</template>

<style scoped>
.side {
  position: sticky; top: 57px; height: calc(100vh - 57px); overflow-y: auto;
  display: flex; flex-direction: column; gap: 24px; padding: 24px 18px 20px;
  border-right: 1px solid var(--line); background: var(--paper);
}
.health-title { font-size: var(--step--1); font-weight: 500; color: var(--ink-3); margin-bottom: 10px; }
.health ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 6px; font-size: var(--step--1); color: var(--ink-2); }
.health li { display: flex; align-items: baseline; gap: 10px; }
.health .n { min-width: 2.2ch; text-align: right; font-size: var(--step-1); color: var(--ink-3); }
/* Une valeur à zéro reste éteinte ; dès qu'il y a un problème, elle s'allume. */
.health .down.lit .n { color: var(--down); text-shadow: var(--glow-down); }
.health .degraded.lit .n { color: var(--degraded); text-shadow: var(--glow-degraded); }
.health .down.lit, .health .degraded.lit { color: var(--ink); }
.health .up .n { color: var(--up); }
.uptime {
  margin: 16px 0 0; padding-top: 12px; border-top: 1px solid var(--line-soft);
  font-size: var(--step--1); color: var(--ink-2); display: flex; justify-content: space-between; gap: 8px;
}
.uptime strong { color: var(--ink); font-weight: 500; }
.incidents { display: block; margin-top: 12px; font-size: var(--step--1); color: var(--down); text-decoration: none; }
.incidents:hover { text-decoration: underline; }
.live { margin-top: auto; }
@media (max-width: 960px) { .side { display: none; } }
</style>
