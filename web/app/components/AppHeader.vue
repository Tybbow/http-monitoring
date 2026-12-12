<script setup lang="ts">
// Bandeau du haut : marque, onglets, période. La dernière mise à jour est dans la barre de gauche
// (ici seulement sur petit écran, où la barre de gauche est masquée).
import type { Group, Overview } from '~/utils/types'

const { range, setRange } = useRange()
const route = useRoute()
const { home } = useSite()
const { data: o } = useApi<Overview>('/api/overview') // même donnée que la barre de gauche (relue par elle)

// Domaines ou groupes : le sélecteur est sur la liste, à côté de la période, et seulement quand des groupes existent.
const { mode, setMode } = useDisplayMode()
const { data: groups } = useApi<Group[]>('/api/groups')
const onList = computed(() => route.path === '/' || route.path === '/domaines')
const showDisplay = computed(() => onList.value && (groups.value?.length ?? 0) > 0)

const section = computed(() =>
  route.path.startsWith('/incidents') ? 'incidents' : route.path.startsWith('/documentation') ? 'doc'
    : route.path.startsWith('/rapport') ? 'rapport' : route.path.startsWith('/abonnement') ? 'abonnement' : 'domaines')
</script>

<template>
  <header class="bar">
    <div class="inner">
      <NuxtLink to="/" class="brand" aria-label="ntwrkperf, accueil">
        <PhaseMark />
        <span>ntwrkperf</span>
      </NuxtLink>
      <nav class="nav" aria-label="Sections">
        <NuxtLink :to="home" :class="{ on: section === 'domaines' }">Domaines</NuxtLink>
        <NuxtLink to="/incidents" :class="{ on: section === 'incidents' }">
          Incidents
          <span v-if="o?.open_incidents" class="badge">{{ o.open_incidents }}<span class="visually-hidden"> en cours</span></span>
        </NuxtLink>
        <NuxtLink to="/rapport" :class="{ on: section === 'rapport' }">Rapport</NuxtLink>
        <NuxtLink to="/documentation" :class="{ on: section === 'doc' }">Documentation</NuxtLink>
      </nav>
      <div class="tools">
        <div v-if="showDisplay" class="range" role="group" aria-label="Afficher par">
          <button type="button" :aria-pressed="mode === 'domaines'" @click="setMode('domaines')">Domaines</button>
          <button type="button" :aria-pressed="mode === 'groupes'" @click="setMode('groupes')">Groupes</button>
        </div>
        <div v-if="section !== 'doc' && section !== 'rapport' && section !== 'abonnement'" class="range" role="group" aria-label="Période affichée">
          <button
            v-for="r in RANGES" :key="r.value" type="button"
            :aria-pressed="range === r.value" @click="setRange(r.value)"
          >{{ r.label }}</button>
        </div>
        <LiveStatus class="live-small" />
        <NotificationBell />
      </div>
    </div>
  </header>
</template>

<style scoped>
.bar { position: sticky; top: 0; z-index: 10; background: var(--paper); border-bottom: 1px solid var(--line); }
.inner { display: flex; align-items: center; gap: 28px; min-height: 56px; flex-wrap: wrap; padding: 8px 18px; }
.brand {
  display: flex; align-items: center; gap: 10px; text-decoration: none; width: 184px;
  font-family: var(--font-mono); font-weight: 600; font-size: var(--step-0); letter-spacing: -0.02em;
}
.nav { display: flex; flex-wrap: wrap; gap: 4px; }
.nav a {
  display: flex; align-items: center; gap: 8px; padding: 6px 12px; border-radius: var(--radius);
  text-decoration: none; color: var(--ink-2); transition: background-color 150ms, color 150ms;
}
.nav a:hover { color: var(--ink); background: var(--surface); }
.nav a.on { color: var(--ink); background: var(--surface-2); box-shadow: inset 0 -2px 0 var(--ink); }
.badge { font-family: var(--font-mono); font-size: var(--step--1); font-weight: 600; color: var(--down); text-shadow: var(--glow-down); }
.tools { margin-left: auto; display: flex; align-items: center; gap: 16px; flex-wrap: wrap; }
.range { display: flex; border: 1px solid var(--line); border-radius: var(--radius); padding: 2px; background: var(--surface); }
.range button {
  border: 0; background: none; color: var(--ink-2); font: inherit; font-family: var(--font-mono);
  font-size: 0.75rem; padding: 4px 10px; border-radius: 4px; cursor: pointer; white-space: nowrap;
}
.range button:focus-visible { outline: 2px solid var(--focus); outline-offset: 1px; }
.range button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.range button:hover:not([aria-pressed='true']) { color: var(--ink); }
.live-small { display: none; }
@media (max-width: 960px) {
  .inner { gap: 10px 18px; padding: 10px var(--gutter); }
  .brand { width: auto; }
  .tools { margin-left: 0; width: 100%; justify-content: space-between; }
  .live-small { display: flex; } /* la barre de gauche est masquée : la mise à jour passe ici */
}
/* Quatre onglets sur un téléphone : on serre un peu les marges pour qu'ils tiennent sur une ligne. */
@media (max-width: 520px) {
  .nav { gap: 0; }
  .nav a { padding: 6px 8px; }
}
</style>
