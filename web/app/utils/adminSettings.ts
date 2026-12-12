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
      { slug: 'proxy', label: 'Proxy', summary: 'Sortie par un proxy, affichage de ses temps' },
    ],
  },
  {
    id: 'notifications', title: 'Notifications', icon: 'bell', items: [
      { slug: 'alertes', label: 'Alertes', summary: 'Lenteurs, certificats, noms de domaine, réseau du checker' },
      { slug: 'alertes-groupes', label: 'Alertes par groupe', summary: 'Règles de chaque groupe et qui est alerté' },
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
      { slug: 'base', label: 'Base de données', summary: 'Taille des tables, conservation des mesures' },
      { slug: 'pages', label: 'Pages gardées', summary: 'Réponses des serveurs, durée de conservation' },
    ],
  },
  {
    id: 'systeme', title: 'Système et sécurité', icon: 'shield', items: [
      { slug: 'acces', label: 'Accès à l\'administration', summary: 'Session, mot de passe, essais' },
      { slug: 'cles', label: 'Clés et chiffrement', summary: 'Clé d\'API, SECRETS_KEY' },
      { slug: 'journaux', label: 'Journaux', summary: 'Niveau, fichiers, rotation, archive pour le support' },
      { slug: 'version', label: 'Version et état', summary: 'Version, état et battement du checker' },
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
    { term: 'Serveurs de secours', text: 'Jusqu\'à deux serveurs de secours. Ils ne servent que si le principal ne répond pas (erreur, ou rien au bout de 3 secondes) : jamais quand le principal dit qu\'un nom n\'existe pas. Le temps perdu avec le principal est compté dans la phase DNS, et chaque requête note le serveur qui a répondu.' },
    { term: 'Revenir au .env', text: 'Retire le choix fait ici : la variable DNS_SERVER du fichier .env s\'applique de nouveau.' },
  ],
  alertesGroupes: [
    { term: 'Ce que montre cette page', text: 'Pour chaque groupe : quand il est en panne ou lent (règles ET / OU), ce que ses URL alertent par leurs propres cases, et qui reçoit : les connecteurs qui suivent le groupe, ses abonnés, et ce qui reçoit tout. C\'est une lecture : « Modifier » ouvre la fenêtre de réglage du groupe.' },
    { term: 'Reçoivent tout', text: 'Les connecteurs réglés sur « tous les domaines » et les abonnés « tous les domaines » reçoivent aussi les alertes de chaque groupe et de chaque URL.' },
    { term: 'Double alerte', text: 'Quand le groupe alerte et que ses URL ont encore leurs propres cases Panne ou Lenteur cochées, un incident touchant tout le groupe prévient deux fois : une fois pour le groupe, une fois par URL. Pour ne recevoir que celle du groupe, décochez les cases des URL (page URL surveillées).' },
    { term: 'Sans groupe', text: 'Les domaines qui ne sont dans aucun groupe n\'alertent que par les cases de leurs URL.' },
  ],
  journaux: [
    { term: 'Niveaux', text: 'Aucun : rien n\'est écrit. Erreurs : ce qui ne marche pas. Avertissements : ce qui mérite attention (DNS de secours utilisé, réseau du checker interrompu, échec de connexion à l\'administration, espace disque bas). Info (par défaut) : le démarrage et l\'arrêt, les réglages modifiés, les incidents, les alertes envoyées, les cumuls et les purges. Debug : en plus, chaque mesure et chaque appel de l\'API et du serveur web (beaucoup de lignes : à réserver à la recherche d\'un problème).' },
    { term: 'Services', text: 'api (l\'API), worker (le checker, qui fait les mesures), web (le serveur web de l\'interface) et bdd (les événements de la base de données vus par nos services : cumuls, purges, partitions). Les journaux internes de PostgreSQL ne se règlent pas d\'ici : ils sont dans « docker compose logs db ».' },
    { term: 'Fichiers et rotation', text: 'Un seul fichier (ntwrkperf.log) ou un fichier par service. Quand un fichier atteint la taille réglée, il devient .log.1, le précédent .log.2, etc. ; le plus ancien disparaît. Le nombre de fichiers compte le fichier courant. Chaque ligne reste aussi sur la sortie des conteneurs (docker compose logs).' },
    { term: 'Espace libre', text: 'Sous le minimum, les plus vieux fichiers tournés sont supprimés. S\'il en manque encore, les fichiers ne reçoivent plus rien (les conteneurs continuent d\'écrire sur leur sortie) jusqu\'au retour de l\'espace.' },
    { term: 'Jamais dans les journaux', text: 'Les mots de passe, jetons, clés et cookies ne sont jamais écrits, quel que soit le niveau : les champs qui portent ce genre de nom sont masqués.' },
    { term: 'Archive pour le support', text: 'Un zip de tous les fichiers, à joindre à une demande d\'aide. L\'anonymisation (activée par défaut) remplace les domaines, les URL, les adresses IP, les serveurs DNS et les adresses mail par des repères stables (domaine-001, ip-002…) : la même valeur a le même repère dans tous les fichiers, donc on peut suivre ce qui se passe sans rien révéler. Elle est faite au mieux : relisez l\'aperçu avant d\'envoyer.' },
    { term: 'Dossier', text: 'Les fichiers sont écrits dans le dossier donné par la variable LOG_DIR (docker-compose.yml : volume « logs »). Sans LOG_DIR, il n\'y a que la sortie des conteneurs.' },
  ],
  proxy: [
    { term: 'Qui est concerné', text: 'Les mesures, le bouton « Tester », la recherche d\'icônes, l\'annuaire des noms de domaine et les connecteurs sortent par le proxy. Le changement s\'applique en moins de dix secondes, sans redémarrage. Les envois de mail (SMTP) ne passent pas par un proxy HTTP.' },
    { term: 'Adresse', text: 'http://hôte:port ou https://hôte:port. Les identifiants ne se mettent pas dans l\'adresse : ils ont leurs propres champs. Le mot de passe est chiffré dans la base (SECRETS_KEY) et n\'est jamais réaffiché ; un champ laissé vide le conserve.' },
    { term: 'Exclusions', text: 'Les hôtes qui ne passent pas par le proxy : un hôte (wiki.entreprise.fr), un domaine et ses sous-domaines (entreprise.fr), une adresse, un réseau (10.0.0.0/8) ou * pour tout. Les adresses locales (localhost, 127.0.0.1) n\'y passent jamais.' },
    { term: 'Sans réglage ici', text: 'Les variables HTTP_PROXY, HTTPS_PROXY et NO_PROXY du .env s\'appliquent comme avant. « Revenir à l\'environnement » retire les réglages d\'ici.' },
    { term: 'Ce qui est mesuré', text: 'Derrière un proxy, le DNS mesuré est celui du nom du proxy (c\'est lui qui résout le site), l\'adresse notée est celle du proxy et la connexion est la connexion TCP au proxy. En HTTPS, le proxy répond ensuite à la demande CONNECT : ce temps-là est la réponse du proxy. En HTTP simple, il n\'y a pas de CONNECT.' },
    { term: 'Affichage', text: 'Les deux temps sont toujours enregistrés : changer d\'affichage ne perd rien et s\'applique aussi aux mesures passées. « Détaillé » montre la connexion au proxy et sa réponse comme deux phases, « Proxy » les réunit en une seule phase Proxy, « Aucun » les compte dans la phase Connexion, comme avant.' },
    { term: 'Réseau du checker', text: 'Derrière un proxy, le garde-fou « panne de mon réseau » teste le proxy lui-même et non plus des adresses publiques : un proxy injoignable est annoncé comme une interruption du réseau du checker, et les mesures en échec sont alors ignorées.' },
    { term: 'Tester', text: 'Se connecte au proxy, lui demande un tunnel et lit sa réponse : 200 (il accepte), 407 (identifiants refusés), 403 (destination interdite par ses règles). Rien d\'autre n\'est envoyé.' },
  ],
  alertes: [
    { term: 'Panne et lenteur', text: 'Chaque URL a deux cases dans la liste des URL : Panne (l\'URL ne répond plus) et Lenteur (elle répond, mais trop lentement). Les cases du haut de la liste les règlent pour toutes les URL affichées. Les alertes partent par mail et vers les connecteurs.' },
    { term: 'Une lenteur, c\'est quoi', text: 'Une durée au-delà des seuils réglés sur l\'URL (formulaire de l\'URL, panneau Alertes). Sans seuil Total, l\'URL est comparée à son temps habituel : médiane et écart des requêtes réussies des 7 derniers jours, recalculés chaque heure. L\'alerte ne s\'active qu\'après 24 h de mesures.' },
    { term: 'Sensibilité', text: 'Combien d\'écarts habituels au-dessus de la médiane avant de parler de lenteur. Plus c\'est grand, moins on est alerté. 3 convient à la plupart des sites.' },
    { term: 'Écart minimal', text: 'Une URL très régulière (100 ms, presque toujours) ne devient pas « lente » à 130 ms : il faut au moins cet écart en plus de la médiane.' },
    { term: 'Certificats', text: 'Une alerte est envoyée une fois quand le certificat d\'une URL passe sous le seuil orange, puis une fois sous le seuil rouge. Un certificat renouvelé repart de zéro. Les mêmes seuils colorent la date dans l\'interface.' },
    { term: 'Noms de domaine', text: 'La date de fin de chaque domaine est lue une fois par jour dans l\'annuaire public du registre (RDAP, la suite de WHOIS) : seul le nom du domaine part vers ce service. Une alerte au seuil orange, une au seuil rouge, puis plus rien jusqu\'au renouvellement. Certaines extensions ne publient pas la date : le domaine est alors simplement sans date, sans erreur. Un sous-domaine est ramené à son domaine principal.' },
    { term: 'Garde-fou du réseau', text: 'Quand une mesure échoue, le checker vérifie qu\'il atteint Internet (connexion TCP vers 1.1.1.1, 8.8.8.8 et 9.9.9.9, ou vos adresses). S\'il n\'y arrive plus, c\'est sa connexion qui est tombée, pas vos sites : les mesures en échec sont ignorées, sans incident ni alerte, et la page Version et état le dit. Si l\'interruption dure plus de 2 minutes, l\'API vous prévient (mail et connecteurs, voir Alertes du système), puis une seconde fois au retour du réseau, avec sa durée. Le garde-fou ne s\'active que si ces adresses ont déjà répondu : une installation sans accès à Internet ne perd rien de ses alertes. Mettez l\'adresse de votre passerelle si vos sites sont internes.' },
    { term: 'Alertes du système', text: 'Le checker écrit un battement toutes les 15 s. Sans nouvelle depuis 3 minutes, l\'API prévient par mail (les adresses réglées ici) et par les connecteurs qui suivent tous les domaines, puis à nouveau quand il reprend. Elle prévient aussi quand son réseau est interrompu depuis plus de 2 minutes, puis quand il revient. Pendant l\'arrêt, aucune mesure n\'est faite : aucune alerte de panne ne peut partir.' },
    { term: 'Maintenance', text: 'Une URL dont la réponse contient son mot de maintenance (formulaire de l\'URL, Réponse attendue) n\'a ni incident ni alerte, de pannes comme de lenteurs.' },
  ],
  mail: [
    { term: 'Configuration', text: 'Le serveur d\'envoi se règle ici : serveur, port, identifiant, mot de passe, expéditeur. Le mot de passe est chiffré dans la base avec SECRETS_KEY et n\'est jamais affiché ensuite. Un champ vide à la modification le conserve.' },
    { term: 'Fichier .env', text: 'Tant que rien n\'est enregistré ici, les variables SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASSWORD et SMTP_FROM s\'appliquent. Ce qui est enregistré ici les remplace ; « Revenir au .env » le retire. Le changement s\'applique en quelques secondes, sans redémarrage.' },
    { term: 'Mail de test', text: 'Envoie un vrai mail avec les valeurs du formulaire, avant même de les enregistrer : c\'est la façon de vérifier que les alertes partiront. En cas d\'échec, la raison donnée par le serveur est affichée (identifiants refusés, port fermé…).' },
    { term: 'Adresse de l\'interface', text: 'Sert aux liens des mails (confirmation, désabonnement, détail d\'une panne). Sans elle, l\'abonnement n\'est pas proposé aux visiteurs.' },
    { term: 'Fuseau horaire', text: 'Celui des heures écrites dans les mails (Europe/Paris par défaut).' },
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
    { term: 'HTTPS', text: 'L\'administration ne doit jamais circuler en clair : placez un serveur HTTPS devant l\'interface (voir l\'étape « Mettre en ligne » d\'INSTALL.md).' },
  ],
  base: [
    { term: 'Mesures', text: 'Une ligne par requête effectuée. Le total est une estimation (instantanée, même sur des millions de lignes).' },
    { term: 'Taille', text: 'Taille de la base PostgreSQL sur le disque, index compris.' },
    { term: 'Tables', text: 'La place prise par chaque table, index compris, de la plus grosse à la plus petite. Le nombre de lignes est une estimation de PostgreSQL, exact pour une petite table. Les mesures brutes (checks) forment une seule ligne : leurs partitions sont comptées ensemble.' },
    { term: 'Trois niveaux', text: 'Les mesures brutes (une ligne par requête) sont gardées 40 jours par défaut : c\'est de quoi relever tout le mois précédent. Ensuite, chaque heure puis chaque jour terminé est résumé en une ligne par URL (nombre de requêtes, moyennes par phase, minimum, maximum, p95), gardée 6 mois pour les heures, sans limite pour les jours.' },
    { term: 'Durées', text: 'Elles se comptent depuis maintenant. Les heures gardées doivent couvrir au moins les mesures brutes, et les jours au moins les heures. Heures à 0 : aucun résumé d\'une heure. Jours à 0 : gardés sans limite (une ligne par URL et par jour, soit quelques dizaines de ko par an et par URL).' },
    { term: 'Ce qui change avec l\'âge', text: 'Au-delà des mesures brutes, un graphique se lit par tranches d\'une heure, puis d\'un jour. Le minimum, le maximum et la disponibilité restent exacts. Le p95 d\'une tranche plus large est une moyenne des p95. Il n\'y a plus de médiane, de p99, de filtre par code HTTP ni de page des requêtes.' },
    { term: 'Une table par jour', text: 'Les mesures brutes sont rangées par jour (partitions PostgreSQL, checks_AAAAMMJJ). Lire 24 h ne touche que 2 jours de données, 30 jours en touchent 31, et supprimer les mesures trop vieilles revient à supprimer des jours entiers, sans alourdir la base.' },
    { term: 'Purge', text: 'Chaque heure, les tranches terminées sont d\'abord résumées, puis les jours plus vieux que la durée réglée sont supprimés. Si le résumé échoue, rien n\'est supprimé.' },
    { term: 'Sauvegarde', text: 'pg_dump depuis le conteneur db (voir « Sauvegarder » dans INSTALL.md). Les domaines, URL et réglages tiennent dans quelques dizaines de ko.' },
  ],
  pages: [
    { term: 'À quoi ça sert', text: 'Quand une requête échoue (503, texte attendu absent, maintenance…), la page reçue est gardée avec la mesure : on voit ce que le serveur a vraiment répondu. Elle est compressée (gzip) et coupée au-delà d\'un mégaoctet.' },
    { term: 'Requêtes réussies', text: 'Leur page n\'est gardée que pour une URL dont la case « Garder la page de chaque requête » est cochée. Elle disparaît au bout de la durée réglée ici.' },
    { term: 'Place', text: 'Une page compressée pèse quelques ko. Garder toutes les pages de beaucoup d\'URL rapides remplit le disque : gardez une durée courte et cochez la case des seules URL utiles.' },
    { term: 'Qui peut les voir', text: 'Tous ceux qui voient le site, en mode public comme en mode interne (le bouton « Page » du tableau des requêtes) : c\'est ce qui permet de montrer toutes les possibilités dans une démonstration. Pour une URL dont la réponse contient des données privées, ne cochez pas « Garder la page de chaque requête », et sachez qu\'une requête en échec garde toujours sa page. Les valeurs des cookies ne sont pas gardées.' },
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
