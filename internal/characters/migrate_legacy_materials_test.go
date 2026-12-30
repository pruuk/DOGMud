package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/pets"
)

const testLegacyMaterialId = 49010

// seedLegacyMaterialTemplateForCharacter registers a tiered component template
// for character material migration tests.
func seedLegacyMaterialTemplateForCharacter(t *testing.T) {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		testLegacyMaterialId: {
			ItemId:       testLegacyMaterialId,
			Name:         "Iron Ore",
			Type:         items.Object,
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
	}))
}

// staleLegacyMaterial builds a plain component instance with a stale Spec.
func staleLegacyMaterial() items.Item {
	return items.Item{
		UUID:   items.NewItemUUID(),
		ItemId: testLegacyMaterialId,
		Spec: &items.ItemSpec{
			ItemId:      testLegacyMaterialId,
			Name:        "Iron Ore",
			Type:        items.Object,
			IsComponent: true,
			Value:       1,
		},
	}
}

// TestMigrateLegacyMaterials_SweepsCarriedCollectionsAndPreservesCustom checks
// that backpack, component bag, potion bandolier, and pet inventory are all
// swept via WalkItems, while affixed and crafted items keep their Spec, and a
// repeat call is idempotent.
func TestMigrateLegacyMaterials_SweepsCarriedCollectionsAndPreservesCustom(t *testing.T) {
	seedLegacyMaterialTemplateForCharacter(t)

	affixed := staleLegacyMaterial()
	affixed.Affixed = true

	crafted := staleLegacyMaterial()
	crafted.CraftedData = &items.CraftedMeta{CraftStage: "intermediate"}

	c := &Character{
		Name:           "TestGatherer",
		Items:          []items.Item{staleLegacyMaterial(), affixed},
		ComponentItems: []items.Item{staleLegacyMaterial(), crafted},
		PotionItems:    []items.Item{staleLegacyMaterial()},
		Pet: pets.Pet{
			Type:     "packmule",
			Capacity: 4,
			Items:    []items.Item{staleLegacyMaterial()},
		},
	}

	updated := c.MigrateLegacyMaterials()
	if updated != 4 {
		t.Fatalf("MigrateLegacyMaterials() = %d, want 4", updated)
	}

	for _, tc := range []struct {
		where string
		spec  *items.ItemSpec
	}{
		{"backpack", c.Items[0].Spec},
		{"component bag", c.ComponentItems[0].Spec},
		{"bandolier", c.PotionItems[0].Spec},
		{"pet inventory", c.Pet.Items[0].Spec},
	} {
		if tc.spec != nil {
			t.Errorf("%s material still has non-nil Spec after migration", tc.where)
		}
	}

	if c.Items[1].Spec == nil {
		t.Error("affixed item Spec was cleared, want preserved")
	}
	if c.ComponentItems[1].Spec == nil {
		t.Error("crafted item Spec was cleared, want preserved")
	}

	if again := c.MigrateLegacyMaterials(); again != 0 {
		t.Errorf("second MigrateLegacyMaterials() = %d, want 0 (idempotent)", again)
	}
}
