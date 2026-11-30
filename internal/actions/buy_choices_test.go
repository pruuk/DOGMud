package actions

import (
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// B12: a second row of one name asks by position, as Buy selects, and its
// label carries " #2" so the two buttons read apart after ShortLabel (review
// I1).
func TestChoicesNamed_TellsTwinRowsApartByPosition(t *testing.T) {
	require.Equal(t, []BuyChoice{
		{Label: "Trinket", Request: "Trinket"},
		{Label: "Rusty Pot", Request: "Rusty Pot"},
		{Label: "Trinket #2", Request: "2.Trinket"},
	}, choicesNamed([]string{"Trinket", "Rusty Pot", "Trinket"}))
}

// B12 (review): Buy's match ignores case and apostrophes
// (util.NormalizeForMatch), so two names that differ only there are twins to
// it, and the second must ask by position or its press buys the first.
func TestChoicesNamed_TwinsAsBuyMatchesThem(t *testing.T) {
	names := []string{"Healer's Root", "Healers Root", "healers root"}
	choices := choicesNamed(names)
	require.Equal(t, []BuyChoice{
		{Label: "Healer's Root", Request: "Healer's Root"},
		{Label: "Healers Root #2", Request: "2.Healers Root"},
		{Label: "healers root #3", Request: "3.healers root"},
	}, choices)
	for i, c := range choices {
		pick, _ := util.FindMatchIndexIn(c.Request, names...)
		require.Equal(t, i, pick, "the request %q selects its own row, as Buy selects", c.Request)
	}
}

// B12 (fact review): a shelf over its cap is trimmed by Buy before it
// selects (buy.go:545, EnforceAffixedCap), so BuyChoices counts rows on the
// trimmed shelf too, or a button would name a row by the wrong position. It
// trims a copy: the living shop is unchanged by a level build.
func TestBuyChoices_CountRowsAsBuyDoesAfterTheCap(t *testing.T) {
	now := stolenTestNow
	si := shelfBuyFixture(t, 1, now)
	old := newBauble(t, "Trinket", "trinket", 12, baubles.StatusFallback)
	newer := newBauble(t, "Trinket", "trinket", 14, baubles.StatusFallback)
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: old, Price: 12, AddedAt: now.Add(-2 * time.Hour)},
		{Item: newer, Price: 14, AddedAt: now.Add(-time.Hour)},
	}
	buyer := shelfBuyer(t, 1, 100)
	names := shelfChoiceNames(buyer, si, now)
	require.Equal(t, []string{"Trinket"}, names, "the cap of one leaves one row, as Buy will see it")
	require.Len(t, si.AffixedStock, 2, "the living shop is not trimmed by a level build")
	require.Equal(t, []int{12, 14}, []int{si.AffixedStock[0].Price, si.AffixedStock[1].Price},
		"nor shifted in place: slices.Delete on a shared backing array would move the rows")
	res := tryPurchaseFromInventory(buyer, choicesNamed(names)[0].Request, nil, si)
	require.True(t, res.Success, "res=%+v", res)
	require.Equal(t, 86, buyer.GetCharacter().Gold, "the row the button named: the newer one, which the cap kept")
}

// B12: the shelf's rows reach BuyChoices from the catalogue Buy matches
// (inventoryCatalog), and the second twin's request buys the second row.
func TestBuyChoices_NameARowBuyFinds(t *testing.T) {
	now := stolenTestNow
	si := shelfBuyFixture(t, 12, now)
	first := newBauble(t, "Trinket", "trinket", 12, baubles.StatusFallback)
	second := newBauble(t, "Trinket", "trinket", 14, baubles.StatusFallback)
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: first, Price: 12, AddedAt: now.Add(-2 * time.Hour)},
		{Item: second, Price: 14, AddedAt: now.Add(-time.Hour)},
	}
	buyer := shelfBuyer(t, 1, 100)
	names := shelfChoiceNames(buyer, si, now)
	choices := choicesNamed(names)
	require.Len(t, choices, 2)
	// A button's line has no "from" clause, so Buy passes the request on as
	// written (buy.go:333-349 lower-cases only when it parses "from"); the
	// match ignores case itself (util.NormalizeForMatch, util.go:564-569).
	// The test passes the request exactly as the button's line carries it.
	res := tryPurchaseFromInventory(buyer, choices[1].Request, nil, si)
	require.True(t, res.Success, "res=%+v", res)
	require.Equal(t, 86, buyer.GetCharacter().Gold, "the second row's own price")
}

// B19: the biome rule Forage reads.
func TestForageableBiome(t *testing.T) {
	require.False(t, ForageableBiome(nil))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}, "city": {BiomeId: "city"}}))
	require.True(t, ForageableBiome(&rooms.Room{Biome: "forest"}))
	require.False(t, ForageableBiome(&rooms.Room{Biome: "city"}))
}
