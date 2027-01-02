package shops

import (
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// CraftDecision describes what a crafter NPC should do on its next tick.
type CraftDecision struct {
	Action   string  // "craft", "salvage", or "" (nothing to do)
	RecipeId string  // Recipe to craft (if Action == "craft")
	ItemId   int     // Item to salvage (if Action == "salvage")
	Profit   float64 // Expected profit margin (sell value − material cost)
	ForSelf  bool    // Crafting for a self-gear upgrade
}

// MaterialCost computes the opportunity cost of consuming all ingredients
// for recipe. Each ingredient is resolved via ResolveRecipeIngredients
// (ReserveFixed, 0) across Stock and AffixedStock and valued at its resolved
// UnitPrice. Returns 0 if shopInv or recipe is nil or unresolvable.
func MaterialCost(recipe *crafting.RecipeSpec, shopInv *ShopInventory, cfg PricingConfig) float64 {
	return MaterialCostForCrafter(recipe, shopInv, cfg, "")
}

// MaterialCostForCrafter is MaterialCost scoped to crafterName for
// RequireOwnComponents recipes.
func MaterialCostForCrafter(recipe *crafting.RecipeSpec, shopInv *ShopInventory, cfg PricingConfig, crafterName string) float64 {
	picks, ok := ResolveRecipeIngredients(recipe, shopInv, cfg, ReserveFixed, 0, crafterName)
	if !ok {
		return 0
	}
	return sumPickCost(picks)
}

// sumPickCost returns the total gold opportunity cost across a resolved set of
// shop ingredient picks.
func sumPickCost(picks []ShopIngredientPick) float64 {
	total := 0.0
	for _, p := range picks {
		total += float64(p.UnitPrice)
	}
	return total
}

// ProductValue computes what the output item of recipe is worth at current
// stock levels, normalized via PricingBaseline — the same baseline the player
// pays. Returns 0 if shopInv is nil or no output item is defined.
func ProductValue(recipe *crafting.RecipeSpec, shopInv *ShopInventory, cfg PricingConfig) float64 {
	if shopInv == nil || recipe == nil || recipe.Output.ItemId <= 0 {
		return 0
	}
	spec := items.GetItemSpec(recipe.Output.ItemId)
	if spec == nil {
		return 0
	}
	entry := shopInv.GetStock(recipe.Output.ItemId)
	current := 0
	if entry != nil {
		current = entry.Current
	}
	price := CalcSellPrice(spec.Value, current, PricingBaseline(entry, cfg), cfg)
	return float64(price) * float64(recipe.Output.Quantity)
}

// HasMaterialsWithReserve returns true if shopInv contains all ingredients
// for recipe while keeping at least reserve units of each Stock ingredient in
// stock (explicitly honoring reserve == 0; AffixedStock uses reserve 0).
func HasMaterialsWithReserve(recipe *crafting.RecipeSpec, shopInv *ShopInventory, reserve int) bool {
	_, ok := ResolveRecipeIngredients(recipe, shopInv, PricingConfigFromBalance(), ReserveFixed, float64(reserve), "")
	return ok
}

// HasMaterialsWithReservePct returns true if shopInv contains all ingredients
// for recipe while keeping a per-ingredient Stock reserve floor of
// max(1, int(MaxStock * reservePct)) units (AffixedStock uses reserve 0).
// This prevents the crafter from draining its own supply to a level where
// players cannot buy.
func HasMaterialsWithReservePct(recipe *crafting.RecipeSpec, shopInv *ShopInventory, reservePct float64) bool {
	return HasMaterialsWithReservePctForCrafter(recipe, shopInv, reservePct, "")
}

// HasMaterialsWithReservePctForCrafter is HasMaterialsWithReservePct scoped to
// crafterName for RequireOwnComponents recipes.
func HasMaterialsWithReservePctForCrafter(recipe *crafting.RecipeSpec, shopInv *ShopInventory, reservePct float64, crafterName string) bool {
	_, ok := ResolveRecipeIngredients(recipe, shopInv, PricingConfigFromBalance(), ReservePercent, reservePct, crafterName)
	return ok
}

// EvaluateCraftOptions scores all profitable craft recipes and returns the
// most profitable one. Returns nil if no recipe is worth crafting.
//
// A recipe is skipped if:
//   - Output item is at max_stock (counting AffixedStock for staged recipes)
//     or at ShopAffixedStockCap for non-legacy staged recipes
//   - Materials are insufficient (respecting reservePct floor on Stock, 0 on AffixedStock)
//   - Product value does not exceed material cost (not profitable)
//
// reservePct is the fraction of each ingredient's MaxStock to keep in
// reserve. The per-ingredient reserve is max(1, int(MaxStock * reservePct)).
func EvaluateCraftOptions(recipes []string, shopInv *ShopInventory, cfg PricingConfig, reservePct float64) *CraftDecision {
	return EvaluateCraftOptionsForCrafter(recipes, shopInv, cfg, reservePct, "")
}

// EvaluateCraftOptionsForCrafter is EvaluateCraftOptions scoped to crafterName
// for RequireOwnComponents recipes.
func EvaluateCraftOptionsForCrafter(recipes []string, shopInv *ShopInventory, cfg PricingConfig, reservePct float64, crafterName string) *CraftDecision {
	if shopInv == nil {
		return nil
	}

	affixedCap := int(configs.GetBalanceConfig().ShopAffixedStockCap)
	var best *CraftDecision
	for _, recipeId := range recipes {
		recipe := crafting.GetRecipe(recipeId)
		if recipe == nil || recipe.Output.ItemId <= 0 {
			continue
		}

		// Skip enchanting recipes — they don't have normal output items
		if crafting.IsEnchantingRecipe(recipe) {
			continue
		}

		// Skip if output is already at max stock (counting AffixedStock,
		// matching pickSelfGearRecipe) or at ShopAffixedStockCap for staged
		// recipes.
		affixedCount := 0
		for _, a := range shopInv.AffixedStock {
			if a.Item.ItemId == recipe.Output.ItemId {
				affixedCount++
			}
		}
		if entry := shopInv.GetStock(recipe.Output.ItemId); entry != nil && entry.Current+affixedCount >= entry.MaxStock {
			continue
		}
		if recipe.Stage != crafting.StageLegacy && affixedCap > 0 && affixedCount >= affixedCap {
			continue
		}

		// Resolve exact picks under ReservePercent so profitability is priced
		// on the exact materials the crafter will consume.
		picks, ok := ResolveRecipeIngredients(recipe, shopInv, cfg, ReservePercent, reservePct, crafterName)
		if !ok {
			continue
		}

		// Compute profit
		cost := sumPickCost(picks)
		value := ProductValue(recipe, shopInv, cfg)
		profit := value - cost
		if profit <= 0 {
			continue
		}

		if best == nil || profit > best.Profit {
			best = &CraftDecision{
				Action:   "craft",
				RecipeId: recipeId,
				Profit:   profit,
			}
		}
	}
	return best
}

// EvaluateSalvageOptions finds the most profitable item to break down in
// shopInv. Only items with Current > 1 (keep at least one) and
// RestockQty == 0 (crafted-only goods) are candidates. The item must have
// SalvageReturns defined on its spec.
// Returns nil if no profitable salvage opportunity exists.
func EvaluateSalvageOptions(shopInv *ShopInventory, cfg PricingConfig) *CraftDecision {
	if shopInv == nil {
		return nil
	}

	var best *CraftDecision
	for _, entry := range shopInv.Stock {
		// Must have surplus and be NPC-crafted only
		if entry.Current <= 1 || entry.RestockQty != 0 {
			continue
		}

		spec := items.GetItemSpec(entry.ItemId)
		if spec == nil || len(spec.SalvageReturns) == 0 {
			continue
		}

		// Value of the item being broken down (at current stock with one extra)
		itemPrice := float64(CalcSellPrice(spec.Value, entry.Current, PricingBaseline(&entry, cfg), cfg))

		// Value of materials recovered
		returnValue := 0.0
		for _, ret := range spec.SalvageReturns {
			// ⚠️ Still the map-order resolver, and deliberately so: this values a
			// salvage RETURN, which is not scoped to any shop's stock, so
			// FindStockedIngredient has nothing to resolve against. It can
			// therefore still price a tag inconsistently between calls when the
			// tag is shared. Lower stakes than the stock path (it moves a
			// decision heuristic, not an inventory), but it is the same latent
			// hazard and is recorded rather than assumed harmless.
			matSpec := items.FindSpecByComponentTag(ret.ItemTag)
			if matSpec == nil {
				continue
			}
			matEntry := shopInv.GetStock(matSpec.ItemId)
			matCurrent := 0
			if matEntry != nil {
				matCurrent = matEntry.Current
			}
			matPrice := CalcSellPrice(matSpec.Value, matCurrent, PricingBaseline(matEntry, cfg), cfg)
			returnValue += float64(matPrice) * float64(ret.Quantity)
		}

		profit := returnValue - itemPrice
		if profit <= 0 {
			continue
		}

		if best == nil || profit > best.Profit {
			best = &CraftDecision{
				Action: "salvage",
				ItemId: entry.ItemId,
				Profit: profit,
			}
		}
	}
	return best
}
