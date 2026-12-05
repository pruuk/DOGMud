package items

import "testing"

// Plan 3c A7: the throwable subtype and nothing else is throwable; a
// drinkable potion is not, nor is an empty spec.
func TestItemSpec_IsThrowable(t *testing.T) {
	cases := []struct {
		spec ItemSpec
		want bool
	}{
		{ItemSpec{Type: Object, Subtype: Throwable}, true},
		{ItemSpec{Type: Potion, Subtype: Throwable}, true},
		{ItemSpec{Type: Potion, Subtype: Drinkable}, false},
		{ItemSpec{}, false},
	}
	for _, tc := range cases {
		if got := tc.spec.IsThrowable(); got != tc.want {
			t.Errorf("%s/%s: IsThrowable() = %v, want %v", tc.spec.Type, tc.spec.Subtype, got, tc.want)
		}
	}
}
