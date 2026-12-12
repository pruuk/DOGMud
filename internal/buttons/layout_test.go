package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// Decision A5: the three grids the spec names, and nothing for any other
// grid, a hidden deck or no report.
func TestGridOf(t *testing.T) {
	for _, tc := range []struct {
		d    connections.DeckReport
		want Grid
	}{
		{upright, GridUpright},
		{sideways, GridSideways},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 12, Touch: true}, GridWide},
		{connections.DeckReport{Reported: true, Rows: 3, Cols: 4, Touch: true}, GridNone},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Touch: false}, GridNone},
		{connections.DeckReport{Rows: 2, Cols: 6, Touch: true}, GridNone},
	} {
		require.Equal(t, tc.want, GridOf(tc.d), "%+v", tc.d)
	}
}

// Section 5's cells, row-major and 0-based (decision A4).
func TestCellIndex_PlacesTheNamedCells(t *testing.T) {
	for _, tc := range []struct {
		deck connections.DeckReport
		want map[string]int
	}{
		{upright, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellOtherExits: 3, RoleTarget: 4, RoleInteract: 5,
			CellWest: 6, CellSouth: 7, CellEast: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11}},
		{sideways, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellWest: 3, CellSouth: 4, CellEast: 5,
			CellOtherExits: 6, RoleTarget: 7, RoleInteract: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11,
			CellShortcut1: 12, CellShortcut2: 13}},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 10, Reserved: []int{}, Touch: true},
			map[string]int{CellUp: 0, RoleInteract: 5, CellWest: 10, RoleMore: 15}},
	} {
		for name, cell := range tc.want {
			got, ok := CellIndex(tc.deck, name)
			require.True(t, ok, "%s on %dx%d", name, tc.deck.Rows, tc.deck.Cols)
			require.Equal(t, cell, got, "%s on %dx%d", name, tc.deck.Rows, tc.deck.Cols)
		}
	}
	_, ok := CellIndex(upright, CellShortcut1)
	require.False(t, ok, "the upright deck has no shortcut cell in 3a-1 (A8)")
	kept := upright
	kept.Reserved = []int{3}
	_, ok = CellIndex(kept, CellOtherExits)
	require.False(t, ok, "a reserved cell is the client's")
}

// D25 and decision A1: what each state shows.
func TestCellShown_WhatEachStateShows(t *testing.T) {
	for _, tc := range []struct {
		state, cell string
		want        bool
	}{
		{StateFree, CellNorth, true}, {StateFree, CellOtherExits, true}, {StateFree, RoleInteract, true}, {StateFree, CellShortcut1, true},
		{StateAsleep, CellNorth, true}, {StateAsleep, CellOtherExits, false}, {StateAsleep, RoleMore, true},
		{StateCombat, CellNorth, false}, {StateCombat, CellOtherExits, false}, {StateCombat, RoleAttack, true},
		// K1: in a fight row 5's first cell is the third contextual slot's;
		// shortcut-2 stays for a dropped condition (plan 3g).
		{StateCombat, CellShortcut1, false}, {StateCombat, CellShortcut2, true},
		{StateAsleep, CellShortcut2, true}, {StatePrompt, CellShortcut1, false}, {StateDialogue, CellShortcut2, false},
		{StatePrompt, RoleInteract, false}, {StatePrompt, CellNorth, false},
		{StateDialogue, RoleInteract, false}, {StateDialogue, CellNorth, false},
		{StatePages, CellNorth, false}, {StatePages, RoleInteract, false}, {StatePages, CellShortcut1, false},
		{StateFree, "flee", false},
		{StateAsleep, RoleInteract, false}, {StateCombat, RoleInteract, true},
		// K1, K2: the combat cells show in a fight only.
		{StateCombat, CellFlee, true}, {StateCombat, CellMove1, true}, {StateCombat, CellMove4, true},
		{StateCombat, CellContext1, true}, {StateCombat, CellContext3, true},
		{StateFree, CellFlee, false}, {StateFree, CellMove2, false}, {StateFree, CellContext2, false},
		{StateAsleep, CellMove3, false}, {StatePrompt, CellFlee, false}, {StateDialogue, CellContext1, false},
		// K11: Cancel's acting cell is the free state's only.
		{StateFree, CellActing, true}, {StateAsleep, CellActing, false}, {StateCombat, CellActing, false},
		{StatePrompt, CellActing, false},
		// Plan 3e M9: Stand's cell free; plan 3b-0b: asleep too, for Wake.
		{StateFree, CellStand, true}, {StateAsleep, CellStand, true}, {StateCombat, CellStand, false},
		{StatePrompt, CellStand, false},
		// Plan 3b-1a M1: the asleep Hint cell shows asleep only.
		{StateAsleep, CellHint, true}, {StateFree, CellHint, false}, {StateCombat, CellHint, false},
		{StatePages, CellHint, false},
	} {
		require.Equal(t, tc.want, cellShown(tc.state, tc.cell), "%s in %s", tc.cell, tc.state)
	}
}

// combatPlaces is the approved mockup's combat deck (final-review.html,
// spec revision 4, fact S45) by cell name: upright Flee 0, the moves 1, 2,
// 6 and 7, the contextual slots 3 and 8; sideways Flee 0, the moves 1 to 4,
// the contextual slots 5, 6 and 12.
var combatPlaces = map[string]map[string]int{
	"upright": {CellFlee: 0, CellMove1: 1, CellMove2: 2, CellContext1: 3, CellMove3: 6, CellMove4: 7, CellContext2: 8},
	"sideways": {CellFlee: 0, CellMove1: 1, CellMove2: 2, CellMove3: 3, CellMove4: 4, CellContext1: 5, CellContext2: 6,
		CellContext3: 12},
}

// K1: each combat cell's index on both grids is the mockup's; the upright
// deck has no third contextual slot; Cancel's acting cell is the
// other-exits cell's place (K11).
func TestCellIndex_PlacesTheCombatCellsAsTheMockupDoes(t *testing.T) {
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		for cell, want := range combatPlaces[name] {
			got, ok := CellIndex(deck, cell)
			require.True(t, ok, "%s %s", name, cell)
			require.Equal(t, want, got, "%s %s", name, cell)
		}
		acting, ok := CellIndex(deck, CellActing)
		require.True(t, ok, name)
		others, _ := CellIndex(deck, CellOtherExits)
		require.Equal(t, others, acting, "%s: the acting cell is the other-exits cell's place", name)
		stand, ok := CellIndex(deck, CellStand)
		require.True(t, ok, name)
		require.Equal(t, others, stand, "%s: the stand cell is the other-exits cell's place (plan 3e M9)", name)
		hint, ok := CellIndex(deck, CellHint)
		require.True(t, ok, name)
		interact, _ := CellIndex(deck, RoleInteract)
		require.Equal(t, interact, hint, "%s: the asleep Hint cell is Interact's place (plan 3b-1a M1)", name)
	}
	_, ok := CellIndex(upright, CellContext3)
	require.False(t, ok, "upright has no third contextual slot (the mockup draws two)")
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 10, Reserved: []int{}, Touch: true}
	got, _ := CellIndex(wide, CellMove3)
	require.Equal(t, 10, got, "a wide deck lays the first six columns as upright")
}
