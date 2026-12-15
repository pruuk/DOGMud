package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Spec 1.5a: a catch-up record is kept only for a player following a player
// leader, by `follow` or as a party member, who cannot walk when the step
// ends. The engine-level behaviour lives in
// usercommands/follow_engine_test.go; these pin the record rules.
func TestKeepCatchUp_WhoGetsARecord(t *testing.T) {
	_, bob, _, _ := followWalkScene(t, true)
	alice, bobW := Who{UserId: 1}, Who{UserId: 2}
	stepAs := func(leader Who, kind Kind) step {
		return step{round: 1, leader: leader, kind: kind, exit: "north", fromRoom: 1, toRoom: 2}
	}

	// Bobrick cannot walk: a quest-sequence lock holds him.
	bob.SetTempData(`questSequenceLock`, "Hold.")
	for _, kind := range []Kind{KindFollow, KindParty} {
		ResetForTest()
		keepCatchUp(bobW, stepAs(alice, kind))
		require.Contains(t, catchUps, bobW, "kind %v: a held player follower of a player gets a record", kind)
	}

	cases := []struct {
		name string
		w    Who
		s    step
	}{
		{"a mob follower", Who{MobInstanceId: 501}, stepAs(alice, KindFollow)},
		{"a mob leader", bobW, stepAs(Who{MobInstanceId: 501}, KindFollow)},
		{"kind charmed", bobW, stepAs(alice, KindCharmed)},
		{"kind shadow", bobW, stepAs(alice, KindShadow)},
	}
	for _, tc := range cases {
		ResetForTest()
		keepCatchUp(tc.w, tc.s)
		require.Empty(t, catchUps, "%s gets no record (F1b: players only, follow and party)", tc.name)
	}

	// A follower who can walk was refused by the exit: no record, so that
	// refusal prints once.
	bob.SetTempData(`questSequenceLock`, "")
	ResetForTest()
	keepCatchUp(bobW, stepAs(alice, KindFollow))
	require.Empty(t, catchUps, "a follower who can walk gets no record")
}

// Spec 1.2: one pending step per follower. A follower whose step is still
// pending (an exit-message re-run in flight) is not given a catch-up step on
// top of it; the record waits for the pending step to end.
func TestTryCatchUp_WaitsForAPendingStep(t *testing.T) {
	alice, _, square, cave := followWalkScene(t, true)
	aliceW, bobW := Who{UserId: 1}, Who{UserId: 2}
	StartFollowForTest(aliceW, bobW)
	square.RemovePlayer(alice.UserId)
	cave.AddPlayer(alice.UserId)
	alice.Character.RoomId = 2
	s := step{round: 1, leader: aliceW, kind: KindFollow, exit: "north", fromRoom: 1, toRoom: 2}
	catchUps[bobW] = s
	pending[bobW] = s

	tryCatchUp(bobW)
	require.Empty(t, events.DrainQueuedUserInputsForTest(2), "no second step on top of the pending one")
	require.Contains(t, catchUps, bobW, "the record waits")
	require.Contains(t, pending, bobW, "the pending step is untouched")
}

// Spec 1.5a "Dropped": the mover's own record and every record naming the
// mover as leader go; others stay.
func TestDropCatchUps_TheMoverAndTheirFollowers(t *testing.T) {
	t.Cleanup(ResetForTest())
	leader, other := Who{UserId: 1}, Who{UserId: 9}
	catchUps[Who{UserId: 1}] = step{leader: other}
	catchUps[Who{UserId: 2}] = step{leader: leader}
	catchUps[Who{UserId: 3}] = step{leader: leader}
	catchUps[Who{UserId: 4}] = step{leader: other}
	dropCatchUps(leader)
	require.NotContains(t, catchUps, Who{UserId: 1}, "the mover's own record")
	require.NotContains(t, catchUps, Who{UserId: 2}, "a record after the mover")
	require.NotContains(t, catchUps, Who{UserId: 3}, "a record after the mover")
	require.Contains(t, catchUps, Who{UserId: 4}, "a record after someone else stays")
}

// Leaving the game drops the leaver's records, both sides.
func TestListeners_LeavingTheGameDropsCatchUps(t *testing.T) {
	t.Cleanup(ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	RegisterListeners()
	catchUps[Who{UserId: 2}] = step{leader: Who{UserId: 1}}
	catchUps[Who{UserId: 3}] = step{leader: Who{UserId: 4}}
	events.DoListeners(events.PlayerDespawn{UserId: 1})
	require.NotContains(t, catchUps, Who{UserId: 2}, "a record after the leaver")
	catchUps[Who{MobInstanceId: 501}] = step{leader: Who{UserId: 4}}
	events.DoListeners(events.MobDeath{InstanceId: 501})
	require.NotContains(t, catchUps, Who{MobInstanceId: 501}, "a dead mob's own record")
	require.Contains(t, catchUps, Who{UserId: 3}, "an unrelated record stays")
}

func TestResetForTest_EmptiesCatchUps(t *testing.T) {
	catchUps[Who{UserId: 2}] = step{leader: Who{UserId: 1}}
	ResetForTest()
	require.Empty(t, catchUps)
}
