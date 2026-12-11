<script setup lang="ts">
// Groupes de domaines : créer, supprimer, et verser les domaines d'un groupe à l'aide de deux rectangles et de flèches.
const L = adminLabels.groups
useHead({ title: `${L.title} · Administration · ntwrkperf` })
</script>

<template>
  <div>
    <header class="head">
      <h1 class="headline">{{ L.title }}</h1>
      <p class="muted intro">{{ L.intro }}</p>
    </header>
    <AdminGroups />
  </div>
</template>

<style scoped>
.head { margin-bottom: 28px; }
.intro { margin: 8px 0 0; max-width: 66ch; }
</style>
