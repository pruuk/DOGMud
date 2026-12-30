package crafting

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// pinOutcomeBalanceForTest sets CE-1 Stage 4 balance knobs explicitly so tests
// never silently depend on ambient config state.
func pinOutcomeBalanceForTest(t *testing.T, ruinBelowBase bool) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Balance.CraftComponentFloor = 0.50
	cfg.Balance.CraftComponentCeiling100 = 1.50
	cfg.Balance.CraftComponentGain125 = 0.05
	cfg.Balance.CraftAssemblyFloor = 0.75
	cfg.Balance.CraftAssemblyCeiling100 = 1.25
	cfg.Balance.CraftAssemblyGain125 = 0.05
	cfg.Balance.CraftMarginGainSlope = 0.35
	cfg.Balance.CraftMarginLossSlope = 0.25
	cfg.Balance.CraftRuinBelowBaseValue = configs.ConfigBool(ruinBelowBase)
	cfg.Balance.CraftFailSalvageRecoveryChance = 0.35
	cfg.Balance.CraftFailComponentValueDecay = 0.75
	cfg.Balance.SalvageMaterialRetainChance = 0.50
	cfg.Balance.SalvageMaterialDowngradeChance = 0.25
	cfg.Balance.SalvageMaterialBrickChance = 0.25
	cfg.Balance.SalvageFloor = 0.15
	configs.SetConfigForTest(t, cfg)
}

// validBaseRecipe returns a minimal RecipeSpec that passes Validate().
func validBaseRecipe(id string) *RecipeSpec {
	return &RecipeSpec{
		RecipeId:       id,
		Name:           "Test Recipe " + id,
		Skill:          "blacksmithing",
		SkillMinimum:   10,
		TimeRounds:     2,
		Output:         RecipeOutput{ItemId: 91001, Quantity: 1},
		SuccessMessage: "You finish crafting the test item.",
		FailureMessage: "Your craft attempt fails.",
	}
}

func TestRecipeSpecValidate_StageGuard(t *testing.T) {
	validStages := []string{
		StageLegacy,
		StageComponent,
		StageSingle,
		StageAssembly,
		StageCapstone,
	}
	for _, st := range validStages {
		r := validBaseRecipe("valid-stage-" + st)
		r.Stage = st
		if err := r.Validate(); err != nil {
			t.Errorf("Validate() rejected legal stage %q: %v", st, err)
		}
	}

	invalidStages := []string{"legendary", "masterwork", "Component", "final"}
	for _, st := range invalidStages {
		r := validBaseRecipe("invalid-stage-" + st)
		r.Stage = st
		if err := r.Validate(); err == nil {
			t.Errorf("Validate() accepted illegal stage %q; want error", st)
		}
	}
}

func TestRecipeSpecValidate_UniqueMaterialGuard(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91101,
		Name:         "Heart of the Forge",
		ComponentTag: "ce1-unique-heart",
		MaterialTier: items.MaterialTierUnique,
		Value:        500,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91102,
		Name:         "Starlight Core",
		ComponentTag: "ce1-unique-star",
		MaterialTier: items.MaterialTierUnique,
		Value:        600,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91103,
		Name:         "Iron Ingot",
		ComponentTag: "ce1-common-iron",
		MaterialTier: 1,
		Value:        20,
	})

	t.Run("rejects quantity > 1 on unique-tier ingredient", func(t *testing.T) {
		r := validBaseRecipe("unique-qty-two")
		r.Ingredients = []RecipeIngredient{
			{ItemTag: "ce1-unique-heart", Quantity: 2},
		}
		if err := r.Validate(); err == nil {
			t.Fatal("Validate() accepted Quantity=2 on MaterialTier==6 ingredient; want error")
		}
	})

	t.Run("rejects two slots referencing the same unique item", func(t *testing.T) {
		r := validBaseRecipe("unique-dup-slot")
		r.Ingredients = []RecipeIngredient{
			{ItemTag: "ce1-unique-heart", Quantity: 1},
			{ItemTag: "ce1-unique-heart", Quantity: 1},
		}
		if err := r.Validate(); err == nil {
			t.Fatal("Validate() accepted two slots referencing the same Unique item; want error")
		}
	})

	t.Run("accepts quantity 1 of two distinct unique items plus multiple common items", func(t *testing.T) {
		r := validBaseRecipe("unique-distinct-ok")
		r.Ingredients = []RecipeIngredient{
			{ItemTag: "ce1-unique-heart", Quantity: 1},
			{ItemTag: "ce1-unique-star", Quantity: 1},
			{ItemTag: "ce1-common-iron", Quantity: 4},
		}
		if err := r.Validate(); err != nil {
			t.Fatalf("Validate() rejected legal distinct unique materials: %v", err)
		}
	})
}

func TestSelectIngredients_UniqueMaterialCraftTimeGuard(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91201,
		Name:         "Aether Shard",
		ComponentTag: "ce1-broad-catalyst",
		MaterialTier: items.MaterialTierUnique,
		Value:        800,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91202,
		Name:         "Void Crystal",
		ComponentTag: "ce1-broad-catalyst",
		MaterialTier: items.MaterialTierUnique,
		Value:        850,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91203,
		Name:         "Quartz Dust",
		ComponentTag: "ce1-broad-catalyst",
		MaterialTier: 2,
		Value:        40,
	})

	recipe := validBaseRecipe("broad-catalyst-recipe")
	recipe.Ingredients = []RecipeIngredient{
		{ItemTag: "ce1-broad-catalyst", Quantity: 2},
	}

	t.Run("never picks two copies of the same unique item when no fallback exists", func(t *testing.T) {
		inv := []items.Item{
			items.New(91201),
			items.New(91201),
		}
		picked := SelectIngredients(inv, nil, recipe)
		if len(picked) != 0 {
			t.Fatalf("SelectIngredients picked %d items, want 0 (recipe unsatisfiable under max-1 Unique cap)", len(picked))
		}
		if ok, missing := HasIngredients(inv, nil, recipe); ok || missing != "ce1-broad-catalyst" {
			t.Errorf("HasIngredients = (%v, %q), want (false, %q)", ok, missing, "ce1-broad-catalyst")
		}
	})

	t.Run("allows 1 unit each of two distinct unique items (max 1 per ItemId)", func(t *testing.T) {
		inv := []items.Item{
			items.New(91201),
			items.New(91201),
			items.New(91202),
		}
		picked := SelectIngredients(inv, nil, recipe)
		if len(picked) != 2 {
			t.Fatalf("SelectIngredients picked %d items, want 2 (1x each distinct Unique ItemId)", len(picked))
		}
		if err := ValidateConsumedUniqueMaterials(picked); err != nil {
			t.Fatalf("SelectIngredients violated per-ItemId unique material guard: %v", err)
		}
		if ok, missing := HasIngredients(inv, nil, recipe); !ok || missing != "" {
			t.Errorf("HasIngredients = (%v, %q), want (true, \"\")", ok, missing)
		}
	})

	t.Run("prefers cheaper non-unique item and still caps unique at 1", func(t *testing.T) {
		inv := []items.Item{
			items.New(91201),
			items.New(91201),
			items.New(91203),
		}
		picked := SelectIngredients(inv, nil, recipe)
		if len(picked) != 2 {
			t.Fatalf("SelectIngredients picked %d items, want 2", len(picked))
		}
		if err := ValidateConsumedUniqueMaterials(picked); err != nil {
			t.Fatalf("SelectIngredients violated unique material guard: %v", err)
		}
	})
}

func TestValidateConsumedUniqueMaterials(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91301,
		Name:         "Phoenix Ash",
		ComponentTag: "ce1-phoenix-ash",
		MaterialTier: items.MaterialTierUnique,
		Value:        700,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91302,
		Name:         "Copper Wire",
		ComponentTag: "ce1-copper-wire",
		MaterialTier: 1,
		Value:        10,
	})

	dupUnique := []items.Item{items.New(91301), items.New(91302), items.New(91301)}
	if err := ValidateConsumedUniqueMaterials(dupUnique); err == nil {
		t.Fatal("ValidateConsumedUniqueMaterials accepted 2 units of same Unique ItemId; want error")
	}

	valid := []items.Item{items.New(91301), items.New(91302), items.New(91302)}
	if err := ValidateConsumedUniqueMaterials(valid); err != nil {
		t.Fatalf("ValidateConsumedUniqueMaterials rejected valid slice: %v", err)
	}
}

func TestSkillCeiling_AsymptoticCurve(t *testing.T) {
	cases := []struct {
		name      string
		at100     float64
		gain125   float64
		wantAt125 float64
	}{
		{name: "component/single", at100: 1.50, gain125: 0.05, wantAt125: 1.50 * 1.05},
		{name: "assembly/capstone", at100: 1.25, gain125: 0.05, wantAt125: 1.25 * 1.05},
	}

	skills := []int{0, 25, 50, 100, 125, 200, 500}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prev := -1.0
			for _, sk := range skills {
				got := SkillCeiling(sk, tc.at100, tc.gain125)
				if got <= prev {
					t.Errorf("SkillCeiling(%d) = %v is not strictly greater than previous %v", sk, got, prev)
				}
				prev = got
			}

			got100 := SkillCeiling(100, tc.at100, tc.gain125)
			if math.Abs(got100-tc.at100) > 1e-9 {
				t.Errorf("SkillCeiling(100) = %v, want exact %v", got100, tc.at100)
			}

			got125 := SkillCeiling(125, tc.at100, tc.gain125)
			if math.Abs(got125-tc.wantAt125) > 0.005 {
				t.Errorf("SkillCeiling(125) = %v, want within +-0.005 of %v", got125, tc.wantAt125)
			}

			asymptote := tc.at100 * (1.0 + 2.0*tc.gain125)
			got1000 := SkillCeiling(1000, tc.at100, tc.gain125)
			if !(got1000 < asymptote) {
				t.Errorf("SkillCeiling(1000) = %v must be strictly below hard asymptote %v", got1000, asymptote)
			}
		})
	}
}

func TestResolveCraftOutcome(t *testing.T) {
	t.Run("positive margin approaches SkillCeiling and normalizes StdDev*sqrt2", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		stdDev := 15.0
		highMarginRes := contest.Result{
			AttackRoll: dice.RollResult{StdDev: stdDev},
			Margin:     20.0 * stdDev * math.Sqrt2,
			Contested:  true,
			Success:    true,
		}
		out := ResolveCraftOutcome(StageComponent, 100, highMarginRes, 100, 100, 1)
		wantCeiling := SkillCeiling(100, 1.50, 0.05)
		if out.Failed {
			t.Fatalf("expected success on huge positive margin, got Failed=true (mult=%v)", out.Multiplier)
		}
		if math.Abs(out.Multiplier-wantCeiling) > 0.01 {
			t.Errorf("Multiplier = %v, want close to SkillCeiling(100) = %v", out.Multiplier, wantCeiling)
		}
		if out.PerUnitValue != int(math.Round(100*out.Multiplier)) {
			t.Errorf("PerUnitValue = %d, want %d", out.PerUnitValue, int(math.Round(100*out.Multiplier)))
		}
	})

	t.Run("break-even margin 0 yields 1.0x", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		zeroRes := contest.Result{
			AttackRoll: dice.RollResult{StdDev: 15.0},
			Margin:     0,
			Contested:  true,
		}
		for _, stage := range []string{StageComponent, StageSingle, StageAssembly, StageCapstone} {
			out := ResolveCraftOutcome(stage, 100, zeroRes, 200, 100, 1)
			if math.Abs(out.Multiplier-1.0) > 1e-9 {
				t.Errorf("stage %q: Multiplier at margin 0 = %v, want 1.0", stage, out.Multiplier)
			}
			if out.Failed {
				t.Errorf("stage %q: break-even margin 0 should not fail", stage)
			}
			if out.PerUnitValue != 200 {
				t.Errorf("stage %q: PerUnitValue = %d, want 200", stage, out.PerUnitValue)
			}
		}
	})

	t.Run("negative margin drops below stage floor and returns Failed=true", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		// z = -10.0 is well below both 0.50 (component/single) and 0.75 (assembly/capstone).
		badRes := contest.Result{Margin: -10.0, Contested: true, Success: false}
		for _, tc := range []struct {
			stage     string
			wantFloor float64
		}{
			{StageComponent, 0.50},
			{StageSingle, 0.50},
			{StageAssembly, 0.75},
			{StageCapstone, 0.75},
		} {
			out := ResolveCraftOutcome(tc.stage, 100, badRes, 100, 100, 1)
			if !out.Failed {
				t.Errorf("stage %q: margin=-10.0 should return Failed=true (mult=%v, floor=%v)",
					tc.stage, out.Multiplier, out.Floor)
			}
			if !(out.Multiplier < tc.wantFloor) {
				t.Errorf("stage %q: Multiplier = %v must be strictly below floor %v",
					tc.stage, out.Multiplier, tc.wantFloor)
			}
		}
	})

	t.Run("Output.Quantity=5 divides total rolled value by 5", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		res := contest.Result{Margin: 0, Contested: true}
		out := ResolveCraftOutcome(StageComponent, 100, res, 500, 50, 5)
		if out.TotalValue != 500 {
			t.Errorf("TotalValue = %d, want 500", out.TotalValue)
		}
		if out.PerUnitValue != 100 {
			t.Errorf("PerUnitValue = %d, want 100 (500 / 5)", out.PerUnitValue)
		}
	})

	t.Run("Output.Quantity=0 clamps safely to 1 without divide-by-zero", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		res := contest.Result{Margin: 0, Contested: true}
		out := ResolveCraftOutcome(StageComponent, 100, res, 120, 50, 0)
		if out.PerUnitValue != 120 {
			t.Errorf("PerUnitValue with qty=0 = %d, want 120", out.PerUnitValue)
		}
	})

	t.Run("CraftRuinBelowBaseValue ruins craft when perUnitValue < baseOutputValue", func(t *testing.T) {
		// Margin -1.0 -> mult = exp(-0.25) ~= 0.7788, above 0.50 component floor,
		// so totalRolled = round(100 * 0.7788) = 78 < baseOutputValue 100.
		res := contest.Result{Margin: -1.0, Contested: true}

		pinOutcomeBalanceForTest(t, false)
		okOut := ResolveCraftOutcome(StageSingle, 100, res, 100, 100, 1)
		if okOut.Failed {
			t.Errorf("with CraftRuinBelowBaseValue=false, expected Failed=false, got true (mult=%v, perUnit=%d)",
				okOut.Multiplier, okOut.PerUnitValue)
		}

		pinOutcomeBalanceForTest(t, true)
		ruinedOut := ResolveCraftOutcome(StageSingle, 100, res, 100, 100, 1)
		if !ruinedOut.Failed || !ruinedOut.RuinedByBase {
			t.Errorf("with CraftRuinBelowBaseValue=true and perUnit=%d < base=100, want Failed=true & RuinedByBase=true, got Failed=%v RuinedByBase=%v",
				ruinedOut.PerUnitValue, ruinedOut.Failed, ruinedOut.RuinedByBase)
		}
	})
}

func TestSalvageInputsWith(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91401,
		Name:         "Bronze Hilt",
		ComponentTag: "ce1-bronze-hilt",
		IsComponent:  true,
		Value:        100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91402,
		Name:         "Bronze Ore",
		ComponentTag: "ce1-bronze-ore",
		Value:        40,
		StatBiases:   map[string]float64{"strength": 1.8},
	})

	makeComponent := func(val int) items.Item {
		comp := items.New(91401)
		specCopy := comp.GetSpec()
		specCopy.Name = "Masterwork Bronze Hilt"
		specCopy.Value = val
		specCopy.StatBiases = map[string]float64{"strength": 1.8}
		comp.Spec = &specCopy
		comp.MakerName = "Haldor"
		comp.CraftedData = &items.CraftedMeta{
			CraftStage:     StageComponent,
			RollMultiplier: 1.25,
			BatchSize:      1,
			Inputs: []items.CraftInputRecord{
				{ItemId: 91402, Name: "Bronze Ore", Quality: items.QualityFine, Value: 46, Quantity: 1, StatBiases: map[string]float64{"strength": 1.8}},
			},
		}
		return comp
	}

	t.Run("Branch A recovers component with decay, WasSalvaged, and preserved provenance", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		comp := makeComponent(200)

		params := SalvageInputsParams{
			UseContest:              false,
			ComponentRecoveryChance: 0.35,
			ComponentValueDecay:     0.75,
			MaterialRetainChance:    0.50,
			MaterialDowngradeChance: 0.25,
		}
		recovered := SalvageInputsWith([]items.Item{comp}, params, func() float64 { return 0.10 })
		if len(recovered) != 1 {
			t.Fatalf("recovered %d items, want 1", len(recovered))
		}
		rec := recovered[0]
		if rec.Spec == nil || rec.Spec.Value != 150 {
			t.Errorf("recovered component Spec.Value = %v, want 150 (round(200 * 0.75))", rec.Spec)
		}
		if rec.Spec.Name != "Masterwork Bronze Hilt" {
			t.Errorf("recovered component Spec.Name = %q, want preserved name", rec.Spec.Name)
		}
		if rec.MakerName != "Haldor" {
			t.Errorf("recovered component MakerName = %q, want Haldor", rec.MakerName)
		}
		if rec.Spec.StatBiases["strength"] != 1.8 {
			t.Errorf("recovered component StatBiases = %v, want strength:1.8", rec.Spec.StatBiases)
		}
		if rec.CraftedData == nil || !rec.CraftedData.WasSalvaged || rec.CraftedData.CraftStage != StageComponent || len(rec.CraftedData.Inputs) != 1 {
			t.Errorf("recovered component CraftedData = %+v, want WasSalvaged=true with Inputs preserved", rec.CraftedData)
		}
		// Original must not be mutated.
		if comp.Spec.Value != 200 || comp.CraftedData.WasSalvaged {
			t.Errorf("SalvageInputsWith mutated original consumed component")
		}

		// Compounding decay: salvaging the surviving component a second time decays again (150 * 0.75 = 113).
		second := SalvageInputsWith(recovered, params, func() float64 { return 0.10 })
		if len(second) != 1 || second[0].Spec.Value != 113 {
			t.Fatalf("second salvage component = %+v, want Spec.Value=113", second)
		}
	})

	t.Run("Branch A component value decay clamps to minimum 1", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		comp := makeComponent(1)
		recovered := SalvageInputsWith([]items.Item{comp}, SalvageInputsParams{
			UseContest:              false,
			ComponentRecoveryChance: 0.35,
			ComponentValueDecay:     0.10,
			MaterialRetainChance:    0.50,
			MaterialDowngradeChance: 0.25,
		}, func() float64 { return 0.0 })
		if len(recovered) != 1 || recovered[0].Spec.Value != 1 {
			t.Fatalf("recovered component = %+v, want clamped min 1", recovered)
		}
	})

	t.Run("Branch A fails when roll >= ComponentRecoveryChance or recovery chance <= 0", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		comp := makeComponent(100)
		if got := SalvageInputsWith([]items.Item{comp}, SalvageInputsParams{
			ComponentRecoveryChance: 0.35,
			ComponentValueDecay:     0.75,
		}, func() float64 { return 0.35 }); len(got) != 0 {
			t.Errorf("want 0 items when roll == ComponentRecoveryChance, got %d", len(got))
		}
		if got := SalvageInputsWith([]items.Item{comp}, SalvageInputsParams{
			ComponentRecoveryChance: 0.0,
			ComponentValueDecay:     0.75,
		}, func() float64 { return 0.0 }); len(got) != 0 {
			t.Errorf("want 0 items when ComponentRecoveryChance == 0, got %d", len(got))
		}
	})

	t.Run("Branch B raw materials follow 50/25/25 with NO ComponentRecoveryChance cap", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		// Deliberately set ComponentRecoveryChance = 0.0 to prove Branch B is NOT gated by it.
		params := SalvageInputsParams{
			UseContest:              false,
			ComponentRecoveryChance: 0.0,
			ComponentValueDecay:     0.75,
			MaterialRetainChance:    0.50,
			MaterialDowngradeChance: 0.25,
		}

		fine := items.New(91402)
		fine.MaterialQuality = items.QualityFine
		std := items.New(91402) // zero-value == QualityStandard
		poor := items.New(91402)
		poor.MaterialQuality = items.QualityPoor

		// qRoll < 0.50 -> retains quality for all three grades.
		ret := SalvageInputsWith([]items.Item{fine, std, poor}, params, func() float64 { return 0.49 })
		if len(ret) != 3 {
			t.Fatalf("retain roll recovered %d items, want 3", len(ret))
		}
		if ret[0].MaterialQuality != items.QualityFine || ret[1].MaterialQuality != items.QualityStandard || ret[2].MaterialQuality != items.QualityPoor {
			t.Errorf("retain qualities = (%v, %v, %v), want (Fine, Standard, Poor)",
				ret[0].MaterialQuality, ret[1].MaterialQuality, ret[2].MaterialQuality)
		}

		// 0.50 <= qRoll < 0.75 -> Fine->Standard, Standard->Poor, Poor->bricks!
		down := SalvageInputsWith([]items.Item{fine, std, poor}, params, func() float64 { return 0.50 })
		if len(down) != 2 {
			t.Fatalf("downgrade roll recovered %d items, want 2 (Poor must brick)", len(down))
		}
		if down[0].MaterialQuality != items.QualityStandard || down[1].MaterialQuality != items.QualityPoor {
			t.Errorf("downgrade qualities = (%v, %v), want (Standard, Poor)",
				down[0].MaterialQuality, down[1].MaterialQuality)
		}

		// qRoll >= 0.75 -> bricks all three.
		bricked := SalvageInputsWith([]items.Item{fine, std, poor}, params, func() float64 { return 0.75 })
		if len(bricked) != 0 {
			t.Errorf("brick roll recovered %d items, want 0", len(bricked))
		}

		// 1.0 / 0.0 retains 100% of won contests even when roll is 0.99 and ComponentRecoveryChance is 0.0.
		fullRetain := SalvageInputsParams{
			UseContest:              false,
			ComponentRecoveryChance: 0.0,
			MaterialRetainChance:    1.0,
			MaterialDowngradeChance: 0.0,
		}
		got := SalvageInputsWith([]items.Item{fine, std, poor}, fullRetain, func() float64 { return 0.99 })
		if len(got) != 3 {
			t.Fatalf("1.0/0.0 retain recovered %d items, want 3", len(got))
		}
	})

	t.Run("UseContest=true with SalvageScore==0 never bypasses RunSalvageContest", func(t *testing.T) {
		cfg := configs.GetConfig()
		cfg.Balance.SalvageFloor = 1e-12
		configs.SetConfigForTest(t, cfg)

		params := SalvageInputsParams{
			SalvageScore:            0,
			SalvageDiff:             100,
			UseContest:              true,
			ComponentRecoveryChance: 1.0,
			ComponentValueDecay:     0.75,
			MaterialRetainChance:    1.0,
			MaterialDowngradeChance: 0.0,
		}
		wins := 0
		for range 50 {
			wins += len(SalvageInputsWith([]items.Item{items.New(91402)}, params, func() float64 { return 0.0 }))
		}
		if wins > 5 {
			t.Errorf("UseContest=true with SalvageScore=0 won %d/50 times (must run contest, not bypass)", wins)
		}
	})

	t.Run("UseContest=true gates survival by salvageScore vs salvageDiff", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		const trials = 200
		highWins, lowWins := 0, 0
		highParams := SalvageInputsParams{
			SalvageScore:            1000,
			SalvageDiff:             100,
			UseContest:              true,
			ComponentRecoveryChance: 0.35,
			ComponentValueDecay:     0.75,
			MaterialRetainChance:    1.0,
			MaterialDowngradeChance: 0.0,
		}
		lowParams := highParams
		lowParams.SalvageScore = 10
		lowParams.SalvageDiff = 1000
		for range trials {
			raw := []items.Item{items.New(91402)}
			highWins += len(SalvageInputsWith(raw, highParams, func() float64 { return 0.0 }))
			lowWins += len(SalvageInputsWith(raw, lowParams, func() float64 { return 0.0 }))
		}
		if highWins <= lowWins || highWins < 130 || lowWins > 70 {
			t.Errorf("unexpected contest distribution: highWins=%d, lowWins=%d out of %d", highWins, lowWins, trials)
		}
	})

	t.Run("live SalvageFailedCraft wrapper executes cleanly", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		_ = SalvageFailedCraft([]items.Item{makeComponent(100), items.New(91402)}, 100, 100)
	})
}

func TestReconstructCraftInputs(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91501,
		Name:         "Steel Ingot",
		ComponentTag: "ce4-steel-ingot",
		Value:        50,
		StatBiases:   map[string]float64{"strength": 1.5},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91502,
		Name:         "Steel Blade",
		ComponentTag: "ce4-steel-blade",
		IsComponent:  true,
		Value:        100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91503,
		Name:         "Pre-CE4 Pommel",
		ComponentTag: "ce4-old-pommel",
		IsComponent:  true,
		Value:        80,
	})

	// Register a StageComponent recipe for 91503 to test pre-CE-4 fallback detection.
	rComp := validBaseRecipe("ce4-pre-ce4-pommel")
	rComp.Stage = StageComponent
	rComp.Output = RecipeOutput{ItemId: 91503, Quantity: 1}
	RegisterRecipeForTest(rComp)
	defer UnregisterRecipeForTest(rComp.RecipeId)

	meta := &items.CraftedMeta{
		CraftStage: StageAssembly,
		Inputs: []items.CraftInputRecord{
			{
				ItemId:   91501,
				Name:     "Steel Ingot",
				Quality:  items.QualityFine,
				Value:    58,
				Quantity: 2,
			},
			{
				ItemId:      91502,
				Name:        "Tempered Steel Blade",
				CraftStage:  StageComponent,
				MakerName:   "Voss",
				Value:       140,
				Quantity:    1,
				StatBiases:  map[string]float64{"strength": 1.5},
				WasSalvaged: true,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 91501, Name: "Steel Ingot", Quality: items.QualityFine, Value: 58, Quantity: 1, StatBiases: map[string]float64{"strength": 1.5}},
				},
			},
			{
				// Pre-CE-4 record: empty CraftStage, detected via StageComponent output recipe.
				ItemId:     91503,
				Name:       "Pre-CE4 Pommel",
				Value:      90,
				Quantity:   1,
				StatBiases: map[string]float64{"dexterity": 1.4},
			},
		},
	}

	got := ReconstructCraftInputs(meta)
	if len(got) != 4 {
		t.Fatalf("ReconstructCraftInputs returned %d items, want 4 (2 raw + 1 comp + 1 pre-CE4 comp)", len(got))
	}

	// Units 0 and 1: expanded raw materials with QualityFine.
	for i := range 2 {
		if got[i].ItemId != 91501 || got[i].CraftedData != nil || got[i].MaterialQuality != items.QualityFine {
			t.Errorf("raw unit[%d] = (id=%d, crafted=%v, qual=%v), want (91501, nil, QualityFine)",
				i, got[i].ItemId, got[i].CraftedData != nil, got[i].MaterialQuality)
		}
	}

	// Unit 2: crafted component preserving Name, Value, StatBiases, MakerName, CraftStage, WasSalvaged, SubInputs.
	comp := got[2]
	if comp.Spec == nil || comp.Spec.Name != "Tempered Steel Blade" || comp.Spec.Value != 140 {
		t.Errorf("reconstructed component Spec = %+v, want Name=Tempered Steel Blade Value=140", comp.Spec)
	}
	if comp.Spec.StatBiases["strength"] != 1.5 || comp.MakerName != "Voss" {
		t.Errorf("reconstructed component biases=%v maker=%q", comp.Spec.StatBiases, comp.MakerName)
	}
	if comp.CraftedData == nil || comp.CraftedData.CraftStage != StageComponent || !comp.CraftedData.WasSalvaged || len(comp.CraftedData.Inputs) != 1 {
		t.Errorf("reconstructed component CraftedData = %+v", comp.CraftedData)
	}

	// Unit 3: pre-CE-4 component reconstructed with StageComponent and StatBiases.
	oldComp := got[3]
	if oldComp.CraftedData == nil || oldComp.CraftedData.CraftStage != StageComponent {
		t.Errorf("pre-CE-4 record did not reconstruct as component: %+v", oldComp.CraftedData)
	}
	if oldComp.Spec == nil || oldComp.Spec.Value != 90 || oldComp.Spec.StatBiases["dexterity"] != 1.4 {
		t.Errorf("pre-CE-4 component Spec = %+v, want Value=90 dexterity=1.4", oldComp.Spec)
	}

	// Nil / empty meta returns nil.
	if ReconstructCraftInputs(nil) != nil || ReconstructCraftInputs(&items.CraftedMeta{}) != nil {
		t.Errorf("ReconstructCraftInputs(nil/empty) must return nil")
	}
}

func TestSalvageCraftedItem_MultiHopEndToEnd(t *testing.T) {
	// Pin deterministic winning salvage contests and 100% component recovery + 100% material retain
	// to verify the full component -> assembly -> salvage -> (reuse AND further salvage) pipeline.
	pinOutcomeBalanceForTest(t, false)
	cfg := configs.GetConfig()
	cfg.Balance.SalvageFloor = 1e-12
	cfg.Balance.CraftFailSalvageRecoveryChance = 1.0
	cfg.Balance.CraftFailComponentValueDecay = 0.75
	cfg.Balance.SalvageMaterialRetainChance = 1.0
	cfg.Balance.SalvageMaterialDowngradeChance = 0.0
	cfg.Balance.SalvageMaterialBrickChance = 0.0
	configs.SetConfigForTest(t, cfg)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91601,
		Name:         "Mithril Bar",
		Type:         items.Object,
		ComponentTag: "ce4-mithril-bar",
		Value:        100,
		StatBiases:   map[string]float64{"dexterity": 2.0},
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91602,
		Name:         "Mithril Blade",
		Type:         items.Object,
		ComponentTag: "ce4-mithril-blade",
		IsComponent:  true,
		Value:        120,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           91603,
		Name:             "Mithril Sabre",
		Type:             items.Weapon,
		Value:            150,
		DamageMultiplier: 1.0,
	})

	// Step 1: Craft Blade from Fine Mithril Bar.
	rBlade := validBaseRecipe("ce4-multihop-blade")
	rBlade.Stage = StageComponent
	rBlade.Output = RecipeOutput{ItemId: 91602, Quantity: 1}
	bar := items.New(91601)
	bar.MaterialQuality = items.QualityFine
	bladeRes, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        rBlade,
		CraftSkill:    100,
		MakerName:     "Aelric",
		CraftedRound:  10,
		ConsumedItems: []items.Item{bar},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !bladeRes.Succeeded {
		t.Fatalf("craft blade failed: err=%v", err)
	}
	blade := bladeRes.Outputs[0]

	// Step 2: Assemble Sabre from Blade.
	rSabre := validBaseRecipe("ce4-multihop-sabre")
	rSabre.Stage = StageAssembly
	rSabre.Output = RecipeOutput{ItemId: 91603, Quantity: 1}
	sabreRes, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        rSabre,
		CraftSkill:    100,
		MakerName:     "Sera",
		CraftedRound:  20,
		ConsumedItems: []items.Item{blade},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !sabreRes.Succeeded {
		t.Fatalf("craft sabre failed: err=%v", err)
	}
	sabre := sabreRes.Outputs[0]

	// Step 3: Salvage Sabre -> recover WasSalvaged Blade with decayed value & preserved provenance.
	recoveredBlades := SalvageCraftedItem(sabre, 1000, 100)
	if len(recoveredBlades) != 1 {
		t.Fatalf("expected 1 recovered blade, got %d", len(recoveredBlades))
	}
	recBlade := recoveredBlades[0]
	if recBlade.CraftedData == nil || !recBlade.CraftedData.WasSalvaged {
		t.Fatalf("recovered blade must have WasSalvaged=true")
	}
	if recBlade.MakerName != "Aelric" {
		t.Errorf("recovered blade MakerName = %q, want Aelric", recBlade.MakerName)
	}
	wantDecayed := max(int(math.Round(float64(blade.EffectiveValue())*0.75)), 1)
	if recBlade.EffectiveValue() != wantDecayed {
		t.Errorf("recovered blade value = %d, want %d", recBlade.EffectiveValue(), wantDecayed)
	}

	// Step 4a: Reuse recovered blade in a second assembly -> UsedSalvagedParts=true & biases intact.
	sabre2Res, err := CompleteCraft(CraftCompletionRequest{
		Recipe:        rSabre,
		CraftSkill:    100,
		MakerName:     "Voss",
		CraftedRound:  30,
		ConsumedItems: []items.Item{recBlade.SplitCopy()},
		ContestResult: contest.Result{Success: true, Margin: 0},
		HasContest:    true,
	})
	if err != nil || !sabre2Res.Succeeded {
		t.Fatalf("second assembly failed: err=%v", err)
	}
	if !sabre2Res.Outputs[0].CraftedData.UsedSalvagedParts {
		t.Errorf("second assembly must set UsedSalvagedParts=true")
	}
	biases := AggregateStatBiases([]items.Item{recBlade})
	if math.Abs(biases["dexterity"]-2.0) > 1e-6 {
		t.Errorf("reused salvaged blade biases = %v, want dexterity:2.0", biases)
	}

	// Step 4b: Salvage recovered blade all the way down into raw Mithril Bar.
	recoveredMats := SalvageCraftedItem(recBlade, 1000, 100)
	if len(recoveredMats) != 1 {
		t.Fatalf("expected 1 recovered raw material from blade, got %d", len(recoveredMats))
	}
	if recoveredMats[0].ItemId != 91601 || recoveredMats[0].MaterialQuality != items.QualityFine {
		t.Errorf("recovered mat = (id=%d, qual=%v), want (91601, QualityFine)",
			recoveredMats[0].ItemId, recoveredMats[0].MaterialQuality)
	}
}

func TestSalvageInputsWith_BatchDivisorConservation(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91621,
		Name:         "Iron Ingot",
		Type:         items.Object,
		ComponentTag: "ce4-batch-ingot",
		Value:        50,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       91622,
		Name:         "Chain Link",
		Type:         items.Object,
		ComponentTag: "ce4-batch-link",
		IsComponent:  true,
		Value:        30,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:           91623,
		Name:             "Chain Coif",
		Type:             items.Weapon,
		Value:            120,
		DamageMultiplier: 1.0,
	})

	t.Run("deterministic BatchDivisor=3 gates before recovery roll", func(t *testing.T) {
		consumed := []items.Item{items.New(91621), items.New(91621), items.New(91621)}
		// For each unit: first roll is batch gate (< 1/3 passes); if it passes,
		// second roll is material retain roll (< 1.0 retains).
		rolls := []float64{
			0.10, 0.0, // unit 0: passes batch gate (< 0.333...), retains
			0.34,      // unit 1: fails batch gate (>= 0.333...), skipped without consuming quality roll
			0.33, 0.0, // unit 2: passes batch gate (< 0.333...), retains
		}
		idx := 0
		got := SalvageInputsWith(consumed, SalvageInputsParams{
			UseContest:              false,
			BatchDivisor:            3,
			MaterialRetainChance:    1.0,
			MaterialDowngradeChance: 0.0,
		}, func() float64 {
			v := rolls[idx]
			idx++
			return v
		})
		if len(got) != 2 {
			t.Fatalf("got %d recovered items, want 2", len(got))
		}
		if idx != len(rolls) {
			t.Fatalf("consumed %d rolls, want %d (failed batch gate must skip quality roll)", idx, len(rolls))
		}
	})

	t.Run("SalvageCraftedItem on BatchSize=3 cannot duplicate inputs", func(t *testing.T) {
		cfg := configs.GetConfig()
		cfg.Balance.SalvageFloor = 1e-12
		cfg.Balance.SalvageMaterialRetainChance = 1.0
		cfg.Balance.SalvageMaterialDowngradeChance = 0.0
		cfg.Balance.SalvageMaterialBrickChance = 0.0
		cfg.Balance.CraftComponentFloor = 0.50
		cfg.Balance.CraftComponentCeiling100 = 1.50
		cfg.Balance.CraftComponentGain125 = 0.05
		cfg.Balance.CraftMarginGainSlope = 0.35
		cfg.Balance.CraftMarginLossSlope = 0.25
		cfg.Balance.CraftRuinBelowBaseValue = false
		configs.SetConfigForTest(t, cfg)

		rBatch := validBaseRecipe("ce4-batch-links")
		rBatch.Stage = StageComponent
		rBatch.Output = RecipeOutput{ItemId: 91622, Quantity: 3}
		res, err := CompleteCraft(CraftCompletionRequest{
			Recipe:        rBatch,
			CraftSkill:    100,
			MakerName:     "Aelric",
			CraftedRound:  10,
			ConsumedItems: []items.Item{items.New(91621), items.New(91621)},
			ContestResult: contest.Result{Success: true, Margin: 0},
			HasContest:    true,
		})
		if err != nil || !res.Succeeded || len(res.Outputs) != 3 {
			t.Fatalf("batch craft failed: err=%v succeeded=%v outputs=%d", err, res.Succeeded, len(res.Outputs))
		}

		// Salvage all 3 outputs across 400 trials (1200 individual salvages).
		// Without BatchDivisor, 100% retain + high score would return 6.0 ingots
		// per 3-link batch (3x dupe!). With BatchDivisor=3, expected return per
		// batch is 3 * (2 * 1/3) = 2.0 ingots (never exceeding input conservation).
		const trials = 400
		totalRecovered := 0
		for range trials {
			for _, out := range res.Outputs {
				totalRecovered += len(SalvageCraftedItem(out, 1000, 100))
			}
		}
		avgPerBatch := float64(totalRecovered) / float64(trials)
		if avgPerBatch > 2.3 || avgPerBatch < 1.7 {
			t.Fatalf("average recovered per 3-unit batch = %.3f, want ~2.0 (input count=2)", avgPerBatch)
		}

		// Multi-hop check: assemble a Chain Coif using one batch-crafted link,
		// reconstruct inputs, and confirm BatchSize=3 is preserved on the
		// reconstructed component so a second-hop salvage also respects it.
		rCoif := validBaseRecipe("ce4-batch-coif")
		rCoif.Stage = StageAssembly
		rCoif.Output = RecipeOutput{ItemId: 91623, Quantity: 1}
		coifRes, err := CompleteCraft(CraftCompletionRequest{
			Recipe:        rCoif,
			CraftSkill:    100,
			MakerName:     "Aelric",
			CraftedRound:  20,
			ConsumedItems: []items.Item{res.Outputs[0]},
			ContestResult: contest.Result{Success: true, Margin: 0},
			HasContest:    true,
		})
		if err != nil || !coifRes.Succeeded {
			t.Fatalf("coif craft failed: err=%v", err)
		}
		recon := ReconstructCraftInputs(coifRes.Outputs[0].CraftedData)
		if len(recon) != 1 || recon[0].CraftedData == nil || recon[0].CraftedData.BatchSize != 3 {
			t.Fatalf("reconstructed batch component lost BatchSize=3: %+v", recon)
		}
	})
}
