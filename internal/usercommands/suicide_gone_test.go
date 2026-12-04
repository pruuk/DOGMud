package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/stretchr/testify/require"
)

// O23 (owner, 2026-12-04): the player command suicide leaves the game.
// Death at zero health never ran through it, so nothing else changes, and
// the mob command suicide stays (content runs `suicide vanish`).
func TestSuicide_PlayersCannotTypeIt(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.SetPoolFraction(characters.PoolHealth, 1.0)
	full := user.Character.Health
	require.Positive(t, full, "premise: the player has health")

	for _, flags := range []events.EventFlag{0, events.CmdTyped | events.CmdFromClient} {
		handled, err := TryCommand("suicide", "", user.UserId, flags)
		require.NoError(t, err)
		require.False(t, handled, "flags %d: suicide is no player command (the unknown-command path)", flags)
		require.True(t, user.Character.IsAlive(), "flags %d: the player is alive", flags)
		require.Equal(t, full, user.Character.Health, "flags %d: at full health", flags)
	}

	addSkeleton(t, room, 101)
	handled, err := mobcommands.TryCommand("suicide", "vanish", 101)
	require.NoError(t, err)
	require.True(t, handled, "the mob command suicide stays")
}
