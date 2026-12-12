package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Owner 2026-12-12: the player command tutorial is gone. Typed, from the
// client or not, it takes the unknown-command path, in The Void and out of
// it, and nobody moves.
func TestTutorial_PlayersCannotTypeIt(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	for _, where := range []int{room.RoomId, -1} {
		if where == -1 {
			user, _ = voidScene(t, 9071)
		}
		for _, flags := range []events.EventFlag{0, events.CmdTyped | events.CmdFromClient} {
			handled, err := TryCommand("tutorial", "", user.UserId, flags)
			require.NoError(t, err)
			require.False(t, handled, "room %d, flags %d: tutorial is no player command", where, flags)
			require.Equal(t, where, user.Character.RoomId, "room %d, flags %d: nobody moved", where, flags)
		}
	}
}

// Owner 2026-12-12: the start question says plainly that choice 1 cannot be
// had later.
func TestStart_TheRouteQuestionSaysThereIsNoWayBack(t *testing.T) {
	user, void := voidScene(t, 9072)
	_, err := Start("", user, void, events.CmdNone)
	require.NoError(t, err)
	require.Contains(t, drainSentText(user.UserId), "You can't come back to choice 1 later")
}
