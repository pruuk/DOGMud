package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/stretchr/testify/require"
)

// otherExitsPlace is the one button in the other-exits cell's place on the
// upright deck, where Stand and Cancel come forward.
func otherExitsPlace(t *testing.T, ctx *buttons.Context) buttons.Button {
	t.Helper()
	idx, ok := buttons.CellIndex(uprightDeck, buttons.CellOtherExits)
	require.True(t, ok)
	var out []buttons.Button
	for _, b := range buttons.BuildTop(ctx).Top {
		if b.Cell == idx {
			out = append(out, b)
		}
	}
	require.Len(t, out, 1, "one button in the other-exits cell's place")
	return out[0]
}

// Plan 3e E8, M9, Q1: seated out of a fight, Stand takes the other-exits
// cell with the hazard edge, even in a room with another exit; its tap
// stands. Standing, the cell is the other-exits button again, and the old
// Stand is stale.
func TestStand_SeatedOutOfAFightStandTakesTheOtherExitsCell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	room.Exits["portal"] = exit.RoomExit{RoomId: 2}
	t.Cleanup(func() { delete(room.Exits, "portal") })

	require.Equal(t, "Other exits", otherExitsPlace(t, interactCtx(user, room)).Label, "standing: no Stand")

	sitDown(t, user)
	stand := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Stand", stand.Label, "Q1: always, other exits or not")
	require.Equal(t, "Stand up", stand.Aria)
	require.Equal(t, "position", stand.Warn, "sitting puts a cast at risk (E9): the edge Cast wears")
	require.Equal(t, buttons.HomeShortcut, stand.Home)
	require.Equal(t, buttons.ShortcutId(user.UserId, buttons.CellStand, "stand"), stand.Id)
	res := buttons.Press(interactCtx(user, room), stand.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "stand", res.Line)

	setCombatPositionParallel(user.Character, position.Standing)
	back := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Other exits", back.Label)
	require.False(t, buttons.Press(interactCtx(user, room), stand.Id, false).OK, "up again: the old Stand is stale")
}

// Plan 3e M9: prone out of a fight Stand comes forward too, with the edge.
func TestStand_ProneOutOfAFightStandComesForward(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	t.Cleanup(func() { setCombatPositionParallel(user.Character, position.Standing) })
	setCombatPositionParallel(user.Character, position.Prone)
	stand := otherExitsPlace(t, interactCtx(user, room))
	require.Equal(t, "Stand", stand.Label)
	require.Equal(t, "position", stand.Warn)
}

// Plan 3e M9: acting while seated, Stand outranks Cancel for the cell;
// standing again, Cancel takes it back (room 1's only exit is a T exit,
// K11).
func TestStand_ActingWhileSeatedShowsStandNotCancel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	sitDown(t, user)
	castSpell(t, user)
	require.Equal(t, "Stand", otherExitsPlace(t, interactCtx(user, room)).Label)
	setCombatPositionParallel(user.Character, position.Standing)
	require.Equal(t, "Cancel", otherExitsPlace(t, interactCtx(user, room)).Label, "up: Cancel is back")
}

// Plan 3e E8: knocked down in a fight, Flee's cell reads Stand (O15) with
// the hazard edge; standing, Flee wears none.
func TestStand_KnockedDownInAFightFleesCellWarns(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fightKit(t, user)
	t.Cleanup(func() { setCombatPositionParallel(user.Character, position.Standing) })
	flee := topByCell(t, user, room, uprightDeck, buttons.CellFlee)[buttons.CellFlee]
	require.Equal(t, "Flee", flee.Label)
	require.Equal(t, "", flee.Warn)
	setCombatPositionParallel(user.Character, position.Prone)
	stand := topByCell(t, user, room, uprightDeck, buttons.CellFlee)[buttons.CellFlee]
	require.Equal(t, "Stand", stand.Label)
	require.Equal(t, "position", stand.Warn)
	n := 0
	for _, b := range buttons.BuildTop(interactCtx(user, room)).Top {
		if b.Label == "Stand" {
			n++
		}
	}
	require.Equal(t, 1, n, "in a fight Flee's cell is the one Stand: the stand cell shows free only")
}
