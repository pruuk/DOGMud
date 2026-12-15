package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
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
	for pass := 0; pass < 20; pass++ {
		ran := false
		for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
			events.DoListeners(e)
			ran = true
		}
		for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
			in := e.(events.Input)
			cmd, rest, _ := strings.Cut(in.InputText, " ")
			if in.MobInstanceId > 0 {
				_, err := mobcommands.TryCommand(cmd, rest, in.MobInstanceId)
				require.NoError(t, err)
			} else {
				_, err := TryCommand(cmd, rest, in.UserId, in.Flags)
				require.NoError(t, err)
			}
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
	// Plan F1a: a refused step clears its pending record only once player Go
	// calls follow.StepRefused (Task 5 Step 3). Task 5 deletes this skip.
	t.Skip("needs follow.StepRefused in player Go (plan F1a Task 5 Step 3)")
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
