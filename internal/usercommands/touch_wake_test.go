package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// sleepConditionId is the sleep condition the Wake tests seed, as
// sit_test.go's sleeper does.
const sleepConditionId = 15

// seedSleep seeds the sleep condition for the test.
func seedSleep(t *testing.T) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		sleepConditionId: {ConditionId: sleepConditionId, Name: "Sleeping", TriggerCount: 1000000,
			Flags: []conditions.Flag{conditions.Sleeping, conditions.CancelOnAction, conditions.CancelOnDamage}},
	}))
}

// fallAsleep puts user to sleep, and wakes them at cleanup.
func fallAsleep(t *testing.T, user *users.UserRecord) {
	t.Helper()
	require.NoError(t, user.Character.AddCondition(sleepConditionId, false))
	require.True(t, user.Character.HasConditionFlag(conditions.Sleeping), "premise: asleep")
	t.Cleanup(func() { user.Character.RemoveCondition(sleepConditionId) })
}

// Spec 3b 1.2: asleep out of a fight, Wake takes the other-exits cell; its
// tap types wake, which wakes the sleeper.
func TestWake_AsleepWakeTakesTheOtherExitsCell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fallAsleep(t, user)

	require.Equal(t, buttons.StateAsleep, buttons.StateOf(user))
	wake := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Wake", wake.Label)
	require.Equal(t, "Wake up", wake.Aria)
	require.Equal(t, buttons.HomeShortcut, wake.Home)
	require.Equal(t, buttons.ShortcutId(user.UserId, buttons.CellStand, "wake"), wake.Id)
	require.Equal(t, "", wake.Warn, "Wake wears no hazard edge")
	res := buttons.Press(interactCtx(user, room), wake.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "wake", res.Line)

	_, err := TryCommand(res.Line, "", user.UserId, events.CmdSkipScripts)
	require.NoError(t, err)
	require.False(t, user.Character.HasConditionFlag(conditions.Sleeping), "the line wakes the sleeper")
}

// G6: once awake, the old Wake id is stale whatever the cell now shows.
func TestWake_StaleAfterWaking(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fallAsleep(t, user)

	wake := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Wake", wake.Label)
	user.Character.RemoveCondition(sleepConditionId)
	require.False(t, user.Character.HasConditionFlag(conditions.Sleeping), "premise: awake")
	otherExitsPlace(t, interactCtx(user, room))
	require.False(t, buttons.Press(interactCtx(user, room), wake.Id, false).OK, "awake: the old Wake is stale")
}

// Review A-008: seated and asleep the place is Wake, not Stand; woken while
// still seated it is Stand under the stand key, and a late Wake press is
// refused with no line, so it never stands the player.
func TestWake_AsleepAndSeatedShowsWakeNotStand(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	sitDown(t, user)
	fallAsleep(t, user)

	wake := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Wake", wake.Label, "asleep: Wake comes forward, not Stand")
	require.True(t, actions.CastAtRisk(user.Character), "premise: seated puts a cast at risk")
	require.Equal(t, "", wake.Warn, "Wake wears no hazard edge even when Stand would")

	user.Character.RemoveCondition(sleepConditionId)
	require.True(t, user.Character.IsSitting(), "premise: still seated")
	stand := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Stand", stand.Label)
	require.Equal(t, buttons.ShortcutId(user.UserId, buttons.CellStand, "stand"), stand.Id)
	res := buttons.Press(interactCtx(user, room), wake.Id, false)
	require.False(t, res.OK, "the old Wake is stale")
	require.Equal(t, "", res.Line, "a late Wake press types nothing")
}

// One posture rule (spec 3b 1.2): out of a fight, the stand cell's place
// shows the getting-up move for each posture.
func TestWake_TableOfPostures(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })

	r := state.TransitionReason{Trigger: "test"}
	for _, tc := range []struct {
		name, label string
		set         func(t *testing.T)
	}{
		{"standing", "Other exits", func(t *testing.T) { setCombatPositionParallel(c, position.Standing) }},
		{"sitting", "Stand", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSitting(r))
		}},
		{"prone", "Stand", func(t *testing.T) { setCombatPositionParallel(c, position.Prone) }},
		{"supine", "Stand", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSupine(position.SupineData{}, r))
		}},
		{"asleep", "Wake", func(t *testing.T) {
			setCombatPositionParallel(c, position.Standing)
			fallAsleep(t, user)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forgetDeck(t, user)
			tc.set(t)
			require.Equal(t, tc.label, otherExitsPlace(t, interactCtx(user, room)).Label)
		})
	}
}

// G7: asleep in a fight is the combat state, and the stand cell's provider
// offers no face while fighting, so no Wake comes forward there.
func TestWake_AsleepInAFightIsTheCombatState(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	fallAsleep(t, user)

	require.True(t, user.Character.IsInCombat(), "premise: fighting")
	require.Equal(t, buttons.StateCombat, buttons.StateOf(user))
	_, ok := standProvider{}.Face(interactCtx(user, room))
	require.False(t, ok, "fighting: no Wake")
}

// One posture rule (spec 3b section 1.2, P10): postureRow lists the moves
// for each position in Recover's order, and the stand cell's move is its
// getting-up entry. A grapple offers none.
func TestPosture_RowByPosition(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, _ := getTestUserAndRoom(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	r := state.TransitionReason{Trigger: "test"}
	keys := func() []string {
		out := []string{}
		for _, p := range postureRow(c) {
			out = append(out, p.key)
		}
		return out
	}
	for _, tc := range []struct {
		name string
		set  func(t *testing.T)
		row  []string
		up   string // forwardPosture's key, "" for none
	}{
		{"standing", func(t *testing.T) { setCombatPositionParallel(c, position.Standing) }, []string{"rest", "sleep"}, ""},
		{"sitting", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSitting(r))
		}, []string{"sleep", "stand"}, "stand"},
		{"prone", func(t *testing.T) { setCombatPositionParallel(c, position.Prone) }, []string{"stand"}, "stand"},
		{"supine", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSupine(position.SupineData{}, r))
		}, []string{"stand"}, "stand"},
		{"clinch", func(t *testing.T) { setCombatPositionParallel(c, position.Clinch) }, []string{}, ""},
		{"asleep", func(t *testing.T) {
			setCombatPositionParallel(c, position.Standing)
			fallAsleep(t, user)
		}, []string{"wake"}, "wake"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(t)
			require.Equal(t, tc.row, keys())
			p, ok := forwardPosture(c)
			require.Equal(t, tc.up != "", ok)
			require.Equal(t, tc.up, p.key)
		})
	}
}
