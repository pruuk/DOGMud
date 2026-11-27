package rooms

import "testing"

// Listed is the one rule for which corpses look's ground listing shows.
func TestCorpseListed(t *testing.T) {
	cases := []struct {
		name string
		c    Corpse
		want bool
	}{
		{"mob corpse", Corpse{MobId: 1}, true},
		{"player corpse", Corpse{UserId: 2}, true},
		{"prunable mob corpse", Corpse{MobId: 1, Prunable: true}, false},
		{"prunable player corpse", Corpse{UserId: 2, Prunable: true}, false},
		{"neither mob nor player", Corpse{}, false},
	}
	for _, tc := range cases {
		if got := tc.c.Listed(); got != tc.want {
			t.Errorf("%s: Listed() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
