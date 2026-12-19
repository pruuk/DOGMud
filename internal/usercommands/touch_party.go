package usercommands

import (
	"fmt"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > Party (owner 2026-12-18: a menu of its own beside People, plans
// 3b-1c-2 and 3b-1c-3): the player's own side, the shared gold, and the
// leader's tools. Its buttons follow People's rules (touch_people.go), and
// each acts on the one party it was shown for. Asleep the group is hidden
// (moreGroupShown).

// Party's buttons that name nobody.
var (
	partyListAct = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
	// The short words fit a phone's button (guard 7); the aria says it whole.
	autoAssistActs = []personAct{
		{`auto on`, `Auto: off`, `Party auto-assist is off. Turn it on`, `party autoattack on`, func(u *users.UserRecord) bool { return inParty(u) && !autoAssists(u) }},
		{`auto off`, `Auto: on`, `Party auto-assist is on. Turn it off`, `party autoattack off`, func(u *users.UserRecord) bool { return inParty(u) && autoAssists(u) }},
	}
)

// inParty reports whether u belongs to a party. parties.Get also returns a
// party u is only invited to, which is not one.
func inParty(u *users.UserRecord) bool {
	p := parties.Get(u.UserId)
	return p != nil && p.IsMember(u.UserId)
}

// onePartyItem is Accept, Decline, Leave, Disband or Split gold while shows
// holds for the player. It acts on that party only: its key names the party's leader and its press
// check holds the party, so a tap never acts on another one that came since.
func onePartyItem(word, label, aria string, shows func(p *parties.Party, id int) bool) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		p := parties.Get(s.user.UserId)
		if p == nil || !shows(p, s.user.UserId) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: word + `:@` + strconv.Itoa(p.LeaderUserId), Label: label, Aria: aria, Line: `party ` + word,
			Holds: stillOffers(func(ctx *buttons.Context) bool {
				id := ctx.User.UserId
				return parties.Get(id) == p && shows(p, id)
			})}, true
	}
}

// autoAssists reads the setting party autoattack writes: on unless "off".
func autoAssists(u *users.UserRecord) bool { return u.Character.GetSetting(`autoattack`) != `off` }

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

// mayLead reports whether id may kick, promote, set the loot rule or disband
// now: the leader, while nobody in the party fights, as the commands require.
func mayLead(p *parties.Party, id int) bool { return p.IsLeader(id) && !partyFights(p) }

// mayLeave reports whether id may leave p now: a member not in a fight.
func mayLeave(p *parties.Party, id int) bool {
	u := users.GetByUserId(id)
	return p.IsMember(id) && u != nil && !fightsNow(u)
}

// holdsGold reports whether id may split p's gold now: a member, while the
// pool holds some.
func holdsGold(p *parties.Party, id int) bool { return p.IsMember(id) && p.GoldPool > 0 }

// ledParty is the party the player may lead now (mayLead), nil for none.
func ledParty(u *users.UserRecord) *parties.Party {
	if p := parties.Get(u.UserId); p != nil && mayLead(p, u.UserId) {
		return p
	}
	return nil
}

// memberVerb is a leader's command on one member: Kick or Promote.
type memberVerb struct{ word, label, aria, each string }

var (
	// kickVerb is Kick, by party kick.
	kickVerb = memberVerb{`kick`, `Kick`, `Remove someone from the party`, `Kick %s from the party`}
	// promoteVerb is Promote, by party promote.
	promoteVerb = memberVerb{`promote`, `Promote`, `Make someone else the party leader`, `Make %s the party leader`}
)

// buttons is one button per other member of p the command can find, in the
// party's own order, wherever they are: party list names them all. Each is
// refused once the player may not lead p now or the name finds someone else.
func (v memberVerb) buttons(p *parties.Party) []buttons.Item {
	out := []buttons.Item{}
	for _, id := range p.GetMembers() {
		u := users.GetByUserId(id)
		if u == nil || p.IsLeader(id) {
			continue
		}
		name := u.Character.Name
		finds := func() bool {
			found, _, ok := findPartyMemberByName(p, name)
			return ok && found == id
		}
		if !finds() {
			continue
		}
		out = append(out, buttons.Item{Key: v.word + `:@` + strconv.Itoa(id), Label: name, Aria: fmt.Sprintf(v.each, name),
			Line:  `party ` + v.word + ` ` + name,
			Holds: stillOffers(func(ctx *buttons.Context) bool { return ledParty(ctx.User) == p && finds() })})
	}
	return out
}

// item opens the verb's list for a leader with another member to pick.
func (v memberVerb) item(s *interactScan) (buttons.Item, bool) {
	p := ledParty(s.user)
	if p == nil || len(v.buttons(p)) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: v.label, Aria: v.aria, Opens: true, Sub: v.word}, true
}

// level is the verb's list.
func (v memberVerb) level(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	p := ledParty(s.user)
	if p == nil || len(rest) > 0 {
		return buttons.LevelFace{}, false
	}
	items := v.buttons(p)
	return buttons.LevelFace{Items: items}, len(items) > 0
}

// lootRules are party loot's three modes, with the words the buttons use.
var lootRules = []struct{ mode, label, short, aria string }{
	{`ffa`, `Anyone`, `anyone`, `Anyone may loot a corpse`},
	{`roundrobin`, `Take turns`, `turns`, `Members take turns to loot`},
	{`leaderhold`, `Leader only`, `leader`, `Only the leader may loot`},
}

// lootRuleItem opens Loot for the party's leader and says the rule now.
func lootRuleItem(s *interactScan) (buttons.Item, bool) {
	p := ledParty(s.user)
	if p == nil {
		return buttons.Item{}, false
	}
	for _, r := range lootRules {
		if r.mode == lootModeOf(p) {
			return buttons.Item{Label: `Loot: ` + r.short, Aria: `Party loot rule. ` + r.aria + `. Change it`, Opens: true, Sub: `loot`}, true
		}
	}
	return buttons.Item{}, false
}

// lootRuleLevel is Loot's three choices.
func lootRuleLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	p := ledParty(s.user)
	if p == nil || len(rest) > 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{}
	for _, r := range lootRules {
		lf.Items = append(lf.Items, buttons.Item{Key: r.mode, Label: r.label, Aria: r.aria, Line: `party loot ` + r.mode,
			Holds: stillOffers(func(ctx *buttons.Context) bool { return ledParty(ctx.User) == p })})
	}
	return lf, true
}
