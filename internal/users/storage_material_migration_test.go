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

// TestStorageMigrateLegacyMaterials_CompactsDuplicateStackableSlots verifies
// that a migrated stale-Spec material stack coalesces with an existing freshly
// minted standard stack of the same ItemId into a single StorageSlot with
// combined Count, while identical non-stackable gear slots stay separate.
func TestStorageMigrateLegacyMaterials_CompactsDuplicateStackableSlots(t *testing.T) {
	const testBankGearId = 49021
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		testBankMaterialId: {
			ItemId:       testBankMaterialId,
			Name:         "Iron Ore",
			Type:         items.Object,
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
		testBankGearId: {
			ItemId: testBankGearId,
			Name:   "Iron Longsword",
			Type:   items.Weapon,
			Value:  25,
		},
	}))

	fresh := items.New(testBankMaterialId)
	sword1 := items.New(testBankGearId)
	sword2 := items.New(testBankGearId)

	s := &Storage{
		Slots: []StorageSlot{
			{Item: staleBankMaterial(), Count: 3},
			{Item: sword1, Count: 1},
			{Item: fresh, Count: 4},
			{Item: sword2, Count: 1},
		},
	}

	if !s.MigrateLegacyMaterials() {
		t.Fatal("first Storage.MigrateLegacyMaterials() = false, want true")
	}
	if len(s.Slots) != 3 {
		t.Fatalf("len(s.Slots) = %d, want 3 (2 material slots coalesced into 1, 2 weapons kept separate)", len(s.Slots))
	}
	if s.Slots[0].Item.ItemId != testBankMaterialId || s.Slots[0].Item.Spec != nil || s.Slots[0].Count != 7 {
		t.Errorf("Slots[0] = {ItemId:%d, Spec:%v, Count:%d}, want {ItemId:%d, Spec:nil, Count:7}",
			s.Slots[0].Item.ItemId, s.Slots[0].Item.Spec, s.Slots[0].Count, testBankMaterialId)
	}
	if s.Slots[1].Item.ItemId != testBankGearId || s.Slots[1].Count != 1 {
		t.Errorf("Slots[1] = {ItemId:%d, Count:%d}, want non-stackable weapon Count=1", s.Slots[1].Item.ItemId, s.Slots[1].Count)
	}
	if s.Slots[2].Item.ItemId != testBankGearId || s.Slots[2].Count != 1 {
		t.Errorf("Slots[2] = {ItemId:%d, Count:%d}, want second non-stackable weapon Count=1", s.Slots[2].Item.ItemId, s.Slots[2].Count)
	}

	if s.MigrateLegacyMaterials() {
		t.Fatal("second Storage.MigrateLegacyMaterials() = true, want false (idempotent)")
	}
}
