package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Section 6 (BAR round 4 C2 facts): a line a touch button sent runs as the
// server built it. A player's alias named like the button's verb runs from
// typing, never from a tap; system aliases still apply.
func TestTryCommand_APressSkipsThePlayersAliases(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, _ := getTestUserAndRoom(t)
	user.Aliases = map[string]string{"look": "zzunknownverb"}
	t.Cleanup(func() { user.Aliases = map[string]string{} })

	handled, err := TryCommand("look", "", user.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.False(t, handled, "premise: typed, the alias runs and is not a command")

	handled, err = TryCommand("look", "", user.UserId, events.CmdTyped|events.CmdButton)
	require.NoError(t, err)
	require.True(t, handled, "a press runs look itself")
}

// The guard's twin of isKnownCommandLine judges a button line as TryCommand
// runs it: without the player's aliases, with the system's.
func TestIsKnownButtonLine_IgnoresThePlayersAliases(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	user.Aliases = map[string]string{"zzpeek": "look"}
	t.Cleanup(func() { user.Aliases = map[string]string{} })
	require.True(t, isKnownCommandLine(user, room, "zzpeek"), "premise: typing the alias is known")
	require.False(t, isKnownButtonLine(user, room, "zzpeek"), "a button never sends a player's alias")
	require.True(t, isKnownButtonLine(user, room, "look"))
	require.Nil(t, commandAliasFor(user, events.CmdButton))
	require.NotNil(t, commandAliasFor(user, events.CmdTyped))
}
