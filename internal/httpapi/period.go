package httpapi

import (
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// period lit les paramètres range et tz et retourne l'intervalle [from, to[ demandé.
//
//	range=24h, 7d, 90m… : la durée écoulée jusqu'à maintenant (24h par défaut)
//	range=yesterday      : hier, de minuit à minuit
//	range=week           : la semaine en cours, depuis lundi minuit jusqu'à maintenant
//	range=last_month     : le mois civil précédent, du 1er à minuit au 1er suivant
//
// « Hier » et « semaine » dépendent du fuseau horaire : tz=Europe/Paris (UTC par défaut).
// Liste blanche : une valeur hors liste ne provoque pas d'erreur, elle est remplacée par la valeur par défaut
// (24h pour range, UTC pour tz).
func period(r *http.Request) (from, to time.Time) {
	q := r.URL.Query()
	loc := time.UTC
	if tz := q.Get("tz"); validTZ.MatchString(tz) {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	now := time.Now()
	y, m, d := now.In(loc).Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	switch v := q.Get("range"); v {
	case "yesterday":
		return midnight.AddDate(0, 0, -1), midnight
	case "last_month":
		first := time.Date(y, m, 1, 0, 0, 0, 0, loc)
		return first.AddDate(0, -1, 0), first
	case "week":
		sinceMonday := (int(midnight.Weekday()) + 6) % 7
		return midnight.AddDate(0, 0, -sinceMonday), now
	default:
		return now.Add(-rangeDuration(v)), now
	}
}

// Fuseau horaire : nom IANA uniquement (Europe/Paris, America/New_York, UTC…).
var validTZ = regexp.MustCompile(`^[A-Za-z]+(/[A-Za-z0-9_+-]+){0,2}$`)

// Durée : un nombre (1 à 4 chiffres) suivi de m, h ou d.
var validRange = regexp.MustCompile(`^([1-9][0-9]{0,3})([mhd])$`)

const (
	defaultRange = 24 * time.Hour
	maxRange     = 365 * 24 * time.Hour
)

// rangeDuration accepte 90m, 24h, 7d… jusqu'à 365 jours ; toute autre valeur donne 24 h.
func rangeDuration(v string) time.Duration {
	p := validRange.FindStringSubmatch(v)
	if p == nil {
		return defaultRange
	}
	n, _ := strconv.Atoi(p[1])
	unit := map[string]time.Duration{"m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[p[2]]
	if d := time.Duration(n) * unit; d <= maxRange {
		return d
	}
	return defaultRange
}
