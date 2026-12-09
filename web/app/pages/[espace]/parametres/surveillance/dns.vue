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
// Serveurs de secours : seulement si le principal ne répond pas (jamais pour un nom qui n'existe pas).
const SPARES = [{ value: '', label: 'Aucun' }, ...CHOICES] as const
const spares = reactive([{ choice: '', custom: '' }, { choice: '', custom: '' }])
const KNOWN = ['cloudflare', 'google', 'systeme']
function load(d: DnsSettings) {
  const [first = 'systeme', ...rest] = d.value.split(',').map(v => v.trim())
  choice.value = KNOWN.includes(first) ? first : 'custom'
  custom.value = KNOWN.includes(first) ? '' : first
  spares.forEach((sp, i) => {
    const v = rest[i] ?? ''
    sp.choice = !v ? '' : KNOWN.includes(v) ? v : 'custom'
    sp.custom = !v || KNOWN.includes(v) ? '' : v
  })
}
watch(data, (d) => { if (d) load(d) }, { immediate: true })

const wanted = computed(() => [
  choice.value === 'custom' ? custom.value.trim() : choice.value,
  ...spares.map(sp => sp.choice === 'custom' ? sp.custom.trim() : sp.choice).filter(Boolean),
].join(','))
const dirty = computed(() => !!data.value && wanted.value !== data.value.value)
const label = (v: string) => CHOICES.find(c => c.value === v)?.label ?? v
const servers = computed(() => (data.value?.value ?? '').split(',').map(v => v.trim()).filter(Boolean))
const addresses = computed(() => (data.value?.address ?? '').split(',').filter(Boolean))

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
          <div class="sp-row"><span class="sp-label">Principal</span><span class="sp-value">{{ label(servers[0] ?? 'systeme') }}<span v-if="addresses[0] && addresses[0] !== 'systeme'" class="muted addr">({{ addresses[0] }})</span></span></div>
          <div v-for="(sv, i) in servers.slice(1)" :key="i" class="sp-row"><span class="sp-label">Secours {{ i + 1 }}</span><span class="sp-value">{{ label(sv) }}<span v-if="addresses[i + 1] && addresses[i + 1] !== 'systeme'" class="muted addr">({{ addresses[i + 1] }})</span></span></div>
          <div class="sp-row"><span class="sp-label">Origine</span><span class="sp-value"><span class="sp-tag">{{ data.source === 'interface' ? S.fromUi : S.fromEnv }}</span></span></div>
          <div v-if="data.source === 'interface'" class="sp-row"><span class="sp-label">DNS_SERVER du .env</span><span class="sp-value">{{ data.env || 'non défini' }}</span></div>
        </div>
      </div>

      <form class="sp-card" @submit.prevent="send(wanted)">
        <div class="sp-card-head">Serveur principal</div>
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
        <div class="sp-card-head sub">Serveurs de secours <span class="muted">· seulement si le principal ne répond pas</span></div>
        <div class="sp-card-body">
          <template v-for="(sp, i) in spares" :key="i">
            <div class="sp-row">
              <label class="sp-label" :for="`dns-sp-${i}`">Secours {{ i + 1 }}</label>
              <div class="sp-value">
                <select :id="`dns-sp-${i}`" v-model="sp.choice" class="input">
                  <option v-for="c in SPARES" :key="c.value" :value="c.value">{{ c.label }}{{ 'note' in c ? ` · ${c.note}` : '' }}</option>
                </select>
              </div>
            </div>
            <div v-if="sp.choice === 'custom'" class="sp-row">
              <label class="sp-label" :for="`dns-sp-ip-${i}`">Adresse</label>
              <div class="sp-value"><input :id="`dns-sp-ip-${i}`" v-model="sp.custom" class="input" placeholder="10.0.0.54" autocomplete="off" spellcheck="false" required></div>
            </div>
          </template>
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
.sub { border-top: 1px solid var(--line); border-radius: 0; font-weight: 600; }
.sub .muted { font-weight: 400; margin-left: 6px; }
</style>
