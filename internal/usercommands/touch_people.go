package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > People (spec 3b section 2 and its 2026-12-12 amendment, plan
// 3b-1c-2): the party, following, and who is online. Each button sends the
// typed command and shows only while that command would do something for the
// player, which a button that names nobody checks again at the press
// (stillOffers). The people Invite and Follow list are bound by their ref and
// sight, as Shadow's are, and the command checks the rest. Split gold and the
// leader's tools are plan 3b-1c-3. Asleep the group is hidden
// (moreGroupShown).

// personAct is one People button that names nobody: a switch is two of
// them, keyed by what the press does, as Hood and Unhood are.
type personAct struct {
	key, label, aria, line string
	when                   func(u *users.UserRecord) bool
}

// People's buttons that name nobody, in deck order within their entry.
var (
	partyListAct  = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
	partyLeaveAct = []personAct{{`leave`, `Leave party`, `Leave your party`, `party leave`, inParty}}
	// The short words fit a phone's button (guard 7); the aria says it whole.
	autoAssistActs = []personAct{
		{`auto on`, `Auto: off`, `Party auto-assist is off. Turn it on`, `party autoattack on`, func(u *users.UserRecord) bool { return inParty(u) && !autoAssists(u) }},
		{`auto off`, `Auto: on`, `Party auto-assist is on. Turn it off`, `party autoattack off`, func(u *users.UserRecord) bool { return inParty(u) && autoAssists(u) }},
	}
	unfollowAct  = []personAct{{`unfollow`, `Unfollow`, `Stop following`, `follow stop`, followsSomeone}}
	onlineAct    = []personAct{{`online`, `Who's online`, `Who's online`, `online`, func(*users.UserRecord) bool { return true }}}
	followersAct = []personAct{
		{`followers on`, `Fol: off`, `Followers are off: others cannot follow you, your companions still do. Turn them on`, `set followers on`, func(u *users.UserRecord) bool { return u.Character.FollowersAreOff() }},
		{`followers off`, `Fol: on`, `Followers are on: others can follow you. Turn them off`, `set followers off`, func(u *users.UserRecord) bool { return !u.Character.FollowersAreOff() }},
	}
)

// spokenSwitches says a shortened switch whole, for People's own aria.
var spokenSwitches = strings.NewReplacer(`fol:`, `followers`, `auto:`, `auto-assist`)

// inParty reports whether u belongs to a party. parties.Get also returns a
// party u is only invited to, which is not one.
func inParty(u *users.UserRecord) bool {
	p := parties.Get(u.UserId)
	return p != nil && p.IsMember(u.UserId)
}

// answerItem is Accept or Decline while an invitation waits. It answers that
// party's invitation only: its key names the party's leader and its press
// check holds the party, so a tap never answers another one that came since.
func answerItem(word string) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		p := parties.Get(s.user.UserId)
		if p == nil || !p.Invited(s.user.UserId) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: word + `:@` + strconv.Itoa(p.LeaderUserId), Label: messaging.CapitalizeStart(word),
			Aria: messaging.CapitalizeStart(word) + ` the party invitation`, Line: `party ` + word,
			Holds: stillOffers(func(ctx *buttons.Context) bool {
				id := ctx.User.UserId
				return parties.Get(id) == p && p.Invited(id)
			})}, true
	}
}

// autoAssists reads the setting party autoattack writes: on unless "off".
func autoAssists(u *users.UserRecord) bool { return u.Character.GetSetting(`autoattack`) != `off` }

// followsSomeone reports whether `follow stop` would end a follow.
func followsSomeone(u *users.UserRecord) bool {
	_, ok := follow.Following(follow.Who{UserId: u.UserId})
	return ok
}

// personItem is the first of acts offered now.
func personItem(acts []personAct) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		for _, a := range acts {
			if a.when(s.user) {
				return buttons.Item{Key: a.key, Label: a.label, Aria: a.aria, Line: a.line,
					Holds: stillOffers(func(ctx *buttons.Context) bool { return a.when(ctx.User) })}, true
			}
		}
		return buttons.Item{}, false
	}
}

// stillOffers is a People button's press check (B31): what showed it holds.
func stillOffers(when func(*buttons.Context) bool) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return when(ctx) }
}

// canInvite is whom Invite lists: a player in no party and with no
// invitation waiting, as party invite requires.
func canInvite(_ *interactScan, c candidate) bool {
	id, player, ok := actions.FigureRef(c.ref)
	return ok && player && parties.Get(id) == nil
}

// inviteItem opens Invite for a party's leader, or a player in no party,
// while someone here can be invited.
func inviteItem(s *interactScan) (buttons.Item, bool) {
	p := parties.Get(s.user.UserId)
	if (p != nil && !p.IsLeader(s.user.UserId)) || len(s.selectFor(ruleInvite).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Invite`, Aria: `Invite someone to your party`, Opens: true, Sub: `invite`}, true
}

// inviteLevel picks whom to invite.
func inviteLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleInvite), ruleInvite.verb)
}

// followItem opens Follow while someone here can be made out.
func followItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(ruleFollow.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Follow`, Aria: `Follow someone`, Opens: true, Sub: `follow`}, true
}

// followLevel picks whom to follow.
func followLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleFollow), ruleFollow.verb)
}

// assistItem is Assist while a bare assist would join a fight here: it
// names the member assist picks, and its press is refused once that is
// someone else.
func assistItem(s *interactScan) (buttons.Item, bool) {
	m := assistNow(s.ctx)
	if m == nil {
		return buttons.Item{}, false
	}
	id := m.UserId
	return buttons.Item{Key: `assist:@` + strconv.Itoa(id), Label: `Assist`, Aria: `Assist ` + m.Character.Name, Line: `assist`,
		Holds: stillOffers(func(ctx *buttons.Context) bool {
			now := assistNow(ctx)
			return now != nil && now.UserId == id
		})}, true
}

// assistNow is the party member a bare assist would help in this room, nil
// when assist would refuse (the foe gone, hidden, or the room too dark for
// attack to aim) or the player fights that foe already.
func assistNow(ctx *buttons.Context) *users.UserRecord {
	u := ctx.User
	if !inParty(u) {
		return nil
	}
	m := assistDefault(parties.Get(u.UserId), u)
	if m == nil || !m.Character.IsInCombat() || m.Character.RoomId != u.Character.RoomId {
		return nil
	}
	foe := m.Character.EngagedTarget()
	if foe.IsZero() || foe == u.Character.CurrentCombatTarget() {
		return nil
	}
	ref := `#` + strconv.Itoa(foe.MobInstanceId)
	if foe.IsPlayer() {
		ref = `@` + strconv.Itoa(foe.UserId)
	}
	if !ctx.Visible().Sees(ref, messaging.SightShapes) {
		return nil
	}
	return m
}
