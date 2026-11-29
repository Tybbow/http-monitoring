# Changelog

## 1.2.4 (28 novembre 2026)

- Erreurs : les messages ne décrivent plus le fonctionnement interne (« Introuvable », « Requête invalide », « Service momentanément indisponible »). Une adresse inconnue affiche une page « Page introuvable ». Les identifiants ne gardent que leurs chiffres en tête (`/monitors/109'` ouvre l'URL 109).
- API : liste blanche pour les paramètres (`range`, `tz`, `format`, `status`, `enabled`, `from`, `to`, `before`, `domain_id`, `monitor_id`). Une valeur non reconnue prend la valeur par défaut au lieu de renvoyer une erreur (`range=..//` donne 24 h).
- Ruche : remplie ligne par ligne, de haut en bas et de gauche à droite, au lieu d'une spirale depuis le centre. Les domaines en difficulté sont en haut à gauche ; les places libres restent en bas (avant, l'anneau incomplet se remplissait par le bas à gauche).
- Pied de page discret sur toutes les pages, sous le contenu : « Fait avec ♥ par Tybbow », centré, avec un lien vers le profil GitHub.
- Page d'une URL, graphique « Latence par phase » : glissière grise à droite pour zoomer depuis la base. En la descendant, le haut de l'axe baisse jusqu'à 5 ms (échelle logarithmique, calée sur les séries affichées dans la légende), pour qu'un timeout isolé (10 s) n'écrase pas les valeurs normales ; l'infobulle garde la valeur exacte. Double clic ou remontée de la glissière pour tout afficher.
- Page d'une URL, « Données brutes » : le graphique couvre toute la période choisie (1 h, 6 h ou 24 h), comme en mode moyenné, au lieu de commencer à la première requête. Le choix est gardé dans l'adresse (`?data=raw`).
- Page d'une URL : la barre d'historique (bulles vertes) a la même largeur que la zone de tracé du graphique, chaque bulle étant sous le point correspondant.
- Ruche : l'abréviation d'un domaine ignore les points (« x. » s'affiche « X »).
- PostgreSQL : mémoire partagée (`shm_size`) portée à 1 Go dans `docker-compose.yml`.

## 1.2.3 (28 novembre 2026)

- Page Domaines : pagination de la liste et de la grille, 25, 50 ou 100 domaines par page (25 par défaut, dernier choix mémorisé). Page et taille sont dans l'adresse (`?page=2&par=50`) ; chercher, trier ou changer d'affichage ramène à la première page. La ruche n'est pas paginée.
- Page d'une URL, configuration : ligne « Prochain poll » sous « Fréquence », avec un compte à rebours et l'heure prévue. « Aucun » quand l'URL est en pause ; en retard au-delà du délai maximum, la ligne le signale en jaune (le checker est peut-être arrêté).
- Graphiques de latence : un point isolé (par exemple le premier poll d'une URL, seul dans sa tranche) s'affiche en rond au lieu de disparaître, sur la page d'un domaine comme sur celle d'une URL.
- Ruche : l'intérieur d'une alvéole reste vert tant que le domaine répond. Avant, une disponibilité 24 h sous 99 % la teintait en rouge sombre jusqu'à 24 h après un retour à la normale ; la valeur reste dans l'infobulle.
- Lectures de l'API : fin des requêtes `NS_BINDING_ABORTED` visibles dans la console réseau (`/api/overview`, `/api/incidents`). Plusieurs composants lisaient la même adresse et chaque actualisation annulait la requête en cours des autres ; ils partagent maintenant la requête en cours.

## 1.2.2 (28 novembre 2026)

- Liste des domaines triable : un clic sur l'en-tête d'une colonne (Domaine, En ligne, Historique, p95, Dispo., En panne, Lente) trie en ordre croissant, un second clic inverse. Le tri est dans l'adresse (`?tri=p95&ordre=desc`) ; les valeurs absentes passent en dernier.
- La page Domaines (`/`) s'ouvre de nouveau sur la liste par défaut ; la ruche reste à un clic et le dernier affichage choisi est mémorisé.
- DNS : `DNS_SERVER` accepte aussi `systeme` (DNS de la machine, indispensable pour les noms internes d'une entreprise) et l'adresse IP d'un serveur DNS (`10.0.0.53`, `10.0.0.53:5353`). Le bouton « Tester » utilise désormais le même serveur DNS que le checker, et les erreurs DNS citent le serveur réellement interrogé. Une valeur vide reste `cloudflare` (le commentaire qui annonçait « vide = DNS du système » était faux).

## 1.2.1 (28 novembre 2026)

- La page Domaines (`/`) s'ouvre par défaut sur la vue Ruche. Le dernier affichage choisi (Liste, Grille ou Ruche) reste mémorisé, et `?vue=` l'emporte.

## 1.2.0 (28 novembre 2026)

- Vue « Ruche » sur la page Domaines (à côté de Liste et Grille, `?vue=ruche`) : une grande alvéole qui grandit avec le nombre de domaines, une alvéole par domaine (deux premières lettres) ; intérieur vert si le site est disponible, contour rouge (panne) ou jaune (lenteur), infobulle avec l'état de l'instant. Les domaines en difficulté sont au centre ; légende en haut.
- Page d'un domaine : le graphique « Latence p95 par URL » s'affiche aussi avec une seule URL, et un histogramme superposé compte les requêtes en échec (rouge) et lentes (jaune) par période.

## 1.1.0 (28 novembre 2026)

- Interface sombre « Veille » par défaut : bandeau en haut, état global à gauche.
- Cloche de notifications : derniers incidents, lu / non lu, fenêtre temporaire (rouge pour une panne, jaune pour une lenteur).
- Historique des domaines : le pas des tranches suit la fréquence de requêtes de chaque domaine et de chaque URL, ce qui supprime les faux « sans données » sur les URL interrogées peu souvent.
- Requête sans réponse (délai dépassé, connexion qui n'aboutit pas) : on affiche les phases atteintes et celle où ça bloque, au lieu de « sans données ». « Sans données » ne reste que pour un manque réel de requêtes.
- Disponibilité d'un domaine = celle de sa page d'accueil (chemin `/`) ; sans page d'accueil surveillée, moyenne des URL. La page du domaine affiche aussi la moyenne des URL. API : `uptime_24h` du domaine suit cette règle, nouveaux champs `uptime_source` et `uptime_urls_24h`. La disponibilité globale est la moyenne des sites.
- Requêtes : en-têtes de navigateur par défaut (User-Agent Chrome, Accept, Accept-Language, Sec-Ch-Ua, Sec-Fetch…) et HTTP/2. Corrige le 403 de leboncoin et le 429 d'Instagram. Les en-têtes d'une URL (`headers`) remplacent ceux par défaut.
- Domaines : le `www.` du début est ignoré (`www.exemple.fr` et `exemple.fr` forment un seul domaine ; les domaines existants sont renommés ou fusionnés au démarrage).
- Une URL déjà surveillée (même adresse, même méthode, même corps) est refusée à l'ajout et à la modification (erreur 409).
- Modification du nom d'une URL depuis « Modifier » (nom vide : l'URL).
- Méthodes HTTP limitées à GET et POST (HEAD, PUT, PATCH, DELETE et OPTIONS retirées de l'ajout d'URL et refusées par l'API).

## 1.0.0

Première version complète.

**Surveillance**
- Checker Go : requêtes HTTP/HTTPS à fréquence réglable par URL, mesure de chaque phase (DNS, connexion, TLS, TTFB, download), IP et serveur DNS (Cloudflare ou Google, variable `DNS_SERVER`).
- Détection d'incidents : panne et lenteur, après N vérifications de suite (réglable par URL).
- Conservation des requêtes 30 jours.

**Interface (Nuxt)**
- Domaines en liste ou en grille, recherche, historique, p95 et disponibilité 24 h, fenêtre au survol des URL en panne ou lentes.
- Page d'un domaine, page d'une URL (graphique par phase, p95, moyenne tronquée, données brutes, export CSV).
- Ajout, test, modification, pause et suppression d'URL.
- Incidents filtrables par état, domaine et période.
- Documentation intégrée (fonctionnement, mesures, API et scripts curl / Python / PowerShell).
- Données chargées depuis le navigateur, avec rond de chargement.

**API**
- Lecture ouverte via le port 3000, périodes `24h`, `yesterday`, `week` ou toute durée, fuseau `tz`.
- `/api/monitors/{id}/export` : toutes les requêtes d'une période en un appel (CSV ou JSON).

**Base de données**
- Index couvrants pour les calculs sur 24 h, réglages PostgreSQL calculés d'après `DB_MEMORY`.

**Limites connues**
- Aucune authentification : qui accède à l'application accède à toutes les données.
- Pas encore de notifications (Discord, webhook) à l'ouverture des incidents.
