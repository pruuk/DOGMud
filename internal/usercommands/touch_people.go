package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > People (spec 3b section 2 and its 2026-12-12 amendment, plan
// 3b-1c-2): following, helping in a fight, and who is online. The party has
// its own menu (touch_party.go). Each button sends the typed command and
// shows only while that command would do something for the player, which a
// button that names nobody checks again at the press (stillOffers). The
// people Follow lists are bound by their ref and sight, as Shadow's are, and
// the command checks the rest. Asleep the group is hidden (moreGroupShown).

// personAct is one People or Party button that names nobody: a switch is two of
// them, keyed by what the press does, as Hood and Unhood are.
type personAct struct {
	key, label, aria, line string
	when                   func(u *users.UserRecord) bool
}

// People's buttons that name nobody, in deck order within their entry.
var (
	unfollowAct  = []personAct{{`unfollow`, `Unfollow`, `Stop following`, `follow stop`, followsSomeone}}
	onlineAct    = []personAct{{`online`, `Who's online`, `Who's online`, `online`, func(*users.UserRecord) bool { return true }}}
	followersAct = []personAct{
		{`followers on`, `Fol: off`, `Followers are off: others cannot follow you, your companions still do. Turn them on`, `set followers on`, func(u *users.UserRecord) bool { return u.Character.FollowersAreOff() }},
		{`followers off`, `Fol: on`, `Followers are on: others can follow you. Turn them off`, `set followers off`, func(u *users.UserRecord) bool { return !u.Character.FollowersAreOff() }},
	}
)

// spokenSwitches says a shortened switch whole, for its group's own aria.
var spokenSwitches = strings.NewReplacer(`fol:`, `followers`, `auto:`, `auto-assist`)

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

// stillOffers is a People or Party button's press check (B31): what showed it holds.
func stillOffers(when func(*buttons.Context) bool) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return when(ctx) }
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
