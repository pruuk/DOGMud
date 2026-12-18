package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Spec 1.5a: a catch-up record is kept only for a player following a player
// leader, by `follow`, as a party member or as an unsensed shadower, who
// cannot walk when the step ends (mobs have their own tests below). The
// engine-level behaviour lives in usercommands/follow_engine_test.go and
// follow_shadower_test.go; these pin the record rules.
func TestKeepCatchUp_WhoGetsARecord(t *testing.T) {
	_, bob, _, _ := followWalkScene(t, true)
	alice, bobW := Who{UserId: 1}, Who{UserId: 2}
	stepAs := func(leader Who, kind Kind) step {
		return step{round: 1, leader: leader, kind: kind, exit: "north", fromRoom: 1, toRoom: 2}
	}

	// Bobrick cannot walk: a quest-sequence lock holds him.
	bob.SetTempData(`questSequenceLock`, "Hold.")
	for _, kind := range []Kind{KindFollow, KindParty, KindShadow} {
		ResetForTest()
		keepCatchUp(bobW, stepAs(alice, kind))
		require.Contains(t, catchUps, bobW, "kind %v: a held player follower of a player gets a record (a shadower while unsensed)", kind)
	}

	cases := []struct {
		name string
		w    Who
		s    step
	}{
		{"a mob follower", Who{MobInstanceId: 501}, stepAs(alice, KindFollow)},
		{"a mob leader", bobW, stepAs(Who{MobInstanceId: 501}, KindFollow)},
		{"a player as kind charmed", bobW, stepAs(alice, KindCharmed)},
	}
	for _, tc := range cases {
		ResetForTest()
		keepCatchUp(tc.w, tc.s)
		require.Empty(t, catchUps, "%s gets no record (players by follow and party; charmed mobs; unsensed shadowers)", tc.name)
	}

	// A follower who can walk was refused by the exit: no record, so that
	// refusal prints once.
	bob.SetTempData(`questSequenceLock`, "")
	ResetForTest()
	keepCatchUp(bobW, stepAs(alice, KindFollow))
	require.Empty(t, catchUps, "a follower who can walk gets no record")
}

const helperRootCondId = 9106

// helperScene is followWalkScene with a mob (9790) charmed to Aliceia (user
// 1) in the square, not one of her companions: kind charmed (answer 5). The
// root condition is seeded for the cases that need it.
func helperScene(t *testing.T) (*users.UserRecord, *mobs.Mob, *rooms.Room, *rooms.Room) {
	t.Helper()
	alice, _, square, cave := followWalkScene(t, true)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		helperRootCondId: {ConditionId: helperRootCondId, Name: "Rooted", TriggerCount: 1,
			Flags: []conditions.Flag{conditions.NoMovement}},
	}))
	m := &mobs.Mob{InstanceId: 9790}
	m.Character.Name = "Hired Guard"
	m.Character.RoomId = square.RoomId
	m.Character.Conditions = conditions.New()
	m.Character.StaminaMax.Value = 50
	m.Character.Stamina = 50
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	mobs.SetInstanceForTest(9790, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(9790, nil) })
	square.AddMob(9790)
	events.DrainQueuedInputsForTest(9790)
	k, ok := kindOf(Who{MobInstanceId: 9790}, Who{UserId: 1})
	require.True(t, ok)
	require.Equal(t, KindCharmed, k, "fixture: the helper is kind charmed")
	return alice, m, square, cave
}

// helperEngaged gives the helper a fight on its own CombatPhase machine.
func helperEngaged(t *testing.T, m *mobs.Mob) {
	t.Helper()
	m.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{UserId: 2}}, state.TransitionReason{}))
	require.True(t, m.Character.IsInCombat(), "fixture: the helper is fighting")
}

// Spec 1.5: no route goes on top of a pending step.
func TestRouteToLeader_WaitsForAPendingStep(t *testing.T) {
	_, m, _, _ := helperScene(t)
	w := Who{MobInstanceId: m.InstanceId}
	pending[w] = step{round: 1}
	RouteToLeader(m, 2)
	require.Empty(t, events.DrainQueuedInputsForTest(m.InstanceId), "a step is pending")
	delete(pending, w)
	RouteToLeader(m, 2)
	require.Equal(t, []string{"pathto found 2"}, events.DrainQueuedInputsForTest(m.InstanceId))
}

// Spec 1.5a "Who": a charmed helper of a player leader that cannot walk keeps
// a record (same code as party, answer 5); one that can walk, one behind a
// mob leader and a companion do not.
func TestKeepCatchUp_ACharmedHelper(t *testing.T) {
	helperW, alice := Who{MobInstanceId: 9790}, Who{UserId: 1}
	stepAs := func(leader Who, kind Kind) step {
		return step{round: 1, leader: leader, kind: kind, exit: "north", fromRoom: 1, toRoom: 2}
	}

	_, m, _, _ := helperScene(t)
	keepCatchUp(helperW, stepAs(alice, KindCharmed))
	require.Empty(t, catchUps, "a helper that can walk was refused by the exit: no record")

	require.NoError(t, m.Character.AddCondition(helperRootCondId, false))
	require.True(t, m.Character.HasConditionFlag(conditions.NoMovement), "fixture: the helper is rooted")
	keepCatchUp(helperW, stepAs(alice, KindCharmed))
	require.Contains(t, catchUps, helperW, "a rooted helper of a player gets a record")

	for _, tc := range []struct {
		name string
		s    step
	}{
		{"behind a mob leader", stepAs(Who{MobInstanceId: 501}, KindCharmed)},
		{"as kind companion", stepAs(alice, KindCompanion)},
	} {
		ResetForTest()
		keepCatchUp(helperW, tc.s)
		require.Empty(t, catchUps, "a rooted mob %s gets no record", tc.name)
	}

	ResetForTest()
	m.Character.CancelConditionsWithFlag(conditions.NoMovement)
	helperEngaged(t, m)
	t.Cleanup(func() { m.Character.CombatPhase = nil })
	keepCatchUp(helperW, stepAs(alice, KindCharmed))
	require.Contains(t, catchUps, helperW, "a fighting helper cannot walk (the kind's fight rule): a record")
}

// A mob shadower that cannot walk keeps a record until its quarry senses it.
func TestKeepCatchUp_AMobShadowerWhileUnsensed(t *testing.T) {
	mudlog.SetupLogger(nil, "", "", false) // the sense roll's skill award logs
	alice, m, _, _ := helperScene(t)
	t.Cleanup(func() { actions.ForgetSensedShadower(m.InstanceId) })
	require.NoError(t, m.Character.AddCondition(helperRootCondId, false))
	w := Who{MobInstanceId: m.InstanceId}
	s := step{round: 1, leader: Who{UserId: 1}, kind: KindShadow, exit: "north", fromRoom: 1, toRoom: 2}

	keepCatchUp(w, s)
	require.Contains(t, catchUps, w, "unsensed: a record")

	ResetForTest()
	t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
		return contest.Result{Success: true}
	}))
	actions.ShadowSenseRoll(actions.NewMobActor(m), actions.NewUserActor(alice), rooms.LoadRoom(1))
	keepCatchUp(w, s)
	require.Empty(t, catchUps, "sensed: no record")
}

// A held mob shadower goes after its quarry once it can walk, with Followers
// on or off, and the quarry reads nothing. The mob is not charmed, so only its
// shadow can list it.
func TestTryCatchUp_AMobShadower(t *testing.T) {
	const hiddenCondId = 9
	for _, off := range []bool{false, true} {
		alice, m, square, cave := helperScene(t)
		t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
			hiddenCondId: {ConditionId: hiddenCondId, Name: "Hidden", TriggerCount: 1,
				Flags: []conditions.Flag{conditions.Hidden}},
			helperRootCondId: {ConditionId: helperRootCondId, Name: "Rooted", TriggerCount: 1,
				Flags: []conditions.Flag{conditions.NoMovement}},
			actions.ShadowingConditionId: {ConditionId: actions.ShadowingConditionId, Name: "Shadowing",
				TriggerRate: "1 round", RoundInterval: 1, TriggerCount: 25},
		}))
		alice.Character.FollowersOff = off
		w, aliceW := Who{MobInstanceId: m.InstanceId}, Who{UserId: 1}
		m.Character.Charmed = nil
		m.Character.SetMiscData("shadow-target-user", 1)
		require.NoError(t, m.Character.AddCondition(actions.ShadowingConditionId, false))
		require.NoError(t, m.Character.AddCondition(helperRootCondId, false))
		// Hidden by its record, as in the game: without one, ending the root
		// would reveal it.
		m.Character.Awareness = awareness.NewMachine()
		require.NoError(t, m.Character.AddCondition(hiddenCondId, false))
		// Each condition change rebuilds the pools from the test config.
		m.Character.StaminaMax.Value, m.Character.Stamina = 50, 50
		k, ok := kindOf(w, aliceW)
		require.True(t, ok)
		require.Equal(t, KindShadow, k, "fixture: the mob is kind shadow")

		keepCatchUp(w, step{round: 1, leader: aliceW, kind: KindShadow, exit: "north", fromRoom: 1, toRoom: 2})
		require.Contains(t, catchUps, w, "off=%v: a rooted shadower keeps a record", off)
		square.RemovePlayer(1)
		cave.AddPlayer(1)
		alice.Character.RoomId = cave.RoomId
		events.DrainQueuedMessagesForTest(1)

		tryCatchUp(w)
		require.Empty(t, events.DrainQueuedInputsForTest(m.InstanceId), "off=%v: still rooted", off)
		require.Contains(t, catchUps, w, "off=%v: the record waits", off)

		m.Character.CancelConditionsWithFlag(conditions.NoMovement)
		m.Character.StaminaMax.Value, m.Character.Stamina = 50, 50
		tryCatchUp(w)
		require.Equal(t, []string{"go north"}, events.DrainQueuedInputsForTest(m.InstanceId), "off=%v: stepped once", off)
		require.NotContains(t, catchUps, w, "off=%v: the record was used", off)
		tryCatchUp(w)
		require.Empty(t, events.DrainQueuedInputsForTest(m.InstanceId), "off=%v: no second step", off)
		require.Empty(t, events.DrainQueuedMessagesForTest(1), "off=%v: the quarry reads nothing", off)
	}
}

// tryCatchUp for a charmed helper: once it can walk it is stepped through the
// stored exit with no line to anyone (spec 1.5a: a helper walks with a mob's
// leave and arrive lines); while it still fights the record waits; once it
// has left the room the record goes.
func TestTryCatchUp_ACharmedHelper(t *testing.T) {
	helperW, aliceW := Who{MobInstanceId: 9790}, Who{UserId: 1}
	s := step{round: 1, leader: aliceW, kind: KindCharmed, exit: "north", fromRoom: 1, toRoom: 2}
	setup := func() (*mobs.Mob, *rooms.Room) {
		alice, m, square, cave := helperScene(t)
		square.RemovePlayer(1)
		cave.AddPlayer(1)
		alice.Character.RoomId = cave.RoomId
		events.DrainQueuedMessagesForTest(1)
		events.DrainQueuedMessagesForTest(2)
		catchUps[helperW] = s
		return m, cave
	}

	// Free to walk: one step, no line.
	setup()
	tryCatchUp(helperW)
	require.Equal(t, []string{"go north"}, events.DrainQueuedInputsForTest(9790), "the helper is stepped once")
	require.NotContains(t, catchUps, helperW, "the record was used")
	require.Contains(t, pending, helperW, "the step is pending, as any dispatched step")
	require.Empty(t, events.DrainQueuedMessagesForTest(1), "no line to its player")
	require.Empty(t, events.DrainQueuedMessagesForTest(2), "no line to anyone else")

	// Still fighting: the record waits.
	m, _ := setup()
	helperEngaged(t, m)
	tryCatchUp(helperW)
	require.Empty(t, events.DrainQueuedInputsForTest(9790), "a fighting helper is not stepped")
	require.Contains(t, catchUps, helperW, "the record waits for the fight to end")
	m.Character.CombatPhase = nil

	// It left the room some other way: the record goes.
	m, cave := setup()
	rooms.LoadRoom(1).RemoveMob(9790)
	cave.AddMob(9790)
	require.Equal(t, 2, m.Character.RoomId, "fixture: AddMob moved the helper")
	tryCatchUp(helperW)
	require.Empty(t, events.DrainQueuedInputsForTest(9790))
	require.NotContains(t, catchUps, helperW, "a helper that left the room loses the record")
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
