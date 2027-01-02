package shops

import (
	"sync"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedBottles registers the four real bottle items, which all share
// component_tag "bottle" and differ in material tier. This is the collision
// that made the map-order resolver dangerous.
func seedBottles(t *testing.T) func() {
	t.Helper()
	return items.SeedItemsForTest(map[int]*items.ItemSpec{
		40043: {ItemId: 40043, Name: "clay flask", ComponentTag: "bottle", MaterialTier: 1},
		40006: {ItemId: 40006, Name: "glass vial", ComponentTag: "bottle", MaterialTier: 1},
		40044: {ItemId: 40044, Name: "sealed phial", ComponentTag: "bottle", MaterialTier: 3},
		40045: {ItemId: 40045, Name: "crystalline decanter", ComponentTag: "bottle", MaterialTier: 4},
	})
}

// TestFindStockedIngredientIsDeterministic is the whole reason this function
// exists. items.FindSpecByComponentTag ranges a Go map, so it answered
// differently between calls; two independent callers could therefore verify
// stock of one bottle and deduct another.
func TestFindStockedIngredientIsDeterministic(t *testing.T) {
	defer seedBottles(t)()

	inv := &ShopInventory{Stock: []StockEntry{
		{ItemId: 40045, Current: 5}, // decanter, tier 4
		{ItemId: 40043, Current: 5}, // clay flask, tier 1
		{ItemId: 40044, Current: 5}, // sealed phial, tier 3
	}}

	first := FindStockedIngredient(inv, "bottle")
	if first == nil {
		t.Fatal("no bottle resolved from a shop stocking three of them")
	}
	for range 300 {
		got := FindStockedIngredient(inv, "bottle")
		if got == nil || got.ItemId != first.ItemId {
			t.Fatalf("resolution flipped between identical calls: %d then %v. "+
				"That is the map-order bug this function replaces.", first.ItemId, got)
		}
	}
	if first.ItemId != 40043 {
		t.Errorf("resolved item %d, want the tier-1 clay flask 40043 — cheapest "+
			"material first, matching player crafting", first.ItemId)
	}
}

// TestFindStockedIngredientOnlyConsidersStock pins the property that closes the
// free-craft hole: an item the shop does NOT stock can never be selected.
//
// Previously the resolver drew from the global item registry, so it could name
// an item with no stock entry; RemoveStockAtRound then removed 0 and the shop
// crafted for free.
func TestFindStockedIngredientOnlyConsidersStock(t *testing.T) {
	defer seedBottles(t)()

	// Stocks ONLY the decanter, even though cheaper bottles exist in the registry.
	inv := &ShopInventory{Stock: []StockEntry{{ItemId: 40045, Current: 2}}}

	got := FindStockedIngredient(inv, "bottle")
	if got == nil || got.ItemId != 40045 {
		t.Fatalf("resolved %v, want the decanter 40045 — the only bottle stocked. "+
			"Naming an unstocked item is how the shop crafted for free.", got)
	}
}

// TestFindStockedIngredientReportsNothingWhenUnstocked pins the nil contract.
// A caller treating nil as "fine" reintroduces the free craft.
func TestFindStockedIngredientReportsNothingWhenUnstocked(t *testing.T) {
	defer seedBottles(t)()

	inv := &ShopInventory{Stock: []StockEntry{{ItemId: 99999, Current: 5}}}
	if got := FindStockedIngredient(inv, "bottle"); got != nil {
		t.Fatalf("resolved %v from a shop stocking no bottles; want nil", got)
	}
	if got := FindStockedIngredient(nil, "bottle"); got != nil {
		t.Fatalf("resolved %v from a nil inventory; want nil", got)
	}
}

func TestResolveRecipeIngredients_MaterialCategoryAndStockReserve(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50001: {ItemId: 50001, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		50002: {ItemId: 50002, Name: "steel ingot", ComponentTag: "steel-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 2, Value: 25},
	})()

	recipe := &crafting.RecipeSpec{
		RecipeId: "test-cat-reserve",
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
	}
	cfg := DefaultPricingConfig()

	inv := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50001, MaxStock: 10, Current: 1}, // T1: below 25% reserve (2), available under ReserveFixed(0)
		{ItemId: 50002, MaxStock: 10, Current: 5}, // T2: above 25% reserve (2), avail = 3
	}}

	// ReservePercent(0.25): Iron reserve=max(1, 2)=2 -> avail -1 (ineligible); picks Steel.
	picks, ok := ResolveRecipeIngredients(recipe, inv, cfg, ReservePercent, 0.25, "Kerra")
	require.True(t, ok)
	require.Len(t, picks, 1)
	assert.False(t, picks[0].FromAffixed)
	assert.Equal(t, 50002, picks[0].ItemId, "ReservePercent must skip Iron (below reserve) and pick Steel")

	// ReserveFixed(0): explicitly honors 0 with NO floor clamp -> Iron has avail=1, picks Iron (cheapest).
	picks, ok = ResolveRecipeIngredients(recipe, inv, cfg, ReserveFixed, 0, "Kerra")
	require.True(t, ok)
	require.Len(t, picks, 1)
	assert.Equal(t, 50001, picks[0].ItemId, "ReserveFixed(0) must honor 0 without clamping to 1 and pick cheapest Iron")

	// ReserveFixed(1): Iron reserve=1 -> avail=0 (ineligible); picks Steel.
	picks, ok = ResolveRecipeIngredients(recipe, inv, cfg, ReserveFixed, 1, "Kerra")
	require.True(t, ok)
	require.Len(t, picks, 1)
	assert.Equal(t, 50002, picks[0].ItemId, "ReserveFixed(1) must reserve 1 Iron and pick Steel")

	// ReservePercent hard floor of 1 with small MaxStock=2: Current=1 blocked, Current=2 allowed.
	smallInv := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50001, MaxStock: 2, Current: 1},
	}}
	_, ok = ResolveRecipeIngredients(recipe, smallInv, cfg, ReservePercent, 0.25, "Kerra")
	assert.False(t, ok, "ReservePercent must enforce floor 1 when MaxStock=2, Current=1")

	smallInv.Stock[0].Current = 2
	picks, ok = ResolveRecipeIngredients(recipe, smallInv, cfg, ReservePercent, 0.25, "Kerra")
	require.True(t, ok, "ReservePercent with floor 1 must allow Current=2 for qty 1")
	require.Len(t, picks, 1)
	assert.Equal(t, 50001, picks[0].ItemId)
}

func TestResolveRecipeIngredients_AffixedStockReserveZeroAndOwnComponents(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50010: {ItemId: 50010, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
		50011: {ItemId: 50011, Name: "iron sword", Value: 100},
	})()

	compRecipe := &crafting.RecipeSpec{
		RecipeId: "test-make-blade",
		Output:   crafting.RecipeOutput{ItemId: 50010, Quantity: 1},
	}
	crafting.RegisterRecipeForTest(compRecipe)
	crafting.ResetCraftableComponentTagsForTest()
	t.Cleanup(func() { crafting.ResetCraftableComponentTagsForTest() })

	assemblyRecipe := &crafting.RecipeSpec{
		RecipeId:             "test-assemble-sword",
		RequireOwnComponents: true,
		Ingredients: []crafting.RecipeIngredient{
			{ItemTag: "comp_blade", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 50011, Quantity: 1},
	}
	cfg := DefaultPricingConfig()

	foreignBlade := items.New(50010)
	foreignBlade.MakerName = "OtherSmith"
	foreignBlade.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.0}

	expensiveOwnBlade := items.New(50010)
	expensiveOwnBlade.MakerName = "Kerra"
	expensiveOwnBlade.MaterialQuality = items.QualityFine
	expensiveOwnBlade.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.2}

	cheapOwnBlade := items.New(50010)
	cheapOwnBlade.MakerName = "Kerra"
	cheapOwnBlade.MaterialQuality = items.QualityStandard
	cheapOwnBlade.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.05}

	// Unmarked Stock + foreign AffixedStock only -> must fail under RequireOwnComponents.
	invRejected := &ShopInventory{
		Stock: []StockEntry{{ItemId: 50010, MaxStock: 10, Current: 5}},
		AffixedStock: []AffixedStockEntry{
			{Item: foreignBlade, Price: 25},
		},
	}
	_, ok := ResolveRecipeIngredients(assemblyRecipe, invRejected, cfg, ReservePercent, 0.25, "Kerra")
	assert.False(t, ok, "unmarked Stock and foreign AffixedStock must both be rejected under RequireOwnComponents")

	// Add Kerra's two blades (expensive listed before cheap); reserve on AffixedStock is 0.
	invOwn := &ShopInventory{
		Stock: []StockEntry{{ItemId: 50010, MaxStock: 10, Current: 5}},
		AffixedStock: []AffixedStockEntry{
			{Item: foreignBlade, Price: 10},
			{Item: expensiveOwnBlade, Price: 60},
			{Item: cheapOwnBlade, Price: 35},
		},
	}
	picks, ok := ResolveRecipeIngredients(assemblyRecipe, invOwn, cfg, ReservePercent, 0.25, "Kerra")
	require.True(t, ok, "AffixedStock must resolve at reserve 0 for crafter's own component")
	require.Len(t, picks, 1)
	assert.True(t, picks[0].FromAffixed)
	assert.Equal(t, cheapOwnBlade.UUID.String(), picks[0].ItemUuid, "must pick cheapest EffectiveValue/quality own component")
	assert.Equal(t, 35, picks[0].UnitPrice)
	require.NotNil(t, picks[0].Item.CraftedData)
	assert.Equal(t, 1.05, picks[0].Item.CraftedData.RollMultiplier)
}

func TestResolveRecipeIngredients_MultiSlotContentionBacktracking(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50020: {ItemId: 50020, Name: "steel ingot", ComponentTag: "steel-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		50021: {ItemId: 50021, Name: "mithril ingot", ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 3, Value: 50},
	})()

	// MaterialCategory listed BEFORE ItemTag — naive greedy would spend the sole
	// Steel Ingot on slot 0 (cheapest refined_metal) and starve slot 1 (steel-ingot).
	recipe := &crafting.RecipeSpec{
		RecipeId: "test-contention",
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{ItemTag: "steel-ingot", Quantity: 1},
		},
	}
	cfg := DefaultPricingConfig()
	inv := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50020, MaxStock: 10, Current: 1}, // only 1 steel
		{ItemId: 50021, MaxStock: 10, Current: 1}, // only 1 mithril
	}}

	picks, ok := ResolveRecipeIngredients(recipe, inv, cfg, ReserveFixed, 0, "Kerra")
	require.True(t, ok, "solver must assign ItemTag before MaterialCategory / backtrack cleanly")
	require.Len(t, picks, 2)
	assert.Equal(t, 50021, picks[0].ItemId, "slot 0 (refined_metal) must take mithril so steel is left for slot 1")
	assert.Equal(t, 50020, picks[1].ItemId, "slot 1 (steel-ingot) must take steel")

	// Remove mithril -> only 1 steel left for 2 slots -> must fail (no double-spend).
	invShort := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50020, MaxStock: 10, Current: 1},
	}}
	_, ok = ResolveRecipeIngredients(recipe, invShort, cfg, ReserveFixed, 0, "Kerra")
	assert.False(t, ok, "must not double-spend a single unit across two slots")
}

func TestResolveRecipeIngredients_MaxOneUniqueCap(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50030: {ItemId: 50030, Name: "starsteel ingot", ComponentTag: "starsteel-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: items.MaterialTierUnique, Value: 500},
		50031: {ItemId: 50031, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
	})()

	recipe := &crafting.RecipeSpec{
		RecipeId: "test-unique-cap",
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 2},
		},
	}
	cfg := DefaultPricingConfig()

	// Only 2 units of the same T6 item -> must reject (max 1 per Unique ItemId).
	invOnlyUnique := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50030, MaxStock: 5, Current: 2},
	}}
	_, ok := ResolveRecipeIngredients(recipe, invOnlyUnique, cfg, ReserveFixed, 0, "Kerra")
	assert.False(t, ok, "must reject recipe needing 2 units of the same MaterialTierUnique ItemId")

	// 1 unit of T1 + 2 units of T6 -> succeeds using 1 T1 + 1 T6.
	invMixed := &ShopInventory{Stock: []StockEntry{
		{ItemId: 50030, MaxStock: 5, Current: 2},
		{ItemId: 50031, MaxStock: 5, Current: 1},
	}}
	picks, ok := ResolveRecipeIngredients(recipe, invMixed, cfg, ReserveFixed, 0, "Kerra")
	require.True(t, ok, "must succeed with 1 T1 + 1 T6")
	require.Len(t, picks, 2)
	assert.Equal(t, 50031, picks[0].ItemId)
	assert.Equal(t, 50030, picks[1].ItemId)
}

func TestConsumeShopIngredients_AtomicPreCheckAndAffixedOrder(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50040: {ItemId: 50040, Name: "iron ingot", Value: 10},
		50041: {ItemId: 50041, Name: "forged blade", IsComponent: true, Value: 30},
		50042: {ItemId: 50042, Name: "forged hilt", IsComponent: true, Value: 20},
	})()

	blade := items.New(50041)
	blade.MakerName = "Kerra"
	blade.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.15}

	hilt := items.New(50042)
	hilt.MakerName = "Kerra"
	hilt.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.08}

	unrelated := items.New(50041)
	unrelated.MakerName = "Other"

	// Atomic failure test: valid Stock + valid Affixed + MISSING Affixed -> ZERO mutations!
	invFail := &ShopInventory{
		Stock: []StockEntry{{ItemId: 50040, MaxStock: 10, Current: 3}},
		AffixedStock: []AffixedStockEntry{
			{Item: blade, Price: 30},
			{Item: unrelated, Price: 30},
		},
	}
	badPicks := []ShopIngredientPick{
		{FromAffixed: false, ItemId: 50040, UnitPrice: 10, Item: items.New(50040)},
		{FromAffixed: true, ItemId: 50041, ItemUuid: blade.UUID.String(), UnitPrice: 30, Item: blade},
		{FromAffixed: true, ItemId: 50042, ItemUuid: "nonexistent-uuid", UnitPrice: 20, Item: hilt},
	}
	consumed, ok := ConsumeShopIngredients(invFail, badPicks, 100)
	assert.False(t, ok, "missing AffixedStock pick must fail atomically")
	assert.Nil(t, consumed)
	assert.Equal(t, 3, invFail.GetStock(50040).Current, "Stock must NOT be mutated on atomic failure")
	assert.Equal(t, 0, invFail.ConsumedByCrafterCount, "ConsumedByCrafterCount must NOT increment on atomic failure")
	assert.Len(t, invFail.AffixedStock, 2, "AffixedStock must NOT be mutated on atomic failure")

	// Atomic success test: 2 Stock + 2 AffixedStock (leaving unrelated intact).
	invOK := &ShopInventory{
		Stock: []StockEntry{{ItemId: 50040, MaxStock: 10, Current: 3}},
		AffixedStock: []AffixedStockEntry{
			{Item: unrelated, Price: 30},
			{Item: blade, Price: 30},
			{Item: hilt, Price: 20},
		},
	}
	goodPicks := []ShopIngredientPick{
		{FromAffixed: false, ItemId: 50040, UnitPrice: 10, Item: items.New(50040)},
		{FromAffixed: true, ItemId: 50041, ItemUuid: blade.UUID.String(), UnitPrice: 30, Item: blade},
		{FromAffixed: true, ItemId: 50042, ItemUuid: hilt.UUID.String(), UnitPrice: 20, Item: hilt},
		{FromAffixed: false, ItemId: 50040, UnitPrice: 10, Item: items.New(50040)},
	}
	consumed, ok = ConsumeShopIngredients(invOK, goodPicks, 100)
	require.True(t, ok)
	require.Len(t, consumed, 4)
	assert.Equal(t, 1, invOK.GetStock(50040).Current, "2 units deducted from Stock")
	assert.Equal(t, 2, invOK.ConsumedByCrafterCount, "ConsumedByCrafterCount incremented by Stock units deducted")
	require.Len(t, invOK.AffixedStock, 1, "only unrelated AffixedStock entry must remain")
	assert.Equal(t, unrelated.UUID, invOK.AffixedStock[0].Item.UUID)
	require.NotNil(t, consumed[1].CraftedData)
	assert.Equal(t, 1.15, consumed[1].CraftedData.RollMultiplier, "CraftedData preserved on consumed blade")
	require.NotNil(t, consumed[2].CraftedData)
	assert.Equal(t, 1.08, consumed[2].CraftedData.RollMultiplier, "CraftedData preserved on consumed hilt")
}

func TestResolveRecipeIngredients_ReadOnlyNoMutationUnderRace(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50050: {ItemId: 50050, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
	})()

	recipe := &crafting.RecipeSpec{
		RecipeId: "test-readonly-race",
		Ingredients: []crafting.RecipeIngredient{
			{ItemTag: "comp_blade", Quantity: 1},
		},
	}
	cfg := DefaultPricingConfig()

	// Construct an unhydrated nil-UUID AffixedStockEntry directly (struct literal).
	inv := &ShopInventory{
		AffixedStock: []AffixedStockEntry{
			{Item: items.Item{ItemId: 50050, MakerName: "Kerra"}, Price: 30},
		},
	}
	require.True(t, inv.AffixedStock[0].Item.UUID.IsNil(), "fixture starts with nil UUID")

	// Concurrent reads + ResolveRecipeIngredients must not race or mutate UUID.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				picks, ok := ResolveRecipeIngredients(recipe, inv, cfg, ReserveFixed, 0, "Kerra")
				if !ok || len(picks) != 1 || !picks[0].FromAffixed {
					t.Errorf("unexpected resolve result: ok=%v len=%d", ok, len(picks))
					return
				}
			}
		})
	}
	wg.Go(func() {
		for range 50 {
			_ = inv.AffixedStock[0].Item.UUID.IsNil()
			_ = MaterialCostForCrafter(recipe, inv, cfg, "Kerra")
		}
	})
	wg.Wait()

	assert.True(t, inv.AffixedStock[0].Item.UUID.IsNil(), "ResolveRecipeIngredients must never mutate AffixedStock Item.UUID in-place")

	// ConsumeShopIngredients still consumes the nil-UUID entry cleanly via AffixedIndex fallback.
	picks, ok := ResolveRecipeIngredients(recipe, inv, cfg, ReserveFixed, 0, "Kerra")
	require.True(t, ok)
	consumed, ok := ConsumeShopIngredients(inv, picks, 100)
	require.True(t, ok)
	require.Len(t, consumed, 1)
	assert.Equal(t, 50050, consumed[0].ItemId)
	assert.Empty(t, inv.AffixedStock)
}

func TestAddAffixedStock_HydratesNilUUID(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		50051: {ItemId: 50051, Name: "forged blade", IsComponent: true, Value: 30},
	})()

	inv := &ShopInventory{}
	inv.AddAffixedStock(items.Item{ItemId: 50051}, 30, 12, time.Time{}, ShelfNow())
	require.Len(t, inv.AffixedStock, 1)
	assert.False(t, inv.AffixedStock[0].Item.UUID.IsNil(), "AddAffixedStock must hydrate nil Item.UUID")
}
