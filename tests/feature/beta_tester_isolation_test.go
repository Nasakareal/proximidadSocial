package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"app/services"
	"app/tests"

	"go.laravel.com/db"
)

type betaFixture struct {
	Token              string
	UserID             int64
	OwnActivity        int64
	OtherActivity      int64
	InstitutionalID    int64
	InstitutionalPhoto int64
	OtherPhoto         int64
	SectorID           int64
	TypeID             int64
}

func insertID(t *testing.T, ctx context.Context, query string, args ...any) int64 {
	t.Helper()
	result, err := db.Exec(ctx, query, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func makeBetaFixture(t *testing.T, ctx context.Context) betaFixture {
	t.Helper()
	betaRole, err := db.SelectOne[int64](ctx, `SELECT id FROM roles WHERE name='beta_tester'`)
	if err != nil {
		t.Fatal(err)
	}
	betaSector, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_sectors WHERE is_test=1 LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	betaType, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_types WHERE is_test=1 LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	institutionalSector, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_sectors WHERE is_test=0 LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	institutionalType, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_types WHERE is_test=0 LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}

	createTester := func(email string) int64 {
		id := insertID(t, ctx, `INSERT INTO users(name,email,password,created_at,updated_at) VALUES(?,?,'unused',NOW(),NOW())`, email, email)
		if _, err := db.Exec(ctx, `INSERT INTO role_user(user_id,role_id,created_at,updated_at) VALUES(?,?,NOW(),NOW())`, id, betaRole); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO beta_testers(user_id,is_active,expires_at,activity_limit,storage_limit_bytes,created_at,updated_at) VALUES(?,1,?,100,52428800,NOW(),NOW())`, id, time.Now().Add(24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		return id
	}
	owner := createTester("beta-owner@example.test")
	other := createTester("beta-other@example.test")
	institutional := insertID(t, ctx, `INSERT INTO users(name,email,password,created_at,updated_at) VALUES('Institutional','institutional@example.test','unused',NOW(),NOW())`)

	activity := func(userID int64, test bool, sectorID, typeID int64) int64 {
		return insertID(t, ctx, `INSERT INTO activities(user_id,is_test,sector_id,activity_type_id,activity_at,status,municipality,place,street,street_number,neighborhood,description,attendees,created_at,updated_at) VALUES(?,?,?,?,NOW(),'realizada','Morelia','Lugar','Calle','1','Centro','Actividad',10,NOW(),NOW())`, userID, test, sectorID, typeID)
	}
	ownActivity := activity(owner, true, betaSector, betaType)
	otherActivity := activity(other, true, betaSector, betaType)
	institutionalActivity := activity(institutional, false, institutionalSector, institutionalType)
	photoID := insertID(t, ctx, `INSERT INTO activity_photos(activity_id,storage_path,mime_type,size_bytes,created_at) VALUES(?,'1-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.jpg','image/jpeg',10,NOW())`, institutionalActivity)
	otherPhoto := insertID(t, ctx, `INSERT INTO activity_photos(activity_id,storage_path,mime_type,size_bytes,created_at) VALUES(?,'2-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.jpg','image/jpeg',10,NOW())`, otherActivity)

	token := fmt.Sprintf("%064x", owner)
	if _, err := db.Exec(ctx, `INSERT INTO personal_access_tokens(user_id,name,token,device_id,platform,expires_at,created_at,updated_at) VALUES(?,'test',?,'device','android',?,NOW(),NOW())`, owner, services.HashToken(token), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return betaFixture{Token: token, UserID: owner, OwnActivity: ownActivity, OtherActivity: otherActivity, InstitutionalID: institutionalActivity, InstitutionalPhoto: photoID, OtherPhoto: otherPhoto, SectorID: betaSector, TypeID: betaType}
}

func validActivity(f betaFixture) map[string]any {
	return map[string]any{
		"sector_id": f.SectorID, "activity_type_id": f.TypeID, "status": "realizada", "municipality": "Morelia",
		"street": "Calle de prueba", "street_number": "10", "neighborhood": "Centro", "description": "Registro ficticio", "attendees": 1,
	}
}

func TestBetaTesterCannotAccessInstitutionalOrOtherTesterRecords(t *testing.T) {
	client := tests.New(t)
	f := makeBetaFixture(t, client.Context())
	api := client.WithToken(f.Token)

	api.GetJSON(fmt.Sprintf("/api/v1/activities/%d", f.InstitutionalID)).AssertNotFound()
	api.GetJSON(fmt.Sprintf("/api/v1/activities/%d", f.OtherActivity)).AssertNotFound()
	api.PutJSON(fmt.Sprintf("/api/v1/activities/%d", f.InstitutionalID), validActivity(f)).AssertNotFound()
	api.PutJSON(fmt.Sprintf("/api/v1/activities/%d", f.OtherActivity), validActivity(f)).AssertNotFound()
	api.DeleteJSON(fmt.Sprintf("/api/v1/activities/%d", f.InstitutionalID), map[string]any{"deletion_reason": "prueba"}).AssertNotFound()
	api.DeleteJSON(fmt.Sprintf("/api/v1/activities/%d", f.OtherActivity), map[string]any{"deletion_reason": "prueba"}).AssertNotFound()
	api.GetJSON(fmt.Sprintf("/api/v1/activities/%d/photos/%d", f.InstitutionalID, f.InstitutionalPhoto)).AssertNotFound()
	api.GetJSON(fmt.Sprintf("/api/v1/activities/%d/photos/%d", f.OtherActivity, f.OtherPhoto)).AssertNotFound()
}

func TestBetaTesterCanCreateWithoutCoordinatesAndServerMarksRecordAsTest(t *testing.T) {
	client := tests.New(t)
	f := makeBetaFixture(t, client.Context())

	client.WithToken(f.Token).PostJSON("/api/v1/activities", validActivity(f)).AssertCreated()
	count, err := db.SelectOne[int](client.Context(), `SELECT COUNT(*) FROM activities WHERE user_id=? AND is_test=1 AND latitude IS NULL AND longitude IS NULL`, f.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected two isolated test activities, got %d", count)
	}
}

func TestBetaTesterCannotEscalateScopeWithMapFilters(t *testing.T) {
	client := tests.New(t)
	f := makeBetaFixture(t, client.Context())

	client.WithToken(f.Token).GetJSON("/api/v1/activities/map/points?south=-90&north=90&west=-180&east=180&own=0").AssertOK().AssertJSONPath("counts.total", float64(1))
	client.WithToken(f.Token).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("demo_mode", true).AssertJSONPath("demo_label", "MODO DE PRUEBAS")
}
