<script setup lang="ts">
// « / » : la page de présentation en mode public, la liste des domaines en mode interne (réglage de l'administration).
// Chaque mode a sa mise en page : la présentation n'a ni barre d'état ni période, la liste garde son bandeau.
definePageMeta({ layout: false })
const { isPublic } = useSite()
</script>

<template>
  <NuxtLayout :name="isPublic ? 'landing' : 'default'">
    <PresentationPage v-if="isPublic" />
    <DomainsPage v-else />
  </NuxtLayout>
</template>
