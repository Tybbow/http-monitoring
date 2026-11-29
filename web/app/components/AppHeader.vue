<script setup lang="ts">
// Bandeau du haut : marque, onglets, période. La dernière mise à jour est dans la barre de gauche
// (ici seulement sur petit écran, où la barre de gauche est masquée).
import type { Overview } from '~/utils/types'

const { range, setRange } = useRange()
const route = useRoute()
const { data: o } = useApi<Overview>('/api/overview') // même donnée que la barre de gauche (relue par elle)

const section = computed(() =>
  route.path.startsWith('/incidents') ? 'incidents' : route.path.startsWith('/documentation') ? 'doc'
    : route.path.startsWith('/parametres') || route.path.startsWith('/abonnement') ? 'reglages' : 'domaines')
</script>

<template>
  <header class="bar">
    <div class="inner">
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
      <div class="tools">
        <div v-if="section !== 'doc' && section !== 'reglages'" class="range" role="group" aria-label="Période affichée">
          <button
            v-for="r in RANGES" :key="r.value" type="button"
            :aria-pressed="range === r.value" @click="setRange(r.value)"
          >{{ r.label }}</button>
        </div>
        <LiveStatus class="live-small" />
        <NotificationBell />
        <NuxtLink to="/parametres" class="gear" :class="{ on: section === 'reglages' }" aria-label="Paramètres" title="Paramètres">
          <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z" />
          </svg>
        </NuxtLink>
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
.nav { display: flex; gap: 4px; }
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
.range button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.range button:hover:not([aria-pressed='true']) { color: var(--ink); }
.live-small { display: none; }
/* Roue crantée : même gabarit que la cloche voisine. */
.gear {
  display: grid; place-items: center; width: 38px; height: 34px; color: var(--ink-2); border-radius: var(--radius);
  transition: color 150ms, background-color 150ms;
}
.gear:hover, .gear.on { color: var(--ink); background: var(--surface-2); }
.gear:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }
@media (max-width: 960px) {
  .inner { gap: 10px 18px; padding: 10px var(--gutter); }
  .brand { width: auto; }
  .tools { margin-left: 0; width: 100%; justify-content: space-between; }
  .live-small { display: flex; } /* la barre de gauche est masquée : la mise à jour passe ici */
}
</style>
