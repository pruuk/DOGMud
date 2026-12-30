package items

// MigrateLegacyMaterial clears a stale instance Spec override from a plain
// legacy crafting material so it falls back to its live tiered template and
// stacks cleanly with freshly minted materials.
//
// Customized items (affixed, crafted, enchanted, blob-carrying, quest-given,
// or baubles) and items whose template is not a tiered component are left
// untouched. Returns true if it cleared Spec, false otherwise (idempotent).
func MigrateLegacyMaterial(it *Item) bool {
	if it == nil || it.Spec == nil || it.ItemId <= 0 {
		return false
	}
	if it.Affixed || it.CraftedData != nil || it.EnchantType != "" || it.EnchantTier != 0 ||
		len(it.Blob) > 0 || it.QuestGiven || it.Bauble != "" {
		return false
	}

	tmpl := GetItemSpec(it.ItemId)
	if tmpl == nil || !tmpl.IsComponent || tmpl.MaterialTier <= 0 {
		return false
	}

	it.Spec = nil
	return true
}

// MigrateLegacyMaterials applies MigrateLegacyMaterial to every item pointer
// in ptrs and returns the number of items modified.
//
// Safe to call on any item set, any number of times; callers carry no run-once
// marker because MigrateLegacyMaterial is idempotent by construction.
func MigrateLegacyMaterials(ptrs []*Item) int {
	updated := 0
	for _, ptr := range ptrs {
		if MigrateLegacyMaterial(ptr) {
			updated++
		}
	}
	return updated
}
