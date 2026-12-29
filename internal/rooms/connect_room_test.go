package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/stretchr/testify/require"
)

// #952: ConnectRoom must preserve players, mobs, floor items, signs, and lock
// rotation state in a live room instead of overwriting it with an empty
// template copy, while keeping runtime state out of the saved template file.
func TestConnectRoom_PreservesLivePlayersMobsItemsAndSigns(t *testing.T) {
	lockMemoryRoom(t)

	m := &mobs.Mob{InstanceId: 77}
	m.Character.RoomId = lockMemoryRoomId
	mobs.SetInstanceForTest(77, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(77, nil) })

	live := rotatedLockRoom(t)
	live.AddPlayer(42)
	live.AddMob(77)
	floorItem := items.Item{ItemId: 501}
	live.AddItem(floorItem, false)
	live.AddSign("Welcome", 42, 10)
	require.Contains(t, live.GetMobs(), 77, "premise: mob added to live room")

	require.NoError(t, ConnectRoom(lockMemoryRoomId, 101, "east"))

	after := LoadRoom(lockMemoryRoomId)
	require.NotNil(t, after)
	require.Equal(t, 101, after.Exits["east"].RoomId, "new exit added to live room")
	require.Equal(t, uint64(1), after.Exits["north"].Lock.RotationSeed, "existing lock rotation preserved")
	require.Contains(t, after.GetPlayers(), 42, "player preserved in live room")
	require.Contains(t, after.GetMobs(), 77, "mob preserved in live room")
	require.Len(t, after.Items, 1, "floor item preserved in live room")
	require.Equal(t, 501, after.Items[0].ItemId)
	require.Len(t, after.Signs, 1, "sign preserved in live room")

	// Saved template carries the new exit and zero runtime floor items/signs.
	InvalidateTemplateCache(lockMemoryRoomId)
	tpl := LoadRoomTemplate(lockMemoryRoomId)
	require.NotNil(t, tpl)
	require.Equal(t, 101, tpl.Exits["east"].RoomId, "new exit persisted to template")
	require.Empty(t, tpl.Items, "runtime floor items must not leak into template")
	require.Empty(t, tpl.Signs, "runtime signs must not leak into template")
}
