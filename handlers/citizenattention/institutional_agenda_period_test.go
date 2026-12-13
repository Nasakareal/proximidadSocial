package citizenattention

import (
	"testing"
	"time"
)

func TestInstitutionalAgendaAllowsFuture(t *testing.T) {
	now := time.Date(2026, 12, 13, 2, 0, 0, 0, time.FixedZone("MX", -6*3600))
	for _, tc := range []struct{ term, from, to string }{{"mañana", "2026-12-14", "2026-12-14"}, {"próximos 7 días", "2026-12-13", "2026-12-19"}, {"próxima semana", "2026-12-14", "2026-12-20"}, {"rango 14/12/2026 al 20/12/2026", "2026-12-14", "2026-12-20"}} {
		p, e := parseInstitutionalPeriodMode(tc.term, now, true)
		if e != nil || p.From.Format("2006-01-02") != tc.from || p.To.Format("2006-01-02") != tc.to {
			t.Fatalf("%s: %v %v", tc.term, p, e)
		}
		if _, e = parseInstitutionalPeriod(tc.term, now); e == nil {
			t.Fatalf("statistics accepted future: %s", tc.term)
		}
	}
}
func TestInstitutionalKardexAlias(t *testing.T) {
	cmd, term := institutionalCommand("Kardex Mario Bautista")
	if cmd != "expediente" || term != "Mario Bautista" {
		t.Fatal(cmd, term)
	}
	cmd, term = institutionalCommand("EXPEDIENTE ID 12 ARCHIVO 45")
	if cmd != "expediente" || term != "ID 12 ARCHIVO 45" {
		t.Fatal(cmd, term)
	}
}
