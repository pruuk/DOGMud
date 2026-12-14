package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3b-1b Task 10 addendum B (owner 2026-12-14): every wake gets a seated
// mob up, once; asleep on the floor it stays down. These are the hooks
// package's wake paths: damage (cancelDamageConditions) and a sleep that
// runs out (the prune pass).

const wakeSeatedSleepId, wakeSeatedMobId = 9471, 9472

// sleepingMobBesideUser1 puts a mob, asleep in want (Sitting or Prone), in
// test user 1's room, user 1 watching.
func sleepingMobBesideUser1(t *testing.T, want position.State) *mobs.Mob {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		wakeSeatedSleepId: {ConditionId: wakeSeatedSleepId, Name: "Test Sleep", TriggerCount: 1000000,
			Flags: []conditions.Flag{conditions.Sleeping, conditions.CancelOnDamage}},
	}))
	watcher := users.GetByUserId(1)
	require.NotNil(t, watcher)
	room := rooms.LoadRoom(watcher.Character.RoomId)
	require.NotNil(t, room)
	m := &mobs.Mob{InstanceId: wakeSeatedMobId}
	m.Character.Name = "Dozer"
	m.Character.IsMob = true
	m.Character.MobInstanceId = wakeSeatedMobId
	m.Character.RoomId = room.RoomId
	m.Character.Health = 50
	m.Character.Conditions = conditions.New()
	m.Character.Position = position.NewMachine()
	mobs.SetInstanceForTest(wakeSeatedMobId, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(wakeSeatedMobId, nil) })
	room.AddMob(wakeSeatedMobId) // before the seat: arriving stands a sitter (StandForMove)
	t.Cleanup(func() { room.RemoveMob(wakeSeatedMobId) })
	r := state.TransitionReason{Trigger: "test"}
	if want == position.Sitting {
		require.NoError(t, m.Character.Position.TransitionToSitting(r))
	} else {
		require.NoError(t, m.Character.Position.TransitionToProne(position.ProneData{}, r))
	}
	require.True(t, m.Character.Conditions.AddCondition(wakeSeatedSleepId, true), "premise: asleep")
	events.DrainQueuedMessagesForTest(1)
	return m
}

// A lethal hit or tick on a seated sleeper queues its death and wakes it:
// a dying mob is never narrated standing up (review of addendum B).
func TestWakeSeatedMob_ALethalHitPrintsNoStand(t *testing.T) {
	for _, dmg := range []int{50, 60} { // to zero exactly, and past it
		m := sleepingMobBesideUser1(t, position.Sitting)
		m.Character.ApplyHarm(characters.PoolHealth, dmg, state.ActorRef{})
		require.True(t, m.Character.DeathQueued, "premise: the hit of %d queued the death", dmg)
		cancelDamageConditions(&m.Character)
		PruneConditions(events.NewTurn{TurnNumber: 1})
		told := strings.Join(drainPlain(1), "\n")
		require.NotContains(t, told, "stands up", "damage %d: a dying mob does not stand", dmg)
		require.False(t, m.Character.IsStanding(), "damage %d: still seated", dmg)
	}
}

func TestWakeSeatedMob_HooksPaths(t *testing.T) {
	for _, tc := range []struct {
		name string
		wake func(t *testing.T, m *mobs.Mob)
	}{
		{"damage", func(t *testing.T, m *mobs.Mob) { cancelDamageConditions(&m.Character) }},
		{"the sleep runs out", func(t *testing.T, m *mobs.Mob) {
			m.ScheduleId = "wake_seated_test" // the hook would stamp a scheduled mob
			expire(t, m.Character.Conditions.List, wakeSeatedSleepId)
			PruneConditions(events.NewTurn{TurnNumber: 1})
			require.Nil(t, m.Character.GetMiscData("schedule_wake_round"),
				"a sleep that ran out stamps no re-sleep grace")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := sleepingMobBesideUser1(t, position.Sitting)
			tc.wake(t, m)
			PruneConditions(events.NewTurn{TurnNumber: 2}) // a later prune adds no second line
			told := strings.Join(drainPlain(1), "\n")
			require.False(t, m.Character.HasConditionFlag(conditions.Sleeping), "woken")
			require.True(t, m.Character.IsStanding(), "seated, the woken mob gets up: %q", told)
			require.Equal(t, 1, strings.Count(told, "stands up."), "one stand line: %q", told)

			m = sleepingMobBesideUser1(t, position.Prone)
			tc.wake(t, m)
			told = strings.Join(drainPlain(1), "\n")
			require.True(t, m.Character.IsProne(), "on the floor, the woken mob stays down")
			require.NotContains(t, told, "stands up")
		})
	}
}
