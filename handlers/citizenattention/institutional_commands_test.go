package citizenattention

import (
	"net/url"
	"strings"
	"testing"
)

func TestInstitutionalCommands(t *testing.T) {
	for _, tc := range []struct{ input, cmd, term string }{{"Expediente Mario", "expediente", "Mario"}, {"3 0034", "patrulla", "0034"}, {"ESTADÍSTICAS", "estadisticas", ""}, {"hola", "menu", ""}, {"armamento ABC", "armamento", "ABC"}, {"expediente " + strings.Repeat("a", 101), "expediente", ""}} {
		a, b := institutionalCommand(tc.input)
		if a != tc.cmd || b != tc.term {
			t.Fatalf("%q => %q %q", tc.input, a, b)
		}
	}
}
func TestInstitutionalURL(t *testing.T) {
	t.Setenv("WHATSAPP_INSTITUTIONAL_URL", "https://example.org/")
	term := "Mario + Álvarez & hijo"
	raw := institutionalURL("/settings/personal", term)
	u, e := url.Parse(raw)
	if e != nil || u.Path != "/settings/personal" || u.RawQuery != "" {
		t.Fatal(raw, e)
	}
	v, e := url.ParseQuery(u.Fragment)
	if e != nil || v.Get("search") != term {
		t.Fatal(raw, v, e)
	}
	for _, bad := range []string{"http://example.org", "https://user@example.org", "https://example.org/path", "https://example.org/?x=1"} {
		t.Setenv("WHATSAPP_INSTITUTIONAL_URL", bad)
		if institutionalURL("/settings/personal", "") != "" {
			t.Fatal(bad)
		}
	}
}
