<script setup lang="ts">
import type { DomainDetail, Monitor, Series } from '~/utils/types'
import type { Phase } from '~/utils/phases'
import type { Bars } from '~/components/MultiLineChart.vue'

const route = useRoute()
// Identifiant : seuls les chiffres en tête comptent (« 109' » donne 109) ; sans chiffre, la page est introuvable.
const id = computed(() => String(route.params.id ?? '').match(/^\d+/)?.[0] ?? '0')
const { range, label: rangeLabel } = useRange()
const { now } = useLiveState()

const { data: domain, error, refresh: r1 } = useApi<DomainDetail>(() => `/api/domains/${id.value}`)
const { data: series, refresh: r2 } = useApi<Series[]>(() => `/api/domains/${id.value}/series`, {
  query: computed(() => ({ range: range.value, points: 48 })),
})
useLive(r1, r2)
useHead({ title: computed(() => domain.value ? `${domain.value.name} · Monitoring` : 'Monitoring') })

const seriesById = computed(() => new Map((series.value ?? []).map(s => [s.id, s])))
// Temps d'une phase pour la dernière requête. Sans réponse HTTP (délai dépassé…), on garde les phases atteintes :
// celle où ça bloque est en rouge, les suivantes restent à « — ».
function phaseMs(u: Monitor, p: Phase) {
  const c = u.last_check
  return c ? phaseText(c, p) : '—'
}
const stalled = (u: Monitor, p: Phase) => !!u.last_check && stalledPhase(u.last_check) === p.key
const slow = (u: Monitor, p: Phase) => {
  const c = u.last_check, lim = p.limit(u)
  return !!c && c.status_code > 0 && lim != null && p.check(c) > lim
}

// Adresse proposée pour « Ajouter une URL » : l'hôte réellement surveillé (avec ou sans www), pas le nom du domaine.
const newUrlStart = computed(() => {
  const first = domain.value?.urls[0]?.url
  try { return first ? `${new URL(first).origin}/` : `https://${domain.value?.name}/` } catch { return `https://${domain.value?.name}/` }
})
const certDays = computed(() => daysUntil(domain.value?.tls_expiry, now.value))
// Une ligne par information.
const sublines = computed(() => {
  const d = domain.value
  if (!d) return []
  const lines = [`${plural(d.monitors, 'URL', 'URL')}, ${d.counts.up} en ligne.`]
  if (d.uptime_24h != null) {
    lines.push(d.uptime_source === 'home'
      ? `Disponibilité du site sur 24 h : ${fmtPct(d.uptime_24h)} (page d'accueil)`
      : `Disponibilité du site sur 24 h : ${fmtPct(d.uptime_24h)} (aucune page d'accueil surveillée, moyenne des URL)`)
    if (d.uptime_source === 'home' && d.uptime_urls_24h != null) lines.push(`Disponibilité moyenne des URL sur 24 h : ${fmtPct(d.uptime_urls_24h)}`)
  }
  if (certDays.value != null) lines.push(`Certificat valable ${certDays.value} j.`)
  if (d.open_incidents) lines.push(`${plural(d.open_incidents, 'incident ouvert', 'incidents ouverts')}.`)
  return lines
})

const lines = computed(() => (domain.value?.urls ?? []).map(u => ({
  name: u.name,
  points: (seriesById.value.get(u.id)?.buckets ?? []).map(b => [b.t, b.p95_total_ms] as [string, number | null]),
})))

// Requêtes en échec et lentes de toutes les URL du domaine, additionnées par tranche de temps (barres sous les courbes).
const bars = computed<Bars>(() => {
  const byTime = new Map<string, { errors: number, slow: number }>()
  for (const u of domain.value?.urls ?? []) {
    for (const b of seriesById.value.get(u.id)?.buckets ?? []) {
      const t = byTime.get(b.t) ?? { errors: 0, slow: 0 }
      t.errors += b.checks - b.successes
      t.slow += b.violations
      byTime.set(b.t, t)
    }
  }
  const times = [...byTime.keys()].sort()
  return {
    errors: times.map(t => [t, byTime.get(t)!.errors] as [string, number]),
    slow: times.map(t => [t, byTime.get(t)!.slow] as [string, number]),
  }
})
</script>

<template>
  <div>
    <LoadError v-if="error" :error="error" />
    <LoadingSpinner v-else-if="!domain" />
    <template v-else>
      <nav class="crumbs" aria-label="Fil d'Ariane">
        <NuxtLink :to="{ path: '/', query: route.query }">Domaines</NuxtLink>
      </nav>
      <header class="hero">
        <StatusDot :status="domain.status" size="md" class="hero-dot" />
        <h1 class="headline title">
          <DomainIcon v-if="domain.icon_v" :d="domain" :size="34" />
          <span>Monitoring pour {{ domain.name }}</span>
        </h1>
        <p class="muted sub"><span v-for="l in sublines" :key="l" class="line">{{ l }}</span></p>
        <SubscribeForm :domain-id="domain.id" :domain-name="domain.name" label="Recevoir les pannes de ce domaine par mail" class="subscribe" />
      </header>

      <section class="block">
        <div class="block-head">
          <h2 class="section-title">URL surveillées</h2>
          <NuxtLink :to="{ path: '/monitors/new', query: { url: newUrlStart, ...(route.query.range ? { range: route.query.range } : {}) } }" class="btn">Ajouter une URL</NuxtLink>
        </div>
        <div class="table-scroll">
          <table class="grid-table urls">
            <thead>
              <tr>
                <th>URL</th>
                <th class="r">Code</th>
                <th v-for="p in PHASES" :key="p.key" class="r hide-sm" :class="`c-${p.key}`" :title="p.hint">{{ p.label }}</th>
                <th class="r hide-sm c-total">Total</th>
                <th class="r">p95 (24 h)</th>
                <th class="r hide-md">Taille</th>
                <th class="hide-md">Vérifiée</th>
                <th class="r">Dispo.</th>
                <th class="hist hide-sm">Historique ({{ rangeLabel }})</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in domain.urls" :key="u.id" class="clickable" :class="[`st-${u.status}`, { paused: u.status === 'paused' }]"
                  @click="navigateTo(`/monitors/${u.id}?range=${range}`)">
                <td>
                  <div class="uname">
                    <StatusDot :status="u.status" />
                    <NuxtLink :to="{ path: `/monitors/${u.id}`, query: route.query }" @click.stop>{{ u.name }}</NuxtLink>
                  </div>
                  <div class="path muted"><span class="method">{{ u.method }}</span> {{ pathOf(u.url) }}</div>
                  <div v-if="u.status === 'down'" class="cause">{{ failureCause(u.last_check) }}</div>
                </td>
                <td class="r num" :class="{ 'down-t': u.last_check && !u.last_check.success }">{{ u.last_check?.status_code || '—' }}</td>
                <td v-for="p in PHASES" :key="p.key" class="r num hide-sm" :class="{ 'deg-t': slow(u, p), 'down-t': stalled(u, p) }"
                    :title="stalled(u, p) ? `Bloqué ici : ${u.last_check?.error}` : undefined">{{ phaseMs(u, p) }}</td>
                <td class="r num hide-sm" :class="{ 'down-t': u.last_check && !u.last_check.status_code }">{{ u.last_check?.total_ms ? fmtMs(u.last_check.total_ms) : '—' }}</td>
                <td class="r num">{{ fmtMs(u.p95_total_24h) }}</td>
                <td class="r num hide-md">{{ fmtBytes(u.last_check?.size_bytes) }}</td>
                <td class="muted hide-md nowrap"><ClientOnly>{{ fmtAgo(u.last_check?.checked_at, now) }}</ClientOnly></td>
                <td class="r num">{{ fmtPct(u.uptime_24h) }}</td>
                <td class="hist hide-sm"><HistoryStrip v-if="seriesById.get(u.id)" :buckets="seriesById.get(u.id)!.buckets" :height="18" fit /></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section v-if="domain.urls.length" class="block">
        <div class="block-head">
          <h2 class="section-title">Latence p95 par URL ({{ rangeLabel }})</h2>
        </div>
        <MultiLineChart :lines="lines" :bars="bars" />
      </section>
    </template>
  </div>
</template>

<style scoped>
.crumbs { font-size: var(--step--1); color: var(--ink-2); margin-bottom: 8px; }
.hero { margin-bottom: 0; }
.sub .line { display: block; }
.title { display: flex; align-items: center; gap: 14px; }
.hero-dot { align-self: center; transform: none; } /* le titre porte l'icône : on centre la pastille sur la ligne */
.subscribe { grid-column: 2; margin-top: 20px; }
.block { margin-top: 48px; }
.block-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px 24px; flex-wrap: wrap; margin-bottom: 16px; }
.table-scroll { overflow-x: auto; }
.uname { display: flex; align-items: center; gap: 10px; font-weight: 600; }
.uname a { text-decoration: none; }
.uname a:hover { text-decoration: underline; }
.path { margin: 2px 0 0 20px; font-size: var(--step--1); overflow-wrap: anywhere; }
.cause { margin: 4px 0 0 20px; max-width: 46ch; font-size: var(--step--1); color: var(--down); text-wrap: pretty; }
.method { font-weight: 600; font-stretch: 85%; color: var(--ink-3); }
.down-t { color: var(--down); }
.deg-t { color: var(--degraded); }
/* Colonnes séparées par un filet discret, chacune assez large pour ses valeurs. */
.urls td, .urls th { font-size: var(--step--1); padding-left: 10px; padding-right: 10px; }
.urls td + td, .urls th + th { border-left: 1px solid var(--line-soft); }
.urls th:not(:first-child) { min-width: 72px; }
.urls td:first-child, .urls th:first-child { padding-left: 0; min-width: 170px; }
.urls th:not(:first-child), .urls td:not(:first-child) { text-align: center; } /* tout est centré, sauf l'URL */
.hist { width: 150px; }
.nowrap { white-space: nowrap; }
tr.paused { opacity: 0.6; }
@media (max-width: 1500px) { .hide-md { display: none; } } /* le rail de gauche prend 248 px */
@media (max-width: 720px) { .hide-sm { display: none; } }
</style>
