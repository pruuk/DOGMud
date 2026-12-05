package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/stretchr/testify/require"
)

// O16 (owner, 2026-12-04): `break` leaves the game, for players and mobs,
// with the Attack level's Break off. To leave a fight, players use Flee.
func TestBreak_IsGoneForPlayersAndMobs(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	fight(t, user)

	handled, err := TryCommand("break", "", user.UserId, 0)
	require.NoError(t, err)
	require.False(t, handled, "break is no player command (the unknown-command path)")
	require.True(t, user.Character.IsInCombat(), "the player is still fighting")

	require.NotContains(t, attackKeys(t, interactCtx(user, room), true), "break",
		"the Attack level in a fight lists no Break off")

	addSkeleton(t, room, 101)
	handled, err = mobcommands.TryCommand("break", "", 101)
	require.NoError(t, err)
	require.False(t, handled, "break is no mob command")
}
