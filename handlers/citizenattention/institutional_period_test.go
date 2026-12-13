package citizenattention

import (
	"testing"
	"time"
	"unicode/utf8"
)

func TestInstitutionalPeriodDates(t *testing.T) {
	loc, e := time.LoadLocation("America/Mexico_City")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, loc)
	for _, tc := range []struct{ in, from, to string }{
		{"junio 2026", "2026-06-01", "2026-06-30"}, {"julio 2026", "2026-07-01", "2026-07-31"}, {"trimestre 3 2026", "2026-07-01", "2026-09-30"}, {"del 1 al 15 de noviembre 2026", "2026-11-01", "2026-11-15"}, {"hoy", "2026-12-13", "2026-12-13"}, {"ayer", "2026-12-12", "2026-12-12"}, {"este mes", "2026-12-01", "2026-12-13"}, {"mes anterior", "2026-11-01", "2026-11-30"}, {"ultimos 7 dias", "2026-12-07", "2026-12-13"}, {"esta semana", "2026-12-07", "2026-12-13"}, {"MES NOVIEMBRE 2026", "2026-11-01", "2026-11-30"}, {"mes noviembe 2026", "2026-11-01", "2026-11-30"}, {"mes 2024-02", "2024-02-01", "2024-02-29"}, {"AÑO 2025", "2025-01-01", "2025-12-31"}, {"RANGO 01/12/2026 al 10/12/2026", "2026-12-01", "2026-12-10"}, {"2026-11-01 al 2026-12-03", "2026-11-01", "2026-12-03"}, {"2026-12", "2026-12-01", "2026-12-13"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			p, e := parseInstitutionalPeriod(tc.in, now)
			if e != nil || p.From.Format("2006-01-02") != tc.from || p.To.Format("2006-01-02") != tc.to {
				t.Fatal(p, e)
			}
		})
	}
	for _, s := range []string{"31/02/2026", "rango 01/12/2026", "2026-12-10 al 2026-12-01", "2027-01", "2026-13", "enero febrero 2026", "nada"} {
		if _, e := parseInstitutionalPeriod(s, now); e == nil {
			t.Fatal(s)
		}
	}
	p, e := parseInstitutionalPeriod("historico", now)
	if e != nil || !p.All {
		t.Fatal(p, e)
	}
	p, e = parseInstitutionalPeriod("este mes", now)
	if e != nil {
		t.Fatal(e)
	}
	prev := p.previous()
	if prev.From.Format("2006-01-02") != "2026-11-18" || prev.To.Format("2006-01-02") != "2026-11-30" {
		t.Fatal(prev)
	}
	if p.From.UTC().Hour() != 6 {
		t.Fatal(p.From.UTC())
	}
}
func TestInstitutionalFuzzyCommands(t *testing.T) {
	for _, tc := range []struct{ in, cmd, term string }{{"estadsticas noviembre 2026", "estadisticas", "noviembre 2026"}, {"dame las estadisticas este mes", "estadisticas", "este mes"}, {"expedinte Mario", "expediente", "Mario"}, {"patrula 3190", "patrulla", "3190"}, {"agnda", "agenda", ""}, {"rango 01/12/2026 al 10/12/2026", "estadisticas", "rango 01/12/2026 al 10/12/2026"}, {"noviembe 2026", "estadisticas", "noviembe 2026"}, {"ayuda", "ayuda", ""}, {"necesito las estadisticas de noviembre 2026", "estadisticas", "noviembre 2026"}, {"menu", "menu", ""}, {"texto desconocido", "menu", ""}} {
		a, b := institutionalCommand(tc.in)
		if a != tc.cmd || b != tc.term {
			t.Fatalf("%q: %q %q", tc.in, a, b)
		}
	}
}
func TestInstitutionalPeriodLists(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	for _, payload := range []map[string]any{institutionalPeriodMenu("Selecciona"), institutionalCalendarMenu("Mes", "mes", now), institutionalCalendarMenu("Año", "ano", now)} {
		i := payload["interactive"].(map[string]any)
		a := i["action"].(map[string]any)
		sec := a["sections"].([]map[string]any)[0]
		rows := sec["rows"].([]map[string]string)
		if len(rows) != 10 || utf8.RuneCountInString(sec["title"].(string)) > 24 || utf8.RuneCountInString(a["button"].(string)) > 20 {
			t.Fatal(payload)
		}
		seen := map[string]bool{}
		for _, r := range rows {
			if seen[r["id"]] || utf8.RuneCountInString(r["title"]) > 24 || utf8.RuneCountInString(r["description"]) > 72 || len(r["id"]) > 200 {
				t.Fatal(r)
			}
			seen[r["id"]] = true
			var m incoming
			m.Type = "interactive"
			m.Interactive.Type = "list_reply"
			m.Interactive.ListReply.ID = r["id"]
			cmd, _ := institutionalIncomingCommand(m)
			if cmd != "estadisticas" && r["id"] != "inst_period_back" {
				t.Fatal(r, cmd)
			}
		}
	}
}

func TestInstitutionalExtraPeriods(t *testing.T) {
	p := institutionalExtraPeriodMenu("Más periodos")
	rows := p["interactive"].(map[string]any)["action"].(map[string]any)["sections"].([]map[string]any)[0]["rows"].([]map[string]string)
	if len(rows) > 10 {
		t.Fatal(rows)
	}
	for i, r := range rows {
		if utf8.RuneCountInString(r["title"]) > 24 || utf8.RuneCountInString(r["description"]) > 72 {
			t.Fatal(r)
		}
		var m incoming
		m.Type = "interactive"
		m.Interactive.Type = "list_reply"
		m.Interactive.ListReply.ID = r["id"]
		a, b := institutionalIncomingCommand(m)
		if a != "estadisticas" || b != institutionalExtraPeriods[i].Term {
			t.Fatal(r, a, b)
		}
	}
}
