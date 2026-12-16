package actions

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// RunOffTo: RelocateMobTo plus mob `go <roomId>`'s two lines.
func runOffToWatchers(t *testing.T) (watchA, watchC int) {
	t.Helper()
	const a, c = 9660, 9661
	wa := users.NewTestUser(a, "wa", "Wa", 0)
	wa.Character.RoomId = relocToRoomA
	wc := users.NewTestUser(c, "wc", "Wc", 0)
	wc.Character.RoomId = relocToRoomC
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{a: wa, c: wc}))
	rooms.LoadRoom(relocToRoomA).Lamp = rooms.LampPtr(60)
	rooms.LoadRoom(relocToRoomC).Lamp = rooms.LampPtr(60)
	rooms.LoadRoom(relocToRoomA).AddPlayer(a)
	rooms.LoadRoom(relocToRoomC).AddPlayer(c)
	events.DrainQueuedMessagesForTest(a)
	events.DrainQueuedMessagesForTest(c)
	return a, c
}

func TestRunOffTo_MovesAndNarrates(t *testing.T) {
	m := relocToScene(t, relocToMover)[0]
	a, c := runOffToWatchers(t)

	if !RunOffTo(m, rooms.LoadRoom(relocToRoomC)) {
		t.Fatal("RunOffTo returned false")
	}
	if m.Character.RoomId != relocToRoomC {
		t.Errorf("mob RoomId = %d, want %d", m.Character.RoomId, relocToRoomC)
	}
	if got := strings.Join(events.DrainQueuedMessagesForTest(a), "\n"); !strings.Contains(got, "Mob</ansi> runs off suddenly.") {
		t.Errorf("old room read %q", got)
	}
	if got := strings.Join(events.DrainQueuedMessagesForTest(c), "\n"); !strings.Contains(got, "Mob</ansi> enters from nearby.") {
		t.Errorf("new room read %q", got)
	}
}

func TestRunOffTo_SneakingMobMovesSilently(t *testing.T) {
	m := relocToScene(t, relocToMover)[0]
	a, c := runOffToWatchers(t)
	m.Character.SetMiscData(`sneaking`, true)

	if !RunOffTo(m, rooms.LoadRoom(relocToRoomC)) {
		t.Fatal("RunOffTo returned false")
	}
	if m.Character.RoomId != relocToRoomC {
		t.Errorf("mob RoomId = %d, want %d", m.Character.RoomId, relocToRoomC)
	}
	if got := events.DrainQueuedMessagesForTest(a); len(got) != 0 {
		t.Errorf("old room read %q", got)
	}
	if got := events.DrainQueuedMessagesForTest(c); len(got) != 0 {
		t.Errorf("new room read %q", got)
	}
}

func TestRunOffTo_NilOrSameRoomMovesNothing(t *testing.T) {
	m := relocToScene(t, relocToMover)[0]
	if RunOffTo(m, nil) || RunOffTo(m, rooms.LoadRoom(relocToRoomA)) || RunOffTo(nil, rooms.LoadRoom(relocToRoomC)) {
		t.Error("RunOffTo returned true for a nil or same room")
	}
	if m.Character.RoomId != relocToRoomA {
		t.Errorf("mob RoomId = %d, want %d", m.Character.RoomId, relocToRoomA)
	}
}

// RelocateMobTo is the one way a mob moves with no exit (spec 1.5): mob
// `go <roomId>` and the Hull Sweeper's sweep both end in it.

const (
	relocToRoomA = 99441 // the mob starts here
	relocToRoomB = 99442 // joined to A by an exit, unused by the move
	relocToRoomC = 99443 // no exit from A: the relocation's destination
	relocToMover = 98441
	relocToFoe   = 98442
)

// relocToScene seeds three rooms, A and B joined by an exit and C apart, and
// one named mob per id, each standing in room A. It returns the mobs in id
// order.
func relocToScene(t *testing.T, ids ...int) []*mobs.Mob {
	t.Helper()
	// Room.AddMob queues a RoomChange; drain it so it leaks into no later test.
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		relocToRoomA: {RoomId: relocToRoomA, Zone: "test", Exits: map[string]exit.RoomExit{"north": {RoomId: relocToRoomB}}},
		relocToRoomB: {RoomId: relocToRoomB, Zone: "test", Exits: map[string]exit.RoomExit{"south": {RoomId: relocToRoomA}}},
		relocToRoomC: {RoomId: relocToRoomC, Zone: "test"},
	}, map[string]*rooms.ZoneConfig{}))

	var out []*mobs.Mob
	for _, id := range ids {
		m := &mobs.Mob{InstanceId: id, Character: *characters.New()}
		m.Character.Name = "Mob"
		m.Character.MobInstanceId = id
		m.Character.RoomId = relocToRoomA
		mobs.SetInstanceForTest(id, m)
		t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
		rooms.LoadRoom(relocToRoomA).AddMob(id)
		out = append(out, m)
	}
	events.DrainAllQueuedEventsForTest()
	return out
}

func TestRelocateMobTo_MovesTheMobWithNoWalk(t *testing.T) {
	m := relocToScene(t, relocToMover)[0]
	roomA, roomC := rooms.LoadRoom(relocToRoomA), rooms.LoadRoom(relocToRoomC)

	from, _, ok := RelocateMobTo(m, roomC)
	if !ok {
		t.Fatal("RelocateMobTo returned ok = false for a move to another room")
	}
	if from != roomA {
		t.Errorf("from = %v, want room %d", from, relocToRoomA)
	}
	if m.Character.RoomId != relocToRoomC {
		t.Errorf("mob RoomId = %d, want %d", m.Character.RoomId, relocToRoomC)
	}
	if slices.Contains(roomA.GetMobs(rooms.FindAll), relocToMover) {
		t.Errorf("room A still lists the mob: %v", roomA.GetMobs(rooms.FindAll))
	}
	if !slices.Contains(roomC.GetMobs(rooms.FindAll), relocToMover) {
		t.Errorf("room C does not list the mob: %v", roomC.GetMobs(rooms.FindAll))
	}

	var changes []events.RoomChange
	for _, e := range events.DrainQueuedByTypeForTest("RoomChange") {
		if rc, isRC := e.(events.RoomChange); isRC && rc.MobInstanceId == relocToMover {
			changes = append(changes, rc)
		}
	}
	if len(changes) != 1 {
		t.Fatalf("queued RoomChanges for the mob = %d, want 1: %+v", len(changes), changes)
	}
	if rc := changes[0]; rc.Cause != events.CauseOther || rc.FromRoomId != relocToRoomA || rc.ToRoomId != relocToRoomC {
		t.Errorf("RoomChange = %+v, want cause other from %d to %d", rc, relocToRoomA, relocToRoomC)
	}
}

func TestRelocateMobTo_FoesLeftBehindStopTargetingIt(t *testing.T) {
	ms := relocToScene(t, relocToMover, relocToFoe)
	mover, foe := ms[0], ms[1]
	if !targeting.Commit(&foe.Character, state.ActorRef{MobInstanceId: mover.InstanceId}, targeting.ReasonAttack) {
		t.Fatal("fixture: the foe could not target the mover")
	}
	if !foe.Character.IsInCombat() {
		t.Fatal("fixture: the foe is not in combat")
	}

	if _, _, ok := RelocateMobTo(mover, rooms.LoadRoom(relocToRoomC)); !ok {
		t.Fatal("RelocateMobTo returned ok = false")
	}
	if foe.Character.IsInCombat() {
		t.Errorf("the foe left behind still targets the relocated mob: %+v", foe.Character.CurrentCombatTarget())
	}
}

func TestRelocateMobTo_ItStopsTargetingAFoeLeftBehind(t *testing.T) {
	ms := relocToScene(t, relocToMover, relocToFoe)
	mover, foe := ms[0], ms[1]
	if !targeting.Commit(&mover.Character, state.ActorRef{MobInstanceId: foe.InstanceId}, targeting.ReasonAttack) {
		t.Fatal("fixture: the mover could not target the foe")
	}

	if _, _, ok := RelocateMobTo(mover, rooms.LoadRoom(relocToRoomC)); !ok {
		t.Fatal("RelocateMobTo returned ok = false")
	}
	if mover.Character.IsInCombat() {
		t.Errorf("the relocated mob still targets the foe it left behind: %+v", mover.Character.CurrentCombatTarget())
	}
}

func TestRelocateMobTo_SameRoomOrMissingRoomMovesNothing(t *testing.T) {
	ms := relocToScene(t, relocToMover, relocToFoe)
	mover, foe := ms[0], ms[1]
	roomA := rooms.LoadRoom(relocToRoomA)
	if !targeting.Commit(&foe.Character, state.ActorRef{MobInstanceId: mover.InstanceId}, targeting.ReasonAttack) {
		t.Fatal("fixture: the foe could not target the mover")
	}

	for name, to := range map[string]*rooms.Room{"same room": roomA, "nil room": nil} {
		from, _, ok := RelocateMobTo(mover, to)
		if ok || from != nil {
			t.Errorf("%s: RelocateMobTo = (%v, ok %v), want (nil, false)", name, from, ok)
		}
		if mover.Character.RoomId != relocToRoomA || !slices.Contains(roomA.GetMobs(rooms.FindAll), relocToMover) {
			t.Errorf("%s: the mob moved: RoomId %d, room A %v", name, mover.Character.RoomId, roomA.GetMobs(rooms.FindAll))
		}
		if !foe.Character.IsInCombat() {
			t.Errorf("%s: the foe's aggro was cleared though nothing moved", name)
		}
	}
	if got := events.DrainQueuedByTypeForTest("RoomChange"); len(got) != 0 {
		t.Errorf("a refused relocation queued RoomChanges: %+v", got)
	}
	if _, _, ok := RelocateMobTo(nil, rooms.LoadRoom(relocToRoomC)); ok {
		t.Error("a nil mob: RelocateMobTo returned ok = true")
	}
}

// #528: the sweep must not interrupt work, so the relocation itself never
// does; mob `go <roomId>` interrupts on the attempt, before it gets here.
func TestRelocateMobTo_DoesNotInterruptWork(t *testing.T) {
	m := relocToScene(t, relocToMover)[0]
	if err := m.Character.Activity.TransitionToCrafting(
		activity.CraftingData{RecipeId: "relocate-test", RoundsTotal: 5},
		state.TransitionReason{Trigger: activity.TriggerCraftBegin}); err != nil {
		t.Fatalf("fixture: begin craft: %v", err)
	}

	if _, _, ok := RelocateMobTo(m, rooms.LoadRoom(relocToRoomC)); !ok {
		t.Fatal("RelocateMobTo returned ok = false")
	}
	if !m.Character.Activity.IsCrafting() {
		t.Errorf("Activity = %v after the relocation, want still Crafting", m.Character.Activity.State())
	}
}

func TestClearAggroIfTargetAbsent_KeepsATargetThatIsPresent(t *testing.T) {
	ms := relocToScene(t, relocToMover, relocToFoe)
	mover, foe := ms[0], ms[1]
	if !targeting.Commit(&mover.Character, state.ActorRef{MobInstanceId: foe.InstanceId}, targeting.ReasonAttack) {
		t.Fatal("fixture: the mover could not target the foe")
	}

	ClearAggroIfTargetAbsent(mover, rooms.LoadRoom(relocToRoomA))
	if !mover.Character.IsInCombat() {
		t.Error("aggro on a target in the room was cleared")
	}
}

func TestClearAggroIfTargetAbsent_ReleasesATargetThatIsAbsent(t *testing.T) {
	ms := relocToScene(t, relocToMover, relocToFoe)
	mover, foe := ms[0], ms[1]
	if !targeting.Commit(&mover.Character, state.ActorRef{MobInstanceId: foe.InstanceId}, targeting.ReasonAttack) {
		t.Fatal("fixture: the mover could not target the foe")
	}

	ClearAggroIfTargetAbsent(mover, rooms.LoadRoom(relocToRoomC))
	if mover.Character.IsInCombat() {
		t.Errorf("aggro on a target not in the room survived: %+v", mover.Character.CurrentCombatTarget())
	}
}
