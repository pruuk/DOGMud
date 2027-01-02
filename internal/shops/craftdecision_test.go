package shops

import (
	"testing"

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
