<script setup lang="ts">
// Rail de navigation : sections, état global toujours visible, période et actualisation.
import type { Overview } from '~/utils/types'

const { range, setRange } = useRange()
const { paused, lastUpdate, now } = useLiveState()
const route = useRoute()
const ago = computed(() => fmtAgo(new Date(lastUpdate.value).toISOString(), now.value))

// État global : relu à chaque actualisation de la page affichée.
const { data: o, refresh } = useApi<Overview>('/api/overview')
watch(lastUpdate, () => { refresh() })

const section = computed(() =>
  route.path.startsWith('/incidents') ? 'incidents' : route.path.startsWith('/documentation') ? 'doc' : 'domaines')
</script>

<template>
  <aside class="rail">
    <NuxtLink to="/" class="brand" aria-label="Vue d'ensemble">
      <PhaseMark />
      <span>monitoring</span>
    </NuxtLink>

    <nav class="nav" aria-label="Sections">
      <NuxtLink to="/" :class="{ on: section === 'domaines' }">Domaines</NuxtLink>
      <NuxtLink to="/incidents" :class="{ on: section === 'incidents' }">
        Incidents
        <span v-if="o?.open_incidents" class="badge">{{ o.open_incidents }}<span class="visually-hidden"> en cours</span></span>
      </NuxtLink>
      <NuxtLink to="/documentation" :class="{ on: section === 'doc' }">Documentation</NuxtLink>
    </nav>

    <section v-if="o" class="health" aria-label="État global">
      <h2 class="health-title">État global</h2>
      <ul>
        <li class="down" :class="{ lit: o.counts.down > 0 }"><span class="n num">{{ o.counts.down }}</span> en panne</li>
        <li class="degraded" :class="{ lit: o.counts.degraded > 0 }"><span class="n num">{{ o.counts.degraded }}</span> {{ o.counts.degraded > 1 ? 'lentes' : 'lente' }}</li>
        <li class="up"><span class="n num">{{ o.counts.up }}</span> en ligne</li>
        <li v-if="o.counts.nodata" class="nodata"><span class="n num">{{ o.counts.nodata }}</span> sans données</li>
        <li v-if="o.counts.paused" class="paused"><span class="n num">{{ o.counts.paused }}</span> en pause</li>
      </ul>
      <p class="uptime">Disponibilité 24 h <strong class="num">{{ fmtPct(o.uptime_24h) }}</strong></p>
    </section>

    <div class="bottom">
      <div v-if="section !== 'doc'" class="range" role="group" aria-label="Période affichée">
        <button
          v-for="r in RANGES" :key="r.value" type="button"
          :aria-pressed="range === r.value" @click="setRange(r.value)"
        >{{ r.label }}</button>
      </div>
      <button type="button" class="live" :aria-pressed="!paused" @click="paused = !paused">
        <span class="pulse" :class="{ off: paused }" aria-hidden="true" />
        <ClientOnly fallback="Mise à jour auto">
          <span v-if="paused">En pause</span>
          <span v-else>Mis à jour {{ ago }}</span>
        </ClientOnly>
      </button>
    </div>
  </aside>
</template>

<style scoped>
.rail {
  position: sticky; top: 0; height: 100vh; overflow-y: auto;
  display: flex; flex-direction: column; gap: 28px; padding: 22px 18px 20px;
  border-right: 1px solid var(--line); background: var(--paper);
}
.brand {
  display: flex; align-items: center; gap: 10px; text-decoration: none;
  font-family: var(--font-mono); font-weight: 600; font-size: var(--step-0); letter-spacing: -0.02em;
}
.nav { display: grid; gap: 2px; }
.nav a {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 8px 10px; border-radius: var(--radius); text-decoration: none; color: var(--ink-2);
  transition: background-color 150ms, color 150ms;
}
.nav a:hover { color: var(--ink); background: var(--surface); }
.nav a.on { color: var(--ink); background: var(--surface-2); box-shadow: inset 2px 0 0 var(--ink); }
.badge {
  font-family: var(--font-mono); font-size: var(--step--1); font-weight: 600; color: var(--down);
  text-shadow: var(--glow-down);
}

.health { border-top: 1px solid var(--line); padding-top: 18px; }
.health-title { font-size: var(--step--1); font-weight: 500; color: var(--ink-3); margin-bottom: 10px; }
.health ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 6px; font-size: var(--step--1); color: var(--ink-2); }
.health li { display: flex; align-items: baseline; gap: 10px; }
.health .n { min-width: 2.2ch; text-align: right; font-size: var(--step-1); color: var(--ink-3); }
/* Une valeur à zéro reste éteinte ; dès qu'il y a un problème, elle s'allume. */
.health .down.lit .n { color: var(--down); text-shadow: var(--glow-down); }
.health .degraded.lit .n { color: var(--degraded); text-shadow: var(--glow-degraded); }
.health .down.lit, .health .degraded.lit { color: var(--ink); }
.health .up .n { color: var(--up); }
.uptime { margin: 14px 0 0; font-size: var(--step--1); color: var(--ink-2); display: flex; justify-content: space-between; gap: 8px; }
.uptime strong { color: var(--ink); font-weight: 500; }

.bottom { margin-top: auto; display: grid; gap: 12px; }
.range { display: flex; border: 1px solid var(--line); border-radius: var(--radius); padding: 2px; background: var(--surface); }
.range button {
  flex: 1; border: 0; background: none; color: var(--ink-2); font: inherit; font-family: var(--font-mono);
  font-size: 0.75rem; padding: 5px 0; border-radius: 4px; cursor: pointer; white-space: nowrap;
}
.range button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.range button:hover:not([aria-pressed='true']) { color: var(--ink); }
.live {
  display: flex; align-items: center; gap: 8px; border: 0; background: none; font: inherit;
  font-size: var(--step--1); color: var(--ink-2); cursor: pointer; padding: 4px 2px; text-align: left;
}
.live:hover { color: var(--ink); }
.pulse { width: 8px; height: 8px; border-radius: 50%; background: var(--up); flex: none; animation: pulse 2.4s infinite; }
.pulse.off { background: var(--nodata); animation: none; }
@keyframes pulse { 0% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--up) 55%, transparent); } 70% { box-shadow: 0 0 0 6px transparent; } 100% { box-shadow: 0 0 0 0 transparent; } }

/* Petit écran : le rail devient une barre en haut, l'état global se résume au badge des incidents. */
@media (max-width: 960px) {
  .rail {
    position: sticky; height: auto; z-index: 10; flex-direction: row; flex-wrap: wrap; align-items: center;
    gap: 10px 18px; padding: 12px var(--gutter); border-right: 0; border-bottom: 1px solid var(--line);
  }
  .nav { display: flex; gap: 4px; }
  .nav a { padding: 6px 8px; }
  .health { display: none; }
  .bottom { margin: 0; width: 100%; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; }
  .range { flex: 1; max-width: 320px; }
}
</style>
