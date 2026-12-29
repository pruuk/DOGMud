package items

import (
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/util"
)

const (
	// defaultMinDamageMultiplier is the fallback lower clamp for weapon
	// DamageMultiplier during negative value-budget subtraction.
	defaultMinDamageMultiplier = 0.50
	// defaultMinSpellDamageMultiplier is the fallback lower clamp for caster
	// SpellDamageMultiplier during negative value-budget subtraction.
	defaultMinSpellDamageMultiplier = 0.50
	// defaultMaxStatPenalty is the fallback lower clamp for any StatMods entry
	// during negative value-budget subtraction.
	defaultMaxStatPenalty = -5
)

// ValueStatOptions configures stat-budget rolling in ApplyValueStats.
// Unset clamp fields fall back to safe defaults (0.50 for damage multipliers,
// -5 for per-stat penalties).
type ValueStatOptions struct {
	Scalar                   float64
	StatBiases               map[string]float64
	MinDamageMultiplier      float64 // defaults to 0.50 if <= 0
	MinSpellDamageMultiplier float64 // defaults to 0.50 if <= 0
	MaxStatPenalty           int     // defaults to -5 if >= 0
}

// BonusCategory controls which item types a bonus applies to.
type BonusCategory string

const (
	CategoryAny          BonusCategory = "any"
	CategoryArmor        BonusCategory = "armor"
	CategoryWeapon       BonusCategory = "weapon"        // non-caster weapons
	CategoryWeaponCaster BonusCategory = "weapon_caster" // wand/sceptre/staff
)

// BonusType describes a single affix option with its budget cost.
type BonusType struct {
	Name     string
	Cost     int
	Category BonusCategory
}

// allBonusTypes is the master table of every affix the engine can roll.
var allBonusTypes = []BonusType{
	// Weapon affixes
	{Name: "damage_mult_both", Cost: 12, Category: CategoryWeaponCaster},
	{Name: "damage_mult_phys", Cost: 8, Category: CategoryWeapon},
	// Armor affixes
	{Name: "physical_mitigation", Cost: 5, Category: CategoryArmor},
	{Name: "magical_mitigation", Cost: 5, Category: CategoryArmor},
	{Name: "conviction_mitigation", Cost: 5, Category: CategoryArmor},
	// Universal stat affixes
	{Name: "stat_strength", Cost: 3, Category: CategoryAny},
	{Name: "stat_dexterity", Cost: 3, Category: CategoryAny},
	{Name: "stat_perception", Cost: 3, Category: CategoryAny},
	{Name: "stat_vitality", Cost: 3, Category: CategoryAny},
	{Name: "stat_willpower", Cost: 3, Category: CategoryAny},
	{Name: "stat_charisma", Cost: 3, Category: CategoryAny},
	// Universal skill affixes
	{Name: "skill_weapon-combat", Cost: 12, Category: CategoryAny},
	{Name: "skill_unarmed-combat", Cost: 12, Category: CategoryAny},
	{Name: "skill_skullduggery", Cost: 12, Category: CategoryAny},
	{Name: "skill_spellcasting", Cost: 12, Category: CategoryAny},
	{Name: "skill_rhetoric", Cost: 12, Category: CategoryAny},
	{Name: "skill_manifestation", Cost: 12, Category: CategoryAny},
}

// CalcLootBudget converts gold paid into a flat bonus point budget.
// Returns floor(scalar * sqrt(goldPaid)), or 0 if goldPaid <= 0.
func CalcLootBudget(goldPaid int, scalar float64) int {
	if goldPaid <= 0 {
		return 0
	}
	return int(math.Floor(scalar * math.Sqrt(float64(goldPaid))))
}

// CalcValueBudgetDelta computes the continuous, cliff-free affix point budget
// delta between finalValue and baseValue using CalcLootBudget.
// It returns 0 when finalValue == baseValue, positive points when
// finalValue > baseValue, and symmetric negative points when
// finalValue < baseValue.
func CalcValueBudgetDelta(finalValue, baseValue int, scalar float64) int {
	return CalcLootBudget(finalValue, scalar) - CalcLootBudget(baseValue, scalar)
}

// isGearType reports whether t is a combat gear slot (weapon, armor, shield,
// or jewelry) eligible for affix stat rolling in ApplyValueStats.
func isGearType(t ItemType) bool {
	switch t {
	case Weapon, Offhand, Head, Neck, Body, Belt, Gloves, Ring, Wrist, Back, Shoulders, Legs, Feet, Tail:
		return true
	default:
		return false
	}
}

// cloneItemSpec returns a shallow copy of baseSpec with a freshly allocated
// StatMods map so mutations never alias template data.
func cloneItemSpec(baseSpec ItemSpec) ItemSpec {
	specCopy := baseSpec
	if specCopy.StatMods != nil {
		newMods := make(map[string]int, len(specCopy.StatMods))
		maps.Copy(newMods, specCopy.StatMods)
		specCopy.StatMods = newMods
	} else {
		specCopy.StatMods = make(map[string]int)
	}
	return specCopy
}

// GetEligibleBonuses returns the bonus types that are valid for the given
// item classification. CategoryAny bonuses always appear.
func GetEligibleBonuses(isWeapon bool, isCasterWeapon bool) []BonusType {
	out := make([]BonusType, 0, len(allBonusTypes))
	for _, b := range allBonusTypes {
		switch b.Category {
		case CategoryAny:
			out = append(out, b)
		case CategoryWeaponCaster:
			if isWeapon && isCasterWeapon {
				out = append(out, b)
			}
		case CategoryWeapon:
			if isWeapon && !isCasterWeapon {
				out = append(out, b)
			}
		case CategoryArmor:
			if !isWeapon {
				out = append(out, b)
			}
		}
	}
	return out
}

// GenerateAffixedItem creates an item instance from baseItemId with random
// stat bonuses rolled via the unified CE-1/CE-2 ApplyValueStats pipeline.
//
// A Gaussian target gold value is rolled around goldPaid via dice.RollStat,
// floored at baseSpec.Value so instance drops never take negative penalties,
// and converted into a delta affix budget via CalcValueBudgetDelta. Resale
// Spec.Value is scaled by valueRatio (clamped/defaulted to 1.0 when NaN,
// <= 0, or > 1.0). When goldPaid <= 0 or scalar is invalid, an unmodified
// New(baseItemId) is returned.
func GenerateAffixedItem(baseItemId int, goldPaid int, scalar float64, valueRatio float64) Item {
	if goldPaid <= 0 || !(scalar > 0) || math.IsInf(scalar, 0) {
		return New(baseItemId)
	}
	rolledTarget := max(int(math.Round(dice.RollStat(float64(goldPaid)).Value)), 1)
	return generateAffixedItemForTarget(baseItemId, rolledTarget, scalar, valueRatio)
}

// generateAffixedItemForTarget is the deterministic core of GenerateAffixedItem
// for a given rolledTarget gold value. It delegates affix rolling to
// ApplyValueStats + CalcValueBudgetDelta, guards against phantom zero-affix
// items, and applies valueRatio uniformly so resale stays strictly monotonic.
func generateAffixedItemForTarget(baseItemId, rolledTarget int, scalar, valueRatio float64) Item {
	item := New(baseItemId)
	if item.ItemId <= 0 || rolledTarget <= 0 || !(scalar > 0) || math.IsInf(scalar, 0) {
		return item
	}

	baseSpec := item.GetSpec()
	if !isGearType(baseSpec.Type) {
		return item
	}
	statTarget := max(rolledTarget, baseSpec.Value)

	ratio := valueRatio
	if !(ratio > 0 && ratio <= 1.0) || math.IsInf(ratio, 0) {
		ratio = 1.0
	}
	resaleVal := max(int(math.Round(float64(statTarget)*ratio)), 1)

	if CalcValueBudgetDelta(statTarget, baseSpec.Value, scalar) > 0 {
		styled := ApplyValueStats(item, statTarget, ValueStatOptions{Scalar: scalar})
		if styled.Spec != nil && affixPoints(*styled.Spec, baseSpec) > 0 {
			if !baseSpec.Worthless {
				styled.Spec.Value = resaleVal
			}
			styled.Affixed = true
			if prefix := getAffixPrefix(styled.Spec, &baseSpec); prefix != "" {
				styled.Adjectives = append(styled.Adjectives, prefix)
			}
			return styled
		}
	}

	// Zero affixes applied (rolledTarget <= base or delta < cheapest affix):
	// keep Affixed=false and no prefix, but still apply ratio < 1.0 for
	// strictly monotonic resale across 400g-726g Crash Site drops.
	if ratio < 1.0 && !baseSpec.Worthless {
		specCopy := cloneItemSpec(baseSpec)
		specCopy.Value = resaleVal
		item.Spec = &specCopy
	}
	return item
}

// ApplyValueStats applies value-driven stat scaling to baseItem using the
// continuous budget delta between finalValue and baseItem's base value.
// Non-gear items (consumables, scrolls, components, etc.) skip gear affix
// rolling while still receiving a cloned per-instance Spec with Value stamped.
func ApplyValueStats(baseItem Item, finalValue int, opts ValueStatOptions) Item {
	baseSpec := baseItem.GetSpec()
	specCopy := cloneItemSpec(baseSpec)

	if !specCopy.Worthless {
		specCopy.Value = max(finalValue, 1)
	}

	if !isGearType(baseSpec.Type) {
		baseItem.Spec = &specCopy
		return baseItem
	}

	budget := CalcValueBudgetDelta(finalValue, baseSpec.Value, opts.Scalar)
	if budget != 0 {
		isWeapon := baseSpec.Type == Weapon
		isCasterWeapon := isWeapon && (baseSpec.Subtype == Wand ||
			baseSpec.Subtype == Sceptre ||
			baseSpec.Subtype == Staff)
		eligible := GetEligibleBonuses(isWeapon, isCasterWeapon)

		if budget > 0 {
			applyPositiveBonuses(&specCopy, eligible, budget, opts.StatBiases)
		} else {
			applyNegativeBonuses(&specCopy, eligible, -budget, opts)
		}
	}

	baseItem.Spec = &specCopy
	return baseItem
}

// buildBonusWeights constructs the initial selection weight table for eligible
// bonuses. Weapons favor damage, armor favors mitigation, and optional
// statBiases multiply matching stat/skill/bonus weights.
func buildBonusWeights(eligible []BonusType, statBiases map[string]float64) map[string]int {
	weights := make(map[string]int, len(eligible))
	for _, b := range eligible {
		w := 1
		switch b.Category {
		case CategoryWeapon, CategoryWeaponCaster:
			w = 5 // damage mult heavily favored on weapons
		case CategoryArmor:
			w = 5 // mitigations heavily favored on armor
		case CategoryAny:
			if strings.HasPrefix(b.Name, "skill_") {
				w = 1 // skills rare
			} else {
				w = 2 // stats moderate
			}
		}

		if len(statBiases) > 0 {
			mult := 0.0
			if m, ok := statBiases[b.Name]; ok && m > 0 {
				mult = m
			} else if key, ok := bonusStatKey(b.Name); ok {
				if m, ok := statBiases[key]; ok && m > 0 {
					mult = m
				}
			}
			if mult > 0 {
				w = max(int(math.Round(float64(w)*mult)), 1)
			}
		}

		weights[b.Name] = w
	}
	return weights
}

// applyPositiveBonuses spends budget points on spec using weighted random
// selection from eligible bonuses, snowballing chosen weights and applying
// optional statBiases.
func applyPositiveBonuses(spec *ItemSpec, eligible []BonusType, budget int, statBiases map[string]float64) {
	if budget <= 0 || len(eligible) == 0 {
		return
	}

	weights := buildBonusWeights(eligible, statBiases)

	type weightedCandidate struct {
		bonus  BonusType
		weight int
	}

	for budget > 0 {
		candidates := make([]weightedCandidate, 0, len(eligible))
		totalWeight := 0
		for _, b := range eligible {
			if b.Cost <= budget {
				w := max(weights[b.Name], 1)
				candidates = append(candidates, weightedCandidate{b, w})
				totalWeight += w
			}
		}
		if len(candidates) == 0 || totalWeight == 0 {
			break
		}

		roll := util.Rand(totalWeight)
		var chosen BonusType
		for _, wc := range candidates {
			roll -= wc.weight
			if roll < 0 {
				chosen = wc.bonus
				break
			}
		}

		budget -= chosen.Cost
		applyBonus(spec, chosen.Name)
		weights[chosen.Name]++
	}
}

// applyNegativeBonuses subtracts up to shortfall budget points from eligible
// fields on spec while enforcing safety clamps from opts.
func applyNegativeBonuses(spec *ItemSpec, eligible []BonusType, shortfall int, opts ValueStatOptions) {
	if shortfall <= 0 || len(eligible) == 0 {
		return
	}

	minDM := opts.MinDamageMultiplier
	if minDM <= 0 {
		minDM = defaultMinDamageMultiplier
	}
	minSpellDM := opts.MinSpellDamageMultiplier
	if minSpellDM <= 0 {
		minSpellDM = defaultMinSpellDamageMultiplier
	}
	maxStatPen := opts.MaxStatPenalty
	if maxStatPen >= 0 {
		maxStatPen = defaultMaxStatPenalty
	}

	weights := buildBonusWeights(eligible, nil)

	type weightedCandidate struct {
		bonus  BonusType
		weight int
	}

	for shortfall > 0 {
		candidates := make([]weightedCandidate, 0, len(eligible))
		totalWeight := 0
		for _, b := range eligible {
			if b.Cost <= shortfall && canSubtractBonus(spec, b.Name, minDM, minSpellDM, maxStatPen) {
				w := max(weights[b.Name], 1)
				candidates = append(candidates, weightedCandidate{b, w})
				totalWeight += w
			}
		}
		if len(candidates) == 0 || totalWeight == 0 {
			break
		}

		roll := util.Rand(totalWeight)
		var chosen BonusType
		for _, wc := range candidates {
			roll -= wc.weight
			if roll < 0 {
				chosen = wc.bonus
				break
			}
		}

		shortfall -= chosen.Cost
		subtractBonus(spec, chosen.Name, minDM, minSpellDM, maxStatPen)
		weights[chosen.Name]++
	}
}

// bonusStatKey strips the "stat_" or "skill_" prefix from a bonus name and
// returns the underlying StatMods key.
func bonusStatKey(bonusName string) (string, bool) {
	if k, ok := strings.CutPrefix(bonusName, "stat_"); ok {
		return k, true
	}
	if k, ok := strings.CutPrefix(bonusName, "skill_"); ok {
		return k, true
	}
	return "", false
}

// roundTwoDecimals rounds v to two decimal places to avoid IEEE 754 drift
// when stepping DamageMultiplier and SpellDamageMultiplier by 0.05.
func roundTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}

// canSubtractBonus reports whether one rank of bonusName can be subtracted
// from spec without violating safety clamps.
func canSubtractBonus(spec *ItemSpec, bonusName string, minDM, minSpellDM float64, maxStatPen int) bool {
	switch bonusName {
	case "damage_mult_phys":
		return spec.DamageMultiplier > minDM+1e-9
	case "damage_mult_both":
		return spec.DamageMultiplier > minDM+1e-9 || spec.SpellDamageMultiplier > minSpellDM+1e-9
	case "physical_mitigation":
		return spec.PhysicalMitigation > 0
	case "magical_mitigation":
		return spec.MagicalMitigation > 0
	case "conviction_mitigation":
		return spec.ConvictionMitigation > 0
	default:
		if key, ok := bonusStatKey(bonusName); ok {
			return spec.StatMods[key] > maxStatPen
		}
		return false
	}
}

// subtractBonus removes one rank of bonusName from spec, clamping each field
// to its configured safety floor.
func subtractBonus(spec *ItemSpec, bonusName string, minDM, minSpellDM float64, maxStatPen int) {
	switch bonusName {
	case "damage_mult_phys":
		spec.DamageMultiplier = max(roundTwoDecimals(spec.DamageMultiplier-0.05), minDM)
	case "damage_mult_both":
		if spec.DamageMultiplier > minDM+1e-9 {
			spec.DamageMultiplier = max(roundTwoDecimals(spec.DamageMultiplier-0.05), minDM)
		}
		if spec.SpellDamageMultiplier > minSpellDM+1e-9 {
			spec.SpellDamageMultiplier = max(roundTwoDecimals(spec.SpellDamageMultiplier-0.05), minSpellDM)
		}
	case "physical_mitigation":
		if spec.PhysicalMitigation > 0 {
			spec.PhysicalMitigation--
		}
	case "magical_mitigation":
		if spec.MagicalMitigation > 0 {
			spec.MagicalMitigation--
		}
	case "conviction_mitigation":
		if spec.ConvictionMitigation > 0 {
			spec.ConvictionMitigation--
		}
	default:
		if key, ok := bonusStatKey(bonusName); ok {
			if spec.StatMods[key] > maxStatPen {
				spec.StatMods.Add(key, -1)
			}
		}
	}
}

// AffixValue computes the gold value of an affixed item instance: the base
// template value plus a premium for each affix cost-point of power added above
// the base, priced at goldPerPoint gold per point. affixedSpec is the item's
// per-instance spec; baseSpec is the unmodified template. Only positive deltas
// count (affixes never subtract). See the design spec's Calibration section.
func AffixValue(affixedSpec, baseSpec ItemSpec, goldPerPoint float64) int {
	pts := affixPoints(affixedSpec, baseSpec)
	return baseSpec.Value + int(math.Round(float64(pts)*goldPerPoint))
}

// affixPoints reconstructs the affix cost-point budget spent on affixedSpec vs
// baseSpec, using the same per-affix cost weights as allBonusTypes:
// damage_mult_phys 8 (+0.05/rank), the spell half of damage_mult_both 4,
// mitigations 5, stats 3, skills 12.
func affixPoints(affixedSpec, baseSpec ItemSpec) int {
	pts := 0

	if d := affixedSpec.DamageMultiplier - baseSpec.DamageMultiplier; d > 0 {
		pts += int(math.Round(d/0.05)) * 8
	}
	if d := affixedSpec.SpellDamageMultiplier - baseSpec.SpellDamageMultiplier; d > 0 {
		pts += int(math.Round(d/0.05)) * 4
	}
	if d := affixedSpec.PhysicalMitigation - baseSpec.PhysicalMitigation; d > 0 {
		pts += d * 5
	}
	if d := affixedSpec.MagicalMitigation - baseSpec.MagicalMitigation; d > 0 {
		pts += d * 5
	}
	if d := affixedSpec.ConvictionMitigation - baseSpec.ConvictionMitigation; d > 0 {
		pts += d * 5
	}
	for k, v := range affixedSpec.StatMods {
		base := 0
		if baseSpec.StatMods != nil {
			base = baseSpec.StatMods[k]
		}
		if d := v - base; d > 0 {
			if isSkillMod(k) {
				pts += d * 12
			} else {
				pts += d * 3
			}
		}
	}
	return pts
}

// applyBonus mutates spec by applying one rank of the named bonus.
func applyBonus(spec *ItemSpec, bonusName string) {
	switch bonusName {
	case "damage_mult_phys":
		// Add a fixed increment; 0.05 per rank keeps numbers meaningful.
		spec.DamageMultiplier += 0.05
	case "damage_mult_both":
		spec.DamageMultiplier += 0.05
		spec.SpellDamageMultiplier += 0.05
	case "physical_mitigation":
		spec.PhysicalMitigation++
	case "magical_mitigation":
		spec.MagicalMitigation++
	case "conviction_mitigation":
		spec.ConvictionMitigation++
	// Stats — prefix "stat_" strips to the statmods key.
	case "stat_strength":
		spec.StatMods.Add("strength", 1)
	case "stat_dexterity":
		spec.StatMods.Add("dexterity", 1)
	case "stat_perception":
		spec.StatMods.Add("perception", 1)
	case "stat_vitality":
		spec.StatMods.Add("vitality", 1)
	case "stat_willpower":
		spec.StatMods.Add("willpower", 1)
	case "stat_charisma":
		spec.StatMods.Add("charisma", 1)
	// Skills — prefix "skill_" strips to the statmods key.
	case "skill_weapon-combat":
		spec.StatMods.Add("weapon-combat", 1)
	case "skill_unarmed-combat":
		spec.StatMods.Add("unarmed-combat", 1)
	case "skill_skullduggery":
		spec.StatMods.Add("skullduggery", 1)
	case "skill_spellcasting":
		spec.StatMods.Add("spellcasting", 1)
	case "skill_rhetoric":
		spec.StatMods.Add("rhetoric", 1)
	case "skill_manifestation":
		spec.StatMods.Add("manifestation", 1)
	}
}

// isSkillMod returns true if the stat mod name is a skill (not a stat).
func isSkillMod(name string) bool {
	skills := []string{
		"weapon-combat", "unarmed-combat", "skullduggery",
		"spellcasting", "rhetoric", "manifestation",
	}
	return slices.Contains(skills, name)
}

// getAffixPrefix returns a descriptive prefix based on what type of
// bonus dominated the point spend.
func getAffixPrefix(spec *ItemSpec, baseSpec *ItemSpec) string {
	dmgScore := 0
	mitScore := 0
	statScore := 0
	skillScore := 0

	// Check damage mult increase
	if spec.DamageMultiplier > baseSpec.DamageMultiplier {
		dmgScore += 10
	}
	if spec.SpellDamageMultiplier > baseSpec.SpellDamageMultiplier {
		dmgScore += 10
	}

	// Check mitigation increases
	if spec.PhysicalMitigation > baseSpec.PhysicalMitigation {
		mitScore += spec.PhysicalMitigation - baseSpec.PhysicalMitigation
	}
	if spec.MagicalMitigation > baseSpec.MagicalMitigation {
		mitScore += spec.MagicalMitigation - baseSpec.MagicalMitigation
	}
	if spec.ConvictionMitigation > baseSpec.ConvictionMitigation {
		mitScore += spec.ConvictionMitigation - baseSpec.ConvictionMitigation
	}

	// Check stat/skill mods
	for k, v := range spec.StatMods {
		baseVal := 0
		if baseSpec.StatMods != nil {
			baseVal = baseSpec.StatMods[k]
		}
		added := v - baseVal
		if added > 0 {
			// Skills cost 12 pts, stats cost 3 — weight accordingly
			if isSkillMod(k) {
				skillScore += added * 4
			} else {
				statScore += added
			}
		}
	}

	// Pick dominant category
	best := dmgScore
	prefix := "Keen"
	if mitScore > best {
		best = mitScore
		prefix = "Warding"
	}
	if statScore > best {
		best = statScore
		prefix = "Empowered"
	}
	if skillScore > best {
		prefix = "Masterwork"
	}

	return prefix
}
