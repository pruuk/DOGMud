package items

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/GoMudEngine/GoMud/internal/configs"
)

// TestMaterialQualityStacking verifies that poor, standard, and fine copies of
// the same material do not stack with each other, identical (ItemId, Quality)
// copies do stack, and zero-value MaterialQuality equals QualityStandard.
func TestMaterialQualityStacking(t *testing.T) {
	base := ItemSpec{ItemId: 9101, Name: "Iron Ore", Type: Object, IsComponent: true, Value: 100}
	restore := SeedItemsForTest(map[int]*ItemSpec{9101: &base})
	defer restore()

	var zeroQual MaterialQuality
	assert.Equal(t, QualityStandard, zeroQual, "zero-value MaterialQuality must equal QualityStandard")

	stdA := Item{ItemId: 9101}
	stdB := Item{ItemId: 9101, MaterialQuality: QualityStandard}
	poorA := Item{ItemId: 9101, MaterialQuality: QualityPoor}
	poorB := Item{ItemId: 9101, MaterialQuality: QualityPoor}
	fineA := Item{ItemId: 9101, MaterialQuality: QualityFine}
	fineB := Item{ItemId: 9101, MaterialQuality: QualityFine}

	assert.True(t, SameStack(stdA, stdB), "zero-value and explicit QualityStandard must stack")
	assert.Equal(t, StackKey(stdA, false), StackKey(stdB, false))
	assert.True(t, SameStack(poorA, poorB), "identical poor copies must stack")
	assert.True(t, SameStack(fineA, fineB), "identical fine copies must stack")

	assert.False(t, SameStack(stdA, poorA), "standard and poor must not stack")
	assert.False(t, SameStack(stdA, fineA), "standard and fine must not stack")
	assert.False(t, SameStack(poorA, fineA), "poor and fine must not stack")
	assert.NotEqual(t, StackKey(stdA, false), StackKey(poorA, false))
	assert.NotEqual(t, StackKey(stdA, false), StackKey(fineA, false))
	assert.NotEqual(t, StackKey(poorA, false), StackKey(fineA, false))
}

// TestItemEffectiveValue verifies the single live-value authority rules:
// Spec.Value when Spec != nil, round(baseSpec.Value * qualityMult) otherwise,
// with a minimum of 1 unless the base spec is Worthless.
func TestItemEffectiveValue(t *testing.T) {
	normal := ItemSpec{ItemId: 9102, Name: "Copper Ingot", Type: Object, IsComponent: true, Value: 100}
	cheap := ItemSpec{ItemId: 9103, Name: "Twine", Type: Object, IsComponent: true, Value: 1}
	worthless := ItemSpec{ItemId: 9104, Name: "Ash", Type: Junk, Value: 0, Worthless: true}
	restore := SeedItemsForTest(map[int]*ItemSpec{
		9102: &normal,
		9103: &cheap,
		9104: &worthless,
	})
	defer restore()

	b := configs.GetBalanceConfig()
	wantPoor := int(math.Round(100.0 * float64(b.MaterialQualityPoorMult)))
	wantFine := int(math.Round(100.0 * float64(b.MaterialQualityFineMult)))

	assert.Equal(t, 100, (Item{ItemId: 9102}).EffectiveValue())
	assert.Equal(t, wantPoor, (Item{ItemId: 9102, MaterialQuality: QualityPoor}).EffectiveValue())
	assert.Equal(t, wantFine, (Item{ItemId: 9102, MaterialQuality: QualityFine}).EffectiveValue())

	// Spec != nil takes precedence even if MaterialQuality is set.
	overrideSpec := normal
	overrideSpec.Value = 375
	withSpec := Item{ItemId: 9102, MaterialQuality: QualityPoor, Spec: &overrideSpec}
	assert.Equal(t, 375, withSpec.EffectiveValue())

	// Minimum 1 for non-worthless items even after poor quality rounding.
	assert.Equal(t, 1, (Item{ItemId: 9103, MaterialQuality: QualityPoor}).EffectiveValue())

	// Worthless items stay 0.
	assert.Equal(t, 0, (Item{ItemId: 9104}).EffectiveValue())
	assert.Equal(t, 0, (Item{ItemId: 9104, MaterialQuality: QualityFine}).EffectiveValue())
}

// TestMaterialTierUniqueAndTopBucket verifies that MaterialTierUnique == 6 and
// MaterialTierMultiplier(6) returns the configured MaterialTierMultiplierMax.
func TestMaterialTierUniqueAndTopBucket(t *testing.T) {
	assert.Equal(t, 6, MaterialTierUnique)

	b := configs.GetBalanceConfig()
	got := MaterialTierMultiplier(MaterialTierUnique)
	want := float64(b.MaterialTierMultiplierMax)
	assert.InDelta(t, want, got, 1e-9, "tier 6 must map to MaterialTierMultiplierMax")
	assert.InDelta(t, want, MaterialTierMultiplier(9), 1e-9, "tiers above 6 must clamp to MaterialTierMultiplierMax")
}

// TestCraftedMetaYAMLRoundTrip verifies that CraftedMeta and its nested
// CraftInputRecord slice survive YAML marshaling and unmarshaling intact.
func TestCraftedMetaYAMLRoundTrip(t *testing.T) {
	orig := Item{
		ItemId:          9105,
		MaterialQuality: QualityFine,
		CraftedData: &CraftedMeta{
			CraftStage:        "assembly",
			RollMultiplier:    1.18,
			BatchSize:         2,
			WasSalvaged:       true,
			UsedSalvagedParts: true,
			Inputs: []CraftInputRecord{
				{
					ItemId:       40001,
					Name:         "Iron Ingot",
					ComponentTag: "iron-ingot",
					Quality:      QualityFine,
					Value:        115,
					Quantity:     2,
					StatBiases:   map[string]float64{"strength": 1.5, "vitality": 1.2},
					WasSalvaged:  true,
				},
			},
		},
	}

	raw, err := yaml.Marshal(orig)
	require.NoError(t, err)

	var decoded Item
	require.NoError(t, yaml.Unmarshal(raw, &decoded))

	assert.Equal(t, orig.MaterialQuality, decoded.MaterialQuality)
	require.NotNil(t, decoded.CraftedData)
	assert.Equal(t, orig.CraftedData, decoded.CraftedData)
}

// TestSplitCopyCraftedDataDeepCopyIsolation verifies that mutating Inputs or
// StatBiases on a SplitCopy does not mutate the original item's CraftedData.
func TestSplitCopyCraftedDataDeepCopyIsolation(t *testing.T) {
	orig := Item{
		ItemId: 9106,
		CraftedData: &CraftedMeta{
			CraftStage:     "component",
			RollMultiplier: 1.25,
			BatchSize:      3,
			Inputs: []CraftInputRecord{
				{
					ItemId:     40002,
					Name:       "Oak Plank",
					Quality:    QualityStandard,
					Value:      50,
					Quantity:   1,
					StatBiases: map[string]float64{"dexterity": 1.4},
				},
			},
		},
	}

	cp := orig.SplitCopy()
	require.NotNil(t, cp.CraftedData)
	require.Len(t, cp.CraftedData.Inputs, 1)

	cp.CraftedData.CraftStage = "mutated"
	cp.CraftedData.Inputs[0].Name = "Birch Plank"
	cp.CraftedData.Inputs[0].StatBiases["dexterity"] = 9.9
	cp.CraftedData.Inputs[0].StatBiases["strength"] = 2.0

	assert.Equal(t, "component", orig.CraftedData.CraftStage)
	assert.Equal(t, "Oak Plank", orig.CraftedData.Inputs[0].Name)
	assert.Equal(t, 1.4, orig.CraftedData.Inputs[0].StatBiases["dexterity"])
	_, hasStrength := orig.CraftedData.Inputs[0].StatBiases["strength"]
	assert.False(t, hasStrength, "mutating split copy StatBiases must not leak into original")
}

// TestStackableCraftedItemsStackAcrossDistinctSpecsAndYAMLReload verifies that
// stackable crafted items (IsStackable() == true) with distinct *ItemSpec
// pointers — including after YAML round-trip — stack when their Spec and
// CraftedData values match, while non-stackable gear remains non-stacking.
func TestStackableCraftedItemsStackAcrossDistinctSpecsAndYAMLReload(t *testing.T) {
	compBase := ItemSpec{ItemId: 9107, Name: "Bronze Hilt", Type: Object, IsComponent: true, Value: 40}
	swordBase := ItemSpec{ItemId: 9108, Name: "Bronze Sword", Type: Weapon, Subtype: Slashing, Value: 120}
	restore := SeedItemsForTest(map[int]*ItemSpec{
		9107: &compBase,
		9108: &swordBase,
	})
	defer restore()

	makeMeta := func() *CraftedMeta {
		return &CraftedMeta{
			CraftStage:     "component",
			RollMultiplier: 1.15,
			BatchSize:      2,
			Inputs: []CraftInputRecord{
				{
					ItemId:     40010,
					Name:       "Bronze Bar",
					Value:      35,
					Quantity:   1,
					StatBiases: map[string]float64{"strength": 1.2, "vitality": 1.1},
				},
			},
		}
	}

	specA := compBase
	specA.Value = 46
	specB := compBase
	specB.Value = 46

	compA := Item{ItemId: 9107, Spec: &specA, CraftedData: makeMeta()}
	compB := Item{ItemId: 9107, Spec: &specB, CraftedData: makeMeta()}

	assert.True(t, SameStack(compA, compB), "stackable crafted items with distinct *ItemSpec pointers but equal values must stack")
	assert.Equal(t, StackKey(compA, false), StackKey(compB, false))

	// YAML marshal/unmarshal creates fresh pointers for both Spec and CraftedData.
	raw, err := yaml.Marshal(compA)
	require.NoError(t, err)
	var reloaded Item
	require.NoError(t, yaml.Unmarshal(raw, &reloaded))

	assert.True(t, SameStack(compA, reloaded), "stackable crafted item must still stack with its YAML-reloaded twin")
	assert.Equal(t, StackKey(compA, false), StackKey(reloaded, false))

	// Different Spec.Value on a stackable crafted item must NOT stack.
	specDiff := compBase
	specDiff.Value = 52
	compDiff := Item{ItemId: 9107, Spec: &specDiff, CraftedData: makeMeta()}
	assert.False(t, SameStack(compA, compDiff), "stackable crafted items with different Spec.Value must not stack")
	assert.NotEqual(t, StackKey(compA, false), StackKey(compDiff, false))

	// Non-stackable gear with distinct *ItemSpec pointers must remain non-stacking.
	gearSpecA := swordBase
	gearSpecA.Value = 150
	gearSpecB := swordBase
	gearSpecB.Value = 150
	gearA := Item{ItemId: 9108, Spec: &gearSpecA, CraftedData: makeMeta()}
	gearB := Item{ItemId: 9108, Spec: &gearSpecB, CraftedData: makeMeta()}

	assert.False(t, SameStack(gearA, gearB), "non-stackable crafted gear with distinct *ItemSpec pointers must not stack")
	assert.NotEqual(t, StackKey(gearA, false), StackKey(gearB, false))
}

// TestMaterialQualitySortRank verifies the semantic ordering
// QualityPoor (0) < QualityStandard (1) < QualityFine (2).
func TestMaterialQualitySortRank(t *testing.T) {
	assert.Equal(t, 0, QualityPoor.SortRank())
	assert.Equal(t, 1, QualityStandard.SortRank())
	assert.Equal(t, 2, QualityFine.SortRank())
	assert.Less(t, QualityPoor.SortRank(), QualityStandard.SortRank())
	assert.Less(t, QualityStandard.SortRank(), QualityFine.SortRank())
}

// TestCompareCheapestMaterial verifies the full 5-key tie-break chain:
// (MaterialTier ASC, SortRank() ASC, EffectiveValue() ASC, ItemId ASC, ContainerRank ASC).
func TestCompareCheapestMaterial(t *testing.T) {
	restore := SeedItemsForTest(map[int]*ItemSpec{
		9201: {ItemId: 9201, Name: "Iron Ingot", Type: Object, IsComponent: true, MaterialTier: 1, Value: 10},
		9202: {ItemId: 9202, Name: "Copper Ingot", Type: Object, IsComponent: true, MaterialTier: 1, Value: 20},
		9203: {ItemId: 9203, Name: "Tin Ingot", Type: Object, IsComponent: true, MaterialTier: 1, Value: 10},
		9204: {ItemId: 9204, Name: "Steel Ingot", Type: Object, IsComponent: true, MaterialTier: 2, Value: 5},
	})
	defer restore()

	t1Fine := Item{ItemId: 9201, MaterialQuality: QualityFine}
	t2Poor := Item{ItemId: 9204, MaterialQuality: QualityPoor}
	assert.Negative(t, CompareCheapestMaterial(t1Fine, t2Poor, 1, 0), "lower MaterialTier must win over lower quality/value/container")

	t1Poor := Item{ItemId: 9202, MaterialQuality: QualityPoor}
	t1Std := Item{ItemId: 9201, MaterialQuality: QualityStandard}
	assert.Negative(t, CompareCheapestMaterial(t1Poor, t1Std, 1, 0), "Poor must sort before Standard regardless of value")
	assert.Negative(t, CompareCheapestMaterial(t1Std, t1Fine, 1, 0), "Standard must sort before Fine")

	cheapStd := Item{ItemId: 9201, MaterialQuality: QualityStandard}
	dearStd := Item{ItemId: 9202, MaterialQuality: QualityStandard}
	assert.Negative(t, CompareCheapestMaterial(cheapStd, dearStd, 1, 0), "lower EffectiveValue must win on equal tier and quality")

	lowId := Item{ItemId: 9201, MaterialQuality: QualityStandard}
	highId := Item{ItemId: 9203, MaterialQuality: QualityStandard}
	assert.Negative(t, CompareCheapestMaterial(lowId, highId, 1, 0), "lower ItemId must win on equal tier, quality, and value")

	assert.Negative(t, CompareCheapestMaterial(lowId, lowId, 0, 1), "lower ContainerRank must win when all item fields tie")
	assert.Zero(t, CompareCheapestMaterial(lowId, lowId, 0, 0), "identical items and container ranks must compare equal")
}

// TestCloneCraftInputRecords_DeepCopyAndDepthBound verifies that
// CloneCraftInputRecords deep-copies CraftStage, MakerName, StatBiases, and
// SubInputs without aliasing, preserves up to MaxCraftInputDepth (2) levels of
// SubInputs, and truncates any deeper nesting to nil.
func TestCloneCraftInputRecords_DeepCopyAndDepthBound(t *testing.T) {
	assert.Equal(t, 2, MaxCraftInputDepth, "MaxCraftInputDepth must be 2")

	// Build a 4-level tree:
	// depth 0 (sub-assembly) -> depth 1 (component) -> depth 2 (refined mat) -> depth 3 (raw ore, must truncate)
	depth3 := CraftInputRecord{
		ItemId:     40103,
		Name:       "Raw Ore",
		Quality:    QualityFine,
		Value:      10,
		Quantity:   1,
		StatBiases: map[string]float64{"vitality": 1.1},
	}
	depth2 := CraftInputRecord{
		ItemId:     40102,
		Name:       "Iron Ingot",
		CraftStage: "component",
		MakerName:  "Smelter",
		Value:      25,
		Quantity:   1,
		StatBiases: map[string]float64{"strength": 1.3},
		SubInputs:  []CraftInputRecord{depth3},
	}
	depth1 := CraftInputRecord{
		ItemId:     40101,
		Name:       "Forged Blade",
		CraftStage: "component",
		MakerName:  "Smith",
		Value:      80,
		Quantity:   1,
		StatBiases: map[string]float64{"strength": 1.5},
		SubInputs:  []CraftInputRecord{depth2},
	}
	depth0 := CraftInputRecord{
		ItemId:      40100,
		Name:        "Hilted Blade",
		CraftStage:  "assembly",
		MakerName:   "Master",
		Value:       160,
		Quantity:    1,
		StatBiases:  map[string]float64{"strength": 1.6, "dexterity": 1.2},
		WasSalvaged: true,
		SubInputs:   []CraftInputRecord{depth1},
	}

	orig := &CraftedMeta{
		CraftStage: "capstone",
		Inputs:     []CraftInputRecord{depth0},
	}

	cloned := orig.Clone()
	require.NotNil(t, cloned)
	require.Len(t, cloned.Inputs, 1)

	// Depth 0 preserved.
	c0 := cloned.Inputs[0]
	assert.Equal(t, "assembly", c0.CraftStage)
	assert.Equal(t, "Master", c0.MakerName)
	assert.True(t, c0.WasSalvaged)
	require.Len(t, c0.SubInputs, 1)

	// Depth 1 preserved.
	c1 := c0.SubInputs[0]
	assert.Equal(t, "component", c1.CraftStage)
	assert.Equal(t, "Smith", c1.MakerName)
	require.Len(t, c1.SubInputs, 1)

	// Depth 2 preserved, but its own SubInputs (depth 3) MUST be truncated to nil.
	c2 := c1.SubInputs[0]
	assert.Equal(t, 40102, c2.ItemId)
	assert.Equal(t, "Smelter", c2.MakerName)
	assert.Nil(t, c2.SubInputs, "depth-3 SubInputs must be truncated to nil at MaxCraftInputDepth=2")

	// Mutating cloned StatBiases and nested SubInputs must not alias original.
	c0.StatBiases["strength"] = 9.9
	c1.StatBiases["strength"] = 8.8
	c2.Name = "Mutated Ingot"
	c2.StatBiases["strength"] = 7.7

	assert.Equal(t, 1.6, orig.Inputs[0].StatBiases["strength"])
	assert.Equal(t, 1.5, orig.Inputs[0].SubInputs[0].StatBiases["strength"])
	assert.Equal(t, "Iron Ingot", orig.Inputs[0].SubInputs[0].SubInputs[0].Name)
	assert.Equal(t, 1.3, orig.Inputs[0].SubInputs[0].SubInputs[0].StatBiases["strength"])

	// YAML round-trip preserves CraftStage, MakerName, and bounded SubInputs.
	raw, err := yaml.Marshal(cloned)
	require.NoError(t, err)
	var decoded CraftedMeta
	require.NoError(t, yaml.Unmarshal(raw, &decoded))
	assert.Equal(t, cloned, &decoded)

	// Empty / nil input returns nil.
	assert.Nil(t, CloneCraftInputRecords(nil, MaxCraftInputDepth))
	assert.Nil(t, CloneCraftInputRecords([]CraftInputRecord{}, MaxCraftInputDepth))
}
