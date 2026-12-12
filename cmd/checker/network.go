package main

import (
	"context"
	"log/slog"
	"net"
	"sync"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/proxy"
)

// Garde-fou « panne de mon réseau » : quand une mesure échoue, le checker vérifie qu'il atteint encore Internet. Si ce
// n'est plus le cas (sa propre connexion est tombée), l'échec n'est pas celui du site : la mesure est ignorée, sans
// incident ni alerte, au lieu de déclarer tous les sites en panne.
//
// Le test est une connexion TCP vers quelques adresses IP connues (pas de DNS). Il ne s'applique que si le checker a
// déjà atteint ces adresses une fois : une installation sans accès à Internet (un réseau d'entreprise fermé) ne verrait
// sinon jamais ses pannes. Il se fait au démarrage puis seulement quand une mesure échoue (au plus toutes les 30 s).

var defaultNetworkTargets = []string{"1.1.1.1:443", "8.8.8.8:443", "9.9.9.9:443"}

const (
	networkCache = 30 * time.Second
	networkDial  = 3 * time.Second
)

type netGuard struct {
	probeMu sync.Mutex // un seul test à la fois : les mesures qui échouent ensemble attendent son résultat
	mu      sync.Mutex
	enabled bool
	targets []string
	known   bool // les adresses ont déjà répondu une fois
	checked time.Time
	down    bool
	since   time.Time
	dial    func(ctx context.Context, addr string) error // remplacé dans les tests
}

func newNetGuard() *netGuard {
	return &netGuard{enabled: true, targets: defaultNetworkTargets, dial: func(ctx context.Context, addr string) error {
		d := net.Dialer{Timeout: networkDial}
		c, err := d.DialContext(ctx, "tcp", addr)
		if err == nil {
			c.Close()
		}
		return err
	}}
}

// configure applique les réglages (Paramètres > Notifications > Alertes) ; un changement d'adresses repart de zéro.
func (g *netGuard) configure(enabled bool, list string) {
	targets := db.NetworkTargets(list)
	if len(targets) == 0 {
		targets = defaultNetworkTargets
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.enabled = enabled
	if !equalStrings(g.targets, targets) {
		g.targets, g.known, g.checked, g.down, g.since = targets, false, time.Time{}, false, time.Time{}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// reachable : une des adresses répond. Derrière un proxy, c'est lui qu'on teste : le checker n'a peut-être aucune sortie directe
// vers Internet, et il le croirait alors toujours interrompu.
func (g *netGuard) reachable(ctx context.Context, targets []string) bool {
	if c := proxy.Current(); c != nil {
		targets = []string{c.URL.Host}
	}
	ok := make(chan bool, len(targets))
	for _, t := range targets {
		go func() { ok <- g.dial(ctx, t) == nil }()
	}
	for range targets {
		if <-ok {
			return true
		}
	}
	return false
}

// refresh refait le test si le dernier a plus de 30 s (ou si force).
func (g *netGuard) refresh(ctx context.Context, force bool) {
	g.probeMu.Lock()
	defer g.probeMu.Unlock()
	g.mu.Lock()
	if !g.enabled || (!force && time.Since(g.checked) < networkCache) {
		g.mu.Unlock()
		return
	}
	targets := g.targets
	g.checked = time.Now()
	g.mu.Unlock()

	up := g.reachable(ctx, targets)

	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case up:
		g.known, g.down, g.since = true, false, time.Time{}
	case g.known && !g.down:
		g.down, g.since = true, time.Now()
	}
}

// Down : le réseau du checker est-il interrompu ? Toujours faux si le garde-fou est coupé ou jamais confirmé.
func (g *netGuard) Down(ctx context.Context) bool {
	g.refresh(ctx, false)
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.enabled && g.down
}

// Since : depuis quand le réseau est interrompu (nil s'il ne l'est pas).
func (g *netGuard) Since() *time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.enabled || !g.down {
		return nil
	}
	t := g.since
	return &t
}

const beatEvery = 15 * time.Second

// beatLoop écrit un battement toutes les 15 s (l'API prévient s'ils s'arrêtent) et vérifie, au démarrage puis tant que le
// réseau est jugé interrompu, qu'il l'est toujours.
func beatLoop(ctx context.Context, store *db.Store, g *netGuard) {
	started := time.Now().UTC()
	g.refresh(ctx, true) // au démarrage : le checker atteint-il Internet ? (sinon le garde-fou reste inactif)
	t := time.NewTicker(beatEvery)
	defer t.Stop()
	for {
		if g.Since() != nil {
			g.refresh(ctx, false) // le réseau est-il revenu ?
		}
		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := store.Beat(wctx, db.Heartbeat{At: time.Now().UTC(), Started: started, NetworkDownSince: g.Since()})
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Error("battement du checker", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
