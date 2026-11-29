<script setup lang="ts">
// Formulaire d'abonnement aux alertes par mail : un domaine (page d'un domaine) ou tous (page Paramètres).
// L'adresse ne reçoit rien tant qu'elle n'a pas cliqué sur le lien de confirmation envoyé par mail.
import type { MailSettings } from '~/utils/types'

const props = defineProps<{ domainId?: number; domainName?: string; all?: boolean; label: string }>()
const emit = defineEmits<{ done: [] }>()

const { data: settings } = useApi<MailSettings>('/api/settings/mail')
const ready = computed(() => !!settings.value?.configured && !!settings.value?.public_url)

const email = ref('')
const sending = ref(false)
const message = ref('')
const failed = ref(false)
const what = computed(() => props.all ? 'de tous les domaines' : `de ${props.domainName ?? 'ce domaine'}`)

async function submit() {
  sending.value = true
  message.value = ''
  failed.value = false
  try {
    const r = await $fetch<{ status: string; email: string }>('/api/subscriptions', {
      method: 'POST', body: { email: email.value.trim(), domain_id: props.domainId, all: !!props.all },
    })
    message.value = {
      pending: `Un mail de confirmation vient de partir vers ${r.email}. Les alertes commenceront après un clic sur son lien.`,
      pending_recent: `Un mail de confirmation a déjà été envoyé à ${r.email} il y a moins de 10 minutes. Pensez à regarder dans les indésirables.`,
      already: `${r.email} reçoit déjà les alertes ${what.value}.`,
      subscribed: `C'est fait : ${r.email} recevra les alertes ${what.value}. Un mail vient de le lui confirmer.`,
    }[r.status] ?? 'Demande enregistrée.'
    email.value = ''
    emit('done')
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <form class="sub-form" @submit.prevent="submit">
    <label :for="`sub-${domainId ?? 'all'}`" class="sub-label">{{ label }}</label>
    <template v-if="ready">
      <div class="sub-row">
        <input
          :id="`sub-${domainId ?? 'all'}`" v-model="email" type="email" class="input" required autocomplete="email"
          placeholder="prenom.nom@entreprise.fr"
        >
        <button type="submit" class="btn" :disabled="sending || !email.trim()">{{ sending ? 'Envoi…' : "M'abonner" }}</button>
      </div>
      <p v-if="message" class="sub-msg" :class="failed ? 'down-t' : 'muted'" role="status">{{ message }}</p>
      <p v-else class="sub-msg faint">Un mail à chaque panne d'une URL, puis à son retour. Un lien de confirmation est envoyé d'abord.</p>
    </template>
    <p v-else-if="settings" class="sub-msg faint">
      Les alertes par mail ne sont pas encore configurées sur ce serveur : voir <NuxtLink to="/parametres">Paramètres</NuxtLink>.
    </p>
  </form>
</template>

<style scoped>
.sub-form { display: grid; gap: 6px; max-width: 560px; }
.sub-label { font-size: var(--step--1); color: var(--ink-2); }
.sub-row { display: flex; gap: 10px; }
.sub-row .input { flex: 1; min-width: 0; }
.sub-row .btn { flex: none; white-space: nowrap; }
.sub-msg { margin: 0; font-size: var(--step--1); }
.down-t { color: var(--down); }
</style>
