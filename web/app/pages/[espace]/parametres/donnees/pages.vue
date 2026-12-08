<script setup lang="ts">
// Pages gardées : combien de temps la page d'une requête réussie est conservée, et la place que les pages prennent.
import type { TraceSettings } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Pages gardées · ${S.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data, error } = useAdminData<TraceSettings>('settings/traces')

const hours = ref(48)
watch(data, (d) => { if (d) hours.value = d.keep_hours }, { immediate: true })
const dirty = computed(() => !!data.value && Number(hours.value) !== data.value.keep_hours)

const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function save() {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    data.value = await api<TraceSettings>('settings/traces', { method: 'PUT', body: { keep_hours: Number(hours.value) } })
    message.value = S.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}
const n = (v: number) => v.toLocaleString('fr-FR')
</script>

<template>
  <SettingsPanel title="Pages gardées" intro="La page que le serveur a répondu, gardée pour voir après coup une erreur ou une maintenance." :help="settingsHelp.pages">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!data" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">Place prise</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Pages gardées</span><span class="sp-value">{{ n(data.count) }} <span class="muted">(estimation)</span></span></div>
          <div class="sp-row"><span class="sp-label">Taille sur le disque</span><span class="sp-value">{{ fmtBytes(data.bytes) }}</span></div>
        </div>
      </div>

      <form class="sp-card" @submit.prevent="save">
        <div class="sp-card-head">Conservation</div>
        <div class="sp-card-body">
          <div class="sp-row">
            <label class="sp-label" for="keep">Requêtes réussies</label>
            <div class="sp-value">
              <input id="keep" v-model.number="hours" type="number" min="1" :max="data.max_hours" step="1" class="input short" required> heures
              <span class="sp-note">Par défaut {{ data.default_hours }} heures. Au plus {{ data.max_hours }} heures (30 jours).</span>
            </div>
          </div>
          <div class="sp-row"><span class="sp-label">Requêtes en échec</span><span class="sp-value">Autant que leur mesure<span class="sp-note">30 jours : la page d'une panne reste consultable avec elle.</span></span></div>
        </div>
        <div class="sp-actions">
          <button type="submit" class="btn primary" :disabled="saving || !dirty">{{ saving ? S.saving : S.save }}</button>
          <p v-if="message" class="sp-msg" :class="failed ? 'sp-bad' : 'sp-ok'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
        </div>
      </form>
    </template>
  </SettingsPanel>
</template>
