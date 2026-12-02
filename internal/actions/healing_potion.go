package actions

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/statmods"
)

// IsHealingPotion reports whether it is a potion that restores health when
// drunk (plan 3c, K10): a drinkable potion (spec Type items.Potion, Subtype
// items.Drinkable) one of whose conditions heals by healsHealth. The touch
// deck's potion slot asks it, through FirstHealingPotion.
func IsHealingPotion(it items.Item) bool {
	spec := it.GetSpec()
	if spec.Type != items.Potion || spec.Subtype != items.Drinkable {
		return false
	}
	for _, id := range spec.ConditionIds {
		if healsHealth(conditions.GetConditionSpec(id)) {
			return true
		}
	}
	return false
}

// healsHealth reports whether a condition restores health: a health tick
// with a positive percent, or a positive healthrecovery statmod. A missing
// spec heals nothing.
func healsHealth(c *conditions.ConditionSpec) bool {
	if c == nil {
		return false
	}
	if c.TickPool == string(characters.PoolHealth) && c.TickPercent > 0 {
		return true
	}
	return c.StatMods.Get(string(statmods.HealthRecovery)) > 0
}

// FirstHealingPotion returns the first healing potion char carries in
// quaff's own search order, the bandolier and then the backpack
// (actions.Quaff), and whether there is one. It skips a potion quaff would
// refuse because a worn ambient bandolier already sustains its effect
// (Character.BandolierSustainsAny, drink.go), so the slot never offers one.
func FirstHealingPotion(char *characters.Character) (items.Item, bool) {
	for _, pool := range [][]items.Item{char.PotionItems, char.Items} {
		for _, it := range pool {
			if IsHealingPotion(it) && !char.BandolierSustainsAny(it.GetSpec().ConditionIds) {
				return it, true
			}
		}
	}
	return items.Item{}, false
}
