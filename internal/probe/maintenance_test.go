package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"monitoring/internal/model"
)

func TestMaintenanceWord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.Write([]byte("Bienvenue"))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("<h1>Site en MAINTENANCE</h1>"))
	}))
	defer srv.Close()
	run := func(path, word string) model.Check {
		return Run(context.Background(), model.Monitor{URL: srv.URL + path, Method: "GET", TimeoutSeconds: 5,
			MaxBodyBytes: 1 << 20, MaintenanceWord: word})
	}

	// Le mot est dans la réponse (majuscules sans importance) : ni échec ni erreur, malgré le code 503.
	if c := run("/down", "maintenance"); !c.Success || !c.Maintenance || c.Error != "" || c.StatusCode != 503 {
		t.Errorf("maintenance : %+v", c)
	}
	// Sans le mot réglé, c'est une panne comme les autres.
	if c := run("/down", ""); c.Success || c.Maintenance {
		t.Errorf("sans mot : %+v", c)
	}
	// Un autre mot, ou une page qui ne le contient pas : rien ne change.
	if c := run("/down", "travaux"); c.Success || c.Maintenance {
		t.Errorf("autre mot : %+v", c)
	}
	if c := run("/ok", "maintenance"); !c.Success || c.Maintenance {
		t.Errorf("page normale : %+v", c)
	}
}
