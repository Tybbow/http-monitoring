<script setup lang="ts">
import type { DomainSummary, GroupIncident, Incident, Monitor } from '~/utils/types'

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
const domainId = computed(() => String(route.query.domain ?? ''))
const { data, error, refresh } = useApi<Incident[]>('/api/incidents', {
  query: computed(() => ({ status: status.value || undefined, domain_id: domainId.value || undefined, range: range.value })),
})
// Pannes et lenteurs de groupes entiers (voir Administration > Groupes). Elles ne dépendent pas du filtre de domaine.
const { data: groupData, refresh: refreshGroups } = useApi<GroupIncident[]>('/api/groups/incidents', {
  query: computed(() => ({ status: status.value || undefined, range: range.value })),
})
// URL en échec dont l'incident n'est pas encore ouvert (ou dont les alertes sont coupées) : rouges partout ailleurs,
// elles doivent apparaître ici aussi, sinon la page dit « rien » au moment où l'on vient vérifier.
const { data: monitors, refresh: refreshMonitors } = useApi<Monitor[]>('/api/monitors')
const pending = computed(() => status.value === 'resolved' ? [] : (monitors.value ?? [])
  .filter(m => outageStage(m) && (!domainId.value || m.domain_id === domainId.value)))
useLive(refresh, refreshMonitors, refreshGroups)
useSeoPage({
  title: 'Incidents : pannes et lenteurs en cours · ntwrkperf',
  description: 'Pannes et lenteurs des sites surveillés, en cours ou résolues : durée, étape en cause et code reçu.',
  path: '/incidents',
})

function setStatus(v: string) {
  router.replace({ query: { ...route.query, status: v === 'open' ? undefined : v || 'all' } })
}
function setDomain(e: Event) {
  const v = (e.target as HTMLSelectElement).value
  router.replace({ query: { ...route.query, domain: v || undefined } })
}
function groupDuration(i: GroupIncident) {
  const end = i.resolved_at ? new Date(i.resolved_at).getTime() : now.value
  return fmtDuration(i.started_at, end)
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

    <section v-if="pending.length" class="pending" aria-labelledby="pending-title">
      <h2 id="pending-title" class="pending-title">{{ pending.length > 1 ? `${pending.length} URL en échec` : '1 URL en échec' }}, sans incident pour l'instant</h2>
      <ul>
        <li v-for="m in pending" :key="m.id">
          <NuxtLink :to="`/monitors/${m.id}`" class="iname">{{ m.name }}</NuxtLink>
          <span class="muted small">{{ m.domain }}</span>
          <span class="down-t small">{{ failureCause(m.last_check) }}</span>
          <span class="muted small">{{ outageStage(m) }}</span>
        </li>
      </ul>
    </section>

    <section v-if="groupData?.length" class="groups" aria-labelledby="groups-title">
      <h2 id="groups-title" class="groups-title">Groupes</h2>
      <table class="grid-table">
        <thead><tr><th>Groupe</th><th>Type</th><th>Domaines touchés</th><th>Début</th><th class="r">Durée</th><th>État</th></tr></thead>
        <tbody>
          <tr v-for="g in groupData" :key="g.id">
            <td><NuxtLink :to="{ path: '/domaines', query: { groupe: g.group_id, affichage: 'domaines' } }" class="iname">{{ g.group_name }}</NuxtLink></td>
            <td class="nowrap"><span :class="g.kind === 'slow' ? 'deg-t' : 'down-t'">{{ g.kind === 'slow' ? 'Lenteur' : 'Panne' }}</span></td>
            <td>{{ g.detail }}</td>
            <td class="muted nowrap"><LocalTime :iso="g.started_at" /></td>
            <td class="r num"><ClientOnly>{{ groupDuration(g) }}</ClientOnly></td>
            <td><span class="state" :class="g.resolved_at ? 'done' : 'live'">{{ g.resolved_at ? 'Résolu' : 'En cours' }}</span></td>
          </tr>
        </tbody>
      </table>
    </section>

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
.groups { margin: 0 0 32px; }
.groups-title { margin: 0 0 12px; font-size: var(--step-0); font-weight: 600; }
.pending { margin: 0 0 32px; padding: 16px 20px; border: 1px solid color-mix(in srgb, var(--down) 45%, var(--line)); border-radius: var(--radius); background: var(--down-soft); }
.pending-title { margin: 0 0 12px; font-size: var(--step-0); font-weight: 600; }
.pending ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 12px; }
.pending li { display: grid; gap: 2px; }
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
