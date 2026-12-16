package hooks

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/companionai"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// CompanionTransportCallback adapts TransportCompanions to the
// rooms.SetCompanionTransport signature (which takes only userId so
// rooms doesn't need to import users).
func CompanionTransportCallback(userId, oldRoomId, newRoomId int) {
	user := users.GetByUserId(userId)
	if user == nil {
		return
	}
	TransportCompanions(user, oldRoomId, newRoomId)
}

// CompanionSweepCallback adapts PushCompanionsToRoom to the
// behaviortree.SetCompanionSweep signature (which takes only userId so
// behaviortree doesn't need to import users).
func CompanionSweepCallback(userId, destRoomId int) {
	user := users.GetByUserId(userId)
	if user == nil {
		return
	}
	PushCompanionsToRoom(user, destRoomId)
}

// TransportCompanions moves every live companion of owner into the owner's
// new room. Called after a successful owner room change (go, recall, portal,
// fold-recall, etc). Stops a craft or salvage (actions.InterruptWorkOnMove)
// and keeps a cast. Ends aggro on targets no longer in the new room.
//
// No-op when newRoomId == oldRoomId or owner is nil.
func TransportCompanions(owner *users.UserRecord, oldRoomId, newRoomId int) {
	if owner == nil || newRoomId == oldRoomId {
		return
	}

	for _, c := range owner.Character.Companions {
		mob := mobs.GetInstance(c.InstanceId)
		if mob == nil {
			// Companion has been reaped; skip silently.
			continue
		}
		if mob.Character.RoomId == newRoomId {
			// Already in destination room (e.g. summoned directly there).
			continue
		}

		// A bonded companion stays put when its owner is moving in secret: a
		// second set of footsteps is the one thing a sneak cannot afford.
		// Asked per companion, so the hold keeps only the one the module
		// drives; an ordinary charmed companion follows as it always has.
		if companionai.HoldPosition(owner.UserId, mob.InstanceId) {
			continue
		}

		// #512: following is the companion's own move, as a player follower's
		// go is, so it stops a craft or salvage while still in the old room.
		// A cast is kept (owner ruling B, 2026-10-13: movement never
		// interrupts casting). The cast rules end it if it cannot land: a
		// harmful fold at a foe left behind loses its fight below and is
		// fizzled by IdleMobs' stranded-fold sweep; a help fold steps on and
		// fizzles at its fold step if its target is gone.
		actions.InterruptWorkOnMove(&mob.Character)

		// Remove from current room.
		curRoom := rooms.LoadRoom(mob.Character.RoomId)
		if curRoom != nil {
			// #456, owner ruling 2026-10-09: a mover is seen by the light
			// they carry on their own way out, so the line is judged by the
			// room before the companion left it.
			departSnap := curRoom.VisualSnapshot()
			curRoom.RemoveMob(mob.InstanceId)
			// COMPANION-NAME-LEAK FIX (T11c): named companion mention is
			// visual content. Both names are identity-tagged and hidden per
			// observer (#414): an observer who makes out only shapes reads
			// "A figure follows a figure.", one who sees nothing reads
			// nothing. Plain names slipped past the shapes-level hiding.
			curRoom.SendTextVisualToSnapshot(departSnap, messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> follows <ansi fg="username">%s</ansi>.`,
					mob.Character.Name, owner.Character.Name),
				[]string{mob.Character.Name, owner.Character.Name},
				owner.UserId,
			)
		}

		// Add to destination room.
		destRoom := rooms.LoadRoom(newRoomId)
		if destRoom == nil {
			mudlog.Error("TransportCompanions", "error",
				fmt.Sprintf("destination room %d not found for companion %d",
					newRoomId, mob.InstanceId))
			continue
		}
		destRoom.AddMob(mob.InstanceId)
		mob.Character.RoomId = newRoomId

		// Inform owner. Owner-private channel — owner-knowable companion
		// name is fine over audio (no infrared / blind observer to leak to).
		// "Your" brings the article, so the name's own goes (#572).
		owner.SendText(messaging.CategorySystem, fmt.Sprintf("Your %s rejoins you.", items.NameWithoutArticle(mob.Character.Name)))

		// End aggro if the current target is no longer in the destination room.
		actions.ClearAggroIfTargetAbsent(mob, destRoom)
	}
}

// PushCompanionsToRoom forcibly relocates every live companion of owner into
// destRoomId, regardless of the companion's current room. Used by boss adds
// (e.g. the Hull Sweeper) to shove conjured allies out of a fight into a
// holding room.
//
// GEAR-SAFETY GUARANTEE: this moves the existing *mobs.Mob instance with
// actions.RelocateMobTo (RemoveMob/AddMob). The instance (and its
// Character.Equipment / Character.Items, i.e. its worn gear and carried items)
// is never destroyed or recreated, so equipped/carried gear survives
// untouched. Companions are relocated, never destroyed. RelocateMobTo also
// ends the aggro of foes left in the old room on the companion, and the
// companion's own aggro on a foe it left behind.
//
// No-op when owner is nil.
func PushCompanionsToRoom(owner *users.UserRecord, destRoomId int) {
	if owner == nil {
		return
	}

	for _, c := range owner.Character.Companions {
		mob := mobs.GetInstance(c.InstanceId)
		if mob == nil {
			// Companion has been reaped; skip silently.
			continue
		}
		if mob.Character.RoomId == destRoomId {
			// Already in destination room.
			continue
		}

		// A cast is kept (owner ruling B, applied to the sweep 2026-10-13:
		// movement never interrupts casting). The cast rules end it: a
		// harmful fold at the foe left behind loses its fight below and is
		// fizzled by IdleMobs' stranded-fold sweep; a help fold at the owner,
		// who stays in the fight room, fizzles at landing. A forced sweep
		// does not interrupt work either (#528).

		destRoom := rooms.LoadRoom(destRoomId)
		if destRoom == nil {
			mudlog.Error("PushCompanionsToRoom", "error",
				fmt.Sprintf("destination room %d not found for companion %d",
					destRoomId, mob.InstanceId))
			continue
		}

		// The line goes before the move: RelocateMobTo's aggro clear may
		// turn a foe left here onto another target and tell them so, and
		// the room reads the companion leave first. #456: the snapshot is
		// taken with the companion (and its own light) still here.
		if curRoom := rooms.LoadRoom(mob.Character.RoomId); curRoom != nil {
			// COMPANION-NAME-LEAK FIX (T11c): named companion mention is
			// visual content, so infrared observers see the anonymized form
			// and blind observers get no free identification. The name is
			// identity-tagged and hidden at shapes; the bare name it used to
			// print slipped past the anonymizer.
			curRoom.SendTextVisualToSnapshot(curRoom.VisualSnapshot(), messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> is swept out of the room!`, mob.Character.Name),
				[]string{mob.Character.Name},
				owner.UserId,
			)
		}
		actions.RelocateMobTo(mob, destRoom)

		// Inform owner. Owner-private channel — owner-knowable companion
		// name is fine over audio (no infrared / blind observer to leak to).
		owner.SendText(messaging.CategorySystem, fmt.Sprintf("Your %s is swept away!", items.NameWithoutArticle(mob.Character.Name)))
	}
}
