package shops

import (
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func makeInv(stock []StockEntry) *ShopInventory {
	return &ShopInventory{Stock: stock}
}

func makeRecipe(id string, ingTag string, ingQty int, outItemId int, outQty int) *crafting.RecipeSpec {
	return &crafting.RecipeSpec{
		RecipeId: id,
		Name:     id,
		Skill:    "blacksmithing",
		Ingredients: []crafting.RecipeIngredient{
			{ItemTag: ingTag, Quantity: ingQty},
		},
		Output: crafting.RecipeOutput{ItemId: outItemId, Quantity: outQty},
	}
}

// ─── MaterialCost ────────────────────────────────────────────────────────────

func TestMaterialCost_NilInventory(t *testing.T) {
	recipe := makeRecipe("r1", "iron", 2, 100, 1)
	cfg := DefaultPricingConfig()
	if got := MaterialCost(recipe, nil, cfg); got != 0 {
		t.Errorf("expected 0 for nil shopInv, got %f", got)
	}
}

func TestMaterialCost_NilRecipe(t *testing.T) {
	inv := makeInv(nil)
	cfg := DefaultPricingConfig()
	if got := MaterialCost(nil, inv, cfg); got != 0 {
		t.Errorf("expected 0 for nil recipe, got %f", got)
	}
}

// ─── HasMaterialsWithReserve ─────────────────────────────────────────────────

func TestHasMaterialsWithReserve_NilInventory(t *testing.T) {
	recipe := makeRecipe("r1", "iron", 1, 100, 1)
	if HasMaterialsWithReserve(recipe, nil, 0) {
		t.Error("expected false for nil shopInv")
	}
}

func TestHasMaterialsWithReserve_NilRecipe(t *testing.T) {
	inv := makeInv(nil)
	if HasMaterialsWithReserve(nil, inv, 0) {
		t.Error("expected false for nil recipe")
	}
}

// ─── EvaluateCraftOptions ────────────────────────────────────────────────────

func TestEvaluateCraftOptions_NilInventory(t *testing.T) {
	if got := EvaluateCraftOptions([]string{"r1"}, nil, DefaultPricingConfig(), 0); got != nil {
		t.Errorf("expected nil for nil shopInv, got %+v", got)
	}
}

func TestEvaluateCraftOptions_EmptyRecipes(t *testing.T) {
	inv := makeInv(nil)
	if got := EvaluateCraftOptions([]string{}, inv, DefaultPricingConfig(), 0); got != nil {
		t.Errorf("expected nil for empty recipes, got %+v", got)
	}
}

func TestEvaluateCraftOptions_UnknownRecipeSkipped(t *testing.T) {
	// Recipes not in the registry return nil from GetRecipe; should be skipped.
	inv := makeInv(nil)
	if got := EvaluateCraftOptions([]string{"nonexistent-recipe-id"}, inv, DefaultPricingConfig(), 0); got != nil {
		t.Errorf("expected nil for unknown recipe, got %+v", got)
	}
}

// ─── EvaluateSalvageOptions ──────────────────────────────────────────────────

func TestEvaluateSalvageOptions_NilInventory(t *testing.T) {
	if got := EvaluateSalvageOptions(nil, DefaultPricingConfig()); got != nil {
		t.Errorf("expected nil for nil shopInv, got %+v", got)
	}
}

func TestEvaluateSalvageOptions_EmptyInventory(t *testing.T) {
	inv := makeInv(nil)
	if got := EvaluateSalvageOptions(inv, DefaultPricingConfig()); got != nil {
		t.Errorf("expected nil for empty inventory, got %+v", got)
	}
}

func TestEvaluateSalvageOptions_SkipsLowStock(t *testing.T) {
	// Current == 1 should not be salvaged (keep the last one)
	inv := makeInv([]StockEntry{
		{ItemId: 999, RestockQty: 0, MaxStock: 10, Current: 1},
	})
	if got := EvaluateSalvageOptions(inv, DefaultPricingConfig()); got != nil {
		t.Errorf("expected nil when Current <= 1, got %+v", got)
	}
}

func TestEvaluateSalvageOptions_SkipsRestockedItems(t *testing.T) {
	// Items with RestockQty > 0 are supply-cart items, not crafted goods
	inv := makeInv([]StockEntry{
		{ItemId: 999, RestockQty: 5, MaxStock: 20, Current: 10},
	})
	if got := EvaluateSalvageOptions(inv, DefaultPricingConfig()); got != nil {
		t.Errorf("expected nil for restocked item, got %+v", got)
	}
}

// ─── ProductValue ────────────────────────────────────────────────────────────

func TestProductValue_NilInventory(t *testing.T) {
	recipe := makeRecipe("r1", "iron", 1, 100, 1)
	cfg := DefaultPricingConfig()
	if got := ProductValue(recipe, nil, cfg); got != 0 {
		t.Errorf("expected 0 for nil shopInv, got %f", got)
	}
}

func TestProductValue_NilRecipe(t *testing.T) {
	inv := makeInv(nil)
	cfg := DefaultPricingConfig()
	if got := ProductValue(nil, inv, cfg); got != 0 {
		t.Errorf("expected 0 for nil recipe, got %f", got)
	}
}

func TestProductValue_ZeroOutputItemId(t *testing.T) {
	recipe := &crafting.RecipeSpec{
		RecipeId: "enc",
		Name:     "enchanting",
		Skill:    "enchanting",
		Output:   crafting.RecipeOutput{ItemId: 0, Quantity: 1},
	}
	inv := makeInv(nil)
	cfg := DefaultPricingConfig()
	if got := ProductValue(recipe, inv, cfg); got != 0 {
		t.Errorf("expected 0 for zero output item id, got %f", got)
	}
}

func TestMaterialCost_MaterialCategoryAndAffixedStock(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		51001: {ItemId: 51001, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		51002: {ItemId: 51002, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
	})()

	recipe := &crafting.RecipeSpec{
		RecipeId: "test-matcost-cat",
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{ItemTag: "comp_blade", Quantity: 1},
		},
	}
	cfg := DefaultPricingConfig()

	blade := items.New(51002)
	blade.MakerName = "Kerra"
	inv := &ShopInventory{
		Stock: []StockEntry{
			{ItemId: 51001, RestockQty: 5, MaxStock: 20, Current: 5},
		},
		AffixedStock: []AffixedStockEntry{
			{Item: blade, Price: 45},
		},
	}

	entry := inv.GetStock(51001)
	expectedStockPrice := CalcSellPrice(10, entry.Current, PricingBaseline(entry, cfg), cfg)
	got := MaterialCost(recipe, inv, cfg)
	assert.Equal(t, float64(expectedStockPrice+45), got, "MaterialCost must sum Stock CalcSellPrice + AffixedStock entry.Price")

	// When AffixedStock entry.Price == 0, fall back to item.EffectiveValue().
	inv.AffixedStock[0].Price = 0
	got = MaterialCost(recipe, inv, cfg)
	assert.Equal(t, float64(expectedStockPrice+blade.EffectiveValue()), got, "MaterialCost must fall back to EffectiveValue when entry.Price <= 0")
}

func TestEvaluateCraftOptions_MaterialCategoryAndStagedAffixedCap(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		51010: {ItemId: 51010, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		51011: {ItemId: 51011, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 120},
	})()

	recipe := &crafting.RecipeSpec{
		RecipeId: "test-eval-staged-cap",
		Name:     "Forged Blade",
		Skill:    "blacksmithing",
		Stage:    crafting.StageComponent,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 51011, Quantity: 1},
	}
	crafting.RegisterRecipeForTest(recipe)
	crafting.ResetCraftableComponentTagsForTest()
	t.Cleanup(func() { crafting.ResetCraftableComponentTagsForTest() })

	cfg := DefaultPricingConfig()
	inv := &ShopInventory{
		Stock: []StockEntry{
			{ItemId: 51010, RestockQty: 5, MaxStock: 20, Current: 10},
		},
	}

	// Profitable MaterialCategory recipe is admitted.
	dec := EvaluateCraftOptionsForCrafter([]string{recipe.RecipeId}, inv, cfg, 0.25, "Kerra")
	require.NotNil(t, dec, "profitable MaterialCategory staged recipe must be admitted")
	assert.Equal(t, recipe.RecipeId, dec.RecipeId)
	assert.Greater(t, dec.Profit, 0.0)

	// Fill AffixedStock to ShopAffixedStockCap -> staged recipe must be skipped.
	capLimit := int(configs.GetBalanceConfig().ShopAffixedStockCap)
	if capLimit <= 0 {
		capLimit = 12
	}
	for range capLimit {
		inv.AffixedStock = append(inv.AffixedStock, AffixedStockEntry{
			Item:  items.New(51011),
			Price: 120,
		})
	}
	dec = EvaluateCraftOptionsForCrafter([]string{recipe.RecipeId}, inv, cfg, 0.25, "Kerra")
	assert.Nil(t, dec, "staged recipe already at ShopAffixedStockCap in AffixedStock must be skipped")
}

func TestAtCraftOutputCap_HeldExclusionShopWideAndNetDelta(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		51020: {ItemId: 51020, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		51021: {ItemId: 51021, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
		51022: {ItemId: 51022, Name: "forged sword", Type: items.Weapon, MaterialTier: 1, Value: 120},
		51023: {ItemId: 51023, Name: "other bauble", MaterialTier: 1, Value: 50},
	})()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	bladeRecipe := &crafting.RecipeSpec{
		RecipeId: "test-cap-blade",
		Stage:    crafting.StageComponent,
		Output:   crafting.RecipeOutput{ItemId: 51021, Quantity: 1},
	}
	swordRecipe := &crafting.RecipeSpec{
		RecipeId: "test-cap-sword",
		Stage:    crafting.StageAssembly,
		Output:   crafting.RecipeOutput{ItemId: 51022, Quantity: 1},
	}
	stockPick := []ShopIngredientPick{{FromAffixed: false, ItemId: 51020}}
	affixedPick := []ShopIngredientPick{{FromAffixed: true, ItemId: 51021}}

	// 12 HELD entries must NOT count against unheld cap or per-item cap.
	heldInv := &ShopInventory{}
	for range 12 {
		heldInv.AffixedStock = append(heldInv.AffixedStock, AffixedStockEntry{
			Item:      items.New(51021),
			Price:     30,
			HoldUntil: now.Add(time.Hour),
		})
	}
	assert.Equal(t, 0, heldInv.UnheldAffixedCount(now))
	assert.Equal(t, 0, heldInv.AffixedOutputCount(51021, now))
	assert.False(t, heldInv.AtCraftOutputCap(bladeRecipe, stockPick, 12, now), "held entries must not block staged crafting")

	// 12 unheld entries of OTHER items must block a Stock-only staged craft (netDelta = +1).
	fullInv := &ShopInventory{}
	for range 12 {
		fullInv.AffixedStock = append(fullInv.AffixedStock, AffixedStockEntry{
			Item:  items.New(51023),
			Price: 50,
		})
	}
	assert.Equal(t, 12, fullInv.UnheldAffixedCount(now))
	assert.True(t, fullInv.AtCraftOutputCap(bladeRecipe, stockPick, 12, now), "full unheld shelf must block Stock-only staged recipe")

	// An assembly consuming 1 AffixedStock entry (netDelta = 0) is NOT blocked even at cap 12.
	assert.False(t, fullInv.AtCraftOutputCap(swordRecipe, affixedPick, 12, now), "net-zero assembly must not be blocked at full shelf")
}

func TestEvaluateCraftOptions_HighTierMaterialCategoryStagedProfitable(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		51030: {ItemId: 51030, Name: "mithril ingot", ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 3, Value: 100},
		51031: {ItemId: 51031, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
	})()

	bladeRecipe := &crafting.RecipeSpec{
		RecipeId: "test-high-tier-blade",
		Name:     "Forged Blade",
		Skill:    "blacksmithing",
		Stage:    crafting.StageComponent,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 51031, Quantity: 1},
	}
	crafting.RegisterRecipeForTest(bladeRecipe)
	crafting.ResetCraftableComponentTagsForTest()
	t.Cleanup(func() { crafting.ResetCraftableComponentTagsForTest() })

	cfg := DefaultPricingConfig()
	inv := &ShopInventory{
		Stock: []StockEntry{
			{ItemId: 51030, RestockQty: 5, MaxStock: 20, Current: 10},
		},
	}

	// Mithril ingot costs >= 75g while static blade template Value is 30g.
	// Staged pricing must anchor to resolved material cost so higher-tier
	// MaterialCategory recipes evaluate as profitable.
	dec := EvaluateCraftOptionsForCrafter([]string{bladeRecipe.RecipeId}, inv, cfg, 0.25, "Kerra")
	require.NotNil(t, dec, "higher-tier MaterialCategory staged recipe must be selected as profitable")
	assert.Equal(t, bladeRecipe.RecipeId, dec.RecipeId)
	assert.Greater(t, dec.Profit, 0.0)
}

func TestEvaluateCraftOptions_MultiComponentDecayThenAssembly(t *testing.T) {
	defer items.SeedItemsForTest(map[int]*items.ItemSpec{
		51040: {ItemId: 51040, Name: "iron ingot", ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		51041: {ItemId: 51041, Name: "forged blade", ComponentTag: "comp_blade", IsComponent: true, MaterialTier: 1, Value: 30},
		51042: {ItemId: 51042, Name: "forged hilt", ComponentTag: "comp_hilt", IsComponent: true, MaterialTier: 1, Value: 30},
		51043: {ItemId: 51043, Name: "forged sword", Type: items.Weapon, MaterialTier: 1, Value: 80},
	})()

	bladeRecipe := &crafting.RecipeSpec{
		RecipeId: "test-decay-blade",
		Name:     "Forged Blade",
		Skill:    "blacksmithing",
		Stage:    crafting.StageComponent,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 51041, Quantity: 1},
	}
	hiltRecipe := &crafting.RecipeSpec{
		RecipeId: "test-decay-hilt",
		Name:     "Forged Hilt",
		Skill:    "blacksmithing",
		Stage:    crafting.StageComponent,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 51042, Quantity: 1},
	}
	swordRecipe := &crafting.RecipeSpec{
		RecipeId:             "test-decay-sword",
		Name:                 "Forged Sword",
		Skill:                "blacksmithing",
		Stage:                crafting.StageAssembly,
		RequireOwnComponents: true,
		Ingredients: []crafting.RecipeIngredient{
			{ItemTag: "comp_blade", Quantity: 1},
			{ItemTag: "comp_hilt", Quantity: 1},
		},
		Output: crafting.RecipeOutput{ItemId: 51043, Quantity: 1},
	}
	crafting.RegisterRecipeForTest(bladeRecipe)
	crafting.RegisterRecipeForTest(hiltRecipe)
	crafting.RegisterRecipeForTest(swordRecipe)
	crafting.ResetCraftableComponentTagsForTest()
	t.Cleanup(func() { crafting.ResetCraftableComponentTagsForTest() })

	cfg := DefaultPricingConfig()
	recipes := []string{bladeRecipe.RecipeId, hiltRecipe.RecipeId, swordRecipe.RecipeId}
	inv := &ShopInventory{
		Stock: []StockEntry{
			{ItemId: 51040, RestockQty: 5, MaxStock: 20, Current: 15},
		},
	}

	// Tick 1: 0 blades, 0 hilts -> crafts Blade (tie broken by recipe order).
	dec1 := EvaluateCraftOptionsForCrafter(recipes, inv, cfg, 0.25, "Kerra")
	require.NotNil(t, dec1)
	assert.Equal(t, bladeRecipe.RecipeId, dec1.RecipeId)

	// Shelve 1 Kerra-made Blade into AffixedStock.
	blade := items.New(51041)
	blade.MakerName = "Kerra"
	blade.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.15}
	inv.AddAffixedStock(blade, 30, 12, time.Time{}, ShelfNow())

	// Tick 2: Blade's value decayed (1 in AffixedStock) -> crafts Hilt instead of spamming Blade.
	dec2 := EvaluateCraftOptionsForCrafter(recipes, inv, cfg, 0.25, "Kerra")
	require.NotNil(t, dec2)
	assert.Equal(t, hiltRecipe.RecipeId, dec2.RecipeId, "decayed Blade value must let Hilt win on tick 2")

	// Shelve 1 Kerra-made Hilt into AffixedStock.
	hilt := items.New(51042)
	hilt.MakerName = "Kerra"
	hilt.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent, RollMultiplier: 1.15}
	inv.AddAffixedStock(hilt, 30, 12, time.Time{}, ShelfNow())

	// Tick 3: Both Blade and Hilt stocked -> assembles Sword.
	dec3 := EvaluateCraftOptionsForCrafter(recipes, inv, cfg, 0.25, "Kerra")
	require.NotNil(t, dec3)
	assert.Equal(t, swordRecipe.RecipeId, dec3.RecipeId, "assembly Sword must outscore already-stocked Blade and Hilt")
}
