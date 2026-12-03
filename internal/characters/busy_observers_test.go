package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
)

func goCrafting(t *testing.T, c *Character) {
	t.Helper()
	if err := c.Activity.Inner().TransitionTo(activity.Crafting, state.TransitionReason{}); err != nil {
		t.Fatalf("transition: %v", err)
	}
}

func TestBusyObservers_NotifyTheUserOnTransition(t *testing.T) {
	var got []int
	old := BusyStateChanged
	BusyStateChanged = func(userId int) { got = append(got, userId) }
	defer func() { BusyStateChanged = old }()

	c := New()
	c.SetUserId(7)
	c.WireBusyObservers()
	goCrafting(t, c)
	if len(got) != 1 || got[0] != 7 {
		t.Fatalf("notified %v, want [7]", got)
	}
}

// Owner ruling 2026-10-20: position is not a menu gate, so a position
// change tells nobody.
func TestBusyObservers_PositionChangeNotifiesNobody(t *testing.T) {
	n := 0
	old := BusyStateChanged
	BusyStateChanged = func(int) { n++ }
	defer func() { BusyStateChanged = old }()

	c := New()
	c.SetUserId(7)
	c.WireBusyObservers()
	if err := c.Position.Inner().TransitionTo(position.Sitting, state.TransitionReason{}); err != nil {
		t.Fatalf("transition: %v", err)
	}
	if n != 0 {
		t.Fatalf("notified %d times, want 0", n)
	}
}

func TestBusyObservers_WireTwiceRegistersOnce(t *testing.T) {
	n := 0
	old := BusyStateChanged
	BusyStateChanged = func(int) { n++ }
	defer func() { BusyStateChanged = old }()

	c := New()
	c.SetUserId(7)
	c.WireBusyObservers()
	c.WireBusyObservers()
	goCrafting(t, c)
	if n != 1 {
		t.Fatalf("notified %d times, want 1", n)
	}
}

func TestBusyObservers_ReplacedMachineIsRewired(t *testing.T) {
	n := 0
	old := BusyStateChanged
	BusyStateChanged = func(int) { n++ }
	defer func() { BusyStateChanged = old }()

	c := New()
	c.SetUserId(7)
	c.WireBusyObservers()
	c.Activity = activity.NewMachine()
	c.WireBusyObservers()
	goCrafting(t, c)
	if n != 1 {
		t.Fatalf("notified %d times, want 1", n)
	}
}

// The production paths never call WireBusyObservers themselves: a loaded
// save and a mob instance both reach it through Validate.
func TestBusyObservers_LoadPathWiresThroughValidate(t *testing.T) {
	for name, build := range map[string]func() *Character{
		"bare struct then Validate": func() *Character {
			c := &Character{}
			c.Validate()
			return c
		},
		"mob instance reset then Validate": func() *Character {
			c := New()
			c.ResetForMobInstance()
			c.Validate()
			return c
		},
	} {
		t.Run(name, func(t *testing.T) {
			n := 0
			old := BusyStateChanged
			BusyStateChanged = func(id int) {
				if id == 7 {
					n++
				}
			}
			defer func() { BusyStateChanged = old }()

			c := build()
			c.SetUserId(7)
			goCrafting(t, c)
			if n != 1 {
				t.Fatalf("notified %d times, want 1", n)
			}
		})
	}
}

// inAndOutOfAFight moves c into a fight and back out, the two CombatPhase
// changes that cross Idle, and returns the CombatStateChanged events queued.
func inAndOutOfAFight(t *testing.T, c *Character) []events.Event {
	t.Helper()
	events.DrainQueuedByTypeForTest(`CombatStateChanged`)
	if err := c.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 9}}, state.TransitionReason{}); err != nil {
		t.Fatalf("transition to Engaging: %v", err)
	}
	if err := c.CombatPhase.Inner().TransitionTo(combatphase.Idle, state.TransitionReason{}); err != nil {
		t.Fatalf("transition to Idle: %v", err)
	}
	return events.DrainQueuedByTypeForTest(`CombatStateChanged`)
}

// Plan 3c (#779): only a player going into or out of a fight queues
// CombatStateChanged. A mob and a companion (a mob a player charmed) both
// have userId 0 and queue nothing; the player case proves the probe can see
// one.
func TestBusyObservers_OnlyAPlayerQueuesCombatStateChanged(t *testing.T) {
	player := New()
	player.SetUserId(7)
	player.WireBusyObservers()
	if got := inAndOutOfAFight(t, player); len(got) != 2 {
		t.Fatalf("premise: a player's fight queued %d CombatStateChanged, want 2", len(got))
	}

	for name, build := range map[string]func() *Character{
		"mob": func() *Character {
			c := New()
			c.ResetForMobInstance()
			c.Validate()
			return c
		},
		"companion": func() *Character {
			c := New()
			c.ResetForMobInstance()
			c.Validate()
			c.Charmed = NewCharm(7, -1, ``)
			return c
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := inAndOutOfAFight(t, build()); len(got) != 0 {
				t.Fatalf("queued %d CombatStateChanged: %v", len(got), got)
			}
		})
	}
}

func TestBusyObservers_MobCharacterIsSilent(t *testing.T) {
	n := 0
	old := BusyStateChanged
	BusyStateChanged = func(int) { n++ }
	defer func() { BusyStateChanged = old }()

	c := New() // userId 0
	c.WireBusyObservers()
	goCrafting(t, c)
	if n != 0 {
		t.Fatalf("mob character notified %d times", n)
	}
}
