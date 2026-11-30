package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/enchantments"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// enchantingCircle is the station disenchant needs, read here and by the
// touch deck's Craft level (plan 3a-2).
const enchantingCircle = `enchanting_circle`

// Disenchant handles the `disenchant <item>` command (Stage 31.6).
// Strips a Chrysalis enchantment from an item at an enchanting circle.
func Disenchant(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	rest = strings.TrimSpace(rest)
	if rest == "" {
		refusal.Prompt(user, "disenchant", refusal.What, "disenchant <item>")
		return true, nil
	}

	// Must be at an enchanting circle
	if room.Station != enchantingCircle {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You need to be at an enchanting circle to strip an enchantment.</ansi>`)
		return true, nil
	}

	// Find item in inventory
	pMatch, fMatch := items.FindMatchIn(rest, user.Character.Items...)
	targetItem := fMatch
	if targetItem.ItemId < 1 {
		targetItem = pMatch
	}
	if targetItem.ItemId < 1 {
		refusal.NotCarrying(user, rest)
		return true, nil
	}

	// Must have an enchantment
	if !targetItem.HasChrysalisEnchantment() {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">That item has no Chrysalis enchantment to strip.</ansi>`)
		return true, nil
	}

	// Record reservation before stripping
	reservePool := targetItem.ReservePool
	reservePct := enchantments.GetTierReservePct(targetItem.EnchantType, targetItem.EnchantTier, targetItem.GetSpec().Hands)

	// Find the actual item in the slice and strip it
	for i := range user.Character.Items {
		if user.Character.Items[i].ItemId == targetItem.ItemId &&
			user.Character.Items[i].UUID == targetItem.UUID {
			enchantments.StripEnchantment(&user.Character.Items[i])
			break
		}
	}

	// Apply the withdrawal record
	bal := configs.GetBalanceConfig()
	penaltyRounds := int(bal.EnchantRemovalPenaltyRounds)

	// Enchant Withdrawal (condition 123): the pool name rides on Source exactly as
	// the old condition's did; the record's pool_max_pct effect reads the
	// magnitude we pass here. AddConditionMagnitude validates synchronously, so the
	// pool clamp lands before this command returns.
	_ = user.Character.AddConditionMagnitude(conditions.ConditionIdEnchantWithdrawal, penaltyRounds, reservePct, reservePool)

	user.SendText(messaging.CategorySystem, `<ansi fg="magenta">You pry the Chrysalis free. It comes away screaming, a `+
		`soundless wail that reverberates through your bones. The item `+
		`falls silent, stripped of its living power.</ansi>`)
	user.SendText(messaging.CategorySystem, `<ansi fg="red">A sudden emptiness floods through you. Your body aches `+
		`for the connection it has lost. The withdrawal will pass... `+
		`in time.</ansi>`)

	// AddConditionMagnitude applies synchronously and never travels events.Condition, so
	// ApplyConditions' start notice never fires for this record; same reason sleep
	// (15), arrest (88), stun (84) and broken limb (83) read their own start
	// line through AuthoredStartLine instead. Render and send record 123's
	// here, the same door those sites use.
	//
	// ORDER MATTERS: this goes AFTER the two flavour lines above. The record is
	// applied earlier because the pool clamp must land before the command
	// returns, but its line is the CONSEQUENCE of prying the Chrysalis free,
	// so the player has to read the act first.
	if withdrawalSpec := conditions.GetConditionSpec(conditions.ConditionIdEnchantWithdrawal); withdrawalSpec != nil {
		line := withdrawalSpec.AuthoredStartLine(
			user.Character.GetCharacterName(true),
			user.Character.GetCharacterName(false))
		if line != "" {
			user.SendText(messaging.CategoryConditionApply, line)
		}
	}

	return true, nil
}
