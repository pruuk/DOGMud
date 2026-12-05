package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
)

// CastAtRisk is the one hazard rule the touch deck's stripes read: true
// exactly when the casting round would roll against a disruption above zero.
func TestCastAtRisk_ByPosition(t *testing.T) {
	cases := []struct {
		name string
		pos  position.State
		want bool
	}{
		{"standing", position.Standing, false},
		{"prone", position.Prone, true},
		{"supine", position.Supine, true},
		{"clinch", position.Clinch, true},
		{"mount", position.Mount, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ch := &characters.Character{}
			putInPosition(t, ch, c.pos)
			if got := CastAtRisk(ch); got != c.want {
				t.Fatalf("CastAtRisk(%s) = %v, want %v", c.name, got, c.want)
			}
		})
	}
}

func TestCastAtRisk_Sitting(t *testing.T) {
	ch := &characters.Character{Position: position.NewMachine()}
	if err := ch.Position.TransitionToSitting(state.TransitionReason{Trigger: "test_setup"}); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if !CastAtRisk(ch) {
		t.Fatal("sitting should put a cast at risk")
	}
}

func TestCastAtRisk_NoPositionMachine(t *testing.T) {
	if CastAtRisk(&characters.Character{}) || CastAtRisk(nil) {
		t.Fatal("no position machine means no risk")
	}
}
