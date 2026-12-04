package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
)

// O15 (owner, 2026-12-04): the touch deck's Flee cell shows what unblocks a
// flee. FleePosition is the part of a flee's refusal the body's position
// decides, in the game's order (a grapple first), and FleeGate reads it, so
// the cell and the refusal line cannot drift.

// putInPosition moves c to pos through the position machine, as the game's
// own transitions would. A grapple's partner is a synthetic ref.
func putInPosition(t *testing.T, c *characters.Character, pos position.State) {
	t.Helper()
	if c.Position == nil {
		c.Position = position.NewMachine()
	}
	r := state.TransitionReason{Trigger: "test_setup"}
	c.Position.ForceStanding(r)
	partner := position.GrappleData{Partner: state.ActorRef{UserId: 1}}
	var err error
	switch pos {
	case position.Standing:
	case position.Prone:
		err = c.Position.TransitionToProne(position.ProneData{}, r)
	case position.Supine:
		err = c.Position.TransitionToSupine(position.SupineData{}, r)
	case position.Clinch:
		err = c.Position.TransitionToClinch(partner, state.TransitionReason{Trigger: position.TriggerGrappleEntry})
	case position.Mount:
		if err = c.Position.TransitionToClinch(partner, state.TransitionReason{Trigger: position.TriggerGrappleEntry}); err == nil {
			err = c.Position.TransitionToMount(partner, state.TransitionReason{Trigger: position.TriggerTakedownMount})
		}
	default:
		t.Fatalf("no fixture for position %v", pos)
	}
	if err != nil {
		t.Fatalf("fixture: could not reach position %v: %v", pos, err)
	}
	if c.Position.State() != pos {
		t.Fatalf("fixture: position is %v, want %v", c.Position.State(), pos)
	}
}

func TestFleePosition_GrappleBeforeTheGround(t *testing.T) {
	rows := []struct {
		name string
		pos  position.State
		want FleeRefusal
	}{
		{"standing", position.Standing, FleeOK},
		{"prone", position.Prone, FleeRefuseProne},
		{"supine", position.Supine, FleeRefuseProne},
		{"clinch", position.Clinch, FleeRefuseGrappled},
		{"ground grapple", position.Mount, FleeRefuseGrappled},
	}
	for _, r := range rows {
		c := newFleeParityChar()
		putInPosition(t, c, r.pos)
		if got := FleePosition(c); got != r.want {
			t.Errorf("%s: FleePosition = %v, want %v", r.name, got, r.want)
		}
	}
}

// TestFleeGate_UnchangedByFleePosition pins FleeGate's answers for each
// position, in combat and not yet tried this round, as the gate gave them
// before FleePosition was split out (read from git show HEAD, as literals).
func TestFleeGate_UnchangedByFleePosition(t *testing.T) {
	rows := []struct {
		name string
		pos  position.State
		want FleeRefusal
	}{
		{"standing", position.Standing, FleeOK},
		{"prone", position.Prone, FleeRefuseProne},
		{"supine", position.Supine, FleeRefuseProne},
		{"clinch", position.Clinch, FleeRefuseGrappled},
		{"ground grapple", position.Mount, FleeRefuseGrappled},
	}
	for _, r := range rows {
		c := newFleeParityChar()
		engageForFlee(t, c)
		putInPosition(t, c, r.pos)
		if c.FleeTriedThisRound() {
			t.Fatalf("fixture: %s has already tried to flee this round", r.name)
		}
		if got := FleeGate(c); got != r.want {
			t.Errorf("%s: FleeGate = %v, want %v", r.name, got, r.want)
		}
	}
}
