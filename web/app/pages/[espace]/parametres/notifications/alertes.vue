<script setup lang="ts">
// Alertes : les réglages communs à toutes les URL (certificats, sensibilité des lenteurs). Les cases Panne et Lenteur
// de chaque URL sont dans la liste des URL.
import type { AlertSettings } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Alertes · ${S.title} · Administration · ntwrkperf` })

const route = useRoute()
const root = computed(() => `/${String(route.params.espace)}`)
const { api } = useAdmin()
const { data, error } = useAdminData<AlertSettings>('settings/alerts')

const form = reactive({ cert_alerts: true, cert_warn_days: 30, cert_crit_days: 7, baseline_factor: 3, baseline_floor_ms: 300 })
function load(d: AlertSettings) {
  Object.assign(form, { cert_alerts: d.cert_alerts, cert_warn_days: d.cert_warn_days, cert_crit_days: d.cert_crit_days,
    baseline_factor: d.baseline_factor, baseline_floor_ms: d.baseline_floor_ms })
}
watch(data, (d) => { if (d) load(d) }, { immediate: true })
const dirty = computed(() => {
  const d = data.value
  return !!d && (form.cert_alerts !== d.cert_alerts || Number(form.cert_warn_days) !== d.cert_warn_days || Number(form.cert_crit_days) !== d.cert_crit_days
    || Number(form.baseline_factor) !== d.baseline_factor || Number(form.baseline_floor_ms) !== d.baseline_floor_ms)
})
const badDays = computed(() => Number(form.cert_crit_days) >= Number(form.cert_warn_days))
// Un exemple chiffré qui suit les réglages : médiane 200 ms, pointes à 300 ms.
const example = computed(() => {
  const limit = 200 + Math.max(Number(form.baseline_floor_ms) || 0, (Number(form.baseline_factor) || 0) * 100)
  return `Une URL qui répond en 200 ms d'habitude, avec des pointes à 300 ms, est lente au-delà de ${limit} ms.`
})

const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function run(call: () => Promise<AlertSettings>) {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    data.value = await call()
    load(data.value)
    message.value = S.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}
const save = () => run(() => api<AlertSettings>('settings/alerts', {
  method: 'PUT',
  body: { cert_alerts: form.cert_alerts, cert_warn_days: Number(form.cert_warn_days), cert_crit_days: Number(form.cert_crit_days),
    baseline_factor: Number(form.baseline_factor), baseline_floor_ms: Number(form.baseline_floor_ms) },
}))
const reset = () => run(() => api<AlertSettings>('settings/alerts', { method: 'DELETE' }))
</script>

<template>
  <SettingsPanel title="Alertes" intro="Ce qui déclenche une alerte en plus des pannes. Les cases Panne et Lenteur de chaque URL se règlent dans la liste des URL." :help="settingsHelp.alertes">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!data" />
    <form v-else class="forms" @submit.prevent="save">
      <div class="sp-card">
        <div class="sp-card-head">Lenteurs <NuxtLink :to="`${root}/urls`" class="link">Choisir les URL</NuxtLink></div>
        <div class="sp-card-body">
          <div class="sp-row">
            <label class="sp-label" for="al-factor">Sensibilité</label>
            <div class="sp-value">
              <input id="al-factor" v-model.number="form.baseline_factor" type="number" min="1" max="20" step="0.5" class="input short" required>
              <span class="sp-note">Écarts habituels au-dessus de la médiane avant de parler de lenteur. Plus c'est grand, moins on est alerté. Par défaut 3.</span>
            </div>
          </div>
          <div class="sp-row">
            <label class="sp-label" for="al-floor">Écart minimal</label>
            <div class="sp-value">
              <input id="al-floor" v-model.number="form.baseline_floor_ms" type="number" min="0" max="600000" step="50" class="input short" required> ms
              <span class="sp-note">{{ example }}</span>
            </div>
          </div>
          <div class="sp-row"><span class="sp-label">Temps habituel</span><span class="sp-value"><span class="sp-note first">Calculé tout seul, chaque heure, pour chaque URL qui alerte sur les lenteurs : médiane et écart de ses 7 derniers jours. Sans alerte avant 24 h de mesures. Un seuil Total réglé sur l'URL le remplace.</span></span></div>
        </div>
      </div>

      <div class="sp-card">
        <div class="sp-card-head">Certificats</div>
        <div class="sp-card-body">
          <div class="sp-row">
            <span class="sp-label">Alerte d'expiration</span>
            <div class="sp-value">
              <label class="check"><input v-model="form.cert_alerts" type="checkbox"> Prévenir quand un certificat approche de sa fin</label>
              <span class="sp-note">Pour les URL dont les alertes de panne sont activées. Une alerte au seuil orange, une au seuil rouge, puis plus rien jusqu'au renouvellement.</span>
            </div>
          </div>
          <div class="sp-row">
            <label class="sp-label" for="al-warn">Orange</label>
            <div class="sp-value"><input id="al-warn" v-model.number="form.cert_warn_days" type="number" min="2" max="365" step="1" class="input short" required> jours restants<span class="sp-note">Par défaut 30. Aussi la couleur de la date dans l'interface.</span></div>
          </div>
          <div class="sp-row">
            <label class="sp-label" for="al-crit">Rouge (urgent)</label>
            <div class="sp-value"><input id="al-crit" v-model.number="form.cert_crit_days" type="number" min="1" max="364" step="1" class="input short" required> jours restants<span class="sp-note">Par défaut 7. Doit être plus petit que le seuil orange.</span></div>
          </div>
        </div>
      </div>

      <div class="sp-actions bar">
        <button type="submit" class="btn primary" :disabled="saving || !dirty || badDays">{{ saving ? S.saving : S.save }}</button>
        <button v-if="data.stored" type="button" class="btn" :disabled="saving" @click="reset">{{ S.reset }}</button>
        <p v-if="badDays" class="sp-msg sp-bad" role="alert">Le seuil rouge doit être plus petit que le seuil orange.</p>
        <p v-else-if="message" class="sp-msg" :class="failed ? 'sp-bad' : 'sp-ok'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
      </div>
    </form>
  </SettingsPanel>
</template>

<style scoped>
.forms { display: grid; gap: 28px; }
.link { font-weight: 400; font-size: var(--step--1); }
.check { display: inline-flex; align-items: center; gap: 8px; cursor: pointer; }
.sp-note.first { margin-top: 0; }
.bar { border-top: 0; padding: 0; }
</style>
