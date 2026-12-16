package hooks

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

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
// A swept companion tracks back at once (spec 4.2 answer 13):
// follow.SweptAway starts its catch-up from the sweep round, so it walks its
// route to its owner and is rejoined after FollowRejoinRounds if it has not
// arrived, even while its owner still fights.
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
		if _, _, ok := actions.RelocateMobTo(mob, destRoom); ok {
			// Answer 13: a swept companion starts walking back at once.
			follow.SweptAway(owner.UserId, mob)
		}

		// Inform owner. Owner-private channel — owner-knowable companion
		// name is fine over audio (no infrared / blind observer to leak to).
		owner.SendText(messaging.CategorySystem, fmt.Sprintf("Your %s is swept away!", items.NameWithoutArticle(mob.Character.Name)))
	}
}
