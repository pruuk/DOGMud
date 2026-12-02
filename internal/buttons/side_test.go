package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// K29: out of a fight, free or asleep, Top.Side carries the four move
// cells' buttons, on both grids: each at its move cell's grid cell, with its
// content's shortcut id, home shortcut and plain; none of them is on the
// grid. In a fight Side is nil and the moves are on the grid.
func TestBuildTop_SideCarriesTheSpecialAttacksOutOfAFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	check := func(t *testing.T, deck connections.DeckReport) {
		top := BuildTop(ctxFor(viewer, room, deck))
		require.Len(t, top.Side, 4)
		for i, slot := range sideCells {
			idx, ok := CellIndex(deck, slot)
			require.True(t, ok)
			b := top.Side[i]
			require.Equal(t, slot, b.Label)
			require.Equal(t, idx, b.Cell, "%s keeps its move cell's place", slot)
			require.Equal(t, ShortcutId(viewer.UserId, slot, slot), b.Id)
			require.Equal(t, HomeShortcut, b.Home)
			require.True(t, b.Plain, "a special attack is drawn plain (O6)")
		}
		require.NotContains(t, cellsByLabel(top), CellMove1, "Side is never on the grid")
	}
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		t.Run(name+"/free", func(t *testing.T) { check(t, deck) })
	}
	putToSleep(t, viewer)
	t.Run("asleep", func(t *testing.T) { check(t, upright) })
}

func TestBuildTop_SideIsNilInAFightAndWithNoProvider(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "no move provider: nothing beside")
	combatProbes(t)
	startFight(t, viewer)
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "in a fight the moves are on the grid")
}

// K29: a Side id holds from build to build (the grid loop must not drop it),
// and a fight that shows the same content in the same move cell keeps it.
func TestBuildTop_SideIdsHoldRoundToRoundAndIntoTheFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	first := BuildTop(ctxFor(viewer, room, upright)).Side[0].Id
	require.Equal(t, first, BuildTop(ctxFor(viewer, room, upright)).Side[0].Id, "the same id next round")
	startFight(t, viewer)
	idx, _ := CellIndex(upright, CellMove1)
	require.Equal(t, first, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[idx].Id, "the same id in the fight")
}

// K29: a Side id presses out of a fight as the deck's would (currentFace
// admits the cell); once its provider shows other content the old id is
// stale, and once it shows nothing Side drops it.
func TestPress_ASideIdPressesAndGoesStale(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	label := CellMove1
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellMove1, KindName: `combat-move`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: label, Key: label}, label != `` },
		LineFunc: func(*Context, bool) (string, bool) { return "bash", true }}))
	id := BuildTop(ctxFor(viewer, room, upright)).Side[0].Id
	require.Equal(t, PressResult{Line: "bash", OK: true}, Press(ctxFor(viewer, room, upright), id, false))
	label = "Kick"
	require.False(t, Press(ctxFor(viewer, room, upright), id, false).OK, "other content: stale")
	label = ``
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "nothing to show")
	require.False(t, Press(ctxFor(viewer, room, upright), id, false).OK, "a dropped id is stale")
}
