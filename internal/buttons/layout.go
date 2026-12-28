package buttons

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// The top level's named cells (spec section 5). The T's cells are named by
// their direction, so a T cell's name is also its fixed id's key.
const (
	CellUp         = `up`
	CellNorth      = `north`
	CellDown       = `down`
	CellWest       = `west`
	CellSouth      = `south`
	CellEast       = `east`
	CellOtherExits = `other-exits`
	CellShortcut1  = `shortcut-1`
	CellShortcut2  = `shortcut-2`
)

// The combat state's cells (plan 3c K1, K2), on the T's and the
// other-exits cell's places as the approved mockup draws them: Flee on up,
// the four special moves on north, down, west and south, the first two
// contextual slots on other-exits and east in row-major order, and on the
// sideways phone the third on row 5's first cell. Shown in a fight only
// (cellShown). Flee is a fixed cell, like a role; the others are shortcut
// cells (cellKinds), so new content gets a new id.
const (
	CellFlee     = `flee`
	CellMove1    = `move-1`
	CellMove2    = `move-2`
	CellMove3    = `move-3`
	CellMove4    = `move-4`
	CellContext1 = `context-1`
	CellContext2 = `context-2`
	CellContext3 = `context-3`
	// CellActing is Cancel brought forward while the player acts out of a
	// fight (K11): the other-exits cell's place, in the free state. While
	// its provider shows a face the other-exits button yields the cell
	// (BuildTop).
	CellActing = `acting`
	// CellStand is the getting-up move brought forward into the other-exits
	// cell's place: Stand while the player sits or lies down out of a fight
	// (plan 3e E8, M9, Q1), in the free state, and Wake while asleep (plan
	// 3b-0b), one provider of kind stand for both. It outranks the acting
	// cell, and while its provider shows a face the other-exits button and
	// the acting cell yield the place (BuildTop).
	CellStand = `stand`
	// CellHint is Hint brought forward into Interact's place while the
	// player sleeps (plan 3b-1a amendment M1, owner 2026-12-12: "I would
	// just have it replace the interact button"), on every grid, by the
	// mechanism that brings Wake into the other-exits cell's place: a named
	// cell on another cell's place, shown only in the state that hides that
	// cell (asleep Interact is hidden, R22), with its one kind, hint.
	CellHint = `hint`
)

// combatCells are the combat state's cells in deck order: Flee, the moves,
// the contextual slots (K1).
var combatCells = []string{CellFlee, CellMove1, CellMove2, CellMove3, CellMove4, CellContext1, CellContext2, CellContext3}

// cellKinds is the one shortcut kind each named shortcut cell outside row 5
// takes (K2, K11): the moves combat-move, the contextual slots contextual,
// the acting cell cancel, the stand cell stand (plan 3e M9), the asleep
// Hint cell hint (plan 3b-1a M1). Row 5's cells take any kind from
// ShortcutKinds.
var cellKinds = map[string]string{
	CellMove1: `combat-move`, CellMove2: `combat-move`, CellMove3: `combat-move`, CellMove4: `combat-move`,
	CellContext1: `contextual`, CellContext2: `contextual`, CellContext3: `contextual`,
	CellActing: `cancel`,
	CellStand:  `stand`,
	CellHint:   `hint`,
}

// The five fixed buttons (roadmap open question 1; R16). RoleItems is the
// cell spec 3 kept blank as Target; plan 3b-2c gives it to Items in the same
// cell (spec 3b section 3.1). A role's name never reaches the client: its
// button's id is opaque (RoleId).
const (
	RoleItems    = `items`
	RoleInteract = `interact`
	RoleAttack   = `attack`
	RoleCast     = `cast`
	RoleMore     = `more`
)

// Roles are the five fixed buttons in deck order.
var Roles = []string{RoleItems, RoleInteract, RoleAttack, RoleCast, RoleMore}

// More's top-level items (spec 3 section 7.5, spec 3b section 2, plan 3b-1a
// amendment M2), each the Key (and for one that opens, the Sub) of its item
// on More's level, in deck order: Character, Companions, Recover, Party,
// People, Stealth, Hint, Help. The groups open a level of their items; Hint is one
// button that runs hint; Help opens help's topics by category (M3). Plan
// 3b-1a builds Stealth, Hint and Help; 3b-1b Companions and Recover;
// 3b-1c-2 and 3b-1c-3 Party and People; 3b-2a Character.
const (
	GroupCharacter  = `character`
	GroupCompanions = `companions`
	GroupRecover    = `recover`
	GroupParty      = `party`
	GroupPeople     = `people`
	GroupStealth    = `stealth`
	GroupHint       = `hint`
	GroupHelp       = `help`
)

// moreGroupShown reports whether state shows More's top-level item group
// (spec 3b section 2, R22 applied to More): asleep only Character, Recover,
// Hint and Help, which are built from the player alone; in every other
// state, every item. The layout decides it, as cellShown hides Interact, so
// no provider can let a sleeper read who is here.
func moreGroupShown(state, group string) bool {
	if state != StateAsleep {
		return true
	}
	return group == GroupCharacter || group == GroupRecover || group == GroupHint || group == GroupHelp
}

// shortcutCells are the cells a shortcut provider may fill in 3a-1: the
// sideways phone's row 5 (P8; decision A8).
var shortcutCells = []string{CellShortcut1, CellShortcut2}

// ShortcutKinds is the closed list of shortcut providers (R16, guard 6):
// combat moves, the contextual slots, dropped buffs, Hint (row 5 awake,
// Interact's place asleep), Cancel and the stand cell (plan 3e M9), whose
// one provider shows Wake while asleep too (plan 3b-0b), so Wake has no kind
// of its own.
var ShortcutKinds = map[string]bool{
	`combat-move`:       true,
	`contextual`:        true,
	`dropped-condition`: true,
	`hint`:              true,
	`cancel`:            true,
	`stand`:             true,
}

// isShortcutCell reports whether slot is a cell a shortcut provider may
// fill: row 5's two, a combat move or contextual cell, the acting cell, the
// stand cell or the asleep Hint cell.
func isShortcutCell(slot string) bool {
	return slices.Contains(shortcutCells, slot) || cellKinds[slot] != ``
}

// Grid is the deck shape a client reported.
type Grid int

const (
	GridNone     Grid = iota // no deck, a hidden deck, or a shape the layouts do not know
	GridUpright              // 2 rows of 6 (a phone held upright)
	GridSideways             // 5 rows of 3 (a phone held sideways, R19)
	GridWide                 // 2 rows of more than 6 (a tablet)
)

// GridOf is the deck d describes (decision A5), delegating layout
// classification to connections.DeckReport.Grid (#1040).
func GridOf(d connections.DeckReport) Grid {
	switch d.Grid() {
	case connections.DeckGridUpright:
		return GridUpright
	case connections.DeckGridSideways:
		return GridSideways
	case connections.DeckGridWide:
		return GridWide
	default:
		return GridNone
	}
}

// place is a named cell's row and column.
type place struct{ row, col int }

// uprightPlaces is section 5's upright phone, also the first six columns of
// a wide deck: row 1 Up, North, Down, other exits, Items, Interact; row 2
// West, South, East, Attack, Cast, More. In a fight (plan 3c K1, the
// approved mockup) Flee takes Up's place, the moves North, Down, West and
// South, the contextual slots other exits then East; the acting and stand
// cells are other exits' place (K11, plan 3e M9); the asleep Hint cell is
// Interact's (plan 3b-1a M1).
var uprightPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleItems: {0, 4}, RoleInteract: {0, 5},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2}, RoleAttack: {1, 3}, RoleCast: {1, 4}, RoleMore: {1, 5},
	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
	CellContext1: {0, 3}, CellContext2: {1, 2},
	CellActing: {0, 3}, CellStand: {0, 3}, CellHint: {0, 5},
}

// sidewaysPlaces is section 5's sideways phone (R19): rows 1 and 2 the T,
// row 3 other exits, Items, Interact; row 4 Attack, Cast, More; row 5 two
// shortcut cells and the client's Menu. In a fight (K1) Flee takes Up's
// place, the moves North, Down, West and South, the contextual slots East,
// then other exits, then row 5's first cell; the acting and stand cells are
// other exits' place (K11, plan 3e M9); the asleep Hint cell is Interact's
// (plan 3b-1a M1).
var sidewaysPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2},
	CellOtherExits: {2, 0}, RoleItems: {2, 1}, RoleInteract: {2, 2},
	RoleAttack: {3, 0}, RoleCast: {3, 1}, RoleMore: {3, 2},
	CellShortcut1: {4, 0}, CellShortcut2: {4, 1},
	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
	CellContext1: {1, 2}, CellContext2: {2, 0}, CellContext3: {4, 0},
	CellActing: {2, 0}, CellStand: {2, 0}, CellHint: {2, 2},
}

// CellIndex is the cell the named cell takes on d's grid (row-major,
// 0-based); ok is false when the grid has no such cell or the client keeps
// it (reserved).
func CellIndex(d connections.DeckReport, name string) (int, bool) {
	var places map[string]place
	switch GridOf(d) {
	case GridUpright, GridWide:
		places = uprightPlaces
	case GridSideways:
		places = sidewaysPlaces
	default:
		return 0, false
	}
	p, ok := places[name]
	if !ok {
		return 0, false
	}
	idx := p.row*d.Cols + p.col
	if slices.Contains(d.Reserved, idx) {
		return 0, false
	}
	return idx, true
}

// cellShown reports whether state shows the named cell (D25; decision A1):
// the T moves in the free and asleep states (a move wakes and walks, D31);
// the other-exits cell is free only (asleep its place is the stand cell's
// Wake, D26); the roles
// stay in a fight; Interact is hidden asleep (R22), the other roles are not;
// shortcut-1 shows free and asleep (in a fight its cell is the third
// contextual slot's, plan 3c K1); shortcut-2 shows free, asleep and in a
// fight, because a dropped condition's shortcut stays in combat (spec
// section 5); the combat cells show in a fight only; Cancel's acting cell
// shows free only (K11); the stand cell shows free (Stand, plan 3e M9) and
// asleep (Wake, plan 3b-0b); the asleep Hint cell shows asleep only, in the
// place Interact leaves (plan 3b-1a M1); the choice states
// (prompt, pages, dialogue) show none of these cells, their top is
// choiceTop's.
func cellShown(state, cell string) bool {
	switch cell {
	case CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast:
		return state == StateFree || state == StateAsleep
	case CellOtherExits, CellActing:
		return state == StateFree
	case CellStand:
		return state == StateFree || state == StateAsleep
	case CellHint:
		return state == StateAsleep
	case RoleInteract:
		// Asleep, Interact's cell is empty: typed play shows a sleeper
		// nothing of the room, so neither does the deck (owner ruling R22).
		return state == StateFree || state == StateCombat
	case RoleItems, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellShortcut1:
		return state == StateFree || state == StateAsleep
	case CellShortcut2:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellFlee, CellMove1, CellMove2, CellMove3, CellMove4, CellContext1, CellContext2, CellContext3:
		return state == StateCombat
	}
	return false
}

// healthOutOfAFight is the Health tab's grid out of a fight: Attack first,
// the special attacks (Top.Side) on rows 2 and 3.
var healthOutOfAFight = map[string]int{RoleAttack: 1, CellMove1: 3, CellMove2: 4, CellMove3: 5, CellMove4: 6}

// healthSlots is the one table of where each cell's button sits on the
// Health tab's grid beside the bars, by state (plan 3c O3 to O5, layout B
// of the owner's mockup): four rows of two, counted from 1 in reading
// order. In a fight [Flee, context 1], the four special attacks, [context
// 2, context 3]; free and asleep, Attack and the special attacks. A cell
// not listed, and every other state, is not on the Health tab (0). The
// client places each button by its Button.Health and keeps no copy of the
// deck's places (owner UNIFY rule).
var healthSlots = map[string]map[string]int{
	StateCombat: {CellFlee: 1, CellContext1: 2, CellMove1: 3, CellMove2: 4, CellMove3: 5, CellMove4: 6,
		CellContext2: 7, CellContext3: 8},
	StateFree:   healthOutOfAFight,
	StateAsleep: healthOutOfAFight,
}

// sideCells are the cells whose buttons Top.Side carries out of a fight
// (plan 3c O3, K29): the four special attacks, in cell order.
var sideCells = [...]string{CellMove1, CellMove2, CellMove3, CellMove4}

// sideShown reports whether state sends cell in Top.Side instead of on the
// grid: a move cell in the free and asleep states, where Attack shows out of
// a fight (K29). It never overlaps cellShown.
func sideShown(state, cell string) bool {
	return (state == StateFree || state == StateAsleep) && slices.Contains(sideCells[:], cell)
}
