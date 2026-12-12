<script setup lang="ts">
import type { DomainDetail, Monitor, Series } from '~/utils/types'
import type { Phase } from '~/utils/phases'
import type { Bars } from '~/components/MultiLineChart.vue'

const route = useRoute()
const { home } = useSite()
// Identifiant : 10 chiffres ou lettres ; tout autre texte donne une page introuvable.
const id = computed(() => String(route.params.id ?? '').match(/^[0-9A-Za-z]{10}$/)?.[0] ?? '0000000000')
const { range, label: rangeLabel } = useRange()
const { now } = useLiveState()

// Rendu sur le serveur : le titre, le titre principal et le texte de la page sont dans le HTML que lisent les moteurs de recherche.
const { data: domain, error, refresh: r1 } = useApi<DomainDetail>(() => `/api/domains/${id.value}`, { server: true })
const { data: series, refresh: r2 } = useApi<Series[]>(() => `/api/domains/${id.value}/series`, {
  query: computed(() => ({ range: range.value, points: 48 })),
})
useLive(r1, r2)
useSeoPage({
  title: () => (domain.value ? `${domain.value.name} : disponibilité et état · ntwrkperf` : 'ntwrkperf'),
  description: () => {
    const d = domain.value
    if (!d) return ''
    const up = d.uptime_24h != null ? ` Disponibilité sur 24 h : ${fmtPct(d.uptime_24h)}.` : ''
    return `Monitoring pour ${d.name} : ${plural(d.monitors, 'URL', 'URL')}, temps de réponse par phase et incidents.${up}`
  },
  path: () => `/domains/${id.value}`,
})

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

const certDays = computed(() => daysUntil(domain.value?.tls_expiry, now.value))
const nameDays = computed(() => daysUntil(domain.value?.domain_expiry, now.value))
// Une ligne par information.
// Résumé rédigé à partir des mesures : un texte propre à chaque domaine, lisible par les moteurs de recherche.
const every = (s: number) => (s === 60 ? 'chaque minute' : s === 3600 ? 'chaque heure' : s % 3600 === 0 ? `toutes les ${s / 3600} h` : s % 60 === 0 ? `toutes les ${s / 60} min` : `toutes les ${s} s`)
const summary = computed(() => {
  const d = domain.value
  if (!d || !d.urls.length) return []
  const names = d.urls.map(u => u.name)
  const shown = names.length > 6 ? `${names.slice(0, 6).join(', ')}…` : names.join(', ')
  const fastest = Math.min(...d.urls.map(u => u.interval_seconds))
  const out = [`${d.name} est surveillé à travers ${plural(d.monitors, 'URL', 'URL')} (${shown}), la plus suivie étant vérifiée ${every(fastest)}.`]

  const down = d.urls.filter(u => u.status === 'down'), slow = d.urls.filter(u => u.status === 'degraded')
  const paused = d.urls.filter(u => u.status === 'paused').length
  let state = down.length
    ? `En ce moment, ${plural(down.length, 'URL est en panne', 'URL sont en panne')} : ${down.map(u => u.name).join(', ')}.`
    : slow.length
      ? `En ce moment, ${plural(slow.length, 'URL répond lentement', 'URL répondent lentement')} : ${slow.map(u => u.name).join(', ')}.`
      : d.counts.up ? 'En ce moment, toutes ses URL actives répondent normalement.' : 'Aucune mesure récente pour l\'instant.'
  if (paused) state += ` ${plural(paused, 'URL est en pause', 'URL sont en pause')}.`
  state += d.open_incidents ? ` ${plural(d.open_incidents, 'incident est ouvert', 'incidents sont ouverts')}.` : ' Aucun incident n\'est ouvert.'
  out.push(state)

  const facts: string[] = []
  if (d.uptime_24h != null) {
    facts.push(d.uptime_source === 'home'
      ? `Sur les dernières 24 heures, sa page d'accueil a été disponible ${fmtPct(d.uptime_24h)} du temps`
      : `Sur les dernières 24 heures, ses URL ont été disponibles ${fmtPct(d.uptime_24h)} du temps en moyenne`)
  }
  if (d.p95_total_24h != null) facts.push(`95 % des requêtes ont reçu leur réponse en moins de ${fmtMs(d.p95_total_24h)}`)
  let perf = facts.length ? `${facts.join(', et ')}.` : ''
  if (certDays.value != null) perf += `${perf ? ' ' : ''}Son certificat TLS expire dans ${plural(certDays.value, 'jour', 'jours')}.`
  if (nameDays.value != null && nameDays.value >= 0) perf += `${perf ? ' ' : ''}Son nom de domaine est enregistré encore ${plural(nameDays.value, 'jour', 'jours')}.`
  if (perf) out.push(perf)

  out.push('Chaque requête est découpée en cinq phases : DNS, connexion TCP, TLS, attente du serveur (TTFB) et téléchargement. '
    + 'Le tableau ci-dessus montre où chaque URL passe son temps et, quand une requête échoue, l\'étape où elle s\'est arrêtée.')
  return out.map(fr)
})

const sublines = computed(() => {
  const d = domain.value
  if (!d) return []
  const lines = [`${plural(d.monitors, 'URL', 'URL')}, ${d.counts.up} en ligne.`]
  if (d.uptime_24h != null) {
    lines.push(d.uptime_source === 'home'
      ? `Disponibilité du site sur 24 h : ${fmtPct(d.uptime_24h)} (page d'accueil)`
      : `Disponibilité du site sur 24 h : ${fmtPct(d.uptime_24h)} (aucune page d'accueil définie, moyenne des URL)`)
    if (d.uptime_source === 'home' && d.uptime_urls_24h != null) lines.push(`Disponibilité moyenne des URL sur 24 h : ${fmtPct(d.uptime_urls_24h)}`)
  }
  if (certDays.value != null) lines.push(`Certificat valable ${certDays.value} j.`)
  if (nameDays.value != null) lines.push(nameDays.value >= 0 ? `Nom de domaine valable ${nameDays.value} j.` : 'Nom de domaine expiré.')
  if (d.open_incidents) lines.push(`${plural(d.open_incidents, 'incident ouvert', 'incidents ouverts')}.`)
  return lines
})

// Le proxy est une colonne de plus, seulement quand une URL du domaine en a un.
const tablePhases = computed(() => phasesWith((domain.value?.urls ?? []).some(u => (u.last_check?.proxy_ms ?? 0) > 0)))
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
        <NuxtLink :to="{ path: home, query: route.query }">Domaines</NuxtLink>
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
        </div>
        <div class="table-scroll">
          <table class="grid-table urls">
            <thead>
              <tr>
                <th>URL</th>
                <th class="r">Code</th>
                <th v-for="p in tablePhases" :key="p.key" class="r hide-sm" :class="`c-${p.key}`" :title="p.hint">{{ p.label }}</th>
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
                <td v-for="p in tablePhases" :key="p.key" class="r num hide-sm" :class="{ 'deg-t': slow(u, p), 'down-t': stalled(u, p) }"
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

      <section v-if="summary.length" class="block summary">
        <h2 class="section-title">Surveillance de {{ domain.name }}</h2>
        <p v-for="(t, i) in summary" :key="i">{{ t }}</p>
        <p>
          Les mesures et les seuils sont expliqués dans la <NuxtLink to="/documentation">documentation</NuxtLink>.
          Pour être prévenu par mail d'une panne, abonnez-vous en haut de cette page.
        </p>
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
.summary p { margin: 12px 0 0; max-width: 75ch; color: var(--ink-2); text-wrap: pretty; }
.summary h2 { margin-bottom: 4px; }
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
