package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"app/database/factories"
	"app/services"
	"app/tests"

	"go.laravel.com/db"
)

func TestActivityRolesEnforceTheSameScopeOnMobile(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	operative := client.Create(factories.User)
	teamLeader := client.Create(factories.User)
	teamMember := client.Create(factories.User)
	otherShift := client.Create(factories.User)
	administrative := client.Create(factories.User)

	assignTestRole(t, ctx, operative.ID, "operativo")
	assignTestRole(t, ctx, teamLeader.ID, "comandante_turno")
	assignTestRole(t, ctx, teamMember.ID, "operativo")
	assignTestRole(t, ctx, otherShift.ID, "operativo")
	assignTestRole(t, ctx, administrative.ID, "administrativo")

	assignTestTurno(t, ctx, operative.ID, "TURNO A")
	assignTestTurno(t, ctx, teamLeader.ID, "TURNO A")
	assignTestTurno(t, ctx, teamMember.ID, "TURNO A")
	assignTestTurno(t, ctx, otherShift.ID, "TURNO B")
	assignTestTurno(t, ctx, administrative.ID, "ADMINISTRATIVO")

	sectorID, typeID := testActivityCatalogs(t, ctx)
	operativeActivity := createTestActivity(t, ctx, operative.ID, sectorID, typeID)
	teamActivity := createTestActivity(t, ctx, teamMember.ID, sectorID, typeID)
	otherActivity := createTestActivity(t, ctx, otherShift.ID, sectorID, typeID)
	update := validActivityUpdate(sectorID, typeID)

	operativeAPI := client.WithToken(createTestToken(t, ctx, operative.ID))
	operativeAPI.GetJSON("/api/v1/activities").
		AssertOK().
		AssertJSONCount("activities", 1).
		AssertJSONPath("activities.0.id", float64(operativeActivity))
	operativeAPI.PutJSON("/api/v1/activities/"+fmt.Sprint(teamActivity), update).AssertNotFound()

	leaderAPI := client.WithToken(createTestToken(t, ctx, teamLeader.ID))
	leaderAPI.GetJSON("/api/v1/activities").
		AssertOK().
		AssertJSONCount("activities", 2).
		AssertJSONPath("activities.0.id", float64(teamActivity)).
		AssertJSONPath("activities.1.id", float64(operativeActivity))
	leaderAPI.PutJSON("/api/v1/activities/"+fmt.Sprint(teamActivity), update).AssertOK()
	leaderAPI.PutJSON("/api/v1/activities/"+fmt.Sprint(otherActivity), update).AssertNotFound()

	administrativeAPI := client.WithToken(createTestToken(t, ctx, administrative.ID))
	administrativeAPI.GetJSON("/api/v1/activities").
		AssertOK().
		AssertJSONCount("activities", 3)
	administrativeAPI.PutJSON("/api/v1/activities/"+fmt.Sprint(otherActivity), update).AssertOK()
}

func assignTestRole(t *testing.T, ctx context.Context, userID int64, role string) {
	t.Helper()

	if _, err := db.Exec(ctx, `
		INSERT INTO role_user (user_id, role_id, created_at, updated_at)
		SELECT ?, id, NOW(), NOW() FROM roles WHERE name = ?
	`, userID, role); err != nil {
		t.Fatal(err)
	}
}

func assignTestTurno(t *testing.T, ctx context.Context, userID int64, shift string) {
	t.Helper()

	if _, err := db.Exec(ctx, `UPDATE users SET turno=? WHERE id=?`, shift, userID); err != nil {
		t.Fatal(err)
	}
}

func testActivityCatalogs(t *testing.T, ctx context.Context) (int64, int64) {
	t.Helper()

	sectorID, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_sectors WHERE is_test=0 ORDER BY id LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	typeID, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_types WHERE is_test=0 ORDER BY id LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}

	return sectorID, typeID
}

func createTestActivity(t *testing.T, ctx context.Context, userID, sectorID, typeID int64) int64 {
	t.Helper()

	result, err := db.Exec(ctx, `
		INSERT INTO activities (
			user_id, is_test, sector_id, activity_type_id, activity_at, status,
			municipality, place, street, street_number, neighborhood,
			description, attendees, created_at, updated_at
		) VALUES (?, 0, ?, ?, UTC_TIMESTAMP(6), 'realizada',
			'Morelia', 'Lugar', 'Calle', '1', 'Centro',
			'Actividad de prueba', 1, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))
	`, userID, sectorID, typeID)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func createTestToken(t *testing.T, ctx context.Context, userID int64) string {
	t.Helper()

	token := fmt.Sprintf("%064x", userID)
	if _, err := db.Exec(ctx, `
		INSERT INTO personal_access_tokens (
			user_id, name, token, device_id, platform, expires_at, created_at, updated_at
		) VALUES (?, 'scope-test', ?, ?, 'android', ?, NOW(), NOW())
	`, userID, services.HashToken(token), fmt.Sprintf("scope-%d", userID), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	return token
}

func validActivityUpdate(sectorID, typeID int64) map[string]any {
	return map[string]any{
		"sector_id":        sectorID,
		"activity_type_id": typeID,
		"status":           "realizada",
		"municipality":     "Morelia",
		"street":           "Calle actualizada",
		"street_number":    "2",
		"neighborhood":     "Centro",
		"description":      "Actividad actualizada",
		"attendees":        2,
	}
}
