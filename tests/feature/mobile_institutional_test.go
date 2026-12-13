package feature_test

import (
	"app/tests"
	"testing"
)

var institutionalMobilePaths = []string{
	"/api/v1/settings",
	"/api/v1/settings/users",
	"/api/v1/settings/roles",
	"/api/v1/settings/permissions",
	"/api/v1/settings/personal/list",
	"/api/v1/settings/patrullas/list",
	"/api/v1/settings/armamentos/list",
	"/api/v1/settings/resguardos/1/1/1",
	"/api/v1/citizen-attention/list",
	"/api/v1/gender-cases/list",
	"/api/v1/activities/agenda",
	"/api/v1/activities/goals",
	"/api/v1/activities/statistics",
}

func TestInstitutionalMobileRequiresToken(t *testing.T) {
	client := tests.New(t)
	for _, path := range institutionalMobilePaths {
		client.GetJSON(path).AssertUnauthorized()
	}
}

func TestInstitutionalMobileBlocksBeta(t *testing.T) {
	client := tests.New(t)
	f := makeBetaFixture(t, client.Context())
	api := client.WithToken(f.Token)
	for _, path := range institutionalMobilePaths {
		api.GetJSON(path).AssertForbidden()
	}
}
