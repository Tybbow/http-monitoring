<script setup lang="ts">
// Mise en page de la présentation : un bandeau avec les ancres de la page, le contenu, un pied de page.
// Pas de barre d'état ni de période : ce sont des outils du tableau de bord, pas de la présentation.
const { home } = useSite()
const LINKS = [
  { href: '#mesure', label: 'Mesure par phase' },
  { href: '#pannes', label: 'Pannes' },
  { href: '#vues', label: 'Vues' },
  { href: '#alertes', label: 'Alertes' },
  { href: '#interne', label: 'En interne' },
  { href: '#faq', label: 'Questions' },
]
</script>

<template>
  <div class="landing">
    <a href="#contenu" class="skip">Aller au contenu</a>
    <header class="bar">
      <div class="inner">
        <NuxtLink to="/" class="brand" aria-label="ntwrkperf, accueil">
          <PhaseMark />
          <span>ntwrkperf</span>
        </NuxtLink>
        <nav class="nav" aria-label="Sections de la page">
          <a v-for="l in LINKS" :key="l.href" :href="l.href">{{ l.label }}</a>
        </nav>
        <div class="tools">
          <NuxtLink to="/documentation" class="doc">Documentation</NuxtLink>
          <NuxtLink :to="home" class="btn primary">Voir le tableau de bord</NuxtLink>
        </div>
      </div>
    </header>

    <main id="contenu"><slot /></main>

    <footer class="foot">
      <div class="wrap row">
        <p class="who">
          <PhaseMark /> <strong>ntwrkperf</strong>
          <span class="muted">Surveillance HTTP, phase par phase.</span>
        </p>
        <nav class="links" aria-label="Liens du pied de page">
          <NuxtLink :to="home">Tableau de bord</NuxtLink>
          <NuxtLink to="/incidents">Incidents</NuxtLink>
          <NuxtLink to="/documentation">Documentation</NuxtLink>
          <NuxtLink to="/a-propos">À propos</NuxtLink>
          <a href="https://github.com/Tybbow/http-monitoring" target="_blank" rel="noopener">Code source</a>
        </nav>
        <p class="made">
          Fait avec <span class="heart">♥</span> par <a href="https://github.com/Tybbow" target="_blank" rel="noopener">Tybbow</a> · licence MIT
        </p>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.landing { min-height: 100vh; }
/* Lien d'évitement : visible seulement au clavier. */
.skip { position: absolute; left: 12px; top: -48px; z-index: 20; padding: 8px 14px; background: var(--ink); color: var(--paper); border-radius: var(--radius); text-decoration: none; }
.skip:focus { top: 8px; }
.bar { position: sticky; top: 0; z-index: 10; background: color-mix(in srgb, var(--paper) 94%, transparent); border-bottom: 1px solid var(--line); }
.inner { max-width: var(--measure); margin: 0 auto; display: flex; align-items: center; gap: 28px; min-height: 60px; padding: 8px var(--gutter); }
.brand { display: flex; align-items: center; gap: 10px; text-decoration: none; font-family: var(--font-mono); font-weight: 600; letter-spacing: -0.02em; }
.nav { display: flex; gap: 2px; }
.nav a { padding: 6px 12px; border-radius: var(--radius); text-decoration: none; color: var(--ink-2); font-size: var(--step--1); transition: color 150ms, background-color 150ms; }
.nav a:hover { color: var(--ink); background: var(--surface); }
.tools { margin-left: auto; display: flex; align-items: center; gap: 18px; }
.doc { color: var(--ink-2); text-decoration: none; font-size: var(--step--1); }
.doc:hover { color: var(--ink); text-decoration: underline; text-underline-offset: 3px; }
@media (max-width: 1100px) { .nav { display: none; } }
@media (max-width: 560px) { .doc, .tools .btn { display: none; } .inner { gap: 12px; } }

.foot { border-top: 1px solid var(--line); margin-top: 0; padding: 36px 0 40px; color: var(--ink-3); font-size: var(--step--1); }
.row { display: grid; grid-template-columns: 1fr auto auto; align-items: center; gap: 16px 40px; }
.who { margin: 0; display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
.who strong { font-family: var(--font-mono); color: var(--ink); }
.links { display: flex; flex-wrap: wrap; gap: 8px 22px; }
.links a, .made a { color: var(--ink-2); }
.links a:hover, .made a:hover { color: var(--ink); }
.made { margin: 0; }
.heart { color: var(--down); }
@media (max-width: 900px) { .row { grid-template-columns: 1fr; } }
</style>
