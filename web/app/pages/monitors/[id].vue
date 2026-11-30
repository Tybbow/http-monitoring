<script setup lang="ts">
import type { Bucket, Check, ErrorGroup, Monitor, Series, Stats } from '~/utils/types'
import type { AlertForm } from '~/utils/alertForm'

const route = useRoute()
// Identifiant : seuls les chiffres en tête comptent (« 109' » donne 109) ; sans chiffre, la page est introuvable.
const id = computed(() => String(route.params.id ?? '').match(/^\d+/)?.[0] ?? '0')
const { range, label: rangeLabel } = useRange()
const { now } = useLiveState()
const q = computed(() => ({ range: range.value }))

const { data: m, error, refresh: r1 } = useApi<Monitor>(() => `/api/monitors/${id.value}`)
const { data: stats, refresh: r2 } = useApi<Stats>(() => `/api/monitors/${id.value}/stats`, { query: q })
const { data: series, refresh: r3 } = useApi<Series>(() => `/api/monitors/${id.value}/series`, {
  query: computed(() => ({ range: range.value, points: 120 })),
})
const { data: errors, refresh: r4 } = useApi<ErrorGroup[]>(() => `/api/monitors/${id.value}/errors`, { query: q })
const { data: checks, refresh: r5 } = useApi<Check[]>(() => `/api/monitors/${id.value}/checks`, { query: { limit: 25 } })
useLive(r1, r2, r3, r4, refreshChecks, refreshRaw)
useHead({ title: computed(() => m.value ? `${m.value.name} · Monitoring` : 'Monitoring') })

// ---- historique brut paginé ----
const older = ref<Check[]>([])
const loadingMore = ref(false)
const exhausted = ref(false)
const allChecks = computed(() => [...(checks.value ?? []), ...older.value])
async function refreshChecks() {
  older.value = []
  exhausted.value = false
  await r5()
}
async function loadMore() {
  const last = allChecks.value.at(-1)
  if (!last) return
  loadingMore.value = true
  try {
    const page = await $fetch<Check[]>(`/api/monitors/${id.value}/checks`, { query: { limit: 50, before: last.checked_at } })
    older.value.push(...page)
    if (page.length < 50) exhausted.value = true
  } finally {
    loadingMore.value = false
  }
}

// ---- phrase d'état ----
const phaseName = (k: string) => PHASES.find(p => p.key === k)?.label ?? 'Temps total'
const sentence = computed(() => {
  const x = m.value
  if (!x) return ''
  const since = x.status_since ? ` depuis ${fmtDuration(x.status_since, now.value)}` : ''
  switch (x.status) {
    case 'down': return `En panne${since}.`
    case 'degraded': return `Lente : ${x.violations.map(phaseName).join(', ').toLowerCase()} au-delà du seuil.`
    case 'up': return `En ligne${since}.`
    case 'paused': return 'Surveillance en pause.'
    default: return x.last_check ? `Aucun résultat depuis ${fmtDuration(x.last_check.checked_at, now.value)}.` : 'En attente du premier check.'
  }
})
const detail = computed(() => {
  const x = m.value
  if (x?.status === 'down') return `${failureCause(x.last_check)}.`
  if (x?.status === 'nodata' && x.last_check) return `Le checker devait passer toutes les ${x.interval_seconds} s : vérifiez qu'il tourne.`
  return ''
})

const failures = computed(() => stats.value ? stats.value.checks - stats.value.successes : 0)
const uptimeTone = computed(() => {
  const u = stats.value?.uptime_pct
  return u == null ? null : u < 95 ? 'down' : u < 99.5 ? 'degraded' : 'up'
})
const sizeLine = computed(() => [{
  name: 'Taille moyenne',
  points: (series.value?.buckets ?? []).map(b => [b.t, b.avg_size_bytes] as [string, number | null]),
}])
// Taille au début et à la fin de la période, et variation en %.
const sizeChange = computed(() => {
  const v = (series.value?.buckets ?? []).map(b => b.avg_size_bytes).filter((x): x is number => x != null)
  const first = v[0] ?? null, last = v.at(-1) ?? null
  let pct = '—'
  if (first && last != null) {
    const d = ((last - first) / first) * 100
    pct = `${d > 0 ? '+' : d < 0 ? '−' : ''}${Math.abs(d).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} %`
  }
  return { first, last, pct }
})
// ---- graphique : données affichées ----
const show = reactive({ min: false, avg: true, max: false })
const choices = [
  { key: 'min', label: 'Minimum' }, { key: 'avg', label: 'Moyenne' }, { key: 'max', label: 'Maximum' },
] as const
function toggle(k: 'min' | 'avg' | 'max') {
  if (show[k] && Object.values(show).filter(Boolean).length === 1) return // au moins une donnée
  show[k] = !show[k]
}
// p95 et moyenne tronquée n'ont de sens qu'avec assez de requêtes par intervalle :
// pas à 1 h / 6 h, et seulement si la fréquence est d'une minute ou moins.
// Ils s'effacent aussi quand Minimum et Maximum sont tous deux affichés.
const showExtras = computed(() =>
  !rawOn.value && range.value !== '1h' && range.value !== '6h' && (m.value?.interval_seconds ?? Infinity) <= 60 && !(show.min && show.max))
const hl = ref<string | null>(null) // série survolée dans la légende
const only = ref<string[]>([]) // séries choisies par clic dans la légende (vide = toutes)
function pick(name: string) {
  only.value = only.value.includes(name) ? only.value.filter(n => n !== name) : [...only.value, name]
}

// ---- données brutes : une requête = un point, sans moyenne (1 h à 24 h) ----
const RAW_MS: Record<string, number> = { '1h': 3600_000, '6h': 6 * 3600_000, '24h': 24 * 3600_000 }
// Choix conservé dans l'URL (?data=raw) pour pouvoir partager le lien ; ignoré au-delà de 24 h.
const router = useRouter()
const raw = computed({
  get: () => route.query.data === 'raw',
  set: (on: boolean) => router.replace({ query: { ...route.query, data: on ? 'raw' : undefined } }),
})
const canRaw = computed(() => range.value in RAW_MS)
const rawOn = computed(() => raw.value && canRaw.value)
const rawChecks = ref<Check[]>([]) // du plus ancien au plus récent
const rawLoading = ref(false)
// Fenêtre affichée : toute la période demandée, même là où il n'y a pas encore de requête (comme en mode moyenné).
const rawWindow = ref<{ min: number; max: number } | null>(null)
async function fetchRaw(full: boolean) {
  const end = Date.now()
  const start = end - RAW_MS[range.value]!
  const last = full ? undefined : rawChecks.value.at(-1)
  const from = last?.checked_at ?? new Date(start).toISOString()
  const rows: Check[] = []
  let before: string | undefined
  for (;;) { // 1000 requêtes au plus par appel : on remonte le temps
    const page = await $fetch<Check[]>(`/api/monitors/${id.value}/checks`, { query: { from, before, limit: 1000 } })
    rows.push(...page)
    if (page.length < 1000) break
    before = page[page.length - 1]!.checked_at
  }
  const known = last?.id ?? 0
  const merged = [...(full ? [] : rawChecks.value), ...rows.reverse().filter(c => c.id > known)]
  rawChecks.value = merged.filter(c => Date.parse(c.checked_at) >= start)
  rawWindow.value = { min: start, max: end }
}
async function refreshRaw() {
  if (!rawOn.value || rawLoading.value) return
  await fetchRaw(false)
}
watch([rawOn, range, id], async ([on]) => {
  rawChecks.value = []
  rawWindow.value = null
  if (!on) return
  rawLoading.value = true
  try { await fetchRaw(true) } finally { rawLoading.value = false }
}, { immediate: true }) // immédiat : une adresse ouverte avec ?data=raw charge tout de suite les données brutes
const chartBuckets = computed<Bucket[]>(() => rawOn.value
  ? rawChecks.value.map(c => {
    // Une requête sans réponse (délai dépassé…) garde les phases atteintes : on voit où elle a bloqué.
    const ok = c.success || c.total_ms > 0
    return {
      t: c.checked_at, checks: 1, successes: c.success ? 1 : 0, violations: 0,
      avg_dns_ms: ok ? c.dns_ms : null, avg_connect_ms: ok ? c.connect_ms : null, avg_tls_ms: ok ? c.tls_ms : null,
      avg_ttfb_ms: ok ? c.ttfb_ms : null, avg_download_ms: ok ? c.download_ms : null, avg_total_ms: ok ? c.total_ms : null,
      p95_total_ms: null, trim_mean_total_ms: null, min_total_ms: null, max_total_ms: null, avg_size_bytes: c.size_bytes,
    }
  })
  : series.value?.buckets ?? [])

// ---- export CSV ----
const EXPORTS = [{ value: 1, label: '1 h' }, { value: 6, label: '6 h' }, { value: 24, label: '24 h' }]
const exportHours = ref(1)
const exporting = ref(false)
const csvCell = (v: unknown) => {
  const t = String(v ?? '')
  return /[",\n]/.test(t) ? `"${t.replaceAll('"', '""')}"` : t
}
async function exportCsv() {
  exporting.value = true
  try {
    const from = new Date(Date.now() - exportHours.value * 3600_000).toISOString()
    const rows: Check[] = []
    let before: string | undefined
    for (;;) { // l'API renvoie au plus 1000 requêtes par appel : on remonte le temps
      const page = await $fetch<Check[]>(`/api/monitors/${id.value}/checks`, { query: { from, before, limit: 1000 } })
      rows.push(...page)
      if (page.length < 1000) break
      before = page[page.length - 1]!.checked_at
    }
    const head = ['heure_utc', 'succes', 'code', 'erreur', 'dns_ms', 'connexion_ms', 'tls_ms', 'ttfb_ms', 'download_ms', 'total_ms', 'taille_octets', 'ip', 'serveur_dns']
    const lines = rows.reverse().map(c => [c.checked_at, c.success, c.status_code, c.error, c.dns_ms, c.connect_ms,
      c.tls_ms, c.ttfb_ms, c.download_ms, c.total_ms, c.size_bytes, c.ip, c.dns_server].map(csvCell).join(','))
    const url = URL.createObjectURL(new Blob([[head.join(','), ...lines].join('\n') + '\n'], { type: 'text/csv;charset=utf-8' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `${m.value?.name ?? 'requetes'}-${exportHours.value}h.csv`.replace(/[^\w.-]+/g, '_')
    a.click()
    URL.revokeObjectURL(url)
  } finally {
    exporting.value = false
  }
}

// ---- modification des alertes ----
const editing = ref(false)
const alertForm = reactive<AlertForm>(alertFormFrom())
const toggling = ref(false)
async function togglePause() {
  if (!m.value) return
  toggling.value = true
  saveError.value = ''
  try {
    await $fetch(`/api/monitors/${id.value}`, { method: 'PATCH', body: { enabled: !m.value.enabled } })
    await Promise.all([r1(), r2(), r3(), r4()])
  } catch (e) {
    saveError.value = apiError(e)
  } finally {
    toggling.value = false
  }
}
const confirmDelete = ref(false)
const deleting = ref(false)
async function deleteMonitor() {
  if (!m.value) return
  deleting.value = true
  saveError.value = ''
  const domainId = m.value.domain_id
  try {
    await $fetch(`/api/monitors/${id.value}`, { method: 'DELETE' })
    // Le domaine disparaît avec sa dernière URL : on retourne à l'accueil dans ce cas.
    const stillThere = await $fetch(`/api/domains/${domainId}`).then(() => true, () => false)
    await navigateTo({ path: stillThere ? `/domains/${domainId}` : '/', query: route.query.range ? { range: route.query.range } : {} })
  } catch (e) {
    saveError.value = apiError(e)
    deleting.value = false
    confirmDelete.value = false
  }
}
const expectedBody = ref('')
const nameEdit = ref('')
const iconEdit = ref('')
const followEdit = ref(true)
const intervalEdit = ref(300)
const timeoutEdit = ref(10)
const iconFound = ref(false) // adresse venue de « Fetch favicon » et non d'une saisie
// Icône du domaine : l'image, et ce qu'on explique sous le champ selon son origine.
const iconSrc = computed(() => `/api/domains/${m.value?.domain_id}/icon?v=${m.value?.icon_v}`)
const iconHint = computed(() => {
  if (!m.value?.icon_v) return "Aucune icône trouvée sur le site. Saisissez l'adresse d'une image (PNG, ICO, SVG…) ; laissé vide, le favicon du site est cherché de nouveau."
  return m.value.icon_manual
    ? 'Adresse saisie à la main. Videz le champ pour revenir à la recherche automatique sur le site.'
    : "Trouvée sur le site. Remplacez-la par l'adresse d'une autre image, ou videz le champ pour relancer la recherche."
})
const saveError = ref('')
const saving = ref(false)
function startEdit() {
  if (!m.value) return
  Object.assign(alertForm, alertFormFrom(m.value))
  expectedBody.value = m.value.expected_body ?? ''
  nameEdit.value = m.value.name
  iconEdit.value = m.value.icon_url ?? ''
  followEdit.value = m.value.follow_redirects
  intervalEdit.value = m.value.interval_seconds
  timeoutEdit.value = m.value.timeout_seconds
  iconFound.value = false
  saveError.value = ''
  editing.value = true
}
async function saveAlerts() {
  saving.value = true
  saveError.value = ''
  try {
    await $fetch(`/api/monitors/${id.value}`, { method: 'PATCH', body: { ...alertPayload(alertForm), expected_body: expectedBody.value, follow_redirects: followEdit.value, interval_seconds: intervalEdit.value, timeout_seconds: Number(timeoutEdit.value), name: nameEdit.value.trim(), icon_url: iconFound.value && iconEdit.value.trim() !== m.value?.icon_url ? '' : iconEdit.value.trim() } })
    editing.value = false
    await Promise.all([r1(), r2(), r3(), r4()])
  } catch (e) {
    saveError.value = apiError(e)
  } finally {
    saving.value = false
  }
}

const thresholds = computed(() => {
  const x = m.value
  if (!x) return []
  return [...PHASES.map(p => ({ label: p.label, v: p.limit(x) })), { label: 'Temps total', v: x.max_total_ms }].filter(t => t.v != null)
})
const certDays = computed(() => daysUntil(m.value?.last_check?.tls_expiry, now.value))

// Prochain poll : le checker relance l'URL à intervalle fixe, donc dernière requête + fréquence.
// Juste après l'échéance, la requête est en cours (jusqu'au délai max) ou pas encore affichée (actualisation toutes les 30 s).
// Au-delà, elle aurait dû arriver : le checker est peut-être arrêté.
const nextPoll = computed(() => {
  const x = m.value
  if (!x) return null
  if (!x.enabled) return { text: 'prochain : aucun, l\'URL est en pause', late: false }
  if (!x.last_check) return { text: 'prochain : imminent (première requête)', late: false }
  const at = new Date(x.last_check.checked_at).getTime() + x.interval_seconds * 1000
  const left = (at - now.value) / 1000
  if (left > 0) return { text: `prochain dans ${fmtSeconds(left)}`, late: false }
  if (-left <= x.timeout_seconds + 35) return { text: 'prochain : en cours', late: false }
  return { text: `prochain : en retard de ${fmtSeconds(-left)}, le checker tourne-t-il ?`, late: true }
})
</script>

<template>
  <div>
    <LoadError v-if="error" :error="error" />
    <LoadingSpinner v-else-if="!m" />
    <template v-else>
      <nav class="crumbs" aria-label="Fil d'Ariane">
        <NuxtLink :to="{ path: '/', query: route.query }">Domaines</NuxtLink>
        <span aria-hidden="true">/</span>
        <NuxtLink :to="{ path: `/domains/${m.domain_id}`, query: route.query }">{{ m.domain }}</NuxtLink>
      </nav>

      <header class="head" :class="m.status">
        <div class="title">
          <img v-if="m.icon_v" :src="iconSrc" class="icon-prev" alt="" width="32" height="32" :title="m.icon_manual ? 'Icône saisie à la main' : 'Icône trouvée sur le site'">
          <h1 class="headline">{{ m.name }}</h1>
        </div>
        <p class="url"><span class="method">{{ m.method }}</span> <a :href="m.url" target="_blank" rel="noopener noreferrer">{{ readableUrl(m.url) }}</a></p>
        <div class="state">
          <StatusDot :status="m.status" size="md" />
          <div>
            <p class="sentence">{{ sentence }}</p>
            <p v-if="detail" class="detail">{{ detail }}</p>
            <p v-if="outageStage(m)" class="stage">{{ outageStage(m) }}</p>
          </div>
        </div>
      </header>

      <dl class="metrics" :aria-label="`Indicateurs sur ${rangeLabel}`">
        <Metric :label="`Disponibilité (${rangeLabel})`" :value="fmtPct(stats?.uptime_pct)" :tone="uptimeTone" />
        <Metric label="Médiane" :value="fmtMs(stats?.p50_total_ms)" hint="50 % des requêtes réussies sont plus rapides" />
        <Metric label="Moy. tronquée" :value="fmtMs(stats?.trim_mean_total_ms)" hint="Moyenne sans les 5 % de requêtes réussies les plus lentes" />
        <Metric label="p95" :value="fmtMs(stats?.p95_total_ms)" hint="95 % des requêtes réussies sont plus rapides" />
        <Metric label="p99" :value="fmtMs(stats?.p99_total_ms)" hint="Les 1 % les plus lentes dépassent cette valeur" />
        <Metric label="Échecs" :value="stats ? `${failures} / ${stats.checks}` : '—'" :tone="failures ? 'down' : null" />
        <Metric label="Taille moyenne" :value="fmtBytes(stats?.avg_size_bytes)" />
      </dl>

      <section class="block">
        <div class="block-head">
          <h2 class="section-title">Latence par phase</h2>
        </div>
        <div class="chart-tools">
          <div class="pickers">
          <div class="picker" role="group" aria-label="Données affichées">
            <button v-for="c in choices" :key="c.key" type="button" :aria-pressed="!rawOn && show[c.key]" :disabled="rawOn" @click="toggle(c.key)">{{ c.label }}</button>
          </div>
          <div v-if="canRaw" class="picker" role="group" aria-label="Précision">
            <button type="button" :aria-pressed="raw" title="Une requête = un point, sans moyenne" @click="raw = !raw">{{ rawLoading ? 'Chargement…' : 'Données brutes' }}</button>
          </div>
          </div>
          <PhaseLegend :avg="rawOn || show.avg" :min="!rawOn && show.min" :max="!rawOn && show.max" :p95="showExtras" :trim="showExtras"
                       :selected="only" @hover="hl = $event" @toggle="pick" />
        </div>
        <LatencyChart v-if="series" :buckets="chartBuckets" :threshold="m.max_total_ms" :highlight="hl" :only="only"
                      :x-min="rawOn ? rawWindow?.min : undefined" :x-max="rawOn ? rawWindow?.max : undefined"
                      :avg="rawOn || show.avg" :min="!rawOn && show.min" :max="!rawOn && show.max" :p95="showExtras" :trim="showExtras">
          <div class="strip-wrap">
            <HistoryStrip v-if="series" :buckets="series.buckets" :height="16" fit />
            <div class="strip-axis faint" v-if="series?.buckets.length">
              <LocalTime :iso="series.buckets[0]!.t" /><span>maintenant</span>
            </div>
          </div>
        </LatencyChart>
      </section>

      <div class="two">
        <section class="block">
          <h2 class="section-title">Dernière requête</h2>
          <template v-if="m.last_check">
            <p class="muted hint">
              <ClientOnly>{{ fmtAgo(m.last_check.checked_at, now) }}</ClientOnly>,
              code {{ m.last_check.status_code || 'aucun' }}, {{ fmtBytes(m.last_check.size_bytes) }}.
            </p>
            <p v-if="!m.last_check.status_code" class="down-t fail">{{ m.last_check.error }}</p>
            <Waterfall v-if="m.last_check.total_ms" :check="m.last_check" :monitor="m" />
          </template>
          <p v-else class="empty">Pas encore de requête. Le premier check arrive dans {{ m.interval_seconds }} s au plus.</p>
        </section>

        <section class="block">
          <h2 class="section-title">Configuration</h2>
          <dl class="conf">
            <dt>Poll</dt>
            <dd>
              toutes les {{ m.interval_seconds }} s<template v-if="nextPoll">,
                <span :class="{ 'deg-t': nextPoll.late }"><ClientOnly>{{ nextPoll.text }}</ClientOnly></span></template>
            </dd>
            <dt>Timeout</dt><dd>{{ m.timeout_seconds }} s</dd>
            <dt>Réponse attendue</dt><dd>{{ m.expected_status ? `code ${m.expected_status}` : 'code 2xx ou 3xx' }}</dd>
            <template v-if="!editing">
              <dt>Texte attendu</dt><dd>{{ m.expected_body ? `« ${m.expected_body} »` : 'aucun' }}</dd>
              <dt>Alertes</dt><dd>{{ m.alert_enabled ? `incident après ${plural(m.failure_threshold, 'vérification', 'vérifications')} de suite` : 'désactivées' }}</dd>
              <dt>Seuils</dt>
              <dd>
                <template v-if="thresholds.length"><span v-for="t in thresholds" :key="t.label" class="thr">{{ t.label }} {{ fmtMs(t.v) }}</span></template>
                <template v-else>aucun</template>
              </dd>

            </template>
            <dt>Serveur DNS</dt><dd>{{ dnsLabel(m.last_check?.dns_server) }}</dd>
            <dt>Adresse IP</dt><dd>{{ m.last_check?.ip || '—' }}<span v-if="m.last_check?.ip" class="muted"> (résolue par le DNS)</span></dd>
            <dt>Certificat</dt>
            <dd :class="certDays != null && certDays < 30 ? (certDays < 7 ? 'down-t' : 'deg-t') : ''">
              <template v-if="m.last_check?.tls_expiry">expire le <LocalTime :iso="m.last_check.tls_expiry" mode="date" /> ({{ certDays }} j)</template>
              <template v-else>—</template>
            </dd>
          </dl>
          <div v-if="editing" class="edit">
            <label class="field">
              <span>Nom</span>
              <input v-model="nameEdit" type="text" class="input" placeholder="Par défaut : l'URL">
            </label>
            <IconField v-model="iconEdit" v-model:found="iconFound" :page-url="m.url" :stored="m.icon_v ? iconSrc : ''" :note="iconHint" />
            <h3 class="edit-title">Polling</h3>
            <div class="pair">
              <label class="field">
                <span>Fréquence</span>
                <select v-model.number="intervalEdit" class="input">
                  <option v-for="i in intervalChoices(m.interval_seconds)" :key="i.value" :value="i.value">{{ i.label }}</option>
                </select>
              </label>
              <label class="field">
                <span>Délai maximum (s)</span>
                <input v-model="timeoutEdit" type="number" min="1" max="300" class="input" required>
              </label>
            </div>
            <h3 class="edit-title">Vérification de la réponse</h3>
            <label class="field">
              <span>Texte présent dans la réponse</span>
              <input v-model="expectedBody" type="text" class="input" placeholder="Aucun">
            </label>
            <label class="check">
              <input v-model="followEdit" type="checkbox"> Suivre les redirections
            </label>
            <h3 class="edit-title">Alertes</h3>
            <AlertFields :form="alertForm" />
            <p v-if="saveError" class="down-t" role="alert">{{ saveError }}</p>
            <div class="edit-actions">
              <button type="button" class="btn primary" :disabled="saving" @click="saveAlerts">{{ saving ? 'Enregistrement…' : 'Enregistrer' }}</button>
              <button type="button" class="btn" :disabled="saving" @click="editing = false">Annuler</button>
            </div>
          </div>
          <div v-else class="edit-btn">
            <div v-if="confirmDelete" class="confirm" role="alertdialog" aria-labelledby="del-title">
              <p id="del-title">Supprimer cette URL et tout son historique (requêtes, incidents) ? Le domaine est supprimé avec sa dernière URL. Cette action est définitive.</p>
              <div class="edit-actions">
                <button type="button" class="btn danger" :disabled="deleting" @click="deleteMonitor">{{ deleting ? 'Suppression…' : 'Supprimer définitivement' }}</button>
                <button type="button" class="btn" :disabled="deleting" @click="confirmDelete = false">Annuler</button>
              </div>
            </div>
            <div v-else class="edit-actions">
              <button type="button" class="btn" @click="startEdit">Modifier</button>
              <button type="button" class="btn" :disabled="toggling" @click="togglePause">{{ m.enabled ? 'Mettre en pause' : 'Reprendre' }}</button>
              <button type="button" class="btn danger" @click="confirmDelete = true">Supprimer</button>
            </div>
            <p v-if="saveError" class="down-t" role="alert">{{ saveError }}</p>
          </div>
        </section>
      </div>

      <section class="block">
        <h2 class="section-title">Erreurs ({{ rangeLabel }})</h2>
        <table v-if="errors?.length" class="grid-table errs">
          <thead><tr><th>Erreur</th><th class="r">Nombre</th><th>Dernière fois</th><th class="hide-sm">Première fois</th></tr></thead>
          <tbody>
            <tr v-for="e in errors" :key="e.error + e.status_code">
              <td class="down-t">{{ e.error }}</td>
              <td class="r num">{{ e.count }}</td>
              <td class="muted"><LocalTime :iso="e.last" /></td>
              <td class="muted hide-sm"><LocalTime :iso="e.first" /></td>
            </tr>
          </tbody>
        </table>
        <p v-else class="muted">Aucune erreur sur la période.</p>
      </section>

      <section class="block">
        <h2 class="section-title">Taille de la réponse ({{ rangeLabel }})</h2>
        <p class="muted hint">Une chute brutale signale souvent une page d'erreur servie avec un code 200.</p>
        <div class="size">
          <table class="grid-table size-table">
            <tbody>
              <tr><th scope="row">Début</th><td class="r num">{{ fmtBytes(sizeChange.first) }}</td></tr>
              <tr><th scope="row">Fin</th><td class="r num">{{ fmtBytes(sizeChange.last) }}</td></tr>
              <tr><th scope="row">Variation</th><td class="r num">{{ sizeChange.pct }}</td></tr>
            </tbody>
          </table>
          <MultiLineChart :lines="sizeLine" :height="180" :format="fmtBytes" />
        </div>
      </section>

      <section class="block">
        <div class="block-head">
          <h2 class="section-title">Requêtes</h2>
          <div class="export">
            <label for="export-range" class="muted">Exporter les</label>
            <select id="export-range" v-model.number="exportHours">
              <option v-for="e in EXPORTS" :key="e.value" :value="e.value">{{ e.label }} dernières</option>
            </select>
            <button type="button" :disabled="exporting" @click="exportCsv">{{ exporting ? 'Export en cours…' : 'Exporter en CSV' }}</button>
          </div>
        </div>
        <div class="table-scroll">
          <table class="grid-table checks">
            <thead>
              <tr>
                <th>Heure</th><th class="r">Code</th>
                <th v-for="p in PHASES" :key="p.key" class="r hide-sm">{{ p.label }}</th>
                <th class="r">Total</th><th class="r hide-sm">Taille</th><th>Résultat</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in allChecks" :key="c.id">
                <td class="nowrap"><LocalTime :iso="c.checked_at" /></td>
                <td class="r num" :class="{ 'down-t': !c.success }">{{ c.status_code || '—' }}</td>
                <td v-for="p in PHASES" :key="p.key" class="r num hide-sm"
                    :class="{ 'deg-t': p.limit(m) != null && p.check(c) > p.limit(m)!, 'down-t': stalledPhase(c) === p.key }">{{ phaseText(c, p) }}</td>
                <td class="r num">{{ fmtMs(c.total_ms) }}</td>
                <td class="r num hide-sm">{{ fmtBytes(c.size_bytes) }}</td>
                <td :class="c.success ? 'muted' : 'down-t'">{{ c.success ? 'OK' : c.error }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <button v-if="allChecks.length && !exhausted" type="button" class="more" :disabled="loadingMore" @click="loadMore">
          {{ loadingMore ? 'Chargement…' : 'Afficher les requêtes précédentes' }}
        </button>
      </section>
    </template>
  </div>
</template>

<style scoped>
.crumbs { display: flex; gap: 8px; font-size: var(--step--1); color: var(--ink-2); margin-bottom: 8px; }
.head { margin-bottom: 36px; }
.url { margin: 10px 0 0; color: var(--ink-2); overflow-wrap: anywhere; }
.method { font-weight: 650; font-stretch: 85%; color: var(--ink-3); }
.state { display: flex; gap: 14px; align-items: flex-start; margin-top: 24px; padding: 16px 0 0; border-top: 3px solid var(--state, var(--line)); max-width: 70ch; }
.state :deep(.dot) { margin-top: 0.45em; }
.head.down { --state: var(--down); }
.head.degraded { --state: var(--degraded); }
.head.up { --state: var(--up); }
.head.down .state { box-shadow: 0 -8px 16px -12px var(--down); }
.head.down .sentence { text-shadow: var(--glow-down); }
.head.degraded .state { box-shadow: 0 -8px 16px -12px var(--degraded); }
.sentence { margin: 0; font-family: var(--font-mono); font-size: var(--step-2); font-weight: 600; letter-spacing: -0.02em; line-height: 1.2; }
.detail { margin: 6px 0 0; color: var(--down); font-weight: 600; overflow-wrap: anywhere; }
.stage { margin: 6px 0 0; color: var(--ink-2); font-size: var(--step--1); }
.metrics { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 20px 24px; margin: 0 0 8px; }
.block { margin-top: 48px; }
.block-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px 24px; flex-wrap: wrap; margin-bottom: 4px; }
.hint { margin: 4px 0 16px; font-size: var(--step--1); }
.chart-tools { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 24px; margin: 12px 0 12px; }
.pickers { display: flex; gap: 6px; }
.picker { display: flex; gap: 2px; border: 1px solid var(--line); border-radius: 8px; padding: 2px; background: var(--surface); }
.picker button {
  border: 0; background: none; color: var(--ink-2); font: inherit; font-size: var(--step--1);
  padding: 4px 12px; border-radius: 6px; cursor: pointer; font-stretch: 90%;
}
.picker button[aria-pressed='true'] { background: var(--ink); color: var(--paper); }
.picker button:hover:not([aria-pressed='true']) { color: var(--ink); }
.export { display: flex; align-items: center; gap: 8px; font-size: var(--step--1); }
.export select, .export button {
  font: inherit; font-size: var(--step--1); color: var(--ink); background: var(--surface);
  border: 1px solid var(--line); border-radius: 8px; padding: 6px 10px; cursor: pointer;
}
.export button:hover:not(:disabled), .export select:hover { border-color: var(--ink-2); }
.export button:disabled { opacity: 0.6; cursor: wait; }
.edit { margin-top: 20px; padding-top: 16px; border-top: 1px solid var(--line-soft); display: grid; gap: 14px; }
.edit-title { margin: 0; font-size: var(--step-0); font-weight: 650; }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); }
.check { display: flex; align-items: center; gap: 8px; }
.edit-actions { display: flex; gap: 10px; }
.edit-btn { margin-top: 18px; }
.confirm p { margin: 0 0 10px; color: var(--down); font-weight: 600; }
.picker button:disabled { opacity: 0.4; cursor: not-allowed; }
.strip-wrap { margin-top: 4px; }
.strip-axis { display: flex; justify-content: space-between; font-size: var(--step--1); margin-top: 4px; }
.two { display: grid; grid-template-columns: 1.2fr 1fr; gap: 0 64px; }
.conf { display: grid; grid-template-columns: max-content 1fr; gap: 8px 20px; margin: 16px 0 0; }
.conf dt { color: var(--ink-2); }
.conf dd { margin: 0; }
.title { display: flex; align-items: center; gap: 14px; }
.pair { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 14px; }
/* Fond clair : les favicons sont dessinés pour un onglet clair, plusieurs disparaîtraient sur du noir. */
.icon-prev { flex: none; box-sizing: content-box; padding: 3px; border-radius: 6px; background: #d9d7d3; object-fit: contain; }
.thr { display: inline-block; margin-right: 14px; white-space: nowrap; }
.down-t { color: var(--down); }
.fail { margin: 0 0 10px; font-weight: 600; overflow-wrap: anywhere; }
.deg-t { color: var(--degraded); font-weight: 600; }
.table-scroll { overflow-x: auto; }
.checks td, .checks th { font-size: var(--step--1); padding-top: 9px; padding-bottom: 9px; }
.nowrap { white-space: nowrap; }
.size { display: grid; grid-template-columns: 200px 1fr; gap: 0 32px; align-items: start; }
.size-table th { padding: 14px 12px 14px 0; font-weight: 500; border-bottom: 1px solid var(--line-soft); }
.size-table td { font-weight: 600; }
.more {
  margin-top: 16px; font: inherit; background: none; border: 1px solid var(--line); color: var(--ink);
  border-radius: 8px; padding: 8px 14px; cursor: pointer;
}
.more:hover { border-color: var(--ink-2); }
.more:disabled { opacity: 0.6; cursor: wait; }
@media (max-width: 1000px) { .metrics { grid-template-columns: repeat(3, minmax(0, 1fr)); } .two { grid-template-columns: 1fr; } .size { grid-template-columns: 1fr; } }
@media (max-width: 720px) {
  .hide-sm { display: none; }
  .headline { font-size: var(--step-3); overflow-wrap: anywhere; }
  .metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
