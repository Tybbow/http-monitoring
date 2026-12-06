package httpapi

import (
	"net/http"

	"monitoring/internal/db"
)

// Identifiants (Basic, Bearer, en-tête) partagés par plusieurs URL. La valeur secrète n'est jamais renvoyée.

func (s *Server) listCredentials(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListCredentials(r.Context())
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) createCredential(w http.ResponseWriter, r *http.Request) {
	var in db.CredentialInput
	if !decodeBody(w, r, &in) {
		return
	}
	c, err := s.store.CreateCredential(r.Context(), in)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// patchCredential : les champs absents gardent leur valeur ; un secret absent ou vide garde l'ancien.
func (s *Server) patchCredential(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	cur, err := s.store.GetCredential(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	in := db.CredentialInput{Name: cur.Name, Kind: cur.Kind, HeaderName: cur.HeaderName, Username: cur.Username}
	if !decodeBody(w, r, &in) {
		return
	}
	c, err := s.store.UpdateCredential(r.Context(), id, in)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) deleteCredential(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteCredential(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
