package actions

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/targeting"
)

// RelocateMobTo moves mob into to without walking (spec 1.5: the one way a
// mob moves with no exit). The RoomChange it raises is cause other, so it
// steps no follower. Foes in the old room stop targeting it, and it stops
// targeting a foe it left behind. It interrupts no work (#528) and sends no
// line: each caller sends its own, judging the departure by the returned
// snapshot of the old room, or sends it before the call by a snapshot taken
// then (the Hull Sweeper's sweep does, so its line precedes any retarget
// notice the aggro clear sends). ok is false, and nothing moves, when mob or to is
// nil or to is the mob's own room. A mob whose room fails to load still lands
// in to, with a nil from.
func RelocateMobTo(mob *mobs.Mob, to *rooms.Room) (from *rooms.Room, departSnap rooms.VisualSnapshot, ok bool) {
	if mob == nil || to == nil || mob.Character.RoomId == to.RoomId {
		return nil, departSnap, false
	}
	from = rooms.LoadRoom(mob.Character.RoomId)
	if from != nil {
		// #456, owner ruling 2026-10-09: a mover is seen by the light they
		// carry on their own way out, so the departure is judged by the room
		// before the move.
		departSnap = from.VisualSnapshot()
		from.RemoveMob(mob.InstanceId)
		ClearRoomAggroOnDeparture(from, mob.InstanceId)
	}
	to.AddMob(mob.InstanceId)
	ClearAggroIfTargetAbsent(mob, to)
	return from, departSnap, true
}

// ClearAggroIfTargetAbsent ends a mob's aggro if its current target (player
// or mob) is not present in destRoom. Moved from hooks (spec 1.3 step 6) so
// the engine can reach it; RelocateMobTo and hooks.TransportCompanions call it.
func ClearAggroIfTargetAbsent(mob *mobs.Mob, destRoom *rooms.Room) {
	if !mob.Character.IsInCombat() {
		return
	}
	target := mob.Character.CurrentCombatTarget()
	// Only strip aggro when it has a concrete target to check for;
	// an engagement with both IDs zero is mid-setup state and
	// must not be clobbered by the move (see code review d6b9fc19).
	if target.IsZero() {
		return
	}
	targetStillPresent := false
	if target.UserId != 0 {
		if slices.Contains(destRoom.GetPlayers(), target.UserId) {
			targetStillPresent = true
		}
	}
	if !targetStillPresent && target.MobInstanceId != 0 {
		if slices.Contains(destRoom.GetMobs(), target.MobInstanceId) {
			targetStillPresent = true
		}
	}
	if !targetStillPresent {
		targeting.Release(&mob.Character, targeting.ReasonDisengage)
	}
}
