package actions

import (
	"fmt"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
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

// RunOffTo relocates mob into to with mob go <roomId>'s lines: "X runs off
// suddenly." to the room left (judged by its snapshot, #456) and "X enters
// from nearby." to the room reached, neither for a mob that was sneaking
// before the move (ruling D1). It interrupts no work; a caller that must,
// calls InterruptWorkOnMove first. False, and nothing moves, as for
// RelocateMobTo.
func RunOffTo(mob *mobs.Mob, to *rooms.Room) bool {
	if mob == nil {
		return false
	}
	sneaking := MobIsSneaking(mob)
	from, departSnap, ok := RelocateMobTo(mob, to)
	if !ok || sneaking {
		return ok
	}
	c := configs.GetTextFormatsConfig()
	if from != nil {
		from.SendTextVisualWithAudioToSnapshot(departSnap, messaging.CategoryRoomExit,
			fmt.Sprintf(string(c.ExitRoomMessageWrapper),
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> runs off suddenly.`, mob.Character.Name)),
			`You hear hurried footsteps receding.`)
	}
	to.SendTextVisualWithAudio(messaging.CategoryRoomEntry,
		fmt.Sprintf(string(c.EnterRoomMessageWrapper),
			fmt.Sprintf(`<ansi fg="mobname">%s</ansi> enters from nearby.`, mob.Character.Name)),
		`You hear footsteps approaching.`)
	return true
}

// ClearAggroIfTargetAbsent ends a mob's aggro if its current target (player
// or mob) is not present in destRoom. Moved from hooks (spec 1.3 step 6) so
// the engine can reach it; RelocateMobTo and the follow engine's companion
// landing (internal/follow/track.go) call it.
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
