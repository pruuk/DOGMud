package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/state"
)

// The touch deck's combat state (#779, touch arc spec 3 sections 5 and 9.1;
// plan 3c K1 to K8): Flee on the up cell and four special moves on the T's
// other cells. The moves are settled the first time the deck is built in a
// fight and kept in the fight record until it ends (K6), so a change of gear
// mid-fight moves no cell. One build reads the settled moves once
// (Context.Memo, K20). Each line is what the player would type: a move aimed
// at the foe runs bare, as typed it keeps the target (S6); fire names its
// target, since it never falls back to one (S7).

// init registers Flee and the four move cells.
func init() {
	buttons.Register(fleeProvider{})
	for slot := range moveCells {
		buttons.Register(moveProvider{slot: slot})
	}
}

// moveCells are the four move cells in slot order.
var moveCells = [...]string{buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4}

// kindCombatMove is the move cells' shortcut kind (buttons.ShortcutKinds).
const kindCombatMove = `combat-move`

// combatMovesMemo is the build memo key of the settled moves (K20).
const combatMovesMemo = `combat-moves`

// fleeProvider fills CellFlee: a fixed button (K2) whose press flees as
// typed, or stands while the player is knocked down (O15); its id stays for
// the session per face. It answers whenever the player is in a fight, read
// from the character, the fact flee itself needs (T18). cellShown keeps the
// cell off the grid outside combat.
type fleeProvider struct{}

// Slot is the Flee cell.
func (fleeProvider) Slot() string { return buttons.CellFlee }

// Kind is empty: Flee is a fixed cell, like a role (K2).
func (fleeProvider) Kind() string { return `` }

// fighting reports whether ctx's player is in a fight.
func fighting(ctx *buttons.Context) bool {
	return ctx != nil && ctx.User != nil && ctx.User.Character != nil && ctx.User.Character.IsInCombat()
}

// Face is Flee in a fight, or what unblocks a flee (O15): Stand while
// knocked down. Grappled, nothing a player types ends the hold, so it stays
// Flee, dim, and a tap runs flee, which says why (O21). It reads the
// position through actions.FleePosition, the order flee's own refusal uses
// (a grapple first), never FleeGate, whose once-a-round refusal comes first
// and would show Flee for a round. Key is the face, so the cell's id changes
// with what it shows and a stale Stand is never run as flee.
func (fleeProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if !fighting(ctx) {
		return buttons.Face{}, false
	}
	switch actions.FleePosition(ctx.User.Character) {
	case actions.FleeRefuseProne:
		// O15; the hazard edge while the position puts a cast at risk, the
		// cue Cast wears (plan 3e E8). Grappled, the edge is Cast's alone.
		return buttons.Face{Label: `Stand`, Aria: `Stand up`, Key: `stand`, Warn: warnIfAtRisk(ctx.User.Character)}, true
	case actions.FleeRefuseGrappled:
		// O21: nothing unblocks a grapple; dim, and a tap says why.
		return buttons.Face{Label: `Flee`, Aria: `Flee (you are grappled)`, Key: `flee`, Dim: true}, true
	}
	return buttons.Face{Label: `Flee`, Key: `flee`}, true
}

// Line flees while the player is in a fight, or stands while they are
// knocked down (O15); neither names an object, so there is nothing else to
// check at the press.
func (fleeProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	if !fighting(ctx) {
		return ``, false
	}
	if actions.FleePosition(ctx.User.Character) == actions.FleeRefuseProne {
		return `stand`, true
	}
	return `flee`, true
}

// Level opens nothing.
func (fleeProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}

// moveProvider fills one move cell with the fight's settled move in its
// slot; the cell is empty when fewer moves were settled.
type moveProvider struct{ slot int }

// Slot is the move cell of this slot.
func (p moveProvider) Slot() string { return moveCells[p.slot] }

// Kind is the combat-move shortcut kind.
func (moveProvider) Kind() string { return kindCombatMove }

// move is the settled move in p's slot, ok false when there is none.
func (p moveProvider) move(ctx *buttons.Context) (actions.PlayerMove, bool) {
	moves := settledMoves(ctx)
	if p.slot >= len(moves) {
		return actions.PlayerMove{}, false
	}
	return actions.PlayerMoveFor(moves[p.slot])
}

// Face is the move's word, keyed by its verb, so a new move gets a new id
// (ShortcutId). All four dim while the special-move timer runs (K7); the
// timer is not per-round busy state (P19). Out of a fight (Top.Side, K30)
// it opens and dims as Attack's long level's item for the same move does
// (moveItem: dim too with nobody here to aim at), read from a count, never
// a selection (P4).
func (p moveProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	dim := !actions.SpecialMoveReady(ctx.User.Character)
	f := buttons.Face{Label: m.Label, Key: m.Verb, Dim: dim}
	if !fighting(ctx) {
		it := attackScanOf(ctx).moveItem(m, dim)
		f.Opens, f.Dim = it.Opens, it.Dim
	}
	return f, true
}

// Line is the move as typed (K8): in a fight bare for a move aimed at the
// foe or at nothing, and fire at the combat target, checked at the press.
// Out of a fight it is Attack's long level's line for the move (K30), and
// nothing when that item opens.
func (p moveProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return ``, false
	}
	if !fighting(ctx) {
		it := attackScanOf(ctx).moveItem(m, false)
		return it.Line, !it.Opens && it.Line != ``
	}
	if m.Aim == actions.MoveAimNamed {
		return foeLine(ctx, m.Verb)
	}
	return m.Verb, true
}

// Level is, out of a fight, the level Attack's long level opens for the
// same move (K30: the target pick, or throw's throwables, though throw is
// never a move cell); in a fight a move cell opens nothing.
func (p moveProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if fighting(ctx) || len(d.Path) > 0 {
		return buttons.LevelFace{}, false
	}
	m, ok := p.move(ctx)
	if !ok {
		return buttons.LevelFace{}, false
	}
	return attackScanOf(ctx).moveLevel(m.Verb)
}

// settledMoves is the fight's moves (K6), read once per build (K20).
func settledMoves(ctx *buttons.Context) []string {
	return ctx.Memo(combatMovesMemo, func() any { return settleMoves(ctx) }).([]string)
}

// settleMoves reads the moves settled in the fight record, or, on the first
// build in a fight, picks them now and settles them there. A settled list is
// never nil, so an empty one means "none", not "not yet". Out of a fight it
// is the moves a fight would settle now, read fresh each build and never
// stored (Top.Side, K29).
func settleMoves(ctx *buttons.Context) []string {
	u := ctx.User
	if u == nil || u.Character == nil {
		return nil
	}
	if !u.Character.IsInCombat() {
		return pickMoves(actions.NewUserActorInRoom(u, ctx.Room))
	}
	f, _ := buttons.FightOf(u.UserId)
	if f.Moves != nil {
		return f.Moves
	}
	f.Moves = pickMoves(actions.NewUserActorInRoom(u, ctx.Room))
	buttons.SetFight(u.UserId, f)
	return f.Moves
}

// pickMoves is the first four verbs of Touch.CombatMoveOrder the actor can
// do (actions.MoveAvailable). throw is never a slot: it needs an item (K8).
func pickMoves(actor actions.Actor) []string {
	moves := make([]string, 0, len(moveCells))
	for _, verb := range configs.GetTouchConfig().CombatMoveOrder {
		if len(moves) == len(moveCells) {
			break
		}
		m, ok := actions.PlayerMoveFor(verb)
		if !ok || m.Aim == actions.MoveAimItem || slices.Contains(moves, verb) {
			continue
		}
		if actions.MoveAvailable(actor, verb) {
			moves = append(moves, verb)
		}
	}
	return moves
}

// foeLine is verb aimed at the player's combat target by its id form, for a
// move that always names its target (fire, S7). ok is false when there is no
// target, or it is not here or not seen at full sight, the sight an aimed
// shot needs (shoot.go:74), so the press is stale.
func foeLine(ctx *buttons.Context, verb string) (string, bool) {
	ref, ok := combatTargetRef(ctx.User.Character.CurrentCombatTarget())
	if !ok || !ctx.Fresh().Visible().Sees(ref, messaging.SightFull) {
		return ``, false
	}
	return verb + ` ` + ref, true
}

// combatTargetRef wraps state.ActorRef.Ref: a combat target as the ref a typed
// line names it by, "#<mob instance id>" or "@<user id>" (the form
// actions.FigureRef reads); ok false for no target.
func combatTargetRef(t state.ActorRef) (string, bool) {
	ref := t.Ref()
	return ref, ref != ``
}
