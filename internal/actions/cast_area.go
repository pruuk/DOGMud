package actions

import (
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// AreaHarmTargets are the players and creatures in room a harmful area
// spell cast by actor lands on, the one list InitiateCast reads (an empty
// list refuses the cast before it starts, U7b) and the touch deck dims an
// area spell by (owner ruling 2026-12-05, #779). Never the caster. A
// player caster spares the players PvP protects here and the creatures
// mobs.CheckPlayerHarm blocks (companions, non-combatants, attack-immune);
// a mob caster spares the creatures it counts as allies (AreaHarmSpares,
// #480). Sight plays no part: an area spell strikes what it cannot see.
func AreaHarmTargets(actor Actor, room *rooms.Room) (userIds, mobInstanceIds []int) {
	userIds, mobInstanceIds = []int{}, []int{}
	for _, pId := range room.GetPlayers() {
		if areaHarmHitsPlayer(actor, room, pId) {
			userIds = append(userIds, pId)
		}
	}
	for _, mId := range room.GetMobs() {
		if areaHarmHitsMob(actor, mId) {
			mobInstanceIds = append(mobInstanceIds, mId)
		}
	}
	return userIds, mobInstanceIds
}

// AreaHarmHasTarget reports whether AreaHarmTargets would list anyone,
// stopping at the first: the deck asks it while an area spell is shown.
func AreaHarmHasTarget(actor Actor, room *rooms.Room) bool {
	for _, mId := range room.GetMobs() {
		if areaHarmHitsMob(actor, mId) {
			return true
		}
	}
	for _, pId := range room.GetPlayers() {
		if areaHarmHitsPlayer(actor, room, pId) {
			return true
		}
	}
	return false
}

// areaHarmHitsPlayer is AreaHarmTargets' test for player pId: anyone but
// the caster, and for a player caster only someone PvP allows here.
func areaHarmHitsPlayer(actor Actor, room *rooms.Room, pId int) bool {
	if pId == actor.GetUserId() {
		return false
	}
	if actor.IsPlayer() {
		casterUser := users.GetByUserId(actor.GetUserId())
		targetUser := users.GetByUserId(pId)
		if casterUser != nil && targetUser != nil {
			if pvpErr := room.CanPvp(casterUser, targetUser); pvpErr != nil {
				return false
			}
		}
	}
	return true
}

// areaHarmHitsMob is AreaHarmTargets' test for creature mId.
func areaHarmHitsMob(actor Actor, mId int) bool {
	if mId == actor.GetMobInstanceId() {
		return false
	}
	// Spare companions, non-combatants and attack-immune mobs. Area harm
	// previously spared only the caster's own companion, so a fireball hit
	// protected NPCs standing in the room.
	if actor.IsPlayer() && mobs.CheckPlayerHarm(mobs.GetInstance(mId)).Blocked() {
		return false
	}
	// A wild mob caster's area harm spares its allies (#480), so an ally is
	// no target: with only allies here the cast is refused rather than
	// begun, committed and fizzled.
	if !actor.IsPlayer() {
		caster, target := mobs.GetInstance(actor.GetMobInstanceId()), mobs.GetInstance(mId)
		if caster != nil && target != nil && caster.AreaHarmSpares(target) {
			return false
		}
	}
	return true
}
