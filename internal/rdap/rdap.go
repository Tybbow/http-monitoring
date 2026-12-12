// Package rdap lit la date de fin d'un nom de domaine dans l'annuaire public du registre (RDAP, la suite moderne de
// WHOIS). Le service à interroger vient de l'annuaire de l'IANA (https://data.iana.org/rdap/dns.json), qui associe chaque
// extension à son registre. Seul le nom du domaine est envoyé.
package rdap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"monitoring/internal/proxy"
)

var (
	// ErrUnsupported : pas d'annuaire RDAP pour ce nom (adresse IP, nom interne, extension sans RDAP).
	ErrUnsupported = errors.New("pas d'annuaire RDAP pour ce nom")
	// ErrNoExpiry : l'annuaire connaît le domaine mais ne publie pas sa date de fin (certaines extensions).
	ErrNoExpiry = errors.New("date de fin non publiée")
)

const (
	bootstrapURL = "https://data.iana.org/rdap/dns.json"
	bootstrapTTL = 24 * time.Hour
	maxBody      = 1 << 20
)

// Client : un client RDAP. La valeur zéro (NewClient) interroge les vrais services.
type Client struct {
	HTTP         *http.Client
	BootstrapURL string

	mu     sync.Mutex
	loaded time.Time
	byTLD  map[string][]string // extension -> adresses de base du service RDAP
}

func NewClient() *Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = proxy.For // le proxy de l'administration, sinon celui de l'environnement
	return &Client{HTTP: &http.Client{Timeout: 8 * time.Second, Transport: t}, BootstrapURL: bootstrapURL}
}

// Candidates : les noms à essayer, du plus précis au plus général, deux étiquettes au moins (a.b.example.co.uk, b.example.co.uk,
// example.co.uk, co.uk). Un sous-domaine n'a pas sa propre date : on remonte jusqu'au domaine enregistré. Vide pour une adresse IP
// ou un nom à une seule étiquette.
func Candidates(host string) []string {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if host == "" || net.ParseIP(host) != nil || strings.ContainsAny(host, " /:@[]") {
		return nil
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return nil
	}
	var out []string
	for i := 0; i <= len(labels)-2; i++ {
		out = append(out, strings.Join(labels[i:], "."))
	}
	return out
}

func (c *Client) bootstrap(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byTLD != nil && time.Since(c.loaded) < bootstrapTTL {
		return nil
	}
	var doc struct {
		Services [][][]string `json:"services"`
	}
	if err := c.getJSON(ctx, c.BootstrapURL, &doc); err != nil {
		return fmt.Errorf("annuaire des registres : %w", err)
	}
	m := map[string][]string{}
	for _, s := range doc.Services {
		if len(s) != 2 {
			continue
		}
		for _, tld := range s[0] {
			m[strings.ToLower(tld)] = s[1]
		}
	}
	c.byTLD, c.loaded = m, time.Now()
	return nil
}

func (c *Client) getJSON(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/rdap+json, application/json")
	req.Header.Set("User-Agent", "ntwrkperf")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return errors.New("service injoignable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return statusError(resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(v)
}

type statusError int

func (e statusError) Error() string { return fmt.Sprintf("réponse %d", int(e)) }

// Lookup retourne la date de fin du domaine enregistré qui contient `host`.
func (c *Client) Lookup(ctx context.Context, host string) (time.Time, error) {
	names := Candidates(host)
	if len(names) == 0 {
		return time.Time{}, ErrUnsupported
	}
	if err := c.bootstrap(ctx); err != nil {
		return time.Time{}, err
	}
	var last error = ErrUnsupported
	for _, name := range names {
		tld := name[strings.LastIndex(name, ".")+1:]
		c.mu.Lock()
		bases := c.byTLD[tld]
		c.mu.Unlock()
		if len(bases) == 0 {
			return time.Time{}, ErrUnsupported // extension inconnue (.local, .internal, .test…) : inutile d'essayer plus court
		}
		var doc struct {
			Events []struct {
				Action string `json:"eventAction"`
				Date   string `json:"eventDate"`
			} `json:"events"`
		}
		err := c.getJSON(ctx, strings.TrimRight(bases[0], "/")+"/domain/"+url.PathEscape(name), &doc)
		var se statusError
		if errors.As(err, &se) && se == http.StatusNotFound {
			last = ErrUnsupported // pas un domaine enregistré : le suivant, plus général
			continue
		}
		if err != nil {
			return time.Time{}, err
		}
		for _, e := range doc.Events {
			if strings.EqualFold(e.Action, "expiration") {
				if t, err := time.Parse(time.RFC3339, e.Date); err == nil {
					return t.UTC(), nil
				}
			}
		}
		return time.Time{}, ErrNoExpiry
	}
	return time.Time{}, last
}
