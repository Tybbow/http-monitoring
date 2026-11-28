<script setup lang="ts">
import type { DomainSummary, Overview, Series } from '~/utils/types'

const { range, label: rangeLabel } = useRange()

const { data: overview, error: oErr, refresh: r1 } = useApi<Overview>('/api/overview')
const { data: domains, error: dErr, refresh: r2 } = useApi<DomainSummary[]>('/api/domains')
const { data: series, refresh: r3 } = useApi<Series[]>('/api/domains/series', {
  query: computed(() => ({ range: range.value, points: 48 })),
})
useLive(r1, r2, r3)

const seriesById = computed(() => new Map((series.value ?? []).map(s => [s.id, s])))

useHead({ title: 'Monitoring par domaine' })

// Affichage et filtre de domaine dans l'adresse : /?vue=grille&domaine=wiki (partageable).
// Sans paramètre, le dernier affichage choisi (cookie) est repris ; par défaut, la ruche.
const route = useRoute()
const router = useRouter()
type View = 'liste' | 'grille' | 'ruche'
const saved = useCookie<View>('monitoring-vue', { default: () => 'ruche', maxAge: 60 * 60 * 24 * 365 })
const view = computed<View>(() => {
  const v = route.query.vue
  return v === 'liste' || v === 'grille' || v === 'ruche' ? v : saved.value
})
function setView(v: View) {
  saved.value = v
  router.replace({ query: { ...route.query, vue: v } })
}
const search = computed({
  get: () => (typeof route.query.domaine === 'string' ? route.query.domaine : ''),
  set: (v: string) => { router.replace({ query: { ...route.query, domaine: v || undefined } }) },
})
// Infobulle de la disponibilité : d'où vient le chiffre et la moyenne des URL.
const uptimeHint = (d: DomainSummary) => d.uptime_source === 'home'
  ? `Page d'accueil. Moyenne des URL : ${fmtPct(d.uptime_urls_24h)}`
  : 'Aucune page d\'accueil surveillée : moyenne des URL'
// Les liens vers les autres pages ne gardent que la période.
const carry = computed(() => (route.query.range ? { range: route.query.range } : {}))
const shown = computed(() => {
  const q = search.value.trim().toLowerCase()
  return (domains.value ?? []).filter(d => d.name.toLowerCase().includes(q))
})

const subline = computed(() => {
  const o = overview.value
  if (!o) return ''
  const bits = [`${plural(o.monitors, 'URL', 'URL')} sur ${plural(o.domains, 'domaine', 'domaines')}.`]
  if (o.uptime_24h != null) bits.push(`Disponibilité sur 24 h : ${fmtPct(o.uptime_24h)}.`)
  if (o.counts.nodata && (o.counts.up || o.counts.down || o.counts.degraded)) bits.push(`${o.counts.nodata} sans données récentes.`)
  if (o.counts.paused) bits.push(`${o.counts.paused} en pause.`)
  if (o.open_incidents) bits.push(`${plural(o.open_incidents, 'incident ouvert', 'incidents ouverts')}.`)
  return bits.join(' ')
})

function tally(d: DomainSummary) {
  const active = d.monitors - d.counts.paused
  return `${d.counts.up} / ${active}`
}
</script>

<template>
  <div>
    <LoadError v-if="oErr || dErr" :error="oErr || dErr" />
    <template v-else>
      <section class="hero" aria-live="polite">
        <StatusDot v-if="overview" :status="overview.status" size="md" class="hero-dot" />
        <h1 class="headline">Monitoring par domaine</h1>
        <p class="muted sub">{{ subline }}</p>
      </section>

      <section v-if="domains?.length">
        <div class="tools">
          <input v-model="search" type="search" class="search" placeholder="Rechercher un domaine" aria-label="Rechercher un domaine">
          <div class="toggle" role="group" aria-label="Affichage">
            <button type="button" :aria-pressed="view === 'liste'" @click="setView('liste')">Liste</button>
            <button type="button" :aria-pressed="view === 'grille'" @click="setView('grille')">Grille</button>
            <button type="button" :aria-pressed="view === 'ruche'" @click="setView('ruche')">Ruche</button>
          </div>
          <NuxtLink :to="{ path: '/monitors/new', query: carry }" class="btn primary">Ajouter une URL</NuxtLink>
        </div>
        <p v-if="!shown.length" class="muted">Aucun domaine ne correspond à « {{ search }} ».</p>
        <HoneycombView v-else-if="view === 'ruche'" :domains="shown" :query="carry" />
        <ul v-else-if="view === 'grille'" class="cards">
          <li v-for="d in shown" :key="d.id" class="card" :class="`st-${d.status}`" @click="navigateTo(`/domains/${d.id}?range=${range}`)">
            <div class="card-head">
              <span class="dname">
                <StatusDot :status="d.status" />
                <NuxtLink :to="{ path: `/domains/${d.id}`, query: carry }" @click.stop>{{ d.name }}</NuxtLink>
              </span>
              <span class="muted tally">{{ tally(d) }} en ligne</span>
            </div>
            <dl class="figures">
              <div><dt>Dispo. (24 h)</dt><dd class="num" :title="uptimeHint(d)">{{ fmtPct(d.uptime_24h) }}</dd></div>
              <div><dt>p95 (24 h)</dt><dd class="num">{{ fmtMs(d.p95_total_24h) }}</dd></div>
              <div><dt>En panne</dt><dd class="num"><DomainIssues :domain-id="d.id" kind="down" :count="d.counts.down" /></dd></div>
              <div><dt>Lente</dt><dd class="num"><DomainIssues :domain-id="d.id" kind="degraded" :count="d.counts.degraded" /></dd></div>
            </dl>
            <div class="card-hist">
              <HistoryStrip v-if="seriesById.get(d.id)" :buckets="seriesById.get(d.id)!.buckets" :height="18" fit />
              <span class="muted cap">Historique ({{ rangeLabel }})</span>
            </div>
          </li>
        </ul>
        <div v-else class="table-scroll">
          <table class="grid-table">
            <thead>
              <tr>
                <th>Domaine</th>
                <th class="r">En ligne</th>
                <th class="hist">Historique ({{ rangeLabel }})</th>
                <th class="r">p95 (24 h)</th>
                <th class="r">Dispo. (24 h)</th>
                <th class="r">En panne</th>
                <th class="r">Lente</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="d in shown" :key="d.id" class="clickable" :class="`st-${d.status}`" @click="navigateTo(`/domains/${d.id}?range=${range}`)">
                <td>
                  <span class="dname">
                    <StatusDot :status="d.status" />
                    <NuxtLink :to="{ path: `/domains/${d.id}`, query: carry }" @click.stop>{{ d.name }}</NuxtLink>
                  </span>
                </td>
                <td class="r num">{{ tally(d) }}</td>
                <td class="hist">
                  <HistoryStrip v-if="seriesById.get(d.id)" :buckets="seriesById.get(d.id)!.buckets" />
                </td>
                <td class="r num">{{ fmtMs(d.p95_total_24h) }}</td>
                <td class="r num" :title="uptimeHint(d)">{{ fmtPct(d.uptime_24h) }}</td>
                <td class="r num"><DomainIssues :domain-id="d.id" kind="down" :count="d.counts.down" /></td>
                <td class="r num"><DomainIssues :domain-id="d.id" kind="degraded" :count="d.counts.degraded" /></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <LoadingSpinner v-else-if="!domains" />
      <div v-else class="empty">
        <strong>Aucun domaine pour l'instant.</strong>
        <NuxtLink :to="{ path: '/monitors/new', query: carry }">Ajoutez une URL</NuxtLink> : son domaine apparaîtra ici dès le premier check.
      </div>
    </template>
  </div>
</template>

<style scoped>
.table-scroll { overflow-x: auto; }
.tools { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px 24px; margin: 0 0 20px; }
.search {
  font: inherit; width: min(100%, 340px); margin: 0; padding: 9px 12px; color: var(--ink);
  background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
}
.search::placeholder { color: var(--ink-3); }
.search:focus-visible { outline: 2px solid var(--focus); outline-offset: 1px; }
.toggle { display: flex; gap: 2px; margin-left: auto; border: 1px solid var(--line); border-radius: var(--radius); padding: 2px; background: var(--surface); }
.toggle button {
  border: 0; background: none; color: var(--ink-2); font: inherit; font-size: var(--step--1);
  padding: 6px 14px; border-radius: 6px; cursor: pointer;
}
.toggle button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.toggle button:hover:not([aria-pressed='true']) { color: var(--ink); }
.cards { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
@media (max-width: 1100px) { .cards { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 820px) { .cards { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 520px) { .cards { grid-template-columns: 1fr; } }
.card {
  display: grid; gap: 14px; padding: 14px 16px; cursor: pointer; background: var(--surface);
  border: 1px solid var(--line); border-radius: var(--radius); transition: border-color 150ms, box-shadow 150ms;
}
.card:hover { border-color: var(--ink-3); }
/* Une carte en panne ou lente s'allume ; les autres restent sombres. */
.card.st-down { border-color: color-mix(in srgb, var(--down) 70%, transparent); box-shadow: 0 0 18px -6px rgb(255 93 93 / 0.55); }
.card.st-degraded { border-color: color-mix(in srgb, var(--degraded) 60%, transparent); box-shadow: 0 0 18px -8px rgb(242 179 61 / 0.5); }
.card-head { display: grid; gap: 2px; }
.card-head .dname { min-width: 0; }
.card-head .dname a { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tally { font-size: var(--step--1); }
.figures { display: grid; grid-template-columns: 1fr 1fr; gap: 10px 16px; margin: 0; }
.figures dt { font-size: var(--step--1); color: var(--ink-2); }
.figures dd { margin: 0; font-size: var(--step-1); }
.card-hist { display: grid; gap: 4px; }
.cap { font-size: var(--step--1); }
.dname { display: inline-flex; align-items: center; gap: 10px; font-weight: 500; font-size: 1rem; }
.dname a { text-decoration: none; }
.dname a:hover { text-decoration: underline; }
.hist { width: 34%; min-width: 180px; }
/* Liste des domaines compacte : cellules resserrées, texte à 1 rem. */
.table-scroll .grid-table td { padding-top: 5px; padding-bottom: 5px; font-size: 1rem; }
</style>
