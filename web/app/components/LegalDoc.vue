<script setup lang="ts">
// Mise en page commune des pages légales : titre, introduction, date de révision, sections lisibles.
defineProps<{ title: string; intro: string }>()
</script>

<template>
  <article class="legal">
    <h1 class="headline">{{ title }}</h1>
    <p class="lead muted">{{ intro }}</p>
    <p class="updated muted">Dernière mise à jour : {{ LEGAL.updated }}</p>
    <slot />
  </article>
</template>

<style>
/* Non limité au composant : les sections sont écrites dans le contenu des pages (slot). */
.legal { max-width: 75ch; }
.legal .lead { margin: 16px 0 0; font-size: var(--step-1); text-wrap: pretty; }
.legal .updated { margin: 12px 0 0; font-size: var(--step--1); }
.legal section { margin-top: 40px; }
.legal section p, .legal section li { color: var(--ink-2); text-wrap: pretty; }
.legal section p { margin: 12px 0 0; }
.legal section ul { margin: 12px 0 0; padding-left: 1.2em; display: grid; gap: 6px; }
.legal dl { display: grid; grid-template-columns: max-content 1fr; gap: 8px 24px; margin: 16px 0 0; }
.legal dt { color: var(--ink-3); }
.legal dd { margin: 0; color: var(--ink); overflow-wrap: anywhere; }
@media (max-width: 560px) { .legal dl { grid-template-columns: 1fr; gap: 2px; } .legal dd { margin-bottom: 10px; } }
</style>
