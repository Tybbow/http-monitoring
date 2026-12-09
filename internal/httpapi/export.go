package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"monitoring/internal/model"
)

var exportHeader = []string{"heure_utc", "succes", "code", "erreur", "dns_ms", "connexion_ms", "tls_ms",
	"ttfb_ms", "download_ms", "total_ms", "taille_octets", "ip", "serveur_dns"}

func exportRow(c model.Check) []string {
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return []string{c.CheckedAt.UTC().Format(time.RFC3339Nano), strconv.FormatBool(c.Success), strconv.Itoa(c.StatusCode),
		csvText(c.Error), f(c.DNSMs), f(c.ConnectMs), f(c.TLSMs), f(c.TTFBMs), f(c.DownloadMs), f(c.TotalMs),
		strconv.FormatInt(c.SizeBytes, 10), csvText(c.IP), csvText(c.DNSServer)}
}

// csvText neutralise un texte qu'un tableur prendrait pour une formule (=, +, -, @, tabulation, retour chariot au début) :
// un message d'erreur peut reprendre ce que le serveur surveillé a répondu, et le CSV est public.
func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// exportName : nom du fichier téléchargé. L'identifiant est celui que montre l'API, jamais le numéro interne.
func exportName(id model.ID, from time.Time, format string) string {
	return fmt.Sprintf("requetes-%s-%s.%s", id, from.Format("2006-01-02"), format)
}

// Un export parcourt toutes les mesures de la période (jusqu'à 365 jours) et il est public : quelques-uns à la fois
// suffisent, au-delà la réponse est 429 plutôt que d'occuper toutes les connexions à la base.
const maxExports = 2

var exportSlots = make(chan struct{}, maxExports)

// GET /api/monitors/{id}/export?range=yesterday&tz=Europe/Paris&format=csv
//
// Tous les checks de la période en une seule réponse (CSV par défaut, ou format=json), du plus ancien au
// plus récent. C'est l'API qui parcourt la base : le client n'a pas à paginer.
func (s *Server) exportChecks(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	select {
	case exportSlots <- struct{}{}:
		defer func() { <-exportSlots }()
	default:
		w.Header().Set("Retry-After", "10")
		writeErr(w, http.StatusTooManyRequests, "Des exports sont déjà en cours : réessayez dans un instant.")
		return
	}

	format := "csv" // liste blanche : csv (défaut) ou json
	if r.URL.Query().Get("format") == "json" {
		format = "json"
	}
	from, to := period(r)
	if _, err := s.store.GetMonitor(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}

	w.Header().Set("Content-Disposition", `attachment; filename="`+exportName(id, from, format)+`"`)

	var each func(model.Check) error
	var finish func()
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		cw := csv.NewWriter(w)
		_ = cw.Write(exportHeader)
		each = func(c model.Check) error { return cw.Write(exportRow(c)) }
		finish = cw.Flush
	} else {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		_, _ = w.Write([]byte("[\n"))
		first := true
		each = func(c model.Check) error {
			if !first {
				if _, err := w.Write([]byte(",\n")); err != nil {
					return err
				}
			}
			first = false
			return enc.Encode(c)
		}
		finish = func() { _, _ = w.Write([]byte("]\n")) }
	}
	if err := s.store.EachCheck(r.Context(), id, from, to, each); err != nil {
		// Les en-têtes sont déjà partis : on ne peut plus changer le code de réponse.
		slog.Error("export interrompu", "monitor", id, "err", err)
		return
	}
	finish()
}
