package follow

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Ported from modules/follow (follow_light_test.go, follow_secret_test.go)
// when the module moved here (follow unification F1a). Owner ruling
// 2026-10-17 (the Malia party playtest): following keys off the FOLLOWED
// person's light. A follower who carries no light follows one who carries a
// light; nobody follows an unlit leader in true darkness, and the follow is
// kept (owner 2026-12-15: only a choice ends a follow). `follow` works inside
// a party, and says so when you already follow that person.

const followLanternId = 9618

// followWalkScene is a square (room 1) with a north exit to a cave (room 2),
// Aliceia (user 1, the follower) and Bobrick (user 2) in the square. lit
// lamps both rooms; otherwise both are pitch dark.
func followWalkScene(t *testing.T, lit bool) (*users.UserRecord, *users.UserRecord, *rooms.Room, *rooms.Room) {
	t.Helper()
	t.Cleanup(ResetForTest())
	t.Cleanup(keywords.SeedKeywordsForTest())
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		followLanternId: {ConditionId: followLanternId, Name: "Test Lantern", TriggerCount: 1, RoundInterval: 1,
			Effects: map[conditions.EffectKind]conditions.EffectValue{conditions.EffectLightStrength: {Literal: 54}}},
	}))
	u1 := users.NewTestUser(1, "alice", "Aliceia", 1001)
	u1.Character.RoomId = 1
	u2 := users.NewTestUser(2, "bob", "Bobrick", 1002)
	u2.Character.RoomId = 1
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: u1, 2: u2}))
	square := &rooms.Room{RoomId: 1, Zone: "TestZone", Title: "Square", Biome: "default",
		Exits: map[string]exit.RoomExit{"north": {RoomId: 2}}}
	cave := &rooms.Room{RoomId: 2, Zone: "TestZone", Title: "Cave", Biome: "default",
		Exits: map[string]exit.RoomExit{"south": {RoomId: 1}}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: square, 2: cave}, map[string]*rooms.ZoneConfig{
		"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}, 2: {}}},
	}))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"default": {BiomeId: "default", Name: "Default", Symbol: ".", MovementCost: 1.0, SkyLight: rooms.SkyLightPtr(0.0)},
	}))
	square.AddPlayer(1)
	square.AddPlayer(2)
	for _, r := range []*rooms.Room{square, cave} {
		if lit {
			r.Lamp = rooms.LampPtr(60)
		} else {
			r.SkyLight, r.Lamp = rooms.SkyLightPtr(0), rooms.LampPtr(0)
			require.Equal(t, 0, r.LightLevel(), "fixture premise: pitch dark")
		}
	}
	t.Cleanup(func() {
		for _, uid := range []int{1, 2} {
			if p := parties.Get(uid); p != nil {
				p.Disband()
			}
		}
	})
	events.DrainQueuedMessagesForTest(1)
	events.DrainQueuedMessagesForTest(2)
	events.DrainQueuedUserInputsForTest(1)
	return u1, u2, square, cave
}

// walkNorth moves u from the square to the cave by a walk and runs the step
// rule as the event queue would.
func walkNorth(u *users.UserRecord, square, cave *rooms.Room) {
	square.RemovePlayer(u.UserId)
	cave.AddPlayer(u.UserId)
	u.Character.RoomId = cave.RoomId
	OnRoomChange(events.RoomChange{UserId: u.UserId, FromRoomId: square.RoomId, ToRoomId: cave.RoomId, Cause: events.CauseWalk})
}

func TestFollowLight_UnlitFollowerFollowsALitLeader(t *testing.T) {
	u1, u2, square, cave := followWalkScene(t, false)
	require.True(t, u2.Character.Conditions.AddCondition(followLanternId, true))
	require.Empty(t, u1.Character.Conditions.LightAndDarknessSources(), "fixture premise: the follower carries no light")
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	walkNorth(u2, square, cave)

	assert.Equal(t, []string{"north"}, events.DrainQueuedUserInputsForTest(1), "the follower steps after the lit leader")
	assert.True(t, isFollowing(Who{UserId: 1}))
}

// Owner 2026-12-15: losing sight of the leader no longer ends the follow
// (on master it did, and told both sides). The follower stays and is told so.
func TestFollowLight_UnlitFollowerStaysBehindAnUnlitLeaderAndKeepsTheFollow(t *testing.T) {
	_, u2, square, cave := followWalkScene(t, false)
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	walkNorth(u2, square, cave)

	assert.Empty(t, events.DrainQueuedUserInputsForTest(1), "nobody follows an unlit leader in true darkness")
	assert.True(t, isFollowing(Who{UserId: 1}), "losing sight of the leader keeps the follow")
	assert.Contains(t, followTold(1), "so you stay here.")
	recipient := followTold(2)
	assert.NotContains(t, recipient, "stopped following")
	assert.NotContains(t, recipient, "Aliceia")
}

func TestFollowLight_FollowWorksInsideAParty(t *testing.T) {
	u1, _, square, _ := followWalkScene(t, true)
	p := parties.New(1)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(2))
	require.True(t, p.AcceptInvite(2))

	_, _ = FollowUser("bobrick", u1, square, events.EventFlag(0))

	assert.True(t, isFollowing(Who{UserId: 1}), "a party leader can follow a member")
	told := followTold(1)
	assert.Contains(t, told, "You start following Bobrick.")
	assert.NotContains(t, told, "while in a party")
}

func TestFollowLight_AMemberAlreadyFollowsTheirPartyLeader(t *testing.T) {
	u1, _, square, _ := followWalkScene(t, true)
	p := parties.New(2)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(1))
	require.True(t, p.AcceptInvite(1))

	_, _ = FollowUser("bobrick", u1, square, events.EventFlag(0))

	assert.False(t, isFollowing(Who{UserId: 1}), "no second follow on top of party auto-follow")
	assert.Contains(t, followTold(1), "You're already following Bobrick.")
	assert.Empty(t, followTold(2), "the leader is told nothing new")
}

func TestFollowLight_FollowingTheSamePersonTwiceSaysSo(t *testing.T) {
	u1, _, square, _ := followWalkScene(t, true)
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	_, _ = FollowUser("bobrick", u1, square, events.EventFlag(0))

	assert.True(t, isFollowing(Who{UserId: 1}))
	assert.Contains(t, followTold(1), "You're already following Bobrick.")
	assert.Empty(t, followTold(2), "the target is not told again")
}

// A party leader following a member: the leader walks, the engine steps the
// member once, and the member's arrival must not end the leader's follow
// (the leader is already where the member went).
func TestFollowLight_APartyWalkingTogetherKeepsTheFollow(t *testing.T) {
	u1, u2, square, cave := followWalkScene(t, true)
	p := parties.New(1)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(2))
	require.True(t, p.AcceptInvite(2))
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	// The leader walks first; the engine queues the member's one step.
	walkNorth(u1, square, cave)
	assert.Len(t, events.DrainQueuedUserInputsForTest(2), 1, "the member had exactly one queued step")
	// Then the member's step lands.
	walkNorth(u2, square, cave)

	assert.Empty(t, events.DrainQueuedUserInputsForTest(1), "no stray step or follow stop for the leader")
	assert.True(t, isFollowing(Who{UserId: 1}), "the follow survives the party walking together")
}

// secretNorth makes the square's north exit secret and teaches it to the
// leader (Bobrick, user 2).
func secretNorth(t *testing.T, square *rooms.Room, leader *characters.Character) {
	t.Helper()
	north := square.Exits["north"]
	north.Secret = true
	square.Exits["north"] = north
	leader.LearnSecretExit(square.RoomId, "north")
}

// Ruling 2: a player following someone through a secret exit learns it.
func TestFollowSecret_APlayerFollowerLearnsTheExit(t *testing.T) {
	u1, u2, square, cave := followWalkScene(t, true)
	secretNorth(t, square, u2.Character)
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	walkNorth(u2, square, cave)

	assert.Equal(t, []string{"north"}, events.DrainQueuedUserInputsForTest(1), "the follower steps after the leader")
	assert.True(t, u1.Character.KnowsSecretExit(square.RoomId, "north"), "the follower learned the exit")
}

// Ruling 13: an NPC following a player stays at a secret exit it has not
// found, and keeps the follow (owner 2026-12-15); a mob charmed to the
// leader takes it and learns it. The charmed mob here is not in Bobrick's
// Companions, so it lists as KindCharmed, which the engine steps from F2a
// (answer 5; spec 4.1).
func TestFollowSecret_AStrangerStaysAndKeepsTheFollow(t *testing.T) {
	_, u2, square, cave := followWalkScene(t, true)
	secretNorth(t, square, u2.Character)

	pet := &mobs.Mob{InstanceId: 9781}
	pet.Character.Name = "Loyal Hound"
	pet.Character.RoomId = square.RoomId
	pet.Character.Charmed = characters.NewCharm(2, -1, "")
	stray := &mobs.Mob{InstanceId: 9782}
	stray.Character.Name = "Curious Cat"
	stray.Character.RoomId = square.RoomId
	mobs.SetInstanceForTest(9781, pet)
	mobs.SetInstanceForTest(9782, stray)
	t.Cleanup(func() {
		mobs.SetInstanceForTest(9781, nil)
		mobs.SetInstanceForTest(9782, nil)
	})
	square.AddMob(9781)
	square.AddMob(9782)
	startFollow(Who{UserId: 2}, Who{MobInstanceId: 9781}, 0)
	startFollow(Who{UserId: 2}, Who{MobInstanceId: 9782}, 0)
	events.DrainQueuedInputsForTest(9781)
	events.DrainQueuedInputsForTest(9782)

	walkNorth(u2, square, cave)

	assert.Equal(t, []string{"go north"}, events.DrainQueuedInputsForTest(9781), "the engine steps the charmed mob once")
	assert.True(t, pet.Character.KnowsSecretExit(square.RoomId, "north"), "the charmed mob learned the exit")
	_, kind, _ := LeaderOf(Who{MobInstanceId: 9781})
	assert.Equal(t, KindCharmed, kind, "premise: the pet is kind charmed")
	assert.Empty(t, events.DrainQueuedInputsForTest(9782), "the stray stays, with no follow stop")
	assert.False(t, stray.Character.KnowsSecretExit(square.RoomId, "north"))
	assert.True(t, isFollowing(Who{MobInstanceId: 9782}), "staying behind keeps the follow")
}

// Plan D17: an NPC following a mob leader through a secret exit learns it and
// follows, as a packmate behind its alpha does.
func TestFollowSecret_AnNPCBehindAMobLeaderLearns(t *testing.T) {
	_, _, square, cave := followWalkScene(t, true)
	north := square.Exits["north"]
	north.Secret = true
	square.Exits["north"] = north

	alpha := &mobs.Mob{InstanceId: 9783}
	alpha.Character.Name = "Grey Wolf"
	alpha.Character.RoomId = square.RoomId
	pup := &mobs.Mob{InstanceId: 9784}
	pup.Character.Name = "Wolf Pup"
	pup.Character.RoomId = square.RoomId
	mobs.SetInstanceForTest(9783, alpha)
	mobs.SetInstanceForTest(9784, pup)
	t.Cleanup(func() {
		mobs.SetInstanceForTest(9783, nil)
		mobs.SetInstanceForTest(9784, nil)
	})
	square.AddMob(9784)
	cave.AddMob(9783)
	alpha.Character.RoomId = cave.RoomId
	startFollow(Who{MobInstanceId: 9783}, Who{MobInstanceId: 9784}, 0)
	events.DrainQueuedInputsForTest(9784)

	OnRoomChange(events.RoomChange{MobInstanceId: 9783, FromRoomId: square.RoomId, ToRoomId: cave.RoomId, Cause: events.CauseWalk})

	require.Equal(t, []string{"go north"}, events.DrainQueuedInputsForTest(9784), "the pup follows its alpha")
	assert.True(t, pup.Character.KnowsSecretExit(square.RoomId, "north"), "the pup learned the exit")
	assert.True(t, isFollowing(Who{MobInstanceId: 9784}))
}

// #781: a follower steps through an exit the leader could have used, so it
// never learns a secret exit the leader did not take. Here a secret "crack"
// the leader never found and a temporary "gap" both lead to the cave; the
// leader went by the gap.
func TestFollowSecret_TheFollowerTakesTheLeadersExit(t *testing.T) {
	u1, u2, square, cave := followWalkScene(t, true)
	delete(square.Exits, "north")
	square.Exits["crack"] = exit.RoomExit{RoomId: cave.RoomId, Secret: true}
	square.ExitsTemp = map[string]exit.TemporaryRoomExit{"gap": {RoomId: cave.RoomId, Title: "a narrow gap"}}
	startFollow(Who{UserId: 2}, Who{UserId: 1}, 0)

	walkNorth(u2, square, cave)

	assert.Equal(t, []string{"gap"}, events.DrainQueuedUserInputsForTest(1), "the follower takes the gap")
	assert.False(t, u1.Character.KnowsSecretExit(square.RoomId, "crack"), "the leader never used the crack")
}

func TestStepRefused_ClearsOnlyThatFollower(t *testing.T) {
	t.Cleanup(ResetForTest())
	pending[Who{MobInstanceId: 7}] = step{round: 1}
	pending[Who{MobInstanceId: 8}] = step{round: 1}
	StepRefused(Who{MobInstanceId: 7})
	require.False(t, HasPendingStepForTest(Who{MobInstanceId: 7}))
	require.True(t, HasPendingStepForTest(Who{MobInstanceId: 8}))
}
