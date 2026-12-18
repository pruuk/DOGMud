package follow

// setting.go: the Followers setting on the engine (spec 1.3 step 4, section
// 2). followersOff is the one gate every consumer asks; FollowersSet runs at
// the moment a player turns it off or on; PartyJoined and PartyLeaderChanged
// run at every party join and leader change (V67).

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/actions"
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
// the one-room catch-ups u leads end, but an unsensed shadower's. Companions
// are never held (owner, 2026-12-16), so nothing here touches them. No link
// ends either way, except the shadow of someone u has sensed, which ends at
// off.
func FollowersSet(u *users.UserRecord) {
	if u == nil {
		return
	}
	leader := Who{UserId: u.UserId}
	off := u.Character.FollowersAreOff()
	if off {
		actions.ShakeOffSensedShadowers(u)
		dropHeldCatchUps(leader)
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

// PartyInvited runs after leader invited someone to their party: a leader
// with Followers off is warned that the party will stay put when they leave
// (owner, 2026-12-16, F3b hands-on test: "Ann should get the warning when
// they do the invite command").
func PartyInvited(leader *users.UserRecord) {
	if leader != nil && followersOff(Who{UserId: leader.UserId}) {
		leader.SendText(messaging.CategoryGroup, FollowersOffNewLeaderLine)
	}
}

// PartyJoined runs after uid joined p (spec section 2, "Joins and new
// leaders"; V67): the joiner reads the off line when the leader has Followers
// off, even one who already follows the leader by `follow` (owner,
// 2026-12-16, F3b hands-on test: "Bea should get [the warning] when they
// accept"). Under an on leader they walk as any member does, which is what a
// joiner expects: no line.
func PartyJoined(p *parties.Party, uid int) {
	if p == nil || p.LeaderUserId == 0 || uid == p.LeaderUserId {
		return
	}
	if followersOff(Who{UserId: p.LeaderUserId}) {
		if u := users.GetByUserId(uid); u != nil {
			u.SendText(messaging.CategoryGroup, FollowersOffPartyLine)
		}
	}
}

// PartyLeaderChanged runs after p's leader changed from oldLeaderId (a
// promotion, the leader leaving or kicked, the leader's logout). Lines go
// only to those whose walking changed: when the old and new leader's
// settings differ, every member but the two leaders reads the new leader's
// line. The old leader, if still a member, is treated as a joiner: they read
// the off line when the new leader has Followers off. An old leader no
// longer loaded counts as on. A party the change disbanded, or one with no
// leader, reads nothing. A new leader whose own setting is off reads
// FollowersOffNewLeaderLine, since the setting may date from long ago and
// the party now waits on it (owner, 2026-12-16, F3b review: "B").
func PartyLeaderChanged(p *parties.Party, oldLeaderId int) {
	if p == nil || p.LeaderUserId == 0 || p.LeaderUserId == oldLeaderId {
		return
	}
	newOff := followersOff(Who{UserId: p.LeaderUserId})
	if newOff {
		if u := users.GetByUserId(p.LeaderUserId); u != nil {
			u.SendText(messaging.CategoryGroup, FollowersOffNewLeaderLine)
		}
	}
	if newOff != followersOff(Who{UserId: oldLeaderId}) {
		for _, uid := range p.GetMembers() {
			if uid == p.LeaderUserId || uid == oldLeaderId {
				continue
			}
			if u := users.GetByUserId(uid); u != nil {
				u.SendText(messaging.CategoryGroup, partyLine(newOff))
			}
		}
	}
	if p.IsMember(oldLeaderId) {
		PartyJoined(p, oldLeaderId)
	}
}

// partyLine is the party members' line for a leader whose Followers setting
// is now off (true) or on.
func partyLine(off bool) string {
	if off {
		return FollowersOffPartyLine
	}
	return FollowersOnPartyLine
}
