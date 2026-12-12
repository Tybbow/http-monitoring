package model

import (
	"fmt"
	"slices"
	"strings"
)

// DomainTally : l'état des URL d'un domaine, pour juger un groupe. Seules comptent les URL dont l'état est connu.
type DomainTally struct {
	Name  string
	Known int // URL dont l'état est connu
	Down  int // URL en panne
	Slow  int // URL lentes ou pires (une URL en panne compte aussi ici)
}

// RuleHit applique une règle ET / OU : hit constats vrais sur total. Sans constat vrai, elle ne l'est jamais.
func RuleHit(rule string, hit, total int) bool {
	if total == 0 || hit == 0 {
		return false
	}
	if rule == RuleAll {
		return hit == total
	}
	return true
}

// Evaluate dit ce que vaut le groupe d'après l'état de ses domaines : "down", "slow" ou "" (rien à signaler), avec les
// domaines touchés et le nombre de domaines comptés (ceux dont au moins une URL a un état connu). La panne l'emporte sur la
// lenteur. Les alertes coupées du groupe (Down, Slow) comptent seulement si respectFlags est vrai : le checker les respecte,
// l'affichage montre l'état du groupe même quand ses alertes sont coupées.
func (a GroupAlerts) Evaluate(domains []DomainTally, respectFlags bool) (kind string, names []string, counted int) {
	var down, slow []string
	for _, d := range domains {
		if d.Known == 0 {
			continue
		}
		counted++
		if RuleHit(a.DownDomain, d.Down, d.Known) {
			down = append(down, d.Name)
		}
		if RuleHit(a.SlowDomain, d.Slow, d.Known) {
			slow = append(slow, d.Name)
		}
	}
	switch {
	case (a.Down || !respectFlags) && RuleHit(a.DownGroup, len(down), counted):
		return "down", down, counted
	case (a.Slow || !respectFlags) && RuleHit(a.SlowGroup, len(slow), counted):
		return "slow", slow, counted
	}
	return "", nil, counted
}

// DescribeDomains : « 2 domaines sur 5 : a.com, b.com » (cinq noms au plus).
func DescribeDomains(names []string, total int) string {
	shown := names
	if len(shown) > 5 {
		shown = append(slices.Clone(names[:5]), "…")
	}
	word := "domaine"
	if len(names) > 1 {
		word = "domaines"
	}
	return fmt.Sprintf("%d %s sur %d : %s", len(names), word, total, strings.Join(shown, ", "))
}
