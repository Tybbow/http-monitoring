package model

import (
	"encoding/json"
	"testing"
)

func TestStatusSpec(t *testing.T) {
	cases := []struct {
		spec StatusSpec
		code int
		want bool
	}{
		{"", 200, true}, {"", 301, true}, {"", 404, false},
		{"503", 503, true}, {"503", 200, false},
		{"200,204", 204, true}, {"200, 204", 201, false},
		{"2xx", 299, true}, {"2XX", 300, false},
		{"200-299", 250, true}, {"200-299,404", 404, true}, {"200-299,404", 500, false},
	}
	for _, c := range cases {
		if err := c.spec.Validate(); err != nil {
			t.Errorf("%q : %v", c.spec, err)
		}
		if got := c.spec.Match(c.code); got != c.want {
			t.Errorf("%q.Match(%d) = %v", c.spec, c.code, got)
		}
	}
	for _, bad := range []StatusSpec{"abc", "99", "600", "6xx", "300-200", "200,,", "2x"} {
		if bad.Validate() == nil {
			t.Errorf("%q devrait être refusé", bad)
		}
	}
}

func TestStatusSpecJSON(t *testing.T) {
	var m struct{ S StatusSpec }
	for in, want := range map[string]StatusSpec{`{"S":503}`: "503", `{"S":0}`: "", `{"S":"2xx"}`: "2xx", `{"S":""}`: ""} {
		if err := json.Unmarshal([]byte(in), &m); err != nil || m.S != want {
			t.Errorf("%s → %q, %v", in, m.S, err)
		}
	}
	if json.Unmarshal([]byte(`{"S":true}`), &m) == nil {
		t.Error("un booléen doit être refusé")
	}
}
