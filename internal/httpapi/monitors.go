package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/model"
	"monitoring/internal/probe"
)

// defaultMonitor : valeurs appliquées quand un champ est absent du JSON.
func defaultMonitor() model.Monitor {
	return model.Monitor{
		Method: "GET", IntervalSeconds: 300, TimeoutSeconds: 10, MaxBodyBytes: 10 << 20,
		FollowRedirects: true, Enabled: true, AlertEnabled: true, FailureThreshold: 3,
	}
}

// Une sonde synthétique ne fait que GET ou POST.
var validMethods = map[string]bool{"GET": true, "POST": true}

func positive(name string, v *float64) error {
	if v != nil && *v <= 0 {
		return fmt.Errorf("%s doit être > 0 (ou null pour ne pas surveiller)", name)
	}
	return nil
}

func validateAlert(a *model.AlertSettings) error {
	if a.FailureThreshold < 1 {
		return errors.New("failure_threshold doit être >= 1")
	}
	for name, v := range map[string]*float64{
		"max_dns_ms": a.MaxDNSMs, "max_connect_ms": a.MaxConnectMs, "max_tls_ms": a.MaxTLSMs,
		"max_ttfb_ms": a.MaxTTFBMs, "max_download_ms": a.MaxDownloadMs, "max_total_ms": a.MaxTotalMs,
	} {
		if err := positive(name, v); err != nil {
			return err
		}
	}
	return nil
}

func validateMonitor(m *model.Monitor) error {
	if m.Headers == nil {
		m.Headers = map[string]string{}
	}
	m.Method = strings.ToUpper(strings.TrimSpace(m.Method))
	m.URL = strings.TrimSpace(m.URL)
	if _, err := db.DomainOf(m.URL); err != nil {
		return errors.New("url invalide (http:// ou https:// et un hôte requis)")
	}
	if !validMethods[m.Method] {
		return errors.New("method invalide (GET ou POST)")
	}
	if strings.TrimSpace(m.Name) == "" {
		m.Name = m.URL
	}
	if m.IntervalSeconds < 5 {
		return errors.New("interval_seconds doit être >= 5")
	}
	if m.TimeoutSeconds < 1 || m.TimeoutSeconds > 300 {
		return errors.New("timeout_seconds doit être entre 1 et 300")
	}
	if m.ExpectedStatus != 0 && (m.ExpectedStatus < 100 || m.ExpectedStatus > 599) {
		return errors.New("expected_status doit valoir 0 (2xx/3xx) ou un code entre 100 et 599")
	}
	if m.MaxBodyBytes < 1 {
		return errors.New("max_body_bytes doit être >= 1")
	}
	a := model.AlertSettings{FailureThreshold: m.FailureThreshold, MaxDNSMs: m.MaxDNSMs, MaxConnectMs: m.MaxConnectMs,
		MaxTLSMs: m.MaxTLSMs, MaxTTFBMs: m.MaxTTFBMs, MaxDownloadMs: m.MaxDownloadMs, MaxTotalMs: m.MaxTotalMs}
	return validateAlert(&a)
}

func (s *Server) listMonitors(w http.ResponseWriter, r *http.Request) {
	domainID, ok := queryID(w, r, "domain_id")
	if !ok {
		return
	}
	var enabled *bool
	if v := r.URL.Query().Get("enabled"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "paramètre enabled invalide")
			return
		}
		enabled = &b
	}
	ms, err := s.store.ListMonitors(r.Context(), domainID, enabled)
	if err != nil {
		dbErr(w, err)
		return
	}
	views, err := s.views(r.Context(), ms, false)
	if err != nil {
		dbErr(w, err)
		return
	}
	sortViews(views)
	writeJSON(w, http.StatusOK, views)
}

func (s *Server) getMonitor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	m, err := s.store.GetMonitor(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	views, err := s.views(r.Context(), []model.Monitor{m}, true)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, views[0])
}

// rejectDuplicate répond 409 si la même URL (même méthode, même corps) est déjà surveillée ; false = réponse envoyée.
func (s *Server) rejectDuplicate(w http.ResponseWriter, r *http.Request, m *model.Monitor) bool {
	id, name, found, err := s.store.FindDuplicate(r.Context(), m)
	if err != nil {
		dbErr(w, err)
		return false
	}
	if found {
		writeErr(w, http.StatusConflict, fmt.Sprintf("Cette URL est déjà surveillée : « %s » (n° %d)", name, id))
		return false
	}
	return true
}

func (s *Server) createMonitor(w http.ResponseWriter, r *http.Request) {
	m := defaultMonitor()
	if !decodeBody(w, r, &m) {
		return
	}
	m.ID = 0
	if err := validateMonitor(&m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !s.rejectDuplicate(w, r, &m) {
		return
	}
	if err := s.store.CreateMonitor(r.Context(), &m); err != nil {
		dbErr(w, err)
		return
	}
	views, err := s.views(r.Context(), []model.Monitor{m}, false)
	if err != nil {
		dbErr(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/monitors/%d", m.ID))
	writeJSON(w, http.StatusCreated, views[0])
}

// patchMonitor applique uniquement les champs présents dans le JSON.
func (s *Server) patchMonitor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	raw, ok := readBody(w, r)
	if !ok {
		return
	}
	m, err := s.store.GetMonitor(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	orig := m
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON invalide: objet attendu")
		return
	}
	if _, present := keys["headers"]; present {
		m.Headers = nil // remplacement complet, pas de fusion
	}
	if err := decodeStrict(raw, &m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	m.ID, m.DomainID, m.Domain, m.CreatedAt = orig.ID, orig.DomainID, orig.Domain, orig.CreatedAt
	if err := validateMonitor(&m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !s.rejectDuplicate(w, r, &m) {
		return
	}
	if err := s.store.UpdateMonitor(r.Context(), &m); err != nil {
		dbErr(w, err)
		return
	}
	views, err := s.views(r.Context(), []model.Monitor{m}, true)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, views[0])
}

func (s *Server) deleteMonitor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteMonitor(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// probe exécute une requête de test sans rien enregistrer.
func (s *Server) probe(w http.ResponseWriter, r *http.Request) {
	m := defaultMonitor()
	if !decodeBody(w, r, &m) {
		return
	}
	m.ID = 0
	if err := validateMonitor(&m); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if m.TimeoutSeconds > 60 {
		writeErr(w, http.StatusBadRequest, "timeout_seconds limité à 60 pour un test")
		return
	}
	writeJSON(w, http.StatusOK, probe.Run(r.Context(), m))
}

// ---------- checks & stats ----------

func (s *Server) listChecks(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.GetMonitor(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	var from, to, before *time.Time
	for key, dst := range map[string]**time.Time{"from": &from, "to": &to, "before": &before} {
		if v := r.URL.Query().Get(key); v != "" {
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				writeErr(w, http.StatusBadRequest, key+" doit être au format RFC3339 (ex. 2026-11-21T10:00:00Z)")
				return
			}
			*dst = &t
		}
	}
	// range : durée (5m, 24h, 7d), yesterday ou week (voir period) ; incompatible avec from et to.
	if r.URL.Query().Get("range") != "" {
		if from != nil || to != nil {
			writeErr(w, http.StatusBadRequest, "utiliser range ou from/to, pas les deux")
			return
		}
		f, t, err := period(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		from, to = &f, &t
	}
	checks, err := s.store.ListChecks(r.Context(), id, from, to, before, queryInt(r, "limit", 100, 1000))
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, checks)
}

// parseRange accepte 90m, 24h, 7d… (maximum 90 jours).
func parseRange(v string) (time.Duration, error) {
	if v == "" {
		return 24 * time.Hour, nil
	}
	var d time.Duration
	if strings.HasSuffix(v, "d") {
		n, err := strconv.Atoi(strings.TrimSuffix(v, "d"))
		if err != nil {
			return 0, errors.New("range invalide")
		}
		d = time.Duration(n) * 24 * time.Hour
	} else {
		var err error
		if d, err = time.ParseDuration(v); err != nil {
			return 0, errors.New("range invalide (exemples: 90m, 24h, 7d, yesterday, week)")
		}
	}
	if d <= 0 || d > 90*24*time.Hour {
		return 0, errors.New("range doit être entre 1 minute et 90d")
	}
	return d, nil
}

func (s *Server) monitorStats(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	from, to, err := period(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.store.GetMonitor(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	st, err := s.store.MonitorStats(r.Context(), id, from, to)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// ---------- alertes ----------

func (s *Server) getAlert(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a, err := s.store.GetAlert(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// putAlert remplace l'ensemble des réglages d'alerte de l'URL.
func (s *Server) putAlert(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	a := model.AlertSettings{AlertEnabled: true, FailureThreshold: 3}
	if !decodeBody(w, r, &a) {
		return
	}
	if err := validateAlert(&a); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SetAlert(r.Context(), id, a); err != nil {
		dbErr(w, err)
		return
	}
	out, err := s.store.GetAlert(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) listIncidents(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && status != "open" && status != "resolved" {
		writeErr(w, http.StatusBadRequest, "status doit valoir open ou resolved")
		return
	}
	monitorID, ok := queryID(w, r, "monitor_id")
	if !ok {
		return
	}
	domainID, ok := queryID(w, r, "domain_id")
	if !ok {
		return
	}
	var since, until *time.Time
	if r.URL.Query().Get("range") != "" {
		f, t, err := period(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		since, until = &f, &t
	}
	list, err := s.store.ListIncidents(r.Context(), status, monitorID, domainID, since, until, queryInt(r, "limit", 100, 1000))
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}
