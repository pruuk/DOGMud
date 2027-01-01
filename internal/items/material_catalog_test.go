package items

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidMaterialCategory verifies all 47 canonical categories from Spec
// Section 6.2 are accepted and unknown/empty strings are rejected.
func TestValidMaterialCategory(t *testing.T) {
	canonical := []string{
		// Raw (12)
		"raw_ore", "raw_wood", "raw_hide", "raw_fiber",
		"raw_stone", "raw_gem", "raw_herb", "raw_reagent",
		"raw_produce", "raw_meat", "raw_essence", "spice",
		// Refined (17)
		"refined_metal", "refined_wood", "laminate", "leather",
		"woven_cloth", "carving_stone", "cut_gem", "inlay",
		"whetstone", "prepared_herb", "refined_reagent", "prepared_food",
		"parchment", "refined_essence", "binding_agent", "vessel",
		"fuel",
		// Components (18)
		"comp_blade", "comp_hilt", "comp_armor_plate", "comp_shield_boss",
		"comp_frame", "comp_panel", "comp_lining", "comp_strap",
		"comp_binding", "comp_band", "comp_setting", "comp_focus",
		"comp_infusion", "comp_mix", "comp_dish", "comp_stock",
		"comp_enchant_vessel", "comp_rune_core",
	}
	require.Len(t, canonical, 47, "spec defines exactly 47 canonical categories")
	assert.Len(t, validMaterialCategories, 47, "validMaterialCategories map must match canonical count")

	for _, cat := range canonical {
		assert.True(t, ValidMaterialCategory(cat), "expected canonical category %q to be valid", cat)
	}
	for _, bad := range []string{"", "stone", "cloth", "metal", "raw_iron", "comp_sword"} {
		assert.False(t, ValidMaterialCategory(bad), "expected %q to be rejected", bad)
	}
}

// TestValidStatBiasKeyAndAffixgenParity asserts exact key-set equality between
// validStatBiasKeys and the bonus/stat keys accepted by affixgen.go's
// allBonusTypes / buildBonusWeights (read-only parity guard).
func TestValidStatBiasKeyAndAffixgenParity(t *testing.T) {
	expected := make(map[string]struct{}, len(allBonusTypes))
	for _, b := range allBonusTypes {
		if key, ok := bonusStatKey(b.Name); ok {
			expected[key] = struct{}{}
		} else {
			expected[b.Name] = struct{}{}
		}
	}

	require.Len(t, expected, 17, "affixgen must expose exactly 17 canonical bias keys")
	assert.Equal(t, expected, validStatBiasKeys,
		"validStatBiasKeys drifted from affixgen.go allBonusTypes/buildBonusWeights")

	for k := range expected {
		assert.True(t, ValidStatBiasKey(k), "expected key %q to be valid", k)
	}
	for _, bad := range []string{"", "luck", "armor", "stat_strength", "skill_rhetoric", "foraging"} {
		assert.False(t, ValidStatBiasKey(bad), "expected %q to be rejected", bad)
	}
}

// TestValidateMaterialCatalog verifies valid and invalid populated metadata
// across RefinesTo, MaterialCategories, and StatBiases.
func TestValidateMaterialCatalog(t *testing.T) {
	t.Run("accepts valid single-hop refines_to, categories, stat_biases, and unpopulated items", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Unstandardized Stick"},
			2: {
				ItemId:             2,
				Name:               "Iron Ore",
				MaterialTier:       1,
				RefinesTo:          3,
				MaterialCategories: []string{"raw_ore"},
				StatBiases:         map[string]float64{"strength": 1.5, "damage_mult_phys": 1.2},
			},
			3: {
				ItemId:             3,
				Name:               "Iron Ingot",
				MaterialTier:       1,
				MaterialCategories: []string{"refined_metal"},
				StatBiases:         map[string]float64{"strength": 1.5, "physical_mitigation": 3.0},
			},
		}
		assert.NoError(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects negative refines_to", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Bad Ore", MaterialTier: 1, RefinesTo: -5},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects refines_to on untiered item", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Untiered Ore", MaterialTier: 0, RefinesTo: 2},
			2: {ItemId: 2, Name: "Ingot", MaterialTier: 1},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects refines_to missing target", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Orphan Ore", MaterialTier: 1, RefinesTo: 999},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects multi-hop refines_to chain A -> B -> C", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "A", MaterialTier: 1, RefinesTo: 2},
			2: {ItemId: 2, Name: "B", MaterialTier: 1, RefinesTo: 3},
			3: {ItemId: 3, Name: "C", MaterialTier: 1},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects self-cycle refines_to", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Loop", MaterialTier: 1, RefinesTo: 1},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects refines_to tier mismatch", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "T1 Ore", MaterialTier: 1, RefinesTo: 2},
			2: {ItemId: 2, Name: "T2 Ingot", MaterialTier: 2},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects invalid material_category", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Bad Mat", MaterialCategories: []string{"refined_metal", "bogus_cat"}},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects invalid stat_biases key", func(t *testing.T) {
		specs := map[int]*ItemSpec{
			1: {ItemId: 1, Name: "Bad Bias", StatBiases: map[string]float64{"luck": 1.5}},
		}
		assert.Error(t, ValidateMaterialCatalog(specs))
	})

	t.Run("rejects out-of-range or non-finite stat_biases weight", func(t *testing.T) {
		for _, w := range []float64{0, -0.5, 3.01, math.NaN(), math.Inf(1), math.Inf(-1)} {
			specs := map[int]*ItemSpec{
				1: {ItemId: 1, Name: "Bad Weight", StatBiases: map[string]float64{"strength": w}},
			}
			assert.Error(t, ValidateMaterialCatalog(specs), "weight %v must be rejected", w)
		}
	})

	t.Run("accepts valid gather_condition values", func(t *testing.T) {
		for _, cond := range []string{"", "night", "storm"} {
			specs := map[int]*ItemSpec{
				1: {ItemId: 1, Name: "Good Cond", GatherCondition: cond},
			}
			assert.NoError(t, ValidateMaterialCatalog(specs), "gather_condition %q must be accepted", cond)
		}
	})

	t.Run("rejects invalid gather_condition values", func(t *testing.T) {
		for _, cond := range []string{"day", "rain", "Night", "STORM", " night"} {
			specs := map[int]*ItemSpec{
				1: {ItemId: 1, Name: "Bad Cond", GatherCondition: cond},
			}
			assert.Error(t, ValidateMaterialCatalog(specs), "gather_condition %q must be rejected", cond)
		}
	})
}

func TestIsGatherableCategory(t *testing.T) {
	gatherable := []string{
		"raw_ore", "raw_wood", "raw_hide", "raw_fiber",
		"raw_stone", "raw_gem", "raw_herb", "raw_reagent",
		"raw_produce", "raw_meat", "raw_essence", "spice",
		"whetstone", "fuel",
	}
	require.Len(t, gatherable, 14)
	for _, cat := range gatherable {
		assert.True(t, IsGatherableCategory(cat), "expected %q to be gatherable", cat)
	}

	nonGatherable := []string{
		// Refined (15 non-gatherable)
		"refined_metal", "refined_wood", "laminate", "leather",
		"woven_cloth", "carving_stone", "cut_gem", "inlay",
		"prepared_herb", "refined_reagent", "prepared_food",
		"parchment", "refined_essence", "binding_agent", "vessel",
		// Components (18)
		"comp_blade", "comp_hilt", "comp_armor_plate", "comp_shield_boss",
		"comp_frame", "comp_panel", "comp_lining", "comp_strap",
		"comp_binding", "comp_band", "comp_setting", "comp_focus",
		"comp_infusion", "comp_mix", "comp_dish", "comp_stock",
		"comp_enchant_vessel", "comp_rune_core",
		// Invalid
		"", "bogus", "RAW_ORE", "ore",
	}
	for _, cat := range nonGatherable {
		assert.False(t, IsGatherableCategory(cat), "expected %q not to be gatherable", cat)
	}
}

func TestIsSharedGatherCategory(t *testing.T) {
	shared := []string{"raw_ore", "raw_wood", "raw_hide", "raw_gem", "raw_essence"}
	require.Len(t, shared, 5)
	for _, cat := range shared {
		assert.True(t, IsSharedGatherCategory(cat), "expected %q to be shared gatherable", cat)
	}

	nonShared := []string{
		// Single-discipline gatherable (9)
		"raw_stone", "whetstone", "raw_fiber", "raw_herb", "raw_reagent",
		"raw_produce", "raw_meat", "spice", "fuel",
		// Refined / components / bogus
		"refined_metal", "comp_blade", "", "bogus",
	}
	for _, cat := range nonShared {
		assert.False(t, IsSharedGatherCategory(cat), "expected %q not to be shared gatherable", cat)
	}
}

func TestItemSpec_ValidateGatherCondition(t *testing.T) {
	for _, cond := range []string{"", "night", "storm"} {
		spec := &ItemSpec{ItemId: 40999, Name: "Test Herb", GatherCondition: cond}
		assert.NoError(t, spec.Validate(), "ItemSpec.Validate should accept gather_condition %q", cond)
	}
	for _, cond := range []string{"day", "rain", "Night", "STORM"} {
		spec := &ItemSpec{ItemId: 40999, Name: "Test Herb", GatherCondition: cond}
		assert.Error(t, spec.Validate(), "ItemSpec.Validate should reject gather_condition %q", cond)
	}
}

// TestShippedWorldItemsPassValidateMaterialCatalog verifies that the existing
// _datafiles/world/dogmud/items/ catalog loads cleanly through
// ValidateMaterialCatalog today (before Stage 4 standardization).
func TestShippedWorldItemsPassValidateMaterialCatalog(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	itemsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "_datafiles", "world", "dogmud", "items")
	if _, err := os.Stat(itemsDir); os.IsNotExist(err) {
		t.Skip("shipped items directory not found")
	}
	loaded, err := fileloader.LoadAllFlatFiles[int, *ItemSpec](itemsDir)
	require.NoError(t, err)
	require.Greater(t, len(loaded), 100)
	require.NoError(t, ValidateMaterialCatalog(loaded))
}
