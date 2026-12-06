<script setup lang="ts">
// Formulaire d'une URL surveillée, pour l'ajout et pour la modification (reprend les champs de l'ancienne page d'ajout).
// À la modification, l'adresse, la méthode et les codes attendus restent ceux de l'URL : l'historique mesuré va avec eux.
import type { Check, Credential, Monitor } from '~/utils/types'
import type { HeaderRow } from '~/components/HeadersEditor.vue'

const props = defineProps<{ monitor?: Monitor }>()
const emit = defineEmits<{ saved: [Monitor] }>()
const L = adminLabels.form
const route = useRoute()
const { api } = useAdmin()
const editing = computed(() => !!props.monitor)
const m = props.monitor

const METHODS = ['GET', 'HEAD', 'POST', 'PUT', 'PATCH']

const form = reactive({
  url: m?.url ?? (typeof route.query.url === 'string' ? route.query.url : ''),
  name: m?.name ?? '',
  icon_url: m?.icon_url ?? '',
  icon_found: false, // adresse venue de la recherche automatique et non d'une saisie
  method: m?.method ?? 'GET',
  interval_seconds: m?.interval_seconds ?? 300,
  timeout_seconds: m?.timeout_seconds ?? 10,
  expected_status: m?.expected_status ?? '',
  expected_body: m?.expected_body ?? '',
  body_not_contains: m?.body_not_contains ?? '',
  body_regex: m?.body_regex ?? '',
  json_checks: m?.json_checks ?? '',
  expected_headers: m?.expected_headers ?? '',
  // Requête
  headers: Object.entries(m?.headers ?? {}).map(([name, value]): HeaderRow => ({ name, value })),
  browser_headers: m?.browser_headers ?? true,
  body: m?.body ?? '',
  body_type: m?.body_type ?? '',
  target_ip: m?.target_ip ?? '',
  ip_version: m?.ip_version ?? '',
  insecure_tls: m?.insecure_tls ?? false,
  credential_id: m?.credential_id ?? null as number | null,
  // Décoché par défaut : une redirection inattendue (page de connexion…) se voit au lieu d'être suivie.
  follow_redirects: m?.follow_redirects ?? false,
  is_home: m?.is_home ?? false,
  alert: alertFormFrom(m),
})

const headersMap = () => Object.fromEntries(form.headers.filter(h => h.name.trim()).map(h => [h.name.trim(), h.value]))
// Réglages de la requête et vérifications de la réponse, communs à l'ajout et à la modification.
const requestPayload = () => ({
  headers: headersMap(),
  browser_headers: form.browser_headers,
  body: hasBody.value ? form.body : '',
  body_type: hasBody.value ? form.body_type : '',
  target_ip: form.target_ip.trim(),
  ip_version: form.ip_version,
  insecure_tls: form.insecure_tls,
  credential_id: form.credential_id,
  expected_body: form.expected_body,
  body_not_contains: form.body_not_contains,
  body_regex: form.body_regex.trim(),
  json_checks: form.json_checks.trim(),
  expected_headers: form.expected_headers.trim(),
})

const createPayload = () => ({
  url: form.url.trim(),
  name: form.name.trim(),
  icon_url: form.icon_found ? '' : form.icon_url.trim(), // trouvée : le serveur refait la recherche à l'ajout
  method: form.method,
  interval_seconds: Number(form.interval_seconds),
  timeout_seconds: Number(form.timeout_seconds),
  expected_status: form.expected_status.trim(),
  follow_redirects: form.follow_redirects,
  is_home: form.is_home,
  ...requestPayload(),
  ...alertPayload(form.alert),
})
const editPayload = () => ({
  ...alertPayload(form.alert),
  ...requestPayload(),
  follow_redirects: form.follow_redirects,
  is_home: form.is_home,
  interval_seconds: Number(form.interval_seconds),
  timeout_seconds: Number(form.timeout_seconds),
  name: form.name.trim(),
  icon_url: form.icon_found && form.icon_url.trim() !== (m?.icon_url ?? '') ? '' : form.icon_url.trim(),
})

// Adresse vérifiée à la sortie du champ, pour signaler l'erreur sous le champ plutôt qu'au clic.
const urlTouched = ref(false)
const urlError = computed(() => {
  const v = form.url.trim()
  if (editing.value || !urlTouched.value || !v) return ''
  try {
    const u = new URL(v)
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return L.urlHttp
    if (!u.hostname) return L.urlHost
    return ''
  } catch {
    return L.urlIncomplete
  }
})

// Un corps ne s'envoie qu'avec POST, PUT et PATCH.
const hasBody = computed(() => ['POST', 'PUT', 'PATCH'].includes(form.method))

// Identifiants enregistrés, à choisir dans la liste. Une liste qui ne se charge pas (clé absente…) laisse « Aucun ».
const credentials = ref<Credential[]>([])
onMounted(async () => {
  try { credentials.value = await api<Credential[]>('credentials') } catch { /* liste vide */ }
})

// Réglages avancés repliés : le résumé dit ce qui s'appliquera si on ne les ouvre pas.
const advanced = ref(false)
const advancedSummary = computed(() => {
  const bits = [form.method, `délai ${form.timeout_seconds} s`, form.expected_status ? `code ${form.expected_status}` : 'code 2xx ou 3xx']
  if (form.expected_body.trim() || form.body_not_contains.trim() || form.body_regex.trim() || form.json_checks.trim() || form.expected_headers.trim()) bits.push('vérifications de la réponse')
  if (form.target_ip.trim()) bits.push(`IP ${form.target_ip.trim()}`)
  if (form.credential_id) bits.push('identifiant')
  if (form.follow_redirects) bits.push('redirections suivies')
  bits.push(form.alert.alert_enabled ? `incident après ${form.alert.failure_threshold} échecs de suite` : 'alertes désactivées')
  return bits.join(', ')
})

// Icône du domaine : l'image enregistrée, et ce qu'on explique sous le champ selon son origine.
const iconSrc = computed(() => (m?.icon_v ? `/api/domains/${m.domain_id}/icon?v=${m.icon_v}` : ''))
const iconHint = computed(() => {
  if (!m) return undefined
  if (!m.icon_v) return "Aucune icône trouvée sur le site. Saisissez l'adresse d'une image (PNG, ICO, SVG…) ; laissé vide, le favicon du site est cherché de nouveau."
  return m.icon_manual
    ? 'Adresse saisie à la main. Videz le champ pour revenir à la recherche automatique sur le site.'
    : "Trouvée sur le site. Remplacez-la par l'adresse d'une autre image, ou videz le champ pour relancer la recherche."
})

const error = ref('')
const testing = ref(false)
const saving = ref(false)
const result = ref<Check | null>(null)

async function test() {
  error.value = ''
  testing.value = true
  try {
    result.value = await api<Check>('probe', { method: 'POST', body: createPayload() })
  } catch (e) {
    result.value = null
    error.value = apiError(e)
  } finally {
    testing.value = false
  }
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    const saved = editing.value
      ? await api<Monitor>(`monitors/${m!.id}`, { method: 'PATCH', body: editPayload() })
      : await api<Monitor>('monitors', { method: 'POST', body: createPayload() })
    emit('saved', saved)
  } catch (e) {
    error.value = apiError(e)
  } finally {
    saving.value = false
  }
}

// Les phases du résultat du test, comparées aux seuils saisis dans le formulaire.
const limitOf = (key: string) => {
  const v = String((form.alert as Record<string, unknown>)[`max_${key}_ms`] ?? '').trim()
  return v === '' ? null : Number(v.replace(',', '.'))
}
const rows = computed(() => !result.value ? [] : PHASES.map(p => {
  const v = p.check(result.value!), lim = limitOf(p.key)
  return { key: p.key, label: p.label, value: v, slow: lim != null && v > lim }
}))
const totalSlow = computed(() => !result.value ? false : (limitOf('total') ?? Infinity) < result.value.total_ms)
</script>

<template>
  <div>
    <form class="form" @submit.prevent="save" @invalid.capture="advanced = true">
      <section class="grp">
        <div v-if="editing" class="field wide">
          <span>{{ L.urlFixed }}</span>
          <p class="fixed">{{ form.method }} {{ form.url }}</p>
        </div>
        <label v-else class="field wide">
          <span>{{ L.url }}</span>
          <input v-model="form.url" type="url" class="input" placeholder="https://exemple.fr/page" required autofocus
                 :aria-invalid="urlError ? 'true' : undefined" aria-describedby="url-error" @blur="urlTouched = true">
          <span id="url-error" class="field-err" aria-live="polite">{{ urlError }}</span>
        </label>
        <label class="field wide">
          <span>{{ editing ? L.nameEdit : L.name }}</span>
          <input v-model="form.name" type="text" class="input" :placeholder="L.namePlaceholder">
        </label>
        <IconField
          v-model="form.icon_url" v-model:found="form.icon_found" :page-url="form.url" :auto="!editing"
          :stored="iconSrc" :note="iconHint" class="wide"
        />
        <label class="check wide home">
          <input v-model="form.is_home" type="checkbox">
          <span><strong>{{ L.home }}</strong><span class="help">{{ L.homeHelp }}</span></span>
        </label>
        <label class="field">
          <span>{{ L.frequency }}</span>
          <input v-model.number="form.interval_seconds" type="number" min="5" max="86400" step="1" inputmode="numeric" class="input" required>
          <span class="help">{{ L.frequencyHelp }}</span>
        </label>
      </section>

      <details class="advanced" :open="advanced" @toggle="advanced = ($event.target as HTMLDetailsElement).open">
        <summary>
          <span class="adv-title">{{ L.advanced }}</span>
          <span class="adv-sum muted">{{ advancedSummary }}</span>
        </summary>
        <div class="adv-body">
          <section class="grp">
            <h2 class="section-title wide">{{ L.request }}</h2>
            <label v-if="!editing" class="field">
              <span>{{ L.method }}</span>
              <select v-model="form.method" class="input">
                <option v-for="x in METHODS" :key="x">{{ x }}</option>
              </select>
            </label>
            <label class="field">
              <span>{{ L.timeout }}</span>
              <input v-model="form.timeout_seconds" type="number" min="1" max="300" class="input" required>
            </label>

            <div class="field wide">
              <span>{{ L.headers }}</span>
              <HeadersEditor v-model="form.headers" />
              <label class="check sub">
                <input v-model="form.browser_headers" type="checkbox">
                <span>{{ L.browserHeaders }}<span class="help">{{ L.browserHeadersHelp }}</span></span>
              </label>
            </div>

            <template v-if="hasBody">
              <label class="field">
                <span>{{ L.bodyType }}</span>
                <select v-model="form.body_type" class="input">
                  <option value="">{{ L.bodyNone }}</option>
                  <option v-for="(label, k) in L.bodyTypes" :key="k" :value="k">{{ label }}</option>
                </select>
              </label>
              <label class="field wide">
                <span>{{ L.body }}</span>
                <textarea v-model="form.body" class="input mono" rows="5" spellcheck="false" autocomplete="off" />
                <span class="help">{{ L.bodyHelp }}</span>
              </label>
            </template>

            <label class="field wide">
              <span>{{ L.credential }}</span>
              <select v-model="form.credential_id" class="input">
                <option :value="null">{{ L.credentialNone }}</option>
                <option v-for="c in credentials" :key="c.id" :value="c.id">{{ c.name }} ({{ adminLabels.credentials.kindShort[c.kind] }})</option>
              </select>
              <span class="help">{{ L.credentialHelp }}</span>
            </label>
          </section>

          <section class="grp">
            <h2 class="section-title wide">{{ L.connection }}</h2>
            <label class="field">
              <span>{{ L.targetIp }}</span>
              <input v-model="form.target_ip" type="text" class="input mono" :placeholder="L.targetIpPlaceholder" autocomplete="off" spellcheck="false">
            </label>
            <label class="field">
              <span>{{ L.ipVersion }}</span>
              <select v-model="form.ip_version" class="input">
                <option value="">{{ L.ipAuto }}</option>
                <option value="4">IPv4</option>
                <option value="6">IPv6</option>
              </select>
            </label>
            <p class="help wide">{{ L.targetIpHelp }}</p>
            <label class="check wide home">
              <input v-model="form.insecure_tls" type="checkbox">
              <span>{{ L.insecureTls }}<span class="help">{{ L.insecureTlsHelp }}</span></span>
            </label>
          </section>

          <section class="grp">
            <h2 class="section-title wide">{{ L.expected }}</h2>
            <label v-if="!editing" class="field">
              <span>{{ L.status }}</span>
              <input v-model="form.expected_status" type="text" class="input" :placeholder="L.statusPlaceholder" autocomplete="off" spellcheck="false">
            </label>
            <p v-if="!editing" class="help wide">{{ L.statusHelp }}</p>
            <label class="field wide">
              <span>{{ L.text }}</span>
              <input v-model="form.expected_body" type="text" class="input" :placeholder="L.textPlaceholder">
            </label>
            <label class="field wide">
              <span>{{ L.notText }}</span>
              <input v-model="form.body_not_contains" type="text" class="input" :placeholder="L.textPlaceholder">
              <span class="help">{{ L.notTextHelp }}</span>
            </label>
            <label class="field wide">
              <span>{{ L.regex }}</span>
              <input v-model="form.body_regex" type="text" class="input mono" :placeholder="L.textPlaceholder" autocomplete="off" spellcheck="false">
              <span class="help">{{ L.regexHelp }}</span>
            </label>
            <label class="field wide">
              <span>{{ L.jsonChecks }}</span>
              <textarea v-model="form.json_checks" class="input mono" rows="3" spellcheck="false" autocomplete="off" />
              <span class="help">{{ L.jsonChecksHelp }}</span>
            </label>
            <label class="field wide">
              <span>{{ L.respHeaders }}</span>
              <textarea v-model="form.expected_headers" class="input mono" rows="2" spellcheck="false" autocomplete="off" />
              <span class="help">{{ L.respHeadersHelp }}</span>
            </label>
            <label class="check wide">
              <input v-model="form.follow_redirects" type="checkbox"> {{ L.redirects }}
            </label>
          </section>

          <section class="grp one">
            <h2 class="section-title">{{ L.alerts }}</h2>
            <AlertFields :form="form.alert" />
          </section>
        </div>
      </details>

      <p v-if="error" class="err" role="alert">{{ error }}</p>

      <div class="actions">
        <button type="submit" class="btn primary" :disabled="saving">
          {{ editing ? (saving ? L.saving : L.save) : (saving ? L.adding : L.add) }}
        </button>
        <button type="button" class="btn" :disabled="testing || !form.url" @click="test">{{ testing ? L.testing : L.test }}</button>
      </div>
    </form>

    <section v-if="result" class="result" aria-live="polite">
      <h2 class="section-title">{{ L.testResult }}</h2>
      <p class="verdict" :class="result.success ? 'ok' : 'ko'">
        {{ result.success ? `Réponse ${result.status_code} en ${fmtMs(result.total_ms)}.` : result.error }}
      </p>
      <dl v-if="result.status_code" class="rows">
        <template v-for="r in rows" :key="r.key">
          <dt>{{ r.label }}</dt><dd class="num" :class="{ slow: r.slow }">{{ fmtMs(r.value) }}</dd>
        </template>
        <dt>Total</dt><dd class="num" :class="{ slow: totalSlow }">{{ fmtMs(result.total_ms) }}</dd>
        <dt>Taille</dt><dd class="num">{{ fmtBytes(result.size_bytes) }}</dd>
        <template v-if="result.ip"><dt>Adresse IP</dt><dd>{{ result.ip }}</dd></template>
        <template v-if="result.dns_server"><dt>Serveur DNS</dt><dd>{{ dnsLabel(result.dns_server) }}</dd></template>
      </dl>
    </section>
  </div>
</template>

<style scoped>
.form { display: grid; gap: 40px; max-width: 760px; }
.grp { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px 20px; align-content: start; }
.grp.one { display: block; }
.grp.one .section-title { margin-bottom: 16px; }
.wide { grid-column: 1 / -1; }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); }
.fixed { margin: 0; padding: 9px 12px; color: var(--ink); background: var(--surface); border: 1px dashed var(--line); border-radius: var(--radius); overflow-wrap: anywhere; font-size: var(--step-0); }
.check { display: flex; align-items: center; gap: 8px; }
.check.sub { align-items: flex-start; margin-top: 8px; }
.check.sub input { margin-top: 4px; }
.help { display: block; margin: 0; font-size: var(--step--1); color: var(--ink-2); max-width: 70ch; }
.grp > p.help { margin-top: -8px; }
.mono { font-family: var(--font-mono); font-size: var(--step--1); }
textarea.input { resize: vertical; min-height: 4.5em; }
.home { align-items: flex-start; }
.home input { margin-top: 4px; }
.home .help { display: block; margin-top: 2px; font-size: var(--step--1); color: var(--ink-2); max-width: 70ch; }
.field-err { min-height: 0; color: var(--down); font-weight: 600; }
.field-err:empty { display: none; }
.input[aria-invalid='true'] { border-color: var(--down); }
.advanced { border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); }
.advanced summary { display: grid; gap: 2px; padding: 14px 18px 14px 40px; cursor: pointer; list-style: none; position: relative; }
.advanced summary::-webkit-details-marker { display: none; }
.advanced summary::before {
  content: ''; position: absolute; left: 18px; top: 20px; width: 7px; height: 7px;
  border-right: 2px solid var(--ink-2); border-bottom: 2px solid var(--ink-2); transform: rotate(-45deg); transition: transform 150ms;
}
.advanced[open] summary::before { transform: rotate(45deg); }
.advanced summary:hover .adv-title { color: var(--ink); text-decoration: underline; text-underline-offset: 3px; }
.adv-title { font-weight: 600; color: var(--ink); }
.adv-sum { font-size: var(--step--1); }
.adv-body { display: grid; gap: 40px; padding: 8px 18px 24px; border-top: 1px solid var(--line-soft); }
.actions { display: flex; gap: 12px; flex-wrap: wrap; }
.err { margin: 0; color: var(--down); font-weight: 600; overflow-wrap: anywhere; }
.result { margin-top: 48px; max-width: 760px; }
.verdict { font-size: var(--step-1); font-weight: 600; margin: 8px 0 16px; overflow-wrap: anywhere; }
.verdict.ok { color: var(--up); }
.verdict.ko { color: var(--down); }
.rows { display: grid; grid-template-columns: max-content 1fr; gap: 6px 24px; margin: 0; }
.rows dt { color: var(--ink-2); }
.rows dd { margin: 0; }
.slow { color: var(--degraded); font-weight: 600; }
@media (max-width: 720px) { .grp { grid-template-columns: 1fr; } }
</style>
