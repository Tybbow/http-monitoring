<script setup lang="ts">
// Valeurs proposées à l'ajout d'une URL : la requête d'un côté, les alertes de l'autre.
import type { MonitorDefaults } from '~/utils/types'

const S = settingsLabels
const L = adminLabels.form
useHead({ title: `Valeurs par défaut · ${S.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data, error } = useAdminData<MonitorDefaults>('settings/defaults')

const tab = ref<'request' | 'alerts'>('request')
const form = reactive({
  interval_seconds: 300, timeout_seconds: 10, follow_redirects: false, browser_headers: true,
  alert: alertFormFrom(),
})
function load(d: MonitorDefaults) {
  form.interval_seconds = d.interval_seconds
  form.timeout_seconds = d.timeout_seconds
  form.follow_redirects = d.follow_redirects
  form.browser_headers = d.browser_headers
  form.alert = alertFormFrom(d)
}
watch(data, (d) => { if (d) load(d) }, { immediate: true })

const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function run(fn: () => Promise<MonitorDefaults>) {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    const d = await fn()
    data.value = d
    load(d)
    message.value = S.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}
const save = () => run(() => api<MonitorDefaults>('settings/defaults', {
  method: 'PUT',
  body: {
    interval_seconds: Number(form.interval_seconds), timeout_seconds: Number(form.timeout_seconds),
    follow_redirects: form.follow_redirects, browser_headers: form.browser_headers, ...alertPayload(form.alert),
  },
}))
const reset = () => run(() => api<MonitorDefaults>('settings/defaults', { method: 'DELETE' }))
</script>

<template>
  <SettingsPanel title="Valeurs par défaut des URL" intro="Ce que propose le formulaire d'ajout d'une URL. Les URL déjà créées ne changent pas." :help="settingsHelp['valeurs-par-defaut']">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!data" />
    <form v-else @submit.prevent="save">
      <div class="sp-tabs" role="tablist">
        <button type="button" role="tab" :aria-selected="tab === 'request'" @click="tab = 'request'">Requête</button>
        <button type="button" role="tab" :aria-selected="tab === 'alerts'" @click="tab = 'alerts'">Alertes</button>
      </div>
      <div class="sp-card flat">
        <div v-show="tab === 'request'" class="sp-card-body">
          <div class="sp-row">
            <label class="sp-label" for="d-int">{{ L.frequency }}</label>
            <div class="sp-value"><input id="d-int" v-model.number="form.interval_seconds" type="number" min="5" max="86400" step="1" class="input short" required></div>
          </div>
          <div class="sp-row">
            <label class="sp-label" for="d-to">{{ L.timeout }}</label>
            <div class="sp-value"><input id="d-to" v-model.number="form.timeout_seconds" type="number" min="1" max="300" class="input short" required></div>
          </div>
          <div class="sp-row">
            <span class="sp-label">{{ L.redirects }}</span>
            <label class="sp-value"><input v-model="form.follow_redirects" type="checkbox"> Activé</label>
          </div>
          <div class="sp-row">
            <span class="sp-label">En-têtes de navigateur</span>
            <label class="sp-value"><input v-model="form.browser_headers" type="checkbox"> Envoyés</label>
          </div>
        </div>
        <div v-show="tab === 'alerts'" class="sp-card-body pad">
          <AlertFields :form="form.alert" />
        </div>
        <div class="sp-actions">
          <button type="submit" class="btn primary" :disabled="saving">{{ saving ? S.saving : S.save }}</button>
          <button v-if="data.stored" type="button" class="btn" :disabled="saving" @click="reset">{{ S.reset }}</button>
          <span v-else class="sp-tag">Valeurs d'origine</span>
          <p v-if="message" class="sp-msg" :class="failed ? 'sp-bad' : 'sp-ok'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
        </div>
      </div>
    </form>
  </SettingsPanel>
</template>

<style scoped>
.flat { border-top: 0; border-radius: 0 0 var(--radius) var(--radius); }
</style>
