package probe

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"monitoring/internal/model"
)

func monitor(url string) model.Monitor {
	return model.Monitor{URL: url, Method: "GET", TimeoutSeconds: 5, FollowRedirects: true}
}

func TestRunMeasuresDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte(strings.Repeat("a", 1000)))
		w.(http.Flusher).Flush()
		time.Sleep(150 * time.Millisecond) // simule un téléchargement lent
		w.Write([]byte(strings.Repeat("b", 1000)))
	}))
	defer srv.Close()

	c := Run(context.Background(), monitor(srv.URL))
	t.Logf("URL de test (serveur local temporaire): %s\n%s", srv.URL, c.Report())
	if !c.Success || c.StatusCode != 200 {
		t.Fatalf("attendu succès 200, got %+v", c)
	}
	if c.SizeBytes != 2000 {
		t.Errorf("taille = %d, attendu 2000", c.SizeBytes)
	}
	if c.DownloadMs < 100 {
		t.Errorf("download_ms = %.1f, attendu >= 100", c.DownloadMs)
	}
	if c.TotalMs < c.DownloadMs {
		t.Errorf("total (%.1f) < download (%.1f)", c.TotalMs, c.DownloadMs)
	}
}

func TestRunUnexpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer srv.Close()
	c := Run(context.Background(), monitor(srv.URL))
	t.Logf("URL de test: %s\n%s", srv.URL, c.Report())
	if c.Success || c.StatusCode != 503 || c.Error == "" {
		t.Fatalf("attendu échec 503, got %+v", c)
	}
	m := monitor(srv.URL)
	m.ExpectedStatus = 503
	if c := Run(context.Background(), m); !c.Success {
		t.Fatalf("503 attendu devrait réussir: %+v", c)
	}
}

func TestRunTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()
	m := monitor(srv.URL)
	m.TimeoutSeconds = 1
	c := Run(context.Background(), m)
	t.Logf("URL de test: %s\n%s", srv.URL, c.Report())
	if c.Success || c.Error != "timeout" {
		t.Fatalf("attendu timeout, got %+v", c)
	}
}

func TestRunConnectionRefused(t *testing.T) {
	c := Run(context.Background(), monitor("http://127.0.0.1:1"))
	t.Logf("URL de test: http://127.0.0.1:1\n%s", c.Report())
	if c.Success || c.Error == "" {
		t.Fatalf("attendu échec, got %+v", c)
	}
}

func TestRunExpectedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"healthy"}`))
	}))
	defer srv.Close()

	m := monitor(srv.URL)
	m.ExpectedBody = "healthy"
	if c := Run(context.Background(), m); !c.Success {
		t.Fatalf("texte présent: attendu succès, got %+v", c)
	}
	m.ExpectedBody = "degraded"
	c := Run(context.Background(), m)
	t.Logf("URL de test: %s\n%s", srv.URL, c.Report())
	if c.Success || c.StatusCode != 200 || c.Error == "" {
		t.Fatalf("texte absent: attendu échec avec statut 200, got %+v", c)
	}
}

func TestRunSendsBrowserHeadersAndAllowsOverride(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Clone() }))
	defer srv.Close()

	Run(context.Background(), monitor(srv.URL))
	if ua := got.Get("User-Agent"); !strings.HasPrefix(ua, "Mozilla/5.0") {
		t.Errorf("User-Agent par défaut = %q, attendu celui d'un navigateur", ua)
	}
	if got.Get("Accept-Language") == "" || got.Get("Sec-Fetch-Mode") != "navigate" {
		t.Errorf("en-têtes de navigateur absents : %v", got)
	}

	m := monitor(srv.URL)
	m.Headers = map[string]string{"user-agent": "mon-agent/1", "X-Test": "1"}
	Run(context.Background(), m)
	if got.Get("User-Agent") != "mon-agent/1" || got.Get("X-Test") != "1" {
		t.Errorf("les en-têtes de l'URL doivent remplacer ceux par défaut : %v", got)
	}
	if got.Get("Accept-Language") == "" {
		t.Error("les autres en-têtes par défaut doivent rester")
	}
}

func TestDNSServerFor(t *testing.T) {
	ok := map[string]string{
		"":                    "",
		"systeme":             "",
		"Système":             "",
		" system ":            "",
		"cloudflare":          "1.1.1.1:53",
		"GOOGLE":              "8.8.8.8:53",
		"10.0.0.53":           "10.0.0.53:53",
		"10.0.0.53:5353":      "10.0.0.53:5353",
		"2001:db8::53":        "[2001:db8::53]:53",
		"[2001:db8::53]:5353": "[2001:db8::53]:5353",
	}
	for in, want := range ok {
		if got, err := DNSServerFor(in); err != nil || got != want {
			t.Errorf("DNSServerFor(%q) = %q, %v ; attendu %q", in, got, err, want)
		}
	}
	for _, in := range []string{"quad9", "dns.entreprise.local", "10.0.0.53:0", "10.0.0.53:99999", "10.0.0"} {
		if got, err := DNSServerFor(in); err == nil {
			t.Errorf("DNSServerFor(%q) = %q, une erreur était attendue", in, got)
		}
	}
}

func TestCleanErrNamesConfiguredDNSServer(t *testing.T) {
	old := DNSServer
	DNSServer = "1.1.1.1:53"
	defer func() { DNSServer = old }()
	err := &url.Error{Op: "Get", URL: "http://web:3000/", Err: &net.OpError{Op: "dial", Net: "tcp",
		Err: &net.DNSError{Err: "no such host", Name: "web", Server: "127.0.0.11:53", IsNotFound: true}}}
	if got := cleanErr(err); !strings.Contains(got, "lookup web on 1.1.1.1:53") {
		t.Errorf("le message doit citer le serveur DNS réellement interrogé : %q", got)
	}
}
