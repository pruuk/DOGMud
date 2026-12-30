package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

const testBankMaterialId = 49020

// seedBankMaterialTemplate registers a tiered component template for bank
// storage material migration tests.
func seedBankMaterialTemplate(t *testing.T) {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		testBankMaterialId: {
			ItemId:       testBankMaterialId,
			Name:         "Iron Ore",
			Type:         items.Object,
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
	}))
}

// staleBankMaterial builds a plain banked material with a stale Spec override.
func staleBankMaterial() items.Item {
	return items.Item{
		UUID:   items.NewItemUUID(),
		ItemId: testBankMaterialId,
		Spec: &items.ItemSpec{
			ItemId:      testBankMaterialId,
			Name:        "Iron Ore",
			Type:        items.Object,
			IsComponent: true,
			Value:       1,
		},
	}
}

// TestStorageMigrateLegacyMaterials_ReachesSlotsAndLegacyItems verifies that
// Storage.MigrateLegacyMaterials sweeps both canonical Slots and legacy Items,
// preserves customized items, handles nil safely, and is idempotent.
func TestStorageMigrateLegacyMaterials_ReachesSlotsAndLegacyItems(t *testing.T) {
	seedBankMaterialTemplate(t)

	var nilStorage *Storage
	if nilStorage.MigrateLegacyMaterials() {
		t.Fatal("nil Storage.MigrateLegacyMaterials() = true, want false")
	}

	crafted := staleBankMaterial()
	crafted.CraftedData = &items.CraftedMeta{CraftStage: "intermediate"}

	s := &Storage{
		Slots: []StorageSlot{
			{Item: staleBankMaterial(), Count: 3},
			{Item: crafted, Count: 1},
		},
		Items: []items.Item{staleBankMaterial()},
	}

	if !s.MigrateLegacyMaterials() {
		t.Fatal("first Storage.MigrateLegacyMaterials() = false, want true")
	}
	if s.Slots[0].Item.Spec != nil {
		t.Error("slot material Spec was not cleared")
	}
	if s.Slots[1].Item.Spec == nil {
		t.Error("crafted slot material Spec was cleared, want preserved")
	}
	if s.Items[0].Spec != nil {
		t.Error("legacy Storage.Items material Spec was not cleared")
	}

	if s.MigrateLegacyMaterials() {
		t.Fatal("second Storage.MigrateLegacyMaterials() = true, want false (idempotent)")
	}
}
