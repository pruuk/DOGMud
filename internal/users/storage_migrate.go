package users

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// MigrateStorageSlots converts the legacy Storage.Items flat list into the
// new Storage.Slots shape. It is idempotent: if Items is already empty (the
// migration has run before), it returns false without touching Slots.
//
// Called from LoadUser after YAML deserialisation, alongside the character
// migration calls.
//
// Returns true if any data was migrated (caller should mark user dirty).
func (s *Storage) MigrateStorageSlots() bool {
	if len(s.Items) == 0 {
		return false
	}

	for _, itm := range s.Items {
		s.AddItem(itm) // AddItem handles stack folding
	}

	// Clear the legacy field so the next save writes only Slots.
	s.Items = nil

	return true
}

// MigrateDetunedRangedWeapons applies the U10d ranged detune to banked items.
//
// The bank is swept separately from a character's own inventory because it is
// ACCOUNT-scoped: alt characters (<userId>.alts.yaml) each have their own
// inventory but the whole account shares this one Storage.
//
// Unmarked and run every load, for the same reason as the character sweep --
// items.MigrateDetunedBow is idempotent by construction. A run-once marker here
// would permanently strand any pre-detune bow deposited AFTER it was set, which
// is exactly what an un-migrated alt promoted by SwapToAlt would do.
//
// Returns true if any item was modified.
func (s *Storage) MigrateDetunedRangedWeapons() bool {
	if s == nil {
		return false
	}
	return items.MigrateDetunedRangedWeapons(s.AllItemPtrs()) > 0
}

// MigrateLegacyMaterials clears stale Spec overrides from plain legacy
// crafting materials stored in the account's bank (both canonical Slots and
// legacy Items).
//
// Unmarked and run on every load, matching MigrateDetunedRangedWeapons:
// items.MigrateLegacyMaterial is idempotent by construction, and alts share
// this account-scoped Storage so a per-character marker would be wrong.
//
// Returns true if any banked material was modified.
func (s *Storage) MigrateLegacyMaterials() bool {
	if s == nil {
		return false
	}
	return items.MigrateLegacyMaterials(s.AllItemPtrs()) > 0
}

// migrateLoadedUserMaterials sweeps both a loaded character's carried item
// collections and the account's shared bank for plain legacy materials
// carrying stale Spec overrides. Invoked unconditionally on every user load
// path (LoadUser, UserRecord.SwapToAlt, and copyover loadUserById).
func migrateLoadedUserMaterials(char *characters.Character, storage *Storage) {
	if char != nil {
		char.MigrateLegacyMaterials()
	}
	if storage != nil {
		storage.MigrateLegacyMaterials()
	}
}
