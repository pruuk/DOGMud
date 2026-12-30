package crafting

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalcSalvageRounds(t *testing.T) {
	assert.Equal(t, 1, CalcSalvageRounds(5, 10, 5))   // 5g = 1 round (minimum)
	assert.Equal(t, 2, CalcSalvageRounds(20, 10, 5))  // 20g = 2 rounds
	assert.Equal(t, 5, CalcSalvageRounds(200, 10, 5)) // 200g = capped at 5
	assert.Equal(t, 1, CalcSalvageRounds(0, 10, 5))   // 0g = 1 round (minimum)
}

func TestRollSalvageReturnsWithMargins(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Balance.SalvageFloor = 1e-12
	configs.SetConfigForTest(t, cfg)

	returns := []items.SalvageReturn{
		{ItemTag: "raw-hide", Quantity: 2},
		{ItemTag: "sinew", Quantity: 1},
	}

	t.Run("high score recovers all units with positive normalized margins", func(t *testing.T) {
		got := RollSalvageReturnsWithMargins(returns, 1000, 100)
		require.Len(t, got, 3)
		assert.Equal(t, "raw-hide", got[0].ItemTag)
		assert.Equal(t, "raw-hide", got[1].ItemTag)
		assert.Equal(t, "sinew", got[2].ItemTag)
		for i, u := range got {
			assert.Greater(t, u.NormMargin, 0.0, "unit %d should have positive normalized margin", i)
		}
	})

	t.Run("very low score recovers zero units", func(t *testing.T) {
		got := RollSalvageReturnsWithMargins(returns, 1, 1000)
		assert.Empty(t, got)
	})

	t.Run("RollSalvageReturnsFromSpec groups recovered units by tag", func(t *testing.T) {
		got := RollSalvageReturnsFromSpec(returns, 1000, 100)
		require.Len(t, got, 2)
		assert.Equal(t, RecipeIngredient{ItemTag: "raw-hide", Quantity: 2}, got[0])
		assert.Equal(t, RecipeIngredient{ItemTag: "sinew", Quantity: 1}, got[1])
	})
}

func TestIsSalvageableCraftedItem(t *testing.T) {
	assert.False(t, IsSalvageableCraftedItem(items.Item{ItemId: 1}))
	assert.False(t, IsSalvageableCraftedItem(items.Item{
		ItemId:      1,
		CraftedData: &items.CraftedMeta{CraftStage: StageComponent},
	}))
	assert.True(t, IsSalvageableCraftedItem(items.Item{
		ItemId: 1,
		CraftedData: &items.CraftedMeta{
			CraftStage: StageComponent,
			Inputs:     []items.CraftInputRecord{{ItemId: 2, Quantity: 1}},
		},
	}))
}

func TestSalvageDifficultyForItem(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93001,
		Name:         "Common Scrap",
		MaterialTier: 1,
		Value:        10,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93002,
		Name:         "Starlight Ore",
		MaterialTier: 5,
		Value:        300,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      93003,
		Name:        "Starlight Blank",
		IsComponent: true,
		Value:       350,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93004,
		Name:   "Starlight Sword",
		Value:  400,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93005,
		Name:   "Unrecipied Relic",
		Value:  500,
	})

	r := validBaseRecipe("ce4-starlight-sword")
	r.SkillMinimum = 25
	r.Output = RecipeOutput{ItemId: 93004, Quantity: 1}
	RegisterRecipeForTest(r)
	defer UnregisterRecipeForTest(r.RecipeId)

	// Legacy item without CraftedData uses neutral 1.0 multiplier.
	legacySword := items.New(93004)
	wantLegacy, _ := SalvageDifficulty(93004, 1.0)
	assert.InDelta(t, wantLegacy, SalvageDifficultyForItem(legacySword), 1e-9)

	// Staged crafted item finds max MaterialTier recursively across Inputs and SubInputs.
	stagedSword := items.New(93004)
	stagedSword.CraftedData = &items.CraftedMeta{
		CraftStage: StageAssembly,
		Inputs: []items.CraftInputRecord{
			{ItemId: 93001, Quantity: 1},
			{
				ItemId:     93003,
				CraftStage: StageComponent,
				Quantity:   1,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 93002, Quantity: 1}, // Tier 5 nested in SubInputs!
				},
			},
		},
	}
	wantTier5, _ := SalvageDifficulty(93004, items.MaterialTierMultiplier(5))
	assert.InDelta(t, wantTier5, SalvageDifficultyForItem(stagedSword), 1e-9)
	assert.Greater(t, SalvageDifficultyForItem(stagedSword), wantLegacy)

	// Missing recipe falls back to FallbackSalvageDifficulty.
	noRecipe := items.New(93005)
	assert.InDelta(t, FallbackSalvageDifficulty(), SalvageDifficultyForItem(noRecipe), 1e-9)
}

func TestSalvageTotalGoldValue(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93101,
		Name:         "Legacy Mat",
		ComponentTag: "ce4-legacy-mat",
		Value:        35,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93102,
		Name:   "Legacy Recipe Sword",
		Value:  100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93103,
		Name:   "Tagged Salvage Relic",
		Value:  50,
		SalvageReturns: []items.SalvageReturn{
			{ItemTag: "ce4-legacy-mat", Quantity: 3},
		},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93104,
		Name:   "Plain Drop Loot",
		Value:  80,
	})

	r := validBaseRecipe("ce4-legacy-sword")
	r.Ingredients = []RecipeIngredient{{ItemTag: "ce4-legacy-mat", Quantity: 2}}
	r.Output = RecipeOutput{ItemId: 93102, Quantity: 1}
	RegisterRecipeForTest(r)
	defer UnregisterRecipeForTest(r.RecipeId)

	// Spoiled potion always returns 1.
	assert.Equal(t, 1, SalvageTotalGoldValue(items.New(93102), true))

	// Staged crafted item returns max(EffectiveValue(), 1).
	staged := items.New(93102)
	sp := staged.GetSpec()
	sp.Value = 240
	staged.Spec = &sp
	staged.CraftedData = &items.CraftedMeta{
		CraftStage: StageAssembly,
		Inputs:     []items.CraftInputRecord{{ItemId: 93101, Quantity: 1}},
	}
	assert.Equal(t, 240, SalvageTotalGoldValue(staged, false))

	// Zero-value staged crafted item clamps to 1.
	stagedZero := staged.SplitCopy()
	spZero := stagedZero.GetSpec()
	spZero.Value = 0
	stagedZero.Spec = &spZero
	assert.Equal(t, 1, SalvageTotalGoldValue(stagedZero, false))

	// Legacy recipe item returns ingredient gold value sum (2 * 35 = 70).
	assert.Equal(t, 70, SalvageTotalGoldValue(items.New(93102), false))

	// Legacy SalvageReturns item returns salvage return sum (3 * 35 = 105).
	assert.Equal(t, 105, SalvageTotalGoldValue(items.New(93103), false))

	// Plain drop loot returns 0.
	assert.Equal(t, 0, SalvageTotalGoldValue(items.New(93104), false))
}

func TestRollSalvageReturnsForOutput_MultiOutputConservation(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Balance.SalvageFloor = 1e-12
	configs.SetConfigForTest(t, cfg)

	// Mirrors chain-links: 2x Iron Ingot -> 3x Chain Link.
	ingredients := []RecipeIngredient{{ItemTag: "iron-ingot", Quantity: 2}}

	// outputQty == 1 recovers both units at dominant score.
	single := RollSalvageReturnsForOutput(ingredients, 1000, 100, 1)
	require.Len(t, single, 1)
	assert.Equal(t, 2, single[0].Quantity)

	// outputQty == 3 gates each unit by 1/3, so salvaging all 3 outputs yields
	// ~2.0 ingots total on average (never 6.0x duplication).
	const trials = 500
	total := 0
	for range trials {
		for range 3 {
			got := RollSalvageReturnsForOutput(ingredients, 1000, 100, 3)
			for _, g := range got {
				total += g.Quantity
			}
		}
	}
	avgPerBatch := float64(total) / float64(trials)
	assert.InDelta(t, 2.0, avgPerBatch, 0.25, "3x salvage of a 3-output recipe must conserve the 2 input ingots in expectation")
}

func TestDearestMaterialTier_MatchesSalvageDifficultyForItemOnMultiStageAssembly(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93201,
		Name:         "Common Scrap",
		MaterialTier: 1,
		Value:        10,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93202,
		Name:         "Starlight Ore",
		MaterialTier: 5,
		Value:        300,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93203,
		Name:         "Starlight Blank",
		MaterialTier: 0, // Untiered component template carrying tier-5 Inputs
		IsComponent:  true,
		Value:        350,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93204,
		Name:   "Starlight Greatsword",
		Value:  400,
	})

	r := validBaseRecipe("ce4-tier-parity-greatsword")
	r.SkillMinimum = 25
	r.Output = RecipeOutput{ItemId: 93204, Quantity: 1}
	RegisterRecipeForTest(r)
	defer UnregisterRecipeForTest(r.RecipeId)

	blank := items.New(93203)
	blank.CraftedData = &items.CraftedMeta{
		CraftStage: StageComponent,
		Inputs: []items.CraftInputRecord{
			{ItemId: 93202, Quantity: 1}, // Tier 5
		},
	}
	scrap := items.New(93201) // Tier 1

	craftTierMult := DearestMaterialTier([]items.Item{scrap, blank})
	assert.InDelta(t, items.MaterialTierMultiplier(5), craftTierMult, 1e-9,
		"DearestMaterialTier must walk CraftedData.Inputs recursively")

	craftDiff := CraftDifficulty(r.SkillMinimum, craftTierMult)

	assembled := items.New(93204)
	assembled.CraftedData = &items.CraftedMeta{
		CraftStage: StageAssembly,
		Inputs:     buildCraftInputRecords([]items.Item{scrap, blank}),
	}
	salvageDiff := SalvageDifficultyForItem(assembled)
	assert.InDelta(t, craftDiff, salvageDiff, 1e-9,
		"craft difficulty and manual salvage difficulty must agree on multi-stage assemblies")
}
