package items

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// validMaterialCategories is the canonical set of 47 crafting material and
// multi-stage component categories accepted in ItemSpec.MaterialCategories
// and RecipeIngredient.MaterialCategory.
var validMaterialCategories = map[string]struct{}{
	// Raw materials (12)
	"raw_ore":     {},
	"raw_wood":    {},
	"raw_hide":    {},
	"raw_fiber":   {},
	"raw_stone":   {},
	"raw_gem":     {},
	"raw_herb":    {},
	"raw_reagent": {},
	"raw_produce": {},
	"raw_meat":    {},
	"raw_essence": {},
	"spice":       {},

	// Refined materials (17)
	"refined_metal":   {},
	"refined_wood":    {},
	"laminate":        {},
	"leather":         {},
	"woven_cloth":     {},
	"carving_stone":   {},
	"cut_gem":         {},
	"inlay":           {},
	"whetstone":       {},
	"prepared_herb":   {},
	"refined_reagent": {},
	"prepared_food":   {},
	"parchment":       {},
	"refined_essence": {},
	"binding_agent":   {},
	"vessel":          {},
	"fuel":            {},

	// Multi-stage components (18)
	"comp_blade":          {},
	"comp_hilt":           {},
	"comp_armor_plate":    {},
	"comp_shield_boss":    {},
	"comp_frame":          {},
	"comp_panel":          {},
	"comp_lining":         {},
	"comp_strap":          {},
	"comp_binding":        {},
	"comp_band":           {},
	"comp_setting":        {},
	"comp_focus":          {},
	"comp_infusion":       {},
	"comp_mix":            {},
	"comp_dish":           {},
	"comp_stock":          {},
	"comp_enchant_vessel": {},
	"comp_rune_core":      {},
}

// validStatBiasKeys is the canonical set of 17 stat/skill/damage/mitigation
// bias keys accepted in ItemSpec.StatBiases and matched by affixgen.
var validStatBiasKeys = map[string]struct{}{
	// Core stats (6)
	"strength":   {},
	"dexterity":  {},
	"perception": {},
	"vitality":   {},
	"willpower":  {},
	"charisma":   {},

	// Affix-eligible skills (6)
	"weapon-combat":  {},
	"unarmed-combat": {},
	"skullduggery":   {},
	"spellcasting":   {},
	"rhetoric":       {},
	"manifestation":  {},

	// Weapon damage channels (2)
	"damage_mult_phys": {},
	"damage_mult_both": {},

	// Armor mitigations (3)
	"physical_mitigation":   {},
	"magical_mitigation":    {},
	"conviction_mitigation": {},
}

// maxStatBiasWeight is the inclusive upper bound on any ItemSpec.StatBiases
// weight value.
const maxStatBiasWeight = 3.0

// ValidMaterialCategory reports whether cat is one of the canonical crafting
// material or component categories.
func ValidMaterialCategory(cat string) bool {
	_, ok := validMaterialCategories[cat]
	return ok
}

// MaterialCategoryDisplayName returns the player-facing display name for a
// canonical MaterialCategory key (stripping any leading "comp_" schema prefix
// and replacing "_"/"-" with spaces). Unlike ComponentTagName, it never
// resolves a generic category to a single item's proper name.
func MaterialCategoryDisplayName(cat string) string {
	cat = strings.TrimPrefix(cat, "comp_")
	return strings.ReplaceAll(strings.ReplaceAll(cat, "-", " "), "_", " ")
}

// ValidStatBiasKey reports whether key is one of the canonical stat-bias keys
// supported by affix generation.
func ValidStatBiasKey(key string) bool {
	_, ok := validStatBiasKeys[key]
	return ok
}

// ValidateMaterialCatalog validates all populated per-item crafting material
// metadata across specs:
//   - RefinesTo: must be >= 0; when > 0, the source item must have
//     MaterialTier > 0, the target must exist, target.RefinesTo must be 0
//     (strictly single-hop, no chains or cycles), and target.MaterialTier must
//     equal spec.MaterialTier.
//   - MaterialCategories: every populated entry must pass ValidMaterialCategory.
//   - StatBiases: every populated key must pass ValidStatBiasKey and have a
//     finite weight in (0, 3.0].
//
// Unpopulated fields are not flagged here so partial/unstandardized catalogs
// load cleanly; world-completeness rules live in material_catalog_guard_test.
func ValidateMaterialCatalog(specs map[int]*ItemSpec) error {
	ids := make([]int, 0, len(specs))
	for id := range specs {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	for _, id := range ids {
		spec := specs[id]
		if spec == nil {
			continue
		}
		if spec.RefinesTo < 0 {
			return fmt.Errorf("item %d (%q): invalid refines_to %d (must be >= 0)", id, spec.Name, spec.RefinesTo)
		}
		if spec.RefinesTo > 0 {
			if spec.MaterialTier <= 0 {
				return fmt.Errorf("item %d (%q): refines_to %d requires material_tier > 0", id, spec.Name, spec.RefinesTo)
			}
			target := specs[spec.RefinesTo]
			if target == nil {
				return fmt.Errorf("item %d (%q): refines_to target %d does not exist", id, spec.Name, spec.RefinesTo)
			}
			if target.RefinesTo != 0 {
				return fmt.Errorf("item %d (%q): refines_to target %d (%q) itself sets refines_to %d (multi-hop chains and cycles are forbidden)",
					id, spec.Name, target.ItemId, target.Name, target.RefinesTo)
			}
			if target.MaterialTier != spec.MaterialTier {
				return fmt.Errorf("item %d (%q): refines_to target %d (%q) has material_tier %d, expected %d",
					id, spec.Name, target.ItemId, target.Name, target.MaterialTier, spec.MaterialTier)
			}
		}
		for _, cat := range spec.MaterialCategories {
			if !ValidMaterialCategory(cat) {
				return fmt.Errorf("item %d (%q): invalid material_category %q", id, spec.Name, cat)
			}
		}
		if len(spec.StatBiases) > 0 {
			keys := make([]string, 0, len(spec.StatBiases))
			for k := range spec.StatBiases {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for _, k := range keys {
				w := spec.StatBiases[k]
				if !ValidStatBiasKey(k) {
					return fmt.Errorf("item %d (%q): invalid stat_biases key %q", id, spec.Name, k)
				}
				if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 || w > maxStatBiasWeight {
					return fmt.Errorf("item %d (%q): stat_biases[%q] = %v out of range (0, %.1f]",
						id, spec.Name, k, w, maxStatBiasWeight)
				}
			}
		}
	}
	return nil
}
