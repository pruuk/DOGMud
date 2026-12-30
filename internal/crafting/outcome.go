package crafting

import (
	"fmt"
	"maps"
	"math"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// CraftOutcome holds the resolved multiplier, gold values, bounds, and failure
// verdict for a staged craft attempt.
type CraftOutcome struct {
	Multiplier   float64
	TotalValue   int
	PerUnitValue int
	Floor        float64
	Ceiling      float64
	Failed       bool
	RuinedByBase bool
}

// SkillCeiling returns the maximum crafting multiplier attainable at the given
// skill level.
//
// Below skill 100 it ramps smoothly from 1.0 to at100. At skill 100 it equals
// at100 exactly. Above skill 100 it approaches the hard asymptote
// at100*(1 + 2*gain125) such that skill 125 lands at exactly at100*(1 + gain125).
func SkillCeiling(skill int, at100, gain125 float64) float64 {
	if skill < 0 {
		skill = 0
	}
	if at100 <= 1.0 {
		return 1.0
	}
	if skill < 100 {
		return 1.0 + (at100-1.0)*(float64(skill)/100.0)
	}
	above := float64(skill - 100)
	return at100 * (1.0 + 2.0*gain125*(1.0-1.0/(1.0+above/25.0)))
}

// MultiplierFromMargin maps a normalized contest margin (z-score centered at
// 0.0 for break-even) onto an unclamped crafting multiplier curve.
//
// For margin >= 0 the multiplier rises smoothly from 1.0 toward ceiling.
// For margin < 0 the multiplier decays smoothly from 1.0 toward 0.0 so poor
// rolls genuinely fall below the stage floor and trigger failure.
func MultiplierFromMargin(margin float64, ceiling, gainSlope, lossSlope float64) float64 {
	if margin >= 0 {
		if ceiling <= 1.0 || gainSlope <= 0 {
			return 1.0
		}
		return 1.0 + (ceiling-1.0)*(1.0-math.Exp(-gainSlope*margin))
	}
	if lossSlope <= 0 {
		return 1.0
	}
	return math.Exp(lossSlope * margin)
}

// normalizedCraftMargin converts contest.Result.Margin into a scale-free
// z-score via NormalizeContestMargin. When AttackRoll.StdDev <= 0 (e.g. a
// synthetic test result with a pre-normalized margin), Margin is returned
// directly.
func normalizedCraftMargin(res contest.Result) float64 {
	if res.AttackRoll.StdDev > 0 {
		return NormalizeContestMargin(res)
	}
	return res.Margin
}

// ResolveCraftOutcome maps a crafting contest result onto the stage's
// multiplier curve, divides total rolled value across outputQty, and evaluates
// failure against the stage floor and CraftRuinBelowBaseValue policy.
func ResolveCraftOutcome(stage string, skill int, contestResult contest.Result, totalInputValue, baseOutputValue, outputQty int) CraftOutcome {
	b := configs.GetBalanceConfig()

	var floor, at100, gain125 float64
	switch stage {
	case StageAssembly, StageCapstone:
		floor = float64(b.CraftAssemblyFloor)
		at100 = float64(b.CraftAssemblyCeiling100)
		gain125 = float64(b.CraftAssemblyGain125)
	default:
		floor = float64(b.CraftComponentFloor)
		at100 = float64(b.CraftComponentCeiling100)
		gain125 = float64(b.CraftComponentGain125)
	}

	ceiling := SkillCeiling(skill, at100, gain125)
	z := normalizedCraftMargin(contestResult)
	mult := MultiplierFromMargin(z, ceiling, float64(b.CraftMarginGainSlope), float64(b.CraftMarginLossSlope))

	if outputQty < 1 {
		outputQty = 1
	}

	totalRolled := int(math.Round(float64(totalInputValue) * mult))
	perUnit := max(int(math.Round(float64(totalRolled)/float64(outputQty))), 1)

	failed := mult < floor
	ruinedByBase := false
	if !failed && bool(b.CraftRuinBelowBaseValue) && baseOutputValue > 0 && perUnit < baseOutputValue {
		failed = true
		ruinedByBase = true
	}

	return CraftOutcome{
		Multiplier:   mult,
		TotalValue:   totalRolled,
		PerUnitValue: perUnit,
		Floor:        floor,
		Ceiling:      ceiling,
		Failed:       failed,
		RuinedByBase: ruinedByBase,
	}
}

// ValidateConsumedUniqueMaterials rejects any consumed ingredient slice
// containing more than one unit of the same Unique-tier (MaterialTier == 6)
// item ID.
func ValidateConsumedUniqueMaterials(consumed []items.Item) error {
	seen := make(map[int]bool)
	for _, it := range consumed {
		spec := it.GetSpec()
		if spec.MaterialTier != items.MaterialTierUnique {
			continue
		}
		if seen[it.ItemId] {
			return fmt.Errorf("duplicate unique-tier material %q (item %d): at most 1 unit allowed per craft",
				spec.Name, it.ItemId)
		}
		seen[it.ItemId] = true
	}
	return nil
}

// SalvageInputsParams configures the unified salvage core SalvageInputsWith.
// The material brick probability is the implicit complement
// (1 - MaterialRetainChance - MaterialDowngradeChance), validated at config load.
// BatchDivisor scales per-unit recovery probability by 1/BatchDivisor when
// salvaging one item from a multi-output staged batch (values <= 1 are treated
// as 1 so single-unit crafts and failed-craft auto-salvage are unaffected).
type SalvageInputsParams struct {
	SalvageScore            float64
	SalvageDiff             float64
	UseContest              bool
	BatchDivisor            int
	ComponentRecoveryChance float64
	ComponentValueDecay     float64
	MaterialRetainChance    float64
	MaterialDowngradeChance float64
}

// SalvageInputsWith is the single deterministic salvage core shared by both
// failed-craft auto-salvage and manual salvaging of staged crafted items.
//
// For each consumed input unit:
//  0. When params.BatchDivisor > 1, the unit must pass
//     roll() < 1.0/float64(params.BatchDivisor) so salvaging one output from a
//     batch of N cannot duplicate inputs in expectation or exceed single-unit
//     conservation.
//  1. When params.UseContest is true, the unit must win
//     RunSalvageContest(params.SalvageScore, params.SalvageDiff) regardless of
//     whether SalvageScore is 0.
//  2. Branch A (CraftedData != nil, crafted component): must also pass
//     roll() < params.ComponentRecoveryChance; surviving components receive a
//     cloned Spec with Value = max(round(EffectiveValue * ComponentValueDecay), 1)
//     and CraftedData.WasSalvaged = true.
//  3. Branch B (CraftedData == nil, raw/refined material): rolls qRoll := roll()
//     against (MaterialRetainChance, MaterialDowngradeChance, complement brick)
//     with no ComponentRecoveryChance cap; downgrading QualityPoor bricks it.
func SalvageInputsWith(consumed []items.Item, params SalvageInputsParams, roll func() float64) []items.Item {
	if len(consumed) == 0 {
		return nil
	}

	batchDiv := max(params.BatchDivisor, 1)
	var recovered []items.Item
	for _, it := range consumed {
		if batchDiv > 1 && roll() >= 1.0/float64(batchDiv) {
			continue
		}
		if params.UseContest && !RunSalvageContest(params.SalvageScore, params.SalvageDiff).Success {
			continue
		}

		if it.CraftedData != nil {
			if params.ComponentRecoveryChance <= 0 || roll() >= params.ComponentRecoveryChance {
				continue
			}
			copyItem := it.SplitCopy()
			prevVal := copyItem.EffectiveValue()
			decayed := max(int(math.Round(float64(prevVal)*params.ComponentValueDecay)), 1)
			specCopy := copyItem.GetSpec()
			specCopy.Value = decayed
			if specCopy.StatBiases != nil {
				specCopy.StatBiases = maps.Clone(specCopy.StatBiases)
			}
			copyItem.Spec = &specCopy
			copyItem.CraftedData.WasSalvaged = true
			recovered = append(recovered, copyItem)
			continue
		}

		qRoll := roll()
		if qRoll < params.MaterialRetainChance {
			recovered = append(recovered, it.SplitCopy())
			continue
		}
		if qRoll < params.MaterialRetainChance+params.MaterialDowngradeChance {
			switch it.MaterialQuality {
			case items.QualityFine:
				copyItem := it.SplitCopy()
				copyItem.MaterialQuality = items.QualityStandard
				recovered = append(recovered, copyItem)
			case items.QualityStandard:
				copyItem := it.SplitCopy()
				copyItem.MaterialQuality = items.QualityPoor
				recovered = append(recovered, copyItem)
			default:
				// QualityPoor cannot downgrade further and bricks.
			}
		}
	}
	return recovered
}

// SalvageInputs runs the unified salvage core against live balance config and
// live RNG, enforcing RunSalvageContest on every consumed unit.
func SalvageInputs(consumed []items.Item, salvageScore, salvageDiff float64) []items.Item {
	b := configs.GetBalanceConfig()
	return SalvageInputsWith(consumed, SalvageInputsParams{
		SalvageScore:            salvageScore,
		SalvageDiff:             salvageDiff,
		UseContest:              true,
		ComponentRecoveryChance: float64(b.CraftFailSalvageRecoveryChance),
		ComponentValueDecay:     float64(b.CraftFailComponentValueDecay),
		MaterialRetainChance:    float64(b.SalvageMaterialRetainChance),
		MaterialDowngradeChance: float64(b.SalvageMaterialDowngradeChance),
	}, dice.Float64)
}

// SalvageFailedCraft recovers surviving inputs from a failed staged craft by
// delegating directly to the unified SalvageInputs core.
func SalvageFailedCraft(consumed []items.Item, salvageScore, salvageDiff float64) []items.Item {
	return SalvageInputs(consumed, salvageScore, salvageDiff)
}

// ReconstructCraftInputs converts recorded CraftedMeta.Inputs back into
// concrete items.Item units (expanding max(Quantity, 1) per record) suitable
// for feeding into SalvageInputs. Pre-CE-4 records with an empty CraftStage
// are still recognized as crafted components when WasSalvaged is set,
// SubInputs is non-empty, or the item's output recipe has StageComponent.
func ReconstructCraftInputs(meta *items.CraftedMeta) []items.Item {
	if meta == nil || len(meta.Inputs) == 0 {
		return nil
	}

	var out []items.Item
	for _, rec := range meta.Inputs {
		qty := max(rec.Quantity, 1)
		stage := rec.CraftStage
		isComponent := stage != ""
		if !isComponent {
			if rec.WasSalvaged || len(rec.SubInputs) > 0 {
				isComponent = true
				stage = StageComponent
			} else if r := GetRecipeByOutputItemId(rec.ItemId); r != nil && r.Stage == StageComponent {
				isComponent = true
				stage = StageComponent
			}
		}

		for range qty {
			it := items.New(rec.ItemId)
			if isComponent {
				specCopy := it.GetSpec()
				specCopy.Value = max(rec.Value, 1)
				if rec.Name != "" {
					specCopy.Name = rec.Name
				}
				if len(rec.StatBiases) > 0 {
					specCopy.StatBiases = maps.Clone(rec.StatBiases)
				}
				it.Spec = &specCopy
				it.MakerName = rec.MakerName
				it.CraftedData = &items.CraftedMeta{
					CraftStage:  stage,
					BatchSize:   rec.BatchSize,
					WasSalvaged: rec.WasSalvaged,
					Inputs:      items.CloneCraftInputRecords(rec.SubInputs, items.MaxCraftInputDepth),
				}
			} else {
				it.MaterialQuality = rec.Quality
			}
			out = append(out, it)
		}
	}
	return out
}

// SalvageCraftedItem decomposes a staged crafted item into its recorded inputs
// via ReconstructCraftInputs and runs them through the unified SalvageInputsWith
// core, dividing per-unit recovery odds by max(target.CraftedData.BatchSize, 1)
// so multi-output staged crafts preserve input conservation.
func SalvageCraftedItem(target items.Item, salvageScore, salvageDiff float64) []items.Item {
	if target.CraftedData == nil || len(target.CraftedData.Inputs) == 0 {
		return nil
	}
	b := configs.GetBalanceConfig()
	return SalvageInputsWith(ReconstructCraftInputs(target.CraftedData), SalvageInputsParams{
		SalvageScore:            salvageScore,
		SalvageDiff:             salvageDiff,
		UseContest:              true,
		BatchDivisor:            max(target.CraftedData.BatchSize, 1),
		ComponentRecoveryChance: float64(b.CraftFailSalvageRecoveryChance),
		ComponentValueDecay:     float64(b.CraftFailComponentValueDecay),
		MaterialRetainChance:    float64(b.SalvageMaterialRetainChance),
		MaterialDowngradeChance: float64(b.SalvageMaterialDowngradeChance),
	}, dice.Float64)
}
