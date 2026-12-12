package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"monitoring/internal/proxy"
)

func fakeGuard(reach *atomic.Bool, calls *atomic.Int32) *netGuard {
	g := newNetGuard()
	g.dial = func(ctx context.Context, addr string) error {
		calls.Add(1)
		if reach.Load() {
			return nil
		}
		return errors.New("injoignable")
	}
	return g
}

func (g *netGuard) forget() { g.mu.Lock(); g.checked = time.Time{}; g.mu.Unlock() } // oublie le cache de 30 s

func TestNetGuardNeedsAFirstSuccess(t *testing.T) {
	var reach atomic.Bool
	var calls atomic.Int32
	g := fakeGuard(&reach, &calls)
	// Jamais joint : un réseau d'entreprise sans Internet ne doit pas voir ses pannes ignorées.
	if g.Down(context.Background()) {
		t.Fatal("jamais confirmé : le garde-fou doit rester inactif")
	}
	reach.Store(true)
	g.forget()
	if g.Down(context.Background()) || g.Since() != nil {
		t.Fatal("réseau joignable")
	}
	// Le réseau tombe : les mesures en échec sont ignorées, et la date de début est connue.
	reach.Store(false)
	g.forget()
	if !g.Down(context.Background()) || g.Since() == nil {
		t.Fatal("réseau interrompu non détecté")
	}
	// Le test est mis en cache 30 s : des mesures qui échouent ensemble n'ouvrent pas autant de connexions.
	time.Sleep(50 * time.Millisecond) // les connexions encore en cours du test précédent
	before := calls.Load()
	for i := 0; i < 20; i++ {
		g.Down(context.Background())
	}
	if calls.Load() != before {
		t.Fatalf("%d connexions de plus pendant le délai de 30 s", calls.Load()-before)
	}
	// Retour du réseau.
	reach.Store(true)
	g.refresh(context.Background(), true)
	if g.Down(context.Background()) || g.Since() != nil {
		t.Fatal("réseau revenu mais toujours jugé interrompu")
	}
}

func TestNetGuardDisabledAndTargets(t *testing.T) {
	var reach atomic.Bool
	var calls atomic.Int32
	g := fakeGuard(&reach, &calls)
	reach.Store(true)
	g.refresh(context.Background(), true) // confirmé
	reach.Store(false)
	g.configure(false, "")
	g.forget()
	if g.Down(context.Background()) {
		t.Fatal("garde-fou coupé : jamais d'interruption")
	}
	// Changer les adresses repart de zéro (elles n'ont pas encore répondu).
	g.configure(true, "192.168.1.1:443, passerelle.local:80")
	if g.Down(context.Background()) {
		t.Fatal("nouvelles adresses jamais confirmées")
	}
	if len(g.targets) != 2 || g.targets[0] != "192.168.1.1:443" {
		t.Fatalf("adresses : %v", g.targets)
	}
	g.configure(true, "")
	if len(g.targets) != 3 {
		t.Fatalf("adresses d'origine : %v", g.targets)
	}
}

// Des dizaines de mesures échouent en même temps quand le réseau tombe : un seul test, et toutes attendent son résultat.
func TestNetGuardConcurrentFailures(t *testing.T) {
	var reach atomic.Bool
	var calls atomic.Int32
	g := fakeGuard(&reach, &calls)
	reach.Store(true)
	g.refresh(context.Background(), true)
	reach.Store(false)
	g.forget()
	time.Sleep(50 * time.Millisecond) // les connexions encore en cours du test précédent (la première réponse suffit)
	calls.Store(0)
	var wg sync.WaitGroup
	var downs atomic.Int32
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if g.Down(context.Background()) {
				downs.Add(1)
			}
		}()
	}
	wg.Wait()
	if downs.Load() != 50 {
		t.Fatalf("%d mesures sur 50 ignorées : les autres auraient été comptées comme des pannes", downs.Load())
	}
	if calls.Load() != 3 {
		t.Fatalf("%d connexions, attendu 3 (un seul test)", calls.Load())
	}
}

// Derrière un proxy, le garde-fou teste le proxy : le checker n'a peut-être aucune sortie directe vers Internet.
func TestNetGuardTestsTheProxy(t *testing.T) {
	u, err := proxy.Parse("http://proxy.interne.example:3128")
	if err != nil {
		t.Fatal(err)
	}
	proxy.Set(&proxy.Config{Enabled: true, URL: u})
	defer proxy.Set(nil)
	var asked []string
	var mu sync.Mutex
	g := newNetGuard()
	g.dial = func(ctx context.Context, addr string) error {
		mu.Lock()
		asked = append(asked, addr)
		mu.Unlock()
		if addr == "proxy.interne.example:3128" {
			return nil
		}
		return errors.New("pas de sortie directe")
	}
	g.refresh(context.Background(), true)
	if g.Down(context.Background()) {
		t.Fatal("le proxy répond : le réseau n'est pas interrompu")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(asked) != 1 || asked[0] != "proxy.interne.example:3128" {
		t.Fatalf("adresses testées : %v (seulement le proxy)", asked)
	}
}
