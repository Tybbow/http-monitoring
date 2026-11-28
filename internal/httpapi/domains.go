package httpapi

import (
	"net/http"
	"strings"

	"monitoring/internal/model"
)

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	ms, err := s.store.ListMonitors(r.Context(), 0, nil)
	if err != nil {
		dbErr(w, err)
		return
	}
	vs, err := s.views(r.Context(), ms, false)
	if err != nil {
		dbErr(w, err)
		return
	}
	o := model.Overview{Monitors: len(vs)}
	for _, v := range vs {
		o.Counts.Add(v.Status)
	}
	o.Status = worst(o.Counts)
	if o.Domains, o.OpenIncidents, o.Uptime24h, err = s.store.OverviewCounts(r.Context()); err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) listDomains(w http.ResponseWriter, r *http.Request) {
	ds, _, err := s.domainSummaries(r.Context(), 0)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}

// getDomain retourne le domaine et la liste de ses URL (monitors), les plus graves d'abord.
func (s *Server) getDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ds, byDomain, err := s.domainSummaries(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	if len(ds) == 0 {
		writeErr(w, http.StatusNotFound, "ressource introuvable")
		return
	}
	urls := byDomain[id]
	if urls == nil {
		urls = []model.MonitorView{}
	}
	writeJSON(w, http.StatusOK, struct {
		model.DomainSummary
		URLs []model.MonitorView `json:"urls"`
	}{ds[0], urls})
}

// ---------- canaux de notification ----------

var validChannelTypes = map[string]bool{"webhook": true, "discord": true, "slack": true, "email": true}

func (s *Server) listChannels(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListChannels(r.Context())
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) createChannel(w http.ResponseWriter, r *http.Request) {
	c := model.Channel{Enabled: true}
	if !decodeBody(w, r, &c) {
		return
	}
	c.ID = 0
	if strings.TrimSpace(c.Name) == "" {
		writeErr(w, http.StatusBadRequest, "name requis")
		return
	}
	if !validChannelTypes[c.Type] {
		writeErr(w, http.StatusBadRequest, "type invalide (webhook, discord, slack, email)")
		return
	}
	if err := s.store.CreateChannel(r.Context(), &c); err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) deleteChannel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteChannel(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
