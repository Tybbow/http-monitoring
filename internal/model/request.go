package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// StatusSpec : codes HTTP acceptés. Vide = tout 2xx et 3xx. Sinon une liste séparée par des virgules, chaque élément
// étant un code (503), une classe (2xx) ou une plage (200-299) : « 200,204,3xx ».
type StatusSpec string

func (s *StatusSpec) UnmarshalJSON(b []byte) error {
	var n int
	if json.Unmarshal(b, &n) == nil { // ancien format : un nombre (0 = par défaut)
		if n == 0 {
			*s = ""
		} else {
			*s = StatusSpec(strconv.Itoa(n))
		}
		return nil
	}
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return fmt.Errorf("expected_status : texte attendu (200,204 ou 2xx)")
	}
	*s = StatusSpec(strings.TrimSpace(str))
	return nil
}

// statusRange : bornes (incluses) d'un élément de la liste.
func statusRange(item string) (lo, hi int, err error) {
	item = strings.ToLower(strings.TrimSpace(item))
	bad := fmt.Errorf("code attendu invalide : « %s » (exemples : 200, 2xx, 200-299)", item)
	switch {
	case len(item) == 3 && item[1:] == "xx":
		c, e := strconv.Atoi(item[:1])
		if e != nil || c < 1 || c > 5 {
			return 0, 0, bad
		}
		return c * 100, c*100 + 99, nil
	case strings.Contains(item, "-"):
		a, b, _ := strings.Cut(item, "-")
		lo, e1 := strconv.Atoi(strings.TrimSpace(a))
		hi, e2 := strconv.Atoi(strings.TrimSpace(b))
		if e1 != nil || e2 != nil || lo < 100 || hi > 599 || lo > hi {
			return 0, 0, bad
		}
		return lo, hi, nil
	default:
		c, e := strconv.Atoi(item)
		if e != nil || c < 100 || c > 599 {
			return 0, 0, bad
		}
		return c, c, nil
	}
}

// Validate vérifie la syntaxe.
func (s StatusSpec) Validate() error {
	if strings.TrimSpace(string(s)) == "" {
		return nil
	}
	for _, item := range strings.Split(string(s), ",") {
		if _, _, err := statusRange(item); err != nil {
			return err
		}
	}
	return nil
}

// Match : ce code HTTP est-il accepté ?
func (s StatusSpec) Match(code int) bool {
	if strings.TrimSpace(string(s)) == "" {
		return code >= 200 && code < 400
	}
	for _, item := range strings.Split(string(s), ",") {
		if lo, hi, err := statusRange(item); err == nil && code >= lo && code <= hi {
			return true
		}
	}
	return false
}

// Auth : identifiant prêt à servir, valeurs en clair (uniquement en mémoire, le temps de la requête).
type Auth struct {
	Name       string // nom de l'identifiant, pour les messages
	Kind       string // basic, bearer ou header
	HeaderName string // kind = header : nom de l'en-tête
	Username   string // kind = basic
	Secret     string // mot de passe, jeton ou valeur de l'en-tête
}

// Credential : identifiant tel que l'API le montre ; la valeur secrète n'en sort jamais.
type Credential struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	HeaderName string    `json:"header_name"`
	Username   string    `json:"username"`
	UsedBy     int       `json:"used_by"` // nombre d'URL qui l'utilisent
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
