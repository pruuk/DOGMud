package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const playerLoafItemId = 999962

// spoiledFoodForTest is a Stale Loaf (playerLoafItemId) gone bad: made at
// round 1 with the round count at 1000. Seeding its spec replaces the whole
// test item registry until the test ends, so any other item the test
// carries alongside it is unregistered (Item.IsValid false) from here on.
func spoiledFoodForTest(t *testing.T) items.Item {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		playerLoafItemId: {ItemId: playerLoafItemId, Name: "Stale Loaf", NameSimple: "loaf", Type: items.Food,
			Subtype: items.Edible, Uses: 1,
			Aging: items.AgingThresholds{FermentRounds: 10, PeakRounds: 20, DecayRounds: 30, SpoilRounds: 40}},
	}))
	origRound := util.GetRoundCount()
	util.SetRoundCountForTest(1000)
	t.Cleanup(func() { util.SetRoundCountForTest(origRound) })
	loaf := items.New(playerLoafItemId)
	loaf.CraftedRound = 1
	require.True(t, loaf.IsSpoiledFood(util.GetRoundCount()), "premise: the loaf has gone bad")
	return loaf
}

// #277: the player's refusal keeps its words now the check is shared.
func TestEat_SpoiledFoodIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	loaf := spoiledFoodForTest(t)
	user, room := getTestUserAndRoom(t)
	orig := user.Character.Items
	t.Cleanup(func() { user.Character.Items = orig })
	user.Character.Items = []items.Item{loaf}
	events.DrainQueuedMessagesForTest(user.UserId)

	Eat("loaf", user, room, 0)

	assert.Contains(t, sentTo(user), "The food has gone bad!")
	assert.Len(t, user.Character.Items, 1, "the loaf is not eaten")
}
