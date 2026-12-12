# Administration

[Français](#français) · [English](#english)

## Français

Ce guide décrit l'espace d'administration de ntwrkperf : ce qu'il contient, chaque thème des paramètres, les alertes et la conservation des données. L'installation et le fichier `.env` sont dans [INSTALL.md](INSTALL.md). La page **Documentation** du site explique les mesures, les graphiques et l'API.

![Paramètres de l'administration, rangés par thème](docs/captures/parametres.png)

### Accès et sécurité

L'espace d'administration est à l'adresse `/<ADMIN_PATH>`. Cette adresse n'est liée depuis aucune page et ne figure pas dans `robots.txt`. Toute autre adresse reçoit une erreur 404 : c'est une première protection, qui double celle du mot de passe.

- **Connexion** : `ADMIN_PASSWORD` seul. Après 5 erreurs, elle est bloquée un quart d'heure.
- **Session** : 8 heures, avec un cookie `HttpOnly` et `SameSite=Strict`, limité à l'espace d'administration. Changer `ADMIN_PASSWORD` ou `API_KEY` ferme toutes les sessions.
- **Écritures** : acceptées seulement depuis les pages du site (contrôle `Origin` en plus du cookie). Les pages publiques n'ont aucun bouton d'écriture.
- **Sur Internet** : placez un serveur HTTPS devant le site, pour que le mot de passe ne circule jamais en clair (voir [INSTALL.md](INSTALL.md), étape 5).

### Ce que contient l'administration

- **Tableau de bord** : domaines, URL actives ou en pause, requêtes, incidents ouverts, abonnés, taille de la base. Un bandeau prévient quand le checker ne répond plus.
- **URL surveillées** : ajouter, modifier, mettre en pause, supprimer. Chaque URL a ses cases **Panne** et **Lenteur**, avec une case « tout cocher » en tête de chaque colonne.
- **Groupes** : réunir des domaines sous un nom (voir plus bas).
- **Paramètres** : le sommaire ci-dessus, un bloc par thème, puis une page par réglage avec son aide à droite. Les réglages qui viennent du `.env` sont affichés en lecture seule. Les autres s'appliquent en quelques secondes, sans redémarrage.

| Thème | Pages | Ce qu'on y règle |
|---|---|---|
| Surveillance | Identifiants, Valeurs par défaut, Résolution DNS | Les identifiants des URL protégées (Basic, Bearer ou en-tête), chiffrés dans la base avec AES-256-GCM et `SECRETS_KEY`, jamais réaffichés. Changer une valeur met à jour toutes les URL qui l'utilisent. Les valeurs proposées à l'ajout d'une URL (fréquence, délai, redirections, alertes). Le serveur DNS principal et jusqu'à deux serveurs de secours, qui l'emportent sur `DNS_SERVER`. |
| Notifications | Alertes, Envoi des mails, Connecteurs, Abonnés | Les réglages communs des alertes (voir plus bas), le serveur SMTP avec un mail de test, les connecteurs de messagerie et la liste des abonnés. |
| Site public | Mode du site, Adresse et référencement | Le mode Public ou Interne (voir plus bas), l'adresse publique, `robots.txt` et `sitemap.xml`. |
| Données | Base de données, Pages gardées | La taille de chaque table, la durée de conservation des mesures et celle des pages gardées (voir plus bas). |
| Système et sécurité | Accès à l'administration, Clés et chiffrement, Version et état | La session et les essais de mot de passe, la présence des clés (jamais leur valeur), la version installée et l'état du checker (dernier battement, réseau). |

### Groupes

Un groupe réunit des domaines sous un nom, par exemple « Production » ou « Clients ». L'onglet **Groupes** de l'administration a deux parties :

- **Tous les groupes** : la liste, avec le nombre de domaines de chacun. On en choisit un en cliquant dessus, on en renomme un avec « Renommer » (Entrée enregistre, Échap annule), on en supprime un avec « Supprimer » (après confirmation : les domaines ne sont pas supprimés), et on en crée un en saisissant son nom (60 caractères au plus, unique sans tenir compte des majuscules, 200 groupes au plus).
- **Deux rectangles** : à gauche « Domaines » (ceux qui ne sont pas dans le groupe choisi), à droite le groupe. Chaque rectangle a un champ de recherche et un bouton « Tout sélectionner » (les domaines qui correspondent à la recherche). Un domaine sélectionné reste affiché quand on change la recherche : on peut chercher, sélectionner, chercher autre chose, sélectionner, puis cliquer une seule fois sur la flèche. On clique sur des domaines pour les sélectionner, puis sur la flèche vers la droite pour les ajouter, ou vers la gauche pour les retirer. Les flèches préparent le groupe : « Enregistrer les domaines » l'enregistre, et une notification le confirme. Les groupes modifiés et pas encore enregistrés sont marqués « non enregistré », et quitter la page demande confirmation.

Un domaine peut être dans plusieurs groupes. Supprimer un domaine le retire de ses groupes. Les groupes servent de filtre : quand il en existe, la liste des domaines a un sélecteur « Groupe » à côté de la recherche, qui s'applique aux quatre affichages (`?groupe=<identifiant>` dans l'adresse). La gestion des groupes n'est que dans l'administration, en mode interne comme en mode public, pour ne pas révéler l'adresse secrète.

### Alertes

Chaque URL a deux cases dans **URL surveillées** : **Panne** (l'URL ne répond plus) et **Lenteur** (elle répond, mais trop lentement). Les cases en haut de la liste les règlent d'un coup pour toutes les URL affichées, recherche et filtre compris. Les mêmes réglages sont dans le formulaire de l'URL, et leurs valeurs par défaut dans **Paramètres > Valeurs par défaut**.

- **Panne** : un incident s'ouvre après N échecs de suite (3 par défaut) et se ferme à la première réussite.
- **Lenteur** : au-delà des seuils réglés sur l'URL, phase par phase. Sans seuil Total, l'URL est comparée à son temps habituel : médiane et écart de ses requêtes réussies des 7 derniers jours, recalculés chaque heure, sans alerte avant 24 h de mesures. Dans **Paramètres > Notifications > Alertes**, la *sensibilité* (3 écarts habituels par défaut) et l'*écart minimal* (300 ms) règlent le déclenchement.
- **Certificat** : une alerte quand il passe sous le seuil orange, une sous le seuil rouge (30 et 7 jours par défaut). Les mêmes seuils colorent la date dans l'interface. Un certificat renouvelé repart de zéro.
- **Nom de domaine** : une alerte quand le nom de domaine approche de sa fin (30 et 7 jours par défaut). La date est lue une fois par jour dans l'annuaire public du registre (RDAP). Seul le nom du domaine lui est envoyé. Certaines extensions ne publient pas cette date. Elle s'affiche sur la page du domaine.
- **Maintenance** : dans « Réponse attendue » du formulaire d'une URL, un mot qui apparaît dans la page de maintenance. Si la réponse le contient, quel que soit le code, il n'y a ni incident ni alerte, et la page reçue est gardée.

Les alertes de certificat et de nom de domaine se coupent dans **Paramètres > Notifications > Alertes**.

### Mails et abonnés

Les alertes partent d'une boîte mail ordinaire. Le serveur se règle dans **Paramètres > Notifications > Envoi des mails** : serveur, port, identifiant, mot de passe, expéditeur. Un bouton essaie les valeurs du formulaire avant de les enregistrer. Le mot de passe est chiffré dans la base avec `SECRETS_KEY` et ne s'affiche plus. Tant que rien n'y est enregistré, les variables `SMTP_*` du `.env` s'appliquent, et « Revenir au .env » retire le réglage de l'administration.

Chacun s'abonne depuis la page d'un domaine. L'adresse ne reçoit rien tant qu'elle n'a pas cliqué sur le lien de confirmation, et chaque mail contient un lien pour arrêter les alertes. **Paramètres > Notifications > Abonnés** liste les abonnés et peut abonner une adresse à tous les domaines.

Les URL d'un même domaine tombées ensemble font un seul mail. Quand une grande partie des domaines tombe d'un coup, le mail l'annonce comme une panne générale probable, qui vient en général du réseau de la surveillance.

Pour que les mails n'arrivent pas en indésirables, le domaine de l'expéditeur doit publier un enregistrement SPF et signer ses mails avec DKIM.

### Connecteurs

Les mêmes alertes partent aussi vers un service de messagerie, sans serveur de mail : **webhook** (un POST en JSON, avec signature HMAC facultative), **Slack**, **Discord**, **Microsoft Teams** (flux « Workflows »), **Telegram** et **ntfy**.

Dans **Paramètres > Notifications > Connecteurs**, on ajoute un connecteur, on choisit tous les domaines ou seulement certains, et **Tester** envoie un vrai message avant d'enregistrer. L'adresse du webhook et les jetons sont chiffrés avec `SECRETS_KEY` (sans elle, un connecteur ne peut pas être enregistré) et ne s'affichent plus. Un envoi qui échoue est retenté (de 30 secondes à 15 minutes) pendant 24 heures, sans jamais arriver deux fois.

Un webhook reçoit :

```json
{"source": "ntwrkperf", "status": "down", "title": "Panne : exemple.fr", "text": "…", "link": "https://…/monitors/…",
 "mass": false, "sent_at": "2026-12-07T20:05:36Z",
 "alerts": [{"event": "down", "domain": "exemple.fr", "monitor_id": "JQnOb8zykC", "name": "Accueil",
             "url": "https://exemple.fr/", "cause": "timeout", "started_at": "…"}]}
```

`status` vaut `down`, `resolved` ou `test`. Avec une clé de signature, l'en-tête `X-Ntwrkperf-Signature: sha256=…` porte le HMAC-SHA256 du corps.

### Fiabilité de la surveillance

- **Garde-fou « panne de mon réseau »** : quand une mesure échoue, le checker vérifie qu'il atteint encore Internet (connexion TCP vers 1.1.1.1, 8.8.8.8 et 9.9.9.9, ou vos adresses). S'il n'y arrive plus, c'est sa connexion qui est tombée, pas vos sites : la mesure est ignorée, sans incident ni alerte. Il ne s'active que si ces adresses ont déjà répondu une fois, donc une installation sans accès à Internet garde toutes ses alertes. Pour des sites internes, mettez l'adresse de votre passerelle.
- **Battement du checker** : le checker écrit un battement toutes les 15 secondes. Sans nouvelle depuis 3 minutes, l'API prévient, puis une seconde fois quand il reprend.
- **Réseau du checker** : si son réseau reste interrompu plus de 2 minutes, l'API prévient aussi, puis au retour avec la durée de la coupure.

Ces messages partent vers les adresses « Alertes du système » (**Paramètres > Notifications > Alertes**, 5 au plus) et vers les connecteurs qui suivent tous les domaines. Un bandeau en haut du site le signale aussi, et **Paramètres > Système et sécurité > Version et état** montre l'état du checker.

### Conservation des données

Réglable dans **Paramètres > Données > Base de données**, qui affiche aussi la taille de chaque table.

| Niveau | Durée par défaut | Contenu |
|---|---|---|
| Mesures brutes | 40 jours | Une ligne par requête. 40 jours permettent de relever tout le mois précédent (`range=last_month`). |
| Résumés par heure | 6 mois | Par URL et par heure : requêtes, réussies, moyennes par phase, p95, minimum, maximum. |
| Résumés par jour | Sans limite | Les mêmes chiffres, par jour. |

Les mesures brutes sont rangées dans une table par jour (partitions PostgreSQL) : une lecture sur 24 h ne lit que deux jours, et les jours trop vieux sont supprimés d'un coup. Les résumés sont calculés avant toute suppression. Au-delà des mesures brutes, les graphiques et les statistiques se lisent dans les résumés : la disponibilité, le minimum et le maximum restent exacts, mais il n'y a plus de médiane, de p99 ni de filtre par code HTTP.

**Pages gardées** : une requête en échec garde la page reçue. Avec la case « Garder la page de chaque requête » d'une URL, les requêtes réussies gardent aussi la leur, 48 heures par défaut (de 1 heure à 30 jours, dans **Paramètres > Données > Pages gardées**). Le bouton « Page » du journal des requêtes les affiche, pour tous les visiteurs.

### Public ou interne

Le réglage **Mode du site** choisit ce que voient les visiteurs :

- **Interne** (par défaut) : `/` est la liste des domaines. Le site demande aux moteurs de recherche de ne pas l'indexer.
- **Public** : `/` est une page de présentation, avec ses balises de référencement et un `sitemap.xml` (les pages du site et celle de chaque domaine, pas celles des URL). La liste des domaines passe à `/domaines`. Le pied de page complet mène aux pages légales. Leur contenu (éditeur, contact, hébergeur) est dans `web/app/utils/legal.ts` : remplacez-le par le vôtre et faites relire les textes pour votre situation.

### Clé d'API et scripts

Les scripts utilisent la clé d'API (`API_KEY`) dans l'en-tête `X-API-Key`, à la même adresse que l'interface :

```sh
curl -X POST http://localhost:3000/api/monitors \
  -H "X-API-Key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://exemple.fr/", "name": "Accueil"}'
```

La lecture des données publiques ne demande aucune clé. Les adresses des abonnés, la configuration du mail, les réglages et les réglages de requête des URL (en-têtes, corps, IP imposée, identifiant, vérifications de la réponse) ne sont renvoyés qu'avec la clé. Les identifiants (`id`, `domain_id`, `monitor_id`…) sont des textes de 10 caractères (`JQnOb8zykC`), qu'on ne peut ni deviner ni énumérer.

La liste complète des appels est dans la page **Documentation** du site, section API. La page **Rapport** donne deux scripts (Python et PowerShell) qui relèvent la disponibilité et les mesures de tous les domaines, en CSV pour Power BI.

---

## English

This guide describes the ntwrkperf administration area: what it contains, each settings theme, alerts and data retention. Installation and the `.env` file are covered in [INSTALL.md](INSTALL.md#english). The site's **Documentation** page explains the measurements, the charts and the API.

> The interface is in French. Page and button names are given in French, with a translation.

![Administration settings, grouped by theme](docs/captures/parametres.png)

### Access and security

The administration area is at `/<ADMIN_PATH>`. That address is linked from no page and is not in `robots.txt`. Any other address gets a 404: a first protection, on top of the password.

- **Sign-in**: `ADMIN_PASSWORD` alone. After 5 wrong attempts, it is blocked for a quarter of an hour.
- **Session**: 8 hours, with an `HttpOnly`, `SameSite=Strict` cookie limited to the administration area. Changing `ADMIN_PASSWORD` or `API_KEY` closes every session.
- **Writes**: only accepted from the site's own pages (an `Origin` check on top of the cookie). Public pages have no write button at all.
- **On the Internet**: put an HTTPS server in front of the site so the password never travels in clear text (see [INSTALL.md](INSTALL.md#english), step 5).

### What the administration area contains

- **Tableau de bord** (dashboard): domains, active or paused URLs, requests, open incidents, subscribers, database size. A banner warns when the checker stops answering.
- **URL surveillées** (monitored URLs): add, edit, pause, delete. Each URL has its **Panne** (outage) and **Lenteur** (slowness) checkboxes, with a "check all" box at the top of each column.
- **Groupes** (groups): bring domains together under a name (see below).
- **Paramètres** (settings): the summary above, one block per theme, then one page per setting with its help on the right. Settings that come from `.env` are shown read-only. The others apply within seconds, without a restart.

| Theme | Pages | What you set there |
|---|---|---|
| Surveillance (monitoring) | Credentials, Defaults, DNS resolution | Credentials for protected URLs (Basic, Bearer or header), encrypted in the database with AES-256-GCM and `SECRETS_KEY`, never shown again. Changing a value updates every URL that uses it. The values offered when adding a URL (frequency, timeout, redirects, alerts). The primary DNS server and up to two fallbacks, which override `DNS_SERVER`. |
| Notifications | Alerts, Sending emails, Connectors, Subscribers | The shared alert settings (see below), the SMTP server with a test email, the messaging connectors and the subscriber list. |
| Site public (public site) | Site mode, Address and search engines | Public or Internal mode (see below), the public address, `robots.txt` and `sitemap.xml`. |
| Données (data) | Database, Kept pages | The size of each table, how long measurements are kept and how long kept pages are kept (see below). |
| Système et sécurité (system and security) | Access, Keys and encryption, Version and status | Session and password attempts, whether keys are set (never their value), the installed version and the checker's state (last heartbeat, network). |

### Groups

A group brings domains together under a name, for example "Production" or "Clients". The **Groupes** tab of the administration area has two parts:

- **Tous les groupes** (all groups): the list, with each group's number of domains. Click a group to choose it, rename one with "Renommer" (Enter saves, Escape cancels), remove one with "Supprimer" (after confirmation: its domains are not deleted), and create one by typing its name (60 characters at most, unique regardless of case, 200 groups at most).
- **Two rectangles**: on the left "Domaines" (those not in the chosen group), on the right the group. Each rectangle has a search box and a "Tout sélectionner" (select all) button (the domains that match the search). A selected domain stays displayed when the search changes: search, select, search for something else, select, then click the arrow once. Click domains to select them, then the right arrow to add them or the left arrow to remove them. The arrows only prepare the group: "Enregistrer les domaines" (save the domains) saves it, and a notification confirms it. Groups changed but not yet saved are marked "non enregistré" (unsaved), and leaving the page asks for confirmation.

A domain can be in several groups. Deleting a domain removes it from its groups. Groups work as a filter: when any exist, the domain list has a "Groupe" selector next to the search box, which applies to all four views (`?groupe=<identifier>` in the address). Groups are only managed in the administration area, in internal mode as in public mode, so the secret address is never revealed. in **URL surveillées**: **Panne** (outage: the URL stops answering) and **Lenteur** (slowness: it answers, but too slowly). The checkboxes at the top of the list set them for every displayed URL at once, search and filter included. The same settings are in the URL's form, and their defaults in **Paramètres > Valeurs par défaut** (defaults).

- **Outage**: an incident opens after N failures in a row (3 by default) and closes on the first success.
- **Slowness**: beyond the thresholds set on the URL, phase by phase. With no Total threshold, the URL is compared to its usual time: median and spread of its successful requests over the last 7 days, recomputed every hour, with no alert before 24 hours of measurements. In **Paramètres > Notifications > Alertes**, the *sensitivity* (3 usual spreads by default) and the *minimum gap* (300 ms) tune the trigger.
- **Certificate**: one alert when it goes under the orange threshold, one under the red threshold (30 and 7 days by default). The same thresholds colour the date in the interface. A renewed certificate starts over.
- **Domain name**: one alert when the domain name approaches its end (30 and 7 days by default). The date is read once a day from the registry's public directory (RDAP). Only the domain name is sent to it. Some extensions do not publish this date. It shows on the domain page.
- **Maintenance**: in the URL form's "Réponse attendue" (expected response), a word that appears on the maintenance page. If the response contains it, whatever the status code, there is no incident and no alert, and the received page is kept.

Certificate and domain name alerts can be turned off in **Paramètres > Notifications > Alertes**.

### Emails and subscribers

Alerts are sent from an ordinary mailbox. The server is set in **Paramètres > Notifications > Envoi des mails** (sending emails): server, port, login, password, sender. A button tries the form's values before saving them. The password is encrypted in the database with `SECRETS_KEY` and never shown again. While nothing is saved there, the `SMTP_*` variables of `.env` apply, and "Revenir au .env" (back to .env) removes the administration setting.

Anyone can subscribe from a domain's page. The address receives nothing until it clicks the confirmation link, and every email contains a link to stop the alerts. **Paramètres > Notifications > Abonnés** (subscribers) lists subscribers and can subscribe an address to every domain.

URLs of one domain that go down together make a single email. When a large share of domains goes down at once, the email flags it as a likely general outage, which usually comes from the monitoring side's network.

To keep emails out of spam folders, the sender's domain must publish an SPF record and sign its mail with DKIM.

### Connectors

The same alerts can also go to a messaging service, with no mail server: **webhook** (a JSON POST, with an optional HMAC signature), **Slack**, **Discord**, **Microsoft Teams** ("Workflows" flow), **Telegram** and **ntfy**.

In **Paramètres > Notifications > Connecteurs**, add a connector, choose all domains or only some, and **Tester** (test) sends a real message before you save. The webhook address and tokens are encrypted with `SECRETS_KEY` (without it, a connector cannot be saved) and never shown again. A failed delivery is retried (from 30 seconds up to 15 minutes) for 24 hours, and never arrives twice.

A webhook receives:

```json
{"source": "ntwrkperf", "status": "down", "title": "Panne : exemple.fr", "text": "…", "link": "https://…/monitors/…",
 "mass": false, "sent_at": "2026-12-07T20:05:36Z",
 "alerts": [{"event": "down", "domain": "exemple.fr", "monitor_id": "JQnOb8zykC", "name": "Accueil",
             "url": "https://exemple.fr/", "cause": "timeout", "started_at": "…"}]}
```

`status` is `down`, `resolved` or `test`. With a signing key, the `X-Ntwrkperf-Signature: sha256=…` header carries the HMAC-SHA256 of the body.

### Monitoring reliability

- **"My network is down" guard**: when a measurement fails, the checker checks that it can still reach the Internet (a TCP connection to 1.1.1.1, 8.8.8.8 and 9.9.9.9, or your own addresses). If it cannot, its own connection is down, not your sites: the measurement is ignored, with no incident or alert. It only applies once those addresses have answered at least once, so an installation without Internet access keeps all its alerts. For internal sites, enter your gateway's address.
- **Checker heartbeat**: the checker writes a heartbeat every 15 seconds. With no news for 3 minutes, the API warns, then once more when it resumes.
- **Checker network**: if its network stays down for more than 2 minutes, the API warns too, then again when it is back, with the outage duration.

These messages go to the "Alertes du système" (system alerts) addresses (**Paramètres > Notifications > Alertes**, 5 at most) and to the connectors that follow every domain. A banner at the top of the site shows it as well, and **Paramètres > Système et sécurité > Version et état** shows the checker's state.

### Data retention

Adjustable in **Paramètres > Données > Base de données** (database), which also shows the size of each table.

| Level | Default | Content |
|---|---|---|
| Raw measurements | 40 days | One row per request. 40 days let you export the whole previous month (`range=last_month`). |
| Hourly summaries | 6 months | Per URL and per hour: requests, successes, per-phase averages, p95, minimum, maximum. |
| Daily summaries | No limit | The same figures, per day. |

Raw measurements are stored in one table per day (PostgreSQL partitions): a 24-hour read only reads two days, and days that are too old are dropped at once. Summaries are computed before anything is deleted. Beyond the raw measurements, charts and statistics read the summaries: availability, minimum and maximum stay exact, but there is no median, p99 or HTTP status filter any more.

**Kept pages**: a failed request keeps the page it received. With a URL's "Garder la page de chaque requête" (keep every request's page) box, successful requests keep theirs too, for 48 hours by default (1 hour to 30 days, in **Paramètres > Données > Pages gardées**). The "Page" button of the request log shows them, to every visitor.

### Public or internal

The **Mode du site** (site mode) setting chooses what visitors see:

- **Internal** (default): `/` is the domain list. The site asks search engines not to index it.
- **Public**: `/` is a presentation page, with its search-engine tags and a `sitemap.xml` (the site's pages and each domain's page, not the URL pages). The domain list moves to `/domaines`. The full footer links to the legal pages, written in French for a French site. Their content (publisher, contact, host) is in `web/app/utils/legal.ts`: replace it with your own and have the texts reviewed for your situation.

### API key and scripts

Scripts use the API key (`API_KEY`) in the `X-API-Key` header, at the same address as the interface:

```sh
curl -X POST http://localhost:3000/api/monitors \
  -H "X-API-Key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/", "name": "Home"}'
```

Reading public data needs no key. Subscriber addresses, the mail configuration, the settings and the request settings of URLs (headers, body, forced IP, credential, response checks) are only returned with the key. Identifiers (`id`, `domain_id`, `monitor_id`…) are 10-character strings (`JQnOb8zykC`) that cannot be guessed or enumerated.

The full list of calls is on the site's **Documentation** page, API section. The **Rapport** (report) page gives two scripts (Python and PowerShell) that export the availability and measurements of every domain as CSV files for Power BI.
