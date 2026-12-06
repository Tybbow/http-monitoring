package probe

import (
	"html"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Header : un en-tête de la réponse.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Response : le détail d'une réponse, pour le test d'une URL (voir Inspect).
type Response struct {
	Proto   string   `json:"proto"`   // HTTP/1.1, HTTP/2.0…
	Title   string   `json:"title"`   // contenu de <title>, vide si la page n'en a pas
	Headers []Header `json:"headers"` // tous les en-têtes, par ordre alphabétique ; un par valeur (Set-Cookie…)
}

// headerList range les en-têtes par nom : une carte Go n'a pas d'ordre, et l'ordre d'origine du serveur est perdu.
func headerList(h http.Header) []Header {
	names := make([]string, 0, len(h))
	for k := range h {
		names = append(names, k)
	}
	sort.Strings(names)
	out := []Header{}
	for _, k := range names {
		for _, v := range h[k] {
			out = append(out, Header{Name: k, Value: v})
		}
	}
	return out
}

var titleTag = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// pageTitle lit le titre d'une page HTML dans ses 256 premiers Ko ; vide pour tout autre type de contenu.
func pageTitle(body []byte, contentType string) string {
	if ct := strings.ToLower(contentType); ct != "" && !strings.Contains(ct, "html") {
		return ""
	}
	if len(body) > 256<<10 {
		body = body[:256<<10]
	}
	m := titleTag.FindSubmatch(body)
	if m == nil {
		return ""
	}
	raw := m[1]
	if !utf8.Valid(raw) { // page en ISO-8859-1 : chaque octet est un caractère
		runes := make([]rune, len(raw))
		for i, b := range raw {
			runes[i] = rune(b)
		}
		raw = []byte(string(runes))
	}
	t := strings.Join(strings.Fields(html.UnescapeString(string(raw))), " ")
	if r := []rune(t); len(r) > 300 {
		t = string(r[:300]) + "…"
	}
	return t
}
