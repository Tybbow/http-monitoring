# Monitoring HTTP

**Français** · [English](README.en.md)

Un tableau de bord de supervision HTTP/HTTPS, en temps réel, à héberger soi-même.

Chaque requête est découpée phase par phase (**DNS, connexion TCP, TLS, attente du serveur, téléchargement**) : quand un site ralentit, on voit tout de suite si la cause est le DNS, le réseau, le chiffrement ou le serveur lui-même.

![Liste des domaines](docs/captures/liste.png)

## Pourquoi cet outil

- **Simple.** Une URL, une fréquence, c'est parti. Pas de dizaines d'options à régler.
- **Détaillé.** Chaque requête mesure séparément :
  - le temps de résolution DNS ;
  - le temps de connexion TCP ;
  - le temps de chiffrement (négociation TLS) ;
  - le temps de réponse du serveur (TTFB, jusqu'au premier octet) ;
  - le temps de téléchargement des données.

  S'y ajoutent le code HTTP, la taille de la réponse, l'adresse IP contactée, le serveur DNS utilisé et la date d'expiration du certificat. Quand l'URL redirige, chaque phase additionne toutes les étapes de la redirection : la somme des phases fait toujours le temps total.
- **Alerté.** Chacun s'abonne par mail aux pannes des domaines qui le concernent, directement depuis la page du domaine.
- **Lisible.** Les URL sont regroupées par domaine, avec quatre affichages : liste, grille, ruche et favicons.
- **Protégé.** Tout le monde peut consulter ; ajouter, modifier ou supprimer une URL passe par un espace d'administration (adresse secrète et mot de passe).
- **Interne ou public.** Un réglage choisit l'accueil : la liste des domaines (outil d'entreprise) ou une page de présentation pour le web.
- **Léger.** Un checker et une API en Go, PostgreSQL, une interface Nuxt. Le tout démarre avec Docker Compose.

## Fonctionnalités

- Sondes HTTP et HTTPS (`GET`, `HEAD`, `POST`, `PUT`, `PATCH`) : en-têtes modifiables, corps JSON, formulaire ou texte, IP imposée (comme `curl --resolve`, avec le bon `Host` et le bon certificat), IPv4 ou IPv6 imposé, certificat ignoré pour un serveur interne, authentification par identifiant chiffré (Basic, Bearer, en-tête).
- Réussite vérifiée : délai maximum, codes HTTP attendus (2xx/3xx par défaut, ou une liste, une classe, une plage : `200,204`, `2xx`, `200-299`), texte attendu ou interdit, expression régulière, conditions JSON (`$.status == "ok"`) et en-têtes de réponse attendus. Le texte attendu permet par exemple de surveiller une base de données à travers une page qui s'y connecte et répond « OK ».
- Requêtes présentées comme un navigateur (Chrome, HTTP/2) pour éviter les refus 403 ou 429 de certains sites.
- Serveur DNS au choix : Cloudflare, Google, celui de la machine (pour les noms internes d'une entreprise) ou une adresse IP.
- Disponibilité par site (page d'accueil) et par URL, médiane, moyenne tronquée, p95 et p99.
- Graphiques de latence par phase, historique sur 1 h, 6 h, 24 h, 7 jours ou 30 jours, en moyennes ou en données brutes (une requête, un point).
- Page **Rapport** : deux scripts (Python et PowerShell) qui récupèrent par l'API tous les domaines et toutes les URL avec leur disponibilité et leurs mesures d'hier et du mois précédent, en CSV pour Power BI, et la marche à suivre pour en faire un rapport.
- Export CSV ou JSON de chaque requête, ou des résumés par heure et par jour (`precision=hour` ou `day`) pour les périodes plus anciennes que les mesures brutes.
- Conservation en trois niveaux, réglable : mesures brutes 40 jours (de quoi relever le mois précédent avec `range=last_month`), résumés par heure 6 mois, résumés par jour sans limite.
- Seuils de lenteur par phase, incidents ouverts et fermés automatiquement. Une URL peut aussi alerter quand elle devient nettement plus lente que d'habitude : son temps habituel (médiane et écart des 7 derniers jours) se calcule tout seul, sans seuil à régler.
- Maintenance : un mot à saisir dans « Réponse attendue » ; si la réponse le contient, l'URL est en maintenance (ni incident ni alerte, page gardée, mention dans l'interface).
- Alertes de panne par mail : chacun s'abonne aux domaines qui le concernent (avec confirmation par mail), un seul mail par domaine pour plusieurs URL tombées ensemble, l'étape où la requête bloque indiquée dans le mail, et un avertissement quand une grande partie des domaines tombe d'un coup (problème probable côté surveillance).
- Expiration du certificat signalée en orange puis en rouge, avec des seuils réglables (30 et 7 jours par défaut), et une alerte une fois par seuil et par certificat.
- Bouton « Tester » pour essayer une URL avant de l'enregistrer, et « Interroger maintenant » pour mesurer une URL tout de suite (la mesure est enregistrée). Fréquence libre, en secondes (5 au minimum).
- Export des mesures et API JSON pour vos propres scripts (lecture libre, écriture avec la clé d'API).
- Espace d'administration : tableau de bord, gestion des URL, alertes par mail, réglages du site. Session de 8 heures, essais de mot de passe limités.
- Page de présentation pour un site public, avec ses balises de référencement (titre, description, Open Graph, données structurées, `sitemap.xml`).
- Détection des doublons (`www.` compris).
- Vue « Favicons » : un grand rectangle avec l'icône de chaque site. Le favicon est cherché automatiquement à l'ajout d'une URL (le plus net est gardé) et peut être saisi à la main.

| Ruche | Favicons |
|---|---|
| ![Vue ruche](docs/captures/ruche.png) | ![Vue favicons](docs/captures/favicons.png) |

| Page d'un domaine | Page d'une URL |
|---|---|
| ![Page d'un domaine, avec l'abonnement aux alertes par mail](docs/captures/domaine.png) | ![Détail d'une URL, données brutes](docs/captures/url.png) |

## Démarrage rapide

Il faut Docker et Docker Compose. Le guide [INSTALL.md](INSTALL.md) reprend l'installation pas à pas, de la configuration à la mise en ligne.

```sh
git clone https://github.com/Tybbow/ntwrkperf.git
cd ntwrkperf
cp .env.example .env     # puis renseignez API_KEY, ADMIN_PATH et ADMIN_PASSWORD
docker compose up -d --build
```

Ouvrez ensuite <http://localhost:3000>. Pour ajouter une première URL, allez à l'adresse secrète de l'administration : `http://localhost:3000/<ADMIN_PATH>`, puis saisissez `ADMIN_PASSWORD`.

La page **Documentation** de l'interface explique chaque indicateur, chaque graphique et l'API.

## Configuration

Les réglages se font dans le fichier `.env` :

| Variable | Défaut | Rôle |
|---|---|---|
| `API_KEY` | *(obligatoire)* | Clé partagée entre l'interface et l'API, jamais envoyée au navigateur. Elle sert aussi aux scripts (en-tête `X-API-Key`). |
| `ADMIN_PATH` | *(obligatoire)* | Adresse secrète de l'espace d'administration (`/<ADMIN_PATH>`) : 6 à 40 caractères, minuscules, chiffres, `-` et `_`. |
| `ADMIN_PASSWORD` | *(obligatoire)* | Mot de passe de l'espace d'administration : 12 caractères au moins. |
| `WEB_PORT` | `3000` | Port de l'interface. |
| `WEB_HOST` | `0.0.0.0` | Adresse d'écoute de l'interface. `127.0.0.1` derrière un serveur HTTPS placé sur la même machine. |
| `API_PORT` | `8080` | Port de l'API. |
| `API_HOST` | `127.0.0.1` | Adresse d'écoute de l'API : la machine seulement par défaut. |
| `SECRETS_KEY` | *(vide)* | Chiffre les identifiants (mots de passe, jetons) enregistrés dans l'administration : 16 caractères au moins (`openssl rand -base64 32`). Facultative tant que vous n'enregistrez aucun identifiant ; à sauvegarder avec le `.env` (sans elle, les identifiants sont illisibles). |
| `DNS_SERVER` | `cloudflare` | `cloudflare`, `google`, `systeme` ou une adresse IP (`10.0.0.53`). Une liste séparée par des virgules ajoute jusqu'à deux serveurs de secours (`systeme,cloudflare`) : ils ne servent que si le principal ne répond pas, jamais pour un nom qui n'existe pas. Réglable aussi dans l'administration. |
| `POSTGRES_PASSWORD` | *(obligatoire)* | Mot de passe de la base, fixé au premier démarrage. Une base créée avant la 1.8.3 avec l'ancien mot de passe par défaut : `POSTGRES_PASSWORD=monitoring`. |
| `DB_MEMORY` | `1g` | Mémoire de PostgreSQL ; ses réglages s'adaptent tout seuls. |
| `CORS_ORIGIN` | `*` | Origine autorisée à appeler l'API directement. |
| `SMTP_HOST` | *(vide)* | Serveur d'envoi des alertes par mail (OVH : `ssl0.ovh.net`). Vide : aucun mail. Ces réglages `SMTP_*`, `PUBLIC_URL` et `MAIL_TZ` servent tant que rien n'est enregistré dans l'administration. |
| `SMTP_PORT` | `465` | `465` (SSL dès la connexion) ou `587` (STARTTLS). |
| `SMTP_USER`, `SMTP_PASSWORD` | *(vides)* | Identifiants de la boîte d'envoi. |
| `SMTP_FROM` | `SMTP_USER` | Expéditeur, par exemple `ntwrkperf <notification@exemple.com>`. |
| `PUBLIC_URL` | `http://localhost:3000` | Adresse du site : liens des mails, balises de référencement, `sitemap.xml`. |
| `MAIL_TZ` | `Europe/Paris` | Fuseau horaire des heures écrites dans les mails. |

## Alertes par mail

Les alertes partent d'une boîte mail ordinaire. Le serveur d'envoi se règle dans l'administration, **Paramètres > Notifications > Envoi des mails** : serveur, port, identifiant, mot de passe, expéditeur, avec un bouton de test qui essaie les valeurs du formulaire avant de les enregistrer. Le mot de passe est chiffré dans la base avec `SECRETS_KEY` et ne s'affiche plus ensuite ; les changements s'appliquent en quelques secondes, sans redémarrage. Sans réglage enregistré, ce sont les variables du fichier `.env` qui s'appliquent, et « Revenir au .env » retire le réglage de l'administration.

1. Créez une boîte d'envoi, par exemple `notification@exemple.com`.
2. Renseignez-la dans l'administration, ou dans `.env` (exemple avec OVH) :

   ```sh
   SMTP_HOST=ssl0.ovh.net
   SMTP_PORT=465
   SMTP_USER=notification@exemple.com
   SMTP_PASSWORD=mot-de-passe-de-la-boite
   SMTP_FROM="ntwrkperf <notification@exemple.com>"
   PUBLIC_URL=https://monitoring.exemple.com
   ```

   `PUBLIC_URL` est l'adresse à laquelle les destinataires ouvrent l'interface : elle sert aux liens des mails.
3. Avec le `.env`, relancez l'API et le checker : `docker compose up -d api checker`.
4. Ouvrez l'espace d'administration, **Paramètres > Notifications > Envoi des mails**, et envoyez un mail de test.

Ensuite, chacun s'abonne depuis la page d'un domaine. L'adresse ne reçoit rien tant qu'elle n'a pas cliqué sur le lien de confirmation, et chaque mail contient un lien pour arrêter les alertes. La page Paramètres > Notifications > Abonnés liste les abonnés et permet d'abonner une adresse à tous les domaines.

Pour que les mails n'arrivent pas en indésirables, vérifiez que le domaine de l'expéditeur publie un enregistrement SPF et signe ses mails avec DKIM.

## Pannes, lenteurs, certificats et noms de domaine

Chaque URL a deux cases dans **URL surveillées** : **Panne** (l'URL ne répond plus) et **Lenteur** (elle répond, mais trop lentement). Les cases en haut de la liste les règlent d'un coup pour toutes les URL affichées (recherche et filtre compris). Les mêmes réglages sont dans le formulaire de l'URL, et leurs valeurs par défaut dans **Paramètres > Valeurs par défaut**.

- **Lenteur** : au-delà des seuils réglés sur l'URL par phase. Sans seuil Total, l'URL est comparée à son temps habituel : médiane et écart de ses requêtes réussies des 7 derniers jours, recalculés chaque heure, sans alerte avant 24 h de mesures. Dans **Paramètres > Notifications > Alertes**, la *sensibilité* (3 écarts habituels par défaut) et l'*écart minimal* (300 ms) règlent le déclenchement.
- **Certificat** : une alerte quand il passe sous le seuil orange, une sous le seuil rouge (30 et 7 jours par défaut, réglables au même endroit, et couleurs de l'interface). Un certificat renouvelé repart de zéro.
- **Nom de domaine** : une alerte quand le nom de domaine approche de sa fin (30 et 7 jours par défaut). La date de fin est lue une fois par jour dans l'annuaire public du registre (RDAP) : seul le nom du domaine lui est envoyé, et l'alerte se coupe dans **Paramètres > Notifications > Alertes**. Certaines extensions ne publient pas cette date. Elle s'affiche sur la page du domaine.
- **Maintenance** : dans « Réponse attendue » du formulaire d'une URL, un mot qui apparaît dans la page de maintenance. Si la réponse le contient, quel que soit le code, il n'y a ni incident ni alerte, et la page reçue est gardée.

## Fiabilité de la surveillance

- **Garde-fou « panne de mon réseau »** : quand une mesure échoue, le checker vérifie qu'il atteint encore Internet (connexion TCP vers 1.1.1.1, 8.8.8.8 et 9.9.9.9, ou vos adresses). Si ce n'est plus le cas, c'est sa connexion qui est tombée, pas vos sites : la mesure est ignorée, sans incident ni alerte, au lieu de déclarer tous les sites en panne. Il ne s'active que si ces adresses ont déjà répondu une fois : une installation sans accès à Internet garde toutes ses alertes. Réglable dans **Paramètres > Notifications > Alertes**. Si l'interruption dure plus de 2 minutes, l'API prévient (mêmes adresses et connecteurs que pour le battement), puis au retour du réseau avec sa durée.
- **Battement du checker** : le checker écrit un battement toutes les 15 secondes. Sans nouvelle depuis 3 minutes, l'API prévient par mail (adresses réglées dans la même page) et par les connecteurs qui suivent tous les domaines, puis une seconde fois quand il reprend. **Paramètres > Système > Version et état** montre son état.

## Connecteurs d'alerte

Les pannes et les rétablissements partent aussi vers un service de messagerie, sans serveur de mail : **webhook** (un POST en JSON, avec signature HMAC facultative, pour un outil de supervision ou un script), **Slack**, **Discord**, **Microsoft Teams** (flux « Workflows »), **Telegram** et **ntfy**.

Dans l'administration, **Paramètres > Notifications > Connecteurs** : on ajoute un connecteur, on choisit tous les domaines ou seulement certains, et le bouton **Tester** envoie un vrai message avant d'enregistrer. L'adresse du webhook et les jetons sont chiffrés dans la base avec `SECRETS_KEY` (la même que celle des identifiants : sans elle, un connecteur ne peut pas être enregistré) et ne s'affichent plus. Un message regroupe les URL d'un même domaine, comme le mail. Un envoi qui échoue est retenté (de 30 secondes à 15 minutes) pendant 24 heures, sans jamais arriver deux fois.

Un webhook reçoit :

```json
{"source": "ntwrkperf", "status": "down", "title": "Panne : exemple.fr", "text": "…", "link": "https://…/monitors/…",
 "mass": false, "sent_at": "2026-12-07T20:05:36Z",
 "alerts": [{"event": "down", "domain": "exemple.fr", "monitor_id": "JQnOb8zykC", "name": "Accueil",
             "url": "https://exemple.fr/", "cause": "timeout", "started_at": "…"}]}
```

`status` vaut `down`, `resolved` ou `test`. Avec une clé de signature, l'en-tête `X-Ntwrkperf-Signature: sha256=…` porte le HMAC-SHA256 du corps.

## Espace d'administration

L'espace d'administration est à l'adresse `/<ADMIN_PATH>`. Cette adresse n'est liée depuis aucune page, ne figure pas dans `robots.txt`, et toute autre adresse reçoit une erreur 404 : c'est une première protection, qui double celle du mot de passe.

![Paramètres de l'administration, rangés par thème](docs/captures/parametres.png)

- **Tableau de bord** : domaines, URL actives ou en pause, requêtes, incidents ouverts, abonnés, taille de la base. Un bandeau prévient quand le checker ne répond plus.
- **URL surveillées** : ajouter, modifier, mettre en pause, supprimer. Chaque URL a ses cases **Panne** et **Lenteur**, avec une case « tout cocher » en tête de chaque colonne. Les pages publiques n'ont aucun bouton d'écriture.
- **Paramètres** : le sommaire ci-dessus, un bloc par thème, puis une page par réglage avec son aide à droite et le menu de tous les thèmes à gauche. Ce que l'on peut y faire :
  - *Surveillance* : les **identifiants** (Basic, Bearer ou en-tête personnalisé, à choisir dans le formulaire de chaque URL, valeurs chiffrées dans la base avec AES-256-GCM et la clé `SECRETS_KEY`, jamais réaffichées, et changer une valeur met à jour toutes les URL qui l'utilisent), les **valeurs par défaut** de l'ajout d'une URL (fréquence, délai, redirections, alertes) et la **résolution DNS** (un serveur principal et jusqu'à deux de secours, choisis ici : ils l'emportent sur `DNS_SERVER` sans redémarrage).
  - *Notifications* : les **alertes** (sensibilité des lenteurs, certificats, noms de domaine, garde-fou du réseau du checker, adresses prévenues quand le checker s'arrête), l'**envoi des mails** (serveur SMTP et mail de test), les **connecteurs** (webhook, Slack, Discord, Teams, Telegram, ntfy) et les **abonnés** (qui reçoit quoi).
  - *Site public* : le **mode** Public ou Interne (voir ci-dessous), l'**adresse publique** et le référencement.
  - *Données* : la **base de données** (taille de chaque table, durée de conservation des mesures en trois niveaux) et les **pages gardées** (combien de temps la page d'une requête réussie est conservée).
  - *Système et sécurité* : l'**accès** à l'administration, les **clés** (leur présence seulement, jamais leur valeur), la **version** et l'état du checker (dernier battement, réseau).

  Les réglages qui viennent du `.env` sont affichés en lecture seule. Les autres s'appliquent en quelques secondes, sans redémarrage.

La connexion se fait avec `ADMIN_PASSWORD` seul. Après 5 erreurs, elle est bloquée un quart d'heure. La session dure 8 heures (cookie `HttpOnly`, `SameSite=Strict`, limité à l'espace d'administration) ; changer `ADMIN_PASSWORD` ou `API_KEY` ferme toutes les sessions. Les écritures ne sont acceptées que depuis les pages du site (contrôle `Origin` en plus du cookie).

**Les scripts** utilisent la clé d'API dans l'en-tête `X-API-Key`, à la même adresse que l'interface :

```sh
curl -X POST http://localhost:3000/api/monitors \
  -H "X-API-Key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://exemple.fr/", "name": "Accueil"}'
```

Les identifiants (`id`, `domain_id`, `monitor_id`…) sont des textes de 10 caractères (`JQnOb8zykC`), pas des nombres : on ne peut ni les deviner ni les énumérer. La lecture des données publiques ne demande aucune clé. Les adresses des abonnés, la configuration du mail et les réglages de requête des URL (en-têtes, corps, IP imposée, identifiant, vérifications de la réponse) ne sont renvoyés qu'avec la clé.

## Public ou interne

Le réglage **Page d'accueil** des Paramètres de l'administration choisit ce que voient les visiteurs :

- **Interne** (par défaut) : `/` est la liste des domaines, sans page de présentation. Le site demande aux moteurs de recherche de ne pas l'indexer.
- **Public** : `/` est une page de présentation, avec ses balises de référencement et un `sitemap.xml` (la présentation, la liste, la documentation, les incidents et la page de chaque domaine, pas celles des URL) ; la liste des domaines passe à `/domaines`. Le pied de page est complet (description, vues, ressources) et mène aux pages légales : mentions légales, confidentialité et CGU. Leur contenu (éditeur, contact, hébergeur) est dans `web/app/utils/legal.ts` : remplacez-le par le vôtre, et faites relire les textes pour votre situation. En mode interne, le pied de page reste d'une ligne.

## Mettre en ligne

Le mot de passe de l'administration ne doit jamais circuler en clair : sur Internet, placez devant l'interface un serveur HTTPS. Avec nginx (le certificat vient de Let's Encrypt, par exemple avec `certbot --nginx`) :

```nginx
server {
    listen 443 ssl;
    server_name monitoring.exemple.com;
    # ssl_certificate et ssl_certificate_key : voir certbot

    gzip on;                 # l'interface ne compresse pas elle-même ses réponses
    gzip_vary on;
    gzip_types text/css application/javascript application/json application/xml image/svg+xml;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Les trois `proxy_set_header` comptent : `X-Forwarded-Proto` rend le cookie de session `Secure`, `X-Forwarded-For` donne la vraie adresse du visiteur à la limite d'essais de mot de passe (seule sa dernière valeur compte, et seulement quand la connexion vient d'une adresse locale ou privée : un visiteur qui écrit lui-même cet en-tête ne change pas d'adresse), et `Host` permet le contrôle de l'origine des écritures. Avec Caddy, `encode zstd gzip` et `reverse_proxy 127.0.0.1:3000` suffisent.

Dans `.env` : `WEB_HOST=127.0.0.1` (l'interface n'écoute plus que la machine), `PUBLIC_URL=https://monitoring.exemple.com`, et un `ADMIN_PASSWORD` long. L'API écoute déjà sur la machine seulement (`API_HOST`), et la base aussi.

## Optimisation de PostgreSQL

PostgreSQL ne tient pas compte de la mémoire accordée à son conteneur : sans réglage, il garde ses valeurs par défaut (128 Mo de cache), même sur une grosse machine. Ici, le script [`db/tune.sh`](db/tune.sh) lit la mémoire du conteneur au démarrage et en déduit les réglages.

Pour changer la mémoire, il suffit de modifier `DB_MEMORY` dans `.env` (`512m`, `1g`, `2g`, `4g`…), puis de redémarrer la base :

```sh
docker compose up -d db
```

La valeur alimente `mem_limit` du service `db` dans `docker-compose.yml` :

```yaml
db:
  mem_limit: ${DB_MEMORY:-1g}
  shm_size: 1024mb
```

Réglages calculés à partir de cette mémoire :

| Paramètre | Valeur | Rôle |
|---|---|---|
| `shared_buffers` | 25 % de la mémoire | Cache propre à PostgreSQL. |
| `effective_cache_size` | 70 % de la mémoire | Estimation du cache total (système compris), utilisée pour choisir les plans de requête. |
| `work_mem` | 40 % de la mémoire ÷ 40 connexions (4 à 64 Mo) | Mémoire par tri ou agrégat : les calculs de p95 et des séries trient beaucoup de lignes. |
| `maintenance_work_mem` | 1/16 de la mémoire (32 à 512 Mo) | Nettoyage (`VACUUM`) et création d'index. |
| `max_connections` | 40 | API et checker, avec de la marge. |
| `random_page_cost`, `effective_io_concurrency` | 1.1, 200 | Adaptés à un disque SSD. |
| `wal_compression` | `on` | Journal de transactions plus compact. |

Pour voir les valeurs retenues :

```sh
docker compose logs db | grep tune.sh
```

Les journaux affichent une ligne de la forme `tune.sh : 1024 Mo -> shared_buffers=256MB …`. Augmentez la mémoire si les pages sur 7 ou 30 jours deviennent lentes avec beaucoup d'URL.

## Architecture

```
navigateur ──► web (Nuxt, :3000) ──► api (Go, :8080) ──► PostgreSQL 17
                                                            ▲
                                      checker (Go) ─────────┘
                                      interroge les URL, enregistre les mesures
                                      et envoie les alertes par mail
```

- `cmd/checker` : planifie et exécute les requêtes, ouvre les incidents et envoie les alertes.
- `cmd/api` : API JSON lue par l'interface.
- `internal/probe` : la mesure phase par phase (`net/http` + `httptrace`).
- `internal/mail` : l'envoi des mails (SMTP, SSL ou STARTTLS).
- `web/` : l'interface Nuxt 4.

## Limites de cette version

- **Un seul administrateur.** Un mot de passe unique ouvre l'administration : pas de comptes ni de rôles. La consultation est libre pour tous ceux qui atteignent le site ; sur Internet, placez-le derrière HTTPS (voir « Mettre en ligne »).
- **Alertes** : pannes, lenteurs (case à cocher par URL, désactivée par défaut), expiration de certificat et de nom de domaine, par mail et vers les connecteurs (webhook, Slack, Discord, Teams, Telegram, ntfy). Pas de ping, de TCP ni de comparaison de plusieurs DNS.
- Sondes HTTP seulement : pas de ping, TCP ou base de données en direct.

## Licence

Copyright (C) 2026 Tybbow. Publié sous licence [GNU AGPL 3.0](LICENSE).

Vous pouvez utiliser ntwrkperf, l'installer chez vous ou dans une entreprise, le modifier et le redistribuer. Si vous distribuez une version modifiée, ou si vous la proposez comme service en ligne à d'autres personnes, vous devez publier son code source complet sous la même licence, en indiquant ce que vous avez modifié. Les versions publiées jusqu'à la 1.6.3 incluse restent sous licence MIT.

Le nom « ntwrkperf » et son logo ne font pas partie de la licence : une version modifiée doit porter un autre nom.
