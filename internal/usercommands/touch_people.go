package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/state"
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
	partyListAct = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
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

// onePartyItem is Accept, Decline or Leave while shows holds for the player.
// It acts on that party only: its key names the party's leader and its press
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

// assistItem is Assist while a bare assist would join a fight here. Its
// press is refused once assist would help someone else or fight another foe.
func assistItem(s *interactScan) (buttons.Item, bool) {
	m, foe := assistNow(s.ctx)
	if m == nil {
		return buttons.Item{}, false
	}
	ref, who := `@`+strconv.Itoa(m.UserId), `your party`
	if s.ctx.Visible().Sees(ref, messaging.SightFull) {
		who = m.Character.Name // only a member the player can make out is named
	}
	return buttons.Item{Key: `assist:` + ref, Label: `Assist`, Aria: `Assist ` + who, Line: `assist`,
		Holds: stillOffers(func(ctx *buttons.Context) bool {
			nowM, nowFoe := assistNow(ctx)
			return nowM == m && nowFoe == foe
		})}, true
}

// assistNow is the party member a bare assist would help in this room and the
// foe it would attack; a nil member when assist would refuse (the foe gone,
// hidden, one attack turns down, or the room too dark to aim) or the player
// fights that foe already.
func assistNow(ctx *buttons.Context) (*users.UserRecord, state.ActorRef) {
	none := state.ActorRef{}
	u := ctx.User
	if !inParty(u) {
		return nil, none
	}
	m := assistDefault(parties.Get(u.UserId), u)
	if m == nil || !m.Character.IsInCombat() || m.Character.RoomId != u.Character.RoomId {
		return nil, none
	}
	foe := m.Character.EngagedTarget()
	if foe.IsZero() || foe == u.Character.CurrentCombatTarget() {
		return nil, none
	}
	ref := `#` + strconv.Itoa(foe.MobInstanceId)
	if foe.IsPlayer() {
		ref = `@` + strconv.Itoa(foe.UserId)
	}
	if !ctx.Visible().Sees(ref, messaging.SightShapes) {
		return nil, none
	}
	// A shape keeps the button: hiding it would tell what the figure is (B40).
	if ctx.Visible().Sees(ref, messaging.SightFull) && attackTurnsDown(ctx, foe) {
		return nil, none
	}
	return m, foe
}

// attackTurnsDown reports whether attack refuses this foe to the player.
func attackTurnsDown(ctx *buttons.Context, foe state.ActorRef) bool {
	if !foe.IsPlayer() {
		return mobs.CheckPlayerHarm(mobs.GetInstance(foe.MobInstanceId)) != mobs.HarmAllowed
	}
	p := users.GetByUserId(foe.UserId)
	return p == nil || ctx.Room.CanPvp(ctx.User, p) != nil || parties.Get(ctx.User.UserId).IsMember(foe.UserId)
}
