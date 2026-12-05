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

// attackScan is one build's view for Attack: the Interact scan and what
// its picks list (K15), the tap's target first when there is one.
type attackScan struct {
	*interactScan
	targets []actions.VisibleThing // every shape, then each creature at full sight CheckPlayerHarm allows; hostile ones lead
	hostile int                    // how many of targets lead it: creatures at full sight hostile to the player
}

// newAttackScan reads ctx once. A figure made out only as a shape is listed
// whatever it is (B40): players and creatures look alike as shapes, so
// leaving out a player, a companion or a creature players may not attack
// would tell the player which figure is which; its line names the ref
// typing would ("@N" for a player) and the game allows or refuses it as
// typed. A shape is never hostile, so never the tap's target. At full sight
// only a creature mobs.CheckPlayerHarm allows is listed, never a player
// (PvP stays typed), and a hostile one (actions.HostileTo) leads the list.
func newAttackScan(ctx *buttons.Context) *attackScan {
	s := &attackScan{interactScan: newInteractScan(ctx)}
	var rest []actions.VisibleThing
	for _, th := range s.seen.Things {
		switch {
		case th.Shape():
			rest = append(rest, th)
		case th.Kind == actions.VisibleCreature:
			m := mobOf(th.Ref)
			if m == nil || mobs.CheckPlayerHarm(m).Blocked() {
				continue
			}
			if actions.HostileTo(m, s.user) {
				s.targets = append(s.targets, th)
				s.hostile++
			} else {
				rest = append(rest, th)
			}
		}
	}
	s.targets = append(s.targets, rest...)
	return s
}

// attackScanMemo is the build memo key of Attack's scan (K30).
const attackScanMemo = `attack-scan`

// attackScanOf is ctx's Attack scan, built once per context (K30): Attack's
// face and the move cells out of a fight read the same one, so a round scans
// the room for them once (guard 9). A press's fresh context scans again.
func attackScanOf(ctx *buttons.Context) *attackScan {
	return ctx.Memo(attackScanMemo, func() any { return newAttackScan(ctx) }).(*attackScan)
}

// oneHostile is Attack's tap rule out of a fight (K13, D20): the creature
// the tap acts on when exactly one creature here, seen clearly, is hostile
// to the player; ok false otherwise, and the tap opens the pick. A harmful
// spell's tap follows the same rule (plan 3e E6), so both read it here.
func (s *attackScan) oneHostile() (actions.VisibleThing, bool) {
	if s.hostile != 1 {
		return actions.VisibleThing{}, false
	}
	return s.targets[0], true
}

// foes counts the figures here fighting the player or hostile to them (K13,
// P26): the hostile creatures, and any other listed figure in the player's
// Attackers.
func (s *attackScan) foes() int {
	n := s.hostile
	attackers := s.user.Character.Attackers()
	for _, th := range s.targets[s.hostile:] {
		id, player, ok := actions.FigureRef(th.Ref)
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

// srTapOpens reports whether a screen reader's tap level (tapLevel) lists
// something: a fight, a figure to pick, or the moves.
func (s *attackScan) srTapOpens() bool {
	return s.combat || len(s.targets) > 0 || s.hasMoves()
}

// Face (K13): out of a fight, dim with nothing to attack (the tap then runs
// a bare attack, which runs as typed and picks only a foe already fighting
// you or your party, P6), a tap that acts with one hostile
// creature, else a tap that opens the pick; in a fight the tap always opens.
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
	_, one := s.oneHostile()
	switch {
	case s.combat:
	case len(s.targets) == 0:
		f.Dim, f.Opens = true, false
	case one:
		f.Opens = false
	}
	return f, true
}

// Line is the tap that acts, read again at the press: the one hostile
// creature, still here and seen clearly, or a bare attack with nothing to
// attack. A tap that opens (in a fight, on a screen reader whenever its
// level lists something) runs nothing; anything else is stale.
func (attackProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return ``, false
	}
	s := newAttackScan(ctx.Fresh())
	foe, one := s.oneHostile()
	switch {
	case s.combat:
		return ``, false
	case ctx.ScreenReader && s.srTapOpens():
		return ``, false
	case len(s.targets) == 0:
		return `attack`, true
	case one:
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
	if s.combat && s.foes() <= 1 {
		// The tap's level in a fight with one foe is the moves level.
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

// tapLevel is the tap's level: out of a fight the pick (lines attack), in a
// fight with several foes the pick (lines target, S16), with one the moves.
// On a screen reader a pick ends with a "Special attacks" item (O7), which
// opens the moves level, when that level lists something.
func (s *attackScan) tapLevel() (buttons.LevelFace, bool) {
	lf := buttons.LevelFace{}
	switch {
	case !s.combat:
		lf.Items = s.pick(s.targets, messaging.SightShapes, `Attack`, lineFor(`attack`))
	case s.foes() > 1:
		lf.Items = s.pick(s.targets, messaging.SightShapes, `Target`, lineFor(`target`))
	default:
		return s.movesLevel()
	}
	if s.ctx.ScreenReader && s.hasMoves() {
		lf.Items = append(lf.Items, buttons.Item{Key: movesStep, Label: `Special attacks`, Aria: `Special attacks`, Opens: true, Sub: movesStep})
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
// (actions.MoveAvailable), each dim while the special-move timer runs (K7),
// then Cancel while acting. It does not apply when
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

// moveItem is one move of the moves level (K8): throw opens the pick of
// what can be thrown (S8); a move with no aim runs bare; in a fight a move
// aimed at the foe runs bare, as typed it keeps the target (S6), and fire
// names the target, bound to it at full sight (S7); out of a fight an aimed
// move opens a pick of what it may be aimed at, or runs bare (refused as
// typed) when nothing here can be.
func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
	it := buttons.Item{Key: m.Verb, Label: m.Label, Dim: dim, Line: m.Verb}
	switch {
	case m.Aim == actions.MoveAimItem:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
	case m.Aim == actions.MoveAimNone:
	case s.combat && m.Aim == actions.MoveAimNamed:
		if ref, ok := combatTargetRef(s.user.Character.CurrentCombatTarget()); ok {
			it.Ref, it.Need, it.Line = ref, messaging.SightFull, m.Verb+` `+ref
		}
	case s.combat:
	case len(s.aimTargets(m)) > 0:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
	}
	return it
}

// aimNeed is the sight a move's target pick needs: full for fire (an aimed
// shot, shoot.go:74), a shape for a melee move (its id form reaches one, as
// attack's does).
func aimNeed(m actions.PlayerMove) messaging.SightDecision {
	if m.Aim == actions.MoveAimNamed {
		return messaging.SightFull
	}
	return messaging.SightShapes
}

// aimTargets are what m may be aimed at, at aimNeed: Attack's pick list
// (K15), so a melee move's pick at shapes lists every figure, a player
// shape too, and fire's (full sight) never a shape.
func (s *attackScan) aimTargets(m actions.PlayerMove) []actions.VisibleThing {
	need := aimNeed(m)
	out := []actions.VisibleThing{}
	for _, th := range s.targets {
		if th.Sight <= need {
			out = append(out, th)
		}
	}
	return out
}

// moveLevel is the level one move opens: the throwables for throw, the
// target pick for an aimed move out of a fight.
func (s *attackScan) moveLevel(verb string) (buttons.LevelFace, bool) {
	m, ok := actions.PlayerMoveFor(verb)
	if !ok || !actions.MoveAvailable(actions.NewUserActorInRoom(s.user, s.room), verb) {
		return buttons.LevelFace{}, false
	}
	switch m.Aim {
	case actions.MoveAimItem:
		lf := buttons.LevelFace{}
		for _, c := range s.throwables() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: m.Label + ` ` + c.name,
				Holds: carriedAnywhere(c.ref), Line: verb + ` ` + c.ref})
		}
		return lf, len(lf.Items) > 0
	case actions.MoveAimFoe, actions.MoveAimNamed:
		if s.combat {
			return buttons.LevelFace{}, false
		}
		return s.pickLevel(nil, s.aimTargets(m), aimNeed(m), m.Label, lineFor(verb))
	}
	return buttons.LevelFace{}, false
}

// throwables are what throw can throw, where throw looks: the backpack,
// then the potion bandolier (actions.CarriedThrowables, the one statement
// of the throwable test and its order).
func (s *attackScan) throwables() []carriedItem {
	out := []carriedItem{}
	for _, it := range actions.CarriedThrowables(s.user.Character) {
		out = append(out, carriedItem{ref: it.ShorthandId(), name: it.DisplayNameFor(s.user.UserId)})
	}
	return out
}
