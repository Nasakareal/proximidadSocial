package mobilehttp

import "testing"

func TestIsPath(t *testing.T) {
	for _, c := range []struct {
		path string
		want bool
	}{
		{"/api/v1/settings/users", true}, {"/api/v1/activities/agenda", true}, {"/settings/users", false}, {"/api/v10/settings/users", false}, {"/api/whatsapp/webhook", false}, {"/activities/agenda", false},
	} {
		if IsPath(c.path) != c.want {
			t.Errorf("%s: expected %v", c.path, c.want)
		}
	}
}
