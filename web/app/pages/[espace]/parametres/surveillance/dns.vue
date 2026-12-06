<script setup lang="ts">
// Serveur DNS de toutes les mesures. Choisi ici, il l'emporte sur DNS_SERVER du .env ; « Revenir au .env » le retire.
import type { DnsSettings } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Résolution DNS · ${S.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data, error } = useAdminData<DnsSettings>('settings/dns')

const CHOICES = [
  { value: 'cloudflare', label: 'Cloudflare', note: '1.1.1.1' },
  { value: 'google', label: 'Google', note: '8.8.8.8' },
  { value: 'systeme', label: 'DNS de la machine', note: 'noms internes compris' },
  { value: 'custom', label: 'Adresse IP', note: 'un serveur DNS précis' },
] as const
const choice = ref<string>('cloudflare')
const custom = ref('')
function load(d: DnsSettings) {
  const known = ['cloudflare', 'google', 'systeme'].includes(d.value)
  choice.value = known ? d.value : 'custom'
  custom.value = known ? '' : d.value
}
watch(data, (d) => { if (d) load(d) }, { immediate: true })

const wanted = computed(() => choice.value === 'custom' ? custom.value.trim() : choice.value)
const dirty = computed(() => !!data.value && wanted.value !== data.value.value)
const label = (v: string) => CHOICES.find(c => c.value === v)?.label ?? v

const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function send(value: string) {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    data.value = await api<DnsSettings>('settings/dns', { method: 'PUT', body: { value } })
    load(data.value)
    message.value = S.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <SettingsPanel title="Résolution DNS" intro="Le serveur DNS interrogé par les mesures, le bouton « Tester » et la recherche d'icônes." :help="settingsHelp.dns">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!data" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">En vigueur</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Serveur</span><span class="sp-value">{{ label(data.value) }}<span v-if="data.address" class="muted addr">({{ data.address }})</span></span></div>
          <div class="sp-row"><span class="sp-label">Origine</span><span class="sp-value"><span class="sp-tag">{{ data.source === 'interface' ? S.fromUi : S.fromEnv }}</span></span></div>
          <div v-if="data.source === 'interface'" class="sp-row"><span class="sp-label">DNS_SERVER du .env</span><span class="sp-value">{{ data.env || 'non défini' }}</span></div>
        </div>
      </div>

      <form class="sp-card" @submit.prevent="send(wanted)">
        <div class="sp-card-head">Choisir un serveur</div>
        <div class="sp-card-body">
          <label v-for="c in CHOICES" :key="c.value" class="sp-row pick">
            <input v-model="choice" type="radio" name="dns" :value="c.value">
            <span class="sp-value">{{ c.label }} <span class="muted">· {{ c.note }}</span></span>
          </label>
          <div v-if="choice === 'custom'" class="sp-row">
            <label class="sp-label" for="dns-ip">Adresse</label>
            <div class="sp-value"><input id="dns-ip" v-model="custom" class="input" placeholder="10.0.0.53" autocomplete="off" spellcheck="false" required></div>
          </div>
        </div>
        <div class="sp-actions">
          <button type="submit" class="btn primary" :disabled="saving || !dirty">{{ saving ? S.saving : S.save }}</button>
          <button v-if="data.source === 'interface'" type="button" class="btn" :disabled="saving" @click="send('')">Revenir au .env</button>
          <p v-if="message" class="sp-msg" :class="failed ? 'sp-bad' : 'sp-ok'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
        </div>
      </form>
    </template>
  </SettingsPanel>
</template>

<style scoped>
.addr { margin-left: 6px; }
.pick { grid-template-columns: auto minmax(0, 1fr); cursor: pointer; }
.pick input { margin: 0; }
</style>
