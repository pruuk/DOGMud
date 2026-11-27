package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// D16: two corpses of one mob made in the same round share MobId and
// RoundCreated, so the old pair named the first one. A salvage that names the
// second by its serial salvages and removes the second; the first stays.
func TestSalvageCorpse_ASerialNamesOneOfTwoSameRoundTwins(t *testing.T) {
	salvager, room := salvageSightScene(t, "city")
	twin := rooms.Corpse{MobId: salvageSightMobId, RoundCreated: 7}
	twin.Character.Name = "Grey Wolf"
	room.Corpses = nil
	room.AddCorpse(twin)
	room.AddCorpse(twin)
	first, second := room.Corpses[0], room.Corpses[1]
	require.NotEqual(t, first.Serial, second.Serial)

	result := Salvage(&UserActor{User: salvager, Room: room}, SalvageOptions{
		TargetCorpse:             true,
		TargetCorpseMobId:        salvageSightMobId,
		TargetCorpseRoundCreated: 7,
		TargetCorpseSerial:       second.Serial,
	})
	require.True(t, result.RollHappened, "fixture must reach the salvage roll: %q", result.Reason)
	require.Len(t, room.Corpses, 1)
	require.Equal(t, first.Serial, room.Corpses[0].Serial, "the first twin stays; the second was salvaged")
}
