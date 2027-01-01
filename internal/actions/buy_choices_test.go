package actions

import (
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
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
		{Key: "Trinket", Label: "Trinket", Request: "Trinket", Stock: 1},
		{Key: "Rusty Pot", Label: "Rusty Pot", Request: "Rusty Pot", Stock: 1},
		{Key: "2.Trinket", Label: "Trinket #2", Request: "2.Trinket", Stock: 1},
	}, choicesNamed([]string{"Trinket", "Rusty Pot", "Trinket"}, nil, nil, nil))
}

// B12 (review): Buy's match ignores case and apostrophes
// (util.NormalizeForMatch), so two names that differ only there are twins to
// it, and the second must ask by position or its press buys the first.
func TestChoicesNamed_TwinsAsBuyMatchesThem(t *testing.T) {
	names := []string{"Healer's Root", "Healers Root", "healers root"}
	choices := choicesNamed(names, nil, nil, nil)
	require.Equal(t, []BuyChoice{
		{Key: "Healer's Root", Label: "Healer's Root", Request: "Healer's Root", Stock: 1},
		{Key: "2.Healers Root", Label: "Healers Root #2", Request: "2.Healers Root", Stock: 1},
		{Key: "3.healers root", Label: "healers root #3", Request: "3.healers root", Stock: 1},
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
	names, _, stocks, keys := shelfChoiceNames(buyer, si, now)
	require.Equal(t, []string{"Trinket"}, names, "the cap of one leaves one row, as Buy will see it")
	require.Equal(t, []int{1}, stocks, "each shelf row has stock 1")
	require.Len(t, si.AffixedStock, 2, "the living shop is not trimmed by a level build")
	require.Equal(t, []int{12, 14}, []int{si.AffixedStock[0].Price, si.AffixedStock[1].Price},
		"nor shifted in place: slices.Delete on a shared backing array would move the rows")
	res := tryPurchaseFromInventory(buyer, choicesNamed(names, nil, stocks, keys)[0].Request, nil, si)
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
	names, itms, stocks, keys := shelfChoiceNames(buyer, si, now)
	choices := choicesNamed(names, itms, stocks, keys)
	require.Len(t, choices, 2)
	require.NotEqual(t, choices[0].Key, choices[1].Key, "twin shelf baubles have distinct stable keys")
	for _, c := range choices {
		require.NotNil(t, c.Item, "a shelf row carries the item it sells")
		require.Equal(t, "Trinket", c.Item.NameFor(buyer.GetUserId()))
		require.Equal(t, 1, c.Stock, "each shelf row is a single unique item")
	}
	// A button's line has no "from" clause, so Buy passes the request on as
	// written (buy.go:333-349 lower-cases only when it parses "from"); the
	// match ignores case itself (util.NormalizeForMatch, util.go:564-569).
	// The test passes the request exactly as the button's line carries it.
	res := tryPurchaseFromInventory(buyer, choices[1].Request, nil, si)
	require.True(t, res.Success, "res=%+v", res)
	require.Equal(t, 86, buyer.GetCharacter().Gold, "the second row's own price")
}

// Review A-010 / spec 3b 1.1a: each item row carries the item it sells, so
// the button can draw its icon; a condition row carries none. The label is the
// item's name row for row (the twin "#2" aside).
func TestBuyChoices_ItemRowsCarryTheirItem(t *testing.T) {
	defer seedSellItemSpecs()()
	defer conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{1: {ConditionId: 1, Name: "Blessing"}})()
	shops.IsolateForTest(t)
	buyer := shelfBuyer(t, 1, 100)
	shopMob := &mobs.Mob{MobId: 77, Zone: "NoShelfZone"}
	shopMob.Character.Shop = characters.Shop{
		{ItemId: sellTestItemId, Quantity: 1, QuantityMax: 1},
		{ItemId: sellTestComponentId, Quantity: 1, QuantityMax: 1},
		{ConditionId: 1, Price: 100, Quantity: 1, QuantityMax: 1},
	}
	choices := BuyChoices(buyer, shopMob, nil)
	require.Len(t, choices, 3)
	require.Equal(t, "iron sword", choices[0].Label)
	require.Equal(t, "iron ore", choices[1].Label)
	for _, c := range choices[:2] {
		require.NotNil(t, c.Item, "%s is an item row", c.Label)
		require.Equal(t, c.Label, c.Item.NameFor(buyer.GetUserId()))
	}
	require.Equal(t, sellTestItemId, choices[0].Item.ItemId)
	require.Equal(t, sellTestComponentId, choices[1].Item.ItemId)
	require.Equal(t, "Blessing", choices[2].Label)
	require.Nil(t, choices[2].Item, "a condition row is not an item")
	require.Equal(t, 1, choices[0].Stock)
	require.Equal(t, 1, choices[1].Stock)
	require.Equal(t, 1, choices[2].Stock)
}

// #1097: BuyChoices reports available stock for legacy shops (finite > 0,
// unlimited -1 when Quantity <= 0, and 1 for conditions) and for
// ShopInventory base stock + shelf items.
func TestBuyChoices_ReportsStockForLegacyAndInventoryShops(t *testing.T) {
	defer seedSellItemSpecs()()
	defer conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{1: {ConditionId: 1, Name: "Blessing"}})()
	shops.IsolateForTest(t)
	buyer := shelfBuyer(t, 1, 100)

	shopMob := &mobs.Mob{MobId: 78, Zone: "NoShelfZone"}
	shopMob.Character.Shop = characters.Shop{
		{ItemId: sellTestItemId, Quantity: 15, QuantityMax: 20},
		{ItemId: sellTestComponentId, Quantity: 0, QuantityMax: 0},
		{ConditionId: 1, Price: 100, Quantity: 5, QuantityMax: 5},
	}
	choices := BuyChoices(buyer, shopMob, nil)
	require.Len(t, choices, 3)
	require.Equal(t, 15, choices[0].Stock, "finite legacy stock")
	require.Equal(t, -1, choices[1].Stock, "unlimited legacy stock when Quantity <= 0")
	require.Equal(t, 1, choices[2].Stock, "condition rows always report stock 1")

	now := stolenTestNow
	si := shelfBuyFixture(t, 12, now)
	si.Stock = []shops.StockEntry{
		{ItemId: sellTestItemId, Current: 7},
	}
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: newBauble(t, "Trinket", "trinket", 12, baubles.StatusFallback), Price: 12, AddedAt: now},
	}
	names, itms, stocks, keys := shelfChoiceNames(buyer, si, now)
	invChoices := choicesNamed(names, itms, stocks, keys)
	require.Len(t, invChoices, 2)
	require.Equal(t, 7, invChoices[0].Stock, "ShopInventory base stock uses entry.Current")
	require.Equal(t, 1, invChoices[1].Stock, "ShopInventory affixed shelf item has stock 1")
	require.NotEqual(t, invChoices[0].Key, invChoices[1].Key)
	require.True(t, HasBuyChoices(shopMob, nil))
	shopMob.Character.Shop = nil
	require.False(t, HasBuyChoices(shopMob, nil))
}

// #1097 CAR A-001: multi-buy pins continuation to unit 1's base StockEntry
// and never silently falls through to a higher-priced AffixedStock shelf item
// when base stock runs out mid-loop; buying an affixed shelf item with
// quantity > 1 stops after 1 unit.
func TestBuy_MultiBuyPinsBaseStockAndStopsBeforeAffixedShelf(t *testing.T) {
	defer seedSellItemSpecs()()
	now := stolenTestNow
	si := shelfBuyFixture(t, 12, now)
	si.Stock = []shops.StockEntry{
		{ItemId: sellTestItemId, Current: 2},
	}
	affixedSword := items.New(sellTestItemId)
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: affixedSword, Price: 400, AddedAt: now},
	}
	buyer := shelfBuyer(t, 1, 1000)

	// Simulate tryMerchant's pinned loop: buy 3 when only 2 base exist and 1
	// expensive affixed shelf sword shares the same Spec.Name.
	first := tryPurchaseFromInventoryPinned(buyer, "iron sword", nil, si, buyPin{})
	require.True(t, first.Success)
	require.False(t, first.fromShelf)
	pin := buyPin{pinned: true, saleType: first.SaleType, itemId: first.ItemId}
	second := tryPurchaseFromInventoryPinned(buyer, "iron sword", nil, si, pin)
	require.True(t, second.Success)
	third := tryPurchaseFromInventoryPinned(buyer, "iron sword", nil, si, pin)
	require.False(t, third.Success, "must stop when base stock hits 0 instead of buying the 400g affixed shelf item")
	require.Equal(t, BuyReasonOutOfStock, third.Reason)
	require.Len(t, si.AffixedStock, 1, "affixed shelf item remains untouched")
}

// B19: the biome rule Forage reads.
func TestForageableBiome(t *testing.T) {
	require.False(t, ForageableBiome(nil))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}, "city": {BiomeId: "city"}}))
	t.Cleanup(rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		"TestForest": {
			Name: "TestForest",
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    1,
				Categories: []string{"raw_wood"},
			},
		},
	}))
	require.True(t, ForageableBiome(&rooms.Room{Zone: "TestForest", Biome: "forest"}))
	require.False(t, ForageableBiome(&rooms.Room{Zone: "TestForest", Biome: "city"}))
}
