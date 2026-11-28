<script setup lang="ts">
import type { DomainSummary, Incident } from '~/utils/types'

const route = useRoute()
const router = useRouter()
const { now } = useLiveState()
const { range, label: rangeLabel } = useRange()
const FILTERS = [
  { value: 'open', label: 'En cours' },
  { value: 'resolved', label: 'Résolus' },
  { value: '', label: 'Tous' },
]
const status = computed(() => {
  const s = route.query.status
  if (s === 'all') return ''
  return typeof s === 'string' && FILTERS.some(f => f.value === s) ? s : 'open'
})
// Filtre par domaine (?domain=ID) ; la période est celle du sélecteur de l'en-tête.
const { data: domains } = useApi<DomainSummary[]>('/api/domains')
const domainId = computed(() => Number(route.query.domain) || 0)
const { data, error, refresh } = useApi<Incident[]>('/api/incidents', {
  query: computed(() => ({ status: status.value || undefined, domain_id: domainId.value || undefined, range: range.value })),
})
useLive(refresh)
useHead({ title: 'Incidents · Monitoring' })

function setStatus(v: string) {
  router.replace({ query: { ...route.query, status: v === 'open' ? undefined : v || 'all' } })
}
function setDomain(e: Event) {
  const v = (e.target as HTMLSelectElement).value
  router.replace({ query: { ...route.query, domain: v || undefined } })
}
function duration(i: Incident) {
  const end = i.resolved_at ? new Date(i.resolved_at).getTime() : now.value
  return fmtDuration(i.started_at, end)
}
</script>

<template>
  <div>
    <h1 class="headline">Incidents</h1>
    <div class="filters">
      <div class="pills" role="group" aria-label="Filtrer les incidents">
        <button v-for="f in FILTERS" :key="f.label" type="button" :aria-pressed="status === f.value" @click="setStatus(f.value)">{{ f.label }}</button>
      </div>
      <select class="domain" aria-label="Filtrer par domaine" :value="domainId || ''" @change="setDomain">
        <option value="">Tous les domaines</option>
        <option v-for="d in domains" :key="d.id" :value="d.id">{{ d.name }}</option>
      </select>
    </div>

    <LoadError v-if="error" :error="error" />
    <LoadingSpinner v-else-if="!data" />
    <table v-else-if="data.length" class="grid-table">
      <thead><tr><th>URL</th><th>Type</th><th>Détail</th><th>Début</th><th class="r">Durée</th><th>État</th></tr></thead>
      <tbody>
        <tr v-for="i in data" :key="i.id">
          <td>
            <NuxtLink :to="`/monitors/${i.monitor_id}`" class="iname">{{ i.monitor_name }}</NuxtLink>
            <div class="muted small">{{ i.domain }}</div>
          </td>
          <td class="nowrap"><span :class="i.kind === 'slow' ? 'deg-t' : 'down-t'">{{ i.kind === 'slow' ? 'Lenteur' : 'Panne' }}</span></td>
          <td>{{ i.last_error }}</td>
          <td class="muted nowrap"><LocalTime :iso="i.started_at" /></td>
          <td class="r num"><ClientOnly>{{ duration(i) }}</ClientOnly></td>
          <td><span class="state" :class="i.resolved_at ? 'done' : 'live'">{{ i.resolved_at ? 'Résolu' : 'En cours' }}</span></td>
        </tr>
      </tbody>
    </table>
    <div v-else class="empty">
      <strong>{{ status === 'open' ? 'Aucun incident en cours' : 'Aucun incident' }} sur {{ rangeLabel }}{{ domainId ? ' pour ce domaine' : '' }}.</strong>
      Un incident s'ouvre quand une URL échoue, ou dépasse un seuil de temps, plusieurs fois de suite
      (3 par défaut, réglable par URL). Il se ferme dès que l'URL répond de nouveau normalement.
    </div>
  </div>
</template>

<style scoped>
.filters { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 16px; margin: 24px 0 32px; }
.pills { display: flex; gap: 8px; }
.domain {
  font: inherit; font-size: var(--step--1); color: var(--ink); background: var(--surface);
  border: 1px solid var(--line); border-radius: 999px; padding: 5px 12px; cursor: pointer;
}
.domain:hover { border-color: var(--ink-2); }
.filters button {
  font: inherit; font-size: var(--step--1); background: none; color: var(--ink-2);
  border: 1px solid var(--line); border-radius: 999px; padding: 5px 14px; cursor: pointer;
}
.pills button[aria-pressed='true'] { background: var(--ink); border-color: var(--ink); color: var(--paper); }
.iname { font-weight: 600; text-decoration: none; }
.iname:hover { text-decoration: underline; }
.small { font-size: var(--step--1); }
.down-t { color: var(--down); font-weight: 600; }
.deg-t { color: var(--degraded); font-weight: 600; }
.nowrap { white-space: nowrap; }
.state { font-weight: 600; }
.state.live { color: var(--down); }
.state.done { color: var(--up); }
</style>
