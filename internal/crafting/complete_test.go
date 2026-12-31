package crafting

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// pinCompleteBalanceForTest pins all CE-1 crafting, valuation, and affixgen
// knobs so CompleteCraft unit tests never depend on ambient config state.
func pinCompleteBalanceForTest(t *testing.T, ruinBelowBase bool, recoveryChance float64) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Balance.LootBudgetScalar = 7.0
	cfg.Balance.GoldPerAffixPoint = 3.0
	cfg.Balance.MaterialQualityPoorMult = 0.85
	cfg.Balance.MaterialQualityFineMult = 1.15
	cfg.Balance.CraftComponentFloor = 0.50
	cfg.Balance.CraftComponentCeiling100 = 1.50
	cfg.Balance.CraftComponentGain125 = 0.05
	cfg.Balance.CraftAssemblyFloor = 0.75
	cfg.Balance.CraftAssemblyCeiling100 = 1.25
	cfg.Balance.CraftAssemblyGain125 = 0.05
	cfg.Balance.CraftMarginGainSlope = 0.35
	cfg.Balance.CraftMarginLossSlope = 0.25
	cfg.Balance.CraftRuinBelowBaseValue = configs.ConfigBool(ruinBelowBase)
	cfg.Balance.CraftFailSalvageRecoveryChance = configs.ConfigFloat(recoveryChance)
	cfg.Balance.CraftFailComponentValueDecay = 0.75
	cfg.Balance.SalvageMaterialRetainChance = 0.50
	cfg.Balance.SalvageMaterialDowngradeChance = 0.25
	cfg.Balance.SalvageMaterialBrickChance = 0.25
	cfg.Balance.CraftMinDamageMultiplier = 0.50
	cfg.Balance.CraftMinSpellDamageMultiplier = 0.50
	cfg.Balance.CraftMaxStatPenalty = -5
	cfg.Balance.SalvageFloor = 0.15
	configs.SetConfigForTest(t, cfg)
}

func TestCompleteCraft_LegacyFailedContest(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 1.0)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92001,
		Name:   "Legacy Iron Sword",
		Type:   items.Weapon,
		Value:  100,
	})

	recipe := validBaseRecipe("ce1-legacy-fail")
	recipe.Stage = StageLegacy
	recipe.Output = RecipeOutput{ItemId: 92001, Quantity: 2}

	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    50,
		MakerName:     "Aelric",
		CraftedRound:  42,
		ConsumedItems: []items.Item{{ItemId: 92001}},
		ContestResult: contest.Result{Success: false, Margin: -5.0},
		HasContest:    true,
	})
	if err != nil {
		t.Fatalf("CompleteCraft legacy fail returned unexpected error: %v", err)
	}
	if res.Succeeded {
		t.Fatalf("expected Succeeded=false for failed legacy contest")
	}
	if len(res.Outputs) != 0 {
		t.Fatalf("expected Outputs=nil/empty on legacy failure, got %d", len(res.Outputs))
	}
	if len(res.Salvaged) != 0 {
		t.Fatalf("expected Salvaged=nil/empty on legacy failure, got %d", len(res.Salvaged))
	}
}

func TestCompleteCraft_LegacyInstantNoContestAndStamping(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:                92002,
		Name:                  "Sealed Phial",
		Type:                  items.Object,
		ComponentTag:          "bottle",
		BottleAgingMultiplier: 0.5,
		Value:                 30,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:                92003,
		Name:                  "Crystalline Decanter",
		Type:                  items.Object,
		ComponentTag:          "bottle",
		BottleAgingMultiplier: 2.5,
		Value:                 80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92004,
		Name:   "Healing Tonic",
		Type:   items.Potion,
		Value:  50,
	})

	recipe := validBaseRecipe("ce1-legacy-instant")
	recipe.Stage = StageLegacy
	recipe.TimeRounds = 0
	recipe.Skill = "alchemy"
	recipe.Output = RecipeOutput{ItemId: 92004, Quantity: 3}

	// HasContest == false must succeed unconditionally even with zero-value ContestResult.
	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:       recipe,
		CraftSkill:   60,
		MakerName:    "Voss",
		CraftedRound: 777,
		ConsumedItems: []items.Item{
			items.New(92002),
			items.New(92003),
		},
		ContestResult: contest.Result{Success: false},
		HasContest:    false,
	})
	if err != nil {
		t.Fatalf("CompleteCraft legacy instant returned unexpected error: %v", err)
	}
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true when HasContest==false on legacy recipe")
	}
	if len(res.Outputs) != 3 {
		t.Fatalf("expected 3 output copies (Output.Quantity=3), got %d", len(res.Outputs))
	}
	for i, out := range res.Outputs {
		if out.ItemId != 92004 {
			t.Errorf("output[%d].ItemId = %d, want 92004", i, out.ItemId)
		}
		if out.CraftSkill != 60 {
			t.Errorf("output[%d].CraftSkill = %d, want 60", i, out.CraftSkill)
		}
		if out.CraftedRound != 777 {
			t.Errorf("output[%d].CraftedRound = %d, want 777", i, out.CraftedRound)
		}
		if out.BottleMultiplier != 0.5 {
			t.Errorf("output[%d].BottleMultiplier = %v, want min positive bottle multiplier 0.5", i, out.BottleMultiplier)
		}
		if out.MakerName != "Voss" {
			t.Errorf("output[%d].MakerName = %q, want %q", i, out.MakerName, "Voss")
		}
		if out.CraftedData != nil {
			t.Errorf("output[%d].CraftedData = %+v, want nil on legacy craft", i, out.CraftedData)
		}
	}

	// Output.Quantity <= 0 clamps to 1.
	recipe.Output.Quantity = 0
	resOne, err := CompleteCraft(CraftCompletionRequest{
		Recipe:       recipe,
		CraftSkill:   10,
		MakerName:    "Voss",
		CraftedRound: 1,
		HasContest:   false,
	})
	if err != nil {
		t.Fatalf("CompleteCraft qty=0 error: %v", err)
	}
	if len(resOne.Outputs) != 1 {
		t.Fatalf("expected qty<=0 to clamp to 1 output, got %d", len(resOne.Outputs))
	}
}

func TestCompleteCraft_StagedComponent_NoGearAffixesAndProvenance(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92010,
		Name:         "Iron Ore",
		Type:         items.Object,
		ComponentTag: "iron-ore",
		Value:        100,
		StatBiases:   map[string]float64{"strength": 2.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92011,
		Name:         "Forged Blade Blank",
		Type:         items.Weapon, // even if typed as weapon, StageComponent must NOT roll gear affixes
		ComponentTag: "blade-blank",
		IsComponent:  true,
		Value:        50,
	})

	salvagedMat := items.New(92010)
	salvagedMat.CraftedData = &items.CraftedMeta{WasSalvaged: true}

	recipe := validBaseRecipe("ce1-staged-component")
	recipe.Stage = StageComponent
	recipe.Output = RecipeOutput{ItemId: 92011, Quantity: 2}

	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    100,
		MakerName:     "Haldor",
		CraftedRound:  55,
		ConsumedItems: []items.Item{items.New(92010), salvagedMat}, // total input value = 200
		ContestResult: contest.Result{Success: true, Margin: 0.0},  // break-even 1.0x -> 200 total -> 100 per unit
		HasContest:    true,
	})
	if err != nil {
		t.Fatalf("CompleteCraft staged component error: %v", err)
	}
	if !res.Succeeded {
		t.Fatalf("expected staged component craft to succeed at break-even margin")
	}
	if len(res.Outputs) != 2 {
		t.Fatalf("expected 2 outputs, got %d", len(res.Outputs))
	}
	if res.PerUnitValue != 100 {
		t.Fatalf("PerUnitValue = %d, want 100", res.PerUnitValue)
	}
	for i, out := range res.Outputs {
		if out.Spec == nil || out.Spec.Value != 100 {
			t.Errorf("output[%d].Spec.Value = %v, want 100", i, out.EffectiveValue())
		}
		if len(out.Spec.StatMods) != 0 || out.Spec.DamageMultiplier != 0 {
			t.Errorf("output[%d] should not roll gear affixes on StageComponent: StatMods=%v DM=%v",
				i, out.Spec.StatMods, out.Spec.DamageMultiplier)
		}
		if out.CraftedData == nil {
			t.Fatalf("output[%d].CraftedData is nil", i)
		}
		if out.CraftedData.CraftStage != StageComponent {
			t.Errorf("CraftStage = %q, want %q", out.CraftedData.CraftStage, StageComponent)
		}
		if out.CraftedData.BatchSize != 2 {
			t.Errorf("BatchSize = %d, want 2", out.CraftedData.BatchSize)
		}
		if !out.CraftedData.UsedSalvagedParts {
			t.Errorf("UsedSalvagedParts = false, want true when an input had WasSalvaged=true")
		}
		if len(out.CraftedData.Inputs) != 2 {
			t.Errorf("len(Inputs) = %d, want 2", len(out.CraftedData.Inputs))
		}
		if math.Abs(out.CraftedData.RollMultiplier-1.0) > 1e-6 {
			t.Errorf("RollMultiplier = %v, want 1.0", out.CraftedData.RollMultiplier)
		}
		if out.MakerName != "Haldor" {
			t.Errorf("MakerName = %q, want Haldor", out.MakerName)
		}
	}
}

func TestAggregateStatBiases_ValueWeightedAndNested(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:     92020,
		Name:       "Heavy Ore",
		Type:       items.Object,
		Value:      100,
		StatBiases: map[string]float64{"strength": 2.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:     92021,
		Name:       "Mythril Ore",
		Type:       items.Object,
		Value:      300,
		StatBiases: map[string]float64{"strength": 4.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92022,
		Name:   "Nested Component",
		Type:   items.Object,
		Value:  200,
	})

	// Direct raw materials: (100*2.0 + 300*4.0) / 400 = 3.5
	biases := AggregateStatBiases([]items.Item{items.New(92020), items.New(92021)})
	if math.Abs(biases["strength"]-3.5) > 1e-6 {
		t.Fatalf("AggregateStatBiases direct strength = %v, want 3.5", biases["strength"])
	}

	// Nested component CraftedData.Inputs + raw material:
	// Component's own EffectiveValue is 200 (1 input with dexterity: 5.0 scaled to 200),
	// raw has value 100 (strength: 2.0). Total weight = 300.
	// strength = (100*2.0 + 200*1.0)/300 = 4/3
	// dexterity = (100*1.0 + 200*5.0)/300 = 11/3
	comp := items.New(92022)
	comp.CraftedData = &items.CraftedMeta{
		CraftStage: StageComponent,
		Inputs: []items.CraftInputRecord{
			{
				ItemId:     92021,
				Name:       "Mythril Ore",
				Value:      300,
				Quantity:   1,
				StatBiases: map[string]float64{"dexterity": 5.0},
			},
		},
	}
	nested := AggregateStatBiases([]items.Item{items.New(92020), comp})
	if math.Abs(nested["strength"]-(4.0/3.0)) > 1e-6 {
		t.Fatalf("AggregateStatBiases nested strength = %v, want %v", nested["strength"], 4.0/3.0)
	}
	if math.Abs(nested["dexterity"]-(11.0/3.0)) > 1e-6 {
		t.Fatalf("AggregateStatBiases nested dexterity = %v, want %v", nested["dexterity"], 11.0/3.0)
	}
}

func TestCompleteCraft_StagedSingleAndAssembly_RollsStatsAndClamps(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:     92030,
		Name:       "Titan Ingot",
		Type:       items.Object,
		Value:      600,
		StatBiases: map[string]float64{"strength": 4.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92031,
		Name:             "Forged Broadsword",
		Type:             items.Weapon,
		Value:            200,
		DamageMultiplier: 1.0,
	})

	// High positive margin -> value well above base (200) -> positive stats rolled.
	recipe := validBaseRecipe("ce1-staged-assembly")
	recipe.Stage = StageAssembly
	recipe.Output = RecipeOutput{ItemId: 92031, Quantity: 1}

	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    100,
		MakerName:     "Sera",
		CraftedRound:  101,
		ConsumedItems: []items.Item{items.New(92030)},
		ContestResult: contest.Result{Success: true, Margin: 4.0},
		HasContest:    true,
	})
	if err != nil {
		t.Fatalf("CompleteCraft assembly error: %v", err)
	}
	if !res.Succeeded || len(res.Outputs) != 1 {
		t.Fatalf("expected 1 successful assembly output, got succeeded=%v len=%d", res.Succeeded, len(res.Outputs))
	}
	out := res.Outputs[0]
	if out.Spec == nil || out.Spec.Value <= 600 {
		t.Fatalf("expected assembly output Spec.Value > 600 on positive margin, got %d", out.EffectiveValue())
	}
	if out.CraftedData == nil || out.CraftedData.CraftStage != StageAssembly {
		t.Fatalf("expected CraftedData.CraftStage=%q, got %+v", StageAssembly, out.CraftedData)
	}
	if out.CraftSkill != 100 || out.CraftedRound != 101 || out.MakerName != "Sera" {
		t.Errorf("stamping mismatch: skill=%d round=%d maker=%q", out.CraftSkill, out.CraftedRound, out.MakerName)
	}
	// Verify positive affixes were actually applied (damage mult > 1.0 or stat/skill mods > 0).
	hasPositiveAffix := out.Spec.DamageMultiplier > 1.0 || len(out.Spec.StatMods) > 0
	if !hasPositiveAffix {
		t.Errorf("expected ApplyValueStats to roll positive affixes on high-value weapon, got DM=%v StatMods=%v",
			out.Spec.DamageMultiplier, out.Spec.StatMods)
	}

	// Negative budget shortfall (CraftRuinBelowBaseValue=false): clamps must hold.
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92032,
		Name:   "Cheap Scrap",
		Type:   items.Object,
		Value:  10,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92033,
		Name:             "Heavy Claymore",
		Type:             items.Weapon,
		Value:            5000,
		DamageMultiplier: 1.0,
	})
	singleRecipe := validBaseRecipe("ce1-staged-single-shortfall")
	singleRecipe.Stage = StageSingle
	singleRecipe.Output = RecipeOutput{ItemId: 92033, Quantity: 1}

	resShort, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        singleRecipe,
		CraftSkill:    50,
		MakerName:     "Sera",
		CraftedRound:  102,
		ConsumedItems: []items.Item{items.New(92032)},
		ContestResult: contest.Result{Success: true, Margin: 0.0}, // 1.0x -> value 10 vs base 5000
		HasContest:    true,
	})
	if err != nil {
		t.Fatalf("CompleteCraft single shortfall error: %v", err)
	}
	if !resShort.Succeeded || len(resShort.Outputs) != 1 {
		t.Fatalf("expected shortfall craft to succeed when CraftRuinBelowBaseValue=false")
	}
	shortOut := resShort.Outputs[0]
	if shortOut.Spec.DamageMultiplier < 0.50 {
		t.Errorf("DamageMultiplier = %v, violated CraftMinDamageMultiplier floor 0.50", shortOut.Spec.DamageMultiplier)
	}
	for k, v := range shortOut.Spec.StatMods {
		if v < -5 {
			t.Errorf("StatMods[%q] = %d, violated CraftMaxStatPenalty floor -5", k, v)
		}
	}
}

func TestCompleteCraft_StagedCapstone_PreservesCuratedFields(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92040,
		Name:   "Starlight Core",
		Type:   items.Object,
		Value:  800,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:            92041,
		Name:              "Blackrazor Prototype",
		Type:              items.Weapon,
		Value:             500,
		DamageMultiplier:  1.10,
		ReserveHealthPct:  15,
		PreservesContents: true,
		AmbientPotions:    true,
	})

	recipe := validBaseRecipe("ce1-staged-capstone")
	recipe.Stage = StageCapstone
	recipe.Output = RecipeOutput{ItemId: 92041, Quantity: 1}

	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    100,
		MakerName:     "Aelric",
		CraftedRound:  200,
		ConsumedItems: []items.Item{items.New(92040)},
		ContestResult: contest.Result{Success: true, Margin: 3.0},
		HasContest:    true,
	})
	if err != nil {
		t.Fatalf("CompleteCraft capstone error: %v", err)
	}
	if !res.Succeeded || len(res.Outputs) != 1 {
		t.Fatalf("expected capstone success")
	}
	out := res.Outputs[0]
	if out.Spec == nil {
		t.Fatalf("capstone output Spec is nil")
	}
	if out.Spec.ReserveHealthPct != 15 {
		t.Errorf("ReserveHealthPct = %v, want 15 preserved", out.Spec.ReserveHealthPct)
	}
	if !out.Spec.PreservesContents {
		t.Errorf("PreservesContents = false, want true preserved")
	}
	if !out.Spec.AmbientPotions {
		t.Errorf("AmbientPotions = false, want true preserved")
	}
	if out.CraftedData == nil || out.CraftedData.CraftStage != StageCapstone {
		t.Errorf("CraftStage = %+v, want %q", out.CraftedData, StageCapstone)
	}
}

func TestCompleteCraft_FailedStagedCraft_AutoSalvages(t *testing.T) {
	// Pin recovery chance to 1.0, material retain to 1.0, and SalvageFloor near 0
	// with a high SalvageScore so the real UseContest:true path is deterministic.
	pinCompleteBalanceForTest(t, false, 1.0)
	cfg := configs.GetConfig()
	cfg.Balance.SalvageFloor = 1e-12
	cfg.Balance.SalvageMaterialRetainChance = 1.0
	cfg.Balance.SalvageMaterialDowngradeChance = 0.0
	cfg.Balance.SalvageMaterialBrickChance = 0.0
	configs.SetConfigForTest(t, cfg)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92050,
		Name:         "Raw Copper",
		Type:         items.Object,
		ComponentTag: "raw-copper",
		Value:        40,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92051,
		Name:         "Crafted Hilt",
		Type:         items.Object,
		ComponentTag: "crafted-hilt",
		IsComponent:  true,
		Value:        100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92052,
		Name:   "Copper Dagger",
		Type:   items.Weapon,
		Value:  120,
	})

	rawMat := items.New(92050)
	rawMat.MaterialQuality = items.QualityFine

	comp := items.New(92051)
	compSpec := comp.GetSpec()
	compSpec.Value = 100
	comp.Spec = &compSpec
	comp.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}

	recipe := validBaseRecipe("ce1-staged-fail-salvage")
	recipe.Stage = StageAssembly
	recipe.Output = RecipeOutput{ItemId: 92052, Quantity: 1}

	// Severe negative margin -> multiplier drops well below 0.75 assembly floor -> Failed.
	res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    50,
		MakerName:     "Aelric",
		CraftedRound:  300,
		ConsumedItems: []items.Item{rawMat, comp},
		ContestResult: contest.Result{Success: false, Margin: -10.0},
		HasContest:    true,
		SalvageScore:  1000,
		SalvageDiff:   100,
	})
	if err != nil {
		t.Fatalf("CompleteCraft failed staged error: %v", err)
	}
	if res.Succeeded {
		t.Fatalf("expected Succeeded=false on severe negative margin")
	}
	if len(res.Outputs) != 0 {
		t.Fatalf("expected Outputs empty on failed staged craft, got %d", len(res.Outputs))
	}
	if len(res.Salvaged) != 2 {
		t.Fatalf("expected 2 auto-salvaged items, got %d", len(res.Salvaged))
	}
	if res.Salvaged[0].MaterialQuality != items.QualityFine {
		t.Errorf("salvaged raw mat quality = %v, want QualityFine", res.Salvaged[0].MaterialQuality)
	}
	if res.Salvaged[1].EffectiveValue() != 75 {
		t.Errorf("salvaged component decayed value = %d, want 75", res.Salvaged[1].EffectiveValue())
	}
	if res.Salvaged[1].CraftedData == nil || !res.Salvaged[1].CraftedData.WasSalvaged {
		t.Errorf("salvaged component must carry WasSalvaged=true")
	}
}

func TestCompleteCraft_ThreeStageProvenanceAndDepthTruncation(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92070,
		Name:         "Skyiron Ore",
		Type:         items.Object,
		ComponentTag: "skyiron-ore",
		Value:        50,
		StatBiases:   map[string]float64{"strength": 2.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92071,
		Name:         "Skyiron Blank",
		Type:         items.Object,
		ComponentTag: "skyiron-blank",
		IsComponent:  true,
		Value:        60,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92072,
		Name:         "Skyiron Sub-Assembly",
		Type:         items.Object,
		ComponentTag: "skyiron-sub",
		IsComponent:  true,
		Value:        80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92073,
		Name:   "Skyiron Capstone",
		Type:   items.Weapon,
		Value:  100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92074,
		Name:   "Skyiron Fourth-Stage",
		Type:   items.Weapon,
		Value:  120,
	})

	// Stage 1: Component (Skyiron Blank) from raw Skyiron Ore.
	r1 := validBaseRecipe("ce4-stage1-blank")
	r1.Stage = StageComponent
	r1.Output = RecipeOutput{ItemId: 92071, Quantity: 1}
	ore := items.New(92070)
	ore.MaterialQuality = items.QualityFine
	res1, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        r1,
		CraftSkill:    100,
		MakerName:     "SmithOne",
		CraftedRound:  1,
		ConsumedItems: []items.Item{ore},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !res1.Succeeded {
		t.Fatalf("stage 1 failed: err=%v res=%+v", err, res1)
	}
	blank := res1.Outputs[0]

	// Stage 2: Sub-Assembly (Skyiron Sub-Assembly) from Skyiron Blank.
	r2 := validBaseRecipe("ce4-stage2-sub")
	r2.Stage = StageComponent
	r2.Output = RecipeOutput{ItemId: 92072, Quantity: 1}
	res2, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        r2,
		CraftSkill:    100,
		MakerName:     "SmithTwo",
		CraftedRound:  2,
		ConsumedItems: []items.Item{blank},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !res2.Succeeded {
		t.Fatalf("stage 2 failed: err=%v res=%+v", err, res2)
	}
	subAssy := res2.Outputs[0]

	// Stage 3: Capstone from Skyiron Sub-Assembly -> 2 levels of SubInputs preserved!
	r3 := validBaseRecipe("ce4-stage3-capstone")
	r3.Stage = StageCapstone
	r3.Output = RecipeOutput{ItemId: 92073, Quantity: 1}
	res3, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        r3,
		CraftSkill:    100,
		MakerName:     "SmithThree",
		CraftedRound:  3,
		ConsumedItems: []items.Item{subAssy},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !res3.Succeeded {
		t.Fatalf("stage 3 failed: err=%v res=%+v", err, res3)
	}
	capstone := res3.Outputs[0]
	if capstone.CraftedData == nil || len(capstone.CraftedData.Inputs) != 1 {
		t.Fatalf("capstone missing CraftedData.Inputs")
	}
	in0 := capstone.CraftedData.Inputs[0]
	if in0.CraftStage != StageComponent || in0.MakerName != "SmithTwo" || in0.Name != "Skyiron Sub-Assembly" {
		t.Errorf("depth 0 input mismatch: %+v", in0)
	}
	if len(in0.SubInputs) != 1 {
		t.Fatalf("depth 1 SubInputs missing: %+v", in0)
	}
	in1 := in0.SubInputs[0]
	if in1.CraftStage != StageComponent || in1.MakerName != "SmithOne" || in1.Name != "Skyiron Blank" {
		t.Errorf("depth 1 input mismatch: %+v", in1)
	}
	if len(in1.SubInputs) != 1 {
		t.Fatalf("depth 2 SubInputs (raw ore) must be preserved: %+v", in1)
	}
	in2 := in1.SubInputs[0]
	if in2.ItemId != 92070 || in2.Quality != items.QualityFine || in2.SubInputs != nil {
		t.Errorf("depth 2 input mismatch: %+v", in2)
	}

	// Stage 4: Hypothetical 4th stage consuming capstone -> depth 3 (raw ore) truncated to nil.
	r4 := validBaseRecipe("ce4-stage4-truncate")
	r4.Stage = StageCapstone
	r4.Output = RecipeOutput{ItemId: 92074, Quantity: 1}
	res4, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        r4,
		CraftSkill:    100,
		MakerName:     "SmithFour",
		CraftedRound:  4,
		ConsumedItems: []items.Item{capstone},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !res4.Succeeded {
		t.Fatalf("stage 4 failed: err=%v res=%+v", err, res4)
	}
	fourth := res4.Outputs[0]
	f0 := fourth.CraftedData.Inputs[0]
	f1 := f0.SubInputs[0]
	f2 := f1.SubInputs[0]
	if f2.ItemId != 92071 {
		t.Fatalf("expected depth-2 record to be Skyiron Blank (92071), got %d", f2.ItemId)
	}
	if f2.SubInputs != nil {
		t.Errorf("depth-3 SubInputs must be truncated to nil, got %+v", f2.SubInputs)
	}
}

func TestCompleteCraft_DuplicateUniqueMaterialReturnsError(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       92060,
		Name:         "Heart of the Abyss",
		Type:         items.Object,
		MaterialTier: items.MaterialTierUnique,
		Value:        1000,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 92061,
		Name:   "Abyssal Blade",
		Type:   items.Weapon,
		Value:  1200,
	})

	recipe := validBaseRecipe("ce1-unique-guard")
	recipe.Stage = StageCapstone
	recipe.Output = RecipeOutput{ItemId: 92061, Quantity: 1}

	_, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    100,
		MakerName:     "Aelric",
		CraftedRound:  400,
		ConsumedItems: []items.Item{items.New(92060), items.New(92060)},
		ContestResult: contest.Result{Success: true, Margin: 1.0},
		HasContest:    true,
	})
	if err == nil {
		t.Fatalf("expected explicit error when passing >1 unit of same MaterialTier==6 ItemId")
	}
}

func TestCompleteCraft_DynamicNaming_DisplayName_NameSimple_AndSkillZeroMaker(t *testing.T) {
	pinCompleteBalanceForTest(t, false, 0.35)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             92080,
		Name:               "Adamantium Ingot",
		Type:               items.Object,
		MaterialTier:       4,
		MaterialCategories: []string{"refined_metal"},
		Value:              150,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             92081,
		Name:               "Whetstone",
		Type:               items.Object,
		MaterialTier:       1,
		MaterialCategories: []string{"whetstone"},
		Value:              200,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      92082,
		Name:        "Blade",
		NameSimple:  "blade",
		DisplayName: "Literal Old Blade",
		Type:        items.Object,
		IsComponent: true,
		Value:       80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92083,
		Name:             "Dagger",
		NameSimple:       "", // empty NameSimple should fall back to baseSpec.Name
		DisplayName:      ":gold",
		Type:             items.Weapon,
		Value:            100,
		DamageMultiplier: 1.0,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92084,
		Name:             "Blackrazor",
		NameSimple:       "sword",
		Description:      "An ancient blade that drinks light.",
		DisplayName:      ":void",
		Type:             items.Weapon,
		Value:            500,
		DamageMultiplier: 1.2,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92085,
		Name:             "Dagger",
		NameSimple:       "dagger",
		Type:             items.Weapon,
		Value:            100,
		DamageMultiplier: 1.0,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           92086,
		Name:             "Rustic Knife",
		NameSimple:       "knife",
		Description:      "A simple utility knife.",
		Type:             items.Weapon,
		Value:            20,
		DamageMultiplier: 1.0,
	})

	ingot := items.New(92080)
	ingot.MaterialQuality = items.QualityFine
	stone := items.New(92081)

	// StageComponent at skill 0: stamps dynamic name, clears literal DisplayName,
	// preserves NameSimple, and stamps MakerName even at skill 0.
	compRecipe := validBaseRecipe("ce5-comp-naming")
	compRecipe.Stage = StageComponent
	compRecipe.Output = RecipeOutput{ItemId: 92082, Quantity: 1}

	compRes, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        compRecipe,
		CraftSkill:    0,
		MakerName:     "Apprentice",
		CraftedRound:  10,
		ConsumedItems: []items.Item{ingot, stone},
		ContestResult: contest.Result{Success: true, Margin: 0.0},
		HasContest:    true,
	})
	if err != nil || !compRes.Succeeded || len(compRes.Outputs) != 1 {
		t.Fatalf("StageComponent failed: err=%v res=%+v", err, compRes)
	}
	blade := compRes.Outputs[0]
	if blade.Spec == nil || blade.Spec.Name != "Adamantium Blade" {
		t.Fatalf("StageComponent Spec.Name = %q, want %q", blade.GetSpec().Name, "Adamantium Blade")
	}
	if blade.Spec.DisplayName != "" {
		t.Errorf("StageComponent literal DisplayName = %q, want cleared", blade.Spec.DisplayName)
	}
	if blade.Spec.NameSimple != "blade" {
		t.Errorf("StageComponent NameSimple = %q, want %q", blade.Spec.NameSimple, "blade")
	}
	if blade.MakerName != "Apprentice" {
		t.Errorf("StageComponent MakerName at skill 0 = %q, want %q", blade.MakerName, "Apprentice")
	}

	// StageAssembly: preserves :colorpattern DisplayName and sets NameSimple to baseSpec.Name when empty.
	assyRecipe := validBaseRecipe("ce5-assy-naming")
	assyRecipe.Stage = StageAssembly
	assyRecipe.Output = RecipeOutput{ItemId: 92083, Quantity: 1}

	assyRes, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        assyRecipe,
		CraftSkill:    0,
		MakerName:     "Sera",
		CraftedRound:  11,
		ConsumedItems: []items.Item{blade},
		ContestResult: contest.Result{Success: true, Margin: 0.0},
		HasContest:    true,
	})
	if err != nil || !assyRes.Succeeded || len(assyRes.Outputs) != 1 {
		t.Fatalf("StageAssembly failed: err=%v res=%+v", err, assyRes)
	}
	dagger := assyRes.Outputs[0]
	if dagger.Spec == nil || dagger.Spec.Name != "Adamantium Dagger" {
		t.Fatalf("StageAssembly Spec.Name = %q, want %q", dagger.GetSpec().Name, "Adamantium Dagger")
	}
	if dagger.Spec.DisplayName != ":gold" {
		t.Errorf("StageAssembly :colorpattern DisplayName = %q, want %q preserved", dagger.Spec.DisplayName, ":gold")
	}
	if dagger.Spec.NameSimple != "Dagger" {
		t.Errorf("StageAssembly NameSimple = %q, want %q", dagger.Spec.NameSimple, "Dagger")
	}
	if dagger.MakerName != "Sera" {
		t.Errorf("StageAssembly MakerName at skill 0 = %q, want %q", dagger.MakerName, "Sera")
	}

	// StageCapstone: keeps curated name, DisplayName, and Description untouched.
	capRecipe := validBaseRecipe("ce5-capstone-naming")
	capRecipe.Stage = StageCapstone
	capRecipe.Output = RecipeOutput{ItemId: 92084, Quantity: 1}

	capRes, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        capRecipe,
		CraftSkill:    100,
		MakerName:     "Aelric",
		CraftedRound:  12,
		ConsumedItems: []items.Item{blade},
		ContestResult: contest.Result{Success: true, Margin: 1.0},
		HasContest:    true,
	})
	if err != nil || !capRes.Succeeded || len(capRes.Outputs) != 1 {
		t.Fatalf("StageCapstone failed: err=%v res=%+v", err, capRes)
	}
	capOut := capRes.Outputs[0]
	if capOut.GetSpec().Name != "Blackrazor" {
		t.Errorf("StageCapstone Name = %q, want %q untouched", capOut.GetSpec().Name, "Blackrazor")
	}
	if capOut.GetSpec().DisplayName != ":void" {
		t.Errorf("StageCapstone DisplayName = %q, want %q untouched", capOut.GetSpec().DisplayName, ":void")
	}
	if capOut.GetSpec().Description != "An ancient blade that drinks light." {
		t.Errorf("StageCapstone Description = %q, want untouched", capOut.GetSpec().Description)
	}

	// StageSingle at skill 0: dynamically names output, preserves NameSimple,
	// skips utilitarian whetstone, and stamps MakerName at skill 0.
	t.Run("StageSingle dynamically names output and preserves NameSimple", func(t *testing.T) {
		singleRecipe := validBaseRecipe("ce5-single-naming")
		singleRecipe.Stage = StageSingle
		singleRecipe.Output = RecipeOutput{ItemId: 92085, Quantity: 1}

		singleRes, err := CompleteCraft(CraftCompletionRequest{
			Recipe:        singleRecipe,
			CraftSkill:    0,
			MakerName:     "Novice",
			CraftedRound:  13,
			ConsumedItems: []items.Item{ingot, stone},
			ContestResult: contest.Result{Success: true, Margin: 0.0},
			HasContest:    true,
		})
		if err != nil || !singleRes.Succeeded || len(singleRes.Outputs) != 1 {
			t.Fatalf("StageSingle failed: err=%v res=%+v", err, singleRes)
		}
		singleOut := singleRes.Outputs[0]
		if singleOut.Spec == nil || singleOut.Spec.Name != "Adamantium Dagger" {
			t.Fatalf("StageSingle Spec.Name = %q, want %q", singleOut.GetSpec().Name, "Adamantium Dagger")
		}
		if singleOut.Spec.NameSimple != "dagger" {
			t.Errorf("StageSingle NameSimple = %q, want %q", singleOut.Spec.NameSimple, "dagger")
		}
		if singleOut.MakerName != "Novice" {
			t.Errorf("StageSingle MakerName at skill 0 = %q, want %q", singleOut.MakerName, "Novice")
		}
	})

	// StageLegacy at skill 0: leaves Spec.Name and Description untouched and
	// still stamps MakerName at skill 0.
	t.Run("StageLegacy preserves Name and Description and stamps skill-0 MakerName", func(t *testing.T) {
		legacyRecipe := validBaseRecipe("ce5-legacy-naming")
		legacyRecipe.Stage = StageLegacy
		legacyRecipe.Output = RecipeOutput{ItemId: 92086, Quantity: 1}

		legacyRes, err := CompleteCraft(CraftCompletionRequest{
			Recipe:        legacyRecipe,
			CraftSkill:    0,
			MakerName:     "Apprentice",
			CraftedRound:  14,
			ConsumedItems: []items.Item{ingot},
			ContestResult: contest.Result{Success: true, Margin: 0.0},
			HasContest:    true,
		})
		if err != nil || !legacyRes.Succeeded || len(legacyRes.Outputs) != 1 {
			t.Fatalf("StageLegacy failed: err=%v res=%+v", err, legacyRes)
		}
		legacyOut := legacyRes.Outputs[0]
		if legacyOut.GetSpec().Name != "Rustic Knife" {
			t.Errorf("StageLegacy Name = %q, want %q untouched", legacyOut.GetSpec().Name, "Rustic Knife")
		}
		if legacyOut.GetSpec().Description != "A simple utility knife." {
			t.Errorf("StageLegacy Description = %q, want untouched", legacyOut.GetSpec().Description)
		}
		if legacyOut.MakerName != "Apprentice" {
			t.Errorf("StageLegacy MakerName at skill 0 = %q, want %q", legacyOut.MakerName, "Apprentice")
		}
		if legacyOut.CraftedData != nil {
			t.Errorf("StageLegacy CraftedData = %+v, want nil", legacyOut.CraftedData)
		}
	})
}
