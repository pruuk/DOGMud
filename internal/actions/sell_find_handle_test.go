package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// Typed `sell @<uuid>` reaches what it reached on master (review A-001):
// the pack and the bandolier by handle, never the component bag, whose
// lookup read no handle. A pile ref of the bag's pile does reach it (the
// pile ref is additive; a press acts as typing, owner ruling 2026-12-10).
func TestSellFind_TypedUUIDNeverReachesTheBag(t *testing.T) {
	const oreId = 94801
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		oreId: {ItemId: oreId, Name: "Iron Ore", NameSimple: "ore", Type: items.Object, Subtype: items.Mundane, IsComponent: true, Value: 5},
	}))
	ore := items.New(oreId)
	char := &characters.Character{ComponentItems: []items.Item{ore}}

	_, found := sellFindItemInChar(char, items.ItemHandleSigil+ore.UUID.String())
	require.False(t, found, "typed sell @<bag uuid> finds nothing, as on master")

	got, found := sellFindItemInChar(char, "ore")
	require.True(t, found, "a typed name still reaches the bag, as on master")
	require.Equal(t, ore.UUID, got.UUID)

	got, found = sellFindItemInChar(char, items.PileRef(items.StackKey(ore, false)))
	require.True(t, found, "the bag's pile ref reaches the bag, as the name does")
	require.Equal(t, ore.UUID, got.UUID)

	pack := items.New(oreId)
	char.Items = []items.Item{pack}
	got, found = sellFindItemInChar(char, items.ItemHandleSigil+pack.UUID.String())
	require.True(t, found, "the pack by handle, as on master")
	require.Equal(t, pack.UUID, got.UUID)
}
