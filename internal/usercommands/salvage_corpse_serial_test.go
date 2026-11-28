package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/stretchr/testify/require"
)

// D16: `salvage corpse!<serial>` among two same-round twins begins the
// salvage of that corpse, and the activity carries its serial to the
// completing tick (hooks.resolveCorpseSalvage reads the same keys).
func TestSalvage_CorpseIdFormStashesThatCorpsesSerial(t *testing.T) {
	const wolfMobId = 94951
	user, room := questGearHolder(t, items.Item{})
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{
		wolfMobId: {MobId: wolfMobId, Groups: []string{"animal"}},
	}, map[int]*mobs.Mob{}))
	user.Character.Activity = activity.NewMachine()

	twin := rooms.Corpse{MobId: wolfMobId, RoundCreated: 9}
	twin.Character.Name = "Grey Wolf"
	room.Corpses = nil
	room.AddCorpse(twin)
	room.AddCorpse(twin)
	first, second := room.Corpses[0], room.Corpses[1]
	require.NotEqual(t, first.Serial, second.Serial)
	sentTo(user)

	_, err := Salvage(second.ShorthandId(), user, room, 0)
	require.NoError(t, err)
	require.False(t, user.Character.IsFree(), "the salvage began: %s", sentTo(user))
	require.Equal(t, int(second.Serial), user.Character.GetMiscData(actions.SalvageCorpseSerialKey))
	require.Equal(t, int(second.RoundCreated), user.Character.GetMiscData(actions.SalvageCorpseRoundKey))
}
