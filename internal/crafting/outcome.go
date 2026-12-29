package crafting

import (
	"fmt"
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
// z-score by dividing by AttackRoll.StdDev*sqrt(2) (matching internal/combat's
// contest normalization). When AttackRoll.StdDev <= 0 (e.g. a synthetic test
// result with a pre-normalized margin), Margin is returned directly.
func normalizedCraftMargin(res contest.Result) float64 {
	if res.AttackRoll.StdDev > 0 {
		return res.Margin / (res.AttackRoll.StdDev * math.Sqrt2)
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
	perUnit := int(math.Round(float64(totalRolled) / float64(outputQty)))
	if perUnit < 1 {
		perUnit = 1
	}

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

// SalvageFailedCraft recovers surviving inputs from a failed staged craft
// using the configured recovery cap, component value decay, and live RNG.
func SalvageFailedCraft(consumed []items.Item, salvageScore, salvageDiff float64) []items.Item {
	b := configs.GetBalanceConfig()
	return SalvageFailedCraftWith(
		consumed,
		salvageScore,
		salvageDiff,
		dice.Float64,
		float64(b.CraftFailSalvageRecoveryChance),
		float64(b.CraftFailComponentValueDecay),
	)
}

// SalvageFailedCraftWith is the deterministic core of SalvageFailedCraft.
//
// Each consumed input unit survives iff:
//
//	roll() < recoveryChance && (salvageScore <= 0 || RunSalvageContest(salvageScore, salvageDiff).Success)
//
// Surviving crafted components (CraftedData != nil) have Spec.Value decayed to
// max(round(prevValue * componentDecay), 1) and CraftedData.WasSalvaged set to
// true. Surviving raw materials retain their ItemId and MaterialQuality.
func SalvageFailedCraftWith(consumed []items.Item, salvageScore, salvageDiff float64, roll func() float64, recoveryChance, componentDecay float64) []items.Item {
	if len(consumed) == 0 || recoveryChance <= 0 {
		return nil
	}

	var recovered []items.Item
	for _, it := range consumed {
		if roll() >= recoveryChance {
			continue
		}
		if salvageScore > 0 && !RunSalvageContest(salvageScore, salvageDiff).Success {
			continue
		}

		copyItem := it.SplitCopy()
		if copyItem.CraftedData != nil {
			prevVal := copyItem.EffectiveValue()
			decayed := int(math.Round(float64(prevVal) * componentDecay))
			if decayed < 1 {
				decayed = 1
			}
			specCopy := copyItem.GetSpec()
			specCopy.Value = decayed
			copyItem.Spec = &specCopy
			copyItem.CraftedData.WasSalvaged = true
		}
		recovered = append(recovered, copyItem)
	}
	return recovered
}
