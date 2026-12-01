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

// The five fixed buttons (roadmap open question 1; R16).
const (
	RoleTarget   = `target`
	RoleInteract = `interact`
	RoleAttack   = `attack`
	RoleCast     = `cast`
	RoleMore     = `more`
)

// Roles are the five fixed buttons in deck order.
var Roles = []string{RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore}

// shortcutCells are the cells a shortcut provider may fill in 3a-1: the
// sideways phone's row 5 (P8; decision A8).
var shortcutCells = []string{CellShortcut1, CellShortcut2}

// ShortcutKinds is the closed list of shortcut providers (R16, guard 6):
// combat moves, the contextual slots, dropped buffs, Hint, Wake and Cancel.
var ShortcutKinds = map[string]bool{
	`combat-move`:       true,
	`contextual`:        true,
	`dropped-condition`: true,
	`hint`:              true,
	`wake`:              true,
	`cancel`:            true,
}

// isShortcutCell reports whether slot is a cell a shortcut provider may fill.
func isShortcutCell(slot string) bool { return slices.Contains(shortcutCells, slot) }

// Grid is the deck shape a client reported.
type Grid int

const (
	GridNone     Grid = iota // no deck, a hidden deck, or a shape the layouts do not know
	GridUpright              // 2 rows of 6 (a phone held upright)
	GridSideways             // 5 rows of 3 (a phone held sideways, R19)
	GridWide                 // 2 rows of more than 6 (a tablet)
)

// GridOf is the deck d describes (decision A5).
func GridOf(d connections.DeckReport) Grid {
	switch {
	case !d.Reported || !d.Touch:
		return GridNone
	case d.Rows == 2 && d.Cols == 6:
		return GridUpright
	case d.Rows == 2 && d.Cols > 6:
		return GridWide
	case d.Rows == 5 && d.Cols == 3:
		return GridSideways
	}
	return GridNone
}

// place is a named cell's row and column.
type place struct{ row, col int }

// uprightPlaces is section 5's upright phone, also the first six columns of
// a wide deck: row 1 Up, North, Down, other exits, Target, Interact; row 2
// West, South, East, Attack, Cast, More.
var uprightPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleTarget: {0, 4}, RoleInteract: {0, 5},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2}, RoleAttack: {1, 3}, RoleCast: {1, 4}, RoleMore: {1, 5},
}

// sidewaysPlaces is section 5's sideways phone (R19): rows 1 and 2 the T,
// row 3 other exits, Target, Interact; row 4 Attack, Cast, More; row 5 two
// shortcut cells and the client's Menu.
var sidewaysPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2},
	CellOtherExits: {2, 0}, RoleTarget: {2, 1}, RoleInteract: {2, 2},
	RoleAttack: {3, 0}, RoleCast: {3, 1}, RoleMore: {3, 2},
	CellShortcut1: {4, 0}, CellShortcut2: {4, 1},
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
// the other-exits cell is free only (asleep it is Wake's, D26); the roles
// stay in a fight; Interact is hidden asleep (R22), the other roles are not;
// the shortcut cells show in every state but the choice states, because a
// dropped condition's shortcut stays in combat (spec section 5); the choice
// states (prompt, pages, dialogue) show none of these cells, their top is
// choiceTop's.
func cellShown(state, cell string) bool {
	switch cell {
	case CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast:
		return state == StateFree || state == StateAsleep
	case CellOtherExits:
		return state == StateFree
	case RoleInteract:
		// Asleep, Interact's cell is empty: typed play shows a sleeper
		// nothing of the room, so neither does the deck (owner ruling R22).
		return state == StateFree || state == StateCombat
	case RoleTarget, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellShortcut1, CellShortcut2:
		return state == StateFree || state == StateAsleep || state == StateCombat
	}
	return false
}
