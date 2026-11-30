<script setup lang="ts">
// Paramètres (roue crantée du bandeau). Pour l'instant : les alertes par mail. Le serveur d'envoi se règle dans le
// fichier .env (l'interface n'a pas d'authentification : un mot de passe saisi ici serait lisible par tous).
import type { MailSettings, Subscriber } from '~/utils/types'

useHead({ title: 'Paramètres · Monitoring' })

const { data: settings, error } = useApi<MailSettings>('/api/settings/mail')
const { data: subscribers, refresh } = useApi<Subscriber[]>('/api/subscribers')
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
    const r = await $fetch<{ to: string }>('/api/settings/mail/test', { method: 'POST', body: { to: testTo.value.trim() } })
    testMsg.value = `Mail de test envoyé à ${r.to}. S'il n'arrive pas, regardez dans les indésirables.`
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
    await $fetch(`/api/subscribers/${id}`, { method: 'DELETE' })
    removing.value = null
    await refresh()
  } catch (e) {
    listError.value = apiError(e)
  } finally {
    busy.value = false
  }
}
const domainsOf = (s: Subscriber) => s.all_domains ? 'tous les domaines' : s.domains.map(d => d.name).join(', ') || '—'
</script>

<template>
  <div>
    <header class="head">
      <h1 class="headline">Paramètres</h1>
      <p class="muted">Réglages de l'application. Pour l'instant : les alertes par mail.</p>
    </header>

    <LoadError v-if="error" :error="error" />
    <LoadingSpinner v-else-if="!settings" />
    <template v-else>
      <section class="block">
        <h2 class="section-title">Alertes par mail</h2>
        <p class="muted intro">
          Un mail part quand une URL tombe en panne (après le nombre d'échecs de suite réglé sur chaque URL), puis quand
          elle est rétablie. Les lenteurs n'envoient rien. Les URL d'un même domaine tombées ensemble font un seul mail ;
          si une grande partie des domaines tombe d'un coup, le mail signale un problème probable côté surveillance.
        </p>

        <dl class="conf">
          <dt>Envoi</dt>
          <dd :class="settings.configured ? 'up-t' : 'deg-t'">{{ settings.configured ? 'configuré' : 'non configuré' }}</dd>
          <template v-if="settings.configured">
            <dt>Serveur</dt><dd>{{ settings.host }}, port {{ settings.port }} ({{ security }})</dd>
            <dt>Expéditeur</dt><dd>{{ settings.from_name }} &lt;{{ settings.from }}&gt;</dd>
            <dt>Identifiant</dt><dd>{{ settings.user_set ? 'défini (mot de passe dans le fichier .env)' : 'aucun' }}</dd>
          </template>
          <dt>Adresse de l'interface</dt>
          <dd>{{ settings.public_url || 'non définie' }} <span class="muted">(liens des mails)</span></dd>
          <dt>Fuseau horaire</dt><dd>{{ settings.timezone }} <span class="muted">(heures écrites dans les mails)</span></dd>
        </dl>

        <div v-if="!settings.configured" class="howto">
          <p>
            Le serveur d'envoi se règle dans le fichier <code>.env</code>, pas ici : l'application n'a pas de comptes, un mot
            de passe saisi dans cette page serait lisible par tous. Exemple avec une boîte OVH :
          </p>
          <pre><code>SMTP_HOST=ssl0.ovh.net
SMTP_PORT=465
SMTP_USER=notification@exemple.com
SMTP_PASSWORD=mot-de-passe-de-la-boite
SMTP_FROM="Monitoring &lt;notification@exemple.com&gt;"
PUBLIC_URL=https://monitoring.exemple.com</code></pre>
          <p>Puis relancer l'API et le checker : <code>docker compose up -d api checker</code>.</p>
        </div>

        <form v-else class="test" @submit.prevent="sendTest">
          <label for="test-to" class="lbl">Envoyer un mail de test</label>
          <div class="row">
            <input id="test-to" v-model="testTo" type="email" class="input" required placeholder="prenom.nom@entreprise.fr">
            <button type="submit" class="btn" :disabled="testing || !testTo.trim()">{{ testing ? 'Envoi…' : 'Envoyer' }}</button>
          </div>
          <p v-if="testMsg" class="msg" :class="testFailed ? 'down-t' : 'muted'" role="status">{{ testMsg }}</p>
        </form>
      </section>

      <section class="block">
        <div class="block-head">
          <h2 class="section-title">Abonnés</h2>
          <span class="muted count">{{ subscribers?.length ?? 0 }} adresse(s)</span>
        </div>
        <p class="muted intro">
          Chacun peut s'abonner aux pannes d'un domaine depuis la page de ce domaine. Une adresse ne reçoit rien tant
          qu'elle n'a pas confirmé, et chaque mail contient un lien pour arrêter les alertes.
        </p>
        <SubscribeForm v-if="settings.configured" all label="Abonner une adresse à tous les domaines" class="all" @done="refresh()" />

        <div v-if="subscribers?.length" class="table-scroll">
          <table class="grid-table subs">
            <thead>
              <tr><th>Adresse</th><th>État</th><th>Domaines suivis</th><th>Depuis</th><th /></tr>
            </thead>
            <tbody>
              <tr v-for="s in subscribers" :key="s.id">
                <td class="email">{{ s.email }}</td>
                <td :class="s.confirmed ? 'up-t' : 'deg-t'">{{ s.confirmed ? 'confirmé' : 'en attente de confirmation' }}</td>
                <td>{{ domainsOf(s) }}</td>
                <td class="muted nowrap"><ClientOnly>{{ fmtAgo(s.created_at, now) }}</ClientOnly></td>
                <td class="r">
                  <span v-if="removing === s.id" class="actions">
                    <button type="button" class="btn danger" :disabled="busy" @click="remove(s.id)">Retirer</button>
                    <button type="button" class="btn" :disabled="busy" @click="removing = null">Annuler</button>
                  </span>
                  <button v-else type="button" class="btn" @click="removing = s.id">Retirer…</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="empty">Aucun abonné pour l'instant.</p>
        <p v-if="listError" class="down-t" role="alert">{{ listError }}</p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.head { margin: 8px 0 0; }
.head p { margin: 10px 0 0; }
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
.subs td { vertical-align: middle; }
.email { font-weight: 600; overflow-wrap: anywhere; }
.actions { display: inline-flex; gap: 8px; }
.r { text-align: right; }
.nowrap { white-space: nowrap; }
.up-t { color: var(--up); }
.deg-t { color: var(--degraded); }
.down-t { color: var(--down); }
</style>
