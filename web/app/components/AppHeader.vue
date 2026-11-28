<script setup lang="ts">
const { range, setRange } = useRange()
const { paused, lastUpdate, now } = useLiveState()
const route = useRoute()
const ago = computed(() => fmtAgo(new Date(lastUpdate.value).toISOString(), now.value))
</script>

<template>
  <header class="bar">
    <div class="wrap inner">
      <NuxtLink to="/" class="brand" aria-label="Vue d'ensemble">
        <PhaseMark />
        <span>Monitoring</span>
      </NuxtLink>
      <nav class="nav" aria-label="Sections">
        <NuxtLink to="/" :class="{ on: route.path === '/' || route.path.startsWith('/domains') || route.path.startsWith('/monitors') }">Domaines</NuxtLink>
        <NuxtLink to="/incidents" :class="{ on: route.path === '/incidents' }">Incidents</NuxtLink>
        <NuxtLink to="/documentation" :class="{ on: route.path === '/documentation' }">Documentation</NuxtLink>
      </nav>
      <div class="tools">
        <div v-if="route.path !== '/documentation'" class="range" role="group" aria-label="Période affichée">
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
    </div>
  </header>
</template>

<style scoped>
.bar { border-bottom: 1px solid var(--line); background: var(--paper); position: sticky; top: 0; z-index: 10; }
.inner { display: flex; align-items: center; gap: 28px; min-height: 60px; flex-wrap: wrap; padding-top: 8px; padding-bottom: 8px; }
.brand { display: flex; align-items: center; gap: 10px; text-decoration: none; font-weight: 650; font-stretch: 85%; font-size: var(--step-1); }
.nav { display: flex; gap: 20px; }
.nav a { text-decoration: none; color: var(--ink-2); padding: 4px 0; border-bottom: 2px solid transparent; }
.nav a.on { color: var(--ink); border-bottom-color: var(--ink); }
.nav a:hover { color: var(--ink); }
.tools { margin-left: auto; display: flex; align-items: center; gap: 16px; flex-wrap: wrap; }
.range { display: flex; border: 1px solid var(--line); border-radius: 8px; padding: 2px; background: var(--surface); }
.range button {
  border: 0; background: none; color: var(--ink-2); font: inherit; font-size: var(--step--1);
  padding: 4px 10px; border-radius: 6px; cursor: pointer; font-stretch: 90%;
}
.range button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.range button:hover:not([aria-pressed='true']) { color: var(--ink); }
.live {
  display: flex; align-items: center; gap: 8px; border: 0; background: none; font: inherit;
  font-size: var(--step--1); color: var(--ink-2); cursor: pointer; padding: 4px 0; min-width: 150px;
}
.pulse { width: 8px; height: 8px; border-radius: 50%; background: var(--up); box-shadow: 0 0 0 0 var(--up); animation: pulse 2.4s infinite; }
.pulse.off { background: var(--nodata); animation: none; }
@keyframes pulse { 0% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--up) 50%, transparent); } 70% { box-shadow: 0 0 0 6px transparent; } 100% { box-shadow: 0 0 0 0 transparent; } }
@media (max-width: 720px) {
  .inner { gap: 12px 20px; }
  .tools { margin-left: 0; width: 100%; justify-content: space-between; }
}
</style>
