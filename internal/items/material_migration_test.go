package items

import (
	"bytes"
	"testing"
)

const (
	testLegacyMatID     = 49001
	testNonCompItemID   = 49002
	testZeroTierMatID   = 49003
	testLegacyMatValOld = 1
	testLegacyMatValNew = 5
)

// seedMaterialMigrationTemplates registers test item templates for legacy
// material migration tests and restores the global catalog on cleanup.
func seedMaterialMigrationTemplates(t *testing.T) {
	t.Helper()
	t.Cleanup(SeedItemsForTest(map[int]*ItemSpec{
		testLegacyMatID: {
			ItemId:       testLegacyMatID,
			Name:         "Iron Ore",
			Type:         Object,
			IsComponent:  true,
			MaterialTier: 1,
			Value:        testLegacyMatValNew,
		},
		testNonCompItemID: {
			ItemId:       testNonCompItemID,
			Name:         "Iron Sword",
			Type:         Weapon,
			Subtype:      Slashing,
			IsComponent:  false,
			MaterialTier: 1,
			Value:        50,
		},
		testZeroTierMatID: {
			ItemId:       testZeroTierMatID,
			Name:         "Untiered Scrap",
			Type:         Object,
			IsComponent:  true,
			MaterialTier: 0,
			Value:        2,
		},
	}))
}

// legacyMaterialWithStaleSpec constructs a plain legacy material instance
// carrying a stale overrides Spec.
func legacyMaterialWithStaleSpec(itemId int) Item {
	return Item{
		UUID:   NewItemUUID(),
		ItemId: itemId,
		Spec: &ItemSpec{
			ItemId:      itemId,
			Name:        "Iron Ore",
			Type:        Object,
			IsComponent: true,
			Value:       testLegacyMatValOld,
		},
	}
}

// TestMigrateLegacyMaterial_ClearsStaleSpecAndIsIdempotent verifies that a
// plain legacy material with a stale Spec has Spec cleared to nil on the first
// pass and is a no-op on subsequent passes.
func TestMigrateLegacyMaterial_ClearsStaleSpecAndIsIdempotent(t *testing.T) {
	seedMaterialMigrationTemplates(t)

	it := legacyMaterialWithStaleSpec(testLegacyMatID)
	if !MigrateLegacyMaterial(&it) {
		t.Fatal("first MigrateLegacyMaterial call returned false, want true")
	}
	if it.Spec != nil {
		t.Fatalf("Spec = %+v, want nil after migration", it.Spec)
	}
	if got := it.GetSpec().Value; got != testLegacyMatValNew {
		t.Errorf("GetSpec().Value = %d, want live template value %d", got, testLegacyMatValNew)
	}
	if MigrateLegacyMaterial(&it) {
		t.Fatal("second MigrateLegacyMaterial call returned true, want false (idempotent)")
	}
}

// TestMigrateLegacyMaterial_PreservesCustomizedAndNonMaterialItems verifies
// that affixed, crafted, enchanted, blob, quest-given, bauble, non-component,
// untiered, nil, and invalid-id items are left untouched.
func TestMigrateLegacyMaterial_PreservesCustomizedAndNonMaterialItems(t *testing.T) {
	seedMaterialMigrationTemplates(t)

	if MigrateLegacyMaterial(nil) {
		t.Fatal("MigrateLegacyMaterial(nil) = true, want false")
	}

	cases := []struct {
		name string
		item Item
	}{
		{
			name: "zero ItemId",
			item: Item{ItemId: 0, Spec: &ItemSpec{Value: 1}},
		},
		{
			name: "nil Spec",
			item: Item{ItemId: testLegacyMatID, Spec: nil},
		},
		{
			name: "affixed",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.Affixed = true
				return it
			}(),
		},
		{
			name: "crafted",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.CraftedData = &CraftedMeta{CraftStage: "intermediate"}
				return it
			}(),
		},
		{
			name: "enchanted type",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.EnchantType = "keen"
				return it
			}(),
		},
		{
			name: "enchanted tier",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.EnchantTier = 1
				return it
			}(),
		},
		{
			name: "blob",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.Blob = "custom-script-data"
				return it
			}(),
		},
		{
			name: "quest given",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.QuestGiven = true
				return it
			}(),
		},
		{
			name: "bauble",
			item: func() Item {
				it := legacyMaterialWithStaleSpec(testLegacyMatID)
				it.Bauble = "bauble-123"
				return it
			}(),
		},
		{
			name: "non-component",
			item: legacyMaterialWithStaleSpec(testNonCompItemID),
		},
		{
			name: "MaterialTier zero",
			item: legacyMaterialWithStaleSpec(testZeroTierMatID),
		},
		{
			name: "unknown template",
			item: legacyMaterialWithStaleSpec(999999),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hadSpec := tc.item.Spec != nil
			if MigrateLegacyMaterial(&tc.item) {
				t.Fatalf("MigrateLegacyMaterial returned true for %s, want false", tc.name)
			}
			if hadSpec && tc.item.Spec == nil {
				t.Fatalf("Spec was cleared for %s, want preserved", tc.name)
			}
		})
	}
}

// TestMigrateLegacyMaterial_MatchesFreshStackIdentity verifies that a migrated
// legacy material produces the exact same stackIdentity as a freshly minted
// items.New(id) standard material so they stack together cleanly.
func TestMigrateLegacyMaterial_MatchesFreshStackIdentity(t *testing.T) {
	seedMaterialMigrationTemplates(t)

	legacy := legacyMaterialWithStaleSpec(testLegacyMatID)
	fresh := New(testLegacyMatID)

	if bytes.Equal(stackIdentity(legacy), stackIdentity(fresh)) {
		t.Fatal("premise broken: stale-Spec legacy material already matches fresh stackIdentity")
	}

	if !MigrateLegacyMaterial(&legacy) {
		t.Fatal("MigrateLegacyMaterial returned false, want true")
	}

	if !bytes.Equal(stackIdentity(legacy), stackIdentity(fresh)) {
		t.Fatalf("migrated stackIdentity does not match freshly minted material:\nlegacy: %x\nfresh:  %x",
			stackIdentity(legacy), stackIdentity(fresh))
	}
	if !SameStack(legacy, fresh) {
		t.Fatal("migrated legacy material does not pass SameStack with freshly minted material")
	}
}

// TestMigrateLegacyMaterials_CountsModifiedAndSkipsNil verifies batch counting
// across mixed items and nil pointers.
func TestMigrateLegacyMaterials_CountsModifiedAndSkipsNil(t *testing.T) {
	seedMaterialMigrationTemplates(t)

	plain1 := legacyMaterialWithStaleSpec(testLegacyMatID)
	plain2 := legacyMaterialWithStaleSpec(testLegacyMatID)
	crafted := legacyMaterialWithStaleSpec(testLegacyMatID)
	crafted.CraftedData = &CraftedMeta{CraftStage: "intermediate"}
	sword := legacyMaterialWithStaleSpec(testNonCompItemID)

	got := MigrateLegacyMaterials([]*Item{nil, &plain1, &crafted, &sword, &plain2, nil})
	if got != 2 {
		t.Fatalf("MigrateLegacyMaterials count = %d, want 2", got)
	}
	if plain1.Spec != nil || plain2.Spec != nil {
		t.Error("expected both plain materials to have Spec cleared")
	}
	if crafted.Spec == nil || sword.Spec == nil {
		t.Error("expected crafted and non-component items to keep Spec")
	}
}
