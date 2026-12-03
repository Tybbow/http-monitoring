<script setup lang="ts">
// Alertes par mail : état de l'envoi, mail de test, liste des abonnés. (Ancienne page Paramètres du site, désormais
// réservée à l'administration : elle montre des adresses et la configuration du serveur de mail.)
import type { MailSettings, Subscriber } from '~/utils/types'

const L = adminLabels.mail
useHead({ title: `${L.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data: settings, error } = useAdminData<MailSettings>('settings/mail')
const { data: subscribers, refresh } = useAdminData<Subscriber[]>('subscribers')
const { now } = useLiveState()

const security = computed(() => settings.value?.port === 465 ? 'SSL dès la connexion' : 'STARTTLS')

// ---- mail de test ----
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

// ---- abonnés ----
const removing = ref<number | null>(null) // abonné dont on demande la confirmation
const busy = ref(false)
const listError = ref('')
async function remove(id: number) {
  busy.value = true
  listError.value = ''
  try {
    await api(`subscribers/${id}`, { method: 'DELETE' })
    removing.value = null
    await refresh()
  } catch (e) {
    listError.value = apiError(e)
  } finally {
    busy.value = false
  }
}
const domainsOf = (s: Subscriber) => s.all_domains ? L.allDomains : s.domains.map(d => d.name).join(', ') || '—'
</script>

<template>
  <div>
    <header class="head">
      <h1 class="headline">{{ L.title }}</h1>
    </header>

    <p v-if="error" class="err" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!settings" />
    <template v-else>
      <section class="block">
        <h2 class="section-title">{{ L.sending }}</h2>
        <p class="muted intro">{{ L.intro }}</p>

        <dl class="conf">
          <dt>{{ L.sending }}</dt>
          <dd :class="settings.configured ? 'up-t' : 'deg-t'">{{ settings.configured ? L.on : L.off }}</dd>
          <template v-if="settings.configured">
            <dt>{{ L.server }}</dt><dd>{{ settings.host }}, port {{ settings.port }} ({{ security }})</dd>
            <dt>{{ L.sender }}</dt><dd>{{ settings.from_name }} &lt;{{ settings.from }}&gt;</dd>
            <dt>{{ L.login }}</dt><dd>{{ settings.user_set ? L.loginSet : L.loginNone }}</dd>
          </template>
          <dt>{{ L.publicUrl }}</dt>
          <dd>{{ settings.public_url || L.notSet }} <span class="muted">{{ L.publicUrlNote }}</span></dd>
          <dt>{{ L.timezone }}</dt><dd>{{ settings.timezone }} <span class="muted">{{ L.timezoneNote }}</span></dd>
        </dl>

        <div v-if="!settings.configured" class="howto">
          <p>{{ L.howto }}</p>
          <pre><code>SMTP_HOST=ssl0.ovh.net
SMTP_PORT=465
SMTP_USER=notification@exemple.com
SMTP_PASSWORD=mot-de-passe-de-la-boite
SMTP_FROM="ntwrkperf &lt;notification@exemple.com&gt;"
PUBLIC_URL=https://monitoring.exemple.com</code></pre>
          <p>{{ L.howtoEnd }} <code>docker compose up -d api checker</code>.</p>
        </div>

        <form v-else class="test" @submit.prevent="sendTest">
          <label for="test-to" class="lbl">{{ L.test }}</label>
          <div class="row">
            <input id="test-to" v-model="testTo" type="email" class="input" required placeholder="prenom.nom@entreprise.fr">
            <button type="submit" class="btn" :disabled="testing || !testTo.trim()">{{ testing ? L.testSending : L.testSend }}</button>
          </div>
          <p v-if="testMsg" class="msg" :class="testFailed ? 'down-t' : 'muted'" role="status">{{ testMsg }}</p>
        </form>
      </section>

      <section class="block">
        <div class="block-head">
          <h2 class="section-title">{{ L.subscribers }}</h2>
          <span class="muted count">{{ L.addresses(subscribers?.length ?? 0) }}</span>
        </div>
        <p class="muted intro">{{ L.subscribersIntro }}</p>
        <SubscribeForm v-if="settings.configured" all :label="L.subscribeAll" class="all" @done="refresh()" />

        <div v-if="subscribers?.length" class="table-scroll">
          <table class="grid-table subs">
            <thead>
              <tr><th>{{ L.cols.address }}</th><th>{{ L.cols.state }}</th><th>{{ L.cols.domains }}</th><th>{{ L.cols.since }}</th><th /></tr>
            </thead>
            <tbody>
              <tr v-for="s in subscribers" :key="s.id">
                <td class="email">{{ s.email }}</td>
                <td :class="s.confirmed ? 'up-t' : 'deg-t'">{{ s.confirmed ? L.confirmed : L.pending }}</td>
                <td>{{ domainsOf(s) }}</td>
                <td class="muted nowrap"><ClientOnly>{{ fmtAgo(s.created_at, now) }}</ClientOnly></td>
                <td class="r">
                  <span v-if="removing === s.id" class="actions">
                    <button type="button" class="btn danger" :disabled="busy" @click="remove(s.id)">{{ L.removeConfirm }}</button>
                    <button type="button" class="btn" :disabled="busy" @click="removing = null">{{ L.cancel }}</button>
                  </span>
                  <button v-else type="button" class="btn" @click="removing = s.id">{{ L.remove }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="empty">{{ L.none }}</p>
        <p v-if="listError" class="down-t" role="alert">{{ listError }}</p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.head { margin: 0; }
.err { color: var(--down); font-weight: 600; }
.block { margin-top: 40px; }
.block-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px 24px; flex-wrap: wrap; }
.intro { max-width: 62ch; margin: 10px 0 18px; text-wrap: pretty; }
.conf { display: grid; grid-template-columns: max-content 1fr; gap: 8px 20px; margin: 0 0 24px; }
.conf dt { color: var(--ink-2); }
.conf dd { margin: 0; overflow-wrap: anywhere; }
.howto { max-width: 72ch; }
.howto pre { overflow-x: auto; padding: 14px 16px; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); }
.test { display: grid; gap: 6px; max-width: 560px; }
.lbl { font-size: var(--step--1); color: var(--ink-2); }
.row { display: flex; gap: 10px; }
.row .input { flex: 1; min-width: 0; }
.msg { margin: 0; font-size: var(--step--1); }
.all { margin-bottom: 24px; }
.count { font-size: var(--step--1); }
.table-scroll { overflow-x: auto; }
.subs td { vertical-align: middle; }
.email { font-weight: 600; overflow-wrap: anywhere; }
.actions { display: inline-flex; gap: 8px; }
.r { text-align: right; }
.nowrap { white-space: nowrap; }
.up-t { color: var(--up); }
.deg-t { color: var(--degraded); }
.down-t { color: var(--down); }
</style>
