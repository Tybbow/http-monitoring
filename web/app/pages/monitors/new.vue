<script setup lang="ts">
import type { Check, Monitor } from '~/utils/types'

const route = useRoute()
useHead({ title: 'Ajouter une URL · Monitoring' })

const METHODS = ['GET', 'POST']

const form = reactive({
  url: typeof route.query.url === 'string' ? route.query.url : '',
  name: '',
  icon_url: '',
  icon_found: false, // adresse venue de la recherche automatique et non d'une saisie
  method: 'GET',
  interval_seconds: 300,
  timeout_seconds: 10,
  expected_status: '' as string | number,
  expected_body: '',
  follow_redirects: false, // décoché par défaut : une redirection inattendue (page de connexion…) se voit au lieu d'être suivie
  alert: alertFormFrom(),
})

const payload = () => ({
  url: form.url.trim(),
  name: form.name.trim(),
  icon_url: form.icon_found ? '' : form.icon_url.trim(), // trouvée : le serveur refait la recherche à l'ajout
  method: form.method,
  interval_seconds: Number(form.interval_seconds),
  timeout_seconds: Number(form.timeout_seconds),
  expected_status: form.expected_status === '' ? 0 : Number(form.expected_status),
  expected_body: form.expected_body,
  follow_redirects: form.follow_redirects,
  ...alertPayload(form.alert),
})

// Adresse vérifiée à la sortie du champ, pour signaler l'erreur sous le champ plutôt qu'au clic.
const urlTouched = ref(false)
const urlError = computed(() => {
  const v = form.url.trim()
  if (!urlTouched.value || !v) return ''
  try {
    const u = new URL(v)
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return 'L\'adresse doit commencer par http:// ou https://.'
    if (!u.hostname) return 'Il manque le nom du site après http(s)://.'
    return ''
  } catch {
    return 'Adresse incomplète : écrivez-la en entier, par exemple https://exemple.fr/page.'
  }
})

// Réglages avancés repliés : le résumé dit ce qui s'appliquera si on ne les ouvre pas.
const advanced = ref(false)
const advancedSummary = computed(() => {
  const bits = [form.method, `délai ${form.timeout_seconds} s`, form.expected_status ? `code ${form.expected_status}` : 'code 2xx ou 3xx']
  if (form.expected_body.trim()) bits.push('texte attendu')
  if (form.follow_redirects) bits.push('redirections suivies')
  bits.push(form.alert.alert_enabled ? `incident après ${form.alert.failure_threshold} échecs de suite` : 'alertes désactivées')
  return bits.join(', ')
})

const error = ref('')
const testing = ref(false)
const saving = ref(false)
const result = ref<Check | null>(null)

async function test() {
  error.value = ''
  testing.value = true
  try {
    result.value = await $fetch<Check>('/api/probe', { method: 'POST', body: payload() })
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
    const m = await $fetch<Monitor>('/api/monitors', { method: 'POST', body: payload() })
    await navigateTo({ path: `/monitors/${m.id}`, query: route.query.range ? { range: route.query.range } : {} })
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
    <nav class="crumbs" aria-label="Fil d'Ariane">
      <NuxtLink :to="{ path: '/', query: route.query.range ? { range: route.query.range } : {} }">Domaines</NuxtLink>
    </nav>
    <h1 class="headline">Ajouter une URL</h1>
    <p class="muted intro">Le domaine est créé automatiquement. La première vérification a lieu dans les secondes qui suivent.</p>

    <form class="form" @submit.prevent="save" @invalid.capture="advanced = true">
      <section class="grp">
        <label class="field wide">
          <span>URL à surveiller</span>
          <input v-model="form.url" type="url" class="input" placeholder="https://exemple.fr/page" required autofocus
                 :aria-invalid="urlError ? 'true' : undefined" aria-describedby="url-error" @blur="urlTouched = true">
          <span id="url-error" class="field-err" aria-live="polite">{{ urlError }}</span>
        </label>
        <label class="field wide">
          <span>Nom (facultatif)</span>
          <input v-model="form.name" type="text" class="input" placeholder="Par défaut : l'URL">
        </label>
        <IconField v-model="form.icon_url" v-model:found="form.icon_found" :page-url="form.url" auto class="wide" />
        <label class="field">
          <span>Fréquence</span>
          <select v-model.number="form.interval_seconds" class="input">
            <option v-for="i in intervalChoices()" :key="i.value" :value="i.value">{{ i.label }}</option>
          </select>
        </label>
      </section>

      <details class="advanced" :open="advanced" @toggle="advanced = ($event.target as HTMLDetailsElement).open">
        <summary>
          <span class="adv-title">Réglages avancés</span>
          <span class="adv-sum muted">{{ advancedSummary }}</span>
        </summary>
        <div class="adv-body">
          <section class="grp">
            <h2 class="section-title wide">Requête</h2>
            <label class="field">
              <span>Méthode</span>
              <select v-model="form.method" class="input">
                <option v-for="m in METHODS" :key="m">{{ m }}</option>
              </select>
            </label>
            <label class="field">
              <span>Délai maximum (s)</span>
              <input v-model="form.timeout_seconds" type="number" min="1" max="300" class="input" required>
            </label>
          </section>

          <section class="grp">
            <h2 class="section-title wide">Réponse attendue</h2>
            <label class="field">
              <span>Code HTTP</span>
              <input v-model="form.expected_status" type="number" min="100" max="599" class="input" placeholder="2xx ou 3xx">
            </label>
            <label class="field wide">
              <span>Texte présent dans la réponse</span>
              <input v-model="form.expected_body" type="text" class="input" placeholder="Aucun">
            </label>
            <label class="check wide">
              <input v-model="form.follow_redirects" type="checkbox"> Suivre les redirections
            </label>
          </section>

          <section class="grp one">
            <h2 class="section-title">Alertes</h2>
            <AlertFields :form="form.alert" />
          </section>
        </div>
      </details>

      <p v-if="error" class="err" role="alert">{{ error }}</p>

      <div class="actions">
        <button type="submit" class="btn primary" :disabled="saving">{{ saving ? 'Ajout…' : 'Ajouter' }}</button>
        <button type="button" class="btn" :disabled="testing || !form.url" @click="test">{{ testing ? 'Test en cours…' : 'Tester sans enregistrer' }}</button>
      </div>
    </form>

    <section v-if="result" class="result" aria-live="polite">
      <h2 class="section-title">Résultat du test</h2>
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
.crumbs { font-size: var(--step--1); color: var(--ink-2); margin-bottom: 8px; }
.intro { margin: 12px 0 32px; max-width: 60ch; }
.form { display: grid; gap: 40px; max-width: 760px; }
.grp { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px 20px; align-content: start; }
.grp.one { display: block; }
.grp.one .section-title { margin-bottom: 16px; }
.wide { grid-column: 1 / -1; }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); }
.check { display: flex; align-items: center; gap: 8px; }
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
