<script setup lang="ts">
// Erreur de chargement : un message simple, sans détail sur le fonctionnement interne.
const props = defineProps<{ error: any }>()
const status = computed(() => props.error?.statusCode)
const { home } = useSite()
// Rendu serveur : renvoyer le vrai code HTTP (404, 503…) plutôt que 200.
if (import.meta.server && status.value) {
  const event = useRequestEvent()
  if (event) setResponseStatus(event, status.value)
}
</script>

<template>
  <div class="err" role="alert">
    <template v-if="status === 404 || status === 400">
      <strong>Page introuvable.</strong>
      <p>L'élément n'existe pas ou a été supprimé. <NuxtLink :to="home">Retour aux domaines</NuxtLink></p>
    </template>
    <template v-else>
      <strong>Les données ne peuvent pas être chargées.</strong>
      <p>Le service est momentanément indisponible. Réessayez dans un instant.</p>
    </template>
  </div>
</template>

<style scoped>
.err { border-left: 3px solid var(--down); padding: 4px 0 4px 16px; margin: 24px 0; max-width: 70ch; }
.err strong { font-size: var(--step-1); }
.err p { margin: 4px 0 0; color: var(--ink-2); }
</style>
