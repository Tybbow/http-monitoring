<script setup lang="ts">
// Envoi des mails : l'état de la configuration (lecture seule, elle vient du .env) et le mail de test.
import type { MailSettings } from '~/utils/types'

const S = settingsLabels
const L = adminLabels.mail
useHead({ title: `Envoi des mails · ${S.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data: settings, error } = useAdminData<MailSettings>('settings/mail')
const security = computed(() => settings.value?.port === 465 ? 'SSL dès la connexion' : 'STARTTLS')

const testTo = ref('')
const testing = ref(false)
const testMsg = ref('')
const testFailed = ref(false)
async function sendTest() {
  testing.value = true
  testMsg.value = ''
  testFailed.value = false
  try {
    const r = await api<{ to: string }>('settings/mail/test', { method: 'POST', body: { to: testTo.value.trim() } })
    testMsg.value = L.testDone(r.to)
  } catch (e) {
    testFailed.value = true
    testMsg.value = apiError(e)
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <SettingsPanel title="Envoi des mails" :intro="L.intro" :help="settingsHelp.mail">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!settings" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">Configuration <span class="sp-tag">{{ S.fromEnv }}</span></div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">{{ L.sending }}</span><span class="sp-value" :class="settings.configured ? 'sp-ok' : 'sp-warn'">{{ settings.configured ? L.on : L.off }}</span></div>
          <template v-if="settings.configured">
            <div class="sp-row"><span class="sp-label">{{ L.server }}</span><span class="sp-value">{{ settings.host }}, port {{ settings.port }} ({{ security }})</span></div>
            <div class="sp-row"><span class="sp-label">{{ L.sender }}</span><span class="sp-value">{{ settings.from_name }} &lt;{{ settings.from }}&gt;</span></div>
            <div class="sp-row"><span class="sp-label">{{ L.login }}</span><span class="sp-value">{{ settings.user_set ? L.loginSet : L.loginNone }}</span></div>
          </template>
          <div class="sp-row"><span class="sp-label">{{ L.publicUrl }}</span><span class="sp-value">{{ settings.public_url || L.notSet }}<span class="sp-note">{{ L.publicUrlNote }}</span></span></div>
          <div class="sp-row"><span class="sp-label">{{ L.timezone }}</span><span class="sp-value">{{ settings.timezone }}<span class="sp-note">{{ L.timezoneNote }}</span></span></div>
        </div>
      </div>

      <div v-if="!settings.configured" class="sp-card">
        <div class="sp-card-head">Activer les mails</div>
        <div class="sp-card-body pad howto">
          <p>{{ L.howto }}</p>
          <pre><code>SMTP_HOST=ssl0.ovh.net
SMTP_PORT=465
SMTP_USER=notification@exemple.com
SMTP_PASSWORD=mot-de-passe-de-la-boite
SMTP_FROM="ntwrkperf &lt;notification@exemple.com&gt;"
PUBLIC_URL=https://monitoring.exemple.com</code></pre>
          <p>{{ L.howtoEnd }} <code>docker compose up -d api checker</code>.</p>
        </div>
      </div>

      <form v-else class="sp-card" @submit.prevent="sendTest">
        <div class="sp-card-head">{{ L.test }}</div>
        <div class="sp-card-body">
          <div class="sp-row">
            <label class="sp-label" for="test-to">Destinataire</label>
            <div class="sp-value"><input id="test-to" v-model="testTo" type="email" class="input" required placeholder="prenom.nom@entreprise.fr"></div>
          </div>
        </div>
        <div class="sp-actions">
          <button type="submit" class="btn" :disabled="testing || !testTo.trim()">{{ testing ? L.testSending : L.testSend }}</button>
          <p v-if="testMsg" class="sp-msg" :class="testFailed ? 'sp-bad' : ''" role="status">{{ testMsg }}</p>
        </div>
      </form>
    </template>
  </SettingsPanel>
</template>

<style scoped>
.howto p { margin: 0 0 12px; }
.howto pre { overflow-x: auto; margin: 0 0 12px; padding: 14px 16px; background: var(--paper); border: 1px solid var(--line); border-radius: var(--radius); }
</style>
