package personal

import "testing"

func TestApproximateName(t *testing.T) {
	for _, tc := range []struct {
		q, n string
		want bool
	}{
		{"Mairo", "Mario Bautista", true}, {"Mario Bautsta", "Mario Bautista", true}, {"Bautista Mario", "Mario Bautista", true}, {"alvarez", "Álvarez", true}, {"Mario Mario", "Mario Bautista", false}, {"Xyz", "Mario Bautista", false}, {"Ana", "Eva", false}, {"Mairo Soto", "Mario Bautista", false},
	} {
		if got := approximateName(tc.q, tc.n); got != tc.want {
			t.Fatalf("%q %q: %v", tc.q, tc.n, got)
		}
	}
}
