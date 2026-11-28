# Changelog

## Non publié

- Interface sombre « Veille » par défaut : bandeau en haut, état global à gauche.
- Cloche de notifications : derniers incidents, lu / non lu, fenêtre temporaire (rouge pour une panne, jaune pour une lenteur).
- Historique des domaines : le pas des tranches suit la fréquence de requêtes de chaque domaine et de chaque URL, ce qui supprime les faux « sans données » sur les URL interrogées peu souvent.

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
