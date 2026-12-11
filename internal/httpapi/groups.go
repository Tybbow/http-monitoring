package httpapi

import (
	"net/http"

	"monitoring/internal/model"
)

// Groupes de domaines.

// listGroups : GET /api/groups. Libre : la liste des domaines filtre par groupe.
func (s *Server) listGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := s.store.ListGroups(r.Context())
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

// createGroup : POST /api/groups {name}.
func (s *Server) createGroup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	g, err := s.store.CreateGroup(r.Context(), in.Name)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

// renameGroup : PATCH /api/groups/{id} {name}. Les domaines du groupe ne changent pas.
func (s *Server) renameGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	g, err := s.store.RenameGroup(r.Context(), id, in.Name)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// deleteGroup : DELETE /api/groups/{id}. Les domaines du groupe ne sont pas touchés.
func (s *Server) deleteGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteGroup(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// setGroupDomains : PUT /api/groups/{id}/domains {domain_ids} : les domaines du groupe deviennent cette liste.
func (s *Server) setGroupDomains(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		DomainIDs []model.ID `json:"domain_ids"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	g, err := s.store.SetGroupDomains(r.Context(), id, in.DomainIDs)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}
