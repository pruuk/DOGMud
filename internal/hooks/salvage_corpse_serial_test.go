package hooks

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	salvageSerialRoomId  = 7370
	salvageSerialUserId  = 7371
	salvageSerialMobId   = 98371
	salvageSerialStashed = actions.SalvageCorpseSerialKey
)

// D16: the multi-round salvage activity carries the corpse's serial, so the
// completing tick salvages the corpse the player started on, not the first of
// two same-round twins.
func TestResolveCorpseSalvage_TheStashedSerialNamesTheSecondTwin(t *testing.T) {
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		0: {SpeciesId: 0, Name: "Human", Size: species.Medium, Selectable: true},
	}))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"city": {BiomeId: "city", Lamp: rooms.LampPtr(90)},
	}))
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{
		salvageSerialMobId: {MobId: salvageSerialMobId, Groups: []string{"animal"}},
	}, map[int]*mobs.Mob{}))
	room := &rooms.Room{RoomId: salvageSerialRoomId, Biome: "city"}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{salvageSerialRoomId: room}, map[string]*rooms.ZoneConfig{}))

	user := users.NewTestUser(salvageSerialUserId, "kael", "Kael", 97371)
	user.Character = characters.New()
	user.Character.Name = "Kael"
	user.Character.RoomId = salvageSerialRoomId
	user.Character.SetUserId(salvageSerialUserId)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{salvageSerialUserId: user}))
	room.AddPlayer(salvageSerialUserId)
	events.DrainQueuedMessagesForTest(salvageSerialUserId)

	twin := rooms.Corpse{MobId: salvageSerialMobId, RoundCreated: 4}
	twin.Character.Name = "Grey Wolf"
	room.AddCorpse(twin)
	room.AddCorpse(twin)
	first, second := room.Corpses[0], room.Corpses[1]

	user.Character.SetMiscData(actions.SalvageCorpseRoundKey, int(second.RoundCreated))
	user.Character.SetMiscData(salvageSerialStashed, int(second.Serial))
	resolveCorpseSalvage(user, "98371")

	require.Len(t, room.Corpses, 1, "the salvage must consume one corpse")
	require.Equal(t, first.Serial, room.Corpses[0].Serial, "the second twin was salvaged; the first stays")
	require.Nil(t, user.Character.GetMiscData(salvageSerialStashed), "the stash is cleared at teardown")
}
