package main

import (
	"strings"
	"testing"

	"monitoring/internal/db"
	"monitoring/internal/model"
)

// groupOf : un groupe de domaines, chacun avec ses URL (identifiants 1, 2, 3… dans l'ordre).
func groupOf(a model.GroupAlerts, domains ...[]model.ID) db.GroupSet {
	g := db.GroupSet{ID: 1, Name: "Production", Alerts: a}
	for i, ids := range domains {
		d := db.GroupMember{DomainID: model.ID(100 + i), Domain: string(rune('a'+i)) + ".example"}
		for _, id := range ids {
			d.Monitors = append(d.Monitors, model.Monitor{ID: id, DomainID: d.DomainID, FailureThreshold: 3})
		}
		g.Domains = append(g.Domains, d)
	}
	return g
}

func alerts(down, slow bool, dd, dg, sd, sg string) model.GroupAlerts {
	return model.GroupAlerts{Down: down, Slow: slow, DownDomain: dd, DownGroup: dg, SlowDomain: sd, SlowGroup: sg}
}

func TestGroupVerdictRules(t *testing.T) {
	const any, all = model.RuleAny, model.RuleAll
	// Domaine a : URL 1 en panne, URL 2 en ligne. Domaine b : URL 3 en panne. Domaine c : URL 4 en ligne.
	states := map[model.ID]urlState{1: stateDown, 2: stateOK, 3: stateDown, 4: stateOK}
	cases := []struct {
		name string
		a    model.GroupAlerts
		want string
	}{
		{"une URL suffit, un domaine suffit", alerts(true, false, any, any, any, any), "down"},
		{"une URL suffit, tous les domaines", alerts(true, false, any, all, any, any), ""},     // c est en ligne
		{"toutes les URL, un domaine suffit", alerts(true, false, all, any, any, any), "down"}, // b : sa seule URL est en panne
		{"toutes les URL, tous les domaines", alerts(true, false, all, all, any, any), ""},     // a et c ne le sont pas
		{"alerte de panne coupée", alerts(false, false, any, any, any, any), ""},
	}
	for _, c := range cases {
		g := groupOf(c.a, []model.ID{1, 2}, []model.ID{3}, []model.ID{4})
		if kind, _ := groupVerdict(g, states); kind != c.want {
			t.Errorf("%s : %q, attendu %q", c.name, kind, c.want)
		}
	}

	// Tous les domaines en panne, toutes leurs URL : le ET le plus strict passe.
	all3 := map[model.ID]urlState{1: stateDown, 2: stateDown, 3: stateDown, 4: stateDown}
	g := groupOf(alerts(true, false, all, all, any, any), []model.ID{1, 2}, []model.ID{3}, []model.ID{4})
	kind, detail := groupVerdict(g, all3)
	if kind != "down" || !strings.HasPrefix(detail, "3 domaines sur 3 : a.example, b.example, c.example") {
		t.Errorf("ET partout : %q %q", kind, detail)
	}
}

func TestGroupVerdictSlowAndPriority(t *testing.T) {
	const any, all = model.RuleAny, model.RuleAll
	// Une URL lente et une en panne : pour la lenteur, une panne compte comme « lente ou pire ».
	states := map[model.ID]urlState{1: stateSlow, 2: stateDown, 3: stateOK}
	g := groupOf(alerts(false, true, all, any, all, all), []model.ID{1, 2}, []model.ID{3})
	if kind, _ := groupVerdict(g, states); kind != "" { // le domaine b est en ligne : ET sur les domaines refusé
		t.Errorf("lenteur ET : %q, attendu rien", kind)
	}
	g = groupOf(alerts(false, true, all, any, all, any), []model.ID{1, 2}, []model.ID{3})
	if kind, detail := groupVerdict(g, states); kind != "slow" || detail != "1 domaine sur 2 : a.example" {
		t.Errorf("lenteur OU : %q %q", kind, detail)
	}
	// Les deux alertes actives : la panne l'emporte sur la lenteur.
	g = groupOf(alerts(true, true, any, any, any, any), []model.ID{1, 2}, []model.ID{3})
	if kind, _ := groupVerdict(g, states); kind != "down" {
		t.Errorf("priorité : %q, attendu down", kind)
	}
	// Panne coupée, lenteur active : une URL en panne compte alors comme lente.
	g = groupOf(alerts(false, true, any, any, any, any), []model.ID{2}, []model.ID{3})
	if kind, _ := groupVerdict(g, states); kind != "slow" {
		t.Errorf("panne comptée comme lenteur : %q", kind)
	}
	_ = all
}

func TestGroupVerdictIgnoresUnknown(t *testing.T) {
	const any, all = model.RuleAny, model.RuleAll
	// Un domaine dont aucune URL n'a d'état connu ne compte pas : en ET, le groupe est en panne quand tous les autres le sont.
	states := map[model.ID]urlState{1: stateDown, 2: stateUnknown}
	g := groupOf(alerts(true, false, any, all, any, any), []model.ID{1}, []model.ID{2})
	if kind, detail := groupVerdict(g, states); kind != "down" || detail != "1 domaine sur 1 : a.example" {
		t.Errorf("domaine inconnu : %q %q", kind, detail)
	}
	// Une URL inconnue ne compte pas non plus dans son domaine : ET sur les URL.
	states = map[model.ID]urlState{1: stateDown, 2: stateUnknown}
	g = groupOf(alerts(true, false, all, any, any, any), []model.ID{1, 2})
	if kind, _ := groupVerdict(g, states); kind != "down" {
		t.Errorf("URL inconnue : %q", kind)
	}
	// Rien de connu : pas d'incident.
	if kind, _ := groupVerdict(g, map[model.ID]urlState{}); kind != "" {
		t.Errorf("tout inconnu : %q", kind)
	}
}

func TestURLState(t *testing.T) {
	s := &Scheduler{}
	max200 := 200.0
	m := model.Monitor{ID: 1, FailureThreshold: 3, MaxTotalMs: &max200}
	ok := model.Check{Success: true, TotalMs: 100}
	slow := model.Check{Success: true, TotalMs: 900}
	fail := model.Check{Success: false}
	cases := []struct {
		name   string
		checks []model.Check
		want   urlState
	}{
		{"pas assez de mesures", []model.Check{fail, fail}, stateUnknown},
		{"trois échecs", []model.Check{fail, fail, fail, ok}, stateDown},
		{"un succès parmi les trois derniers", []model.Check{fail, ok, fail}, stateOK},
		{"trois lenteurs", []model.Check{slow, slow, slow}, stateSlow},
		{"lenteurs puis normal", []model.Check{ok, slow, slow}, stateOK},
		{"panne qui se rétablit", []model.Check{ok, fail, fail, fail}, stateOK},
	}
	for _, c := range cases {
		if got := s.urlStateOf(m, c.checks); got != c.want {
			t.Errorf("%s : %v, attendu %v", c.name, got, c.want)
		}
	}
}
