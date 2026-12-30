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

func TestSalvageFailedCraft(t *testing.T) {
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
	})

	makeConsumed := func() []items.Item {
		comp := items.New(91401)
		specCopy := comp.GetSpec()
		specCopy.Value = 200
		comp.Spec = &specCopy
		comp.CraftedData = &items.CraftedMeta{
			CraftStage:     StageComponent,
			RollMultiplier: 1.25,
			BatchSize:      1,
		}

		raw := items.New(91402)
		raw.MaterialQuality = items.QualityFine
		return []items.Item{comp, raw}
	}

	t.Run("recovers components with value decay and WasSalvaged=true, and raw mats with MaterialQuality intact", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		consumed := makeConsumed()

		// roll always 0.0 < 0.35 and salvageScore <= 0 bypasses salvage contest.
		recovered := SalvageFailedCraftWith(consumed, 0, 100, func() float64 { return 0.0 }, 0.35, 0.75)
		if len(recovered) != 2 {
			t.Fatalf("recovered %d items, want 2", len(recovered))
		}

		recComp := recovered[0]
		if recComp.Spec == nil || recComp.Spec.Value != 150 {
			t.Errorf("recovered component Spec.Value = %v, want 150 (round(200 * 0.75))", recComp.Spec)
		}
		if recComp.CraftedData == nil || !recComp.CraftedData.WasSalvaged {
			t.Errorf("recovered component CraftedData.WasSalvaged = false, want true")
		}
		// Original consumed item must not be mutated.
		if consumed[0].Spec.Value != 200 || consumed[0].CraftedData.WasSalvaged {
			t.Errorf("SalvageFailedCraftWith mutated original consumed component")
		}

		recRaw := recovered[1]
		if recRaw.ItemId != 91402 || recRaw.MaterialQuality != items.QualityFine {
			t.Errorf("recovered raw mat = (ItemId=%d, Quality=%v), want (91402, QualityFine)",
				recRaw.ItemId, recRaw.MaterialQuality)
		}
	})

	t.Run("component value decay clamps to minimum 1", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		comp := items.New(91401)
		specCopy := comp.GetSpec()
		specCopy.Value = 1
		comp.Spec = &specCopy
		comp.CraftedData = &items.CraftedMeta{CraftStage: StageComponent, BatchSize: 1}

		recovered := SalvageFailedCraftWith([]items.Item{comp}, 0, 100, func() float64 { return 0.0 }, 0.35, 0.10)
		if len(recovered) != 1 {
			t.Fatalf("recovered %d items, want 1", len(recovered))
		}
		if recovered[0].Spec.Value != 1 {
			t.Errorf("recovered component Spec.Value = %d, want clamped min 1", recovered[0].Spec.Value)
		}
	})

	t.Run("zero recovery chance yields zero items", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		recovered := SalvageFailedCraftWith(makeConsumed(), 0, 100, func() float64 { return 0.0 }, 0.0, 0.75)
		if len(recovered) != 0 {
			t.Errorf("recovered %d items with 0 recovery chance, want 0", len(recovered))
		}
	})

	t.Run("roll >= recovery chance yields zero items", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		recovered := SalvageFailedCraftWith(makeConsumed(), 0, 100, func() float64 { return 0.35 }, 0.35, 0.75)
		if len(recovered) != 0 {
			t.Errorf("recovered %d items when roll == recoveryChance, want 0", len(recovered))
		}
	})

	t.Run("salvage contest gates survival when salvageScore > 0", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		// Run 200 trials with roll=0.0 (< 0.35) comparing high vs low salvageScore.
		const trials = 200
		highWins, lowWins := 0, 0
		for range trials {
			raw := []items.Item{items.New(91402)}
			highWins += len(SalvageFailedCraftWith(raw, 1000, 100, func() float64 { return 0.0 }, 0.35, 0.75))
			lowWins += len(SalvageFailedCraftWith(raw, 10, 1000, func() float64 { return 0.0 }, 0.35, 0.75))
		}
		if highWins <= lowWins {
			t.Errorf("expected high salvageScore wins (%d) > low salvageScore wins (%d)", highWins, lowWins)
		}
		// With SalvageFloor=0.15, highWins should be around 85% (~170) and lowWins around 15% (~30).
		if highWins < 130 || lowWins > 70 {
			t.Errorf("unexpected contest distribution: highWins=%d, lowWins=%d out of %d", highWins, lowWins, trials)
		}
	})

	t.Run("live SalvageFailedCraft wrapper executes cleanly", func(t *testing.T) {
		pinOutcomeBalanceForTest(t, false)
		_ = SalvageFailedCraft(makeConsumed(), 0, 100)
	})
}
