package probe

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"monitoring/internal/model"
)

// IP imposée : l'URL porte un nom qui n'existe pas, la connexion part vers le serveur local, et le Host reste celui de l'URL.
func TestRunTargetIPKeepsHost(t *testing.T) {
	var gotHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { gotHost = r.Host }))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())

	m := monitor("http://site-inexistant.invalid:" + port + "/")
	if c := Run(context.Background(), m); c.Success {
		t.Fatalf("sans IP imposée, le nom inconnu devrait échouer : %+v", c)
	}
	m.TargetIP = "127.0.0.1"
	c := Run(context.Background(), m)
	if !c.Success || c.IP != "127.0.0.1" {
		t.Fatalf("IP imposée : attendu succès sur 127.0.0.1, obtenu %+v", c)
	}
	if gotHost != "site-inexistant.invalid:"+port {
		t.Errorf("Host reçu = %q", gotHost)
	}
	if c.DNSMs != 0 {
		t.Errorf("aucune résolution DNS attendue, dns_ms = %v", c.DNSMs)
	}
	if c.DNSServer != "" {
		t.Errorf("aucun serveur DNS attendu avec une IP imposée (l'interface s'en sert pour dire d'où vient l'adresse), obtenu %q", c.DNSServer)
	}
}

func TestRunIPVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	m := monitor(srv.URL) // 127.0.0.1 : IPv4
	m.IPVersion = "4"
	if c := Run(context.Background(), m); !c.Success {
		t.Fatalf("IPv4 imposé sur une adresse IPv4 : %+v", c)
	}
	m.IPVersion = "6"
	if c := Run(context.Background(), m); c.Success {
		t.Fatalf("IPv6 imposé sur une adresse IPv4 : échec attendu")
	}
}

func TestRunHeadersAndBody(t *testing.T) {
	var got *http.Request
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer srv.Close()

	m := monitor(srv.URL)
	m.Method, m.Body, m.BodyType = "POST", `{"a":1}`, "json"
	m.Headers = map[string]string{"X-Test": "1", "Accept": "application/json", "Host": "vhost.exemple"}
	if c := Run(context.Background(), m); !c.Success {
		t.Fatalf("%+v", c)
	}
	if gotBody != `{"a":1}` || got.Header.Get("Content-Type") != "application/json" {
		t.Errorf("corps %q, Content-Type %q", gotBody, got.Header.Get("Content-Type"))
	}
	if got.Header.Get("X-Test") != "1" || got.Header.Get("Accept") != "application/json" {
		t.Errorf("en-têtes personnalisés non envoyés : %v", got.Header)
	}
	if got.Header.Get("Sec-Fetch-Mode") == "" {
		t.Error("les en-têtes de navigateur devraient être envoyés par défaut")
	}
	if got.Host != "vhost.exemple" {
		t.Errorf("Host = %q", got.Host)
	}

	// Un Content-Type défini dans les en-têtes l'emporte ; sans en-têtes de navigateur, aucun n'est envoyé.
	m.Headers = map[string]string{"Content-Type": "application/vnd.api+json"}
	m.BrowserHeaders = false
	Run(context.Background(), m)
	if got.Header.Get("Content-Type") != "application/vnd.api+json" || got.Header.Get("Sec-Fetch-Mode") != "" {
		t.Errorf("en-têtes : %v", got.Header)
	}
}

func TestRunAuth(t *testing.T) {
	var user, pass, authz, custom string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ = r.BasicAuth()
		authz, custom = r.Header.Get("Authorization"), r.Header.Get("X-Api-Key")
	}))
	defer srv.Close()
	m := monitor(srv.URL)

	m.Auth = &model.Auth{Kind: "basic", Username: "robot", Secret: "s3cret"}
	Run(context.Background(), m)
	if user != "robot" || pass != "s3cret" {
		t.Errorf("basic : %q / %q", user, pass)
	}
	m.Auth = &model.Auth{Kind: "bearer", Secret: "tok"}
	Run(context.Background(), m)
	if authz != "Bearer tok" {
		t.Errorf("bearer : %q", authz)
	}
	m.Auth = &model.Auth{Kind: "header", HeaderName: "X-Api-Key", Secret: "k"}
	Run(context.Background(), m)
	if custom != "k" {
		t.Errorf("en-tête : %q", custom)
	}
	m.Auth, m.AuthErr = nil, "identifiant illisible"
	if c := Run(context.Background(), m); c.Success || c.Error != "identifiant illisible" {
		t.Errorf("identifiant illisible : la requête ne doit pas partir : %+v", c)
	}
}

// Un identifiant ne suit pas une redirection vers un autre hôte : le site surveillé (ou une redirection ouverte chez lui)
// ne doit pas pouvoir l'envoyer à un tiers. Il reste envoyé sur le même hôte. Go le fait déjà pour Authorization (basic,
// bearer) ; l'en-tête personnalisé (type « header ») doit suivre la même règle.
func TestRunAuthNotSentToOtherHost(t *testing.T) {
	var leaked []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, h := range []string{"X-Api-Key", "Authorization"} {
			if v := r.Header.Get(h); v != "" {
				leaked = append(leaked, h+"="+v)
			}
		}
	}))
	defer other.Close()
	_, otherPort, _ := net.SplitHostPort(other.Listener.Addr().String())
	var sameHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ailleurs": // même serveur de test, mais sous un autre nom : un autre hôte
			http.Redirect(w, r, "http://localhost:"+otherPort+"/", http.StatusFound)
		case "/ici":
			http.Redirect(w, r, "/arrivee", http.StatusFound)
		case "/arrivee":
			sameHost = r.Header.Get("X-Api-Key")
		}
	}))
	defer srv.Close()

	for _, a := range []*model.Auth{
		{Kind: "header", HeaderName: "X-Api-Key", Secret: "k"},
		{Kind: "bearer", Secret: "tok"},
		{Kind: "basic", Username: "robot", Secret: "s3cret"},
	} {
		m := monitor(srv.URL + "/ailleurs")
		m.Auth = a
		if c := Run(context.Background(), m); !c.Success {
			t.Fatalf("%s : %+v", a.Kind, c)
		}
	}
	if len(leaked) > 0 {
		t.Errorf("identifiant envoyé à un autre hôte après redirection : %v", leaked)
	}

	m := monitor(srv.URL + "/ici")
	m.Auth = &model.Auth{Kind: "header", HeaderName: "X-Api-Key", Secret: "k"}
	if c := Run(context.Background(), m); !c.Success || sameHost != "k" {
		t.Errorf("redirection sur le même hôte : l'identifiant doit suivre (reçu %q, %+v)", sameHost, c)
	}
}

func TestRunInsecureTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	m := monitor(srv.URL)
	if c := Run(context.Background(), m); c.Success {
		t.Fatal("certificat auto-signé : échec attendu")
	}
	m.InsecureTLS = true
	if c := Run(context.Background(), m); !c.Success {
		t.Fatalf("certificat ignoré : %+v", c)
	}
}

func TestRunAssertions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Env", "Production")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(204)
		_, _ = w.Write(nil)
	}))
	defer srv.Close()
	jsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Env", "Production")
		_, _ = io.WriteString(w, `{"status":"ok","db":{"latency":42,"nodes":[{"up":true},{"up":false}]},"version":"1.2"}`)
	}))
	defer jsrv.Close()

	ok := func(name string, edit func(*model.Monitor), want bool) {
		t.Helper()
		m := monitor(jsrv.URL)
		edit(&m)
		c := Run(context.Background(), m)
		if c.Success != want {
			t.Errorf("%s : succès = %v, erreur %q", name, c.Success, c.Error)
		}
	}
	ok("code liste", func(m *model.Monitor) { m.ExpectedStatus = "200,204" }, true)
	ok("code classe", func(m *model.Monitor) { m.ExpectedStatus = "5xx" }, false)
	ok("pas de texte", func(m *model.Monitor) { m.BodyNotContains = "error" }, true)
	ok("texte interdit", func(m *model.Monitor) { m.BodyNotContains = "latency" }, false)
	ok("regex", func(m *model.Monitor) { m.BodyRegex = `"version":"1\.\d"` }, true)
	ok("regex absente", func(m *model.Monitor) { m.BodyRegex = `"version":"2` }, false)
	ok("en-tête présent", func(m *model.Monitor) { m.ExpectedHeaders = "X-Env" }, true)
	ok("en-tête valeur", func(m *model.Monitor) { m.ExpectedHeaders = "x-env: production" }, true)
	ok("en-tête mauvais", func(m *model.Monitor) { m.ExpectedHeaders = "X-Env: staging" }, false)
	ok("en-tête absent", func(m *model.Monitor) { m.ExpectedHeaders = "X-Autre" }, false)
	ok("json ==", func(m *model.Monitor) { m.JSONChecks = `$.status == "ok"` }, true)
	ok("json <", func(m *model.Monitor) { m.JSONChecks = "$.db.latency < 200\n$.db.nodes[0].up == true" }, true)
	ok("json faux", func(m *model.Monitor) { m.JSONChecks = "$.db.nodes[1].up == true" }, false)
	ok("json absent", func(m *model.Monitor) { m.JSONChecks = "$.nope" }, false)
	ok("json existe", func(m *model.Monitor) { m.JSONChecks = "$.db.latency" }, true)
	ok("json clé entre crochets", func(m *model.Monitor) { m.JSONChecks = `$["db"]["latency"] >= 42` }, true)

	// L'erreur est publique : elle ne recopie pas les valeurs des vérifications, que l'API réserve à l'administration.
	for name, edit := range map[string]func(*model.Monitor){
		"texte interdit": func(m *model.Monitor) { m.BodyNotContains = `"latency"` },
		"regex":          func(m *model.Monitor) { m.BodyRegex = `jeton-secret-[0-9]+` },
		"en-tête":        func(m *model.Monitor) { m.ExpectedHeaders = "X-Env: valeur-privee" },
	} {
		m := monitor(jsrv.URL)
		edit(&m)
		c := Run(context.Background(), m)
		for _, private := range []string{"latency", "jeton-secret", "valeur-privee"} {
			if c.Success || strings.Contains(c.Error, private) {
				t.Errorf("%s : l'erreur publique recopie une valeur privée : %q", name, c.Error)
			}
		}
	}

	// Réponse sans JSON.
	m := monitor(srv.URL)
	m.ExpectedStatus, m.JSONChecks = "204", "$.a"
	if c := Run(context.Background(), m); c.Success || !strings.Contains(c.Error, "JSON") {
		t.Errorf("corps vide : %+v", c)
	}
	// Corps tronqué : les conditions JSON ne peuvent pas être jugées.
	m = monitor(jsrv.URL)
	m.MaxBodyBytes, m.JSONChecks = 10, "$.status"
	if c := Run(context.Background(), m); c.Success || !strings.Contains(c.Error, "tronquée") {
		t.Errorf("corps tronqué : %+v", c)
	}
}

func TestValidateRequest(t *testing.T) {
	good := model.Monitor{ExpectedStatus: "2xx", BodyRegex: "a+", JSONChecks: "$.a == 1\n$.b[0]", ExpectedHeaders: "X-A\nX-B: v"}
	if err := ValidateRequest(&good); err != nil {
		t.Fatal(err)
	}
	for name, m := range map[string]model.Monitor{
		"code":   {ExpectedStatus: "abc"},
		"regex":  {BodyRegex: "(["},
		"json":   {JSONChecks: "a.b"},
		"json2":  {JSONChecks: "$.a == oups"},
		"json3":  {JSONChecks: "$.a["},
		"entete": {ExpectedHeaders: "X A: 1"},
	} {
		if ValidateRequest(&m) == nil {
			t.Errorf("%s : devrait être refusé", name)
		}
	}
}
