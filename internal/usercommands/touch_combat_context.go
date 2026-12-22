package usercommands

import (
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The touch deck's contextual slots in a fight (#779, touch arc spec 3
// section 9.1, D9, P27; plan 3c K9 to K11): two slots upright, three
// sideways, filled for the moment from a ranked list. A slot keeps its
// content while it still applies, so a button never moves under a thumb;
// once per fight a higher-ranked candidate left out takes contextual 2. The
// slots live in the fight record (buttons.Fight.Context and Swapped) and one
// build reads them once (Context.Memo, K20). Out of a fight Cancel comes
// forward in the other-exits cell (CellActing) when that cell has nothing
// else to offer (K11).

// init registers the contextual cells and the acting cell.
func init() {
	for slot := range contextCells {
		buttons.Register(contextProvider{slot: slot})
	}
	buttons.Register(actingProvider{})
}

// contextCells are the contextual cells in slot order (K1).
var contextCells = [...]string{buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// kindContextual is the contextual cells' shortcut kind; kindCancel the
// acting cell's (buttons.ShortcutKinds).
const (
	kindContextual = `contextual`
	kindCancel     = `cancel`
)

// combatContextMemo is the build memo key of the contextual plan (K20).
const combatContextMemo = `combat-context`

// contextual is one candidate for a contextual slot: its content key (the
// Face Key and the fight record's entry), what it shows, and its line,
// checked at the press.
type contextual struct {
	key, label, aria string
	dim              bool
	long             bool
	longTrigger      bool
	opens            bool
	line             func(ctx *buttons.Context) (string, bool)
	trigger          func(ctx *buttons.Context) (*users.UserTrigger, bool)
	level            func(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool)
}

// contextCandidates are the candidates that apply now, highest rank first
// (K9, D9, P27): Cancel while acting, active renew offers in chronological
// drop order (oldest-first), then Taunt, Assist, and a healing potion.
func contextCandidates(ctx *buttons.Context) []contextual {
	out := make([]contextual, 0, 6)
	if cand, ok := cancelCandidate(ctx); ok {
		out = append(out, cand)
	}
	out = append(out, renewCandidates(ctx)...)
	for _, c := range [...]func(*buttons.Context) (contextual, bool){tauntCandidate, assistCandidate, potionCandidate} {
		if cand, ok := c(ctx); ok {
			out = append(out, cand)
		}
	}
	return out
}

// renewCandidates returns active renew offers in chronological drop order
// (oldest-first per P27; buttons.RenewOffers returns newest-first).
func renewCandidates(ctx *buttons.Context) []contextual {
	if ctx == nil || ctx.User == nil {
		return nil
	}
	offers := buttons.RenewOffers(ctx.User.UserId, util.GetRoundCount())
	if len(offers) == 0 {
		return nil
	}
	out := make([]contextual, 0, len(offers))
	for i := len(offers) - 1; i >= 0; i-- {
		ro := offers[i]
		face := renewOfferFace(ctx, ro)
		key := face.Key
		out = append(out, contextual{
			key:         key,
			label:       face.Label,
			aria:        face.Aria,
			long:        face.Long,
			longTrigger: face.LongTrigger,
			opens:       face.Opens,
			line: func(c *buttons.Context) (string, bool) {
				live, ok := renewOfferByKey(c, key)
				if !ok {
					return ``, false
				}
				return live.Line, true
			},
			trigger: func(c *buttons.Context) (*users.UserTrigger, bool) {
				live, ok := renewOfferByKey(c, key)
				if !ok {
					return nil, false
				}
				return renewTriggerSpec(live), true
			},
			level: func(c *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
				if c == nil || !c.ScreenReader || len(d.Path) > 0 {
					return buttons.LevelFace{}, false
				}
				live, ok := renewOfferByKey(c, d.Key)
				if !ok {
					return buttons.LevelFace{}, false
				}
				return renewLevelFace(live), true
			},
		})
	}
	return out
}

// contextSlots is how many contextual slots ctx's grid places.
func contextSlots(ctx *buttons.Context) int {
	n := 0
	for _, c := range contextCells {
		if c == buttons.CellContext3 {
			if buttons.HasContext3(ctx) {
				n++
			}
			continue
		}
		if _, ok := buttons.CellIndex(ctx.Deck, c); ok {
			n++
		}
	}
	return n
}

// contextPlan is what each contextual slot shows this build, in slot order;
// the zero contextual is an empty slot.
func contextPlan(ctx *buttons.Context) []contextual {
	return ctx.Memo(combatContextMemo, func() any { return planContext(ctx) }).([]contextual)
}

// planContext fills the slots (K9, P27) and records them in the fight
// record: each slot keeps its content while it still applies; each
// candidate not shown takes the lowest empty slot in rank order; then, once
// per fight, the highest-ranked candidate still left out takes contextual 2
// when it outranks what is there. Out of a fight it is nil.
func planContext(ctx *buttons.Context) []contextual {
	u := ctx.User
	n := contextSlots(ctx)
	if n == 0 || u == nil || u.Character == nil || !u.Character.IsInCombat() {
		return nil
	}
	cands := contextCandidates(ctx)
	rank := func(key string) int {
		return slices.IndexFunc(cands, func(c contextual) bool { return c.key == key })
	}
	f, _ := buttons.FightOf(u.UserId)
	shown := make([]contextual, n)
	used := make([]bool, len(cands))
	for i := 0; i < n && i < len(f.Context); i++ {
		if r := rank(f.Context[i]); f.Context[i] != `` && r >= 0 {
			shown[i], used[r] = cands[r], true
		}
	}
	for r, c := range cands {
		if used[r] {
			continue
		}
		if i := slices.IndexFunc(shown, func(s contextual) bool { return s.key == `` }); i >= 0 {
			shown[i], used[r] = c, true
		}
	}
	if !f.Swapped && n >= 2 {
		if r := slices.Index(used, false); r >= 0 && r < rank(shown[1].key) {
			shown[1], f.Swapped = cands[r], true
		}
	}
	f.Context = make([]string, n)
	for i, s := range shown {
		f.Context[i] = s.key
	}
	buttons.SetFight(u.UserId, f)
	return shown
}

// contextProvider fills one contextual cell with the plan's content for its
// slot; the cell is empty when the slot is.
type contextProvider struct{ slot int }

// Slot is the contextual cell of this slot.
func (p contextProvider) Slot() string { return contextCells[p.slot] }

// Kind is the contextual shortcut kind.
func (contextProvider) Kind() string { return kindContextual }

// content is the slot's candidate, ok false for an empty slot.
func (p contextProvider) content(ctx *buttons.Context) (contextual, bool) {
	plan := contextPlan(ctx)
	if p.slot >= len(plan) || plan[p.slot].key == `` {
		return contextual{}, false
	}
	return plan[p.slot], true
}

// Face shows the slot's content, keyed by it, so new content gets a new id.
func (p contextProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	c, ok := p.content(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	return buttons.Face{
		Label:       c.label,
		Aria:        c.aria,
		Key:         c.key,
		Dim:         c.dim,
		Long:        c.long,
		LongTrigger: c.longTrigger,
		Opens:       c.opens,
	}, true
}

// Line is the content's line, checked at the press.
func (p contextProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	c, ok := p.content(ctx)
	if !ok || (long && c.longTrigger) {
		return ``, false
	}
	return c.line(ctx)
}

// LongTrigger returns the server-owned trigger for a contextual renew offer.
func (p contextProvider) LongTrigger(ctx *buttons.Context) (*users.UserTrigger, bool) {
	c, ok := p.content(ctx)
	if !ok || c.trigger == nil {
		return nil, false
	}
	return c.trigger(ctx)
}

// Level opens the D30 two-item level for a screen-reader contextual renew offer.
func (p contextProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	c, ok := p.content(ctx)
	if !ok || c.level == nil {
		return buttons.LevelFace{}, false
	}
	return c.level(ctx, d)
}

// cancelCandidate is Cancel while the player is acting (K9; in a fight that
// is nearly always a cast, since craft, salvage and disenchant cannot start
// in one).
func cancelCandidate(ctx *buttons.Context) (contextual, bool) {
	if !ctx.User.Character.IsActing() {
		return contextual{}, false
	}
	return contextual{key: `cancel`, label: `Cancel`, aria: `Stop what you are doing`, line: cancelLine}, true
}

// cancelLine cancels while the player is still acting.
func cancelLine(ctx *buttons.Context) (string, bool) {
	return `cancel`, ctx.User.Character.IsActing()
}

// tauntCandidate is Taunt while someone else holds the player's foe (K9,
// S10): see tauntApplies. It dims while the special-move timer runs, as the
// moves do (K7).
func tauntCandidate(ctx *buttons.Context) (contextual, bool) {
	if !tauntApplies(ctx) {
		return contextual{}, false
	}
	return contextual{key: `taunt`, label: `Taunt`, aria: `Taunt your foe`,
		dim: !actions.SpecialMoveReady(ctx.User.Character), line: tauntLine}, true
}

// tauntApplies reports whether a taunt would pull the foe's aim: the
// player can taunt at all (actions.MoveAvailable's taunt check, the one
// statement of the silence gate ExecuteTaunt and CommandIsReady apply,
// combat_taunt.go:145), and the player's combat target is a creature in
// this room, in a fight aimed at someone other than the player (the pull
// rule, combat_taunt.go:341-357).
func tauntApplies(ctx *buttons.Context) bool {
	if !actions.MoveAvailable(actions.NewUserActorInRoom(ctx.User, ctx.Room), `taunt`) {
		return false
	}
	c := ctx.User.Character
	id := c.CurrentCombatTarget().MobInstanceId
	if id <= 0 {
		return false
	}
	foe := mobs.GetInstance(id)
	if foe == nil || foe.Character.RoomId != ctx.Room.RoomId {
		return false
	}
	held := foe.Character.CurrentCombatTarget()
	return !held.IsZero() && held.UserId != ctx.User.UserId
}

// tauntLine taunts bare (in a fight a bare taunt keeps the target, S6) while
// the pull still applies.
func tauntLine(ctx *buttons.Context) (string, bool) { return `taunt`, tauntApplies(ctx) }

// assistCandidate is Assist (K9, R12): see assistMember. Its key names the
// member, and its line names them as assist resolves a name.
func assistCandidate(ctx *buttons.Context) (contextual, bool) {
	m := assistMember(ctx)
	if m == nil {
		return contextual{}, false
	}
	memberId := m.UserId
	return contextual{key: `assist:@` + strconv.Itoa(memberId), label: `Assist`, aria: `Assist ` + m.Character.Name,
		line: func(ctx *buttons.Context) (string, bool) {
			now := assistMember(ctx)
			if now == nil || now.UserId != memberId {
				return ``, false
			}
			return `assist ` + now.Character.Name, true
		}}, true
}

// assistMember is the party member the Assist slot offers: the player is in
// a party with auto-attack off (the character setting party autoattack
// writes, S20), and a member in this room is in an engaged fight with a foe
// the player is not fighting; the first such member in party order whose
// name assist resolves back to them (assistMemberNamed). nil when none.
func assistMember(ctx *buttons.Context) *users.UserRecord {
	u := ctx.User
	p := parties.Get(u.UserId)
	if p == nil || u.Character.GetSetting(`autoattack`) != `off` {
		return nil
	}
	mine := u.Character.CurrentCombatTarget()
	for _, id := range p.UserIds {
		if id == u.UserId {
			continue
		}
		m := users.GetByUserId(id)
		if m == nil || m.Character.RoomId != u.Character.RoomId || !m.Character.IsInCombat() {
			continue
		}
		theirs := m.Character.EngagedTarget()
		if theirs.IsZero() || theirs == mine {
			continue
		}
		if named := assistMemberNamed(p, u.UserId, m.Character.Name); named == nil || named.UserId != m.UserId {
			continue
		}
		return m
	}
	return nil
}

// potionCandidate is the first healing potion the player carries (K10,
// actions.FirstHealingPotion: actions.IsHealingPotion in quaff's own search
// order, the bandolier and then the backpack, skipping a potion a worn
// ambient bandolier already sustains, which quaff refuses), so the line
// quaffs the item the button names: "quaff !<ItemId>:<uuid>" names that one
// item (S23). Its key names the item, so the slot's id changes with the
// potion.
func potionCandidate(ctx *buttons.Context) (contextual, bool) {
	it, ok := actions.FirstHealingPotion(ctx.User.Character)
	if !ok {
		return contextual{}, false
	}
	ref := it.ShorthandId()
	holds := carriedAnywhere(ref)
	return contextual{key: `potion:` + it.UUID.String(), label: `Potion`,
		aria: `Quaff ` + it.DisplayNameFor(ctx.User.UserId),
		line: func(ctx *buttons.Context) (string, bool) {
			// Defence in depth: a press rebuilds the plan from a fresh
			// context, so a potion no longer carried drops from the plan
			// first and this cannot fire today; it guards a future memo
			// that outlives one build.
			if !holds(ctx) {
				return ``, false
			}
			return `quaff ` + ref, true
		}}, true
}

// actingProvider fills CellActing out of a fight (K11): Cancel while the
// player is acting, only when the room has no other exit for them, so the
// other-exits cell gives up nothing. Otherwise Cancel stays in Attack's long
// level.
type actingProvider struct{}

// Slot is the acting cell.
func (actingProvider) Slot() string { return buttons.CellActing }

// Kind is the cancel shortcut kind.
func (actingProvider) Kind() string { return kindCancel }

// Face is Cancel while acting with no other exit; it reads the exits only
// while acting, so a free round costs one field read (guard 9).
func (actingProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if !ctx.User.Character.IsActing() || buttons.HasOtherExits(ctx) {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: `Cancel`, Aria: `Stop what you are doing`, Key: `cancel`}, true
}

// Line cancels while the player is still acting.
func (actingProvider) Line(ctx *buttons.Context, _ bool) (string, bool) { return cancelLine(ctx) }

// Level opens nothing.
func (actingProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
