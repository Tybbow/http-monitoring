<script setup lang="ts">
// Base de données : taille et volume des mesures, et la durée de conservation de chaque niveau de précision.
import type { AdminStats, RetentionSettings, TableSize } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Base de données · ${S.title} · Administration · ntwrkperf` })

const { data: st, error } = useAdminData<AdminStats>('admin/stats')
const n = (v: number) => v.toLocaleString('fr-FR')

const { data: tables } = useAdminData<TableSize[]>('admin/tables')
const { api } = useAdmin()
const { data: ret, error: retError } = useAdminData<RetentionSettings>('settings/retention')
const form = reactive({ raw_days: 40, hourly_days: 183, daily_days: 0 })
watch(ret, (r) => { if (r) Object.assign(form, { raw_days: r.raw_days, hourly_days: r.hourly_days, daily_days: r.daily_days }) }, { immediate: true })
const dirty = computed(() => !!ret.value && (Number(form.raw_days) !== ret.value.raw_days
  || Number(form.hourly_days) !== ret.value.hourly_days || Number(form.daily_days) !== ret.value.daily_days))
const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function send(method: 'PUT' | 'DELETE') {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    ret.value = await api<RetentionSettings>('settings/retention', method === 'PUT'
      ? { method, body: { raw_days: Number(form.raw_days), hourly_days: Number(form.hourly_days), daily_days: Number(form.daily_days) } }
      : { method })
    message.value = S.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}
const tiers = [
  { key: 'raw', label: 'Mesures brutes', grain: 'une ligne par requête' },
  { key: 'hourly', label: 'Cumuls d\'une heure', grain: 'une ligne par URL et par heure' },
  { key: 'daily', label: 'Cumuls d\'un jour', grain: 'une ligne par URL et par jour' },
] as const
const since = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('fr-FR') : '—')
</script>

<template>
  <SettingsPanel title="Base de données" intro="Ce que contient PostgreSQL, et combien de temps les mesures sont gardées." :help="settingsHelp.base">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!st" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">Contenu</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Taille de la base</span><span class="sp-value">{{ fmtBytes(st.database_bytes) }}</span></div>
          <div class="sp-row"><span class="sp-label">Mesures enregistrées</span><span class="sp-value">{{ n(st.checks.total) }} <span class="muted">(estimation)</span></span></div>
          <div class="sp-row"><span class="sp-label">Mesures sur 24 h</span><span class="sp-value">{{ n(st.checks.last_24h) }}</span></div>
          <div class="sp-row"><span class="sp-label">Domaines</span><span class="sp-value">{{ n(st.domains) }}</span></div>
          <div class="sp-row"><span class="sp-label">URL</span><span class="sp-value">{{ n(st.monitors.total) }} <span class="muted">({{ n(st.monitors.active) }} actives, {{ n(st.monitors.paused) }} en pause)</span></span></div>
          <div class="sp-row"><span class="sp-label">Incidents</span><span class="sp-value">{{ n(st.incidents.open) }} en cours <span class="muted">· {{ n(st.incidents.last_24h) }} sur 24 h</span></span></div>
        </div>
      </div>
      <p v-if="retError" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
      <LoadingSpinner v-else-if="!ret" />
      <template v-else>
        <form class="sp-card" @submit.prevent="send('PUT')">
          <div class="sp-card-head">Conservation</div>
          <div class="sp-card-body">
            <div class="sp-row">
              <label class="sp-label" for="raw">Mesures brutes</label>
              <div class="sp-value">
                <input id="raw" v-model.number="form.raw_days" type="number" min="2" max="3650" step="1" class="input short" required> jours
                <span class="sp-note">Par défaut {{ ret.defaults.raw_days }} jours. Au moins 2.</span>
              </div>
            </div>
            <div class="sp-row">
              <label class="sp-label" for="hourly">Cumuls d'une heure</label>
              <div class="sp-value">
                <input id="hourly" v-model.number="form.hourly_days" type="number" min="0" max="3650" step="1" class="input short" required> jours
                <span class="sp-note">0 : aucun. Par défaut {{ ret.defaults.hourly_days }} jours (6 mois). Au moins la durée des mesures brutes.</span>
              </div>
            </div>
            <div class="sp-row">
              <label class="sp-label" for="daily">Cumuls d'un jour</label>
              <div class="sp-value">
                <input id="daily" v-model.number="form.daily_days" type="number" min="0" max="36500" step="1" class="input short" required> jours
                <span class="sp-note">0 : sans limite (par défaut). Sinon, au moins la durée des cumuls d'une heure.</span>
              </div>
            </div>
            <div class="sp-row"><span class="sp-label">Incidents</span><span class="sp-value">Conservés</span></div>
          </div>
          <div class="sp-actions">
            <button type="submit" class="btn primary" :disabled="saving || !dirty">{{ saving ? S.saving : S.save }}</button>
            <button v-if="ret.stored" type="button" class="btn" :disabled="saving" @click="send('DELETE')">Valeurs d'origine</button>
            <p v-if="message" class="sp-msg" :class="failed ? 'sp-bad' : 'sp-ok'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
          </div>
        </form>
      </template>
      <div v-if="tables?.length" class="sp-card">
        <div class="sp-card-head">Tables</div>
        <div class="sp-card-body">
          <div v-for="t in tables" :key="t.name" class="sp-row">
            <span class="sp-label"><code>{{ t.name }}</code></span>
            <span class="sp-value">{{ fmtBytes(t.bytes) }}
              <span class="sp-note">{{ n(t.rows) }} lignes<template v-if="t.partitions"> · {{ n(t.partitions) }} partitions (une par jour)</template></span></span>
          </div>
        </div>
      </div>
      <div v-if="ret && !retError" class="sp-card">
        <div class="sp-card-head">Ce que chaque niveau occupe</div>
        <div class="sp-card-body">
          <div v-for="t in tiers" :key="t.key" class="sp-row">
            <span class="sp-label">{{ t.label }}</span>
            <span class="sp-value">{{ n(ret.usage[t.key].rows) }} lignes · {{ fmtBytes(ret.usage[t.key].bytes) }}
              <span class="sp-note">{{ t.grain }}. Depuis le {{ since(ret.usage[t.key].oldest) }}.</span></span>
          </div>
        </div>
      </div>
    </template>
  </SettingsPanel>
</template>
