package usercommands

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Assist attacks whatever a party member is currently fighting.
// Usage: assist          — assist party leader
//
//	assist <name>   — assist a specific party member
func Assist(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	partyInfo := parties.Get(user.UserId)
	if partyInfo == nil {
		refusal.NotInParty(user)
		return true, nil
	}

	// Determine which party member to assist
	var assistTarget *users.UserRecord

	if rest == `` {
		assistTarget = assistDefault(partyInfo, user)
	} else {
		assistTarget = assistMemberNamed(partyInfo, user.UserId, rest)
	}

	if assistTarget == nil {
		user.SendText(messaging.CategoryRefusal, `No party member found to assist.`)
		return true, nil
	}

	if !assistTarget.Character.IsInCombat() {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="username">%s</ansi> is not fighting anyone.`, assistTarget.Character.Name))
		return true, nil
	}

	if assistTarget.Character.RoomId != user.Character.RoomId {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="username">%s</ansi> is not here.`, assistTarget.Character.Name))
		return true, nil
	}

	// Attack whatever they're fighting
	if mobInstId := assistTarget.Character.EngagedTarget().MobInstanceId; mobInstId > 0 {
		if m := mobs.GetInstance(mobInstId); m != nil {
			return Attack(fmt.Sprintf("#%d", mobInstId), user, room, flags)
		}
	}

	if targetUserId := assistTarget.Character.EngagedTarget().UserId; targetUserId > 0 {
		if p := users.GetByUserId(targetUserId); p != nil {
			return Attack(fmt.Sprintf("@%d", targetUserId), user, room, flags)
		}
	}

	user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="username">%s</ansi>'s target is no longer here.`, assistTarget.Character.Name))
	return true, nil
}

// assistDefault is whom a bare assist helps: the party leader, or for the
// leader the first member fighting in the same room; nil when none. The
// touch deck's More > People > Assist reads it too (plan 3b-1c-2).
func assistDefault(partyInfo *parties.Party, user *users.UserRecord) *users.UserRecord {
	if !partyInfo.IsLeader(user.UserId) {
		return users.GetByUserId(partyInfo.LeaderUserId)
	}
	for _, memberId := range partyInfo.UserIds {
		if memberId == user.UserId {
			continue
		}
		if member := users.GetByUserId(memberId); member != nil && member.Character.IsInCombat() && member.Character.RoomId == user.Character.RoomId {
			return member
		}
	}
	return nil
}

// assistMemberNamed is the party member "assist <name>" assists: the first
// member but the player, in party order, whose name starts with name
// (matchesName); nil when none does. The touch deck's Assist slot reads it
// too, so its line runs what the button shows (plan 3c K9).
func assistMemberNamed(partyInfo *parties.Party, userId int, name string) *users.UserRecord {
	for _, memberId := range partyInfo.UserIds {
		if memberId == userId {
			continue
		}
		if member := users.GetByUserId(memberId); member != nil && matchesName(member.Character.Name, name) {
			return member
		}
	}
	return nil
}

// matchesName does a case-insensitive prefix match on a character name.
func matchesName(charName string, input string) bool {
	if len(input) > len(charName) {
		return false
	}
	for i := range input {
		if (input[i] | 0x20) != (charName[i] | 0x20) {
			return false
		}
	}
	return true
}
