package activities

import (
	"testing"
	"time"
)

func TestAgendaValidation(t *testing.T) {
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().In(zone).Add(48 * time.Hour).Format("2006-01-02T15:04")
	base := AgendaForm{SectorID: 1, ActivityTypeID: 1, ScheduledAt: future, Status: "programada", Municipality: "Morelia", Place: "Escuela", Description: "Plática"}
	if _, err := base.validate(true); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"cancelada", "pospuesta", "realizada"} {
		f := base
		f.Status = status
		if _, err := f.validate(true); err == nil {
			t.Fatalf("new agenda accepted %s", status)
		}
	}
	for _, status := range []string{"cancelada", "pospuesta"} {
		f := base
		f.Status = status
		if _, err := f.validate(false); err == nil {
			t.Fatalf("missing reason accepted for %s", status)
		}
		f.AgendaNote = "Cambio de agenda"
		if _, err := f.validate(false); err != nil {
			t.Fatal(err)
		}
	}
	f := base
	f.ScheduledAt = "2000-01-01T09:00"
	if _, err := f.validate(true); err == nil {
		t.Fatal("past date accepted for a new agenda item")
	}
	if _, err := f.validate(false); err != nil {
		t.Fatal(err)
	}
}
