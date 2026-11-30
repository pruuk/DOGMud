package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/stretchr/testify/require"
)

// D19, B7: duplicates are numbered among what the viewer perceives, in room
// order, as look's roster numbers them; a hidden twin and a stale listing
// are never counted, and a unique name has no number.
func TestPerceivedMobOrdinals_CountsOnlyWhatTheViewerPerceives(t *testing.T) {
	room := &Room{RoomId: 9801}
	guard := func(id int) *mobs.Mob {
		m := &mobs.Mob{MobId: 1, InstanceId: id}
		m.Character.Name = "Gate Guard"
		return m
	}
	// Each mob's InstanceId is the key it is seeded under: SeedMobsForTest
	// stores the map as given and never rewrites InstanceId. Room order is
	// a, hidden, b, stale.
	a, hidden, b, stale := guard(801), guard(802), guard(803), guard(804)
	other := &mobs.Mob{MobId: 2, InstanceId: 805}
	other.Character.Name = "Rat"
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1}, 2: {MobId: 2}},
		map[int]*mobs.Mob{a.InstanceId: a, hidden.InstanceId: hidden, b.InstanceId: b, stale.InstanceId: stale, other.InstanceId: other}))
	for _, id := range []int{801, 802, 803, 804, 805} {
		room.AddMob(id)
	}
	// AddMob sets Character.RoomId to the room, so the stale listing (a mob
	// still listed here whose own room is elsewhere) is made after it.
	stale.Character.RoomId = 9999
	hidden.Character.Awareness = awareness.NewMachine()
	seenByHide(t, &hidden.Character)
	viewer := characters.New()
	got := room.PerceivedMobOrdinals(viewer)
	require.Equal(t, map[int]int{801: 1, 803: 2}, got, "the hidden 802 and the stale 804 are not counted; the rat is unique")
}
