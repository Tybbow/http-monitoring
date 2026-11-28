# Monitoring HTTP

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
- **Lisible.** Les URL sont regroupées par domaine, avec trois affichages : liste, grille et ruche.
- **Léger.** Un checker et une API en Go, PostgreSQL, une interface Nuxt. Le tout démarre avec Docker Compose.

## Fonctionnalités

- Sondes HTTP et HTTPS en `GET` ou `POST`, avec en-têtes et corps personnalisés.
- Réussite vérifiée sur trois critères : délai maximum, code HTTP attendu (2xx/3xx par défaut, ou un code précis) et texte attendu dans la réponse. Le texte attendu permet par exemple de surveiller une base de données à travers une page qui s'y connecte et répond « OK ».
- Requêtes présentées comme un navigateur (Chrome, HTTP/2) pour éviter les refus 403 ou 429 de certains sites.
- Serveur DNS au choix : Cloudflare, Google, celui de la machine (pour les noms internes d'une entreprise) ou une adresse IP.
- Disponibilité par site (page d'accueil) et par URL, médiane, moyenne tronquée, p95 et p99.
- Graphiques de latence par phase, historique sur 1 h, 6 h, 24 h, 7 jours ou 30 jours.
- Seuils de lenteur par phase, incidents ouverts et fermés automatiquement.
- Expiration du certificat signalée en orange à moins de 30 jours, en rouge à moins de 7.
- Bouton « Tester » pour essayer une URL avant de l'enregistrer.
- Export des mesures et API JSON pour vos propres scripts.
- Détection des doublons (`www.` compris).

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
- **Pas encore de notifications** (mail, Slack, webhook…). Les incidents sont visibles dans l'interface uniquement.
- Sondes HTTP seulement : pas de ping, TCP ou base de données en direct.

## Licence

[MIT](LICENSE)
