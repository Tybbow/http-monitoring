package rdap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCandidates(t *testing.T) {
	cases := map[string][]string{
		"www.example.com":   {"www.example.com", "example.com"},
		"a.b.example.co.uk": {"a.b.example.co.uk", "b.example.co.uk", "example.co.uk", "co.uk"},
		"example.fr":        {"example.fr"},
		"EXAMPLE.com.":      {"example.com"},
		"localhost":         nil,
		"192.168.1.10":      nil,
		"::1":               nil,
		"":                  nil,
		"bad host.com":      nil,
	}
	for in, want := range cases {
		if got := Candidates(in); !slices.Equal(got, want) {
			t.Errorf("Candidates(%q) = %v, attendu %v", in, got, want)
		}
	}
}

// Un faux IANA (annuaire des extensions) et un faux registre.
func fake(t *testing.T) (*Client, *atomic.Int32) {
	t.Helper()
	var asked atomic.Int32
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		name := strings.TrimPrefix(r.URL.Path, "/domain/")
		switch name {
		case "example.com":
			fmt.Fprint(w, `{"events":[{"eventAction":"registration","eventDate":"2010-01-01T00:00:00Z"},{"eventAction":"expiration","eventDate":"2027-03-05T12:00:00Z"}]}`)
		case "nodate.fr":
			fmt.Fprint(w, `{"events":[{"eventAction":"registration","eventDate":"2010-01-01T00:00:00Z"}]}`)
		case "broken.org":
			http.Error(w, "boom", 500)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(reg.Close)
	iana := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"services":[[["com","fr","org"],["%s/"]]]}`, reg.URL)
	}))
	t.Cleanup(iana.Close)
	c := NewClient()
	c.BootstrapURL = iana.URL
	return c, &asked
}

func TestLookup(t *testing.T) {
	c, asked := fake(t)
	ctx := context.Background()
	got, err := c.Lookup(ctx, "www.shop.example.com") // remonte jusqu'au domaine enregistré
	if err != nil || got.Format("2006-01-02") != "2027-03-05" {
		t.Fatalf("example.com : %v %v", got, err)
	}
	if asked.Load() != 3 { // www.shop.example.com (404), shop.example.com (404), example.com
		t.Fatalf("%d requêtes au registre, attendu 3", asked.Load())
	}
	if _, err := c.Lookup(ctx, "nodate.fr"); !errors.Is(err, ErrNoExpiry) {
		t.Errorf("sans date : %v", err)
	}
	if _, err := c.Lookup(ctx, "intranet.local"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("extension inconnue : %v", err)
	}
	if _, err := c.Lookup(ctx, "10.0.0.1"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("adresse IP : %v", err)
	}
	if _, err := c.Lookup(ctx, "unknown-domain.org"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("domaine inconnu du registre : %v", err)
	}
	if _, err := c.Lookup(ctx, "broken.org"); err == nil || errors.Is(err, ErrUnsupported) || errors.Is(err, ErrNoExpiry) {
		t.Errorf("registre en erreur : %v (doit être une vraie erreur, à réessayer)", err)
	}
}

// L'annuaire des extensions n'est lu qu'une fois par jour.
func TestBootstrapCached(t *testing.T) {
	var loads atomic.Int32
	iana := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loads.Add(1)
		fmt.Fprint(w, `{"services":[]}`)
	}))
	defer iana.Close()
	c := NewClient()
	c.BootstrapURL = iana.URL
	for i := 0; i < 5; i++ {
		c.Lookup(context.Background(), "example.com")
	}
	if loads.Load() != 1 {
		t.Fatalf("annuaire lu %d fois", loads.Load())
	}
}
