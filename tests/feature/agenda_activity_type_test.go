package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"app/database/factories"
	"app/tests"

	"go.laravel.com/db"
)

func TestAgendaUpdateCanChangeActivityType(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	actor := client.Create(factories.User)
	assignTestRole(t, ctx, actor.ID, "super_admin")

	sectorID, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_sectors WHERE is_test=0 AND is_active=1 ORDER BY id LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	typeIDs, err := db.Select[int64](ctx, `SELECT id FROM activity_types WHERE is_test=0 AND is_active=1 ORDER BY id LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	if len(typeIDs) < 2 {
		t.Fatal("expected at least two activity types")
	}

	result, err := db.Exec(ctx, `
		INSERT INTO activities (
			user_id,is_test,sector_id,activity_type_id,activity_at,scheduled_at,status,
			municipality,place,description,created_at,updated_at
		) VALUES (?,0,?,?,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6),'programada',
			'Morelia','Escuela','Actividad programada',UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))
	`, actor.ID, sectorID, typeIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	activityID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}
	scheduled := time.Now().In(zone).Add(48 * time.Hour).Format("2006-01-02T15:04")

	client.ActingAs(&actor).Put("/activities/agenda/"+strconv.FormatInt(activityID, 10), url.Values{
		"sector_id":        {strconv.FormatInt(sectorID, 10)},
		"activity_type_id": {strconv.FormatInt(typeIDs[1], 10)},
		"scheduled_at":     {scheduled},
		"status":           {"programada"},
		"municipality":     {"Morelia"},
		"place":            {"Escuela"},
		"description":      {"Actividad programada"},
	}).AssertRedirect("/activities/agenda")

	client.AssertDatabaseHas("activities", db.Values{
		"id":               activityID,
		"activity_type_id": typeIDs[1],
	})
}
