package logging

import (
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
)

// Anonymisation des journaux avant de les confier au support : les domaines, les URL, les adresses IP, les serveurs DNS et les
// adresses mail sont remplacés par des repères stables (« domaine-001 », « url-003 », « ip-002 », « dns-001 », « email-001 ») :
// la même valeur porte le même repère dans tous les fichiers, donc les journaux restent lisibles (on voit que le même domaine
// revient) sans rien révéler. C'est un travail « au mieux » : un aperçu permet de vérifier avant de télécharger.

// Known : ce que la base connaît et qu'il faut masquer à coup sûr, même quand rien dans le texte ne le désigne comme tel.
type Known struct {
	Domains []string // noms de domaine surveillés
	URLs    []string // adresses des URL surveillées
	DNS     []string // serveurs DNS (adresses ou noms)
	Hosts   []string // autres noms d'hôtes : proxy, adresse publique de l'interface…
}

// Anonymizer remplace les valeurs sensibles. Les repères sont attribués dans l'ordre d'apparition.
type Anonymizer struct {
	known  map[string]string // valeur en minuscules → repère
	labels map[string]int    // compteur par préfixe
	urls   *regexp.Regexp
	hosts  *regexp.Regexp
	known2 *regexp.Regexp // les valeurs connues (domaines, URL, DNS, hôtes)
	dnsSet map[string]bool
}

var (
	reURL     = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>]+`)
	reEmail   = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+`)
	reIPv4    = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reIPv6    = regexp.MustCompile(`[0-9A-Fa-f:.]*:[0-9A-Fa-f:.]*:[0-9A-Fa-f:.]*`)
	reTLDs    = `com|net|org|fr|io|eu|de|es|uk|info|biz|dev|app|co|us|ca|be|ch|nl|it|ru|cn|jp|example|local|lan|internal|corp|test|invalid`
	reGeneric = regexp.MustCompile(`(?i)\b(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+(?:` + reTLDs + `)\b`)
)

// NewAnonymizer prépare une anonymisation avec ce que la base sait.
func NewAnonymizer(k Known) *Anonymizer {
	a := &Anonymizer{known: map[string]string{}, labels: map[string]int{}, dnsSet: map[string]bool{}}
	var literals []string
	add := func(prefix string, list []string) {
		for _, v := range list {
			v = strings.TrimSpace(v)
			if v == "" || len(v) < 3 {
				continue
			}
			literals = append(literals, v)
			if prefix == "dns" {
				a.dnsSet[strings.ToLower(v)] = true
			}
		}
	}
	add("url", k.URLs)
	add("domaine", k.Domains)
	add("dns", k.DNS)
	add("domaine", k.Hosts)
	// Le préfixe de chaque valeur connue : une URL est une URL, même si elle contient un domaine connu.
	kind := map[string]string{}
	for _, v := range k.Domains {
		kind[strings.ToLower(strings.TrimSpace(v))] = "domaine"
	}
	for _, v := range k.Hosts {
		kind[strings.ToLower(strings.TrimSpace(v))] = "domaine"
	}
	for _, v := range k.DNS {
		kind[strings.ToLower(strings.TrimSpace(v))] = "dns"
	}
	for _, v := range k.URLs {
		kind[strings.ToLower(strings.TrimSpace(v))] = "url"
	}
	sort.Slice(literals, func(i, j int) bool { return len(literals[i]) > len(literals[j]) })
	var parts []string
	seen := map[string]bool{}
	for _, l := range literals {
		if low := strings.ToLower(l); !seen[low] {
			seen[low] = true
			parts = append(parts, regexp.QuoteMeta(l))
			a.known[low] = kind[low]
		}
	}
	if len(parts) > 0 {
		a.known2 = regexp.MustCompile(`(?i)` + strings.Join(parts, "|"))
	}
	return a
}

// label : le repère d'une valeur (le même à chaque fois).
func (a *Anonymizer) label(prefix, value string) string {
	key := prefix + "\x00" + strings.ToLower(value)
	if l, ok := a.known[key]; ok {
		return l
	}
	a.labels[prefix]++
	l := fmt.Sprintf("%s-%03d", prefix, a.labels[prefix])
	a.known[key] = l
	return l
}

// Line anonymise une ligne de journal.
func (a *Anonymizer) Line(s string) string {
	// 1. Les valeurs connues de la base (URL, domaines, serveurs DNS), les plus longues d'abord.
	if a.known2 != nil {
		s = a.known2.ReplaceAllStringFunc(s, func(m string) string {
			prefix := a.known[strings.ToLower(m)]
			if prefix == "" {
				prefix = "domaine"
			}
			return a.label(prefix, m)
		})
	}
	// 2. Les adresses (URL) qui restent, les adresses mail, puis les noms d'hôtes et les adresses IP.
	s = reURL.ReplaceAllStringFunc(s, func(m string) string {
		trimmed := strings.TrimRight(m, ".,;)")
		return a.label("url", trimmed) + m[len(trimmed):]
	})
	s = reEmail.ReplaceAllStringFunc(s, func(m string) string { return a.label("email", m) })
	s = reGeneric.ReplaceAllStringFunc(s, func(m string) string {
		if a.isLabel(m) {
			return m
		}
		return a.label("domaine", m)
	})
	s = reIPv6.ReplaceAllStringFunc(s, func(m string) string {
		if net.ParseIP(strings.Trim(m, ".")) == nil || strings.Count(m, ":") < 2 {
			return m // une heure (21:36:54), pas une adresse
		}
		return a.label(a.ipPrefix(m), strings.Trim(m, "."))
	})
	s = reIPv4.ReplaceAllStringFunc(s, func(m string) string {
		if net.ParseIP(m) == nil {
			return m // un numéro de version, par exemple 1.9.2.1000
		}
		return a.label(a.ipPrefix(m), m)
	})
	return s
}

// ipPrefix : « dns » pour un serveur DNS connu, « ip » pour le reste.
func (a *Anonymizer) ipPrefix(v string) string {
	if a.dnsSet[strings.ToLower(v)] {
		return "dns"
	}
	return "ip"
}

// isLabel : la valeur est déjà un repère (« domaine-001 », « https://… » déjà remplacé n'existe plus).
func (a *Anonymizer) isLabel(v string) bool {
	for _, p := range []string{"domaine-", "url-", "ip-", "dns-", "email-"} {
		if strings.HasPrefix(v, p) {
			return true
		}
	}
	return false
}
