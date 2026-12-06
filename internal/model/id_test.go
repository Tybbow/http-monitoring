package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func useTestKey(t *testing.T) {
	t.Helper()
	if err := UseIDKey([]byte("une-clé-de-test-assez-longue")); err != nil {
		t.Fatal(err)
	}
}

func TestIDRoundTrip(t *testing.T) {
	useTestKey(t)
	seen := map[string]ID{}
	for _, n := range []ID{1, 2, 3, 42, 109, 100000, 1 << 40, 1<<58 - 1} {
		s, err := n.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 10 || strings.Trim(s, alphabet) != "" {
			t.Errorf("%d: %q n'est pas 10 chiffres/lettres", n, s)
		}
		if back, ok := ParseID(s); !ok || back != n {
			t.Errorf("%d → %q → %d (ok=%v)", n, s, back, ok)
		}
		if prev, dup := seen[s]; dup {
			t.Errorf("%d et %d donnent le même texte %q", n, prev, s)
		}
		seen[s] = n
	}
}

// Des numéros qui se suivent ne doivent donner aucun texte qui se suit.
func TestIDNotSequential(t *testing.T) {
	useTestKey(t)
	a, _ := ID(1).Encode()
	b, _ := ID(2).Encode()
	same := 0
	for i := range a {
		if a[i] == b[i] {
			same++
		}
	}
	if same > 4 {
		t.Errorf("%q et %q se ressemblent trop", a, b)
	}
}

func TestIDKeyChangesIDs(t *testing.T) {
	useTestKey(t)
	a, _ := ID(7).Encode()
	if err := UseIDKey([]byte("une-autre-clé-tout-autant-longue")); err != nil {
		t.Fatal(err)
	}
	b, _ := ID(7).Encode()
	if a == b {
		t.Error("deux clés différentes donnent le même identifiant")
	}
	if back, ok := ParseID(a); ok && back == 7 {
		t.Error("un identifiant d'une autre clé est accepté")
	}
}

func TestParseIDRejects(t *testing.T) {
	useTestKey(t)
	// Mauvaise longueur ou caractère, et « zzzzzzzzzz » qui dépasse 2^58.
	for _, s := range []string{"", "1", "109", "109'", "123456789", "12345678901", "abcdefghi!", "         ", "zzzzzzzzzz"} {
		if _, ok := ParseID(s); ok {
			t.Errorf("%q accepté", s)
		}
	}
}

func TestIDJSON(t *testing.T) {
	useTestKey(t)
	type row struct {
		ID  ID  `json:"id"`
		Ref *ID `json:"ref"`
	}
	n := ID(42)
	raw, err := json.Marshal(row{ID: 7, Ref: &n})
	if err != nil {
		t.Fatal(err)
	}
	var back row
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	if back.ID != 7 || back.Ref == nil || *back.Ref != 42 {
		t.Errorf("aller-retour: %s → %+v", raw, back)
	}
	if err := json.Unmarshal([]byte(`{"id": 7}`), &back); err == nil {
		t.Error("un nombre n'est plus un identifiant")
	}
	if err := json.Unmarshal([]byte(`{"id": "nimporte"}`), &back); err == nil {
		t.Error("un texte quelconque n'est pas un identifiant")
	}
}

func TestIDWithoutKey(t *testing.T) {
	idCipher.Store(nil)
	if _, err := json.Marshal(ID(1)); err == nil {
		t.Error("sans clé, l'identifiant ne doit pas sortir en clair")
	}
	if _, ok := ParseID("0123456789"); ok {
		t.Error("sans clé, rien ne se décode")
	}
}
