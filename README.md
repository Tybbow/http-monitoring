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

  S'y ajoutent le code HTTP, la taille de la réponse, l'adresse IP contactée, le serveur DNS utilisé et la date d'expiration du certificat.
- **Lisible.** Les URL sont regroupées par domaine, avec quatre affichages : liste, grille, ruche et favicons.
- **Léger.** Un checker et une API en Go, PostgreSQL, une interface Nuxt. Le tout démarre avec Docker Compose.

## Fonctionnalités

- Sondes HTTP et HTTPS en `GET` ou `POST`, avec en-têtes et corps personnalisés.
- Réussite vérifiée sur trois critères : délai maximum, code HTTP attendu (2xx/3xx par défaut, ou un code précis) et texte attendu dans la réponse. Le texte attendu permet par exemple de surveiller une base de données à travers une page qui s'y connecte et répond « OK ».
- Requêtes présentées comme un navigateur (Chrome, HTTP/2) pour éviter les refus 403 ou 429 de certains sites.
- Serveur DNS au choix : Cloudflare, Google, celui de la machine (pour les noms internes d'une entreprise) ou une adresse IP.
- Disponibilité par site (page d'accueil) et par URL, médiane, moyenne tronquée, p95 et p99.
- Graphiques de latence par phase, historique sur 1 h, 6 h, 24 h, 7 jours ou 30 jours.
- Seuils de lenteur par phase, incidents ouverts et fermés automatiquement.
- Alertes de panne par mail : chacun s'abonne aux domaines qui le concernent (avec confirmation par mail), un seul mail par domaine pour plusieurs URL tombées ensemble, l'étape où la requête bloque indiquée dans le mail, et un avertissement quand une grande partie des domaines tombe d'un coup (problème probable côté surveillance).
- Expiration du certificat signalée en orange à moins de 30 jours, en rouge à moins de 7.
- Bouton « Tester » pour essayer une URL avant de l'enregistrer.
- Export des mesures et API JSON pour vos propres scripts.
- Détection des doublons (`www.` compris).
- Vue « Favicons » : un grand rectangle avec l'icône de chaque site. Le favicon est cherché automatiquement à l'ajout d'une URL (le plus net est gardé) et peut être saisi à la main.

| Ruche | Page d'une URL |
|---|---|
| ![Vue ruche](docs/captures/ruche.png) | ![Détail d'une URL](docs/captures/url.png) |

## Démarrage rapide

Il faut Docker et Docker Compose.

```sh
git clone https://github.com/Tybbow/http-monitoring.git
cd http-monitoring
cp .env.example .env
docker compose up -d --build
```

Ouvrez ensuite <http://localhost:3000> et ajoutez une première URL.

La page **Documentation** de l'interface explique chaque indicateur, chaque graphique et l'API.

## Configuration

Les réglages se font dans le fichier `.env` :

| Variable | Défaut | Rôle |
|---|---|---|
| `API_KEY` | *(obligatoire)* | Clé partagée entre l'interface et l'API, jamais envoyée au navigateur. |
| `WEB_PORT` | `3000` | Port de l'interface. |
| `API_PORT` | `8080` | Port de l'API. |
| `DNS_SERVER` | `cloudflare` | `cloudflare`, `google`, `systeme` ou une adresse IP (`10.0.0.53`). |
| `POSTGRES_PASSWORD` | `monitoring` | Mot de passe de la base. |
| `DB_MEMORY` | `1g` | Mémoire de PostgreSQL ; ses réglages s'adaptent tout seuls. |
| `CORS_ORIGIN` | `*` | Origine autorisée à appeler l'API directement. |
| `SMTP_HOST` | *(vide)* | Serveur d'envoi des alertes par mail (OVH : `ssl0.ovh.net`). Vide : aucun mail. |
| `SMTP_PORT` | `465` | `465` (SSL dès la connexion) ou `587` (STARTTLS). |
| `SMTP_USER`, `SMTP_PASSWORD` | *(vides)* | Identifiants de la boîte d'envoi. |
| `SMTP_FROM` | `SMTP_USER` | Expéditeur, par exemple `Monitoring <notification@exemple.com>`. |
| `PUBLIC_URL` | `http://localhost:3000` | Adresse de l'interface, pour les liens des mails. |
| `MAIL_TZ` | `Europe/Paris` | Fuseau horaire des heures écrites dans les mails. |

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
  shm_size: 256mb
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
                                      interroge les URL et enregistre les mesures
```

- `cmd/checker` : planifie et exécute les requêtes.
- `cmd/api` : API JSON lue par l'interface.
- `internal/probe` : la mesure phase par phase (`net/http` + `httptrace`).
- `web/` : l'interface Nuxt 4.

## Limites de cette version

- **Pas d'authentification.** Toute personne qui atteint l'interface voit tout et peut ajouter des URL. L'outil est pensé pour un réseau interne : ne l'exposez pas sur Internet tel quel.
- **Alertes par mail seulement** : pas encore de Slack, Discord ou webhook. Les lenteurs ne sont visibles que dans l'interface.
- Sondes HTTP seulement : pas de ping, TCP ou base de données en direct.

## Licence

[MIT](LICENSE)
