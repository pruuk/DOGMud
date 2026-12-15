package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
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
	}
	t.Cleanup(func() {
		disbandEngineParties()
		events.DrainAllQueuedEventsForTest()
	})
	events.DrainAllQueuedEventsForTest()
	return alice, bob, cad
}

// pump runs the world as its loops would: RoomChange through the registered
// listeners, then every queued command (player and mob), until nothing is
// left. It returns what each player was told.
func pump(t *testing.T) map[int]string {
	t.Helper()
	told := map[int]string{}
	for range 20 {
		ran := false
		for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
			events.DoListeners(e)
			ran = true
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

// Handoff F1a: follow and party each end exactly one room on after one leader
// walk; a charmed mob is moved by Go's charmed loop alone (F2 moves it to the
// engine), so it gets exactly one step.
func TestFollowEngine_HandoffEachKindEndsOneRoomOn(t *testing.T) {
	alice, bob, cad := followEngineScene(t)
	joinParty(t, 1, 2)
	startFollowing(t, cad, "aliceia")
	m := mobs.GetInstance(100)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	m.Character.RoomId = 1
	rooms.LoadRoom(1).AddMob(100)
	events.DrainAllQueuedEventsForTest()

	_, err := TryCommand("north", "", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.Len(t, events.DrainQueuedInputsForTest(100), 1, "the charmed mob: one step, from Go's loop")
	// Run the engine's listener on the leader's RoomChange before any input
	// runs, so a step the engine queued for the mob is still in the queue.
	for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
		events.DoListeners(e)
	}
	require.Empty(t, events.DrainQueuedInputsForTest(100), "the engine queues the charmed mob no step of its own")
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 100}), "the engine holds no pending step for the charmed mob")
	pump(t)
	require.Equal(t, 2, bob.Character.RoomId)
	require.Equal(t, 2, cad.Character.RoomId)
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

	told = followSays(t, alice, "lose")
	require.Contains(t, told, "Your party still follows you.")
	require.NotContains(t, told, "Nobody is following you.")
}
