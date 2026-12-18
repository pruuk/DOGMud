package hooks

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// ownerSetsFollowers turns the Owner's Followers setting with the real
// command and settles the world.
func ownerSetsFollowers(t *testing.T, owner *users.UserRecord, word string) {
	t.Helper()
	_, err := usercommands.TryCommand("set", "followers "+word, owner.UserId, events.CmdTyped)
	require.NoError(t, err)
	pumpCompanions(t)
	require.Equal(t, word == "off", owner.Character.FollowersAreOff(), "fixture: the setting is %s", word)
}

// Followers off never holds a companion (owner, 2026-12-16, plan review:
// "B"). Each test turns the Owner's setting off first and checks the
// companion does exactly what it does today.

// A walk steps the companion.
func TestFollowersOff_ACompanionStillWalksWithItsOwner(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerSetsFollowers(t, owner, "off")
	ownerWalks(t, owner, "east")
	require.Equal(t, 2, owner.Character.RoomId, "fixture: the Owner walked")
	requireWolfOnlyIn(t, wolf, 2)
}

// A recall carries it with today's lines.
func TestFollowersOff_ARecallStillCarriesTheCompanion(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	ownerSetsFollowers(t, owner, "off")
	owner.Character.SetMiscData("fold-anchor-room", 3)
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)
	require.True(t, resolveFoldRecall(actions.NewUserActorInRoom(owner, rooms.LoadRoom(1))))
	pumpCompanions(t)
	requireCarriedWithTodaysLines(t, owner, watcher, wolf, 3)
}

// A companion elsewhere still catches up after a walk, and rejoins.
func TestFollowersOff_AnAwayCompanionStillCatchesUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	ownerSetsFollowers(t, owner, "off")
	ownerWalks(t, owner, "east")
	require.True(t, follow.HasTrackForTest(wolfWho), "the catch-up starts")
	for range rejoinWait() + 1 {
		companionRound(t)
	}
	requireWolfOnlyIn(t, wolf, 2)
}

// A companion's step refused under off still starts its catch-up (keepCatchUp
// asks the gate only after the companion branch). The steep room and the
// tired Wolf are TestCompanionWalk_ARefusedStepStartsACatchUp's.
func TestFollowersOff_ARefusedCompanionStepStillStartsACatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerSetsFollowers(t, owner, "off")
	const steep = "companiontestscree"
	biomes := map[string]*rooms.BiomeInfo{steep: {BiomeId: steep, Name: "Scree", Symbol: ".", MovementCost: 2.5}}
	if d, ok := rooms.GetBiome("default"); ok {
		biomes["default"] = d
	}
	t.Cleanup(rooms.SeedBiomesForTest(biomes))
	rooms.LoadRoom(2).Biome = steep
	wolf.Character.Stamina = 0

	ownerTypes(t, owner, "east")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "premise: the step was dispatched")
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "fixture: too tired to step")
	require.True(t, follow.HasTrackForTest(wolfWho), "a refused step starts a catch-up")
}

// A flee takes the companion in the room by the engine's flee step
// (fleeFollowers), Followers off or on.
func TestFollowersOff_AFleeStillTakesTheCompanion(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerSetsFollowers(t, owner, "off")
	require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 2, events.CauseFlee))
	runRoomChangesOnly()
	require.Equal(t, []string{"go east"}, queuedMobInputs(200), "the engine's flee step, once")
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 2)
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Turning it off or on says nothing about companions and leaves a running
// catch-up alone.
func TestFollowersOff_TheSwitchLeavesACompanionsCatchUpAlone(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	follow.StartTrackForTest(follow.Who{UserId: owner.UserId}, wolf)
	drainPlain(owner.UserId)
	ownerSetsFollowers(t, owner, "off")
	require.True(t, follow.HasTrackForTest(wolfWho))
	ownerSetsFollowers(t, owner, "on")
	require.True(t, follow.HasTrackForTest(wolfWho))
	got := drainPlain(owner.UserId)
	require.Equal(t, 0, countContaining(got, "companion"), "%v", got)
}

// The logout leader-change site (V67, B28): HandleLeave, reached through the
// PlayerDespawn listeners RegisterListeners registers, takes the departing
// leader out of the party while they are still loaded, so the matrix of
// TestFollowersOff_PartyLinesAtALeaderChange (usercommands) holds here too.
// Alice (1) leads Bob (2) and Cadwyn (3); Alice logs out and Bob leads.
// Cadwyn reads Bob's line only when the two settings differ; Bob reads none.
func TestFollowersOff_ALeaderLogoutSendsThePartyLine(t *testing.T) {
	for _, aliceOff := range []bool{false, true} {
		for _, bobOff := range []bool{false, true} {
			name := fmt.Sprintf("logout alice off=%v bob off=%v", aliceOff, bobOff)
			t.Run(name, func(t *testing.T) {
				drainEventQueueOnCleanup(t)
				t.Cleanup(keywords.SeedKeywordsForTest()) // `set` resolves its command by keyword
				// HandleLeave saves the user: the save goes to a temp dir.
				cfg := configs.GetConfig()
				cfg.FilePaths.DataFiles = configs.ConfigString(t.TempDir())
				configs.SetConfigForTest(t, cfg)
				r1 := &rooms.Room{RoomId: 1, Zone: "TestZone", Title: "Square", Biome: "city", Lamp: rooms.LampPtr(60)}
				t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: r1}, map[string]*rooms.ZoneConfig{
					"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}}},
				}))
				alice := users.NewTestUser(1, "alice", "Aliceia", 9101)
				bob := users.NewTestUser(2, "bob", "Bobrick", 9102)
				cad := users.NewTestUser(3, "cad", "Cadwyn", 9103)
				t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: alice, 2: bob, 3: cad}))
				for _, u := range []*users.UserRecord{alice, bob, cad} {
					u.Character.RoomId = 1
					r1.AddPlayer(u.UserId)
				}
				p := parties.New(1)
				require.NotNil(t, p)
				t.Cleanup(p.Disband)
				for _, m := range []int{2, 3} {
					require.True(t, p.InvitePlayer(m))
					require.True(t, p.AcceptInvite(m))
				}
				for uid, off := range map[int]bool{1: aliceOff, 2: bobOff} {
					if off {
						_, err := usercommands.TryCommand("set", "followers off", uid, events.CmdTyped)
						require.NoError(t, err)
					}
				}
				require.Equal(t, aliceOff, alice.Character.FollowersAreOff(), "fixture: Alice's setting")
				require.Equal(t, bobOff, bob.Character.FollowersAreOff(), "fixture: Bob's setting")
				events.DrainAllQueuedEventsForTest()
				for _, id := range []int{1, 2, 3} {
					drainPlain(id)
				}

				// Through the listeners hooks registers, as a logout runs.
				t.Cleanup(events.SwapListenersForTest())
				RegisterListeners()
				events.DoListeners(events.PlayerDespawn{UserId: 1})

				require.Equal(t, 2, p.LeaderUserId, "fixture: Bob leads")
				require.False(t, p.IsMember(1), "fixture: Alice left the party")
				cadTold, bobTold := drainPlain(3), drainPlain(2)
				switch {
				case aliceOff == bobOff:
					require.Equal(t, 0, countContaining(cadTold, follow.FollowersOffPartyLine), "%v", cadTold)
					require.Equal(t, 0, countContaining(cadTold, follow.FollowersOnPartyLine), "%v", cadTold)
				case bobOff:
					require.Equal(t, 1, countContaining(cadTold, follow.FollowersOffPartyLine), "%v", cadTold)
					require.Equal(t, 0, countContaining(cadTold, follow.FollowersOnPartyLine), "%v", cadTold)
				default:
					require.Equal(t, 1, countContaining(cadTold, follow.FollowersOnPartyLine), "%v", cadTold)
					require.Equal(t, 0, countContaining(cadTold, follow.FollowersOffPartyLine), "%v", cadTold)
				}
				require.Equal(t, 0, countContaining(bobTold, follow.FollowersOffPartyLine), "the new leader reads none: %v", bobTold)
				require.Equal(t, 0, countContaining(bobTold, follow.FollowersOnPartyLine), "the new leader reads none: %v", bobTold)
			})
		}
	}
}
