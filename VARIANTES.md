# Variantes d'interface (test)

Trois propositions d'interface tournent à côté de la version en place, avec la même API et les mêmes données.
Seule l'interface change ; les fonctions sont identiques partout.

| Adresse | Version | Branche git |
|---|---|---|
| http://localhost:3000 | Version en place (référence) | `main` |
| http://localhost:3001 | A « Veille » | `ui/a-veille` |
| http://localhost:3002 | B « Tableau de bord » | `ui/b-tableau-de-bord` |
| http://localhost:3003 | C « Grille suisse » | `ui/c-grille-suisse` |

L'onglet du navigateur affiche la lettre de la variante (`[A] …`).

## Les trois propositions

Elles reprennent les trois styles que le skill ui-ux-pro-max recommande pour notre type de produit
(« Status Page / Incident Management ») : *Dark Mode (OLED)*, *Data-Dense Dashboard + Real-Time Monitoring*
et *Minimalism & Swiss Style*.

**A « Veille » : sombre, pour surveiller.** Fond noir véritable, texte jamais blanc pur.
Principe : la lumière signale le problème. Ce qui va bien reste discret (historique vert sombre, chiffres à zéro
éteints), ce qui est en panne ou lent s'allume (lueur rouge ou ambre sur les pastilles, les lignes et les cartes).
Navigation dans un rail à gauche qui affiche en permanence l'état global et le nombre d'incidents en cours.
Polices : JetBrains Mono (titres et chiffres) et IBM Plex Sans (texte). Sombre uniquement, par choix.

**B « Tableau de bord » : dense, tout sur un écran.** Texte à 14 px, chiffres en Barlow Condensed, tableaux
resserrés sur des panneaux. Un bandeau d'indicateurs sur toutes les pages (disponibilité, URL en ligne, lentes,
en panne, incidents en cours, domaines) et une fine ligne bleue sous l'en-tête qui avance jusqu'à la prochaine
actualisation. Grille de domaines aussi large que l'écran le permet. Clair ou sombre selon le système.

**C « Grille suisse » : la typographie comme interface.** Noir et blanc, grille de 12 colonnes, filets noirs,
aucun arrondi ni ombre. La couleur ne sert qu'aux états ; les phases sont en gris et les courbes se distinguent par
leur trait (plein, tirets, pointillés). L'accueil s'ouvre sur la disponibilité globale en très grand.
Polices : Inter Tight (titres et chiffres) et Inter (texte). Clair ou sombre selon le système.

## Commandes

Lancer ou mettre à jour les trois variantes (la version en place n'est pas touchée) :

```
docker compose -f docker-compose.yml -f docker-compose.variantes.yml up -d --build web-a web-b web-c
```

Les arrêter :

```
docker compose -f docker-compose.yml -f docker-compose.variantes.yml rm -sf web-a web-b web-c
```

Le code de chaque variante est dans `.variantes/a`, `.variantes/b` et `.variantes/c` (git worktree) :
on y modifie et on y commite comme dans le dossier principal, puis on relance la commande ci-dessus.
Si ces dossiers manquent (nouvelle copie du dépôt) : `git worktree add .variantes/a ui/a-veille`, et de même pour b et c.

## Après le test

Adopter une variante (exemple avec B), depuis le dossier principal :

```
git merge ui/b-tableau-de-bord
docker compose up -d --build web
```

Retirer ensuite la ligne `titleTemplate` de `web/nuxt.config.ts` (lettre de la variante dans l'onglet).

Abandonner une variante (exemple avec A) :

```
docker compose -f docker-compose.yml -f docker-compose.variantes.yml rm -sf web-a
git worktree remove .variantes/a
git branch -D ui/a-veille
```

Quand le test est fini, `docker-compose.variantes.yml` et ce fichier peuvent être supprimés.
