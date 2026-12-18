package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// An exit may share its name with a mob command: Thornwall's `portal`
// (468 to 5215). A mob sent the bare word ran its own `portal` command and
// stayed behind.
func TestFollowEngine_AMobFollowsThroughAnExitNamedLikeACommand(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	r1.Exits["portal"] = exit.RoomExit{RoomId: 3}
	m := mobs.GetInstance(100)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	m.Character.RoomId = 1
	r1.AddMob(100)
	events.DrainAllQueuedEventsForTest()

	_, err := TryCommand("go", "portal", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	require.Equal(t, 3, alice.Character.RoomId, "fixture: the leader took the portal exit")
	require.Equal(t, 3, m.Character.RoomId, "the helper walked through it too")
}
