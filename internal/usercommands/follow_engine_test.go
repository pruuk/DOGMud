package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// followEngineScene: three lit rooms in a line, 1 -north- 2 -north- 3, with
// Aliceia (1, the leader), Bobrick (2) and Cadwyn (3) in room 1, and the
// follow engine's listeners registered exactly as hooks.RegisterListeners
// registers them (follow.RegisterListeners).
func followEngineScene(t *testing.T) (alice, bob, cad *users.UserRecord) {
	t.Helper()
	disbandEngineParties := func() {
		for _, id := range []int{1, 2, 3} {
			if p := parties.Get(id); p != nil {
				p.Disband()
			}
		}
	}
	// A test that builds the scene more than once (one pass per case) must
	// not meet the party its previous pass made.
	disbandEngineParties()
	t.Cleanup(seedAllRegistries())
	t.Cleanup(follow.ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	follow.RegisterListeners()
	r1 := &rooms.Room{RoomId: 1, Zone: "TestZone", Title: "Square", Biome: "city", Lamp: rooms.LampPtr(60),
		Exits: map[string]exit.RoomExit{"north": {RoomId: 2}}}
	r2 := &rooms.Room{RoomId: 2, Zone: "TestZone", Title: "Lane", Biome: "city", Lamp: rooms.LampPtr(60),
		Exits: map[string]exit.RoomExit{"south": {RoomId: 1}, "north": {RoomId: 3}}}
	r3 := &rooms.Room{RoomId: 3, Zone: "TestZone", Title: "Gate", Biome: "city", Lamp: rooms.LampPtr(60),
		Exits: map[string]exit.RoomExit{"south": {RoomId: 2}}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: r1, 2: r2, 3: r3}, map[string]*rooms.ZoneConfig{
		"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}, 2: {}, 3: {}}},
	}))
	alice, bob = users.GetByUserId(1), users.GetByUserId(2)
	cad = users.NewTestUser(3, "cad", "Cadwyn", 1003)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: alice, 2: bob, 3: cad}))
	for _, u := range []*users.UserRecord{alice, bob, cad} {
		u.Character.RoomId = 1
		r1.AddPlayer(u.UserId)
		// NewTestUser builds no Validate, so the busy observer that queues
		// CombatStateChanged (characters/busy_observers.go) is wired here, as
		// a loaded character's is.
		u.Character.WireBusyObservers()
	}
	t.Cleanup(func() {
		disbandEngineParties()
		events.DrainAllQueuedEventsForTest()
	})
	events.DrainAllQueuedEventsForTest()
	return alice, bob, cad
}

// pump runs the world as its loops would: RoomChange, CombatStateChanged and
// ConditionsTriggered through the registered listeners, then every queued
// command (player and mob), until nothing is left. It returns what each
// player was told.
func pump(t *testing.T) map[int]string {
	t.Helper()
	told := map[int]string{}
	for range 20 {
		ran := false
		for _, typ := range []string{events.RoomChange{}.Type(), events.CombatStateChanged{}.Type(), events.ConditionsTriggered{}.Type()} {
			for _, e := range events.DrainQueuedByTypeForTest(typ) {
				events.DoListeners(e)
				ran = true
			}
		}
		for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
			runInput(t, e.(events.Input))
			ran = true
		}
		if !ran {
			for _, id := range []int{1, 2, 3} {
				told[id] += strings.Join(events.DrainQueuedMessagesForTest(id), "")
			}
			return told
		}
	}
	t.Fatal("the queues never drained: a step loops")
	return nil
}

// runInput runs one queued command as World.processInput would. A command
// queued with CmdUnBlockInput (Go's exit-message re-run) unblocks the
// player's input first, as world.go does before it runs one; without that
// the blocked re-run is dropped by TryCommand's InputBlocked check.
func runInput(t *testing.T, in events.Input) {
	t.Helper()
	cmd, rest, _ := strings.Cut(in.InputText, " ")
	if in.MobInstanceId > 0 {
		_, err := mobcommands.TryCommand(cmd, rest, in.MobInstanceId)
		require.NoError(t, err)
		return
	}
	if in.Flags.Has(events.CmdUnBlockInput) {
		if u := users.GetByUserId(in.UserId); u != nil {
			u.UnblockInput()
		}
	}
	_, err := TryCommand(cmd, rest, in.UserId, in.Flags)
	require.NoError(t, err)
}

// walk has u type dir and runs the world until it settles.
func walk(t *testing.T, u *users.UserRecord, dir string) map[int]string {
	t.Helper()
	_, err := TryCommand(dir, "", u.UserId, events.CmdTyped)
	require.NoError(t, err)
	return pump(t)
}

func joinParty(t *testing.T, leader int, members ...int) {
	t.Helper()
	p := parties.New(leader)
	require.NotNil(t, p)
	for _, m := range members {
		require.True(t, p.InvitePlayer(m))
		require.True(t, p.AcceptInvite(m))
	}
	events.DrainAllQueuedEventsForTest()
}

func startFollowing(t *testing.T, follower *users.UserRecord, name string) {
	t.Helper()
	_, err := TryCommand("follow", name, follower.UserId, events.CmdTyped)
	require.NoError(t, err)
	events.DrainAllQueuedEventsForTest()
}

const lockMsg = "The ceremony holds you here."

func TestFollowEngine_FollowWalksWithTheLeader(t *testing.T) {
	alice, bob, _ := followEngineScene(t)
	startFollowing(t, bob, "aliceia")
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId)
	require.False(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "the arrival cleared the step")
}

// Owner 2026-12-15: being left behind never ends a follow. On master the
// module ended it the next time the leader moved from another room.
func TestFollowEngine_FollowSurvivesBeingLeftBehind(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		if viaParty {
			joinParty(t, 1, 2)
		} else {
			startFollowing(t, bob, "aliceia")
		}
		bob.SetTempData(`questSequenceLock`, lockMsg)
		told := walk(t, alice, "north")
		require.Equal(t, 1, bob.Character.RoomId, "a refused step leaves Bobrick behind")
		require.Contains(t, told[2], lockMsg)
		require.False(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "a refused step clears at once")
		walk(t, alice, "north")
		walk(t, alice, "south")
		walk(t, alice, "south")
		require.Equal(t, 1, alice.Character.RoomId)
		bob.SetTempData(`questSequenceLock`, "")
		walk(t, alice, "north")
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: the follow survived the leader's walks away and back", viaParty)
		leader, _, ok := follow.LeaderOf(follow.Who{UserId: 2})
		require.True(t, ok)
		require.Equal(t, follow.Who{UserId: 1}, leader)
	}
}

func TestFollowEngine_AFleeOrTeleportStepsNoOneAndKeepsTheLink(t *testing.T) {
	for _, cause := range []events.MoveCause{events.CauseFlee, events.CauseOther} {
		alice, bob, cad := followEngineScene(t)
		joinParty(t, 1, 2)
		startFollowing(t, cad, "aliceia")
		require.NoError(t, rooms.MoveToRoomBy(1, 2, cause)) // into the room next door
		pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "cause %v moves no party member", cause)
		require.Equal(t, 1, cad.Character.RoomId, "cause %v moves no follow follower", cause)
		walk(t, alice, "south")
		walk(t, alice, "north")
		require.Equal(t, 2, bob.Character.RoomId)
		require.Equal(t, 2, cad.Character.RoomId, "cause %v: the follow was kept", cause)
	}
}

func TestFollowEngine_LostSightKeepsTheLink(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	for _, id := range []int{1, 2} {
		r := rooms.LoadRoom(id)
		r.Lamp, r.SkyLight = rooms.LampPtr(0), rooms.SkyLightPtr(0)
	}
	require.Equal(t, 0, rooms.LoadRoom(1).LightLevel(), "fixture premise: pitch dark")
	told := walk(t, alice, "north")
	require.Equal(t, 1, bob.Character.RoomId)
	require.Equal(t, 1, cad.Character.RoomId)
	require.Contains(t, told[2], follow.PartyLostLine)
	require.Contains(t, told[3], "so you stay here.")
	require.NotContains(t, told[3], "no longer following")
	for _, id := range []int{1, 2} {
		rooms.LoadRoom(id).Lamp = rooms.LampPtr(60)
	}
	walk(t, alice, "south")
	walk(t, alice, "north")
	require.Equal(t, 2, cad.Character.RoomId, "the follow survived losing sight")
}

// Bug 1 (V7): a party event no longer ends a follow. On master onPartyChange
// ended it.
func TestFollowEngine_APartyEventEndsNoFollow(t *testing.T) {
	alice, _, cad := followEngineScene(t)
	startFollowing(t, cad, "aliceia")
	events.DoListeners(events.PartyUpdated{Action: "membership", UserIds: []int{1, 3}})
	walk(t, alice, "north")
	require.Equal(t, 2, cad.Character.RoomId)
}

// Owner 2026-12-15: a player's death ends nothing.
func TestFollowEngine_ALeadersDeathEndsNoFollow(t *testing.T) {
	alice, _, cad := followEngineScene(t)
	startFollowing(t, cad, "aliceia")
	events.DoListeners(events.PlayerDeath{UserId: 1, RoomId: 1})
	walk(t, alice, "north")
	require.Equal(t, 2, cad.Character.RoomId)
}

func TestFollowEngine_ThePartyLineGoesToMembersWhoMove(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	told := walk(t, alice, "north")
	require.Contains(t, told[2], "You follow the party leader.")
	require.NotContains(t, told[3], "You follow the party leader.", "a follow follower never reads the party line")
	require.Equal(t, 2, bob.Character.RoomId)

	walk(t, alice, "south")
	bob.SetTempData(`questSequenceLock`, lockMsg)
	told = walk(t, alice, "north")
	require.Contains(t, told[2], lockMsg)
	require.NotContains(t, told[2], "You follow the party leader.", "a member who cannot move reads only the refusal")
}

func TestFollowEngine_AMemberWhoAlsoFollowsStepsOnce(t *testing.T) {
	alice, bob, _ := followEngineScene(t)
	joinParty(t, 1, 2)
	_, err := TryCommand("follow", "aliceia", 2, events.CmdTyped) // "already following" is fine
	require.NoError(t, err)
	events.DrainAllQueuedEventsForTest()
	follow.StartFollowForTest(follow.Who{UserId: 1}, follow.Who{UserId: 2})
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId, "one room on, not two")
}

// Spec 1.2 cross-mover: Cadwyn is in the party and also follows Bobrick.
// She is stepped once, as a party member, and ends one room on.
func TestFollowEngine_CrossMoverEndsOneRoomOn(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2, 3)
	follow.StartFollowForTest(follow.Who{UserId: 2}, follow.Who{UserId: 3})
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
}

// A plain follower of a party member walks when that member walks with the
// party, as today's module did (decisions table).
func TestFollowEngine_AFollowerOfAMemberWalksBehindThem(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "bobrick")
	walk(t, alice, "north")
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
}

// The square's north exit is taken away in each case, so the only way to
// room 2 is the exit under test and the followers must step through it too.
func TestFollowEngine_NamedTemporaryAndSecretExitsAreWalks(t *testing.T) {
	for _, tc := range []struct{ name, word string }{{"named", "portal"}, {"temporary", "crack"}, {"secret", "hatch"}} {
		alice, bob, cad := followEngineScene(t)
		joinParty(t, 1, 2)
		startFollowing(t, cad, "aliceia")
		r1 := rooms.LoadRoom(1)
		delete(r1.Exits, "north")
		switch tc.name {
		case "named":
			r1.Exits["portal"] = exit.RoomExit{RoomId: 2}
		case "temporary":
			r1.ExitsTemp = map[string]exit.TemporaryRoomExit{"crack": {RoomId: 2, Title: "a narrow crack"}}
		case "secret":
			r1.Exits["hatch"] = exit.RoomExit{RoomId: 2, Secret: true}
			alice.Character.LearnSecretExit(1, "hatch")
		}
		walk(t, alice, tc.word)
		require.Equal(t, 2, alice.Character.RoomId, "%s: premise, the leader walked", tc.name)
		require.Equal(t, 2, bob.Character.RoomId, "%s exit: the party member walked", tc.name)
		require.Equal(t, 2, cad.Character.RoomId, "%s exit: the follow follower walked", tc.name)
	}
}

// runQueuedOnce runs every queued RoomChange through the listeners, then
// every queued input once, and returns the inputs it ran. Unlike pump
// it does not loop, so a command an input re-queues stays queued. Given
// onlyUsers, it runs only those players' inputs and leaves the rest queued.
func runQueuedOnce(t *testing.T, onlyUsers ...int) []events.Input {
	t.Helper()
	for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
		events.DoListeners(e)
	}
	var ran, kept []events.Input
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		in := e.(events.Input)
		if len(onlyUsers) > 0 && !slices.Contains(onlyUsers, in.UserId) {
			kept = append(kept, in)
			continue
		}
		runInput(t, in)
		ran = append(ran, in)
	}
	for _, in := range kept {
		events.AddToQueue(in)
	}
	return ran
}

// Spec 1.2: a step whose command never runs is cleared by the backstop at
// the second NewRound after it was queued.
func TestFollowEngine_TheBackstopClearsAStepThatNeverRan(t *testing.T) {
	alice, _, cad := followEngineScene(t)
	startFollowing(t, cad, "aliceia")
	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
		events.DoListeners(e)
	}
	require.NotEmpty(t, events.DrainQueuedUserInputsForTest(3), "the step was queued, and is now dropped unrun")
	w := follow.Who{UserId: 3}
	require.True(t, follow.HasPendingStepForTest(w))
	round := util.GetRoundCount()
	events.DoListeners(events.NewRound{RoundNumber: round + 1})
	require.True(t, follow.HasPendingStepForTest(w), "one NewRound is not enough: the exit-message re-run waits a second")
	events.DoListeners(events.NewRound{RoundNumber: round + 2})
	require.False(t, follow.HasPendingStepForTest(w))
}

// Spec 1.2: across an exit with an exit message the follower's Go re-runs
// itself a second later, and the step stays pending meanwhile. A leader who
// walks on in that second leaves the follower one room behind, still
// following.
func TestFollowEngine_ALeaderWhoWalksOnDuringAnExitMessageLeavesTheFollowerOneRoomBehind(t *testing.T) {
	alice, _, cad := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	r1.Exits["north"] = exit.RoomExit{RoomId: 2, ExitMessage: "You squeeze through the gap."}
	startFollowing(t, cad, "aliceia")
	w := follow.Who{UserId: 3}

	// Alice's own Go prints the message and re-queues itself; her re-run
	// moves her.
	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	ran := runQueuedOnce(t)
	require.Len(t, ran, 1)
	require.Equal(t, alice.UserId, ran[0].UserId)
	require.True(t, ran[0].Flags.Has(events.CmdIsRequeue), "premise: Alice's exit-message re-run")
	require.Equal(t, 2, alice.Character.RoomId)

	// Her RoomChange queues Cadwyn's step; its first pass prints the message
	// and re-queues itself, which stays queued.
	ran = runQueuedOnce(t)
	require.Len(t, ran, 1)
	require.Equal(t, 3, ran[0].UserId)
	require.True(t, ran[0].Flags.Has(events.CmdFollowStep), "premise: Cadwyn's follow step")
	require.False(t, ran[0].Flags.Has(events.CmdIsRequeue), "premise: the first pass")
	require.Equal(t, 1, cad.Character.RoomId)
	require.True(t, follow.HasPendingStepForTest(w), "the exit-message pass is not an outcome")
	events.DoListeners(events.NewRound{RoundNumber: util.GetRoundCount() + 1})

	// Alice walks on before Cadwyn's re-run.
	_, err = TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	require.Equal(t, 3, alice.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId, "one room behind, not two steps")
	leader, _, ok := follow.LeaderOf(w)
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader, "the follow was not ended")
}

// Spec 1.2 cross-mover across an exit message: Bobrick and Cadwyn are both
// party members, and Cadwyn also follows Bobrick. Bobrick's re-run lands
// while Cadwyn's is still waiting in the old room; his RoomChange must not
// queue her a second step, or she walks on a room past the party.
func TestFollowEngine_ACrossMoverAcrossAnExitMessageStepsOnce(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	r1.Exits["north"] = exit.RoomExit{RoomId: 2, ExitMessage: "You squeeze through the gap."}
	joinParty(t, 1, 2, 3)
	follow.StartFollowForTest(follow.Who{UserId: 2}, follow.Who{UserId: 3})

	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	runQueuedOnce(t) // Alice's re-run moves her
	require.Equal(t, 2, alice.Character.RoomId)
	runQueuedOnce(t) // both members' first passes: message, re-queue
	require.Equal(t, 1, bob.Character.RoomId)
	require.Equal(t, 1, cad.Character.RoomId)
	require.True(t, follow.HasPendingStepForTest(follow.Who{UserId: 3}), "the exit-message pass is not an outcome")

	ran := runQueuedOnce(t, 2) // Bobrick's re-run lands first
	require.Len(t, ran, 1)
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 1, cad.Character.RoomId, "premise: Cadwyn's re-run has not run")
	pump(t) // Bobrick's RoomChange, then Cadwyn's re-run
	require.Equal(t, 2, cad.Character.RoomId, "one step with the party, not a second behind Bobrick")
	leader, kind, ok := follow.LeaderOf(follow.Who{UserId: 3})
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader, "LeaderOf answers the party first")
	require.Equal(t, follow.KindParty, kind)
}

// Spec 1.2: a mob's step that mob Go refuses (rooted) clears its pending
// record at once and keeps the follow; once free it walks with the leader.
func TestFollowEngine_ARootedMobFollowerStaysAndKeepsTheLink(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	const rootCondId = 9105
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		rootCondId: {ConditionId: rootCondId, Name: "Rooted", TriggerCount: 1,
			Flags: []conditions.Flag{conditions.NoMovement}},
	}))
	mob := mobs.GetInstance(100)
	require.NotNil(t, mob)
	mob.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	mw := follow.Who{MobInstanceId: 100}
	follow.StartFollowForTest(follow.Who{UserId: 1}, mw)
	require.NoError(t, mob.Character.AddCondition(rootCondId, false))
	require.True(t, mob.Character.HasConditionFlag(conditions.NoMovement), "fixture: the mob is rooted")

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, mob.Character.RoomId, "a rooted mob stays")
	require.False(t, follow.HasPendingStepForTest(mw), "a refused mob step clears at once")
	leader, _, ok := follow.LeaderOf(mw)
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader, "the follow was kept")

	mob.Character.CancelConditionsWithFlag(conditions.NoMovement)
	require.False(t, mob.Character.HasConditionFlag(conditions.NoMovement), "fixture: the root is gone")
	walk(t, alice, "south")
	walk(t, alice, "north")
	require.Equal(t, 2, mob.Character.RoomId, "the freed mob walks with its leader")
}

// queuedInputsFor is the text of every input queued for mob mobId, read
// without consuming any: every queued input goes back in its order.
func queuedInputsFor(mobId int) []string {
	var out []string
	all := events.DrainQueuedByTypeForTest(events.Input{}.Type())
	for _, e := range all {
		if in := e.(events.Input); in.MobInstanceId == mobId {
			out = append(out, in.InputText)
		}
	}
	for _, e := range all {
		events.AddToQueue(e)
	}
	return out
}

// Handoff F2a and F2b: follow, party, charmed and companion each end exactly
// one room on after one leader walk. Go's charmed loop (F2a) and the
// companion transport (F2b) are gone, so each mob's one step is the
// engine's. The companion (mob 101, a summoned Wolf: in Aliceia's Companions
// and charmed to her) reads as any walker: one leave line to a watcher left
// behind, one arrive line to Aliceia, and every queue drains.
func TestFollowEngine_HandoffEachKindEndsOneRoomOn(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	m := mobs.GetInstance(100)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	wolf := &mobs.Mob{MobId: 1, InstanceId: 101, HomeRoomId: 1, Character: characters.Character{
		Name: "Wolf", RoomId: 1, Health: 50, Conditions: conditions.New(), Cooldowns: map[string]int{},
	}}
	wolf.Character.HealthMax.Value = 50
	wolf.Character.StaminaMax.Value = 50
	wolf.Character.Stamina = 50
	wolf.Character.Charmed = characters.NewCharm(1, -1, "")
	mobs.SetInstanceForTest(101, wolf)
	t.Cleanup(func() { mobs.SetInstanceForTest(101, nil) })
	rooms.LoadRoom(1).AddMob(101)
	prev := alice.Character.Companions
	alice.Character.Companions = []characters.CompanionInfo{{InstanceId: 101, Name: "Wolf", MobId: 1}}
	t.Cleanup(func() { alice.Character.Companions = prev })
	_, kind, ok := follow.LeaderOf(follow.Who{MobInstanceId: 101})
	require.True(t, ok)
	require.Equal(t, follow.KindCompanion, kind, "fixture: the Wolf is Aliceia's companion")
	watcher := users.NewTestUser(4, "dee", "Deorwyn", 1004)
	watcher.Character.RoomId = 1
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: alice, 2: bob, 3: cad, 4: watcher}))
	rooms.LoadRoom(1).AddPlayer(4)
	events.DrainAllQueuedEventsForTest()

	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.Empty(t, queuedInputsFor(100), "Go queues the charmed mob no step of its own")
	require.Empty(t, queuedInputsFor(101), "nothing moved the companion inside the leader's move")
	require.Equal(t, 1, wolf.Character.RoomId, "the transport is gone: no carry on a walk")
	// Run the engine's listener on the leader's RoomChange before any input
	// runs, so the step the engine queued for the mob is still in the queue.
	runRoomChanges()
	require.Equal(t, []string{"go north"}, queuedInputsFor(100), "the charmed mob: one step, from the engine")
	require.True(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 100}), "the engine holds the charmed mob's pending step")
	require.Equal(t, []string{"go north"}, queuedInputsFor(101), "the companion: one step, from the engine")
	told := pump(t)
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
	require.Equal(t, 2, m.Character.RoomId, "the charmed mob ends one room on")
	require.Equal(t, 2, wolf.Character.RoomId, "the companion ends one room on")
	require.Empty(t, events.DrainQueuedByTypeForTest(events.Input{}.Type()), "every queue drained")
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 101}))
	left := strings.Join(events.DrainQueuedMessagesForTest(4), "")
	require.Equal(t, 1, strings.Count(left, `Wolf</ansi> leaves`), "one leave line for the companion: %q", left)
	require.Equal(t, 1, strings.Count(told[1], `Wolf</ansi> enters`), "one arrive line for the companion: %q", told[1])
	require.NotContains(t, told[1], "rejoins you", "a walk is not a carry")
}

// Spec 1.3 step 2: mob go <roomId> to a room no exit reaches is a
// relocation, cause other, so it steps nobody. A player following the mob
// stays where it was, its step never queued.
func TestFollowEngine_AMobsGoToARoomNoExitReachesStepsNobody(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	m := mobs.GetInstance(100)
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	follow.StartFollowForTest(follow.Who{MobInstanceId: 100}, follow.Who{UserId: 2})
	require.Empty(t, rooms.LoadRoom(1).FindExitTo(3), "fixture: no exit from room 1 reaches room 3")
	events.DrainAllQueuedEventsForTest()

	_, err := mobcommands.TryCommand("go", "3", 100)
	require.NoError(t, err)
	pump(t)
	require.Equal(t, 3, m.Character.RoomId, "the mob ran off to room 3")
	require.Equal(t, 1, bob.Character.RoomId, "its follower stays")
	require.False(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "no step was queued")
	leader, _, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok, "the follow is kept")
	require.Equal(t, follow.Who{MobInstanceId: 100}, leader)
}

// followSays runs `follow <rest>` for u and returns what u was told.
func followSays(t *testing.T, u *users.UserRecord, rest string) string {
	t.Helper()
	events.DrainQueuedMessagesForTest(u.UserId)
	_, err := TryCommand("follow", rest, u.UserId, events.CmdTyped)
	require.NoError(t, err)
	return strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "")
}

// Owner 2026-12-15: follow stop and follow lose tell party members and the
// party leader that the party still follows, instead of "You aren't
// following anyone." and "Nobody is following you."
func TestFollowEngine_StopAndLoseNameThePartyThatStillFollows(t *testing.T) {
	_, bob, cad := followEngineScene(t)
	alice := users.GetByUserId(1)

	told := followSays(t, alice, "lose")
	require.Contains(t, told, "Nobody is following you.", "no party: the old line")

	joinParty(t, 1, 2)
	told = followSays(t, bob, "stop")
	require.Contains(t, told, "party, so you still follow them.")
	require.Contains(t, told, "party leave")
	require.NotContains(t, told, "You aren't following anyone.")

	startFollowing(t, bob, "cadwyn")
	told = followSays(t, bob, "stop")
	require.Contains(t, told, "You are no longer following")
	require.Contains(t, told, "party, so you still follow them.", "the party line follows the stop line")

	told = followSays(t, cad, "stop")
	require.Contains(t, told, "You aren't following anyone.", "not in a party: the old line")
	require.True(t, parties.Get(1).InvitePlayer(cad.UserId))
	told = followSays(t, cad, "stop")
	require.Contains(t, told, "You aren't following anyone.", "only invited: not in the party")
	require.NotContains(t, told, "so you still follow them")

	told = followSays(t, alice, "lose")
	require.Contains(t, told, "Your party still follows you.")
	require.NotContains(t, told, "Nobody is following you.")
}

// fightOver ends u's fight (begun with touch_interact_test.go's fight) by
// a transition to idle, so the busy observer the scene wires queues
// CombatStateChanged (Q5). touch_combat_test.go's endFight swaps in a new
// machine instead, which raises nothing.
func fightOver(t *testing.T, u *users.UserRecord) {
	t.Helper()
	u.Character.CombatPhase.ForceIdle(state.TransitionReason{})
	require.False(t, u.Character.IsInCombat(), "fixture: %s's fight is over", u.Character.Name)
}

// newRound runs one NewRound through the listeners.
func newRound(t *testing.T) {
	t.Helper()
	events.DoListeners(events.NewRound{RoundNumber: util.GetRoundCount() + 1})
}

// linkBob makes Bobrick follow Aliceia, as a party member or by `follow`.
func linkBob(t *testing.T, bob *users.UserRecord, viaParty bool) {
	t.Helper()
	if viaParty {
		joinParty(t, 1, 2)
	} else {
		startFollowing(t, bob, "aliceia")
	}
}

// requireBobStillFollows: no catch-up record, kept or dropped, ever ends the
// link (owner 2026-12-15).
func requireBobStillFollows(t *testing.T, viaParty bool) {
	t.Helper()
	leader, _, ok := follow.LeaderOf(follow.Who{UserId: 2})
	require.True(t, ok, "party=%v: the link is kept", viaParty)
	require.Equal(t, follow.Who{UserId: 1}, leader)
}

const goAfterLine = "You go after"

// Spec 1.5a: Bobrick is fighting when Aliceia walks north and stops. When the
// fight ends he goes after her at once, reading "You go after Aliceia.".
func TestFollowEngine_CatchUpWhenTheFightEnds(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob)
		told := walk(t, alice, "north")
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: a fighter stays", viaParty)
		require.Contains(t, told[2], "You can't move while fighting.")
		require.NotContains(t, told[2], goAfterLine)

		fightOver(t, bob)
		told = pump(t)
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: he goes after her when the fight ends", viaParty)
		require.Contains(t, told[2], "You go after <ansi fg=\"username\">Aliceia</ansi>.")
		require.Equal(t, 1, strings.Count(told[2], goAfterLine), "one line per step")
		require.NotContains(t, told[2], "You follow the party leader.", "a catch-up step carries no party line")
		require.False(t, follow.HasPendingStepForTest(follow.Who{UserId: 2}), "the catch-up step landed")
		requireBobStillFollows(t, viaParty)

		// The link walks on as ever: one more walk, one more step.
		walk(t, alice, "north")
		require.Equal(t, 3, bob.Character.RoomId, "party=%v: the next walk steps him as usual", viaParty)
	}
}

// An exhausted follower steps on the first sweep after they can walk, and
// reads no refusal while waiting.
func TestFollowEngine_CatchUpOnTheSweepAfterRest(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		// A steep lane, so one step costs whole stamina points: a city step
		// costs a fraction the carry banks, which a player at 0 can still take
		// (actions/move_block_test.go's cliff, for the same reason).
		const steep = "followtestscree"
		biomes := map[string]*rooms.BiomeInfo{steep: {BiomeId: steep, MovementCost: 2.5}}
		if city, ok := rooms.GetBiome("city"); ok {
			biomes["city"] = city
		}
		t.Cleanup(rooms.SeedBiomesForTest(biomes))
		rooms.LoadRoom(2).Biome = steep
		bob.Character.Stamina = 0
		told := walk(t, alice, "north")
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: too tired to step", viaParty)
		require.Equal(t, 1, strings.Count(told[2], "You're too exhausted to move!"), "the exhausted line, once")

		newRound(t)
		told = pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: still too tired", viaParty)
		require.Empty(t, told[2], "party=%v: the sweep is silent while he cannot walk", viaParty)

		bob.Character.Stamina = bob.Character.EffectivePoolMax(characters.PoolStamina)
		told = pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "rest raises no event: the sweep is what tries")
		require.Empty(t, told[2], "nothing tried yet, nothing said")
		newRound(t)
		told = pump(t)
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: rested, he goes after her on the sweep", viaParty)
		require.Contains(t, told[2], goAfterLine)
		require.NotContains(t, told[2], "too exhausted")
		requireBobStillFollows(t, viaParty)
	}
}

// A leader who moves on drops the record and keeps the link. Aliceia walks
// on and comes back to the room next door before Bobrick's fight ends: the
// record was dropped when she left (spec 1.5a "Dropped"), so he stays.
func TestFollowEngine_ALeaderWhoMovesOnDropsTheCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob)
		walk(t, alice, "north")
		require.Equal(t, 1, bob.Character.RoomId)
		walk(t, alice, "north")
		require.Equal(t, 3, alice.Character.RoomId)
		walk(t, alice, "south")
		require.Equal(t, 2, alice.Character.RoomId, "premise: she is next door again")

		fightOver(t, bob)
		told := pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: the record went when she left", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine)
		requireBobStillFollows(t, viaParty)

		walk(t, alice, "south")
		require.Equal(t, 1, alice.Character.RoomId)
		walk(t, alice, "north")
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: the link was kept", viaParty)
	}
}

// A follower who could not see the leader go gets no record.
func TestFollowEngine_NoCatchUpWithoutSight(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		for _, id := range []int{1, 2} {
			r := rooms.LoadRoom(id)
			r.Lamp, r.SkyLight = rooms.LampPtr(0), rooms.SkyLightPtr(0)
		}
		require.Equal(t, 0, rooms.LoadRoom(1).LightLevel(), "fixture premise: pitch dark")
		fight(t, bob)
		told := walk(t, alice, "north")
		require.Equal(t, 1, bob.Character.RoomId)
		require.Contains(t, told[2], "so you stay here.", "premise: he lost sight of her")

		fightOver(t, bob)
		for _, id := range []int{1, 2} {
			rooms.LoadRoom(id).Lamp = rooms.LampPtr(60)
		}
		told = pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: unseen, no catch-up", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine)
		requireBobStillFollows(t, viaParty)
	}
}

// A follow stop or party leave while waiting drops the record. Bobrick waits
// under a quest-sequence lock, not a fight: `follow` is not allowed in combat
// (usercommands.go's command table), so a fighter could not type the choice.
func TestFollowEngine_EndingTheLinkDropsTheCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		bob.SetTempData(`questSequenceLock`, lockMsg)
		told := walk(t, alice, "north")
		require.Equal(t, 1, bob.Character.RoomId)
		require.Contains(t, told[2], lockMsg, "premise: the lock refused his step")

		if viaParty {
			_, err := TryCommand("party", "leave", bob.UserId, events.CmdTyped)
			require.NoError(t, err)
		} else {
			_, err := TryCommand("follow", "stop", bob.UserId, events.CmdTyped)
			require.NoError(t, err)
		}
		_, _, linked := follow.LeaderOf(follow.Who{UserId: 2})
		require.False(t, linked, "party=%v: premise, the choice ended the link", viaParty)

		bob.SetTempData(`questSequenceLock`, "")
		told = pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: no catch-up after the link ended", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine)
	}
}

// A flee never starts a catch-up (owner 2026-12-15).
func TestFollowEngine_AFleeStartsNoCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob)
		require.NoError(t, rooms.MoveToRoomBy(1, 2, events.CauseFlee))
		pump(t)
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId)

		fightOver(t, bob)
		told := pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: a flee drags nobody, now or later", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine)
		requireBobStillFollows(t, viaParty)
	}
}

// The follower moving any other way drops the record.
func TestFollowEngine_AFollowerWhoMovesDropsTheCatchUp(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob)
		walk(t, alice, "north")
		require.Equal(t, 1, bob.Character.RoomId)

		require.NoError(t, rooms.MoveToRoom(2, 3)) // a teleport, still fighting
		require.Equal(t, 3, bob.Character.RoomId)
		fightOver(t, bob)
		told := pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 3, bob.Character.RoomId, "party=%v: the record went when he moved", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine)
		requireBobStillFollows(t, viaParty)
	}
}

// An exit-side refusal on the catch-up step prints once and drops the record.
func TestFollowEngine_AnExitRefusalOnCatchUpPrintsOnce(t *testing.T) {
	const lockedLine = "That way is locked."
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		fight(t, bob)
		walk(t, alice, "north")
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId)

		r1 := rooms.LoadRoom(1)
		locked := r1.Exits["north"]
		locked.Lock = gamelock.Lock{Difficulty: 10}
		r1.Exits["north"] = locked
		require.True(t, r1.Exits["north"].Lock.IsLocked(), "fixture premise: the north exit is locked")

		fightOver(t, bob)
		told := pump(t)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: the door holds him", viaParty)
		require.Equal(t, 1, strings.Count(told[2], goAfterLine), "the catch-up was tried once")
		require.Equal(t, 1, strings.Count(told[2], lockedLine), "one locked-door line")

		newRound(t)
		told = pump(t)
		newRound(t)
		told2 := pump(t)
		require.Equal(t, 1, bob.Character.RoomId)
		require.NotContains(t, told[2]+told2[2], lockedLine, "party=%v: no second locked-door line", viaParty)
		require.NotContains(t, told[2]+told2[2], goAfterLine, "the record was dropped")
		requireBobStillFollows(t, viaParty)
	}
}

// A mob `follow` follower gets no catch-up (spec 1.5a "Who": among mobs only
// a charmed helper does): a rooted mob follower's step is dispatched, mob Go
// refuses it, and it keeps no record. The record is read directly, since a
// mob that never catches up and one whose record has not fired yet both
// stand in room 1.
func TestFollowEngine_AMobFollowerGetsNoCatchUp(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	const rootCondId = 9105
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		rootCondId: {ConditionId: rootCondId, Name: "Rooted", TriggerCount: 1,
			Flags: []conditions.Flag{conditions.NoMovement}},
	}))
	mob := mobs.GetInstance(100)
	require.NotNil(t, mob)
	mob.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	mw := follow.Who{MobInstanceId: 100}
	follow.StartFollowForTest(follow.Who{UserId: 1}, mw)
	require.NoError(t, mob.Character.AddCondition(rootCondId, false))
	require.True(t, mob.Character.HasConditionFlag(conditions.NoMovement), "fixture: the mob is rooted")

	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
		events.DoListeners(e) // Alice's RoomChange dispatches the mob's step
	}
	require.True(t, follow.HasPendingStepForTest(mw), "premise: the mob's step was dispatched")
	pump(t) // mob Go refuses it
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, mob.Character.RoomId, "a rooted mob stays")
	require.False(t, follow.HasPendingStepForTest(mw), "premise: mob Go refused the step")
	require.False(t, follow.HasCatchUpForTest(mw), "a mob follower's refused step keeps no record")
	leader, _, ok := follow.LeaderOf(mw)
	require.True(t, ok)
	require.Equal(t, follow.Who{UserId: 1}, leader, "the follow was kept")
}

// A catch-up step across an exit message is pending through its re-run as
// any step is: the backstop counts from the round the catch-up was issued,
// not from the leader's walk it reuses, however long the fight lasted.
func TestFollowEngine_ACatchUpAcrossAnExitMessageOutlastsTheBackstop(t *testing.T) {
	const squeeze = "You squeeze through the gap."
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		walkRound := util.GetRoundCount()
		t.Cleanup(func() { util.SetRoundCountForTest(walkRound) })
		r1 := rooms.LoadRoom(1)
		r1.Exits["north"] = exit.RoomExit{RoomId: 2, ExitMessage: squeeze}
		linkBob(t, bob, viaParty)
		fight(t, bob)
		walk(t, alice, "north")
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId, "premise: a fighter stays")
		bobW := follow.Who{UserId: 2}
		require.True(t, follow.HasCatchUpForTest(bobW), "premise: a record")

		// The fight lasts many rounds.
		util.SetRoundCountForTest(walkRound + 10)
		fightOver(t, bob)
		for _, e := range events.DrainQueuedByTypeForTest(events.CombatStateChanged{}.Type()) {
			events.DoListeners(e)
		}
		ran := runQueuedOnce(t)
		require.Len(t, ran, 1, "party=%v: the catch-up step's first pass", viaParty)
		require.False(t, ran[0].Flags.Has(events.CmdIsRequeue), "premise: the first pass")
		require.Equal(t, 1, bob.Character.RoomId)
		require.Contains(t, strings.Join(events.DrainQueuedMessagesForTest(2), ""), squeeze, "premise: the exit message")
		require.True(t, follow.HasPendingStepForTest(bobW), "premise: the re-run is in flight")

		events.DoListeners(events.NewRound{RoundNumber: util.GetRoundCount() + 1})
		require.True(t, follow.HasPendingStepForTest(bobW), "party=%v: one NewRound does not clear a catch-up issued this round", viaParty)

		pump(t)
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: the re-run lands", viaParty)
		require.False(t, follow.HasPendingStepForTest(bobW))
		requireBobStillFollows(t, viaParty)
		util.SetRoundCountForTest(walkRound)
	}
}

// A root wearing off raises ConditionsTriggered, which tries the catch-up at
// once, with no NewRound.
func TestFollowEngine_CatchUpWhenARootWearsOff(t *testing.T) {
	const rootCondId = 9105
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
			rootCondId: {ConditionId: rootCondId, Name: "Rooted", TriggerCount: 1,
				Flags: []conditions.Flag{conditions.NoMovement}},
		}))
		linkBob(t, bob, viaParty)
		require.NoError(t, bob.Character.AddCondition(rootCondId, false))
		require.True(t, bob.Character.HasConditionFlag(conditions.NoMovement), "fixture: Bobrick is rooted")
		told := walk(t, alice, "north")
		require.Equal(t, 2, alice.Character.RoomId)
		require.Equal(t, 1, bob.Character.RoomId, "party=%v: a rooted follower stays", viaParty)
		require.Contains(t, told[2], "You can't move right now.")
		require.True(t, follow.HasCatchUpForTest(follow.Who{UserId: 2}), "premise: a record")

		bob.Character.CancelConditionsWithFlag(conditions.NoMovement)
		require.False(t, bob.Character.HasConditionFlag(conditions.NoMovement), "fixture: the root is gone")
		events.AddToQueue(events.ConditionsTriggered{UserId: 2})
		told = pump(t) // no NewRound: the event alone tries the catch-up
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: freed, he goes after her at once", viaParty)
		require.Contains(t, told[2], goAfterLine)
		requireBobStillFollows(t, viaParty)
	}
}

// The backstop turns a step that never ran, of a follower who cannot walk by
// then, into a record, which fires once he can.
func TestFollowEngine_TheBackstopKeepsACatchUpForAFollowerWhoCannotWalk(t *testing.T) {
	for _, viaParty := range []bool{false, true} {
		alice, bob, _ := followEngineScene(t)
		linkBob(t, bob, viaParty)
		_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
		require.NoError(t, err)
		for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
			events.DoListeners(e)
		}
		require.Equal(t, 2, alice.Character.RoomId)
		require.NotEmpty(t, events.DrainQueuedUserInputsForTest(2), "the step was queued, and is now dropped unrun")
		bobW := follow.Who{UserId: 2}
		require.True(t, follow.HasPendingStepForTest(bobW))
		events.DrainQueuedMessagesForTest(2) // Aliceia's leaving line

		bob.SetTempData(`questSequenceLock`, lockMsg)
		round := util.GetRoundCount()
		events.DoListeners(events.NewRound{RoundNumber: round + 1})
		events.DoListeners(events.NewRound{RoundNumber: round + 2})
		require.False(t, follow.HasPendingStepForTest(bobW), "the backstop cleared the step")
		require.True(t, follow.HasCatchUpForTest(bobW), "party=%v: held, he gets a record", viaParty)
		told := pump(t)
		require.Equal(t, 1, bob.Character.RoomId)
		require.Empty(t, told[2], "the record waits silently")

		bob.SetTempData(`questSequenceLock`, "")
		newRound(t)
		told = pump(t)
		require.Equal(t, 2, bob.Character.RoomId, "party=%v: freed, he goes after her on the sweep", viaParty)
		require.Contains(t, told[2], goAfterLine)
		requireBobStillFollows(t, viaParty)
	}
}

// hireHelper charms mob 100 to u without making it a companion, as a hired
// alt is (`character` hire, R5), and stands it in u's room.
func hireHelper(t *testing.T, u *users.UserRecord) *mobs.Mob {
	t.Helper()
	m := mobs.GetInstance(100)
	require.NotNil(t, m)
	if r := rooms.LoadRoom(m.Character.RoomId); r != nil && m.Character.RoomId != u.Character.RoomId {
		r.RemoveMob(100)
	}
	m.Character.Charmed = characters.NewCharm(u.UserId, -1, "")
	u.Character.TrackCharmed(100, true)
	rooms.LoadRoom(u.Character.RoomId).AddMob(100)
	return m
}

// requireHelperStillFollows: the helper's link to Aliceia is kept, as kind
// charmed (owner 2026-12-15: only a choice ends a link).
func requireHelperStillFollows(t *testing.T) {
	t.Helper()
	leader, kind, ok := follow.LeaderOf(follow.Who{MobInstanceId: 100})
	require.True(t, ok, "the helper's link is kept")
	require.Equal(t, follow.Who{UserId: 1}, leader)
	require.Equal(t, follow.KindCharmed, kind, "a hired helper is kind charmed, not a companion")
}

// helperFights puts the helper in a fight with Cadwyn: an engagement on the
// mob's own CombatPhase machine, as touch_interact_test.go's fightWith gives
// a player one. The fixture mob has no machine; the cleanup removes it.
func helperFights(t *testing.T, m *mobs.Mob) {
	t.Helper()
	m.Character.CombatPhase = combatphase.NewMachine()
	t.Cleanup(func() { m.Character.CombatPhase = nil })
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{UserId: 3}}, state.TransitionReason{}))
	require.True(t, m.Character.IsInCombat(), "premise: the helper is fighting")
}

// Answer 5: a charmed helper that is not a companion walks with its player
// by the party step. The engine steps it alone (Go's charmed loop is gone,
// F2a): one queued step, one arrive line to a watcher next door.
func TestFollowEngine_AHiredHelperWalksOneRoomOn(t *testing.T) {
	alice, bob, _ := followEngineScene(t)
	m := hireHelper(t, alice)
	r1, r2 := rooms.LoadRoom(1), rooms.LoadRoom(2)
	r1.RemovePlayer(2)
	bob.Character.RoomId = 2
	r2.AddPlayer(2)
	events.DrainAllQueuedEventsForTest()
	mw := follow.Who{MobInstanceId: 100}

	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.Empty(t, queuedInputsFor(100), "Go queues the helper no step of its own")
	runRoomChanges()
	require.Equal(t, []string{"go north"}, queuedInputsFor(100), "exactly one step, from the engine")
	require.True(t, follow.HasPendingStepForTest(mw), "premise: the engine's step is pending")

	told := pump(t)
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 2, m.Character.RoomId, "the helper ends one room on")
	require.False(t, follow.HasPendingStepForTest(mw), "the arrival cleared the step")
	require.Equal(t, 1, strings.Count(told[2], `Skeleton</ansi> enters`), "the watcher reads one arrive line for the helper")
	require.NotContains(t, told[1], goAfterLine)
	requireHelperStillFollows(t)
}

// Answer 5: a fighting party member stays, so a fighting helper stays too.
// Its fight ending raises no CombatStateChanged (mobs raise none), so the
// round sweep sends it after its player, silently: "You go after X." is a
// player follower's line.
func TestFollowEngine_AFightingHelperStaysThenGoesAfterItsPlayer(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := hireHelper(t, alice)
	helperFights(t, m)
	mw := follow.Who{MobInstanceId: 100}

	told := walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "a fighting helper stays")
	require.False(t, follow.HasPendingStepForTest(mw), "no step was dispatched")
	require.True(t, follow.HasCatchUpForTest(mw), "it waits on a catch-up record")
	require.NotContains(t, told[1], goAfterLine)

	m.Character.CombatPhase.ForceIdle(state.TransitionReason{})
	require.False(t, m.Character.IsInCombat(), "fixture: the helper's fight is over")
	told = pump(t)
	require.Equal(t, 1, m.Character.RoomId, "no event for a mob's fight: the sweep is what tries")
	newRound(t)
	told2 := pump(t)
	require.Equal(t, 2, m.Character.RoomId, "the helper goes after its player on the sweep")
	require.False(t, follow.HasCatchUpForTest(mw), "the record was used")
	for _, id := range []int{1, 2, 3} {
		require.NotContains(t, told[id]+told2[id], goAfterLine, "user %d: a helper's catch-up has no line of its own", id)
	}
	requireHelperStillFollows(t)
}

// A rooted helper is stepped, mob Go refuses it, and it waits on a record;
// the root wearing off (ConditionsTriggered, carrying the mob's instance)
// sends it after its player at once, with no NewRound.
func TestFollowEngine_ARootedHelperIsRefusedThenGoesAfter(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	const rootCondId = 9105
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		rootCondId: {ConditionId: rootCondId, Name: "Rooted", TriggerCount: 1,
			Flags: []conditions.Flag{conditions.NoMovement}},
	}))
	m := hireHelper(t, alice)
	require.NoError(t, m.Character.AddCondition(rootCondId, false))
	require.True(t, m.Character.HasConditionFlag(conditions.NoMovement), "fixture: the helper is rooted")
	mw := follow.Who{MobInstanceId: 100}

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "a rooted helper stays")
	require.False(t, follow.HasPendingStepForTest(mw), "premise: mob Go refused the step")
	require.True(t, follow.HasCatchUpForTest(mw), "a refused helper that cannot walk waits on a record")

	m.Character.CancelConditionsWithFlag(conditions.NoMovement)
	require.False(t, m.Character.HasConditionFlag(conditions.NoMovement), "fixture: the root is gone")
	events.AddToQueue(events.ConditionsTriggered{MobInstanceId: 100})
	pump(t) // no NewRound: the event alone tries the catch-up
	require.Equal(t, 2, m.Character.RoomId, "freed, the helper goes after its player at once")
	requireHelperStillFollows(t)
}

// Walks only: a flee steps no helper, now or later (owner 2026-12-15).
func TestFollowEngine_AHelperDoesNotFollowAFlee(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := hireHelper(t, alice)
	fightWith(t, alice, state.ActorRef{UserId: 3})
	mw := follow.Who{MobInstanceId: 100}

	require.NoError(t, rooms.MoveToRoomBy(1, 2, events.CauseFlee))
	pump(t)
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "a flee steps no helper")
	require.False(t, follow.HasCatchUpForTest(mw), "a flee starts no catch-up")

	fightOver(t, alice)
	pump(t)
	newRound(t)
	pump(t)
	require.Equal(t, 1, m.Character.RoomId, "a flee drags no helper later either")
	requireHelperStillFollows(t)
}

// A teleport steps no helper (spec 1.6: helpers are on party rules). Into
// the room next door, so an exit leads there and only the cause keeps the
// helper back.
func TestFollowEngine_AHelperDoesNotFollowATeleport(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := hireHelper(t, alice)

	require.NoError(t, rooms.MoveToRoom(1, 2))
	pump(t)
	newRound(t)
	pump(t)
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "a teleport steps no helper")
	require.False(t, follow.HasCatchUpForTest(follow.Who{MobInstanceId: 100}))
	requireHelperStillFollows(t)
}

// darkenRooms1And2 makes rooms 1 and 2 pitch dark, so a helper does not learn
// a secret exit by watching its player leave through it (ruling 14).
func darkenRooms1And2(t *testing.T) {
	t.Helper()
	for _, id := range []int{1, 2} {
		r := rooms.LoadRoom(id)
		r.Lamp, r.SkyLight = rooms.LampPtr(0), rooms.SkyLightPtr(0)
	}
	require.Equal(t, 0, rooms.LoadRoom(1).LightLevel(), "fixture premise: pitch dark")
}

// Ruling 13 for the charmed kind (spec 4.1): a helper following its player
// through a secret exit it had not found takes it and learns it. In the
// dark, so only the step can teach it.
func TestFollowEngine_AHelperLearnsTheSecretExitItFollowsThrough(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	secretExit(t, r1, "north")
	darkenRooms1And2(t)
	alice.Character.LearnSecretExit(1, "north")
	m := hireHelper(t, alice)
	require.False(t, m.Character.KnowsSecretExit(1, "north"), "premise: only Aliceia knows the exit")
	requireHelperStillFollows(t)

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 2, m.Character.RoomId, "the helper follows through the secret exit")
	require.True(t, m.Character.KnowsSecretExit(1, "north"), "the helper learned the exit")
}

// The same, for a helper that was fighting when its player went: it waits,
// then takes the secret exit on the catch-up and learns it there. In the
// dark, so only the catch-up can teach it.
func TestFollowEngine_AFightingHelperLearnsTheSecretExitOnItsCatchUp(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	secretExit(t, r1, "north")
	darkenRooms1And2(t)
	alice.Character.LearnSecretExit(1, "north")
	m := hireHelper(t, alice)
	helperFights(t, m)
	mw := follow.Who{MobInstanceId: 100}

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "premise: a fighting helper stays")
	require.True(t, follow.HasCatchUpForTest(mw), "premise: it waits on a record")
	require.False(t, m.Character.KnowsSecretExit(1, "north"), "a helper that has not gone has learned nothing")

	m.Character.CombatPhase.ForceIdle(state.TransitionReason{})
	newRound(t)
	pump(t)
	require.Equal(t, 2, m.Character.RoomId, "the helper goes after its player through the secret exit")
	require.True(t, m.Character.KnowsSecretExit(1, "north"), "the helper learned the exit on its catch-up")
	requireHelperStillFollows(t)
}

// companionOf makes mob 100 u's companion, as hooks/companion_follow_test.go
// builds one: in u's Companions and charmed to u, standing in u's room. With
// held, a companionai holder holds it, as the bonded module holds a bonded
// companion while its owner sneaks. Nothing but the engine moves it here.
func companionOf(t *testing.T, u *users.UserRecord, held bool) *mobs.Mob {
	t.Helper()
	m := hireHelper(t, u)
	prev := u.Character.Companions
	u.Character.Companions = []characters.CompanionInfo{
		{InstanceId: 100, Name: m.Character.Name, MobId: int(m.MobId)},
	}
	t.Cleanup(func() { u.Character.Companions = prev })
	if held {
		owner := u.UserId
		companionai.SetHolder(func(userId int, mobInstanceId int) bool {
			return userId == owner && mobInstanceId == 100
		})
		t.Cleanup(func() { companionai.SetHolder(nil) })
		require.True(t, companionai.HoldPosition(owner, 100), "fixture: the companion is held")
	}
	_, kind, ok := follow.LeaderOf(follow.Who{MobInstanceId: 100})
	require.True(t, ok)
	require.Equal(t, follow.KindCompanion, kind, "fixture: mob 100 is a companion")
	return m
}

// Answer 11 and spec 1.3 step 6: a flee always takes your companions out with
// you, held ones and fighting ones too. The transport carries the unheld ones
// before the engine runs (R4), so the engine's flee step is what moves a held
// one; the flee's charmed loop is gone.
func TestFollowEngine_AHeldCompanionFleesWithItsOwner(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := companionOf(t, alice, true)
	helperFights(t, m)
	mw := follow.Who{MobInstanceId: 100}

	require.NoError(t, rooms.MoveToRoomBy(1, 2, events.CauseFlee))
	pump(t)
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 2, m.Character.RoomId, "the held, fighting companion flees with its owner")
	require.False(t, follow.HasPendingStepForTest(mw), "the arrival cleared the step")
	require.False(t, follow.HasCatchUpForTest(mw), "a flee starts no catch-up")
	_, kind, ok := follow.LeaderOf(mw)
	require.True(t, ok, "the link is kept")
	require.Equal(t, follow.KindCompanion, kind)
}

// Spec 1.6: a flee pulls no follower but companions. A party member, a
// `follow` follower and a hired helper all stay, and keep their links.
func TestFollowEngine_AFleeStepsNoHelperNoMemberNoFollower(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	m := hireHelper(t, alice)
	events.DrainAllQueuedEventsForTest()

	require.NoError(t, rooms.MoveToRoomBy(1, 2, events.CauseFlee))
	pump(t)
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, bob.Character.RoomId, "a flee steps no party member")
	require.Equal(t, 1, cad.Character.RoomId, "a flee steps no follow follower")
	require.Equal(t, 1, m.Character.RoomId, "a flee steps no hired helper")
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 100}))
	requireHelperStillFollows(t)
	requireBobStillFollows(t, true)
}

// Spec 1.3 step 6: a held companion gets no step on a walk. Go's charmed
// loop used to step it (V26); the engine steps companions on a walk (F2b),
// but never a held one.
func TestFollowEngine_AWalkStepsNoHeldCompanion(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	m := companionOf(t, alice, true)
	mw := follow.Who{MobInstanceId: 100}

	walk(t, alice, "north")
	require.Equal(t, 2, alice.Character.RoomId)
	require.Equal(t, 1, m.Character.RoomId, "a held companion stays on a walk")
	require.False(t, follow.HasPendingStepForTest(mw), "no step was dispatched")
	require.False(t, follow.HasCatchUpForTest(mw), "a held companion starts no catch-up")
}
