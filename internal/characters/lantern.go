package characters

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/conditions"
)

// AdjustableLightRecords returns the active adjustable light-source condition
// records carried by the item in c's light slot (e.g. a hooded lantern).
// Returns nil when the light slot is empty or holds no adjustable light.
func (c *Character) AdjustableLightRecords() []*conditions.Condition {
	if c == nil || c.Equipment.Light.ItemId < 1 {
		return nil
	}
	var recs []*conditions.Condition
	for _, id := range c.Equipment.Light.GetSpec().WornConditionIds {
		spec := conditions.GetConditionSpec(id)
		if spec == nil || !spec.IsLightSource() || !slices.Contains(spec.Flags, conditions.Adjustable) {
			continue
		}
		recs = append(recs, c.Conditions.GetConditions(id)...)
	}
	return recs
}

// HoodedLanternState reports whether c is wearing a hoodable light source
// (AdjustableLightRecords non-empty) and whether its hood is currently closed.
func (c *Character) HoodedLanternState() (hoodable, hooded bool) {
	recs := c.AdjustableLightRecords()
	if len(recs) == 0 {
		return false, false
	}
	return true, recs[0].Hooded
}
