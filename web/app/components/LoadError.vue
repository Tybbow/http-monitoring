<script setup lang="ts">
const props = defineProps<{ error: any }>()
const message = computed(() => props.error?.data?.statusMessage || props.error?.statusMessage || props.error?.message || 'Erreur inconnue')
const status = computed(() => props.error?.statusCode)
// Rendu serveur : renvoyer le vrai code HTTP (404, 502…) plutôt que 200.
if (import.meta.server && status.value) {
  const event = useRequestEvent()
  if (event) setResponseStatus(event, status.value)
}
</script>

<template>
  <div class="err" role="alert">
    <strong v-if="status === 404">Cette page n'existe plus.</strong>
    <strong v-else>Les données ne peuvent pas être chargées.</strong>
    <p v-if="status === 404">L'élément a peut-être été supprimé. <NuxtLink to="/">Retour aux domaines</NuxtLink></p>
    <p v-else>{{ message }}. Vérifiez que l'API Go tourne et que NUXT_API_BASE et NUXT_API_KEY sont corrects.</p>
  </div>
</template>

<style scoped>
.err { border-left: 3px solid var(--down); padding: 4px 0 4px 16px; margin: 24px 0; max-width: 70ch; }
.err strong { font-size: var(--step-1); }
.err p { margin: 4px 0 0; color: var(--ink-2); }
</style>
