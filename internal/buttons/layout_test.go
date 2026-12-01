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
		{StateCombat, CellNorth, false}, {StateCombat, CellOtherExits, false}, {StateCombat, RoleAttack, true}, {StateCombat, CellShortcut1, true},
		{StateAsleep, CellShortcut2, true}, {StatePrompt, CellShortcut1, false}, {StateDialogue, CellShortcut2, false},
		{StatePrompt, RoleInteract, false}, {StatePrompt, CellNorth, false},
		{StateDialogue, RoleInteract, false}, {StateDialogue, CellNorth, false},
		{StatePages, CellNorth, false}, {StatePages, RoleInteract, false}, {StatePages, CellShortcut1, false},
		{StateFree, "flee", false},
		{StateAsleep, RoleInteract, false}, {StateCombat, RoleInteract, true},
	} {
		require.Equal(t, tc.want, cellShown(tc.state, tc.cell), "%s in %s", tc.cell, tc.state)
	}
}
