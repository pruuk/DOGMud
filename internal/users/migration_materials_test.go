package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// TestLoadUser_MigratesLegacyMaterials verifies that LoadUser clears stale
// Spec overrides on plain legacy materials in both the character's carried
// collections and the shared bank, with no per-character marker blocking
// future sweeps.
func TestLoadUser_MigratesLegacyMaterials(t *testing.T) {
	withUserDataDir(t)
	seedBankMaterialTemplate(t)

	idx := NewUserIndex()
	require.NoError(t, idx.Create())
	require.NoError(t, idx.AddUser(97501, "matloader"))

	u := NewTestUser(97501, "matloader", "Matloader", 97501)
	u.Character.Items = []items.Item{staleBankMaterial()}
	u.Character.ComponentItems = []items.Item{staleBankMaterial()}
	u.ItemStorage = Storage{
		Slots: []StorageSlot{{Item: staleBankMaterial(), Count: 2}},
	}
	require.NoError(t, SaveUser(u))

	loaded, err := LoadUser("matloader", true)
	require.NoError(t, err)
	require.Nil(t, loaded.Character.Items[0].Spec, "backpack material should be migrated on LoadUser")
	require.Nil(t, loaded.Character.ComponentItems[0].Spec, "component bag material should be migrated on LoadUser")
	require.Nil(t, loaded.ItemStorage.Slots[0].Item.Spec, "bank material should be migrated on LoadUser")

	// Unmarked idempotency: a stale legacy material acquired later still migrates on reload.
	loaded.Character.Items = append(loaded.Character.Items, staleBankMaterial())
	loaded.ItemStorage.Slots = append(loaded.ItemStorage.Slots, StorageSlot{Item: staleBankMaterial(), Count: 1})
	require.NoError(t, SaveUser(loaded))

	reloaded, err := LoadUser("matloader", true)
	require.NoError(t, err)
	require.Nil(t, reloaded.Character.Items[1].Spec, "later-acquired material should still migrate on next LoadUser")
	require.Len(t, reloaded.ItemStorage.Slots, 1, "later-deposited bank material should migrate and coalesce into the existing standard stack")
	require.Nil(t, reloaded.ItemStorage.Slots[0].Item.Spec, "coalesced bank material should have nil Spec")
	require.Equal(t, 3, reloaded.ItemStorage.Slots[0].Count, "coalesced bank slot should combine Count (2 + 1)")
}

// TestSwapToAlt_MigratesLegacyMaterials verifies that SwapToAlt migrates stale
// Spec legacy materials on both the promoted alt character and the shared bank.
func TestSwapToAlt_MigratesLegacyMaterials(t *testing.T) {
	withUserDataDir(t)
	seedBankMaterialTemplate(t)

	u := NewTestUser(97502, "matalt", "Mainchar", 97502)
	u.ItemStorage = Storage{
		Slots: []StorageSlot{{Item: staleBankMaterial(), Count: 4}},
	}
	alt := characters.Character{
		Name:           "Orealt",
		Items:          []items.Item{staleBankMaterial()},
		ComponentItems: []items.Item{staleBankMaterial()},
	}
	require.True(t, characters.SaveAlts(u.UserId, []characters.Character{alt}))

	require.True(t, u.SwapToAlt("Orealt"))
	require.Equal(t, "Orealt", u.Character.Name)
	require.Nil(t, u.Character.Items[0].Spec, "alt backpack material should be migrated on SwapToAlt")
	require.Nil(t, u.Character.ComponentItems[0].Spec, "alt component bag material should be migrated on SwapToAlt")
	require.Nil(t, u.ItemStorage.Slots[0].Item.Spec, "shared bank material should be migrated on SwapToAlt")
}

// TestCopyoverReload_MigratesLegacyMaterials verifies that copyover reload via
// loadUserById migrates stale Spec legacy materials on both the restored
// character and the shared bank.
func TestCopyoverReload_MigratesLegacyMaterials(t *testing.T) {
	withUserDataDir(t)
	seedBankMaterialTemplate(t)

	u := NewTestUser(97503, "matcopy", "Copychar", 97503)
	u.Character.Items = []items.Item{staleBankMaterial()}
	u.ItemStorage = Storage{
		Slots: []StorageSlot{{Item: staleBankMaterial(), Count: 5}},
	}
	require.NoError(t, SaveUser(u))

	got, err := loadUserById(u.UserId)
	require.NoError(t, err)
	require.Nil(t, got.Character.Items[0].Spec, "character material should be migrated on copyover reload")
	require.Nil(t, got.ItemStorage.Slots[0].Item.Spec, "bank material should be migrated on copyover reload")
}
