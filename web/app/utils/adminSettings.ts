// Paramètres de l'administration : le menu (thèmes et pages) et les textes d'aide affichés à droite de chaque page.
// Ajouter une page de réglages : une entrée ici, un fichier dans pages/[espace]/parametres/<thème>/<page>.vue.
export interface SettingsItem { slug: string; label: string; summary: string }
export interface SettingsGroup { id: string; title: string; icon: 'probe' | 'bell' | 'globe' | 'data' | 'shield'; items: SettingsItem[] }
export interface HelpEntry { term: string; text: string }

export const settingsMenu: SettingsGroup[] = [
  {
    id: 'surveillance', title: 'Surveillance', icon: 'probe', items: [
      { slug: 'identifiants', label: 'Identifiants', summary: 'Authentification des URL (Basic, Bearer, en-tête)' },
      { slug: 'valeurs-par-defaut', label: 'Valeurs par défaut', summary: 'Ce que propose l\'ajout d\'une URL' },
      { slug: 'dns', label: 'Résolution DNS', summary: 'Serveur DNS interrogé par les requêtes' },
    ],
  },
  {
    id: 'notifications', title: 'Notifications', icon: 'bell', items: [
      { slug: 'mail', label: 'Envoi des mails', summary: 'Serveur SMTP, mail de test' },
      { slug: 'connecteurs', label: 'Connecteurs', summary: 'Webhook, Slack, Discord, Teams, Telegram, ntfy' },
      { slug: 'abonnes', label: 'Abonnés', summary: 'Adresses abonnées aux alertes' },
    ],
  },
  {
    id: 'site', title: 'Site public', icon: 'globe', items: [
      { slug: 'mode', label: 'Mode du site', summary: 'Public ou interne' },
      { slug: 'adresse', label: 'Adresse et référencement', summary: 'PUBLIC_URL, robots.txt, sitemap.xml' },
    ],
  },
  {
    id: 'donnees', title: 'Données', icon: 'data', items: [
      { slug: 'base', label: 'Base de données', summary: 'Taille, mesures, conservation' },
      { slug: 'pages', label: 'Pages gardées', summary: 'Réponses des serveurs, durée de conservation' },
    ],
  },
  {
    id: 'systeme', title: 'Système et sécurité', icon: 'shield', items: [
      { slug: 'acces', label: 'Accès à l\'administration', summary: 'Session, mot de passe, essais' },
      { slug: 'cles', label: 'Clés et chiffrement', summary: 'Clé d\'API, SECRETS_KEY' },
      { slug: 'version', label: 'Version et état', summary: 'Version, vérificateur de mesures' },
    ],
  },
]

export const settingsPath = (root: string, g: SettingsGroup, i: SettingsItem) => `${root}/parametres/${g.id}/${i.slug}`

export const settingsLabels = {
  title: 'Paramètres',
  intro: 'Tout ce qui se règle dans ntwrkperf, par thème. Les réglages venus du fichier .env sont affichés en lecture seule : ils changent dans le fichier, puis docker compose up -d.',
  menu: 'Menu des paramètres',
  all: 'Tous les paramètres',
  help: 'Aide',
  saved: 'Enregistré.',
  saving: 'Enregistrement…',
  save: 'Enregistrer',
  reset: 'Rétablir les valeurs d\'origine',
  fromEnv: 'défini dans .env',
  fromUi: 'choisi ici',
}

/** Textes d'aide, par page : un terme, puis ce qu'il change. */
export const settingsHelp: Record<string, HelpEntry[]> = {
  identifiants: [
    { term: 'À quoi ça sert', text: 'Un identifiant est créé une fois ici, puis choisi dans le formulaire de chaque URL qui en a besoin. La valeur secrète est chiffrée dans la base et n\'est jamais renvoyée : à la modification, un champ vide la conserve.' },
    { term: 'Basic', text: 'Nom d\'utilisateur et mot de passe, envoyés dans l\'en-tête Authorization.' },
    { term: 'Bearer', text: 'Un jeton d\'accès, envoyé dans « Authorization: Bearer … ».' },
    { term: 'En-tête', text: 'Un en-tête de votre choix (X-Api-Key…) dont la valeur est le secret.' },
    { term: 'Modifier un identifiant', text: 'Les URL qui l\'utilisent redémarrent avec la nouvelle valeur. Un identifiant encore utilisé ne peut pas être supprimé.' },
    { term: 'Clé de chiffrement', text: 'Sans SECRETS_KEY valide dans le .env, les requêtes qui dépendent d\'un identifiant ne partent pas (voir Clés et chiffrement).' },
  ],
  'valeurs-par-defaut': [
    { term: 'Portée', text: 'Ces valeurs préremplissent le formulaire d\'ajout d\'une URL et servent aux appels de l\'API qui omettent un champ. Les URL déjà créées ne changent jamais.' },
    { term: 'Fréquence', text: 'Une requête toutes les N secondes (de 5 à 86 400). 60 = une par minute.' },
    { term: 'Délai maximum', text: 'Au-delà, la requête est abandonnée et comptée en échec (de 1 à 300 secondes).' },
    { term: 'Redirections', text: 'Décoché : une redirection inattendue (page de connexion…) se voit au lieu d\'être suivie.' },
    { term: 'En-têtes de navigateur', text: 'User-Agent, Accept… : beaucoup de sites refusent les requêtes qui n\'en ont pas.' },
    { term: 'Incident après N échecs', text: 'Nombre d\'échecs de suite avant d\'ouvrir un incident et d\'envoyer l\'alerte.' },
    { term: 'Seuils de temps', text: 'En millisecondes, par phase. Une phase qui dépasse son seuil est signalée « lente ». Vide : phase non surveillée.' },
  ],
  dns: [
    { term: 'Qui est concerné', text: 'Toutes les mesures, le bouton « Tester » et la recherche d\'icônes interrogent le même serveur DNS. Le changement s\'applique en moins de dix secondes, sans redémarrage.' },
    { term: 'Cloudflare, Google', text: 'Résolveurs publics (1.1.1.1 et 8.8.8.8). Ils ne connaissent pas les noms internes.' },
    { term: 'DNS de la machine', text: 'Le choix des entreprises : seul le DNS de la machine connaît les noms internes (intranet.entreprise.local…). Dans Docker, c\'est le résolveur de Docker.' },
    { term: 'Adresse IP', text: 'Un serveur DNS précis (10.0.0.53, ou 10.0.0.53:5353). Une adresse IPv6 est acceptée.' },
    { term: 'Revenir au .env', text: 'Retire le choix fait ici : la variable DNS_SERVER du fichier .env s\'applique de nouveau.' },
  ],
  mail: [
    { term: 'Configuration', text: 'Le serveur d\'envoi se règle dans le fichier .env (SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASSWORD, SMTP_FROM). Le mot de passe n\'est jamais affiché ni stocké dans l\'interface.' },
    { term: 'Mail de test', text: 'Envoie un vrai mail avec la configuration actuelle : c\'est la façon de vérifier que les alertes partiront.' },
    { term: 'Adresse du site', text: 'PUBLIC_URL sert aux liens des mails (confirmation, désabonnement). Sans elle, l\'abonnement n\'est pas proposé aux visiteurs.' },
    { term: 'Fuseau horaire', text: 'Celui des heures écrites dans les mails. Il vient de la variable MAIL_TZ (Europe/Paris par défaut).' },
  ],
  connecteurs: [
    { term: 'À quoi ça sert', text: 'Envoyer les alertes de panne et de rétablissement vers un service de messagerie, en plus des mails. Un message par passage et par connecteur, qui regroupe les URL d\'un même domaine.' },
    { term: 'Webhook', text: 'Un POST en JSON (source, status, title, text, link, alerts) vers l\'adresse de votre choix : un serveur de supervision, un script, un outil d\'astreinte. Avec une clé de signature, l\'en-tête X-Ntwrkperf-Signature permet de vérifier l\'origine du message.' },
    { term: 'Slack, Discord, Teams', text: 'L\'adresse d\'un webhook entrant (Slack, Discord) ou d\'un flux « Workflows » (Teams). Celui qui connaît cette adresse peut écrire dans le salon : elle est chiffrée ici et ne s\'affiche plus.' },
    { term: 'Telegram', text: 'Le jeton du bot (@BotFather) et l\'identifiant de la conversation. Ajoutez le bot à la conversation, puis testez.' },
    { term: 'ntfy', text: 'Notifications sur téléphone ou ordinateur. Indiquez l\'adresse du sujet. Une panne arrive avec une priorité élevée.' },
    { term: 'Domaines', text: 'Un connecteur reçoit tous les domaines, ou seulement ceux que vous cochez. Il ne reçoit que les pannes arrivées après sa création.' },
    { term: 'Tester', text: 'Envoie un vrai message de test avec ce qui est saisi, sans enregistrer. Sur un connecteur enregistré, laisser un champ secret vide utilise la valeur enregistrée.' },
    { term: 'Si l\'envoi échoue', text: 'Le dernier résultat s\'affiche dans la liste. L\'envoi est retenté (30 s, 1 min, 2 min… jusqu\'à 15 min) pendant 24 heures, sans jamais envoyer deux fois le même message.' },
    { term: 'Clé de chiffrement', text: 'Sans SECRETS_KEY dans le .env, un connecteur ne peut pas être enregistré. Si la clé change, les connecteurs existants deviennent illisibles : il faut les saisir de nouveau.' },
  ],
  abonnes: [
    { term: 'Abonnement', text: 'Un visiteur s\'abonne aux pannes d\'un ou de plusieurs domaines, ou de tous. Il reçoit un mail de confirmation : sans clic sur le lien, il n\'est pas alerté.' },
    { term: 'En attente', text: 'L\'adresse n\'a pas encore confirmé. Elle ne reçoit aucune alerte.' },
    { term: 'Abonner une adresse', text: 'Aux alertes de tous les domaines. Le mail de confirmation part tout de suite.' },
    { term: 'Retirer', text: 'Supprime l\'abonnement sans prévenir la personne. Elle peut se réabonner.' },
  ],
  mode: [
    { term: 'Public', text: 'L\'accueil est une page de présentation (référencement, disponibilité, appel à l\'action). La liste des domaines passe à /domaines.' },
    { term: 'Interne', text: 'L\'accueil est la liste des domaines. robots.txt interdit l\'indexation : rien n\'est présenté aux moteurs de recherche.' },
    { term: 'Administration', text: 'Elle reste identique dans les deux modes : adresse secrète et mot de passe.' },
  ],
  adresse: [
    { term: 'PUBLIC_URL', text: 'Adresse publique du site (https://monitoring.exemple.com). Elle sert aux balises de partage, à l\'adresse canonique, au sitemap et aux liens des mails.' },
    { term: 'Où la changer', text: 'Dans le fichier .env, puis docker compose up -d web (et api checker pour les mails).' },
    { term: 'robots.txt et sitemap.xml', text: 'En mode public, les moteurs peuvent indexer le site et le sitemap liste la page de chaque domaine. En mode interne, tout est interdit.' },
    { term: 'HTTPS', text: 'L\'administration ne doit jamais circuler en clair : placez un serveur HTTPS devant l\'interface (voir « Mettre en ligne » dans le README).' },
  ],
  base: [
    { term: 'Mesures', text: 'Une ligne par requête effectuée. Le total est une estimation (instantanée, même sur des millions de lignes).' },
    { term: 'Taille', text: 'Taille de la base PostgreSQL sur le disque, index compris.' },
    { term: 'Conservation', text: 'Les mesures de plus de 30 jours sont supprimées chaque heure. La durée et l\'agrégation (précision réduite pour l\'historique long) deviendront réglables ici dans une prochaine version.' },
    { term: 'Sauvegarde', text: 'pg_dump depuis le conteneur db (voir le README). Les domaines, URL et réglages tiennent dans quelques dizaines de ko.' },
  ],
  pages: [
    { term: 'À quoi ça sert', text: 'Quand une requête échoue (503, texte attendu absent, maintenance…), la page reçue est gardée avec la mesure : on voit ce que le serveur a vraiment répondu. Elle est compressée (gzip) et coupée au-delà d\'un mégaoctet.' },
    { term: 'Requêtes réussies', text: 'Leur page n\'est gardée que pour une URL dont la case « Garder la page de chaque requête » est cochée, et seulement en mode interne. Elle disparaît au bout de la durée réglée ici.' },
    { term: 'Place', text: 'Une page compressée pèse quelques ko. Garder toutes les pages de beaucoup d\'URL rapides remplit le disque : gardez une durée courte et cochez la case des seules URL utiles.' },
    { term: 'Qui peut les voir', text: 'En mode interne, tous ceux qui voient le site (le bouton « Page » du tableau des requêtes). En mode public, personne sur le site : seule la clé d\'API les lit. Les valeurs des cookies ne sont pas gardées.' },
  ],
  acces: [
    { term: 'Adresse secrète', text: 'ADMIN_PATH : toute autre adresse répond 404. Elle n\'apparaît dans aucune page publique ni dans robots.txt.' },
    { term: 'Mot de passe', text: 'ADMIN_PASSWORD, 12 caractères au moins. Changer le mot de passe ou la clé d\'API ferme toutes les sessions.' },
    { term: 'Session', text: 'Un cookie signé, HttpOnly, SameSite=Strict, limité à l\'espace d\'administration, valable 8 heures.' },
    { term: 'Essais', text: 'Cinq mots de passe faux par adresse et par quart d\'heure, trente pour tout le site, puis blocage.' },
  ],
  cles: [
    { term: 'Clé d\'API', text: 'API_KEY : protège les écritures de l\'API et sert aux scripts (en-tête X-API-Key). Elle reste côté serveur : le navigateur ne la voit jamais.' },
    { term: 'SECRETS_KEY', text: 'Chiffre les identifiants dans la base (AES-256-GCM). 16 caractères au moins. À sauvegarder : sans elle, les identifiants existants ne se relisent plus.' },
    { term: 'En créer une', text: 'openssl rand -hex 32, puis dans le .env et docker compose up -d api checker.' },
  ],
  version: [
    { term: 'Version', text: 'Le numéro de la version installée. Les nouveautés sont dans le CHANGELOG du dépôt.' },
    { term: 'Vérificateur de mesures', text: 'Le service « checker » fait les requêtes. Il est jugé actif si la dernière mesure date de moins de trois fois la fréquence de l\'URL la plus rapide.' },
    { term: 'Mettre à jour', text: 'git pull, puis docker compose up -d --build. Les données sont dans un volume et restent.' },
  ],
}
