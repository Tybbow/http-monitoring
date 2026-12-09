<#
Rapport ntwrkperf : tous les domaines, toutes les URL, leur disponibilité et leurs mesures,
pour « hier » (yesterday) et pour « le mois précédent » (last_month).

Le résumé s'affiche en JSON. Les données sont enregistrées en CSV, prêtes pour Power BI.
Rien à installer : Windows PowerShell 5.1 et PowerShell 7 conviennent.

Les réglages (adresse du site, clé d'API, fuseau horaire, dossier, proxy) sont dans config.ini,
à côté du script. Priorité : paramètre en ligne de commande > config.ini > valeur par défaut.

Usage : .\rapport_ntwrkperf.ps1 [dossier]      (dossier des CSV, défaut : celui de config.ini)
#>
param([string]$Dossier)

$ErrorActionPreference = "Stop"
# Les nombres s'écrivent avec un point dans les CSV, quelle que soit la langue de Windows (143.68 et non 143,68).
[System.Threading.Thread]::CurrentThread.CurrentCulture = [System.Globalization.CultureInfo]::InvariantCulture

# Lecture d'un fichier .ini : @{ section = @{ clé = valeur } }. Les lignes commençant par ; ou # sont ignorées.
function Parse-IniFile($fichier) {
    $ini = @{}
    $section = "global"
    $ini[$section] = @{}
    switch -regex -file $fichier {
        "^\s*[;#]" { continue }
        "^\[(.+)\]\s*$" { $section = $matches[1].Trim(); $ini[$section] = @{} }
        "^\s*([^=]+?)\s*=\s*(.*?)\s*$" { $ini[$section][$matches[1]] = $matches[2] }
    }
    return $ini
}

# Valeur d'une clé du .ini, ou la valeur par défaut si la section, la clé ou la valeur manque.
function Reglage($section, $cle, $defaut = "") {
    if ($ini.ContainsKey($section) -and $ini[$section][$cle]) { return $ini[$section][$cle] }
    return $defaut
}

# config.ini, à côté du script.
$ini = @{}
$configPath = Join-Path $PSScriptRoot "config.ini"
if (Test-Path $configPath) {
    try { $ini = Parse-IniFile $configPath }
    catch { Write-Host "ERROR -2 : config.ini invalide ($configPath) : $($_.Exception.Message)"; exit 0xDEAD }
}
$base = (Reglage "server" "url" "http://localhost:3000").TrimEnd("/")
$cle = Reglage "server" "apiKey"
$fuseau = Reglage "server" "timezone" "Europe/Paris"
$proxy = Reglage "network" "proxy"
$proxyUser = Reglage "network" "proxyUser"
$proxyPassword = Reglage "network" "proxyPassword"
$delai = [int](Reglage "network" "timeout" "600")
# Le paramètre de la ligne de commande l'emporte. Un chemin de config.ini part du dossier du script.
if (-not $PSBoundParameters.ContainsKey("Dossier")) {
    $Dossier = Reglage "output" "folder" "rapport"
    if (-not [System.IO.Path]::IsPathRooted($Dossier)) { $Dossier = Join-Path $PSScriptRoot $Dossier }
}

# Le proxy de config.ini, avec son authentification Basic. Vide : connexion directe.
$reseau = @{}
if ($proxy) {
    $reseau.Proxy = $proxy
    if ($proxyUser) {
        $reseau.ProxyCredential = New-Object System.Management.Automation.PSCredential($proxyUser, (ConvertTo-SecureString $proxyPassword -AsPlainText -Force))
    }
}
elseif ($PSVersionTable.PSVersion.Major -ge 6) { $reseau.NoProxy = $true }
else { [System.Net.WebRequest]::DefaultWebProxy = $null }

# Nom de la période dans l'API, et dans les fichiers.
$periodes = [ordered]@{ yesterday = "hier"; last_month = "mois_precedent" }
# CSV en UTF-8 avec BOM : Excel et Power BI lisent bien les accents.
$encodage = if ($PSVersionTable.PSVersion.Major -ge 6) { "utf8BOM" } else { "UTF8" }

function Appel($chemin, $params = @{}, $fichier = $null) {
    # Appelle l'API. La clé d'API, si elle existe, part dans l'en-tête X-API-Key.
    $requete = ($params.GetEnumerator() | ForEach-Object { "$($_.Key)=$([uri]::EscapeDataString($_.Value))" }) -join "&"
    $url = "$base$chemin" + $(if ($requete) { "?$requete" })
    $entetes = if ($cle) { @{ "X-API-Key" = $cle } } else { @{} }
    if ($fichier) { Invoke-WebRequest $url -Headers $entetes -OutFile $fichier -UseBasicParsing -TimeoutSec $delai @reseau; return }
    # Le texte est décodé en UTF-8 ici : PowerShell 5.1 se tromperait sur les accents, et PowerShell 7
    # transformerait les dates en heure de la machine, en perdant le décalage du fuseau.
    $flux = (Invoke-WebRequest $url -Headers $entetes -UseBasicParsing -TimeoutSec $delai @reseau).RawContentStream
    $flux.Position = 0
    (New-Object System.IO.StreamReader($flux, [System.Text.Encoding]::UTF8)).ReadToEnd()
}

function Get-Domains {
    # Tous les domaines.
    Appel "/api/domains" | ConvertFrom-Json
}

function Get-URLs($domaines) {
    # Les URL de chaque domaine.
    foreach ($d in $domaines) {
        foreach ($u in (Appel "/api/domains/$($d.id)" | ConvertFrom-Json).urls) {
            [pscustomobject][ordered]@{ domaine_id = $d.id; domaine = $d.name; url_id = $u.id
                                        nom = $u.name; url = $u.url; page_accueil = $u.is_home }
        }
    }
}

function Get-Monitors($urls, $periode) {
    # Pour une période : la disponibilité de chaque URL, puis ses mesures. Retourne le résumé.
    $nom = $periodes[$periode]

    # La disponibilité de chaque URL.
    $dispo = @(); $domaines = [ordered]@{}; $debut = $null
    foreach ($u in $urls) {
        $texte = Appel "/api/monitors/$($u.url_id)/stats" @{ range = $periode; tz = $fuseau }
        $st = $texte | ConvertFrom-Json
        $since = [regex]::Match($texte, '"since":"([^"]+)"').Groups[1].Value
        $until = [regex]::Match($texte, '"until":"([^"]+)"').Groups[1].Value
        if (-not $debut) { $debut = $since }
        $dispo += [pscustomobject][ordered]@{
            periode = $nom; debut = $since; fin = $until
            domaine_id = $u.domaine_id; domaine = $u.domaine; url_id = $u.url_id; nom = $u.nom; url = $u.url
            page_accueil = $u.page_accueil; requetes = $st.checks; reussies = $st.successes
            disponibilite_pct = $st.uptime_pct; dns_ms = $st.avg_dns_ms; connexion_ms = $st.avg_connect_ms
            tls_ms = $st.avg_tls_ms; ttfb_ms = $st.avg_ttfb_ms; download_ms = $st.avg_download_ms
            total_moyen_ms = $st.avg_total_ms; total_p95_ms = $st.p95_total_ms; total_max_ms = $st.max_total_ms
        }
        if (-not $domaines.Contains($u.domaine)) { $domaines[$u.domaine] = [ordered]@{ requetes = 0; reussies = 0; urls = @() } }
        $d = $domaines[$u.domaine]
        $d.requetes += $st.checks; $d.reussies += $st.successes
        $d.urls += [ordered]@{ url = $u.url; requetes = $st.checks; reussies = $st.successes; disponibilite_pct = $st.uptime_pct }
    }
    foreach ($d in $domaines.Values) {
        $d.disponibilite_pct = if ($d.requetes) { [math]::Round(100 * $d.reussies / $d.requetes, 3) } else { $null }
    }

    # Le début de la période (avec le décalage du fuseau) donne le jour, ou le mois, du nom des fichiers.
    $jour = if ($periode -eq "last_month") { $debut.Substring(0, 7) } else { $debut.Substring(0, 10) }

    # Un mois n'est écrit qu'une fois : après le 9 du mois suivant, ses premières mesures détaillées ne sont plus
    # conservées, et refaire le fichier les ferait perdre. Supprimez le fichier du mois pour le refaire.
    $fichier = Join-Path $Dossier "mesures_${nom}_$jour.csv"
    if ($periode -eq "last_month" -and (Test-Path $fichier)) {
        return [ordered]@{ debut = $debut; domaines = $domaines; note = "mois déjà écrit, fichiers non refaits" }
    }
    $dispo | Export-Csv (Join-Path $Dossier "disponibilite_${nom}_$jour.csv") -NoTypeInformation -Encoding $encodage

    # Les mesures de chaque URL : une ligne par requête, avec de quoi la relier aux autres fichiers.
    # Chaque ligne reçoit un préfixe sans être analysée, ce qui reste rapide sur des dizaines de milliers de lignes.
    $sortie = New-Object System.IO.StreamWriter($fichier, $false, (New-Object System.Text.UTF8Encoding($true)))
    try {
        $premiere = $true
        foreach ($u in $urls) {
            $tmp = [System.IO.Path]::GetTempFileName()
            Appel "/api/monitors/$($u.url_id)/export" @{ range = $periode; tz = $fuseau; format = "csv" } $tmp
            $lignes = [System.IO.File]::ReadAllLines($tmp, [System.Text.Encoding]::UTF8)
            Remove-Item $tmp
            if ($premiere) { $sortie.WriteLine("periode,domaine_id,url_id," + $lignes[0]); $premiere = $false }
            $prefixe = "$nom,$($u.domaine_id),$($u.url_id),"
            foreach ($ligne in $lignes | Select-Object -Skip 1) { $sortie.WriteLine($prefixe + $ligne) }
        }
    }
    finally { $sortie.Dispose() }

    [ordered]@{ debut = $debut; domaines = $domaines }
}

function Main {
    New-Item -ItemType Directory -Path $Dossier -Force | Out-Null
    $script:Dossier = (Resolve-Path $Dossier).Path

    $domaines = @(Get-Domains)
    $urls = @(Get-URLs $domaines)
    if (-not $urls) { throw "Aucune URL à lire." }
    $urls | Export-Csv (Join-Path $Dossier "urls.csv") -NoTypeInformation -Encoding $encodage

    $resume = [ordered]@{ acces = $(if ($cle) { "cle_api" } else { "visiteur" }); fuseau = $fuseau; periodes = [ordered]@{} }
    foreach ($periode in $periodes.Keys) {
        $resume.periodes[$periode] = Get-Monitors $urls $periode
    }
    $resume.dossier = $Dossier

    # Le résumé en JSON : seule sortie du script. Les CSV sont dans le dossier.
    $resume | ConvertTo-Json -Depth 10
}

Main
