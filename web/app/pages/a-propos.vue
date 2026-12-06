<script setup lang="ts">
// À propos : ce qu'est le site, comment les mesures sont faites, ce qu'il advient des données, et comment joindre l'auteur.
useSeoPage({
  title: 'À propos de ntwrkperf : mesures, données et contact',
  description: 'Comment ntwrkperf mesure la disponibilité et le temps de réponse des sites, ce qu\'il fait des données, et comment poser une question ou signaler une erreur.',
  path: '/a-propos',
})
const REPO = 'https://github.com/Tybbow/http-monitoring'
</script>

<template>
  <article class="about">
    <h1 class="headline">À propos</h1>
    <p class="lead muted">
      ntwrkperf surveille la disponibilité et le temps de réponse de sites web et d'API. Chaque requête est découpée en
      cinq phases (DNS, connexion, TLS, attente du serveur et téléchargement) pour dire où un site perd son temps, et à
      quelle étape il bloque quand il ne répond plus.
    </p>

    <section>
      <h2 class="section-title">Comment les mesures sont faites</h2>
      <p>
        Les requêtes partent du serveur qui héberge ce site, à la fréquence choisie pour chaque URL, d'une minute à une
        heure. Elles se présentent comme un navigateur (Chrome, HTTP/2) et ouvrent une connexion neuve à chaque fois : le DNS,
        la connexion et le TLS sont mesurés comme pour un premier visiteur. Les mesures sont donc celles d'un seul point du
        réseau, pas une moyenne mondiale.
      </p>
      <p>
        Chaque requête est enregistrée pendant 30 jours. Une panne n'est déclarée qu'après plusieurs échecs de suite, et
        chaque incident garde sa cause : l'étape où la requête s'est arrêtée, ou le code reçu. Le détail des calculs est dans la
        <NuxtLink to="/documentation">documentation</NuxtLink>.
      </p>
    </section>

    <section>
      <h2 class="section-title">Vos données</h2>
      <p>
        Le site n'utilise ni traceur, ni publicité, ni service tiers : les polices et les scripts sont servis par le site
        lui-même. Une adresse mail abonnée aux alertes ne sert qu'à les envoyer. Elle ne reçoit rien tant qu'elle n'a pas
        été confirmée, et chaque mail contient un lien pour se désabonner.
      </p>
    </section>

    <section>
      <h2 class="section-title">Qui fait ntwrkperf</h2>
      <p>
        ntwrkperf est un logiciel libre, sous licence AGPL 3.0, développé par
        <a href="https://github.com/Tybbow" target="_blank" rel="noopener">Tybbow</a>. Son code source est public : chacun peut
        l'installer sur son propre serveur, par exemple comme outil interne d'une entreprise. Une version modifiée, distribuée
        ou proposée en ligne, doit publier son code sous la même licence.
      </p>
    </section>

    <section>
      <h2 class="section-title">Contact</h2>
      <p>
        Pour une question, une mesure qui paraît fausse ou une suggestion, ouvrez un ticket sur
        <a :href="`${REPO}/issues`" target="_blank" rel="noopener">le dépôt GitHub du projet</a>. Le responsable d'un site
        surveillé ici qui souhaite qu'il ne le soit plus peut le demander de la même façon.
      </p>
    </section>
  </article>
</template>

<style scoped>
.about { max-width: 75ch; }
.lead { margin: 16px 0 0; font-size: var(--step-1); text-wrap: pretty; }
section { margin-top: 40px; }
section p { margin: 12px 0 0; color: var(--ink-2); text-wrap: pretty; }
</style>
