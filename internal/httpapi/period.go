package httpapi

import (
	"errors"
	"net/http"
	"time"
)

// period lit les paramètres range et tz et retourne l'intervalle [from, to[ demandé.
//
//	range=24h, 7d, 90m… : la durée écoulée jusqu'à maintenant (24h par défaut)
//	range=yesterday      : hier, de minuit à minuit
//	range=week           : la semaine en cours, depuis lundi minuit jusqu'à maintenant
//
// « Hier » et « semaine » dépendent du fuseau horaire : tz=Europe/Paris (UTC par défaut).
func period(r *http.Request) (from, to time.Time, err error) {
	q := r.URL.Query()
	loc := time.UTC
	if tz := q.Get("tz"); tz != "" {
		if loc, err = time.LoadLocation(tz); err != nil {
			return from, to, errors.New("tz invalide (exemple: Europe/Paris)")
		}
	}
	now := time.Now()
	y, m, d := now.In(loc).Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	switch v := q.Get("range"); v {
	case "yesterday":
		return midnight.AddDate(0, 0, -1), midnight, nil
	case "week":
		sinceMonday := (int(midnight.Weekday()) + 6) % 7
		return midnight.AddDate(0, 0, -sinceMonday), now, nil
	default:
		dur, err := parseRange(v)
		if err != nil {
			return from, to, err
		}
		return now.Add(-dur), now, nil
	}
}
