<script setup lang="ts">
// Pied de page. Mode interne : une ligne, discrète. Mode public : le pied de page complet, avec la présentation du
// site, les vues du tableau de bord, les ressources et les pages légales que la loi demande à un site public.
const { isPublic, home } = useSite()
const year = new Date().getFullYear()
const VUES = [
  { vue: 'liste', label: 'Liste' }, { vue: 'grille', label: 'Grille' },
  { vue: 'ruche', label: 'Ruche' }, { vue: 'favicons', label: 'Favicons' },
]
</script>

<template>
  <footer v-if="isPublic" class="full" aria-label="Pied de page">
    <div class="wrap">
      <div class="cols">
        <div class="about">
          <NuxtLink to="/" class="brand" aria-label="ntwrkperf, accueil">
            <PhaseMark />
            <span>ntwrkperf</span>
          </NuxtLink>
          <p class="desc">
            Surveillance HTTP, phase par phase : DNS, connexion, TLS, attente du serveur et téléchargement. Identifiez
            précisément l'origine des ralentissements et des erreurs de connexion.
          </p>
          <a :href="`mailto:${LEGAL.email}`" class="mail">{{ LEGAL.email }}</a>
        </div>

        <nav aria-labelledby="foot-explorer">
          <h2 id="foot-explorer" class="col-title">Explorer</h2>
          <ul>
            <li v-for="v in VUES" :key="v.vue"><NuxtLink :to="{ path: home, query: { vue: v.vue } }">{{ v.label }}</NuxtLink></li>
          </ul>
        </nav>

        <nav aria-labelledby="foot-ressources">
          <h2 id="foot-ressources" class="col-title">Ressources</h2>
          <ul>
            <li><NuxtLink to="/incidents">Incidents</NuxtLink></li>
            <li><NuxtLink to="/rapport">Rapport</NuxtLink></li>
            <li><NuxtLink to="/documentation">Documentation</NuxtLink></li>
            <li><NuxtLink to="/abonnement">Alertes par mail</NuxtLink></li>
            <li><NuxtLink to="/a-propos">À propos</NuxtLink></li>
            <li><a :href="LEGAL.repo" target="_blank" rel="noopener">Code source</a></li>
          </ul>
        </nav>

        <nav aria-labelledby="foot-legal">
          <h2 id="foot-legal" class="col-title">Légal</h2>
          <ul>
            <li><NuxtLink to="/mentions-legales">Mentions légales</NuxtLink></li>
            <li><NuxtLink to="/confidentialite">Confidentialité</NuxtLink></li>
            <li><NuxtLink to="/cgu">CGU</NuxtLink></li>
            <li><a :href="`mailto:${LEGAL.email}`">Contact</a></li>
          </ul>
        </nav>
      </div>

      <div class="bottom">
        <p>© {{ year }} ntwrkperf. Tous droits réservés sur le contenu du site - code source sous licence AGPL 3.0.</p>
        <p>Fait avec <span class="heart">♥</span> par <a href="https://www.tybbow.com" target="_blank" rel="noopener">Tybbow</a></p>
      </div>
    </div>
  </footer>

  <footer v-else class="simple">
    Fait avec <span class="heart">♥</span> par
    <a href="https://www.tybbow.com" target="_blank" rel="noopener">Tybbow</a>
    · <NuxtLink to="/a-propos">À propos</NuxtLink>
  </footer>
</template>

<style scoped>
.simple {
  padding: 20px var(--gutter); border-top: 1px solid var(--line); text-align: center;
  color: var(--ink-3); font-size: var(--step--1);
}
.simple a { color: var(--ink-2); }
.simple a:hover { color: var(--ink); }
.heart { color: var(--down); }

.full { border-top: 1px solid var(--line); padding: 48px 0 28px; color: var(--ink-3); font-size: var(--step--1); }
.cols { display: grid; grid-template-columns: minmax(240px, 1.6fr) repeat(3, minmax(120px, 1fr)); gap: 36px 40px; }
.brand { display: inline-flex; align-items: center; gap: 10px; text-decoration: none; color: var(--ink); font-family: var(--font-mono); font-weight: 600; font-size: var(--step-0); letter-spacing: -0.02em; }
.desc { margin: 14px 0 12px; max-width: 42ch; color: var(--ink-2); line-height: 1.6; text-wrap: pretty; }
.mail { color: var(--ink-2); }
.col-title { margin: 0 0 14px; font-family: var(--font-mono); font-size: var(--step--1); font-weight: 600; color: var(--ink); }
ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
.full a { color: var(--ink-2); text-decoration: none; }
.full a:hover { color: var(--ink); text-decoration: underline; text-underline-offset: 3px; }
.bottom {
  margin-top: 40px; padding-top: 20px; border-top: 1px solid var(--line-soft);
  display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px 24px;
}
.bottom p { margin: 0; }
@media (max-width: 900px) {
  .cols { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .about { grid-column: 1 / -1; }
}
@media (max-width: 520px) { .cols { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
