package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/justice"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mapper"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/quests"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── Helpers ──────────────────────────────────────────────────────────────────

// seedFollowRegistries seeds the minimum state the companion tests need: two
// rooms (1 and 2) and one mob instance (200) in room 1.
// Callers that need a companion-bearing user should call users.NewTestUser
// and users.SeedUsersForTest separately (or use the combined seed below).
func seedFollowRegistries(t *testing.T) func() {
	t.Helper()
	drainEventQueueOnCleanup(t)
	// The sweep starts a catch-up (follow.SweptAway), so no record it starts
	// may outlive the test.
	t.Cleanup(follow.ResetForTest())

	mobSpec := &mobs.Mob{
		MobId: 10,
		Zone:  "TestZone",
		Character: characters.Character{
			Name: "Wolf",
		},
	}
	mobInst := &mobs.Mob{
		MobId:      10,
		InstanceId: 200,
		HomeRoomId: 1,
		Character: characters.Character{
			Name:       "Wolf",
			RoomId:     1,
			Health:     40,
			Conditions: conditions.New(),
			Cooldowns:  map[string]int{},
		},
	}
	mobInst.Character.HealthMax.Value = 40
	mobInst.Character.StaminaMax.Value = 20
	mobInst.Character.Stamina = 20
	mobInst.Character.ConvictionMax.Value = 10
	mobInst.Character.Conviction = 10
	mobInst.Character.Stats.Strength.ValueAdj = 80
	mobInst.Character.Stats.Dexterity.ValueAdj = 80

	cleanupMobs := mobs.SeedMobsForTest(
		map[int]*mobs.Mob{10: mobSpec},
		map[int]*mobs.Mob{200: mobInst},
	)

	room1 := &rooms.Room{
		RoomId:      1,
		Zone:        "TestZone",
		Title:       "Old Room",
		Description: "Where the companion starts.",
		Exits:       map[string]exit.RoomExit{"east": {RoomId: 2}},
		Biome:       "default",
	}
	room2 := &rooms.Room{
		RoomId:      2,
		Zone:        "TestZone",
		Title:       "New Room",
		Description: "Where the owner went.",
		Exits:       map[string]exit.RoomExit{"west": {RoomId: 1}},
		Biome:       "default",
	}
	cleanupRooms := rooms.SeedRoomsForTest(
		map[int]*rooms.Room{1: room1, 2: room2},
		map[string]*rooms.ZoneConfig{
			"TestZone": {
				Name:    "TestZone",
				RoomId:  1,
				RoomIds: map[int]struct{}{1: {}, 2: {}},
			},
		},
	)
	room1.AddMob(200)
	rooms.MarkRoomOccupancy(1, 0, 1)

	cleanupBiomes := rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"default": {
			BiomeId:      "default",
			Name:         "Default",
			Symbol:       ".",
			MovementCost: 1.0,
		},
	})

	return func() {
		cleanupBiomes()
		cleanupRooms()
		cleanupMobs()
	}
}

// newOwnerWithCompanion builds a UserRecord whose companion list includes a
// single entry pointing at mob instance 200.
func newOwnerWithCompanion(userId int, roomId int) *users.UserRecord {
	u := users.NewTestUser(userId, "owner", "Owner", 9000)
	u.Character.RoomId = roomId
	u.Character.Companions = []characters.CompanionInfo{
		{InstanceId: 200, Name: "Wolf", MobId: 10},
	}
	return u
}

const companionDepartLightCond = 9784 // a carried light, literal strength 60

// companionDepartScene darkens room 1, lights it only by the Wolf's own
// light, and puts a watcher (user 3) there. The owner (user 1) has already
// moved to room 2.
func companionDepartScene(t *testing.T) (*users.UserRecord, *users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedFollowRegistries(t))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"cave": {BiomeId: "cave", SkyLight: rooms.SkyLightPtr(0.0)},
	}))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		companionDepartLightCond: {ConditionId: companionDepartLightCond, Name: "Test Torchlight", Secret: true, TriggerCount: 1, RoundInterval: 1,
			Effects: map[conditions.EffectKind]conditions.EffectValue{conditions.EffectLightStrength: {Literal: 60}}},
	}))
	from := rooms.LoadRoom(1)
	from.Biome = "cave"
	rooms.LoadRoom(2).Biome = "cave"
	owner := newOwnerWithCompanion(1, 2)
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	watcher.Character.RoomId = 1
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: owner, 3: watcher}))
	rooms.LoadRoom(2).AddPlayer(1)
	from.AddPlayer(3)
	require.NoError(t, mobs.GetInstance(200).Character.AddCondition(companionDepartLightCond, false))
	require.Equal(t, messaging.SightFull, from.ParticipantSight(3), "fixture: the Wolf's light lights room 1")
	events.DrainQueuedMessagesForTest(3)
	return owner, watcher, from
}

// #456 review G3, owner ruling 2026-10-09: a mover is seen by the light they
// carry on their own way out. The Wolf carries the only light in room 1; the
// watcher saw it swept out by that light. The line was judged after
// RemoveMob, when the light had gone. The carry's twin is
// TestCompanionCarry_DepartureIsJudgedByTheCompanionsOwnLight.
func TestCompanionSweep_DepartureIsJudgedByTheCompanionsOwnLight(t *testing.T) {
	owner, watcher, from := companionDepartScene(t)
	PushCompanionsToRoom(owner, 2)
	require.Equal(t, 2, mobs.GetInstance(200).Character.RoomId, "fixture: the Wolf was swept")
	require.Equal(t, messaging.SightNone, from.ParticipantSight(watcher.UserId), "fixture: the light left with the Wolf")
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf is swept out of the room!"), "%v", got)
}

// Owner ruling B (2026-10-13): movement never interrupts casting. A
// companion moving with its owner mid-fold keeps the fold; the existing cast
// rules end it afterwards (TestCompanionMoves_TheCastRules).
const (
	followHarmSpell = "follow-test-bolt"
	followHelpSpell = "follow-test-mend"
)

func seedFollowSpells(t *testing.T) {
	t.Helper()
	t.Cleanup(spells.SeedSpellsForTest(map[string]*spells.SpellData{
		followHarmSpell: {SpellId: followHarmSpell, Name: "Test Bolt", BaseFolds: 4,
			AttackType: combatvocab.AttackSpell, DamageType: combatvocab.DamagePhysical, Targeting: combatvocab.TargetSingle},
		followHelpSpell: {SpellId: followHelpSpell, Name: "Test Mend", BaseFolds: 4,
			AttackType: combatvocab.AttackSpell, DamageType: combatvocab.DamageNonHarm, Targeting: combatvocab.TargetSingle},
	}))
}

func followCasting(t *testing.T, mob *mobs.Mob, cs activity.CastingData) {
	t.Helper()
	mob.Character.Activity = activity.NewMachine()
	require.NoError(t, mob.Character.Activity.TransitionToCasting(cs,
		state.TransitionReason{Trigger: activity.TriggerCastBegin}))
}

// ─── PushCompanionsToRoom tests ───────────────────────────────────────────────

// TestPushCompanionsToRoom_NilOwner verifies that a nil owner does not panic.
func TestPushCompanionsToRoom_NilOwner(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	assert.NotPanics(t, func() {
		PushCompanionsToRoom(nil, 2)
	})
}

// TestPushCompanionsToRoom_MovesCompanionGearIntact is the load-bearing
// gear-safety test: a companion carrying equipped gear + backpack items is
// pushed to a new room. The companion mob instance must still EXIST
// (not destroyed) and its Equipment/Items must be byte-for-byte unchanged,
// just relocated to the new room.
func TestPushCompanionsToRoom_MovesCompanionGearIntact(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	owner := newOwnerWithCompanion(1, 1)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)

	// Give the companion gear-safety-relevant state: equipped weapon +
	// backpack item.
	mob.Character.Equipment.Weapon = items.Item{ItemId: 555, Uses: 3}
	mob.Character.Items = []items.Item{{ItemId: 777, Uses: 1}}

	PushCompanionsToRoom(owner, 2)

	// Companion instance must still exist post-move (relocated, not
	// destroyed).
	movedMob := mobs.GetInstance(200)
	require.NotNil(t, movedMob, "companion mob instance must still exist after sweep")

	assert.Equal(t, 2, movedMob.Character.RoomId,
		"companion must now be in the destination room")
	assert.Equal(t, 555, movedMob.Character.Equipment.Weapon.ItemId,
		"equipped weapon must survive the sweep untouched")
	assert.Equal(t, 3, movedMob.Character.Equipment.Weapon.Uses,
		"equipped weapon uses must survive the sweep untouched")
	require.Len(t, movedMob.Character.Items, 1)
	assert.Equal(t, 777, movedMob.Character.Items[0].ItemId,
		"backpack item must survive the sweep untouched")

	// Companion must no longer be tracked in the old room.
	oldRoom := rooms.LoadRoom(1)
	require.NotNil(t, oldRoom)
	assert.NotContains(t, oldRoom.GetMobs(), 200,
		"companion must be removed from the old room's mob list")

	// Companion must be tracked in the new room.
	newRoom := rooms.LoadRoom(2)
	require.NotNil(t, newRoom)
	assert.Contains(t, newRoom.GetMobs(), 200,
		"companion must be added to the destination room's mob list")
}

// TestPushCompanionsToRoom_AlreadyInDest verifies a companion already in the
// destination room is left alone (no duplicate move).
func TestPushCompanionsToRoom_AlreadyInDest(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	mob.Character.RoomId = 2

	PushCompanionsToRoom(owner, 2)

	assert.Equal(t, 2, mob.Character.RoomId,
		"companion RoomId must stay at 2 — no double-move")
}

// Owner ruling B, applied to the sweep (2026-10-13): a companion shoved out
// of the fight keeps casting, as a following one does. The cast rules end
// it: the owner stays behind in the fight room, so the cast cannot land.

// TestPushCompanionsToRoom_ACastSurvivesTheSweep: the shoved companion is in
// the holding room and still casting.
func TestPushCompanionsToRoom_ACastSurvivesTheSweep(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 1)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	followCasting(t, mob, activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, TargetUserIds: []int{1}})

	PushCompanionsToRoom(owner, 2)

	assert.Equal(t, 2, mob.Character.RoomId, "companion must be in the holding room")
	assert.True(t, mob.Character.Activity.IsCasting(), "the sweep must not interrupt the cast")
}

// A harmful fold at the foe it was shoved away from: the sweep ends the
// fight (the foe is not in the holding room), and the idle sweep fizzles a
// harmful fold held out of combat (#242).
func TestPushCompanionsToRoom_AHarmfulFoldAtTheFoeFizzles(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 1)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	mob.Character.SetAggro(0, 99, characters.DefaultAttack)
	followCasting(t, mob, activity.CastingData{SpellId: followHarmSpell, FoldsNeeded: 4, TargetMobInstanceIds: []int{99}})

	PushCompanionsToRoom(owner, 2)
	require.True(t, mob.Character.IsCasting(), "the fold is kept across the sweep")
	require.False(t, mob.Character.IsInCombat(), "the foe is not in the holding room, so the fight ended")

	require.True(t, mob.Character.IsCasting() && !mobHoldsHelpFold(mob), "a harmful fold out of combat is stranded")
	endStrandedFold(mob)
	assert.True(t, mob.Character.Activity.IsFree(), "the stranded harmful fold fizzles")
}

// A help fold at the owner, who stayed in the fight room: it steps on, and
// when it completes in the holding room its target is not there, so it
// fizzles at landing (resolveMobSpell, #242) rather than healing through a
// wall.
func TestPushCompanionsToRoom_AHelpFoldAtTheOwnerLeftBehindFizzlesAtLanding(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 1)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	cs := activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, FoldsPerRound: 1, TargetUserIds: []int{1}}
	followCasting(t, mob, cs)

	PushCompanionsToRoom(owner, 2)
	require.True(t, mobHoldsHelpFold(mob), "the idle sweep leaves a help fold to its fold step")
	require.True(t, processFoldRound(&mob.Character).StillCasting, "the help fold steps on in the holding room")

	landed, fizzled := resolveMobSpell(mob, cs, spells.GetSpell(followHelpSpell), rooms.LoadRoom(2))
	assert.False(t, landed, "nothing lands on an owner in another room")
	assert.True(t, fizzled, "the fold fizzles at landing")
	assert.True(t, mob.Character.Activity.IsFree(), "the fizzle ends the cast")
}

// sweepFightScene: a lit room 1 where the Owner (user 1) fights with the
// Wolf (200), its companion. Brannoc (user 3) targets the Wolf; the Hound
// (201) fights Brannoc; the Rat (202) targets the Wolf, and the Wolf the Rat.
func sweepFightScene(t *testing.T) (owner, brannoc *users.UserRecord, wolf, rat *mobs.Mob) {
	t.Helper()
	t.Cleanup(seedFollowRegistries(t))
	room := rooms.LoadRoom(1)
	room.Lamp = rooms.LampPtr(60)
	newMob := func(id int, name string) *mobs.Mob {
		m := &mobs.Mob{MobId: 10, InstanceId: id, HomeRoomId: 1, Character: characters.Character{
			Name: name, RoomId: 1, Health: 40, Conditions: conditions.New(), Cooldowns: map[string]int{},
		}}
		m.Character.HealthMax.Value = 40
		mobs.SetInstanceForTest(id, m)
		t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
		room.AddMob(id)
		return m
	}
	hound, rat := newMob(201, "Hound"), newMob(202, "Rat")
	owner = newOwnerWithCompanion(1, 1)
	brannoc = users.NewTestUser(3, "bran", "Brannoc", 9030)
	brannoc.Character.RoomId = 1
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: owner, 3: brannoc}))
	room.AddPlayer(1)
	room.AddPlayer(3)
	wolf = mobs.GetInstance(200)
	wolf.Character.Charmed = characters.NewCharm(1, -1, "")
	require.True(t, targeting.Commit(brannoc.Character, state.ActorRef{MobInstanceId: 200}, targeting.ReasonAttack))
	require.True(t, targeting.Commit(&hound.Character, state.ActorRef{UserId: 3}, targeting.ReasonAttack))
	require.True(t, targeting.Commit(&rat.Character, state.ActorRef{MobInstanceId: 200}, targeting.ReasonAttack))
	require.True(t, targeting.Commit(&wolf.Character, state.ActorRef{MobInstanceId: 202}, targeting.ReasonAttack))
	require.Equal(t, messaging.SightFull, room.ParticipantSight(3), "fixture: Brannoc sees the room")
	events.DrainAllQueuedEventsForTest()
	return owner, brannoc, wolf, rat
}

// F2a review: the sweep moves the Wolf with RelocateMobTo, whose aggro clear
// turns Brannoc from the Wolf onto the Hound and tells him so. He reads the
// Wolf swept out first, as the sweep's line has always come first.
func TestPushCompanionsToRoom_TheSweptLineComesBeforeTheRetargetNotice(t *testing.T) {
	owner, brannoc, _, _ := sweepFightScene(t)

	PushCompanionsToRoom(owner, 2)

	got := drainPlain(brannoc.UserId)
	swept, turned := -1, -1
	for i, line := range got {
		if strings.Contains(line, "Wolf is swept out of the room!") {
			swept = i
		}
		if strings.Contains(line, "You turn your attention to Hound!") {
			turned = i
		}
	}
	require.GreaterOrEqual(t, swept, 0, "Brannoc reads the swept line: %v", got)
	require.GreaterOrEqual(t, turned, 0, "Brannoc reads the retarget notice: %v", got)
	require.Less(t, swept, turned, "the swept line comes first: %v", got)
	require.Equal(t, state.ActorRef{MobInstanceId: 201}, brannoc.Character.CurrentCombatTarget(), "Brannoc now fights the Hound")
}

// The sweep's lines and its aggro outcome at the caller: the room reads the
// Wolf swept out, the Owner reads it swept away, the Rat left behind stops
// targeting it, and it stops targeting the Rat.
func TestPushCompanionsToRoom_LinesAndAggroAtTheCaller(t *testing.T) {
	owner, brannoc, wolf, rat := sweepFightScene(t)

	PushCompanionsToRoom(owner, 2)

	require.Equal(t, 2, wolf.Character.RoomId)
	require.Equal(t, 1, countContaining(drainPlain(brannoc.UserId), "Wolf is swept out of the room!"))
	ownerGot := drainPlain(owner.UserId)
	require.Equal(t, 1, countContaining(ownerGot, "Your Wolf is swept away!"), "%v", ownerGot)
	require.Zero(t, countContaining(ownerGot, "swept out of the room"), "the Owner reads the owner line, not the room's")
	require.False(t, rat.Character.IsInCombat(), "the Rat left behind stops targeting the Wolf")
	require.False(t, wolf.Character.IsInCombat(), "the Wolf stops targeting the Rat it left behind")
}

// TestPushCompanionsToRoom_StaleCompanionEntry verifies a companion whose mob
// instance no longer exists is silently skipped without panicking.
func TestPushCompanionsToRoom_StaleCompanionEntry(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	u := users.NewTestUser(1, "owner", "Owner", 9002)
	u.Character.RoomId = 1
	u.Character.Companions = []characters.CompanionInfo{
		{InstanceId: 999, Name: "Ghost", MobId: 10},
	}
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: u})
	defer cleanupUsers()

	assert.NotPanics(t, func() {
		PushCompanionsToRoom(u, 2)
	})
}

// ─── The companions' catch-up: track, then rejoin (spec 1.5) ─────────────────

// companionTrackScene: three lit rooms in a line, 1 -east- 2 -east- 3 (and
// west back), one zone, with the route finder's map built over them. The
// Wolf (200, seedFollowRegistries' mob) and the Owner (user 1), whose
// companion it is (in its Companions, charmed to it), stand in room 1; extra
// users are seeded with them, each standing in room 1. The engine's listeners
// are registered as hooks.RegisterListeners registers them, so the engine
// alone moves the Wolf: its walked step, its catch-up and the carry.
func companionTrackScene(t *testing.T, extra ...*users.UserRecord) (*users.UserRecord, *mobs.Mob) {
	t.Helper()
	t.Cleanup(seedFollowRegistries(t))
	t.Cleanup(keywords.SeedKeywordsForTest()) // the path walker resolves exits by name
	t.Cleanup(follow.ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	follow.RegisterListeners()
	util.SetRoundCountForTest(util.RoundCountMinimum + 1000)
	t.Cleanup(util.ResetRoundCountForTest)

	lit := func(id, x int, exits map[string]exit.RoomExit) *rooms.Room {
		return &rooms.Room{RoomId: id, Zone: "TestZone", Title: "Track Room", Description: "A room on the track.",
			Biome: "default", Lamp: rooms.LampPtr(60), X: x, Exits: exits}
	}
	r1 := lit(1, 0, map[string]exit.RoomExit{"east": {RoomId: 2}})
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		1: r1,
		2: lit(2, 1, map[string]exit.RoomExit{"west": {RoomId: 1}, "east": {RoomId: 3}}),
		3: lit(3, 2, map[string]exit.RoomExit{"west": {RoomId: 2}}),
	}, map[string]*rooms.ZoneConfig{
		"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}, 2: {}, 3: {}}},
	}))
	// A forced rebuild builds the map from these rooms and purges the shared
	// path cache, so no route of this fixture outlives the test.
	mapper.GetMapper(1, true)
	t.Cleanup(func() { mapper.GetMapper(1, true) })

	owner := newOwnerWithCompanion(1, 1)
	seed := map[int]*users.UserRecord{1: owner}
	for _, u := range extra {
		u.Character.RoomId = 1
		seed[u.UserId] = u
	}
	t.Cleanup(users.SeedUsersForTest(seed))
	for id := range seed {
		r1.AddPlayer(id)
	}
	r1.AddMob(200)
	wolf := mobs.GetInstance(200)
	wolf.Character.Charmed = characters.NewCharm(1, -1, "")
	_, kind, ok := follow.LeaderOf(follow.Who{MobInstanceId: 200})
	require.True(t, ok)
	require.Equal(t, follow.KindCompanion, kind, "fixture: the Wolf is the Owner's companion")
	events.DrainAllQueuedEventsForTest()
	return owner, wolf
}

// pumpCompanions runs the world as its loops would: RoomChange,
// CombatStateChanged, ConditionsTriggered and MobIdle through the registered
// listeners, then every queued command (player and mob), until nothing is
// left. A copy of usercommands' pump (follow_engine_test.go), which a hooks
// test cannot import; it leaves players' messages queued for drainPlain.
func pumpCompanions(t *testing.T) {
	t.Helper()
	for range 20 {
		ran := false
		for _, typ := range []string{events.RoomChange{}.Type(), events.CombatStateChanged{}.Type(),
			events.ConditionsTriggered{}.Type(), events.MobIdle{}.Type()} {
			for _, e := range events.DrainQueuedByTypeForTest(typ) {
				events.DoListeners(e)
				ran = true
			}
		}
		for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
			runCompanionInput(t, e.(events.Input))
			ran = true
		}
		if !ran {
			return
		}
	}
	t.Fatal("the queues never drained: a step loops")
}

// runCompanionInput runs one queued command as World.processInput would. A
// mob's pathto that finds no way returns an error the world only logs; any
// other error fails the test.
func runCompanionInput(t *testing.T, in events.Input) {
	t.Helper()
	cmd, rest, _ := strings.Cut(in.InputText, " ")
	if in.MobInstanceId > 0 {
		if _, err := mobcommands.TryCommand(cmd, rest, in.MobInstanceId); err != nil && cmd != "pathto" {
			require.NoError(t, err, "mob %d: %q", in.MobInstanceId, in.InputText)
		}
		return
	}
	if in.Flags.Has(events.CmdUnBlockInput) {
		if u := users.GetByUserId(in.UserId); u != nil {
			u.UnblockInput()
		}
	}
	_, err := usercommands.TryCommand(cmd, rest, in.UserId, in.Flags)
	require.NoError(t, err)
}

// companionRound is one round: the round counter advances, the NewRound
// listeners run (the engine's sweep, registered before IdleMobs, S22), then
// IdleMobs (the path walker), then the world settles.
func companionRound(t *testing.T) {
	t.Helper()
	round := util.IncrementRoundCount()
	evt := events.NewRound{RoundNumber: round}
	events.DoListeners(evt)
	IdleMobs(evt)
	pumpCompanions(t)
}

// rejoinWait is FollowRejoinRounds as the test binary reads it (Go defaults,
// not config.yaml).
func rejoinWait() int {
	return int(configs.GetBalanceConfig().FollowRejoinRounds)
}

// placeWolf puts the Wolf in roomId with no line and settles the world.
func placeWolf(t *testing.T, wolf *mobs.Mob, roomId int) {
	t.Helper()
	_, _, ok := actions.RelocateMobTo(wolf, rooms.LoadRoom(roomId))
	require.True(t, ok, "fixture: the Wolf moves to room %d", roomId)
	pumpCompanions(t)
}

const companionTrackRootCond = 9785

// rootWolf gives the Wolf a NoMovement condition: mob go refuses every step,
// so the route cannot bring it.
func rootWolf(t *testing.T, wolf *mobs.Mob) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		companionTrackRootCond: {ConditionId: companionTrackRootCond, Name: "Rooted", TriggerCount: 1,
			Flags: []conditions.Flag{conditions.NoMovement}},
	}))
	require.NoError(t, wolf.Character.AddCondition(companionTrackRootCond, false))
	require.True(t, wolf.Character.HasConditionFlag(conditions.NoMovement), "fixture: the Wolf is rooted")
}

// startWolfTrack starts the Wolf's catch-up toward the Owner and runs the
// route search it queued.
func startWolfTrack(t *testing.T, wolf *mobs.Mob) {
	t.Helper()
	follow.StartTrackForTest(follow.Who{UserId: 1}, wolf)
	pumpCompanions(t)
}

var wolfWho = follow.Who{MobInstanceId: 200}

func requireNoRoute(t *testing.T, wolf *mobs.Mob) {
	t.Helper()
	require.Zero(t, wolf.Path.Len(), "the record's route is cleared")
	require.Nil(t, wolf.Path.Current(), "the record's route is cleared")
}

// Spec 1.5 "Track": a companion the route can bring walks it, arrives before
// the wait with no run-off line, and the record ends.
func TestCompanionTrack_WalksBackBeforeTheWait(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	require.NoError(t, rooms.MoveToRoom(watcher.UserId, 3))
	placeWolf(t, wolf, 3)
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	startWolfTrack(t, wolf)
	require.True(t, follow.HasTrackForTest(wolfWho))
	require.Greater(t, wolf.Path.Len(), 0, "the route is queued")

	var told []string
	for i := range rejoinWait() - 1 {
		companionRound(t)
		if i == 0 {
			require.Equal(t, 2, wolf.Character.RoomId, "the first round walks one room of the route")
		}
		told = append(told, drainPlain(owner.UserId)...)
		told = append(told, drainPlain(watcher.UserId)...)
	}
	require.Equal(t, 1, wolf.Character.RoomId, "the Wolf walked back before the wait")
	require.False(t, follow.HasTrackForTest(wolfWho), "arriving ends the record")
	require.Zero(t, countContaining(told, "runs off suddenly."), "%v", told)
	require.Zero(t, countContaining(told, "finds its way back"), "%v", told)
}

// Spec 1.5 "Rejoin": a companion no route can bring (room 3 has no way back)
// is not moved one round before the wait and rejoins at it, with mob go's
// two lines and the Owner's own.
func TestCompanionTrack_RejoinsAtTheWait(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	require.NoError(t, rooms.MoveToRoom(watcher.UserId, 3))
	placeWolf(t, wolf, 3)
	rooms.LoadRoom(3).Exits = map[string]exit.RoomExit{}
	mapper.GetMapper(1, true)

	startWolfTrack(t, wolf)
	for range rejoinWait() - 1 {
		companionRound(t)
	}
	require.Equal(t, 3, wolf.Character.RoomId, "no rejoin one round before the wait")
	require.True(t, follow.HasTrackForTest(wolfWho))
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	companionRound(t)
	require.Equal(t, 1, wolf.Character.RoomId, "the rejoin at the wait")
	require.False(t, follow.HasTrackForTest(wolfWho), "the rejoin ends the record")
	requireNoRoute(t, wolf)
	ownerGot, watcherGot := drainPlain(owner.UserId), drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(watcherGot, "Wolf runs off suddenly."), "%v", watcherGot)
	require.Equal(t, 1, countContaining(ownerGot, "Wolf enters from nearby."), "%v", ownerGot)
	require.Equal(t, 1, countContaining(ownerGot, "Your Wolf finds its way back to you."), "%v", ownerGot)
}

// Spec 1.5: the rejoin waits while the companion is in a fight, and comes the
// round after the fight ends.
func TestCompanionTrack_WaitsOutAFight(t *testing.T) {
	_, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	for range rejoinWait() - 1 {
		companionRound(t)
	}
	wolf.Character.SetAggro(0, 99, characters.DefaultAttack)
	require.True(t, wolf.Character.IsInCombat(), "fixture: the Wolf is fighting")

	companionRound(t)
	require.Equal(t, 3, wolf.Character.RoomId, "no rejoin while it fights")
	require.True(t, follow.HasTrackForTest(wolfWho))

	wolf.Character.EndAggro()
	require.False(t, wolf.Character.IsInCombat(), "fixture: the fight ended")
	companionRound(t)
	require.Equal(t, 1, wolf.Character.RoomId, "the rejoin the round after its fight ends")
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Spec 1.5: a rooted companion is still rejoined (the relocation is not a
// walk, so the root does not hold it).
func TestCompanionTrack_ARootedCompanionIsStillRejoined(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	for range rejoinWait() - 1 {
		companionRound(t)
	}
	require.Equal(t, 3, wolf.Character.RoomId, "the root kept it from walking")
	drainPlain(owner.UserId)

	companionRound(t)
	require.Equal(t, 1, wolf.Character.RoomId, "a rooted companion is rejoined")
	require.Equal(t, 1, countContaining(drainPlain(owner.UserId), "Your Wolf finds its way back to you."))
}

// Spec 1.5 "Track": each owner move re-aims the route and never resets the
// start round, so an owner who keeps moving still sees the rejoin at the end
// of the wait. The start is called again after each move, as the owner's
// walk calls it (TestCompanionWalk_RejoinsAtTheWaitWhileTheOwnerWalks drives
// the same test by real walks). The Owner is stood in each room by hand,
// with no RoomChange: a MoveToRoom would carry the Wolf (spec 1.6).
func TestCompanionTrack_RejoinsAtTheWaitWhileTheOwnerMoves(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	start := util.GetRoundCount()
	startWolfTrack(t, wolf)
	require.Equal(t, start, follow.TrackStartForTest(wolfWho))

	wait := rejoinWait()
	for i := 1; i <= wait; i++ {
		dest := 2
		if i%2 == 0 {
			dest = 1
		}
		standOwnerIn(t, owner, dest)
		startWolfTrack(t, wolf)
		require.Equal(t, start, follow.TrackStartForTest(wolfWho), "move %d: a re-aim never resets the start round", i)
		companionRound(t)
		if i < wait {
			require.Equal(t, 3, wolf.Character.RoomId, "round %d: no rejoin before the wait", i)
		} else {
			require.Equal(t, dest, wolf.Character.RoomId, "the rejoin at the wait, in the Owner's room")
		}
	}
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Spec 4.2 F2: a rejoin steps nobody. The Owner's party member and `follow`
// follower, and the Wolf's own `follow` follower, stand with the Wolf; only
// the Wolf moves, by a RoomChange of cause other.
func TestCompanionRejoin_StepsNobody(t *testing.T) {
	member := users.NewTestUser(2, "mem", "Member", 9002)
	ownerFan := users.NewTestUser(3, "fan", "Fanwyn", 9003)
	wolfFan := users.NewTestUser(4, "wfan", "Wolfwyn", 9004)
	owner, wolf := companionTrackScene(t, member, ownerFan, wolfFan)
	party := parties.New(owner.UserId)
	require.NotNil(t, party)
	t.Cleanup(party.Disband)
	require.True(t, party.InvitePlayer(member.UserId))
	require.True(t, party.AcceptInvite(member.UserId))
	follow.StartFollowForTest(follow.Who{UserId: 1}, follow.Who{UserId: 3})
	follow.StartFollowForTest(wolfWho, follow.Who{UserId: 4})
	for _, u := range []*users.UserRecord{member, ownerFan, wolfFan} {
		require.NoError(t, rooms.MoveToRoom(u.UserId, 3))
	}
	placeWolf(t, wolf, 3)
	events.DrainAllQueuedEventsForTest()

	require.True(t, follow.RejoinCompanions(owner.UserId))
	require.Equal(t, 1, wolf.Character.RoomId, "the Wolf rejoined")
	changes := events.DrainQueuedByTypeForTest(events.RoomChange{}.Type())
	require.Len(t, changes, 1, "one RoomChange, the Wolf's")
	rc := changes[0].(events.RoomChange)
	require.Equal(t, 200, rc.MobInstanceId)
	require.Equal(t, events.CauseOther, rc.Cause)
	for _, e := range changes {
		events.DoListeners(e)
	}
	pumpCompanions(t)
	for _, u := range []*users.UserRecord{member, ownerFan, wolfFan} {
		require.Equal(t, 3, u.Character.RoomId, "%s stays", u.Character.Name)
		require.False(t, follow.HasPendingStepForTest(follow.Who{UserId: u.UserId}))
	}
}

// trackEndScene: the Wolf (rooted, so it stays away) in room 3, the Owner in
// room 1, a record that survives one round.
func trackEndScene(t *testing.T) (*users.UserRecord, *mobs.Mob) {
	t.Helper()
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	companionRound(t)
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: the record survives a round")
	require.True(t, wolf.Path.Len() > 0 || wolf.Path.Current() != nil, "fixture: a route is queued")
	return owner, wolf
}

// Spec 1.5 "The record ends", one test per end condition; each flips one
// condition after a round the record survived.
func TestCompanionTrack_EndsWhen_TheOwnerIsOffline(t *testing.T) {
	_, wolf := trackEndScene(t)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{})) // gone with no PlayerDespawn
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

func TestCompanionTrack_EndsWhen_TheOwnerIsDead(t *testing.T) {
	owner, wolf := trackEndScene(t)
	owner.Character.Life = life.NewMachine()
	require.NoError(t, owner.Character.Life.TransitionToDead(life.DeadData{}, state.TransitionReason{}))
	require.True(t, owner.Character.IsDead(), "fixture: the Owner is dead")
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

// A gone mob's path cannot be read through the registry, so this test checks
// the record only.
func TestCompanionTrack_EndsWhen_TheMobIsGone(t *testing.T) {
	_, wolf := trackEndScene(t)
	mobs.SetInstanceForTest(200, nil) // gone with no MobDeath
	t.Cleanup(func() { mobs.SetInstanceForTest(200, wolf) })
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
}

func TestCompanionTrack_EndsWhen_ItIsNoLongerACompanion(t *testing.T) {
	owner, wolf := trackEndScene(t)
	owner.Character.Companions = nil // dismissed; still charmed
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

func TestCompanionTrack_EndsWhen_TheBondedModuleDrivesIt(t *testing.T) {
	_, wolf := trackEndScene(t)
	companionai.SetBondedCheck(func(id int) bool { return id == 200 })
	companionai.SetDrivesCheck(func(int) bool { return true })
	t.Cleanup(func() {
		companionai.SetBondedCheck(nil)
		companionai.SetDrivesCheck(nil)
	})
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

func TestCompanionTrack_EndsWhen_ItIsWithItsOwner(t *testing.T) {
	owner, wolf := trackEndScene(t)
	require.NoError(t, rooms.MoveToRoom(owner.UserId, 3))
	pumpCompanions(t)
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

func TestCompanionTrack_EndsWhen_TheOwnerLeavesTheGame(t *testing.T) {
	owner, wolf := trackEndScene(t)
	events.DoListeners(events.PlayerDespawn{UserId: owner.UserId})
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

func TestCompanionTrack_EndsWhen_TheMobDies(t *testing.T) {
	_, wolf := trackEndScene(t)
	events.DoListeners(events.MobDeath{MobId: 10, InstanceId: 200, RoomId: 3})
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

// Spec 1.5 order: a companion still away with no route queued (a schedule
// can clear one, V64) has it queued again.
func TestCompanionTrack_ReroutesWhenItsRouteIsCleared(t *testing.T) {
	_, wolf := trackEndScene(t)
	wolf.Path.Clear()
	companionRound(t)
	require.True(t, follow.HasTrackForTest(wolfWho))
	require.Greater(t, wolf.Path.Len(), 0, "the route is queued again")
}

// Spec 1.5 "The record ends": HoldPosition holds it. The round sweep asks the
// hold once per record per round; a companion it holds loses its record and
// its route.
func TestCompanionTrack_EndsWhen_HoldPositionHoldsIt(t *testing.T) {
	_, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	calls, hold := 0, false
	companionai.SetHolder(func(userId, id int) bool {
		if userId == 1 && id == 200 {
			calls++
			return hold
		}
		return false
	})
	t.Cleanup(func() { companionai.SetHolder(nil) })

	companionRound(t)
	require.True(t, follow.HasTrackForTest(wolfWho), "an unheld record survives the round")
	require.Equal(t, 1, calls, "the sweep asks the hold once per record per round")

	hold = true
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho), "the hold ends the record")
	requireNoRoute(t, wolf)
}

// Spec 1.5: the bonded module's last resort brings every away companion the
// hold does not keep; a companion with a step pending is skipped (decisions
// table); an offline owner answers false.
func TestRejoinCompanions_BringsEveryAwayCompanionNotHeld(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	hound := &mobs.Mob{MobId: 10, InstanceId: 201, HomeRoomId: 1, Character: characters.Character{
		Name: "Hound", RoomId: 1, Health: 40, Conditions: conditions.New(), Cooldowns: map[string]int{},
	}}
	hound.Character.HealthMax.Value = 40
	hound.Character.Charmed = characters.NewCharm(1, -1, "")
	mobs.SetInstanceForTest(201, hound)
	t.Cleanup(func() { mobs.SetInstanceForTest(201, nil) })
	rooms.LoadRoom(1).AddMob(201)
	owner.Character.Companions = append(owner.Character.Companions,
		characters.CompanionInfo{InstanceId: 201, Name: "Hound", MobId: 10})
	placeWolf(t, wolf, 3)
	placeWolf(t, hound, 3)
	companionai.SetHolder(func(userId, id int) bool { return userId == 1 && id == 201 })
	t.Cleanup(func() { companionai.SetHolder(nil) })

	require.True(t, follow.RejoinCompanions(owner.UserId))
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "the unheld companion rejoins")
	require.Equal(t, 3, hound.Character.RoomId, "the held companion stays")

	placeWolf(t, wolf, 3)
	follow.SetPendingForTest(wolfWho, util.GetRoundCount())
	require.True(t, follow.RejoinCompanions(owner.UserId))
	require.Equal(t, 3, wolf.Character.RoomId, "a companion with a step pending is skipped")

	require.False(t, follow.RejoinCompanions(99), "an offline owner")
}

// Decisions table: RejoinCompanions checks the pending step before it asks
// HoldPosition, as the carry and trackAwayCompanions do, so a companion it
// skips for its step is never asked the hold (one order for every start).
func TestRejoinCompanions_APendingCompanionIsNotAskedTheHold(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	calls := 0
	companionai.SetHolder(func(int, int) bool { calls++; return false })
	t.Cleanup(func() { companionai.SetHolder(nil) })
	follow.SetPendingForTest(wolfWho, util.GetRoundCount())

	require.True(t, follow.RejoinCompanions(owner.UserId))
	require.Equal(t, 3, wolf.Character.RoomId, "a companion with a step pending is skipped")
	require.Zero(t, calls, "the hold was asked for a companion skipped for its step")
}

// ─── The sweep starts a catch-up (F2c, spec 4.2 answer 13) ──────────────────

// Spec 1.2 and 1.5: a swept companion's catch-up starts at the sweep, from
// the sweep round, with its route aimed at its owner, before any round runs
// and with no move of its owner.
func TestCompanionSweep_StartsACatchUpAtTheSweepRound(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	swept := util.GetRoundCount()

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "fixture: the Wolf was swept")
	require.Equal(t, 1, owner.Character.RoomId, "fixture: the Owner did not move")
	require.True(t, follow.HasTrackForTest(wolfWho), "the sweep starts a catch-up")
	require.Equal(t, swept, follow.TrackStartForTest(wolfWho), "from the sweep round")
	require.Equal(t, []string{mobs.PathtoCommand(true, "1")}, queuedMobInputs(200), "its route to the Owner is queued")
}

// Spec 1.2: only a sweep resets a record's start round. A record begun at
// round R that has run k rounds starts again at R+k when the Wolf is swept.
func TestCompanionSweep_ResetsAnExistingRecordsStartRound(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 2)
	start := util.GetRoundCount()
	startWolfTrack(t, wolf)
	k := rejoinWait() / 2
	require.GreaterOrEqual(t, k, 1, "fixture: a round can pass before the wait")
	for range k {
		companionRound(t)
	}
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: the record stands")
	require.Equal(t, start, follow.TrackStartForTest(wolfWho), "fixture: the rounds kept the start round")

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "fixture: the Wolf was swept")
	require.True(t, follow.HasTrackForTest(wolfWho))
	require.Equal(t, start+uint64(k), follow.TrackStartForTest(wolfWho), "the sweep resets the start round")
}

// Spec 4.2 answer 13: a swept companion walks its route back to its owner,
// who never moves, before the wait, with no rejoin line, and the record ends.
func TestCompanionSweep_WalksBackWithoutAnOwnerMove(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	require.NoError(t, rooms.MoveToRoom(watcher.UserId, 3))
	pumpCompanions(t)
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "fixture: the Wolf was swept")
	var told []string
	for range rejoinWait() - 1 {
		companionRound(t)
		told = append(told, drainPlain(owner.UserId)...)
		told = append(told, drainPlain(watcher.UserId)...)
	}
	require.Equal(t, 1, owner.Character.RoomId, "fixture: the Owner never moved")
	require.Equal(t, 1, wolf.Character.RoomId, "the Wolf walked back before the wait")
	require.False(t, follow.HasTrackForTest(wolfWho), "arriving ends the record")
	require.Zero(t, countContaining(told, "runs off suddenly."), "%v", told)
	require.Zero(t, countContaining(told, "finds its way back"), "%v", told)
}

// Spec 4.2 answer 13: a swept companion the route cannot bring is rejoined at
// the wait, counted from the sweep, while its owner is still fighting.
func TestCompanionSweep_RejoinsMidFightAtTheWait(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	rat := newTrackMob(t, 202, "Rat", 1)
	require.True(t, targeting.Commit(owner.Character, state.ActorRef{MobInstanceId: 202}, targeting.ReasonAttack))
	require.True(t, targeting.Commit(&rat.Character, state.ActorRef{UserId: 1}, targeting.ReasonAttack))
	require.True(t, owner.Character.IsInCombat(), "fixture: the Owner fights the Rat")
	events.DrainAllQueuedEventsForTest()

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "fixture: the Wolf was swept")
	for range rejoinWait() - 1 {
		companionRound(t)
	}
	require.Equal(t, 3, wolf.Character.RoomId, "no rejoin one round before the wait")
	require.True(t, follow.HasTrackForTest(wolfWho))
	drainPlain(owner.UserId)

	companionRound(t)
	require.True(t, owner.Character.IsInCombat(), "fixture: the Owner is still fighting")
	require.Equal(t, 1, wolf.Character.RoomId, "the rejoin at the wait; the Owner's fight does not hold it")
	require.False(t, follow.HasTrackForTest(wolfWho), "the rejoin ends the record")
	got := drainPlain(owner.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf enters from nearby."), "%v", got)
	require.Equal(t, 1, countContaining(got, "Your Wolf finds its way back to you."), "%v", got)
}

// Decisions table: the sweep drops the companion's pending step, so its
// catch-up starts at once. The exit that step queued still runs: here the
// Owner walks west from room 2 to 1 and the Wolf is swept to room 3, whose
// west exit leads to room 2, so the stale "west" walks the Wolf one room
// that is not its Owner's. The record survives that walk, and the Wolf ends
// with its Owner.
func TestCompanionSweep_APendingStepIsDroppedAndTheRecordSurvives(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerTypes(t, owner, "east")
	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "fixture: the Wolf walked in after its Owner")

	ownerTypes(t, owner, "west")
	require.Equal(t, 1, owner.Character.RoomId, "fixture: the Owner walked back")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "premise: the Wolf's step is queued")

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "fixture: the Wolf was swept")
	require.False(t, follow.HasPendingStepForTest(wolfWho), "the sweep dropped the pending step")
	require.True(t, follow.HasTrackForTest(wolfWho), "a catch-up record at once")

	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "premise: the stale \"west\" walked the Wolf one room, not to its Owner")
	require.True(t, follow.HasTrackForTest(wolfWho), "the record survives the stale walk")
	for i := 0; i < rejoinWait()-1 && wolf.Character.RoomId != owner.Character.RoomId; i++ {
		companionRound(t)
	}
	require.Equal(t, owner.Character.RoomId, wolf.Character.RoomId, "the Wolf ends with its Owner")
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho), "with its Owner, the record ends")
}

// Decisions table: a Companions entry whose live mob is no longer charmed to
// the Owner is still moved, as the sweep always moved it, and gets no record.
func TestCompanionSweep_AStaleCompanionEntryIsMovedButGetsNoRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	wolf.Character.Charmed = nil

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "the stale entry's mob is moved")
	require.False(t, follow.HasTrackForTest(wolfWho), "no record")
	require.Empty(t, queuedMobInputs(200), "no route")
}

// Spec 1.5: a companion HoldPosition holds gets no record at any start, the
// sweep's included.
func TestCompanionSweep_AHeldCompanionGetsNoRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	companionai.SetHolder(func(userId, id int) bool { return userId == 1 && id == 200 })
	t.Cleanup(func() { companionai.SetHolder(nil) })

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "the held companion is moved")
	require.False(t, follow.HasTrackForTest(wolfWho), "no record")
	require.Empty(t, queuedMobInputs(200), "no route")
	requireNoRoute(t, wolf)
}

// Spec 1.5: a bonded companion its module drives gets no engine record
// (startTrack's exemption), the sweep's included.
func TestCompanionSweep_ADrivenBondedCompanionGetsNoRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	companionai.SetBondedCheck(func(id int) bool { return id == 200 })
	companionai.SetDrivesCheck(func(int) bool { return true })
	t.Cleanup(func() {
		companionai.SetBondedCheck(nil)
		companionai.SetDrivesCheck(nil)
	})

	PushCompanionsToRoom(owner, 3)
	require.Equal(t, 3, wolf.Character.RoomId, "the driven bonded companion is moved")
	require.False(t, follow.HasTrackForTest(wolfWho), "no record")
	require.Empty(t, queuedMobInputs(200), "no route")
}

// ─── Companions on the engine: the walk, the flee and the carry (F2b) ───────

// ownerTypes has the Owner type dir and runs only the RoomChanges that
// raised, so every step the engine queued is still queued.
func ownerTypes(t *testing.T, owner *users.UserRecord, dir string) {
	t.Helper()
	_, err := usercommands.TryCommand(dir, "", owner.UserId, events.CmdTyped)
	require.NoError(t, err)
	runRoomChangesOnly()
}

// ownerWalks has the Owner type dir and runs the world until it settles.
func ownerWalks(t *testing.T, owner *users.UserRecord, dir string) {
	t.Helper()
	ownerTypes(t, owner, dir)
	pumpCompanions(t)
}

// runRoomChangesOnly runs every queued RoomChange through the registered
// listeners, once, and leaves every other event queued.
func runRoomChangesOnly() {
	for _, e := range events.DrainQueuedByTypeForTest(events.RoomChange{}.Type()) {
		events.DoListeners(e)
	}
}

// queuedMobInputs is the text of every input queued for mob mobId, read
// without consuming any: every queued input goes back in its order.
func queuedMobInputs(mobId int) []string {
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

// standOwnerIn stands the Owner in roomId by hand. It raises no RoomChange,
// so the engine neither steps nor carries anyone.
func standOwnerIn(t *testing.T, owner *users.UserRecord, roomId int) {
	t.Helper()
	rooms.LoadRoom(owner.Character.RoomId).RemovePlayer(owner.UserId)
	rooms.LoadRoom(roomId).AddPlayer(owner.UserId)
	owner.Character.RoomId = roomId
}

// newTrackMob adds a plain mob in roomId, gone at cleanup.
func newTrackMob(t *testing.T, id int, name string, roomId int) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{MobId: 10, InstanceId: id, HomeRoomId: roomId, Character: characters.Character{
		Name: name, RoomId: roomId, Health: 40, Conditions: conditions.New(), Cooldowns: map[string]int{},
	}}
	m.Character.HealthMax.Value = 40
	m.Character.StaminaMax.Value = 20
	m.Character.Stamina = 20
	mobs.SetInstanceForTest(id, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
	rooms.LoadRoom(roomId).AddMob(id)
	return m
}

// addHound makes the Hound (201) a second companion of the Owner, standing
// in roomId: in its Companions and charmed to it.
func addHound(t *testing.T, owner *users.UserRecord, roomId int) *mobs.Mob {
	t.Helper()
	hound := newTrackMob(t, 201, "Hound", roomId)
	hound.Character.Charmed = characters.NewCharm(owner.UserId, -1, "")
	owner.Character.Companions = append(owner.Character.Companions,
		characters.CompanionInfo{InstanceId: 201, Name: "Hound", MobId: 10})
	events.DrainAllQueuedEventsForTest()
	return hound
}

// requireWolfOnlyIn: the Wolf stands in room want, listed there once and in
// no other room of the scene.
func requireWolfOnlyIn(t *testing.T, wolf *mobs.Mob, want int) {
	t.Helper()
	require.Equal(t, want, wolf.Character.RoomId)
	for _, id := range []int{1, 2, 3} {
		r := rooms.LoadRoom(id)
		if r == nil {
			continue
		}
		n := 0
		for _, mid := range r.GetMobs() {
			if mid == wolf.InstanceId {
				n++
			}
		}
		if id == want {
			require.Equal(t, 1, n, "room %d lists the Wolf once", id)
		} else {
			require.Zero(t, n, "room %d does not list the Wolf", id)
		}
	}
}

func hasWolfRoute(wolf *mobs.Mob) bool {
	return wolf.Path.Len() > 0 || wolf.Path.Current() != nil
}

// Spec 1.3 steps 8 and 9: the Wolf walks in after its owner through the same
// exit, with mob go's own leave and arrive lines, and the transport's
// "rejoins you" is gone from a walk.
func TestCompanionWalk_WalksInAfterItsOwner(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)

	ownerTypes(t, owner, "east")
	require.Equal(t, 2, owner.Character.RoomId, "fixture: the Owner walked")
	require.Equal(t, []string{"go east"}, queuedMobInputs(200), "one step, from the engine")
	require.True(t, follow.HasPendingStepForTest(wolfWho))
	pumpCompanions(t)

	requireWolfOnlyIn(t, wolf, 2)
	require.False(t, follow.HasPendingStepForTest(wolfWho), "the arrival cleared the step")
	require.False(t, follow.HasTrackForTest(wolfWho), "with its owner: no catch-up")
	require.Empty(t, queuedMobInputs(200), "every queue drained")
	left, arrived := drainPlain(watcher.UserId), drainPlain(owner.UserId)
	// The text relocate_mob.go builds, tag-stripped as drainPlain strips it.
	require.Equal(t, 1, countContaining(left, plainText("Wolf leaves "+exit.DeparturePhrase("east")+".")), "%v", left)
	require.Equal(t, 1, countContaining(arrived, plainText("Wolf "+exit.EntryPhrase("west", false)+".")), "%v", arrived)
	require.Zero(t, countContaining(arrived, "rejoins you"), "%v", arrived)
	require.Zero(t, countContaining(left, "follows Owner"), "a walk is not a carry: %v", left)
}

// Spec 1.3 step 6 (was _MovesCompanionAndClearsAggro): a companion steps in a
// fight, and on arrival its aggro on a foe left behind ends.
func TestCompanionWalk_AFightingCompanionWalksAndDropsItsFoe(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rat := newTrackMob(t, 202, "Rat", 1)
	require.True(t, targeting.Commit(&wolf.Character, state.ActorRef{MobInstanceId: 202}, targeting.ReasonAttack))
	require.True(t, wolf.Character.IsInCombat(), "fixture: the Wolf fights the Rat")
	events.DrainAllQueuedEventsForTest()

	ownerWalks(t, owner, "east")
	require.Equal(t, 2, wolf.Character.RoomId, "a fighting companion walks")
	require.Equal(t, 1, rat.Character.RoomId, "fixture: the Rat stayed")
	require.False(t, wolf.Character.IsInCombat(), "its aggro on the Rat left behind ended")
}

const companionSleepCond = 9786

// Spec 1.3 step 6: a sleeping companion walks with its owner (mob go neither
// refuses nor wakes a sleeper, V63), so no catch-up starts.
func TestCompanionWalk_ASleepingCompanionWalks(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		companionSleepCond: {ConditionId: companionSleepCond, Name: "Sleeping", TriggerCount: 1000000,
			Flags: []conditions.Flag{conditions.Sleeping, conditions.CancelOnAction, conditions.CancelOnDamage}},
	}))
	require.NoError(t, wolf.Character.AddCondition(companionSleepCond, false))
	require.True(t, wolf.Character.HasConditionFlag(conditions.Sleeping), "fixture: the Wolf sleeps")

	ownerWalks(t, owner, "east")
	require.Equal(t, 2, wolf.Character.RoomId, "a sleeping companion walks")
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Spec 1.3 step 6 and 1.5 (was _HoldKeepsOnlyTheHeldCompanion): the held
// companion gets no step and no record; its unheld sibling walks. The hold is
// asked once per companion for the walk (decisions table).
func TestCompanionWalk_AHeldCompanionStaysWithNoRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	hound := addHound(t, owner, 1)
	calls := map[int]int{}
	companionai.SetHolder(func(userId, id int) bool {
		calls[id]++
		return userId == 1 && id == 200
	})
	t.Cleanup(func() { companionai.SetHolder(nil) })

	ownerWalks(t, owner, "east")
	require.Equal(t, 1, wolf.Character.RoomId, "the held companion stays")
	require.False(t, follow.HasPendingStepForTest(wolfWho), "no step")
	require.False(t, follow.HasTrackForTest(wolfWho), "no record")
	require.Equal(t, 2, hound.Character.RoomId, "its unheld sibling walks")
	require.Equal(t, map[int]int{200: 1, 201: 1}, calls, "the hold is asked once per companion for the walk")
}

// Spec 4.2 F2: the engine still walks a bonded companion its module drives,
// but when that step is refused the return is the module's: no record.
func TestCompanionWalk_ADrivenBondedCompanionsRefusedStepGetsNoRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	companionai.SetBondedCheck(func(id int) bool { return id == 200 })
	companionai.SetDrivesCheck(func(int) bool { return true })
	t.Cleanup(func() {
		companionai.SetBondedCheck(nil)
		companionai.SetDrivesCheck(nil)
	})

	ownerTypes(t, owner, "east")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "the engine walks it with its owner")
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "fixture: the root refused its step")
	require.False(t, follow.HasPendingStepForTest(wolfWho))
	require.False(t, follow.HasTrackForTest(wolfWho), "no engine record for a driven bonded companion")
}

// Spec 1.5 "Track", by real walks: each walk re-aims the route and never
// resets the start round, so an owner who walks every round still sees the
// rejoin at the end of the wait.
func TestCompanionWalk_RejoinsAtTheWaitWhileTheOwnerWalks(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	start := util.GetRoundCount()
	ownerWalks(t, owner, "east")
	require.True(t, follow.HasTrackForTest(wolfWho), "the walk started a catch-up")
	require.Equal(t, start, follow.TrackStartForTest(wolfWho))

	wait := rejoinWait()
	dirs := []string{"west", "east"}
	for i := 1; i <= wait; i++ {
		companionRound(t)
		if i == wait {
			break
		}
		require.Equal(t, 3, wolf.Character.RoomId, "round %d: no rejoin before the wait", i)
		ownerWalks(t, owner, dirs[(i-1)%2])
		require.True(t, follow.HasTrackForTest(wolfWho))
		require.Equal(t, start, follow.TrackStartForTest(wolfWho), "walk %d: a re-aim never resets the start round", i)
	}
	require.Equal(t, owner.Character.RoomId, wolf.Character.RoomId, "the rejoin at the wait, in the Owner's room")
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Spec 1.5: a walk into the room of a tracking companion ends the record and
// its route at once, before any round.
func TestCompanionWalk_TheOwnerWalkingIntoItsTrackingCompanionEndsTheRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 2)
	startWolfTrack(t, wolf)
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: a record")
	require.True(t, hasWolfRoute(wolf), "fixture: a route is queued")

	ownerWalks(t, owner, "east")
	require.False(t, follow.HasTrackForTest(wolfWho), "the walk ended the record")
	requireNoRoute(t, wolf)
}

// Spec 1.5: no route on top of a pending step. The Owner walks twice before
// the Wolf's first step runs: the second walk starts no record; the step
// lands one room behind, and that landing starts it.
func TestCompanionWalk_AFastSecondWalkStartsNoRecordWhileTheStepIsPending(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerTypes(t, owner, "east")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "premise: the Wolf's step is queued")

	ownerTypes(t, owner, "east")
	require.Equal(t, 3, owner.Character.RoomId, "fixture: the Owner walked on")
	require.False(t, follow.HasTrackForTest(wolfWho), "no record while its step is pending")
	require.Equal(t, []string{"go east"}, queuedMobInputs(200), "still the one step, no route on top of it")

	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "its step landed one room behind")
	require.True(t, follow.HasTrackForTest(wolfWho), "landing behind its owner started the record")
}

// Decisions table: a companion whose step lands in a room its owner has
// already left starts a catch-up at once, from the round it landed, and walks
// on to its owner with no rejoin.
func TestCompanionWalk_AStepThatLandsBehindItsOwnerStartsACatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerTypes(t, owner, "east")
	ownerTypes(t, owner, "east")
	require.Equal(t, 1, wolf.Character.RoomId, "premise: the Wolf's step has not run")
	landed := util.IncrementRoundCount() // the step runs a round after the walks
	drainPlain(owner.UserId)

	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId)
	require.True(t, follow.HasTrackForTest(wolfWho))
	require.Equal(t, landed, follow.TrackStartForTest(wolfWho), "the record starts at the landing")
	require.True(t, hasWolfRoute(wolf), "the route is aimed at its owner")

	for i := 0; i < rejoinWait()-1 && wolf.Character.RoomId != 3; i++ {
		companionRound(t)
	}
	require.Equal(t, 3, wolf.Character.RoomId, "it walked to its owner before the wait")
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho), "with its owner, the record ends")
	got := drainPlain(owner.UserId)
	require.Zero(t, countContaining(got, "finds its way back"), "%v", got)
	require.Zero(t, countContaining(got, "rejoins you"), "%v", got)
}

// Decisions table: a tracking companion the engine steps with its owner has
// its route cleared at dispatch and keeps its record; landing beside its
// owner ends the record, and no route turns it back.
func TestCompanionWalk_ATrackingCompanionSteppedWithItsOwnerKeepsItsRecord(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	placeWolf(t, wolf, 1) // back beside its owner before any round saw it
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: the record stands")
	require.True(t, hasWolfRoute(wolf), "fixture: its route is still queued")

	ownerTypes(t, owner, "east")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "the engine stepped it with its owner")
	require.True(t, follow.HasTrackForTest(wolfWho), "the record is kept at dispatch")
	requireNoRoute(t, wolf)

	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId)
	require.False(t, follow.HasTrackForTest(wolfWho), "landing beside its owner ended the record")
	companionRound(t)
	require.Equal(t, 2, wolf.Character.RoomId, "no route turns it back")
}

// Spec 1.5 "A step that does not land": a Wolf too tired to pay the step is
// refused, and a record starts that round with its route queued, the Owner
// standing still. Rested, it walks the route.
func TestCompanionWalk_ARefusedStepStartsACatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	// A steep room 2, so one step costs whole stamina points: a plain step
	// costs a fraction the carry banks, which a mover at 0 can still take
	// (usercommands/follow_engine_test.go's scree, for the same reason).
	const steep = "companiontestscree"
	biomes := map[string]*rooms.BiomeInfo{steep: {BiomeId: steep, Name: "Scree", Symbol: ".", MovementCost: 2.5}}
	if d, ok := rooms.GetBiome("default"); ok {
		biomes["default"] = d
	}
	t.Cleanup(rooms.SeedBiomesForTest(biomes))
	rooms.LoadRoom(2).Biome = steep
	wolf.Character.Stamina = 0

	ownerTypes(t, owner, "east")
	refused := util.GetRoundCount()
	require.True(t, follow.HasPendingStepForTest(wolfWho), "premise: the step was dispatched")
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "fixture: too tired to step")
	require.False(t, follow.HasPendingStepForTest(wolfWho), "premise: mob go refused the step")
	require.True(t, follow.HasTrackForTest(wolfWho), "a refused step starts a catch-up")
	require.Equal(t, refused, follow.TrackStartForTest(wolfWho), "from the round it was refused")
	require.True(t, hasWolfRoute(wolf), "with its route queued")

	wolf.Character.Stamina = wolf.Character.StaminaMax.Value
	for i := 0; i < rejoinWait()-1 && wolf.Character.RoomId != 2; i++ {
		companionRound(t)
	}
	require.Equal(t, 2, wolf.Character.RoomId, "rested, it walks the route to its owner")
	companionRound(t)
	require.False(t, follow.HasTrackForTest(wolfWho))
}

// Spec 1.5 "When it starts": a companion away when its owner walks starts a
// catch-up; the walk itself moves it nowhere (no carry).
func TestCompanionWalk_AnAwayCompanionStartsACatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	start := util.GetRoundCount()
	drainPlain(owner.UserId)

	ownerWalks(t, owner, "east")
	require.Equal(t, 3, wolf.Character.RoomId, "the walk moves it nowhere")
	require.True(t, follow.HasTrackForTest(wolfWho), "a catch-up record")
	require.Equal(t, start, follow.TrackStartForTest(wolfWho))
	require.True(t, hasWolfRoute(wolf), "its route is queued")
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"), "no carry")
}

// Spec 1.5 and the decisions table: a held companion away from both rooms
// gets no record and no route, and the hold is asked once, by
// trackAwayCompanions, on a walk and on a flee with no exit.
func TestCompanionWalk_AHeldAwayCompanionGetsNoRecord(t *testing.T) {
	t.Run("walk", func(t *testing.T) {
		owner, wolf := companionTrackScene(t)
		placeWolf(t, wolf, 3)
		calls := 0
		companionai.SetHolder(func(int, int) bool { calls++; return true })
		t.Cleanup(func() { companionai.SetHolder(nil) })

		ownerWalks(t, owner, "east")
		require.Equal(t, 2, owner.Character.RoomId, "fixture: the Owner walked")
		require.Equal(t, 3, wolf.Character.RoomId, "the held companion stays")
		require.False(t, follow.HasTrackForTest(wolfWho), "no record")
		requireNoRoute(t, wolf)
		require.Equal(t, 1, calls, "the hold is asked once")
	})
	t.Run("flee with no exit", func(t *testing.T) {
		owner, wolf := companionTrackScene(t)
		calls := 0
		companionai.SetHolder(func(int, int) bool { calls++; return true })
		t.Cleanup(func() { companionai.SetHolder(nil) })

		require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 3, events.CauseFlee))
		pumpCompanions(t)
		require.Equal(t, 1, wolf.Character.RoomId, "the held companion stays")
		require.False(t, follow.HasTrackForTest(wolfWho), "no record")
		requireNoRoute(t, wolf)
		require.Equal(t, 1, calls, "the hold is asked once")
	})
}

// Answers 10 and 11 (rewrite of F2a's
// TestCompanionTransport_AnUnheldFightingCompanionFleesOnce): an unheld
// companion in a fight flees with its owner by the engine's flee step,
// exactly one room, listed once, its step cleared and its foe left behind
// dropped.
func TestCompanionWalk_AnUnheldFightingCompanionFleesOnce(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	wolf.Character.SetAggro(0, 99, characters.DefaultAttack)
	require.True(t, wolf.Character.IsInCombat(), "fixture: the Wolf is fighting")

	require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 2, events.CauseFlee))
	runRoomChangesOnly()
	require.Equal(t, 1, wolf.Character.RoomId, "nothing carried it inside the move")
	require.Equal(t, []string{"go east"}, queuedMobInputs(200), "the engine's flee step, once")
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 2)
	require.False(t, follow.HasPendingStepForTest(wolfWho))
	require.False(t, follow.HasTrackForTest(wolfWho))
	require.False(t, wolf.Character.IsInCombat(), "its aggro on the foe left behind ended")
}

// Answer 10: a companion elsewhere when its owner flees gets a catch-up
// record, not a carry.
func TestCompanionFlee_ACompanionElsewhereStartsACatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 2, events.CauseFlee))
	pumpCompanions(t)
	require.Equal(t, 3, wolf.Character.RoomId, "not carried")
	require.True(t, follow.HasTrackForTest(wolfWho), "a catch-up record")
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"))
}

// Spec 1.6: "The 1.6 carry branch never runs for a flee." A flee into a room
// no exit reaches steps no one and carries no one; the companion it could
// not step starts a catch-up.
func TestCompanionFlee_AFleeWithNoExitStartsCatchUpsAndCarriesNothing(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 3, events.CauseFlee))
	runRoomChangesOnly()
	require.Equal(t, 1, wolf.Character.RoomId, "no carry")
	require.False(t, follow.HasPendingStepForTest(wolfWho), "no step: no exit leads there")
	require.True(t, follow.HasTrackForTest(wolfWho), "a catch-up record")
	pumpCompanions(t)
	require.True(t, hasWolfRoute(wolf), "its route is queued")
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"))
}

// Spec 1.6: a walk no exit explains (a player's walk is a carry when
// FollowExitTo finds no exit) carries the Wolf with today's lines.
func TestCompanionCarry_AWalkWithNoExitCarries(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	drainPlain(watcher.UserId)

	require.NoError(t, rooms.MoveToRoomBy(owner.UserId, 3, events.CauseWalk))
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 3)
	require.Equal(t, 1, countContaining(drainPlain(watcher.UserId), "Wolf follows Owner."))
	require.Equal(t, 1, countContaining(drainPlain(owner.UserId), "Your Wolf rejoins you."))
}

// Answer 2: a move that is not a walk brings every live companion at once,
// from any room, with today's two lines; its aggro on a foe left behind ends.
func TestCompanionCarry_ComesAtOnceWithTodaysLines(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	hound := addHound(t, owner, 3)
	wolf.Character.SetAggro(0, 99, characters.DefaultAttack)
	drainPlain(watcher.UserId)
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 2)
	require.Equal(t, 2, hound.Character.RoomId, "a companion in another room comes too")
	require.False(t, follow.HasPendingStepForTest(wolfWho), "a carry, not a step")
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf follows Owner."), "%v", got)
	require.Zero(t, countContaining(got, "Wolf leaves"), "a carry prints no walk line: %v", got)
	ownerGot := drainPlain(owner.UserId)
	require.Equal(t, 1, countContaining(ownerGot, "Your Wolf rejoins you."), "%v", ownerGot)
	require.Equal(t, 1, countContaining(ownerGot, "Your Hound rejoins you."), "%v", ownerGot)
	require.Zero(t, countContaining(ownerGot, "follows Owner"), "the Owner reads the owner line, not the room's")
	require.False(t, wolf.Character.IsInCombat(), "its aggro on the foe left behind ended")
}

// F2a review, for the carry: the move's aggro clear turns Brannoc from the
// Wolf onto the Hound and tells him so. He reads the Wolf follow first, as
// the carry's line is sent before the move.
func TestCompanionCarry_TheFollowLineComesBeforeARetargetNotice(t *testing.T) {
	owner, brannoc, wolf, _ := sweepFightScene(t)
	t.Cleanup(follow.ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	follow.RegisterListeners()

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "fixture: the Wolf was carried")

	got := drainPlain(brannoc.UserId)
	follows, turned := -1, -1
	for i, line := range got {
		if strings.Contains(line, "Wolf follows Owner.") {
			follows = i
		}
		if strings.Contains(line, "You turn your attention to Hound!") {
			turned = i
		}
	}
	require.GreaterOrEqual(t, follows, 0, "Brannoc reads the follow line: %v", got)
	require.GreaterOrEqual(t, turned, 0, "Brannoc reads the retarget notice: %v", got)
	require.Less(t, follows, turned, "the follow line comes first: %v", got)
}

// Was _SameRoom: a move whose RoomChange names the same room carries nothing.
func TestCompanionCarry_ASameRoomMoveCarriesNothing(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 1))
	changes := events.DrainQueuedByTypeForTest(events.RoomChange{}.Type())
	require.Len(t, changes, 1, "premise: the move raised its RoomChange")
	rc := changes[0].(events.RoomChange)
	require.Equal(t, rc.FromRoomId, rc.ToRoomId, "premise: from and to are the same room")
	for _, e := range changes {
		events.DoListeners(e)
	}
	pumpCompanions(t)
	require.Equal(t, 3, wolf.Character.RoomId, "no move for no room change")
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"))
}

// Was _NilOwner: a RoomChange for an owner no longer online carries nothing
// and does not panic.
func TestCompanionCarry_AnOfflineOwnerCarriesNothing(t *testing.T) {
	_, wolf := companionTrackScene(t)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{}))

	require.NotPanics(t, func() {
		events.DoListeners(events.RoomChange{UserId: 1, FromRoomId: 1, ToRoomId: 2, Cause: events.CauseOther})
	})
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "no move for a missing owner")
}

// Spec 1.6: the carry moves every live companion HoldPosition does not hold;
// the held one stays, asked once.
func TestCompanionCarry_AHeldCompanionStays(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	hound := addHound(t, owner, 1)
	calls := map[int]int{}
	companionai.SetHolder(func(userId, id int) bool {
		calls[id]++
		return userId == 1 && id == 200
	})
	t.Cleanup(func() { companionai.SetHolder(nil) })
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "the held companion stays")
	require.Equal(t, 2, hound.Character.RoomId, "the unheld one comes")
	ownerGot := drainPlain(owner.UserId)
	require.Zero(t, countContaining(ownerGot, "Your Wolf rejoins you."), "%v", ownerGot)
	require.Equal(t, 1, countContaining(ownerGot, "Your Hound rejoins you."), "%v", ownerGot)
	require.Equal(t, map[int]int{200: 1, 201: 1}, calls, "the hold is asked once per companion")
}

// Was _AlreadyInDest: a companion already in the new room is not moved a
// second time and no "rejoins you" is read.
func TestCompanionCarry_AlreadyThereMovesNothing(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 2)
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 2)
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"))
}

// Was _StaleCompanionEntry: a companion record whose mob no longer exists is
// skipped silently, and the live companion still comes.
func TestCompanionCarry_AStaleCompanionEntryIsSkipped(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	owner.Character.Companions = append([]characters.CompanionInfo{{InstanceId: 999, Name: "Ghost", MobId: 10}},
		owner.Character.Companions...)

	require.NotPanics(t, func() {
		require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
		pumpCompanions(t)
	})
	require.Equal(t, 2, wolf.Character.RoomId, "the live companion still comes")
}

// Spec 1.5: a carried companion's catch-up ends, with its route.
func TestCompanionCarry_EndsAnyCatchUp(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: a record")

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "a rooted companion is carried: the carry is not a walk")
	require.False(t, follow.HasTrackForTest(wolfWho))
	requireNoRoute(t, wolf)
}

// idleRoundNoPump is a round whose queues are left unrun: the round counter
// advances, the NewRound listeners run, then IdleMobs, so a path step the
// walker issued is still queued.
func idleRoundNoPump() {
	round := util.IncrementRoundCount()
	evt := events.NewRound{RoundNumber: round}
	events.DoListeners(evt)
	IdleMobs(evt)
}

// requireWithItsOwnerAfterTheWait runs rejoinWait()+2 rounds and requires the
// Wolf beside its Owner, with no record and no route.
func requireWithItsOwnerAfterTheWait(t *testing.T, owner *users.UserRecord, wolf *mobs.Mob) {
	t.Helper()
	for range rejoinWait() + 2 {
		companionRound(t)
	}
	requireWolfOnlyIn(t, wolf, owner.Character.RoomId)
	require.False(t, follow.HasTrackForTest(wolfWho), "with its owner, no record")
	requireNoRoute(t, wolf)
}

// Spec 1.5 "When it starts" (skeptics A-001): the route search a catch-up
// queued cannot be cancelled. Here it runs after the carry put the Wolf
// beside its owner and ended its record, and sets a route back to the room
// the Owner left. The Wolf's first step of it, walked with no record, starts
// a catch-up that brings it back.
func TestCompanionCarry_AStaleQueuedRouteDoesNotLeadItAway(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	follow.StartTrackForTest(follow.Who{UserId: 1}, wolf)
	queued := queuedMobInputs(200)
	require.Len(t, queued, 1, "premise: the route search is queued")
	require.True(t, strings.HasPrefix(queued[0], "pathto"), "premise: %v", queued)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	runRoomChangesOnly()
	require.Equal(t, 2, wolf.Character.RoomId, "premise: the carry brought the Wolf")
	require.False(t, follow.HasTrackForTest(wolfWho), "premise: the carry ended the record")
	pumpCompanions(t)
	require.True(t, hasWolfRoute(wolf), "premise: the stale search set a route back to room 1")

	requireWithItsOwnerAfterTheWait(t, owner, wolf)
}

// Skeptics A-001, the queued exit: the path walker queued the Wolf's next
// step; the carry then brings it to its owner and ends its record, and the
// queued exit walks it one room away. That walk, with no record, starts a
// catch-up that brings it back.
func TestCompanionCarry_AStaleQueuedStepDoesNotLeadItAway(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	startWolfTrack(t, wolf)
	require.True(t, hasWolfRoute(wolf), "fixture: a route is queued")

	idleRoundNoPump()
	require.Equal(t, []string{"go west"}, queuedMobInputs(200), "premise: the walker queued its step")

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	runRoomChangesOnly()
	require.Equal(t, 2, wolf.Character.RoomId, "premise: the carry brought the Wolf")
	require.False(t, follow.HasTrackForTest(wolfWho), "premise: the carry ended the record")
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "premise: the stale step walked it away")
	require.True(t, follow.HasTrackForTest(wolfWho), "walking away from its owner started a catch-up")

	requireWithItsOwnerAfterTheWait(t, owner, wolf)
}

// Skeptics A-001: a companion walking its own catch-up route is not re-aimed
// at each step: its walk queues no new route search, its route keeps its
// remaining step, and the record keeps its start round.
func TestCompanionWalk_ATrackedCompanionWalkingItsRouteIsNotReAimed(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	start := util.GetRoundCount()
	startWolfTrack(t, wolf)

	idleRoundNoPump()
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		runCompanionInput(t, e.(events.Input))
	}
	runRoomChangesOnly()
	require.Equal(t, 2, wolf.Character.RoomId, "premise: the Wolf walked one step of its route")
	require.Empty(t, queuedMobInputs(200), "its own step queued no new route search")
	require.True(t, hasWolfRoute(wolf), "its route keeps its remaining step")
	require.Equal(t, start, follow.TrackStartForTest(wolfWho))

	pumpCompanions(t)
	companionRound(t)
	require.Equal(t, owner.Character.RoomId, wolf.Character.RoomId, "the next round walks it to its owner")
}

// Decisions table (skeptics A-006): the Owner walks, then is moved before the
// Wolf's step runs. The carry skips the Wolf, whose step is pending; the step
// lands one room behind and starts a catch-up, which brings it to its owner.
func TestCompanionCarry_AWalkThenATeleportBeforeTheStepRuns(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	ownerTypes(t, owner, "east")
	require.True(t, follow.HasPendingStepForTest(wolfWho), "premise: the Wolf's step is queued")
	drainPlain(owner.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 3))
	runRoomChangesOnly()
	require.Equal(t, 1, wolf.Character.RoomId, "the carry skipped the Wolf, its step pending")
	require.Zero(t, countContaining(drainPlain(owner.UserId), "rejoins you"))

	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "its step landed one room behind")
	require.True(t, follow.HasTrackForTest(wolfWho), "landing away from its owner started the record")
	requireWithItsOwnerAfterTheWait(t, owner, wolf)
}

// companionMoves are the three ways a companion reaches its owner, each from
// the Owner and the Wolf in room 1 to both in room 2: the walked step, the
// carry and the rejoin. Spec 4.1: the cast rules hold on each.
var companionMoves = []struct {
	name string
	move func(t *testing.T, owner *users.UserRecord)
}{
	{"walk", func(t *testing.T, owner *users.UserRecord) { ownerWalks(t, owner, "east") }},
	{"carry", func(t *testing.T, owner *users.UserRecord) {
		require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
		pumpCompanions(t)
	}},
	{"rejoin", func(t *testing.T, owner *users.UserRecord) {
		standOwnerIn(t, owner, 2)
		require.True(t, follow.RejoinCompanions(owner.UserId))
		pumpCompanions(t)
	}},
}

// Owner ruling B (2026-10-13; was _ACastSurvivesTheMove): the companion
// moves and is still casting.
func TestCompanionMoves_ACastSurvives(t *testing.T) {
	for _, mv := range companionMoves {
		t.Run(mv.name, func(t *testing.T) {
			owner, wolf := companionTrackScene(t)
			seedFollowSpells(t)
			followCasting(t, wolf, activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, TargetUserIds: []int{1}})

			mv.move(t, owner)
			require.Equal(t, 2, wolf.Character.RoomId, "the companion is with its owner")
			require.True(t, wolf.Character.Activity.IsCasting(), "movement must not interrupt the cast")
		})
	}
}

// Was _AHarmfulFoldAtAFoeLeftBehindFizzles: the move ends the fight (the
// target is not in the new room), and an out-of-combat mob holding a harmful
// fold has it fizzled by the idle sweep (IdleMobs, #242).
func TestCompanionMoves_AHarmfulFoldAtAFoeLeftBehindFizzles(t *testing.T) {
	for _, mv := range companionMoves {
		t.Run(mv.name, func(t *testing.T) {
			owner, wolf := companionTrackScene(t)
			seedFollowSpells(t)
			wolf.Character.SetAggro(0, 99, characters.DefaultAttack)
			followCasting(t, wolf, activity.CastingData{SpellId: followHarmSpell, FoldsNeeded: 4, TargetMobInstanceIds: []int{99}})

			mv.move(t, owner)
			require.Equal(t, 2, wolf.Character.RoomId, "the companion is with its owner")
			require.True(t, wolf.Character.IsCasting(), "the fold is kept across the move")
			require.False(t, wolf.Character.IsInCombat(), "the foe stayed behind, so the fight ended")

			require.True(t, wolf.Character.IsCasting() && !mobHoldsHelpFold(wolf), "a harmful fold out of combat is stranded")
			endStrandedFold(wolf)
			require.True(t, wolf.Character.Activity.IsFree(), "the stranded harmful fold fizzles")
		})
	}
}

// Was _AHelpFoldAtTheOwnerStepsOn: a help fold at the owner, who is in the
// new room, is left to its fold step, which steps on because its target is
// present.
func TestCompanionMoves_AHelpFoldAtTheOwnerStepsOn(t *testing.T) {
	for _, mv := range companionMoves {
		t.Run(mv.name, func(t *testing.T) {
			owner, wolf := companionTrackScene(t)
			seedFollowSpells(t)
			followCasting(t, wolf, activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, FoldsPerRound: 1, TargetUserIds: []int{1}})

			mv.move(t, owner)
			require.Equal(t, 2, wolf.Character.RoomId, "the companion is with its owner")
			require.True(t, mobHoldsHelpFold(wolf), "the idle sweep leaves a help fold to its fold step")
			result := processFoldRound(&wolf.Character)
			require.True(t, result.StillCasting, "the help fold steps on in the new room, got %+v", result)
		})
	}
}

// Spec 1.6 (rewritten off the transport): an admin teleport carries the
// leader's party members, and each member's companion comes by the carry.
// The companion lands once and gets no step.
func TestAdminTeleport_CarriesAMembersCompanionOnce(t *testing.T) {
	leader := users.NewTestUser(2, "bob", "Bobrick", 9012)
	admin := users.NewTestUser(3, "adm", "Adminna", 9013)
	admin.Role = users.RoleAdmin
	member, wolf := companionTrackScene(t, leader, admin)

	party := parties.New(leader.UserId)
	require.NotNil(t, party)
	t.Cleanup(party.Disband)
	require.True(t, party.InvitePlayer(member.UserId))
	require.True(t, party.AcceptInvite(member.UserId))
	events.DrainAllQueuedEventsForTest()

	_, err := usercommands.Teleport(`Bobrick 2`, admin, rooms.LoadRoom(1), 0)
	require.NoError(t, err)
	require.Equal(t, 2, leader.Character.RoomId, "the target lands")
	require.Equal(t, 2, member.Character.RoomId, "the member arrives")
	runRoomChangesOnly() // the member's RoomChange: the carry
	runRoomChangesOnly() // the Wolf's own RoomChange, cause other
	require.Empty(t, queuedMobInputs(200), "the engine queued the Wolf no step")
	pumpCompanions(t)
	requireWolfOnlyIn(t, wolf, 2)
	require.False(t, follow.HasPendingStepForTest(wolfWho))
	require.Equal(t, 1, countContaining(drainPlain(member.UserId), "Your Wolf rejoins you."))
}

// requireCarriedWithTodaysLines: the Wolf stands with the Owner in room want,
// the watcher in room 1 read it follow, the Owner read it rejoin.
func requireCarriedWithTodaysLines(t *testing.T, owner, watcher *users.UserRecord, wolf *mobs.Mob, want int) {
	t.Helper()
	require.Equal(t, want, owner.Character.RoomId, "fixture: the Owner moved")
	requireWolfOnlyIn(t, wolf, want)
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf follows Owner."), "%v", got)
	ownerGot := drainPlain(owner.UserId)
	require.Equal(t, 1, countContaining(ownerGot, "Your Wolf rejoins you."), "%v", ownerGot)
}

// Answer 2, through a real fold-recall (hooks/spell_foldrecall.go).
func TestCompanionCarry_AFoldRecallBringsTheWolf(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	owner.Character.SetMiscData("fold-anchor-room", 3)
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	require.True(t, resolveFoldRecall(actions.NewUserActorInRoom(owner, rooms.LoadRoom(1))))
	pumpCompanions(t)
	requireCarriedWithTodaysLines(t, owner, watcher, wolf, 3)
}

// Answer 2, through a real quest reward move
// (hooks/Quest_HandleQuestUpdate.go's Rewards.RoomId).
func TestCompanionCarry_AQuestRewardMoveBringsTheWolf(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	const questId = 999781
	t.Cleanup(quests.SeedQuestsForTest(&quests.Quest{QuestId: questId, Name: "Test Carried Reward",
		Steps:   []quests.QuestStep{{Id: "start"}, {Id: "end"}},
		Rewards: quests.QuestReward{RoomId: 3}}))
	owner.Character.QuestProgress = map[int]string{questId: "start"}
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	require.Equal(t, events.Continue, HandleQuestUpdate(events.Quest{UserId: owner.UserId, QuestToken: "999781-end"}))
	pumpCompanions(t)
	requireCarriedWithTodaysLines(t, owner, watcher, wolf, 3)
}

// Answer 2, through a real arrest (justice.ExecuteArrest, whose move is
// rooms.MoveToRoom). The faction is loaded from a definition file, as the
// game loads it, with its holding cell in room 3.
func TestCompanionCarry_AnArrestBringsTheWolf(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	const factionId = "test_carry_guards"
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, factionId+".yaml"),
		[]byte("faction_id: "+factionId+"\nholding_cell_room: 3\n"), 0644))
	const envKey = "DOGMUD_FACTIONS_DIR_OVERRIDE"
	prev, hadPrev := os.LookupEnv(envKey)
	require.NoError(t, os.Setenv(envKey, dir))
	t.Cleanup(func() {
		if hadPrev {
			_ = os.Setenv(envKey, prev)
		} else {
			_ = os.Unsetenv(envKey)
		}
		_ = factions.LoadAllDefinitions()
	})
	require.NoError(t, factions.LoadAllDefinitions())
	require.NotNil(t, factions.GetDefinition(factionId), "fixture: the faction loaded")
	drainPlain(owner.UserId)
	drainPlain(watcher.UserId)

	require.True(t, justice.ExecuteArrest(owner.Character, owner.UserId, factionId, false), "fixture: the arrest ran")
	pumpCompanions(t)
	requireCarriedWithTodaysLines(t, owner, watcher, wolf, 3)
}

// #414 for the carry (was _FollowLineHidesNamesFromAWatcherInTheDim): the
// "follows" line is visual and names two creatures; a watcher who makes out
// only shapes must not read either name, and one who sees clearly still
// reads both.
func TestCompanionCarry_FollowLineHidesNamesFromAWatcherInTheDim(t *testing.T) {
	for _, c := range []struct {
		name  string
		lamp  int
		names bool
	}{
		{"lit room", 60, true},
		{"dim room", 38, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			watcher := users.NewTestUser(2, "watcher", "Watcher", 9001)
			owner, _ := companionTrackScene(t, watcher)
			old := rooms.LoadRoom(1)
			old.SkyLight = rooms.SkyLightPtr(0)
			old.Lamp = rooms.LampPtr(c.lamp)
			_ = events.DrainQueuedMessagesForTest(2)

			require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
			pumpCompanions(t)

			got := strings.Join(events.DrainQueuedMessagesForTest(2), "")
			if !strings.Contains(got, "follows") {
				t.Fatalf("the watcher read no follow line: %q", got)
			}
			hasNames := strings.Contains(got, "Wolf") && strings.Contains(got, "Owner")
			if hasNames != c.names {
				t.Errorf("names shown = %v, want %v: %q", hasNames, c.names, got)
			}
			if !c.names && (strings.Contains(got, "Wolf") || strings.Contains(got, "Owner")) {
				t.Errorf("a watcher who sees only shapes read a name: %q", got)
			}
		})
	}
}

// #456 review G3, owner ruling 2026-10-09, for the carry (was
// TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight): a mover is
// seen by the light they carry on their own way out. The Wolf carries the
// only light in room 1; the watcher saw it follow its owner by that light.
func TestCompanionCarry_DepartureIsJudgedByTheCompanionsOwnLight(t *testing.T) {
	watcher := users.NewTestUser(3, "watch", "Watcher", 9003)
	owner, wolf := companionTrackScene(t, watcher)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		companionDepartLightCond: {ConditionId: companionDepartLightCond, Name: "Test Torchlight", Secret: true, TriggerCount: 1, RoundInterval: 1,
			Effects: map[conditions.EffectKind]conditions.EffectValue{conditions.EffectLightStrength: {Literal: 60}}},
	}))
	from := rooms.LoadRoom(1)
	from.Lamp = nil
	from.SkyLight = rooms.SkyLightPtr(0)
	require.NoError(t, wolf.Character.AddCondition(companionDepartLightCond, false))
	require.Equal(t, messaging.SightFull, from.ParticipantSight(watcher.UserId), "fixture: the Wolf's light lights room 1")
	drainPlain(watcher.UserId)

	require.NoError(t, rooms.MoveToRoom(owner.UserId, 2))
	pumpCompanions(t)
	require.Equal(t, 2, wolf.Character.RoomId, "fixture: the Wolf followed")
	require.Equal(t, messaging.SightNone, from.ParticipantSight(watcher.UserId), "fixture: the light left with the Wolf")
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf follows Owner."), "%v", got)
}

// Spec 4.2 F2 and 1.7: a summoning mob's companions (charmed to user 0) do
// not follow it. Its walk and its flee move none of them and start no
// record.
func TestCompanionMobOwned_AMobsWalkAndFleeMoveNoneOfItsCompanions(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	owner.Character.Companions = nil
	wolf.Character.Charmed = characters.NewCharm(0, -1, "")
	summoner := newTrackMob(t, 203, "Summoner", 1)
	summoner.Character.Companions = []characters.CompanionInfo{{InstanceId: 200, Name: "Wolf", MobId: 10}}
	events.DrainAllQueuedEventsForTest()

	_, err := mobcommands.Go("east", summoner, rooms.LoadRoom(1))
	require.NoError(t, err)
	pumpCompanions(t)
	require.Equal(t, 2, summoner.Character.RoomId, "fixture: the summoner walked")
	require.Equal(t, 1, wolf.Character.RoomId, "its walk moves none of its companions")

	actions.RelocateMob(summoner, rooms.LoadRoom(2), "east", rooms.LoadRoom(3), false, events.CauseFlee)
	pumpCompanions(t)
	require.Equal(t, 3, summoner.Character.RoomId, "fixture: the summoner fled")
	require.Equal(t, 1, wolf.Character.RoomId, "its flee moves none of its companions")
	require.False(t, follow.HasPendingStepForTest(wolfWho))
	require.False(t, follow.HasTrackForTest(wolfWho), "and starts no record")
}

// Spec 1.5 and 1.7 row 5: the bonded module's last resort is the engine's
// rejoin, with the rejoin lines, not the carry's.
func TestRejoinBondedCompanions_UsesTheEngineRejoin(t *testing.T) {
	owner, wolf := companionTrackScene(t)
	placeWolf(t, wolf, 3)
	drainPlain(owner.UserId)

	require.True(t, RejoinBondedCompanions(owner.UserId))
	pumpCompanions(t)
	require.Equal(t, 1, wolf.Character.RoomId, "the Wolf rejoined its owner")
	got := drainPlain(owner.UserId)
	require.Equal(t, 1, countContaining(got, "Your Wolf finds its way back to you."), "%v", got)
	require.Zero(t, countContaining(got, "rejoins you"), "%v", got)
	require.False(t, RejoinBondedCompanions(99), "an offline owner")
}
