package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// E3, M7: the last cast and the last craft per station are plain records
// that survive until Forget (PlayerDespawn).
func TestLastAction_SetGetCopyAndForget(t *testing.T) {
	const uid = 880011
	t.Cleanup(func() { Forget(uid) })
	Forget(uid)

	_, ok := LastCastOf(uid)
	require.False(t, ok, "no cast, no record")
	_, ok = LastCraftOf(uid, "forge")
	require.False(t, ok, "no craft, no record")

	SetLastCast(uid, LastCast{SpellId: "firebolt", Target: "#12"})
	got, ok := LastCastOf(uid)
	require.True(t, ok)
	require.Equal(t, LastCast{SpellId: "firebolt", Target: "#12"}, got)
	got.SpellId = "changed"
	again, _ := LastCastOf(uid)
	require.Equal(t, "firebolt", again.SpellId, "LastCastOf hands out a copy")

	SetLastCast(uid, LastCast{SpellId: "heal", Target: ""})
	again, _ = LastCastOf(uid)
	require.Equal(t, LastCast{SpellId: "heal"}, again, "a new cast replaces the old")

	SetLastCraft(uid, "forge", "sword")
	SetLastCraft(uid, "", "rope")
	id, ok := LastCraftOf(uid, "forge")
	require.True(t, ok)
	require.Equal(t, "sword", id)
	id, ok = LastCraftOf(uid, "")
	require.True(t, ok)
	require.Equal(t, "rope", id, "no station is its own key")
	_, ok = LastCraftOf(uid, "loom")
	require.False(t, ok, "another station has no record")
	SetLastCraft(uid, "forge", "axe")
	id, _ = LastCraftOf(uid, "forge")
	require.Equal(t, "axe", id)

	Forget(uid)
	_, ok = LastCastOf(uid)
	require.False(t, ok, "Forget drops the cast")
	_, ok = LastCraftOf(uid, "forge")
	require.False(t, ok, "Forget drops the crafts")
}
