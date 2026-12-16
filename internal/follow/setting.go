package follow

// setting.go: the Followers setting on the engine (spec 1.3 step 4, section
// 2). followersOff is the one gate every consumer asks; FollowersSet runs at
// the moment a player turns it off or on; PartyJoined and PartyLeaderChanged
// run at every party join and leader change (V67).

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// followersOff: leader is a player whose Followers setting is off. A mob
// leader never is.
func followersOff(leader Who) bool {
	u := leader.User()
	return u != nil && u.Character.FollowersAreOff()
}

// FollowersSet runs after `set followers` changed u's setting (spec section
// 2, "At off" and "At on"): the lines to u's party members and `follow`
// followers (players; a party member reads only the party line), and at off
// the one-room catch-ups u leads end. Companions are never held (owner,
// 2026-12-16), so nothing here touches them. No link ends either way.
func FollowersSet(u *users.UserRecord) {
	if u == nil {
		return
	}
	leader := Who{UserId: u.UserId}
	off := u.Character.FollowersAreOff()
	if off {
		dropCatchUpsLedBy(leader)
	}
	told := map[int]bool{}
	if p := parties.Get(u.UserId); p != nil && p.LeaderUserId == u.UserId {
		for _, uid := range p.GetMembers() {
			if uid == u.UserId {
				continue
			}
			if m := users.GetByUserId(uid); m != nil {
				m.SendText(messaging.CategoryGroup, partyLine(off))
				told[uid] = true
			}
		}
	}
	format := followersOnFollowLine
	if off {
		format = followersOffFollowLine
	}
	for _, w := range getFollowers(leader) {
		f := w.User()
		if f == nil || told[w.UserId] {
			continue
		}
		name := u.Character.Name
		// CategoryEmote, as every follow line to another player (B40, rule N1).
		f.SendText(messaging.CategoryEmote, messaging.CapitalizeStart(messaging.HideNames(
			fmt.Sprintf(format, `<ansi fg="username">`+name+`</ansi>`), []string{name}, readerSight(f))))
	}
}

func partyLine(off bool) string {
	if off {
		return FollowersOffPartyLine
	}
	return FollowersOnPartyLine
}
