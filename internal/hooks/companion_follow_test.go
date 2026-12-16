package hooks

import (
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
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mapper"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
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

// seedFollowRegistries seeds the minimum state needed for TransportCompanions
// tests: two rooms (1 and 2) and one mob instance (200) in room 1.
// Callers that need a companion-bearing user should call users.NewTestUser
// and users.SeedUsersForTest separately (or use the combined seed below).
func seedFollowRegistries(t *testing.T) func() {
	t.Helper()
	drainEventQueueOnCleanup(t)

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
// watcher saw it follow its owner, or get swept out, by that light. Both
// lines were judged after RemoveMob, when the light had gone.
func TestCompanionFollow_DepartureIsJudgedByTheCompanionsOwnLight(t *testing.T) {
	owner, watcher, from := companionDepartScene(t)
	TransportCompanions(owner, 1, 2)
	require.Equal(t, 2, mobs.GetInstance(200).Character.RoomId, "fixture: the Wolf followed")
	require.Equal(t, messaging.SightNone, from.ParticipantSight(watcher.UserId), "fixture: the light left with the Wolf")
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf follows Owner."), "%v", got)
}

func TestCompanionSweep_DepartureIsJudgedByTheCompanionsOwnLight(t *testing.T) {
	owner, watcher, from := companionDepartScene(t)
	PushCompanionsToRoom(owner, 2)
	require.Equal(t, 2, mobs.GetInstance(200).Character.RoomId, "fixture: the Wolf was swept")
	require.Equal(t, messaging.SightNone, from.ParticipantSight(watcher.UserId), "fixture: the light left with the Wolf")
	got := drainPlain(watcher.UserId)
	require.Equal(t, 1, countContaining(got, "Wolf is swept out of the room!"), "%v", got)
}

// ─── Tests ────────────────────────────────────────────────────────────────────

// TestTransportCompanions_NilOwner verifies that a nil owner does not panic.
func TestTransportCompanions_NilOwner(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	assert.NotPanics(t, func() {
		TransportCompanions(nil, 1, 2)
	})
}

// TestTransportCompanions_SameRoom verifies that no move occurs when
// oldRoomId == newRoomId.
func TestTransportCompanions_SameRoom(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	owner := newOwnerWithCompanion(1, 1)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	TransportCompanions(owner, 1, 1)

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	assert.Equal(t, 1, mob.Character.RoomId,
		"companion RoomId must be unchanged when old==new")
}

// TestTransportCompanions_AlreadyInDest verifies that a companion already in
// the destination room is not moved a second time.
func TestTransportCompanions_AlreadyInDest(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	// Manually put companion in room 2 already.
	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	mob.Character.RoomId = 2

	TransportCompanions(owner, 1, 2)

	assert.Equal(t, 2, mob.Character.RoomId,
		"companion RoomId must stay at 2 — no double-move")
}

// Owner ruling B (2026-10-13): movement never interrupts casting. A
// companion following its owner mid-fold keeps the fold; the existing cast
// rules end it afterwards (see the two tests below).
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

// TestTransportCompanions_ACastSurvivesTheMove: the companion moves and is
// still casting.
func TestTransportCompanions_ACastSurvivesTheMove(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	followCasting(t, mob, activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, TargetUserIds: []int{1}})

	TransportCompanions(owner, 1, 2)

	assert.Equal(t, 2, mob.Character.RoomId, "companion must be in destination room")
	assert.True(t, mob.Character.Activity.IsCasting(), "movement must not interrupt the cast")
}

// A harmful fold at a foe left behind: following ends the fight (the target
// is not in the new room), and an out-of-combat mob holding a harmful fold
// has it fizzled by the idle sweep (IdleMobs, #242), so the cast ends rather
// than hanging.
func TestTransportCompanions_AHarmfulFoldAtAFoeLeftBehindFizzles(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	mob.Character.SetAggro(0, 99, characters.DefaultAttack)
	followCasting(t, mob, activity.CastingData{SpellId: followHarmSpell, FoldsNeeded: 4, TargetMobInstanceIds: []int{99}})

	TransportCompanions(owner, 1, 2)
	require.True(t, mob.Character.IsCasting(), "the fold is kept across the move")
	require.False(t, mob.Character.IsInCombat(), "the foe stayed behind, so the fight ended")

	// IdleMobs' condition for its stranded-fold sweep, then the sweep.
	require.True(t, mob.Character.IsCasting() && !mobHoldsHelpFold(mob), "a harmful fold out of combat is stranded")
	endStrandedFold(mob)
	assert.True(t, mob.Character.Activity.IsFree(), "the stranded harmful fold fizzles")
}

// A help fold at the owner, who is in the new room: it is left to its fold
// step, which steps on (and later resolves) because its target is present.
func TestTransportCompanions_AHelpFoldAtTheOwnerStepsOn(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()
	seedFollowSpells(t)

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)
	followCasting(t, mob, activity.CastingData{SpellId: followHelpSpell, FoldsNeeded: 4, FoldsPerRound: 1, TargetUserIds: []int{1}})

	TransportCompanions(owner, 1, 2)
	require.True(t, mobHoldsHelpFold(mob), "the idle sweep leaves a help fold to its fold step")

	result := processFoldRound(&mob.Character)
	assert.True(t, result.StillCasting, "the help fold steps on in the new room, got %+v", result)
}

// TestTransportCompanions_StaleCompanionEntry verifies that a companion whose
// mob instance no longer exists is silently skipped without panicking.
func TestTransportCompanions_StaleCompanionEntry(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	// Build owner with a stale instance id (999 does not exist in the registry).
	u := users.NewTestUser(1, "owner", "Owner", 9001)
	u.Character.RoomId = 2
	u.Character.Companions = []characters.CompanionInfo{
		{InstanceId: 999, Name: "Ghost", MobId: 10},
	}
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: u})
	defer cleanupUsers()

	assert.NotPanics(t, func() {
		TransportCompanions(u, 1, 2)
	})
}

// TestTransportCompanions_MovesCompanionAndClearsAggro verifies end-to-end
// transport: companion moves from room 1 to room 2 and aggro targeting a mob
// that stays behind is cleared.
func TestTransportCompanions_MovesCompanionAndClearsAggro(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	owner := newOwnerWithCompanion(1, 2)
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	mob := mobs.GetInstance(200)
	require.NotNil(t, mob)

	// Companion is aggro to mob instance 99, which is NOT in room 2.
	mob.Character.SetAggro(0, 99, characters.DefaultAttack)

	TransportCompanions(owner, 1, 2)

	assert.Equal(t, 2, mob.Character.RoomId,
		"companion must be in destination room")
	assert.False(t, mob.Character.IsInCombat(),
		"aggro must be cleared because target (99) is not in dest room")
}

// #414: the "follows" line is visual and names two creatures; a watcher who
// makes out only shapes must not read either name, and one who sees clearly
// still reads both.
func TestTransportCompanions_FollowLineHidesNamesFromAWatcherInTheDim(t *testing.T) {
	for _, c := range []struct {
		name  string
		lamp  int
		names bool
	}{
		{"lit room", 60, true},
		{"dim room", 38, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cleanup := seedFollowRegistries(t)
			defer cleanup()
			old := rooms.LoadRoom(1)
			old.SkyLight = rooms.SkyLightPtr(0)
			old.Lamp = rooms.LampPtr(c.lamp)

			owner := newOwnerWithCompanion(1, 2)
			watcher := users.NewTestUser(2, "watcher", "Watcher", 9001)
			watcher.Character.RoomId = 1
			defer users.SeedUsersForTest(map[int]*users.UserRecord{1: owner, 2: watcher})()
			old.AddPlayer(2)
			_ = events.DrainQueuedMessagesForTest(2)

			TransportCompanions(owner, 1, 2)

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

// ─── The transport with the follow engine ────────────────────────────────────

// transportEngineScene installs the follow engine's listeners and the
// companion transport as main.go does, over seedFollowRegistries' rooms
// 1 -east- 2. The Owner (user 1) stands in room 1 with the Wolf (200), its
// companion: in its Companions and charmed to it. extra users are seeded
// with it, each standing in room 1.
func transportEngineScene(t *testing.T, extra ...*users.UserRecord) (*users.UserRecord, *mobs.Mob) {
	t.Helper()
	t.Cleanup(seedFollowRegistries(t))
	t.Cleanup(follow.ResetForTest())
	t.Cleanup(events.SwapListenersForTest())
	follow.RegisterListeners()
	rooms.SetCompanionTransport(CompanionTransportCallback)
	t.Cleanup(func() { rooms.SetCompanionTransport(nil) })

	owner := newOwnerWithCompanion(1, 1)
	seed := map[int]*users.UserRecord{1: owner}
	for _, u := range extra {
		u.Character.RoomId = 1
		seed[u.UserId] = u
	}
	t.Cleanup(users.SeedUsersForTest(seed))
	for id := range seed {
		rooms.LoadRoom(1).AddPlayer(id)
	}
	wolf := mobs.GetInstance(200)
	wolf.Character.Charmed = characters.NewCharm(1, -1, "")
	_, kind, ok := follow.LeaderOf(follow.Who{MobInstanceId: 200})
	require.True(t, ok)
	require.Equal(t, follow.KindCompanion, kind, "fixture: the Wolf is the Owner's companion")
	events.DrainAllQueuedEventsForTest()
	return owner, wolf
}

// runTransportRoomChanges runs every queued RoomChange through the
// registered listeners, as the event loop would, until none is left, and
// returns the inputs queued for mob mobId meanwhile.
func runTransportRoomChanges(mobId int) []string {
	for range 10 {
		evts := events.DrainQueuedByTypeForTest(events.RoomChange{}.Type())
		if len(evts) == 0 {
			break
		}
		for _, e := range evts {
			events.DoListeners(e)
		}
	}
	var out []string
	for _, e := range events.DrainQueuedByTypeForTest(events.Input{}.Type()) {
		if in := e.(events.Input); in.MobInstanceId == mobId {
			out = append(out, in.InputText)
		}
	}
	return out
}

// requireWolfOnlyIn: the Wolf stands in room want, listed there once and in
// no other room of the scene.
func requireWolfOnlyIn(t *testing.T, wolf *mobs.Mob, want int) {
	t.Helper()
	require.Equal(t, want, wolf.Character.RoomId)
	for _, id := range []int{1, 2} {
		n := 0
		for _, mid := range rooms.LoadRoom(id).GetMobs() {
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

// Spec 1.6 and answer 11: an unheld companion in a fight flees with its
// owner. The transport carries it inside the owner's move, before the
// engine's RoomChange listener runs, so the engine finds it gone from the old
// room and gives it no step: it ends one room on, not two.
func TestCompanionTransport_AnUnheldFightingCompanionFleesOnce(t *testing.T) {
	_, wolf := transportEngineScene(t)
	wolf.Character.SetAggro(0, 99, characters.DefaultAttack)
	require.True(t, wolf.Character.IsInCombat(), "fixture: the Wolf is fighting")

	require.NoError(t, rooms.MoveToRoomBy(1, 2, events.CauseFlee))
	require.Equal(t, 2, wolf.Character.RoomId, "the transport carried it inside the move")
	require.Empty(t, runTransportRoomChanges(200), "the engine queued the Wolf no step")
	requireWolfOnlyIn(t, wolf, 2)
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 200}))
}

// Spec 1.6: an admin teleport carries the leader's party members, and each
// member's companion comes by the transport (the loop that carried charmed
// mobs is gone, F2a). The companion lands once and gets no step.
func TestAdminTeleport_CarriesAMembersCompanionOnce(t *testing.T) {
	leader := users.NewTestUser(2, "bob", "Bobrick", 9012)
	admin := users.NewTestUser(3, "adm", "Adminna", 9013)
	admin.Role = users.RoleAdmin
	member, wolf := transportEngineScene(t, leader, admin)
	t.Cleanup(keywords.SeedKeywordsForTest()) // the arrivals run Look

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
	require.Empty(t, runTransportRoomChanges(200), "the engine queued the Wolf no step")
	requireWolfOnlyIn(t, wolf, 2)
}

// TestTransportCompanions_HoldKeepsOnlyTheHeldCompanion verifies that the
// companionai follow hold is asked per companion: the one it holds stays
// behind and every other companion of the same owner still follows.
func TestTransportCompanions_HoldKeepsOnlyTheHeldCompanion(t *testing.T) {
	cleanup := seedFollowRegistries(t)
	defer cleanup()

	other := &mobs.Mob{
		MobId:      10,
		InstanceId: 201,
		HomeRoomId: 1,
		Character: characters.Character{
			Name:       "Hound",
			RoomId:     1,
			Health:     40,
			Conditions: conditions.New(),
			Cooldowns:  map[string]int{},
		},
	}
	other.Character.HealthMax.Value = 40
	mobs.SetInstanceForTest(201, other)
	defer mobs.SetInstanceForTest(201, nil)
	rooms.LoadRoom(1).AddMob(201)

	owner := newOwnerWithCompanion(1, 2)
	owner.Character.Companions = append(owner.Character.Companions,
		characters.CompanionInfo{InstanceId: 201, Name: "Hound", MobId: 10})
	cleanupUsers := users.SeedUsersForTest(map[int]*users.UserRecord{1: owner})
	defer cleanupUsers()

	// Hold instance 200 only, the way the aicompanion module holds its
	// bonded companion and nothing else.
	companionai.SetHolder(func(userId int, mobInstanceId int) bool {
		return userId == 1 && mobInstanceId == 200
	})
	defer companionai.SetHolder(nil)

	TransportCompanions(owner, 1, 2)

	assert.Equal(t, 1, mobs.GetInstance(200).Character.RoomId,
		"the held companion must stay where it was")
	assert.Equal(t, 2, other.Character.RoomId,
		"an unheld companion of the same owner must still follow")
}

// ─── The companions' catch-up: track, then rejoin (spec 1.5) ─────────────────

// companionTrackScene: three lit rooms in a line, 1 -east- 2 -east- 3 (and
// west back), one zone, with the route finder's map built over them. The
// Wolf (200, seedFollowRegistries' mob) and the Owner (user 1), whose
// companion it is (in its Companions, charmed to it), stand in room 1; extra
// users are seeded with them, each standing in room 1. The engine's listeners
// are registered as hooks.RegisterListeners registers them. No transport is
// installed: these tests drive the engine's own catch-up.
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
// walk will call it (Task 3 drives the same test by real walks).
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
		require.NoError(t, rooms.MoveToRoom(owner.UserId, dest))
		pumpCompanions(t)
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

// Decisions table: the round sweep never asks HoldPosition.
func TestCompanionTrack_NeverAsksTheHold(t *testing.T) {
	_, wolf := companionTrackScene(t)
	rootWolf(t, wolf)
	placeWolf(t, wolf, 3)
	calls := 0
	companionai.SetHolder(func(int, int) bool { calls++; return false })
	t.Cleanup(func() { companionai.SetHolder(nil) })
	startWolfTrack(t, wolf)
	for range 3 {
		companionRound(t)
	}
	require.True(t, follow.HasTrackForTest(wolfWho), "fixture: the record lived")
	require.Zero(t, calls, "the sweep asked the hold")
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
