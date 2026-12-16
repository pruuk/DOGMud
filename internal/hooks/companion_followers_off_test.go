package hooks

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/follow"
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
