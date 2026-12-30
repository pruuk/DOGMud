package characters

import (
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
)

// MigrateLegacyMaterials clears stale Spec overrides from plain legacy
// crafting materials across every item collection Character.WalkItems visits
// (backpack, component bag, potion bandolier, worn equipment, pet inventory,
// and companion packs/gear) and returns the number of items modified.
//
// Deliberately unmarked and idempotent, following MigrateDetunedRangedWeapons:
// items.MigrateLegacyMaterial only clears Spec on plain tiered components and
// is a no-op once Spec is nil, so running on every load lets legacy materials
// arriving later (from mobs, shops, corpses, or alts) migrate cleanly without
// per-character markers.
func (c *Character) MigrateLegacyMaterials() int {
	if c == nil {
		return 0
	}

	ptrs := []*items.Item{}
	c.WalkItems(func(it *items.Item) { ptrs = append(ptrs, it) })

	updated := items.MigrateLegacyMaterials(ptrs)
	if updated > 0 {
		mudlog.Info("MigrateLegacyMaterials", "character", c.Name, "items_updated", updated)
	}
	return updated
}
