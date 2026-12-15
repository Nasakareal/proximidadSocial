package feature_test

import (
	"app/database/factories"
	"app/tests"
	"fmt"
	"go.laravel.com/db"
	"testing"
	"time"
)

func TestMobileActivityUUIDRetryDoesNotCreateOrOverwrite(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	assignTestRole(t, ctx, user.ID, "operativo")
	assignTestRole(t, ctx, other.ID, "operativo")
	sector, kind := testActivityCatalogs(t, ctx)
	uuid := "80b4f835-64dd-4a45-9f19-a1f117f392a3"
	payload := validActivityUpdate(sector, kind)
	payload["client_uuid"] = uuid
	payload["captured_at"] = time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	payload["latitude"] = 19.70
	payload["longitude"] = -101.19
	payload["location_source"] = "gps"
	payload["location_accuracy_m"] = 10
	api := client.WithToken(createTestToken(t, ctx, user.ID))
	api.PostJSON("/api/v1/activities", payload).AssertCreated()
	api.PostJSON("/api/v1/activities", payload).AssertCreated()
	id, err := db.SelectOne[int64](ctx, `SELECT activity_id FROM mobile_activity_submissions WHERE user_id=? AND client_uuid=?`, user.ID, uuid)
	if err != nil || id <= 0 {
		t.Fatalf("submission: %d %v", id, err)
	}
	count, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM activities WHERE user_id=?`, user.ID)
	if err != nil || count != 1 {
		t.Fatalf("duplicate activity: %d %v", count, err)
	}
	payload["description"] = "Different content"
	api.PostJSON("/api/v1/activities", payload).AssertStatus(422)
	api.PutJSON(fmt.Sprintf("/api/v1/activities/%d", id), payload).AssertStatus(422)
	original, err := db.SelectOne[string](ctx, `SELECT description FROM activities WHERE id=?`, id)
	if err != nil || original == "Different content" {
		t.Fatalf("original overwritten: %s %v", original, err)
	}
	client.WithToken(createTestToken(t, ctx, other.ID)).PostJSON("/api/v1/activities", payload).AssertCreated()
	otherID, err := db.SelectOne[int64](ctx, `SELECT activity_id FROM mobile_activity_submissions WHERE user_id=? AND client_uuid=?`, other.ID, uuid)
	if err != nil || otherID == id || otherID <= 0 {
		t.Fatalf("cross-account collision: %d %v", otherID, err)
	}
}
