package activities

import (
	"testing"
	"time"
)

func TestGoalValidation(t *testing.T) {
	base := GoalForm{Title: "Jornadas", Metric: "activities", Target: 10, StartDate: "2026-12-01", EndDate: "2026-12-31", Municipality: "Morelia"}
	start, end, err := base.validate()
	if err != nil {
		t.Fatal(err)
	}
	if start.Format(time.RFC3339) != "2026-12-01T06:00:00Z" || end.Format(time.RFC3339) != "2027-01-01T06:00:00Z" {
		t.Fatalf("Unexpected range: %s — %s", start, end)
	}
	for _, test := range []struct {
		name   string
		change func(*GoalForm)
	}{
		{"zero", func(f *GoalForm) { f.Target = 0 }},
		{"negative", func(f *GoalForm) { f.Target = -1 }},
		{"metric", func(f *GoalForm) { f.Metric = "unknown" }},
		{"date", func(f *GoalForm) { f.EndDate = "2026-11-30" }},
		{"city", func(f *GoalForm) { f.Municipality = "unknown" }},
		{"title", func(f *GoalForm) { f.Title = " " }},
		{"catalog", func(f *GoalForm) { f.SectorID = -1 }},
		{"municipality scope", func(f *GoalForm) { f.Metric = "municipalities"; f.Target = 2 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := base
			test.change(&f)
			if _, _, err := f.validate(); err == nil {
				t.Fatal("Invalid goal accepted")
			}
		})
	}
}
