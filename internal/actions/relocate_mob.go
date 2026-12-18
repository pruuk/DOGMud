package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/targeting"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// ClearRoomAggroOnDeparture cleans up aggro for any player or mob still in the
// room that was targeting the departing mob. Without this, characters remain
// stuck "in combat" until the next combat round validates their aggro target.
func ClearRoomAggroOnDeparture(room *rooms.Room, departingInstanceId int) {
	// Clear player aggro targeting this mob
	for _, uid := range room.GetPlayers(rooms.FindFighting) {
		u := users.GetByUserId(uid)
		if u == nil || !u.Character.IsInCombat() {
			continue
		}
		if u.Character.CurrentCombatTarget().MobInstanceId == departingInstanceId {
			// Try to retarget another hostile mob in the room
			retargeted := false
			for _, mId := range room.GetMobs(rooms.FindFighting) {
				m := mobs.GetInstance(mId)
				if m == nil || !m.Character.IsInCombat() || mId == departingInstanceId {
					continue
				}
				// Is this mob attacking us or one of our companions?
				theirTarget := m.Character.CurrentCombatTarget()
				if theirTarget.UserId == uid {
					targeting.Commit(u.Character, state.ActorRef{MobInstanceId: mId}, targeting.ReasonAttack)
					if line, ok := RetargetNotice(room, uid, state.ActorRef{MobInstanceId: mId}); ok {
						u.SendText(messaging.CategorySystem, line)
					}
					retargeted = true
					break
				}
				// Check if attacking one of our companions
				for _, comp := range u.Character.Companions {
					if comp.InstanceId > 0 && theirTarget.MobInstanceId == comp.InstanceId {
						targeting.Commit(u.Character, state.ActorRef{MobInstanceId: mId}, targeting.ReasonAttack)
						if line, ok := RetargetNotice(room, uid, state.ActorRef{MobInstanceId: mId}); ok {
							u.SendText(messaging.CategorySystem, line)
						}
						retargeted = true
						break
					}
				}
				if retargeted {
					break
				}
			}
			if !retargeted {
				targeting.Release(u.Character, targeting.ReasonDisengage)
			}
		}
	}

	// Clear mob aggro targeting the departing mob
	for _, mId := range room.GetMobs(rooms.FindFighting) {
		m := mobs.GetInstance(mId)
		if m == nil || !m.Character.IsInCombat() {
			continue
		}
		if m.Character.CurrentCombatTarget().MobInstanceId == departingInstanceId {
			targeting.Release(&m.Character, targeting.ReasonDisengage)
		}
	}
}

// RelocateMob moves a mob from one room to the room through exitName, with no
// gate and no charge: the caller has already decided the move happens.
// Walking (mobcommands.Go, after its lock checks) and a successful flee
// (hooks.handleMobFlee) both end here. It first stops a craft or salvage
// (InterruptWorkOnMove, #512), then drops aggro the old room held on the
// mob, narrates the exit and the entry (sight-gated, with a sound fallback),
// and plays the movement sounds. Followers are stepped by internal/follow,
// from the RoomChange this move queues.
//
// sneaking is the mover's sneaking state, read by the caller before the move
// via MobIsSneaking (mirroring the derivation usercommands.Go reads a
// player's with). A sneaking mob sends no exit line, no entry line and
// nothing to the neighbouring rooms, as a sneaking player never has (parity
// slice 6, owner ruling D1); the movement sounds play for both, as they do
// on the player path.
//
// cause is events.CauseWalk from mob Go and events.CauseFlee from the mob flee.
func RelocateMob(mob *mobs.Mob, from *rooms.Room, exitName string, dest *rooms.Room, sneaking bool, cause events.MoveCause) {
	backExit := dest.FindExitTo(from.RoomId)
	enterPhrase := exit.EntryPhrase(backExit, false)

	// #456, owner ruling 2026-10-09: a mover is seen by the light they carry
	// on their own way out, so the exit line is judged by the room before
	// the move. The entry line keeps being judged after it.
	departSnap := from.VisualSnapshot()
	// The NPCs' view at the same moment, for ruling 14 below, taken only
	// when the leave line will be sent and names a secret exit: it costs
	// light composition per occupant on the mob-wander path.
	var departNPCs rooms.MobVisualSnapshot
	if !sneaking && from.IsSecretExit(exitName) {
		departNPCs = from.MobVisualSnapshot()
	}

	// #512: a mob's own move stops its craft or salvage, as a player's does,
	// and before it leaves, so the stop is told to the room it is leaving.
	InterruptWorkOnMove(&mob.Character)

	from.RemoveMob(mob.InstanceId)
	ClearRoomAggroOnDeparture(from, mob.InstanceId)
	dest.AddMobBy(mob.InstanceId, cause)

	c := configs.GetTextFormatsConfig()

	if !sneaking {
		from.SendTextVisualWithAudioToSnapshot(departSnap, messaging.CategoryRoomExit,
			fmt.Sprintf(string(c.ExitRoomMessageWrapper),
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> leaves %s.`, mob.Character.Name, exit.DeparturePhrase(exitName)),
			),
			`You hear footsteps moving away.`)
		// #781 ruling 14: an onlooker who read the line learns the secret
		// exit it names, judged as the line was.
		LearnSecretExitWatching(from, exitName, &mob.Character, departSnap, departNPCs)

		dest.SendTextVisualWithAudio(messaging.CategoryRoomEntry,
			fmt.Sprintf(string(c.EnterRoomMessageWrapper),
				fmt.Sprintf(`<ansi fg="mobname">%s</ansi> %s.`, mob.Character.Name, enterPhrase),
			),
			`You hear footsteps approaching.`)
		// Ruling 14 for the arrive line: the exit here leading back.
		LearnSecretExitWatchingNow(dest, backExit, &mob.Character)

		dest.SendTextToExits(`You hear someone moving around.`, true, from.GetPlayers(rooms.FindAll)...)
	}

	from.PlaySound(`room-exit`, `movement`)
	dest.PlaySound(`room-enter`, `movement`)
}
