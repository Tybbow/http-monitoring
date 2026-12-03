<script setup lang="ts">
// Page d'erreur générale (adresse inconnue…) : un message simple, sans reprendre l'adresse ni de détail technique.
import type { NuxtError } from '#app'
const props = defineProps<{ error: NuxtError }>()
const notFound = computed(() => props.error?.statusCode === 404)
const { home } = useSite()
useHead({ title: computed(() => (notFound.value ? 'Page introuvable · ntwrkperf' : 'Erreur · ntwrkperf')) })
</script>

<template>
  <div class="shell">
    <AppHeader />
    <main class="wrap main">
      <h1 class="headline">{{ notFound ? 'Page introuvable' : 'Une erreur est survenue' }}</h1>
      <p class="muted">{{ notFound ? 'Cette adresse ne correspond à aucune page.' : 'Réessayez dans un instant.' }}</p>
      <p><button type="button" class="back" @click="clearError({ redirect: home })">Retour aux domaines</button></p>
    </main>
  </div>
</template>

<style scoped>
.main { padding-top: 48px; padding-bottom: 80px; }
.back {
  font: inherit; color: var(--ink); background: var(--surface); border: 1px solid var(--line);
  border-radius: 8px; padding: 8px 14px; cursor: pointer;
}
.back:hover { border-color: var(--ink-2); }
</style>
