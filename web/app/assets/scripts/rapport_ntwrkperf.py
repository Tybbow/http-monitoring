#!/usr/bin/env python3
"""
Rapport ntwrkperf : tous les domaines, toutes les URL, leur disponibilité et leurs mesures,
pour « hier » (yesterday) et pour « le mois précédent » (last_month).

Le résumé s'affiche en JSON. Les données sont enregistrées en CSV, prêtes pour Power BI.
Rien à installer : Python 3.8 ou plus suffit.

Les réglages (adresse du site, clé d'API, fuseau horaire, filtre, dossier, proxy) sont dans config.ini,
à côté du script. Priorité : paramètre en ligne de commande > config.ini > valeur par défaut.

Usage : python rapport_ntwrkperf.py [dossier]      (dossier des CSV, défaut : celui de config.ini)
"""
import configparser
import csv
import json
import re
import sys
import urllib.parse
import urllib.request
from pathlib import Path

# config.ini, à côté du script. Un réglage absent prend sa valeur par défaut.
ICI = Path(__file__).resolve().parent
ini = configparser.ConfigParser(interpolation=None, comment_prefixes=(";", "#"))
try:
    ini.read(ICI / "config.ini", encoding="utf-8-sig")
except configparser.Error as e:
    sys.exit(f"ERROR -2 : config.ini invalide ({ICI / 'config.ini'}) : {e}")


def reglage(section, cle, defaut=""):
    return ini.get(section, cle, fallback=defaut).strip()


BASE = reglage("server", "url", "http://localhost:3000").rstrip("/")
CLE = reglage("server", "apiKey")
FUSEAU = reglage("server", "timezone", "Europe/Paris")
PROXY = reglage("network", "proxy")
PROXY_UTILISATEUR = reglage("network", "proxyUser")
PROXY_MOT_DE_PASSE = reglage("network", "proxyPassword")
DELAI = int(reglage("network", "timeout", "600"))


def liste(cle):
    """Les identifiants d'une clé de [filter], séparés par des virgules ou des espaces, sans doublon."""
    return list(dict.fromkeys(x for x in re.split(r"[,\s]+", reglage("filter", cle)) if x))


DOMAINES_CHOISIS = liste("domainIds")
URLS_CHOISIES = liste("urlIds")
FILTRE = bool(DOMAINES_CHOISIS or URLS_CHOISIES)
# Le paramètre de la ligne de commande l'emporte. Un chemin de config.ini part du dossier du script.
DOSSIER = Path(sys.argv[1]) if len(sys.argv) > 1 else ICI / reglage("output", "folder", "rapport")

# Les périodes de l'API : hier (yesterday) et le mois précédent (last_month).
PERIODES = ["yesterday", "last_month"]


def ouvrir():
    """Le client HTTP. Sans proxy dans config.ini : connexion directe. Avec : toutes les requêtes passent par lui."""
    if not PROXY:
        return urllib.request.build_opener(urllib.request.ProxyHandler({}))
    adresse = urllib.parse.urlsplit(PROXY)
    if PROXY_UTILISATEUR:   # authentification Basic : identifiant et mot de passe dans l'adresse du proxy
        identifiants = urllib.parse.quote(PROXY_UTILISATEUR, safe="") + ":" + urllib.parse.quote(PROXY_MOT_DE_PASSE, safe="")
        adresse = adresse._replace(netloc=f"{identifiants}@{adresse.netloc}")
    return urllib.request.build_opener(urllib.request.ProxyHandler({"http": adresse.geturl(), "https": adresse.geturl()}))


CLIENT = ouvrir()


def appel(chemin, **params):
    """Appelle l'API. La clé d'API, si elle existe, part dans l'en-tête X-API-Key."""
    url = f"{BASE}{chemin}?{urllib.parse.urlencode(params)}" if params else BASE + chemin
    entetes = {"X-API-Key": CLE} if CLE else {}
    return CLIENT.open(urllib.request.Request(url, headers=entetes), timeout=DELAI)


def lire_json(chemin, **params):
    with appel(chemin, **params) as reponse:
        return json.load(reponse)


def ecrire_csv(chemin, lignes):
    """UTF-8 avec BOM : Excel et Power BI lisent bien les accents."""
    with open(chemin, "w", newline="", encoding="utf-8-sig") as f:
        w = csv.DictWriter(f, fieldnames=list(lignes[0]))
        w.writeheader()
        w.writerows(lignes)


def get_domains():
    """Tous les domaines, ou ceux du filtre. Une URL choisie oblige à parcourir tous les domaines pour la trouver."""
    domaines = lire_json("/api/domains")
    if URLS_CHOISIES or not DOMAINES_CHOISIS:
        return domaines
    return [d for d in domaines if d["id"] in DOMAINES_CHOISIS]


def get_urls(domaines):
    """Les URL de chaque domaine. Avec un filtre : celles des domaines choisis, et les URL choisies."""
    urls = []
    for d in domaines:
        for u in lire_json(f"/api/domains/{d['id']}")["urls"]:
            if FILTRE and d["id"] not in DOMAINES_CHOISIS and u["id"] not in URLS_CHOISIES:
                continue
            urls.append({"domaine_id": d["id"], "domaine": d["name"], "url_id": u["id"],
                         "nom": u["name"], "url": u["url"], "page_accueil": u["is_home"]})
    return urls


def get_monitors(urls, periode):
    """Pour une période : la disponibilité de chaque URL, puis ses mesures. Retourne le résumé."""
    # La disponibilité de chaque URL.
    dispo, domaines = [], {}
    for u in urls:
        st = lire_json(f"/api/monitors/{u['url_id']}/stats", range=periode, tz=FUSEAU)
        dispo.append({"debut": st["since"], "fin": st["until"], **u,
                      "requetes": st["checks"], "reussies": st["successes"],
                      "disponibilite_pct": st["uptime_pct"], "dns_ms": st["avg_dns_ms"],
                      "connexion_ms": st["avg_connect_ms"], "tls_ms": st["avg_tls_ms"],
                      "ttfb_ms": st["avg_ttfb_ms"], "download_ms": st["avg_download_ms"],
                      "total_moyen_ms": st["avg_total_ms"], "total_p95_ms": st["p95_total_ms"],
                      "total_max_ms": st["max_total_ms"]})
        d = domaines.setdefault(u["domaine"], {"requetes": 0, "reussies": 0, "urls": []})
        d["requetes"] += st["checks"]
        d["reussies"] += st["successes"]
        d["urls"].append({"url": u["url"], "requetes": st["checks"], "reussies": st["successes"],
                          "disponibilite_pct": st["uptime_pct"]})
    for d in domaines.values():
        d["disponibilite_pct"] = round(100 * d["reussies"] / d["requetes"], 3) if d["requetes"] else None

    # Le début de la période (avec le décalage du fuseau) donne le jour, ou le mois, du nom des fichiers.
    debut = dispo[0]["debut"]
    jour = debut[:7] if periode == "last_month" else debut[:10]

    # Un mois n'est écrit qu'une fois : après le 9 du mois suivant, ses premières mesures détaillées ne sont plus
    # conservées, et refaire le fichier les ferait perdre. Supprimez le fichier du mois pour le refaire.
    fichier_mesures = DOSSIER / f"mesures_{jour}.csv"
    if periode == "last_month" and fichier_mesures.exists():
        return {"debut": debut, "domaines": domaines, "note": "mois déjà écrit, fichiers non refaits"}
    ecrire_csv(DOSSIER / f"disponibilite_{jour}.csv", dispo)

    # Les mesures de chaque URL : une ligne par requête, avec de quoi la relier aux autres fichiers.
    with open(fichier_mesures, "w", newline="", encoding="utf-8-sig") as f:
        mesures = csv.writer(f)
        for i, u in enumerate(urls):
            with appel(f"/api/monitors/{u['url_id']}/export", range=periode, tz=FUSEAU, format="csv") as r:
                lecteur = csv.reader(ligne.decode("utf-8") for ligne in r)
                entete = next(lecteur)
                if i == 0:
                    mesures.writerow(["domaine_id", "url_id"] + entete)
                for ligne in lecteur:
                    mesures.writerow([u["domaine_id"], u["url_id"]] + ligne)

    return {"debut": debut, "domaines": domaines}


def main():
    DOSSIER.mkdir(parents=True, exist_ok=True)

    domaines = get_domains()
    urls = get_urls(domaines)
    if not urls:
        sys.exit("Aucune URL à lire." + (" Vérifiez les identifiants de [filter] dans config.ini." if FILTRE else ""))
    ecrire_csv(DOSSIER / "urls.csv", urls)

    resume = {"acces": "cle_api" if CLE else "visiteur", "fuseau": FUSEAU, "periodes": {}}
    if FILTRE:
        # Les identifiants du filtre qui ne correspondent à aucun domaine ni à aucune URL.
        trouves = {u["domaine_id"] for u in urls} | {u["url_id"] for u in urls}
        resume["filtre"] = {"domaines": DOMAINES_CHOISIS, "urls": URLS_CHOISIES,
                            "introuvables": [x for x in DOMAINES_CHOISIS + URLS_CHOISIES if x not in trouves]}
    for periode in PERIODES:
        resume["periodes"][periode] = get_monitors(urls, periode)
    resume["dossier"] = str(DOSSIER.resolve())

    # Le résumé en JSON : seule sortie du script. Les CSV sont dans le dossier.
    print(json.dumps(resume, ensure_ascii=False, indent=2))


main()
