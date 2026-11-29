<script setup lang="ts">
// Page des liens envoyés par mail (/abonnement?jeton=…) : confirmer ses alertes, en arrêter une partie ou toutes.
// Rien ne se fait à l'ouverture du lien, seulement au clic : les messageries qui ouvrent les liens pour les analyser
// ne confirment ni ne désabonnent personne à sa place.
import type { Subscriber } from '~/utils/types'

useHead({ title: 'Alertes par mail · Monitoring', meta: [{ name: 'robots', content: 'noindex' }] })
const route = useRoute()
const token = computed(() => typeof route.query.jeton === 'string' ? route.query.jeton : '')

const sub = ref<Subscriber | null>(null)
const gone = ref(false) // plus aucun abonnement (ou lien inconnu)
const loading = ref(true)
const busy = ref(false)
const message = ref('')
const failed = ref(false)

onMounted(async () => {
  if (!token.value) { gone.value = true; loading.value = false; return }
  try {
    sub.value = await $fetch<Subscriber>('/api/subscription', { query: { token: token.value } })
  } catch {
    gone.value = true
  } finally {
    loading.value = false
  }
})

async function act(path: 'confirm' | 'unsubscribe', domainId?: number, done?: string) {
  busy.value = true
  failed.value = false
  message.value = ''
  try {
    const r = await $fetch<Subscriber & { gone?: boolean }>(`/api/subscription/${path}`, {
      method: 'POST', body: { token: token.value, domain_id: domainId },
    })
    if (r.gone) { gone.value = true; sub.value = null } else sub.value = r
    message.value = done ?? ''
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="page">
    <h1 class="headline">Alertes par mail</h1>

    <LoadingSpinner v-if="loading" />
    <div v-else-if="gone" class="card">
      <p v-if="message && !failed" class="done">{{ message }}</p>
      <p v-else>Ce lien n'est plus valable : cette adresse n'est abonnée à aucune alerte.</p>
      <p class="muted">Pour recevoir de nouveau des alertes, abonnez-vous depuis la page d'un domaine.</p>
    </div>
    <div v-else-if="sub" class="card">
      <template v-if="!sub.confirmed">
        <p>
          Confirmez-vous que <strong>{{ sub.email }}</strong> doit recevoir un mail à chaque panne
          {{ sub.all_domains ? 'de tous les domaines surveillés' : `de : ${sub.domains.map(d => d.name).join(', ')}` }} ?
        </p>
        <div class="actions">
          <button type="button" class="btn primary" :disabled="busy" @click="act('confirm', undefined, 'C\'est confirmé : les alertes commencent dès maintenant.')">Confirmer</button>
          <button type="button" class="btn" :disabled="busy" @click="act('unsubscribe', undefined, 'Demande annulée : cette adresse ne recevra rien.')">Ce n'est pas moi</button>
        </div>
      </template>
      <template v-else>
        <p v-if="message && !failed" class="done" role="status">{{ message }}</p>
        <p><strong>{{ sub.email }}</strong> reçoit les pannes {{ sub.all_domains ? 'de tous les domaines surveillés.' : 'de ces domaines :' }}</p>
        <ul v-if="!sub.all_domains" class="domains">
          <li v-for="d in sub.domains" :key="d.id">
            <span>{{ d.name }}</span>
            <button type="button" class="btn" :disabled="busy" @click="act('unsubscribe', d.id, `Vous ne recevrez plus les alertes de ${d.name}.`)">Arrêter</button>
          </li>
        </ul>
        <div class="actions">
          <button type="button" class="btn danger" :disabled="busy" @click="act('unsubscribe', undefined, 'C\'est fait : cette adresse ne recevra plus aucune alerte.')">Arrêter toutes les alertes</button>
        </div>
      </template>
      <p v-if="failed" class="down-t" role="alert">{{ message }}</p>
    </div>
  </div>
</template>

<style scoped>
.page { max-width: 640px; }
.headline { margin: 8px 0 28px; }
.card { display: grid; gap: 16px; padding: 22px 24px; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); }
.card p { margin: 0; }
.done { color: var(--up); }
.actions { display: flex; flex-wrap: wrap; gap: 10px; }
.domains { list-style: none; margin: 0; padding: 0; display: grid; gap: 8px; }
.domains li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 8px 0; border-bottom: 1px solid var(--line-soft); }
.down-t { color: var(--down); }
</style>
