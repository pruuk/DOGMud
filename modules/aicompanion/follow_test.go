package aicompanion

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
)

// The engine asks the hold once per companion. Only the bonded companion
// this module drives is ever held: an ordinary charmed companion of the same
// sneaking owner follows as it always did.
func TestHoldFollowHoldsOnlyTheBondedCompanion(t *testing.T) {
	owner, _, room, her := harmWorld(t, configs.PVPDisabled)
	wolf := harmMob(t, room, 300, `a charmed wolf`)

	owner.Character.Awareness = awareness.NewMachine()
	r := state.TransitionReason{Trigger: `test`}
	if err := owner.Character.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r); err != nil {
		t.Fatalf("could not start concealing: %v", err)
	}
	owner.Character.Awareness.ResolveConcealment(true, r)
	if !owner.Character.IsHidden() {
		t.Fatal("fixture: the owner must be sneaking")
	}

	m := &AICompanionModule{
		cfg:   Config{Enabled: true, HoldWhenSneaking: true},
		ctrls: map[int]*controller{owner.UserId: {ownerUserId: owner.UserId, instanceId: her.InstanceId}},
	}
	if !m.holdFollow(owner.UserId, her.InstanceId) {
		t.Fatal("a sneaking owner's bonded companion stays put")
	}
	if m.holdFollow(owner.UserId, wolf.InstanceId) {
		t.Fatal("an ordinary companion of the same owner is not the module's to hold")
	}
}

// A bonded companion one ordinary exit behind a walking owner is the engine's
// to walk in after them. The hold answers false and queues nothing of its own:
// no command of the module's goes onto the mob.
func TestHoldFollowQueuesNothingWhenTheOwnerIsNotSneaking(t *testing.T) {
	owner, _, room, her := harmWorld(t, configs.PVPDisabled)
	ahead := &rooms.Room{RoomId: 2, Zone: `HarmZone`, Title: `A Path`, Biome: `city`, Lamp: rooms.LampPtr(90)}
	room.Exits = map[string]exit.RoomExit{`east`: {RoomId: 2}}
	ahead.Exits = map[string]exit.RoomExit{`west`: {RoomId: 1}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: room, 2: ahead},
		map[string]*rooms.ZoneConfig{`HarmZone`: {Name: `HarmZone`, RoomId: 1, RoomIds: map[int]struct{}{1: {}, 2: {}}}}))

	// The owner walked east; she is still where they left her.
	room.RemovePlayer(owner.UserId)
	ahead.AddPlayer(owner.UserId)
	owner.Character.RoomId = 2
	if owner.Character.IsHidden() {
		t.Fatal("fixture: the owner must not be sneaking")
	}

	m := &AICompanionModule{
		cfg:   Config{Enabled: true, HoldWhenSneaking: true},
		ctrls: map[int]*controller{owner.UserId: {ownerUserId: owner.UserId, instanceId: her.InstanceId}},
	}
	before := her.GetLastCommandTurn()
	if m.holdFollow(owner.UserId, her.InstanceId) {
		t.Fatal("a walking owner's companion is not held: the engine walks her in")
	}
	if got := her.GetLastCommandTurn(); got != before {
		t.Fatalf("the hold queued a command on her: last command turn %d, was %d", got, before)
	}
}
