package crafting

import (
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// CalcSalvageRounds determines how many rounds a salvage attempt takes
// based on the total gold value of ingredients.
func CalcSalvageRounds(totalGoldValue int, goldPerRound int, maxRounds int) int {
	if goldPerRound < 1 {
		goldPerRound = 10
	}
	rounds := min(max(totalGoldValue/goldPerRound, 1), maxRounds)
	return rounds
}

// RollSalvageReturns contests each unit of each ingredient independently and
// returns the items recovered.
//
// U10b-1b: every unit is a salvage CONTEST of score against difficulty, where
// the difficulty is the item's own CRAFT difficulty -- as hard to unmake as it
// was to make (owner, 2026-08-26). It replaces a flat per-unit percentage off a
// sqrt curve.
//
// 🔴 The curve is REPLACED, not approximated. Spec 5.1.1.4 records that a blind
// review proved NO single difficulty reproduces it: matching today's rate needs
// 123 at skill 0, ~172 at skill 15 and ~199 at skill 25, because a contest is a
// normal CDF of a ratio and saturates earlier than 0.15 + 0.70*sqrt(s/50). The
// shapes cannot be reconciled, so deriving difficulty from the recipe stops
// trying.
func RollSalvageReturns(ingredients []RecipeIngredient, score, difficulty float64) []RecipeIngredient {
	return RollSalvageReturnsForOutput(ingredients, score, difficulty, 1)
}

// RollSalvageReturnsForOutput contests each unit of each ingredient
// independently and returns the items recovered. When outputQty > 1 (a
// multi-output legacy recipe such as 2x Iron Ingot -> 3x Chain Link), each
// ingredient unit is gated by 1/outputQty before the salvage contest so
// salvaging one unit from a multi-output recipe cannot duplicate inputs.
func RollSalvageReturnsForOutput(ingredients []RecipeIngredient, score, difficulty float64, outputQty int) []RecipeIngredient {
	var recovered []RecipeIngredient
	for _, ing := range ingredients {
		qty := 0
		for i := 0; i < ing.Quantity; i++ {
			if outputQty > 1 && dice.Float64() >= 1.0/float64(outputQty) {
				continue
			}
			if RunSalvageContest(score, difficulty).Success {
				qty++
			}
		}
		if qty > 0 {
			recovered = append(recovered, RecipeIngredient{
				ItemTag:  ing.ItemTag,
				Quantity: qty,
			})
		}
	}
	return recovered
}

// SalvageRecoveredUnit holds one recovered salvage return unit along with the
// normalized contest margin of the salvage roll that recovered it.
type SalvageRecoveredUnit struct {
	ItemTag    string
	NormMargin float64
}

// RollSalvageReturnsWithMargins contests each unit of returns independently via
// RunSalvageContest and returns one SalvageRecoveredUnit per winning unit with
// its normalized contest margin.
func RollSalvageReturnsWithMargins(returns []items.SalvageReturn, score, difficulty float64) []SalvageRecoveredUnit {
	var recovered []SalvageRecoveredUnit
	for _, ret := range returns {
		for range ret.Quantity {
			res := RunSalvageContest(score, difficulty)
			if res.Success {
				recovered = append(recovered, SalvageRecoveredUnit{
					ItemTag:    ret.ItemTag,
					NormMargin: NormalizeContestMargin(res),
				})
			}
		}
	}
	return recovered
}

// RollSalvageReturnsFromSpec contests salvage returns for tagged items (items
// with SalvageReturns on their ItemSpec).
//
// ⚠️ UNREACHABLE TODAY: zero items in _datafiles/world/dogmud/items/ carry
// salvage_returns, so only crafted items are salvageable. Converted for
// consistency, deliberately not tuned.
func RollSalvageReturnsFromSpec(returns []items.SalvageReturn, score, difficulty float64) []RecipeIngredient {
	units := RollSalvageReturnsWithMargins(returns, score, difficulty)
	if len(units) == 0 {
		return nil
	}
	var recovered []RecipeIngredient
	for _, u := range units {
		if n := len(recovered); n > 0 && recovered[n-1].ItemTag == u.ItemTag {
			recovered[n-1].Quantity++
			continue
		}
		recovered = append(recovered, RecipeIngredient{
			ItemTag:  u.ItemTag,
			Quantity: 1,
		})
	}
	return recovered
}

// CalcIngredientGoldValue sums the gold value of all ingredients in a recipe
// by looking up each component tag's item value.
func CalcIngredientGoldValue(ingredients []RecipeIngredient) int {
	total := 0
	for _, ing := range ingredients {
		if spec := items.FindSpecByComponentTag(ing.ItemTag); spec != nil {
			total += spec.Value * ing.Quantity
		}
	}
	return total
}

// CalcSalvageReturnGoldValue sums the gold value of salvage returns from
// tagged items.
func CalcSalvageReturnGoldValue(returns []items.SalvageReturn) int {
	total := 0
	for _, ret := range returns {
		if spec := items.FindSpecByComponentTag(ret.ItemTag); spec != nil {
			total += spec.Value * ret.Quantity
		}
	}
	return total
}

// CalcItemsGoldValue sums the live EffectiveValue of a slice of item instances.
func CalcItemsGoldValue(list []items.Item) int {
	total := 0
	for _, it := range list {
		total += it.EffectiveValue()
	}
	return total
}

// IsSalvageableCraftedItem reports whether it carries staged crafted
// provenance with recorded inputs that can be decomposed by the unified
// salvage core.
func IsSalvageableCraftedItem(it items.Item) bool {
	return it.CraftedData != nil && len(it.CraftedData.Inputs) > 0
}

// maxCraftInputMaterialTier recursively finds the highest MaterialTier among
// recorded inputs and their nested SubInputs.
func maxCraftInputMaterialTier(records []items.CraftInputRecord) int {
	best := 0
	for _, rec := range records {
		if spec := items.GetItemSpec(rec.ItemId); spec != nil && spec.MaterialTier > best {
			best = spec.MaterialTier
		}
		if len(rec.SubInputs) > 0 {
			if sub := maxCraftInputMaterialTier(rec.SubInputs); sub > best {
				best = sub
			}
		}
	}
	return best
}

// SalvageDifficultyForItem resolves the salvage contest difficulty for it. For
// staged crafted items with recorded inputs, it uses the highest MaterialTier
// found recursively across CraftedData.Inputs and SubInputs so salvage
// difficulty matches craft difficulty. For legacy items without CraftedData it
// uses the neutral 1.0 tier multiplier. Falls back to FallbackSalvageDifficulty
// when no recipe produces the item.
func SalvageDifficultyForItem(it items.Item) float64 {
	mult := 1.0
	if it.CraftedData != nil && len(it.CraftedData.Inputs) > 0 {
		mult = items.MaterialTierMultiplier(maxCraftInputMaterialTier(it.CraftedData.Inputs))
	}
	if diff, ok := SalvageDifficulty(it.ItemId, mult); ok {
		return diff
	}
	return FallbackSalvageDifficulty()
}

// SalvageTotalGoldValue returns the gold value used to compute salvage round
// duration: 1 for a spoiled potion, max(it.EffectiveValue(), 1) for a staged
// crafted item, or the legacy recipe / SalvageReturns gold sum.
func SalvageTotalGoldValue(it items.Item, isSpoiledPotion bool) int {
	if isSpoiledPotion {
		return 1
	}
	if IsSalvageableCraftedItem(it) {
		return max(it.EffectiveValue(), 1)
	}
	spec := it.GetSpec()
	if recipe := GetRecipeByOutputItemId(spec.ItemId); recipe != nil {
		return CalcIngredientGoldValue(recipe.Ingredients)
	}
	if len(spec.SalvageReturns) > 0 {
		return CalcSalvageReturnGoldValue(spec.SalvageReturns)
	}
	return 0
}
