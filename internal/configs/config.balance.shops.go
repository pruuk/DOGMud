package configs

import (
	"fmt"
	"math"
)

const (
	// defaultSalvageMaterialRetainChance is the default probability that a
	// salvaged material keeps its current quality grade.
	defaultSalvageMaterialRetainChance = 0.50
	// defaultSalvageMaterialDowngradeChance is the default probability that a
	// salvaged material drops one quality grade (Poor bricks).
	defaultSalvageMaterialDowngradeChance = 0.25
	// defaultSalvageMaterialBrickChance is the default probability that a
	// salvaged material is ruined beyond use.
	defaultSalvageMaterialBrickChance = 0.25
	// salvageMaterialChanceSumTolerance is the floating-point tolerance when
	// validating that the three salvage material chances sum to 1.0.
	salvageMaterialChanceSumTolerance = 1e-6

	// defaultGearColorCommonMin is the default minimum effective gold value
	// for combat gear to display in standard white instead of dim gray.
	defaultGearColorCommonMin = 25
	// defaultGearColorGoodMin is the default minimum effective gold value
	// for combat gear to display in green.
	defaultGearColorGoodMin = 100
	// defaultGearColorRareMin is the default minimum effective gold value
	// for combat gear to display in cyan.
	defaultGearColorRareMin = 300
	// defaultGearColorEpicMin is the default minimum effective gold value
	// for combat gear to display in bright magenta.
	defaultGearColorEpicMin = 750
	// defaultGearColorLegendaryMin is the default minimum effective gold value
	// for combat gear to display in bright gold.
	defaultGearColorLegendaryMin = 2000
)

// ValidateSalvageMaterialChances validates the three per-material salvage
// outcome probabilities (retain, downgrade, brick). Each value must be finite
// and in [0, 1], and the three values must sum to 1.0 within floating-point
// tolerance.
func ValidateSalvageMaterialChances(retain, downgrade, brick float64) error {
	for _, v := range []float64{retain, downgrade, brick} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("salvage material chance must be finite: %v", v)
		}
		if v < 0 || v > 1.0 {
			return fmt.Errorf("salvage material chance must be in [0, 1]: %v", v)
		}
	}
	sum := retain + downgrade + brick
	if math.Abs(sum-1.0) > salvageMaterialChanceSumTolerance {
		return fmt.Errorf("salvage material chances must sum to 1.0, got %v", sum)
	}
	return nil
}

// validateShops sets defaults for shop economy, bartering, storage,
// crafting, and recipe discovery fields.
func (b *Balance) validateShops() {
	// ── SHOP ECONOMY ─────────────────────────────────────────────────────────
	if b.ShopBuyRatio <= 0 {
		b.ShopBuyRatio = 0.50
	}
	if b.ShopPriceFloor <= 0 {
		b.ShopPriceFloor = 0.75
	}
	if b.ShopPriceCeiling <= 0 {
		b.ShopPriceCeiling = 1.5
	}
	if b.ShopAbundanceThreshold <= 0 {
		b.ShopAbundanceThreshold = 3.0
	}
	if b.ShopMaterialReserve < 0 {
		b.ShopMaterialReserve = 1
	}
	if b.CrafterIngredientReservePct <= 0 {
		b.CrafterIngredientReservePct = 0.25
	}
	if b.DefaultPricingBaselineQty < 1 {
		b.DefaultPricingBaselineQty = 3
	}
	if b.ShopGoldReserveRatio <= 0 {
		b.ShopGoldReserveRatio = 0.50
	}

	// ── OVERSTOCK DECAY ──────────────────────────────────────────────────────
	if b.ShopOverstockDecayRounds <= 0 {
		b.ShopOverstockDecayRounds = 21600
	}
	if b.ShopOverstockDecayQty <= 0 {
		b.ShopOverstockDecayQty = 1
	}

	// ── BARTERING ────────────────────────────────────────────────────────────
	if b.BarterMaxDiscount <= 0 {
		b.BarterMaxDiscount = 0.15
	}
	if b.BarterMaxBonus <= 0 {
		b.BarterMaxBonus = 0.15
	}

	// ── SECONDHAND SHELF (baubles slice D) ───────────────────────────────────
	if b.ShopAffixedStockCap <= 0 {
		b.ShopAffixedStockCap = 12
	}

	// ── STORAGE FEES ─────────────────────────────────────────────────────────
	if b.StorageFeePerItem < 0 {
		b.StorageFeePerItem = 1
	}
	if b.StorageSeizureMinValue <= 0 {
		b.StorageSeizureMinValue = 250
	}

	// ── WAREHOUSES (Stage 3 ferry system) ────────────────────────────────────
	if b.WarehouseItemCap <= 0 {
		b.WarehouseItemCap = 4000000
	}
	if b.WarehouseAccrualHours <= 0 {
		b.WarehouseAccrualHours = 2
	}

	// ── CRAFTER MOBS ─────────────────────────────────────────────────────────
	if b.CrafterMaterialRestockRate < 1 {
		b.CrafterMaterialRestockRate = 200
	}
	if b.CrafterRareThreshold < 1 {
		b.CrafterRareThreshold = 3
	}
	if b.RestockCadenceTier50Hours == 0 {
		b.RestockCadenceTier50Hours = 1
	}
	if b.RestockCadenceTier40Hours == 0 {
		b.RestockCadenceTier40Hours = 2
	}
	if b.RestockCadenceTier30Hours == 0 {
		b.RestockCadenceTier30Hours = 6
	}
	if b.RestockCadenceTier20Hours == 0 {
		b.RestockCadenceTier20Hours = 24
	}
	if b.RestockCadenceTier10Days == 0 {
		b.RestockCadenceTier10Days = 5
	}
	if b.ShopRestockNarrationRounds < 0 {
		b.ShopRestockNarrationRounds = 0
	}

	// ── CRAFTING ──────────────────────────────────────────────────────────────
	if b.CraftBaseDifficulty <= 0 {
		b.CraftBaseDifficulty = 100
	}
	if b.CraftSkillMinWeight <= 0 {
		b.CraftSkillMinWeight = 5
	}
	// <=0 deliberately, NOT a -1 sentinel: 0 is not a legal shipped value for
	// either floor, because a 0 floor deletes the mercy band outright. See the
	// declarations for why uncapped salvage in particular is dangerous.
	if b.CraftFloor <= 0 {
		b.CraftFloor = 0.05
	}
	if b.SalvageFloor <= 0 {
		b.SalvageFloor = 0.15
	}
	// Both use the <=0 idiom, so an absent key self-heals to the default. That is
	// correct here: 0 is not a meaningful multiplier for either end of the band,
	// unlike knobs where 0 is a legal off-switch and needs a -1 sentinel.
	if b.MaterialTierMultiplierMin <= 0 {
		b.MaterialTierMultiplierMin = 0.95
	}
	if b.MaterialTierMultiplierMax <= 0 {
		b.MaterialTierMultiplierMax = 1.05
	}
	// An inverted band would make rarer materials EASIER, silently. Cheaper to
	// catch here than to explain from a playtest report.
	if b.MaterialTierMultiplierMax < b.MaterialTierMultiplierMin {
		b.MaterialTierMultiplierMin, b.MaterialTierMultiplierMax = 0.95, 1.05
	}
	if b.MaterialQualityPoorMult <= 0 {
		b.MaterialQualityPoorMult = 0.85
	}
	if b.MaterialQualityFineMult <= 0 {
		b.MaterialQualityFineMult = 1.15
	}
	if b.CraftComponentFloor <= 0 {
		b.CraftComponentFloor = 0.50
	}
	if b.CraftComponentCeiling100 <= 0 {
		b.CraftComponentCeiling100 = 1.50
	}
	if b.CraftComponentGain125 <= 0 {
		b.CraftComponentGain125 = 0.05
	}
	if b.CraftAssemblyFloor <= 0 {
		b.CraftAssemblyFloor = 0.75
	}
	if b.CraftAssemblyCeiling100 <= 0 {
		b.CraftAssemblyCeiling100 = 1.25
	}
	if b.CraftAssemblyGain125 <= 0 {
		b.CraftAssemblyGain125 = 0.05
	}
	if b.CraftMarginGainSlope <= 0 {
		b.CraftMarginGainSlope = 0.35
	}
	if b.CraftMarginLossSlope <= 0 {
		b.CraftMarginLossSlope = 0.25
	}
	if b.CraftFailSalvageRecoveryChance <= 0 {
		b.CraftFailSalvageRecoveryChance = 0.35
	}
	if b.CraftFailComponentValueDecay <= 0 {
		b.CraftFailComponentValueDecay = 0.75
	}
	if b.CraftMinDamageMultiplier <= 0 {
		b.CraftMinDamageMultiplier = 0.50
	}
	if b.CraftMinSpellDamageMultiplier <= 0 {
		b.CraftMinSpellDamageMultiplier = 0.50
	}
	if b.CraftMaxStatPenalty >= 0 {
		b.CraftMaxStatPenalty = -5
	}

	// ── GATHERING QUALITY & REFINING (CE-3) ──────────────────────────────────
	if !(b.GatherPoorMarginThreshold > 0) || math.IsInf(float64(b.GatherPoorMarginThreshold), 0) {
		b.GatherPoorMarginThreshold = 0.25
	}
	if !(b.GatherFineMarginThreshold > 0) || math.IsInf(float64(b.GatherFineMarginThreshold), 0) {
		b.GatherFineMarginThreshold = 0.85
	}
	if b.GatherFineMarginThreshold <= b.GatherPoorMarginThreshold {
		b.GatherPoorMarginThreshold = 0.25
		b.GatherFineMarginThreshold = 0.85
	}
	if !(b.RefineInputQualityNudge >= 0 && b.RefineInputQualityNudge <= 2.0) || math.IsInf(float64(b.RefineInputQualityNudge), 0) {
		b.RefineInputQualityNudge = 0.35
	}
	if b.RefineBaseDifficulty <= 0 {
		b.RefineBaseDifficulty = 100
	}
	if b.RefineTierDifficultyStep <= 0 {
		b.RefineTierDifficultyStep = 20
	}

	// ── ZONE-CONFIGURED GATHERING (CE-M1) ────────────────────────────────────
	if math.IsNaN(float64(b.GatherTierRarityBase)) || math.IsInf(float64(b.GatherTierRarityBase), 0) || b.GatherTierRarityBase <= 1.0 {
		b.GatherTierRarityBase = 3.0
	} else if b.GatherTierRarityBase > 20.0 {
		b.GatherTierRarityBase = 20.0
	}
	if math.IsNaN(float64(b.GatherSharedMaterialWeight)) || math.IsInf(float64(b.GatherSharedMaterialWeight), 0) || b.GatherSharedMaterialWeight <= 0 {
		b.GatherSharedMaterialWeight = 2.0
	} else if b.GatherSharedMaterialWeight > 1000.0 {
		b.GatherSharedMaterialWeight = 1000.0
	}
	if math.IsNaN(float64(b.GatherSpecificMaterialWeight)) || math.IsInf(float64(b.GatherSpecificMaterialWeight), 0) || b.GatherSpecificMaterialWeight <= 0 {
		b.GatherSpecificMaterialWeight = 1.0
	} else if b.GatherSpecificMaterialWeight > 1000.0 {
		b.GatherSpecificMaterialWeight = 1000.0
	}

	// ── SALVAGE MATERIAL OUTCOME (CE-4) ──────────────────────────────────────
	if err := ValidateSalvageMaterialChances(
		float64(b.SalvageMaterialRetainChance),
		float64(b.SalvageMaterialDowngradeChance),
		float64(b.SalvageMaterialBrickChance),
	); err != nil {
		b.SalvageMaterialRetainChance = defaultSalvageMaterialRetainChance
		b.SalvageMaterialDowngradeChance = defaultSalvageMaterialDowngradeChance
		b.SalvageMaterialBrickChance = defaultSalvageMaterialBrickChance
	}

	// ── GEAR POWER-LEVEL COLOR BANDS (CE-5) ──────────────────────────────────
	if b.GearColorCommonMin <= 0 ||
		b.GearColorGoodMin <= b.GearColorCommonMin ||
		b.GearColorRareMin <= b.GearColorGoodMin ||
		b.GearColorEpicMin <= b.GearColorRareMin ||
		b.GearColorLegendaryMin <= b.GearColorEpicMin {
		b.GearColorCommonMin = defaultGearColorCommonMin
		b.GearColorGoodMin = defaultGearColorGoodMin
		b.GearColorRareMin = defaultGearColorRareMin
		b.GearColorEpicMin = defaultGearColorEpicMin
		b.GearColorLegendaryMin = defaultGearColorLegendaryMin
	}

	// ── RECIPE DISCOVERY ─────────────────────────────────────────────────────
	if b.RecipeDiscoveryBaseChance <= 0 {
		b.RecipeDiscoveryBaseChance = 8.0
	}
	if b.RecipeDiscoveryDecayRate <= 0 {
		b.RecipeDiscoveryDecayRate = 0.1
	}

	// ── ENCHANT SALVAGE BANDS ─────────────────────────────────────────────────
	if b.EnchantSalvageBand2Min <= 0 {
		b.EnchantSalvageBand2Min = 10
	}
	if b.EnchantSalvageBand3Min <= 0 {
		b.EnchantSalvageBand3Min = 18
	}
	if b.EnchantSalvageBand4Min <= 0 {
		b.EnchantSalvageBand4Min = 28
	}
	if b.EnchantSalvageBand2SettingPct <= 0 {
		b.EnchantSalvageBand2SettingPct = 25
	}
	if b.EnchantSalvageBand3SettingPct <= 0 {
		b.EnchantSalvageBand3SettingPct = 35
	}
	if b.EnchantSalvageBand3CatalystPct <= 0 {
		b.EnchantSalvageBand3CatalystPct = 12
	}
	if b.EnchantSalvageBand4CatalystPct <= 0 {
		b.EnchantSalvageBand4CatalystPct = 40
	}
	if b.EnchantSalvageBand4SettingPct <= 0 {
		b.EnchantSalvageBand4SettingPct = 30
	}
	if b.EnchantSalvageBand4CorePct <= 0 {
		b.EnchantSalvageBand4CorePct = 8
	}

	// ── ECONOMY SCORING ───────────────────────────────────────────────────────
	if b.TtRTargetTier50Hours == 0 {
		b.TtRTargetTier50Hours = 3
	}
	if b.TtRTargetTier40Hours == 0 {
		b.TtRTargetTier40Hours = 6
	}
	if b.TtRTargetTier30Hours == 0 {
		b.TtRTargetTier30Hours = 18
	}
	if b.TtRTargetTier20Days == 0 {
		b.TtRTargetTier20Days = 3
	}
	if b.TtRTargetTier10Days == 0 {
		b.TtRTargetTier10Days = 7
	}
	if b.TtRWindowGameDays == 0 {
		b.TtRWindowGameDays = 7
	}
	if b.LogisticsStuckRounds == 0 {
		b.LogisticsStuckRounds = 3000
	}
	if b.LogisticsStuckMultiplier == 0 {
		b.LogisticsStuckMultiplier = 0.4
	}
	if b.ScoreWeightStock == 0 {
		b.ScoreWeightStock = 0.40
	}
	if b.ScoreWeightInput == 0 {
		b.ScoreWeightInput = 0.30
	}
	if b.ScoreWeightThroughput == 0 {
		b.ScoreWeightThroughput = 0.20
	}
	if b.ScoreWeightShopGold == 0 {
		b.ScoreWeightShopGold = 0.10
	}
}
