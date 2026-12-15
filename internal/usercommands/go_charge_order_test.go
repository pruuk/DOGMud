package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// Movement parity 4b, owner ruling 2 on the open questions: walking into a
// locked door you cannot open used to cost the step's action points and
// stamina anyway, because the charge ran before the lock check. It now costs
// nothing.
func TestGo_ALockedDoorCostsNothing(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)

	orig, ok := room.Exits["north"]
	require.True(t, ok, "fixture premise: room 1 has a north exit")
	locked := orig
	locked.Lock = gamelock.Lock{Difficulty: 10}
	room.Exits["north"] = locked
	t.Cleanup(func() { room.Exits["north"] = orig })
	require.True(t, room.Exits["north"].Lock.IsLocked(), "fixture premise: the north exit is locked")

	stamina := user.Character.Stamina

	handled, err := Go("north", user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)
	require.Equal(t, 1, user.Character.RoomId, "the door stayed locked")
	require.Equal(t, stamina, user.Character.Stamina, "a locked door costs no stamina")
}

// Follow unification F1b: exhaustion is a mover-state refusal, asked before
// any exit-side check, so an exhausted player at an exit with an exit message
// reads only the exhausted line, not the message and then the refusal.
func TestGo_AnExhaustedPlayerReadsNoExitMessage(t *testing.T) {
	const squeeze = "You squeeze through the gap."
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)

	orig, ok := room.Exits["north"]
	require.True(t, ok, "fixture premise: room 1 has a north exit")
	withMessage := orig
	withMessage.ExitMessage = squeeze
	room.Exits["north"] = withMessage
	t.Cleanup(func() { room.Exits["north"] = orig })

	// A steep destination, so one step costs whole stamina points: a cheap
	// step costs a fraction the carry banks, which a player at 0 can still
	// take (actions/move_block_test.go's cliff, for the same reason).
	dest := rooms.LoadRoom(orig.RoomId)
	require.NotNil(t, dest, "fixture premise: the north room exists")
	const steep = "gotestscree"
	biomes := map[string]*rooms.BiomeInfo{steep: {BiomeId: steep, MovementCost: 2.5}}
	for _, name := range []string{room.Biome, dest.Biome} {
		if b, ok := rooms.GetBiome(name); ok {
			biomes[name] = b
		}
	}
	t.Cleanup(rooms.SeedBiomesForTest(biomes))
	origBiome := dest.Biome
	dest.Biome = steep
	t.Cleanup(func() { dest.Biome = origBiome })
	user.Character.Stamina = 0
	events.DrainQueuedMessagesForTest(user.UserId)

	handled, err := Go("north", user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)
	require.Equal(t, room.RoomId, user.Character.RoomId, "too tired to step")
	got := hoodTestText(user.UserId)
	require.Contains(t, got, tooExhaustedToMove)
	require.NotContains(t, got, squeeze, "no exit message for a step that cannot happen")
	require.Empty(t, events.DrainQueuedUserInputsForTest(user.UserId), "no exit-message re-run queued")
}
