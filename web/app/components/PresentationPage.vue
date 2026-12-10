<script setup lang="ts">
// Page de présentation du site (mode public) : ce que fait l'outil, montré avec ses propres composants.
// Rendue sur le serveur, avec ses balises SEO : titre, description, Open Graph, adresse canonique et données structurées.
const { site, home } = useSite()

// ---- référencement ----
const TITLE = 'ntwrkperf : surveillance de site web, uptime et downtime'
const DESCRIPTION = 'Surveillez la disponibilité de vos sites et API. ntwrkperf découpe chaque requête en DNS, connexion, TLS, TTFB et téléchargement et montre où elle bloque.'
const ADMIN = [
  { t: 'Surveillance', d: 'Les identifiants des URL protégées (Basic, Bearer ou en-tête), chiffrés dans la base. Les valeurs par défaut d\'une nouvelle URL. Le serveur DNS principal et deux serveurs de secours.' },
  { t: 'Notifications', d: 'Les alertes de panne, de lenteur, de certificat et de nom de domaine, l\'envoi des mails, les connecteurs (webhook, Slack, Discord, Teams, Telegram, ntfy) et la liste des abonnés.' },
  { t: 'Site public', d: 'Le mode Public ou Interne, l\'adresse publique et le référencement.' },
  { t: 'Données', d: 'La taille de chaque table de la base, la durée de conservation des mesures en trois niveaux et celle des pages gardées.' },
  { t: 'Système et sécurité', d: 'L\'accès à l\'administration, la présence des clés (jamais leur valeur), la version et l\'état du checker.' },
]
const NBSP = ' '

const FAQ = [
  {
    q: `Quelle différence entre uptime et downtime${NBSP}?`,
    a: 'L\'uptime est le temps pendant lequel un site répond : on l\'exprime en pourcentage de disponibilité (99,9 %). Le downtime est le temps pendant lequel il ne répond pas. ntwrkperf calcule la disponibilité de chaque domaine sur 24 h et ouvre un incident à chaque panne, avec sa durée et sa cause.',
  },
  {
    q: `Qu'est-ce que le TTFB${NBSP}?`,
    a: 'Time To First Byte : le temps écoulé entre l\'envoi de la requête et l\'arrivée du premier octet de la réponse. C\'est le temps que le serveur met à préparer sa réponse. Un TTFB élevé désigne l\'application ou sa base de données plutôt que le réseau.',
  },
  {
    q: `Quand une panne est-elle déclarée${NBSP}?`,
    a: 'Après un nombre d\'échecs de suite que vous réglez pour chaque URL (3 par défaut). Un échec isolé ne déclenche rien. L\'incident se ferme à la première requête réussie.',
  },
  {
    q: `À quelle fréquence les sites sont-ils vérifiés${NBSP}?`,
    a: 'Toutes les 5 minutes par défaut, de 1 minute à 1 heure au choix pour chaque URL. Chaque requête est enregistrée : l\'historique complet permet de comprendre un ralentissement après coup.',
  },
  {
    q: `Les redirections faussent-elles les mesures${NBSP}?`,
    a: 'Non. Quand une URL redirige, les phases de chaque étape s\'additionnent : la somme des phases fait toujours le temps total.',
  },
  {
    q: `Que devient mon adresse mail si je m'abonne aux alertes${NBSP}?`,
    a: 'Elle ne sert qu\'à envoyer les alertes du domaine choisi. Elle ne reçoit rien tant que vous n\'avez pas cliqué sur le lien de confirmation, et chaque mail contient un lien pour se désabonner.',
  },
  {
    q: `Puis-je l'installer sur mon propre serveur${NBSP}?`,
    a: 'Oui. ntwrkperf est un logiciel libre (licence AGPL 3.0) qui se lance avec Docker Compose. Il peut servir d\'outil interne dans une entreprise, sans page de présentation. Tout est expliqué dans la documentation.',
  },
]

// Adresse absolue pour les balises canonical et Open Graph : PUBLIC_URL, sauf adresse locale.
// La configuration est lue ici, au démarrage du composant : les balises <head> sont évaluées plus tard, hors du contexte de Nuxt.
const config = useRuntimeConfig()
const origin = computed(() => {
  const u = String(config.public.siteUrl ?? '').trim().replace(/\/+$/, '')
  return /^https?:\/\//.test(u) && !/localhost|127\.0\.0\.1/.test(u) ? u : ''
})
const abs = (path: string) => (origin.value ? `${origin.value}${path}` : undefined)

useSeoMeta({
  title: TITLE,
  description: DESCRIPTION,
  ogTitle: TITLE,
  ogDescription: DESCRIPTION,
  ogType: 'website',
  ogSiteName: 'ntwrkperf',
  ogLocale: 'fr_FR',
  ogUrl: () => abs('/'),
  ogImage: () => abs('/og.png'),
  ogImageAlt: 'Une requête HTTP découpée en cinq phases : DNS, connexion, TLS, TTFB et téléchargement',
  twitterCard: 'summary_large_image',
  twitterTitle: TITLE,
  twitterDescription: DESCRIPTION,
  twitterImage: () => abs('/og.png'),
})
useHead(() => ({
  link: origin.value ? [{ rel: 'canonical', href: `${origin.value}/` }] : [],
  script: [{
    type: 'application/ld+json',
    innerHTML: JSON.stringify({
      '@context': 'https://schema.org',
      '@graph': [
        { '@type': 'WebSite', name: 'ntwrkperf', inLanguage: 'fr', ...(origin.value ? { url: origin.value } : {}) },
        {
          '@type': 'SoftwareApplication', name: 'ntwrkperf', applicationCategory: 'DeveloperApplication',
          operatingSystem: 'Web, Docker', description: DESCRIPTION, license: 'https://www.gnu.org/licenses/agpl-3.0.html',
          ...(origin.value ? { url: origin.value } : {}),
        },
        {
          '@type': 'FAQPage',
          mainEntity: FAQ.map(f => ({ '@type': 'Question', name: f.q, acceptedAnswer: { '@type': 'Answer', text: f.a } })),
        },
      ],
    }),
  }],
}))

// ---- contenu ----
const PHASE_ROWS = [
  { n: 1, key: 'dns', name: 'DNS', what: 'Le nom du site est converti en adresse IP.', slow: 'Résolveur lent ou injoignable, enregistrement mal configuré.' },
  { n: 2, key: 'connect', name: 'Connexion', what: 'Ouverture de la connexion TCP avec le serveur.', slow: 'Distance réseau, pare-feu, serveur saturé.' },
  { n: 3, key: 'tls', name: 'TLS', what: 'Négociation du chiffrement HTTPS.', slow: 'Certificat ou chaîne mal configurés, ancien protocole. La date d\'expiration du certificat est suivie à part.' },
  { n: 4, key: 'ttfb', name: 'TTFB', what: 'L\'attente du serveur : il prépare sa réponse, jusqu\'au premier octet.', slow: 'Application lente, base de données, cache absent.' },
  { n: 5, key: 'download', name: 'Download', what: 'Le téléchargement : réception de la réponse.', slow: 'Page trop lourde, bande passante limitée.' },
] as const

const DOWNTIME = [
  { t: 'Disponibilité', d: 'Le pourcentage de temps en ligne sur 24 h, par domaine. Il suit la page d\'accueil du site. La moyenne de ses URL passe en second.' },
  { t: 'Pannes', d: 'Une panne s\'ouvre après un nombre d\'échecs de suite que vous réglez par URL (3 par défaut) : un échec isolé ne réveille personne. Elle se ferme à la première réussite.' },
  { t: 'Cause', d: 'Chaque incident garde sa cause : l\'étape où la requête s\'est arrêtée, ou le code reçu (503, 403, 404…).' },
  { t: 'Lenteurs', d: 'Un seuil par phase repère un site qui répond, mais mal : un TTFB qui passe de 150 ms à 2 s est un incident.' },
  { t: 'Historique', d: 'Moyenne, minimum, maximum ou chaque requête une à une, de 1 h à 30 jours. Export CSV et API JSON.' },
  { t: 'Alertes', d: 'Les abonnés d\'un domaine reçoivent un mail à la panne, puis un autre au retour.' },
]

// Barres d'historique d'exemple (72 tranches, synthétiques) : une panne en cours (les 8 dernières tranches, soit 64 / 72
// = 88,9 % de disponibilité) et une série de lenteurs.
const STRIP_DOWN = Array.from({ length: 72 }, (_, i) => (i >= 64 ? 'down' : i === 31 || i === 32 ? 'degraded' : 'up'))
const STRIP_SLOW = Array.from({ length: 72 }, (_, i) => (i >= 61 ? 'degraded' : 'up'))

const BENEFITS = [
  { t: 'Une commande', d: 'Après avoir rempli le fichier .env, « docker compose up -d » démarre la base, le collecteur, l\'API et l\'interface.' },
  { t: 'Des mesures qui restent chez vous', d: 'Chaque requête est enregistrée dans votre propre base PostgreSQL. Ni compte externe, ni traceur.' },
  { t: 'Vos noms internes', d: 'Avec le DNS du système, l\'outil surveille aussi les adresses qui n\'existent que dans votre réseau.' },
  { t: 'Une administration protégée', d: 'Adresse secrète et mot de passe pour ajouter, modifier ou supprimer des URL. Tout le monde peut consulter.' },
  { t: 'Sans page de présentation', d: 'En mode Interne, l\'accueil est directement la liste des domaines.' },
  { t: 'Alertes par mail', d: 'Les mails partent par votre propre serveur SMTP.' },
]
</script>

<template>
  <article class="pres">
    <!-- ---------------------------------------------------------------- -->
    <section class="opener">
      <div class="wrap open-grid">
        <div class="open-text">
          <h1>Les performances de votre site se dégradent{{ NBSP }}? Voyez à quelle étape.</h1>
          <p class="lead">
            ntwrkperf surveille la disponibilité de vos sites et de vos API. Chaque requête est découpée en cinq phases{{ NBSP }}:
            DNS, connexion, TLS, TTFB (l'attente du serveur) et Download (le téléchargement). Quand les performances se dégradent
            ou que le site tombe, vous savez où chercher.
          </p>
          <div class="cta">
            <NuxtLink :to="home" class="btn primary big">Voir le tableau de bord</NuxtLink>
            <a href="#interne" class="btn big">Entreprise / PME{{ NBSP }}: outil en interne</a>
          </div>
          <p v-if="site && site.monitors > 0" class="live">
            Cette instance surveille {{ plural(site.monitors, 'URL', 'URL') }} sur {{ plural(site.domains, 'domaine', 'domaines') }}
            et a enregistré {{ fmtInt(site.checks) }} requêtes.
          </p>
        </div>
        <LandingTrace class="demo" />
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="mesure" class="sec">
      <div class="wrap split">
        <div class="intro">
          <h2>Cinq phases : chacune désigne un suspect</h2>
          <p>
            Le temps total d'une requête ne dit pas où il se perd. ntwrkperf le découpe en cinq phases mesurées l'une
            après l'autre. Leur somme fait toujours le temps total, redirections comprises.
          </p>
          <p>
            Quand une requête n'aboutit pas, l'étape où elle s'est arrêtée est marquée « bloqué ici » : essayez l'état
            Bloquée dans l'exemple plus haut.
          </p>
        </div>
        <ol class="phases">
          <li v-for="p in PHASE_ROWS" :key="p.key">
            <span class="name"><span class="n num">{{ p.n }}</span><span class="sw" :style="{ background: `var(--phase-${p.key})` }" aria-hidden="true" />{{ p.name }}</span>
            <span class="what">{{ fr(p.what) }}</span>
            <span class="slow"><span class="lbl">Quand c'est long{{ NBSP }}: </span>{{ fr(p.slow) }}</span>
          </li>
        </ol>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="pannes" class="sec">
      <div class="wrap">
        <div class="split">
          <div class="intro">
            <h2>Uptime et downtime : sachez quand ça tombe, et pourquoi</h2>
            <p>
              Chaque domaine a sa disponibilité sur 24 h et son historique. Quand une URL tombe ou ralentit, un incident
              s'ouvre : on y lit sa durée, l'étape en cause et le code reçu.
            </p>
          </div>
          <div class="cards">
            <figure class="incident">
              <div class="inc-head">
                <p class="dom">exemple.fr</p>
                <StatusDot status="down" label />
              </div>
              <div class="strip" role="img" aria-label="Historique d'exemple sur 24 h : une lenteur, puis une panne de 8 tranches">
                <span v-for="(s, i) in STRIP_DOWN" :key="i" :class="s" />
              </div>
              <div class="inc-foot"><span>il y a 24 h</span><span>maintenant</span></div>
              <p class="cause"><strong class="down-t">Panne</strong> : timeout, bloqué à l'étape DNS</p>
              <p class="meta muted">3 échecs de suite · disponibilité sur 24 h : 88,9 %</p>
              <figcaption class="tag">Exemple de panne</figcaption>
            </figure>
            <figure class="incident">
              <div class="inc-head">
                <p class="dom">api.exemple.fr</p>
                <StatusDot status="degraded" label />
              </div>
              <div class="strip" role="img" aria-label="Historique d'exemple sur 24 h : les dernières tranches sont lentes">
                <span v-for="(s, i) in STRIP_SLOW" :key="i" :class="s" />
              </div>
              <div class="inc-foot"><span>il y a 24 h</span><span>maintenant</span></div>
              <p class="cause"><strong class="slow-t">Lenteur</strong> : TTFB 1,84 s, au-delà du seuil de 500 ms</p>
              <p class="meta muted">DNS, connexion et TLS restent normaux</p>
              <figcaption class="tag">Exemple de lenteur</figcaption>
            </figure>
          </div>
        </div>
        <dl class="ruled">
          <div v-for="d in DOWNTIME" :key="d.t">
            <dt>{{ d.t }}</dt>
            <dd>{{ fr(d.d) }}</dd>
          </div>
        </dl>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="vues" class="sec">
      <div class="wrap">
        <h2 class="solo">Une vue pour chaque façon de surveiller</h2>
        <p class="solo-p">
          Liste, ruche ou mur d'icônes (et une grille de cartes dans l'application) : choisissez l'affichage qui vous convient,
          la période (1 h à 30 jours) et le domaine que vous cherchez. Ce sont de vraies captures de l'application.
        </p>
        <LandingViews />
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="alertes" class="sec">
      <div class="wrap split flip">
        <div class="intro">
          <h2>Prévenu quand ça tombe, et quand ça revient</h2>
          <p>
            Abonnez une adresse à un domaine : un mail part quand une de ses URL tombe en panne, un autre quand elle est
            rétablie. Les URL d'un même domaine tombées ensemble font un seul mail. Si une grande partie des sites tombe
            d'un coup, le mail le dit : le problème vient probablement de la connexion de la surveillance.
          </p>
          <ul class="plain">
            <li>L'adresse doit être confirmée par un clic avant de recevoir quoi que ce soit.</li>
            <li>Chaque mail contient le lien pour se désabonner.</li>
            <li>Seules les pannes envoient un mail, pas les lenteurs.</li>
          </ul>
        </div>
        <div class="mails">
          <figure>
            <figcaption>Quand ça tombe (extrait)</figcaption>
            <pre><code>Objet : Panne : exemple.fr

Panne : exemple.fr

  Page d'accueil
  https://exemple.fr/
  En panne depuis 14:32 (3 échecs de suite)
  Cause : timeout, bloqué à l'étape DNS
  Mesures : DNS 10,0 s
  Détail : https://ntwrkperf.exemple/monitors/12</code></pre>
          </figure>
          <figure>
            <figcaption>Quand ça revient (extrait)</figcaption>
            <pre><code>Objet : Rétabli : exemple.fr

Rétabli : exemple.fr

  Page d'accueil
  https://exemple.fr/
  De nouveau en ligne à 14:51, après 19 min
  de panne (depuis 14:32)</code></pre>
          </figure>
          <p class="tag">Extraits de mails d'exemple</p>
        </div>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="admin" class="sec">
      <div class="wrap">
        <h2 class="solo">Une administration pour tout régler au même endroit</h2>
        <p class="solo-p">
          Les réglages se font depuis une adresse secrète, protégée par un mot de passe, sans toucher aux fichiers ni redémarrer.
          Les paramètres sont rangés par thème, avec une aide à côté de chaque réglage.
        </p>
        <figure class="admin-shot">
          <img src="/captures/parametres.png" width="1440" height="992" loading="lazy" decoding="async"
               :alt="fr('Les paramètres de l\'administration : cinq blocs, Surveillance, Notifications, Site public, Données, Système et sécurité, avec leurs pages')">
        </figure>
        <dl class="ruled">
          <div v-for="a in ADMIN" :key="a.t">
            <dt>{{ a.t }}</dt>
            <dd>{{ fr(a.d) }}</dd>
          </div>
        </dl>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="interne" class="sec">
      <div class="wrap">
        <h2 class="solo">Pour les entreprises et les PME : un outil à héberger chez vous</h2>
        <p class="solo-p">
          ntwrkperf est aussi un outil interne. Vous l'installez sur votre serveur, vos équipes surveillent leurs sites et
          leurs API, et les mesures restent dans votre base.
        </p>
        <dl class="ruled first">
          <div v-for="b in BENEFITS" :key="b.t">
            <dt>{{ b.t }}</dt>
            <dd>{{ fr(b.d) }}</dd>
          </div>
        </dl>
        <pre class="install" aria-label="Commandes d'installation"><code>git clone https://github.com/Tybbow/ntwrkperf.git
cd ntwrkperf
cp .env.example .env     <span class="c"># renseignez API_KEY, ADMIN_PATH et ADMIN_PASSWORD</span>
docker compose up -d --build</code></pre>
        <div class="cta">
          <NuxtLink to="/documentation" class="btn primary big">Lire la documentation</NuxtLink>
          <a href="https://github.com/Tybbow/ntwrkperf" target="_blank" rel="noopener" class="btn big">Code source sur GitHub</a>
        </div>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section id="faq" class="sec">
      <div class="wrap narrow">
        <h2 class="solo">Questions fréquentes</h2>
        <div class="faq">
          <details v-for="f in FAQ" :key="f.q">
            <summary>{{ fr(f.q) }}</summary>
            <p>{{ fr(f.a) }}</p>
          </details>
        </div>
      </div>
    </section>

    <!-- ---------------------------------------------------------------- -->
    <section class="close">
      <div class="wrap">
        <h2>Voyez-le travailler sur de vraies URL.</h2>
        <p>Le tableau de bord est ouvert : ce que vous y voyez est mesuré en ce moment.</p>
        <div class="cta">
          <NuxtLink :to="home" class="btn primary big">Voir le tableau de bord</NuxtLink>
          <NuxtLink to="/documentation" class="btn big">Lire la documentation</NuxtLink>
        </div>
      </div>
    </section>
  </article>
</template>

<style scoped>
.pres { --space: clamp(56px, 6vw, 96px); }
h1, h2 { font-family: var(--font-mono); font-weight: 600; letter-spacing: -0.03em; text-wrap: balance; }
.btn.big { padding: 12px 22px; font-size: var(--step-0); }
.cta { display: flex; flex-wrap: wrap; gap: 12px; }
.tag { margin: 0; font-size: var(--step--1); color: var(--ink-3); }

/* ---- premier écran ---- */
.opener { padding: clamp(40px, 5vw, 72px) 0 var(--space); }
/* Le texte et la démonstration se lisent ensemble dans le premier écran. Sous 1100 px, l'un sous l'autre. */
.open-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: clamp(36px, 5vw, 56px); align-items: center; }
@media (min-width: 1100px) { .open-grid { grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: clamp(40px, 4vw, 64px); } }
/* Sur un grand écran, le premier écran remplit la hauteur : le texte et la démonstration se centrent dedans. */
@media (min-width: 1100px) and (min-height: 760px) {
  .opener { min-height: calc(100svh - 60px); display: flex; align-items: center; }
  .opener .wrap { width: 100%; }
}
.opener h1 { margin: 0; max-width: 20ch; font-size: clamp(1.9rem, 3.3vw, 2.85rem); line-height: 1.08; }
.lead { margin: 24px 0 0; max-width: 56ch; font-size: var(--step-1); color: var(--ink-2); line-height: 1.55; text-wrap: pretty; }
.opener .cta { margin-top: 32px; }
.live { margin: 20px 0 0; font-size: var(--step--1); color: var(--ink-3); }
/* Téléphone : la démonstration doit se voir dès le premier écran, donc le haut de page se resserre. */
@media (max-width: 640px) {
  .opener { padding-top: 24px; }
  .open-grid { gap: 28px; }
  .lead { margin-top: 16px; font-size: var(--step-0); }
  .opener .cta { margin-top: 22px; }
  .btn.big { padding: 10px 18px; }
  .live { display: none; }
}

/* ---- sections ---- */
.sec { padding: var(--space) 0; border-top: 1px solid var(--line); scroll-margin-top: 60px; }
.split { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: 48px clamp(40px, 6vw, 96px); align-items: start; }
.intro h2, .solo { margin: 0; font-size: clamp(1.5rem, 2.6vw, 2.125rem); line-height: 1.15; }
.intro p { margin: 18px 0 0; max-width: 56ch; color: var(--ink-2); text-wrap: pretty; }
.solo-p { margin: 18px 0 40px; max-width: 66ch; color: var(--ink-2); text-wrap: pretty; }
/* Les sections alternent : l'objet à droite, puis à gauche. */
.flip { grid-template-columns: minmax(0, 7fr) minmax(0, 5fr); }
.flip .intro { order: 2; }
.flip .mails { order: 1; }
@media (max-width: 960px) {
  .split, .flip { grid-template-columns: minmax(0, 1fr); }
  .flip .intro, .flip .mails { order: 0; }
}

/* Les cinq phases : une séquence, donc numérotée. */
.phases { list-style: none; margin: 0; padding: 0; display: grid; }
.phases li {
  display: grid; grid-template-columns: 11rem minmax(0, 1fr) minmax(0, 1.1fr); gap: 4px 24px; padding: 18px 0;
  border-top: 1px solid var(--line-soft);
}
.phases li:last-child { border-bottom: 1px solid var(--line-soft); }
.name { display: flex; align-items: center; gap: 10px; font-family: var(--font-mono); font-weight: 600; }
.n { color: var(--ink-3); font-weight: 500; width: 1ch; }
.sw { width: 22px; height: 10px; border-radius: 2px; flex: none; }
.what { color: var(--ink); }
.slow { color: var(--ink-2); }
.lbl { display: none; color: var(--ink-3); }
@media (max-width: 760px) {
  .phases li { grid-template-columns: minmax(0, 1fr); }
  .lbl { display: inline; }
}

/* Uptime et downtime. */
.cards { display: grid; gap: 20px; }
.incident {
  margin: 0; padding: 22px 26px; display: grid; gap: 14px; background: var(--surface);
  border: 1px solid var(--line); border-radius: 10px;
}
.inc-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.dom { margin: 0; font-family: var(--font-mono); font-weight: 600; font-size: var(--step-1); }
.strip { display: flex; gap: 2px; height: 30px; }
.strip span { flex: 1 1 0; min-width: 0; border-radius: 1px; background: var(--up-bar); }
.strip .degraded { background: var(--degraded); }
.strip .down { background: var(--down); box-shadow: 0 0 6px rgb(255 93 93 / 0.45); }
.inc-foot { display: flex; justify-content: space-between; margin-top: -6px; font-size: var(--step--1); color: var(--ink-3); }
.cause { margin: 0; color: var(--ink); }
.down-t { color: var(--down); }
.slow-t { color: var(--degraded); }
.meta { margin: -6px 0 0; font-size: var(--step--1); }

/* Listes à filets : les points de la page « Pannes » et les atouts de « En interne ». */
.ruled { margin: clamp(40px, 5vw, 64px) 0 0; display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 7fr); gap: 0 clamp(40px, 6vw, 96px); }
.ruled div { padding: 18px 0; border-top: 1px solid var(--line-soft); }
.ruled dt { font-weight: 600; }
.ruled dd { margin: 4px 0 0; color: var(--ink-2); text-wrap: pretty; }
@media (max-width: 960px) { .ruled { grid-template-columns: minmax(0, 1fr); } }

/* Administration. */
.admin-shot { margin: 0; overflow-x: auto; border-radius: 10px; } /* sur téléphone : largeur lisible, défilement de côté */
.admin-shot img { display: block; width: 100%; min-width: 860px; height: auto; border: 1px solid var(--line); border-radius: 10px; background: var(--surface); }
#admin .ruled { margin-top: 32px; }

/* Alertes. */
.plain { margin: 20px 0 0; padding-left: 1.1em; color: var(--ink-2); display: grid; gap: 6px; max-width: 56ch; }
.mails { display: grid; gap: 22px; }
.mails figure { margin: 0; display: grid; gap: 8px; }
.mails figcaption { font-size: var(--step--1); color: var(--ink-2); }
.mails pre {
  margin: 0; padding: 18px 20px; overflow-x: auto; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
  font-family: var(--font-mono); font-size: var(--step--1); line-height: 1.7; color: var(--ink);
}

@media (max-width: 640px) {
  .mails pre, .install { white-space: pre-wrap; overflow-wrap: anywhere; }
}

/* En interne. */
.ruled.first { margin-top: 0; margin-bottom: 40px; }
.install { margin: 0 0 40px; padding: 18px 22px; max-width: 760px; overflow-x: auto; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); font-family: var(--font-mono); font-size: var(--step--1); line-height: 1.8; color: var(--ink); }
.install .c { color: var(--ink-3); }

/* Questions fréquentes. */
.narrow { max-width: 820px; }
.faq { margin-top: 32px; border-bottom: 1px solid var(--line-soft); }
.faq details { border-top: 1px solid var(--line-soft); }
.faq summary { position: relative; padding: 18px 40px 18px 0; cursor: pointer; list-style: none; font-weight: 600; }
.faq summary::-webkit-details-marker { display: none; }
.faq summary::after {
  content: ''; position: absolute; right: 6px; top: 24px; width: 8px; height: 8px;
  border-right: 2px solid var(--ink-2); border-bottom: 2px solid var(--ink-2); transform: rotate(45deg); transition: transform 150ms;
}
.faq details[open] summary::after { transform: rotate(-135deg); top: 28px; }
.faq summary:hover { color: var(--ink); text-decoration: underline; text-underline-offset: 3px; }
.faq p { margin: 0 0 20px; max-width: 64ch; color: var(--ink-2); text-wrap: pretty; }

/* Pour finir. */
.close { padding: var(--space) 0; border-top: 1px solid var(--line); }
.close h2 { margin: 0; font-size: clamp(1.75rem, 3.4vw, 2.75rem); line-height: 1.1; max-width: 22ch; }
.close p { margin: 16px 0 28px; max-width: 56ch; color: var(--ink-2); }
</style>
