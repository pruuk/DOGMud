package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Follow unification 1.3 step 1: a RoomChange says why the mover moved.
// Only Go and the flees name walk or flee; every other move is other.
func moveCauseScene(t *testing.T) {
	t.Helper()
	t.Cleanup(SeedRoomsForTest(map[int]*Room{
		1: {RoomId: 1, Zone: "TestZone", Exits: map[string]exit.RoomExit{"north": {RoomId: 2}}},
		2: {RoomId: 2, Zone: "TestZone", Exits: map[string]exit.RoomExit{"south": {RoomId: 1}}},
	}, map[string]*ZoneConfig{"TestZone": {Name: "TestZone", RoomId: 1, RoomIds: map[int]struct{}{1: {}, 2: {}}}}))
	u := users.NewTestUser(1, "alice", "Aliceia", 1001)
	u.Character.RoomId = 1
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: u}))
	LoadRoom(1).AddPlayer(1)
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
}

func onlyRoomChange(t *testing.T) events.RoomChange {
	t.Helper()
	got := events.DrainQueuedByTypeForTest(events.RoomChange{}.Type())
	require.Len(t, got, 1)
	return got[0].(events.RoomChange)
}

func TestMoveCause_MoveToRoomIsOther(t *testing.T) {
	moveCauseScene(t)
	require.NoError(t, MoveToRoom(1, 2))
	require.Equal(t, events.CauseOther, onlyRoomChange(t).Cause)
}

func TestMoveCause_MoveToRoomByCarriesTheCause(t *testing.T) {
	for _, cause := range []events.MoveCause{events.CauseWalk, events.CauseFlee} {
		moveCauseScene(t)
		require.NoError(t, MoveToRoomBy(1, 2, cause))
		require.Equal(t, cause, onlyRoomChange(t).Cause)
	}
}
