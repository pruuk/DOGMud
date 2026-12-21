package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/state"
)

// The touch deck's Attack button (#779, touch arc spec 3 section 7.2; plan
// 3c K13, K15). Out of a fight a tap
// attacks the one creature seen at full sight that is hostile to the
// player (actions.HostileTo), else opens the pick. The pick lists, as
// Consider does (plan 3a-2 B40), every figure made out only as a shape,
// players and companions included, by its "Figure #N" label, and at full
// sight every creature the player may attack (mobs.CheckPlayerHarm),
// hostile ones first, never a player. In a fight a tap opens the moves with
// one foe and the pick, as target switches, with several. The long press
// always opens the moves: each special attack the character can do, then
// Cancel while acting. A screen reader has no long
// press (D30), so there the tap opens and its level ends with a "Special
// attacks" item (O7; path step moves). It reads the room through the
// Interact scan (labels, things, pick), so its names and cells are
// Interact's.

// init registers Attack.
func init() { buttons.Register(attackProvider{}) }

// movesStep is the path step of the moves level reached by a tap on a
// screen reader (D30).
const movesStep = `moves`

// attackProvider fills the Attack role.
type attackProvider struct{}

// Slot is the Attack role.
func (attackProvider) Slot() string { return buttons.RoleAttack }

// Kind is empty: Attack is a role.
func (attackProvider) Kind() string { return `` }

// attackScan is one build's view for Attack: the Interact scan, whose
// selector holds what Attack's picks list (ruleAttack, K15). It reads
// nothing when built: a face counts the list (countOf, oneHostileRef) and
// a level selects it (selectFor), so a round's top build makes no list
// (P4).
type attackScan struct {
	*interactScan
}

// newAttackScan is ctx's Attack scan on the build's one interactScan.
func newAttackScan(ctx *buttons.Context) *attackScan {
	return &attackScan{interactScan: interactScanOf(ctx)}
}

// attackScanMemo is the build memo key of Attack's scan (K30).
const attackScanMemo = `attack-scan`

// attackScanOf is ctx's Attack scan, built once per context (K30): Attack's
// face and the move cells out of a fight read the same one, so a round scans
// the room for them once (guard 9). A press's fresh context scans again.
func attackScanOf(ctx *buttons.Context) *attackScan {
	return ctx.Memo(attackScanMemo, func() any { return newAttackScan(ctx) }).(*attackScan)
}

// foes counts the figures here fighting the player or hostile to them (K13,
// P26): the hostile creatures of Attack's list, and any other figure it
// lists in the player's Attackers.
func (s *attackScan) foes() int {
	n := 0
	attackers := s.user.Character.Attackers()
	for _, c := range s.selectFor(ruleAttack).list {
		if c.hostile {
			n++
			continue
		}
		id, player, ok := actions.FigureRef(c.ref)
		if !ok {
			continue
		}
		ref := state.ActorRef{MobInstanceId: id}
		if player {
			ref = state.ActorRef{UserId: id}
		}
		if slices.Contains(attackers, ref) {
			n++
		}
	}
	return n
}

// hasMoves reports whether the moves level lists something (movesLevel):
// Cancel while acting, or a move the character can do. In a fight it is
// true without asking: every playable species has a special attack its
// body can always do (O24, internal/guards/playable_species_moves_guard_test.go),
// so the level is never empty there. It builds no labels, so a round's Face
// may ask it (guard 9).
func (s *attackScan) hasMoves() bool {
	if s.combat || s.user.Character.IsActing() {
		return true
	}
	actor := actions.NewUserActorInRoom(s.user, s.room)
	for _, m := range actions.PlayerMoves {
		if actions.MoveAvailable(actor, m.Verb) {
			return true
		}
	}
	return false
}

// anyMoveLit reports whether the moves level lists a lit move out of a
// fight: the special-move timer free (K7) and a move the character can do
// (actions.MoveAvailable: only moves it has, owner 2026-12-08) whose item
// is not dim for want of someone to aim at (moveItem). It counts the room
// only once the timer is free, and moveItem counts, never selects (P4).
func (s *attackScan) anyMoveLit() bool {
	if !actions.SpecialMoveReady(s.user.Character) {
		return false
	}
	actor := actions.NewUserActorInRoom(s.user, s.room)
	for _, m := range actions.PlayerMoves {
		if actions.MoveAvailable(actor, m.Verb) && !s.moveItem(m, false).Dim {
			return true
		}
	}
	return false
}

// movesTap reports whether the tap out of a fight opens the moves: no one
// here to attack, and a move under the long press lit (anyMoveLit). A
// screen reader's tap has its own rule (srTapOpens).
func (s *attackScan) movesTap() bool {
	return !s.combat && !s.ctx.ScreenReader && s.countOf(foeKey) == 0 && s.anyMoveLit()
}

// srTapOpens reports whether a screen reader's tap level (tapLevel) lists
// something: a fight, a figure to pick, or the moves.
func (s *attackScan) srTapOpens() bool {
	return s.combat || s.countOf(foeKey) > 0 || s.hasMoves()
}

// Face (K13): out of a fight, with nothing to attack, a tap that opens the
// moves while one of them is lit (movesTap), else dim (the tap then runs a
// bare attack, which runs as typed and picks only a foe already fighting
// you or your party, P6); a tap that acts with one hostile creature, else a
// tap that opens the pick; in a fight the tap always opens. Owner ruling
// 2026-12-08, Cast's rule ("If you can cast at all ... you should have a lit
// up cast button") for Attack: "yes, same fix for Attack. Obviously only
// moves the character actually has, not ones they might acquire in some
// future where they get the mutations". So the face is dim only while
// nothing under it can be used: no one to attack and every move the
// character has dim (the special-move timer, or no one to aim at).
// The long press opens the moves when that level lists something (hasMoves),
// else the face carries none. A screen reader has no long press
// (D30): there the face carries none, and the tap opens whenever its level
// lists something, that level ending with the moves.
func (attackProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.Face{}, false
	}
	if ctx.State == buttons.StateCombat {
		// In a fight the tap always opens and the moves level is never
		// empty (hasMoves: every playable species has a special attack,
		// O24), so the face reads nothing from the room and a fight's
		// round build scans it for nothing (guard 9).
		f := buttons.Face{Label: `Attack`, Opens: true}
		if !ctx.ScreenReader {
			f.Long, f.LongOpens = true, true
		}
		return f, true
	}
	s := attackScanOf(ctx)
	if ctx.ScreenReader {
		opens := s.srTapOpens()
		return buttons.Face{Label: `Attack`, Opens: opens, Dim: !opens}, true
	}
	long := s.hasMoves()
	f := buttons.Face{Label: `Attack`, Opens: true, Long: long, LongOpens: long}
	switch {
	case s.combat:
	case s.countOf(foeKey) == 0:
		f.Opens = s.movesTap() // a lit move: the tap opens the moves
		f.Dim = !f.Opens
	default:
		if _, one := s.oneHostileRef(); one {
			f.Opens = false
		}
	}
	return f, true
}

// Line is the tap that acts, read again at the press: the one hostile
// creature, still here and seen clearly, or a bare attack with nothing to
// attack and no move lit. A tap that opens (in a fight, on a screen reader
// whenever its level lists something, out of a fight the moves while one is
// lit, movesTap) runs nothing; anything else is stale.
func (attackProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return ``, false
	}
	s := newAttackScan(ctx.Fresh())
	switch {
	case s.combat:
		return ``, false
	case ctx.ScreenReader && s.srTapOpens():
		return ``, false
	case s.movesTap():
		return ``, false
	case s.countOf(foeKey) == 0:
		return `attack`, true
	}
	if foe, one := s.oneHostileRef(); one {
		return `attack ` + foe.Ref, true
	}
	return ``, false
}

// Level builds the tap's level, the long press's (the moves), or below
// them a move's level, at most two levels down (MaxDepth 3).
func (attackProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := attackScanOf(ctx)
	path := d.Path
	if !d.Long && len(path) > 0 && path[0] == movesStep && ctx.ScreenReader {
		return s.movesOrMove(path[1:])
	}
	if d.Long {
		return s.movesOrMove(path)
	}
	if len(path) == 0 {
		return s.tapLevel()
	}
	if (s.combat && s.foes() <= 1) || s.movesTap() {
		// The tap's level in a fight with one foe is the moves level, as
		// out of one with no one to attack and a move lit.
		return s.movesOrMove(path)
	}
	return buttons.LevelFace{}, false
}

// movesOrMove is the moves level (an empty path) or one move's level.
func (s *attackScan) movesOrMove(path []string) (buttons.LevelFace, bool) {
	switch len(path) {
	case 0:
		return s.movesLevel()
	case 1:
		return s.moveLevel(path[0])
	}
	return buttons.LevelFace{}, false
}

// tapLevel is the tap's level: out of a fight the pick (lines attack), or
// the moves while no one is here to attack and a move is lit (movesTap); in
// a fight with several foes the pick (lines target, S16), with one the
// moves. On a screen reader a pick ends with a "Special attacks" item (O7),
// which opens the moves level, when that level lists something, and is the
// move itself when it lists one (#1044).
func (s *attackScan) tapLevel() (buttons.LevelFace, bool) {
	lf := buttons.LevelFace{}
	switch {
	case s.movesTap():
		return s.movesLevel()
	case !s.combat:
		lf.Items = s.selPickItems(s.selectFor(ruleAttack), ruleAttack.verb)
	case s.foes() > 1:
		lf.Items = s.selPickItems(s.selectFor(ruleSwitch), ruleSwitch.verb)
	default:
		return s.movesLevel()
	}
	if s.ctx.ScreenReader && s.hasMoves() {
		lf.Items = append(lf.Items, buttons.Item{Key: movesStep, Label: `Special attacks`, Aria: `Special attacks`, Opens: true, Sub: movesStep, Group: true})
	}
	return lf, len(lf.Items) > 0
}

// orderedMoves is actions.PlayerMoves in Touch.CombatMoveOrder's order, then
// the moves the order leaves out in the table's order (K13).
func orderedMoves() []actions.PlayerMove {
	out := make([]actions.PlayerMove, 0, len(actions.PlayerMoves))
	for _, verb := range configs.GetTouchConfig().CombatMoveOrder {
		if m, ok := actions.PlayerMoveFor(verb); ok && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	for _, m := range actions.PlayerMoves {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// movesLevel is the moves level (K13): each move the character can do
// (actions.MoveAvailable), each dim while the special-move timer runs (K7)
// or, out of a fight, with nobody here to aim at (moveItem), then Cancel
// while acting. It does not apply when
// it would list nothing.
func (s *attackScan) movesLevel() (buttons.LevelFace, bool) {
	actor := actions.NewUserActorInRoom(s.user, s.room)
	dim := !actions.SpecialMoveReady(s.user.Character)
	lf := buttons.LevelFace{}
	for _, m := range orderedMoves() {
		if actions.MoveAvailable(actor, m.Verb) {
			lf.Items = append(lf.Items, s.moveItem(m, dim))
		}
	}
	if s.user.Character.IsActing() {
		lf.Items = append(lf.Items, buttons.Item{Key: `cancel`, Label: `Cancel`, Aria: `Stop what you are doing`, Line: `cancel`})
	}
	return lf, len(lf.Items) > 0
}

// moveItem is one move of the moves level (K8), built here, not by
// selTapItem, since its shape is its own (P2: no long press). A move with
// no rule (no aim) runs bare; throw opens the pick of what can be thrown
// (S8), and is dim with nobody to hit (throwCanLand). In a fight an aimed
// move named at its target (fire) reads its
// selection and names its default, the combat target, bound to it at full
// sight (S7); a melee move reads none and runs bare, as typed it keeps the
// target (S6). Out of a fight an aimed move opens a pick of what it may be
// aimed at, or, when nothing here can be, is dim and runs bare (refused as
// typed, P6): the owner's 12-05 ruling greys a button whose tap would be
// refused, and a move with nobody to aim at is one (owner report 12-07).
// That reads a count of the list, never a selection, since a move cell's
// face reads it each round (moveProvider.Face, P4). dim is the special-move
// timer's (K7); the item is dim when either holds. A move with no rule
// never dims for want of a target.
func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
	it := buttons.Item{Key: m.Verb, Label: m.Label, Dim: dim, Line: m.Verb}
	r := moveRule(m)
	switch {
	case r == nil:
	case r.kind == tkThrowable:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
		it.Dim = dim || !s.throwLit()
	case s.combat:
		// Only a named move's default names anyone (dfCombatTargetNamed); a
		// melee move's (dfGameAims) is bare, so it builds no list.
		if r.deflt != dfCombatTargetNamed {
			break
		}
		if sel := s.selectFor(r); sel.def != nil {
			it.Ref, it.Need, it.Line = sel.def.ref, sel.def.need, r.line(sel.def.ref)
		}
	case s.countOf(r.key()) > 0:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
	default:
		it.Dim = true
	}
	return it
}

// throwLit reports whether a Throw button is lit (owner ruling 2026-12-09):
// the shared special-move timer is ready (actions.SpecialMoveReady, throw's
// own cooldown check) and a throw can land here (throwCanLand). That a
// throwable is carried is the caller's: Attack's Throw lists them, Items'
// Throw stands on one. The one statement both Throws read (plan 3b-2c).
func (s *interactScan) throwLit() bool {
	return actions.SpecialMoveReady(s.user.Character) && s.throwCanLand()
}

// throwCanLand reports whether the player knows of someone here a throw would
// hit (owner ruling 2026-12-09: lit only with "a valid target to chuck it
// at"), so a lit Throw never gives away a creature the player does not
// see. Out of a fight it is the melee moves' rule, a figure made out at
// shapes or better. In one it is the creature the player fights, or one
// fighting them, that a throw strikes (throwHits), even in the dark; else a
// creature seen clearly. Another player is never a target, and a shape that
// may be one does not count in a fight.
func (s *interactScan) throwCanLand() bool {
	if !s.combat {
		return s.countOf(foeKey) > 0
	}
	c := s.user.Character
	for _, ref := range append([]state.ActorRef{c.CurrentCombatTarget()}, c.Attackers()...) {
		if m := mobs.GetInstance(ref.MobInstanceId); throwHits(m) && m.Character.RoomId == s.room.RoomId {
			return true
		}
	}
	return s.countOf(candKey{kind: tkFoe, need: messaging.SightFull}) > 0
}

// aimNeed is the sight a move's target pick needs, read from the move
// alone (its rule is built once, moveRules): full for fire (an aimed shot,
// shoot.go:74), a shape for a melee move (its id form reaches one, as
// attack's does).
func aimNeed(m actions.PlayerMove) messaging.SightDecision {
	if m.Aim == actions.MoveAimNamed {
		return messaging.SightFull
	}
	return messaging.SightShapes
}

// moveLevel is the level one move opens (its rule's list): the throwables
// for throw, each bound to the item still carried; the target pick for an
// aimed move out of a fight, at the move's sight (aimNeed), so a melee
// move's lists every figure, a player shape too, and fire's never a shape.
// An aimed move opens nothing in a fight, nor a move with no rule.
func (s *attackScan) moveLevel(verb string) (buttons.LevelFace, bool) {
	m, ok := actions.PlayerMoveFor(verb)
	if !ok || !actions.MoveAvailable(actions.NewUserActorInRoom(s.user, s.room), verb) {
		return buttons.LevelFace{}, false
	}
	r := moveRule(m)
	if r == nil || (s.combat && r.kind == tkFoe) {
		return buttons.LevelFace{}, false
	}
	return s.selPickLevel(nil, s.selectFor(r), r.verb)
}
