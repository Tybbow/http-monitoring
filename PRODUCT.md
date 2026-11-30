# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Équipes techniques d'une entreprise (administrateurs système, développeurs, support) qui surveillent les sites et API dont elles ont la charge. Elles regardent l'outil sur un écran de supervision ou en passant, entre deux tâches, et doivent voir en quelques secondes ce qui est en panne ou lent, et pourquoi. Les personnes abonnées aux alertes par mail peuvent ne jamais ouvrir l'interface en dehors d'une panne.

Un site public gratuit est une idée lointaine, pas un objectif actuel.

## Product Purpose

Tableau de bord de supervision HTTP/HTTPS en temps réel, hébergé par l'entreprise elle-même. Il interroge des URL à intervalle régulier, enregistre chaque mesure, ouvre et ferme les incidents (pannes et lenteurs) et prévient par mail les abonnés d'un domaine quand il tombe et quand il revient.

Réussite : quand un site ralentit ou tombe, l'équipe sait tout de suite si la cause est le DNS, le réseau, le chiffrement ou le serveur, sans ouvrir d'autre outil.

## Positioning

La mesure par phase. Chaque requête est découpée en DNS, connexion TCP, TLS, attente du serveur (TTFB) et téléchargement ; quand une requête n'aboutit pas, l'outil montre l'étape où elle a bloqué (« bloqué ici »). La somme des phases fait toujours le temps total, redirections comprises. Concurrent naturel en interne : Uptime Kuma, qui dit si un site répond, pas où il perd son temps.

Le reste sert cette promesse : simplicité (une URL, une fréquence) et lecture par domaine.

## Operating Context

- Déploiement avec Docker Compose sur un réseau interne : checker et API en Go, PostgreSQL 17, interface Nuxt 4 (port 3000).
- Pages : Domaines (accueil, vues Liste, Grille, Ruche, Favicons), page d'un domaine, page d'une URL (graphiques de latence par phase, données brutes, configuration), Incidents, Documentation, Paramètres (roue crantée), Abonnement (liens reçus par mail).
- Période choisie dans le bandeau : 1 h, 6 h, 24 h, 7 j, 30 j. Les choix d'affichage sont dans l'adresse pour pouvoir partager un lien.
- Alertes : mail seulement, pannes seulement (pas les lenteurs). Le serveur d'envoi se règle dans `.env`, jamais dans l'interface.
- API JSON en lecture pour les scripts des équipes ; écriture via l'interface.

## Capabilities and Constraints

- **Pas d'authentification**, par choix : qui atteint l'interface voit tout et peut ajouter des URL. Ne pas proposer de comptes, d'écran de connexion ni de masquer des données.
- **Interface en français**, libellés courts. README en français et en anglais.
- **La Liste est la vue par défaut** de l'accueil ; Grille, Ruche et Favicons sont des options.
- Sondes HTTP seulement (GET ou POST) : pas de ping, TCP brut ni base de données en direct.
- Requêtes présentées comme un navigateur (Chrome, HTTP/2) ; les sites qui filtrent les robots ne sont pas contournés.
- Une connexion neuve par requête : DNS, connexion et TLS sont mesurés à chaque fois, comme pour un premier visiteur.

## Evidence on Hand

- Données réelles : une centaine d'URL réparties sur environ 80 domaines publics, mesurées en continu dans la base locale.
- Captures d'écran : `docs/captures/` (liste, ruche, favicons, domaine, url).
- Documentation intégrée : `web/app/pages/documentation.vue` ; historique : `CHANGELOG.md`.
- Aucun client, témoignage ni chiffre d'usage : ne pas en inventer.

## Product Principles

1. **Voir la cause, pas seulement le symptôme.** Toute vue d'une panne ou d'une lenteur mène à la phase responsable.
2. **Lisible d'un coup d'œil.** L'état normal se fait discret ; ce qui demande une action ressort.
3. **Simple à mettre en place.** Une URL et une fréquence suffisent ; les réglages avancés restent à l'écart.
4. **Des chiffres justes.** Une mesure fausse est supprimée plutôt qu'affichée ; chaque indicateur est expliqué dans la Documentation.
5. **Pas d'alerte inutile.** Un mail par panne et par domaine, pas pour les lenteurs ; une panne générale probable est signalée comme telle.
