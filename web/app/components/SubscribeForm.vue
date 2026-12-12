<script setup lang="ts">
// Formulaire d'abonnement aux alertes par mail : un domaine (page d'un domaine), un groupe ou tous les domaines (espace
// d'administration).
// L'adresse ne reçoit rien tant qu'elle n'a pas cliqué sur le lien de confirmation envoyé par mail.

const props = defineProps<{ domainId?: string; domainName?: string; groupId?: string; groupName?: string; all?: boolean; label: string }>()
const emit = defineEmits<{ done: [] }>()

const { site } = useSite()
const ready = computed(() => !!site.value?.alerts)

const email = ref('')
const sending = ref(false)
const message = ref('')
const failed = ref(false)
const what = computed(() => props.all ? 'de tous les domaines' : props.groupId ? `du groupe « ${props.groupName ?? ''} »` : `de ${props.domainName ?? 'ce domaine'}`)

async function submit() {
  sending.value = true
  message.value = ''
  failed.value = false
  try {
    const r = await $fetch<{ status: string; email: string }>('/api/subscriptions', {
      method: 'POST', body: { email: email.value.trim(), domain_id: props.domainId, group_id: props.groupId, all: !!props.all },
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
    <label :for="`sub-${domainId ?? groupId ?? 'all'}`" class="sub-label">{{ label }}</label>
    <template v-if="ready">
      <div class="sub-row">
        <input
          :id="`sub-${domainId ?? groupId ?? 'all'}`" v-model="email" type="email" class="input" required autocomplete="email"
          placeholder="prenom.nom@entreprise.fr"
        >
        <button type="submit" class="btn" :disabled="sending || !email.trim()">{{ sending ? 'Envoi…' : "M'abonner" }}</button>
      </div>
      <p v-if="message" class="sub-msg" :class="failed ? 'down-t' : 'muted'" role="status">{{ message }}</p>
      <p v-else class="sub-msg faint">{{ groupId ? 'Un mail quand le groupe est en panne ou lent, puis à son retour.' : 'Un mail à chaque panne d\'une URL, puis à son retour.' }} Un lien de confirmation est envoyé d'abord.</p>
    </template>
    <p v-else-if="site" class="sub-msg faint">
      Les alertes par mail ne sont pas configurées sur ce serveur.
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
