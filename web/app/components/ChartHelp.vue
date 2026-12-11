<script setup lang="ts">
// Le petit « ? » à côté de la légende du graphique de latence : une fenêtre qui explique ce que montrent la courbe, les
// boutons et la barre d'historique. Un clic à côté de la fenêtre, Échap ou « Fermer » la referme.
const dialog = ref<HTMLDialogElement>()
const open = () => dialog.value?.showModal()
const outside = (e: MouseEvent) => { if (e.target === dialog.value) dialog.value?.close() }

// Les cinq phases d'une requête, dans l'ordre : ce qui se passe, et où chercher quand elle est lente.
const DETAILS: Record<string, { what: string; slow: string }> = {
  dns: { what: 'Le nom du site est converti en adresse IP.', slow: 'résolveur lent ou injoignable, enregistrement mal configuré.' },
  connect: { what: 'Ouverture de la liaison TCP avec le serveur.', slow: 'distance réseau, pare-feu, serveur saturé.' },
  tls: { what: 'Négociation du chiffrement HTTPS (absente en HTTP).', slow: 'certificat ou chaîne mal configurés, ancien protocole.' },
  ttfb: { what: 'Du départ de la requête au premier octet reçu : le temps que le serveur met à répondre.', slow: 'application lente, base de données, cache absent.' },
  download: { what: 'Du premier au dernier octet : la réception de la réponse.', slow: 'page trop lourde, bande passante limitée.' },
}

const items = [
  { term: 'Minimum, Moyenne, Maximum', text: 'Le graphique est découpé en intervalles. Moyenne empile les phases moyennes de chaque intervalle. Minimum et Maximum tracent la requête la plus rapide et la plus lente de l\'intervalle.' },
  { term: 'p95 et moyenne tronquée', text: 'p95 (ligne en tirets) : 95 % des requêtes sont plus rapides que cette valeur. Moyenne tronquée (ligne en points) : la moyenne sans les 5 % de requêtes les plus lentes, moins sensible aux pointes isolées. Elles n\'apparaissent que sur 24 h ou plus, pour une URL vérifiée au moins une fois par minute.' },
  { term: 'Données brutes', text: 'Un point par requête, sans regroupement ni moyenne, de 1 h à 30 j. Minimum, Moyenne et Maximum s\'excluent avec elles : choisir l\'un de ces trois boutons quitte les données brutes, et choisir les données brutes les décoche. Une requête sans réponse (délai dépassé…) montre les phases atteintes : on voit où elle s\'est bloquée.' },
  { term: 'Filtre par code HTTP', text: 'Tous, ou une classe (2xx, 4xx, 5xx, Sans réponse), puis un code précis. Seules les requêtes qui ont reçu ces codes sont comptées, les autres tombent à zéro. Les boutons suivent les codes réellement reçus sur la période.' },
  { term: 'Légende', text: 'Survoler une entrée la met en avant. Cliquer n\'affiche plus que les entrées choisies, et l\'axe suit : en isolant une phase, il part de cette phase. Re-cliquer retire le choix.' },
  { term: 'Seuil', text: 'La ligne ambre « Seuil » est le temps total maximal réglé pour cette URL. Une requête réussie au-dessus compte comme lente.' },
  { term: 'Zoom vertical', text: 'La glissière grise à droite abaisse le haut de l\'axe : en la descendant, on zoome sur les valeurs normales, et une pointe isolée sort du cadre au lieu d\'écraser le reste. L\'infobulle garde sa valeur.' },
  { term: 'Barre d\'historique', text: 'Sous le graphique, une case par intervalle, alignée sur la courbe. Vert : tout va bien. Ambre : des requêtes lentes. Rouge : des requêtes en échec. Gris : pas de mesure (URL en pause ou checker arrêté).' },
  { term: 'Au-delà des mesures brutes', text: 'Les mesures brutes sont gardées 40 jours par défaut. Une période plus longue se lit dans des résumés par heure puis par jour : minimum, maximum et disponibilité restent exacts, le p95 est approché, et il n\'y a plus de médiane ni de filtre par code.' },
]
</script>

<template>
  <button type="button" class="help" aria-label="Comment lire ce graphique" title="Comment lire ce graphique" @click="open">?</button>
  <dialog ref="dialog" class="dlg" aria-labelledby="help-title" @click="outside">
    <header class="top">
      <h2 id="help-title" class="title">Comment lire ce graphique</h2>
      <button type="button" class="close" @click="dialog?.close()">Fermer</button>
    </header>
    <section class="phases" aria-labelledby="phases-title">
      <h3 id="phases-title">Les cinq phases d'une requête</h3>
      <p class="lead">Chaque requête est découpée en cinq étapes, dans cet ordre. C'est ce qui permet de voir où le temps est perdu.</p>
      <ol>
        <li v-for="(p, n) in PHASES" :key="p.key">
          <span class="num" aria-hidden="true">{{ n + 1 }}</span>
          <div>
            <p class="name"><span class="sw" :style="{ background: p.color }" aria-hidden="true" />{{ p.label }}</p>
            <p class="what">{{ DETAILS[p.key]?.what }}</p>
            <p class="slow"><span>Si c'est lent :</span> {{ DETAILS[p.key]?.slow }}</p>
          </div>
        </li>
      </ol>
      <p class="after">Les couleurs sont empilées dans le graphique : la hauteur totale est le temps total de la requête. Une requête sans réponse montre les phases atteintes, la dernière dit où elle s'est bloquée.</p>
    </section>
    <dl class="items">
      <template v-for="i in items" :key="i.term">
        <dt>{{ i.term }}</dt>
        <dd>{{ i.text }}</dd>
      </template>
    </dl>
  </dialog>
</template>

<style scoped>
.help {
  display: inline-grid; place-items: center; width: 22px; height: 22px; padding: 0; border: 1px solid var(--line);
  border-radius: 50%; background: none; color: var(--ink-2); font: inherit; font-size: var(--step--1); font-weight: 600; cursor: pointer;
}
.help:hover, .help:focus-visible { color: var(--ink); border-color: var(--ink-2); }
.dlg {
  width: min(640px, 94vw); max-height: min(82vh, 760px); max-width: none; padding: 20px 24px; border: 1px solid var(--line);
  border-radius: var(--radius); background: var(--surface); color: var(--ink); overflow: auto;
}
.dlg::backdrop { background: rgb(0 0 0 / 0.65); }
.top { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 8px; }
.title { margin: 0; font-size: var(--step-1); font-weight: 600; }
.close { font: inherit; font-size: var(--step--1); cursor: pointer; background: none; border: 1px solid var(--line); color: var(--ink); border-radius: 8px; padding: 6px 12px; }
.close:hover { border-color: var(--ink-2); }
.phases { margin: 4px 0 8px; padding: 14px 16px 12px; border: 1px solid var(--line); border-radius: 10px; background: var(--paper); }
.phases h3 { margin: 0; font-size: var(--step-0); font-weight: 650; }
.phases .lead { margin: 6px 0 10px; color: var(--ink-2); font-size: var(--step--1); line-height: 1.5; }
.phases ol { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
.phases li { display: grid; grid-template-columns: 22px minmax(0, 1fr); gap: 10px; align-items: start; }
.phases .num { display: grid; place-items: center; width: 22px; height: 22px; border-radius: 50%; border: 1px solid var(--line); color: var(--ink-2); font-size: var(--step--1); font-variant-numeric: tabular-nums; }
.phases p { margin: 0; }
.phases .name { display: flex; align-items: center; gap: 8px; font-weight: 650; }
.phases .sw { width: 14px; height: 8px; border-radius: 1px; flex: none; }
.phases .what { margin-top: 2px; font-size: var(--step--1); line-height: 1.5; }
.phases .slow { margin-top: 2px; color: var(--ink-2); font-size: var(--step--1); line-height: 1.5; }
.phases .slow span { color: var(--ink-3); }
.phases .after { margin-top: 12px; color: var(--ink-2); font-size: var(--step--1); line-height: 1.5; }
.items { margin: 0; }
.items dt { margin-top: 14px; font-weight: 600; }
.items dd { margin: 4px 0 0; color: var(--ink-2); font-size: var(--step--1); line-height: 1.55; }
</style>
