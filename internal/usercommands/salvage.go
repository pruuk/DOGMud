package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Salvage handles the `salvage` command — breaks down items for materials.
func Salvage(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	rest = strings.TrimSpace(rest)

	if rest == "" {
		refusal.Prompt(user, "salvage", refusal.What, "salvage <item>")
		return true, nil
	}

	// Already busy? (Activity machine will also reject if not Free.)
	if !user.Character.IsFree() {
		refusal.WhileBusy(user, "salvage")
		return true, nil
	}

	// Try inventory item first (including crafted components in the component
	// bag); fall through to room corpses if no inventory match.
	itm, source, found := findSalvageItem(user.Character, rest)
	if !found {
		corpse, corpseFound := room.FindCorpse(rest, user.Character)
		if !corpseFound {
			user.SendText(messaging.CategoryRefusal,
				`<ansi fg="red">You aren't carrying that, and you can't find a corpse like that here.</ansi>`)
			return true, nil
		}
		return startCorpseSalvage(user, room, corpse)
	}

	// Require the item to be CARRIED rather than worn or wielded.
	//
	// Carried means any container the character is holding it in, not the
	// backpack specifically. StoreItem auto-routes potions and throwables into
	// an equipped bandolier and crafted components into a component bag, so
	// gating on "in your backpack" refused carried items and told the player to
	// "remove" something they were not wearing.
	//
	// Equipped items are still refused: taking a sword apart while holding it
	// is the case this guard is actually for. Plain raw materials in the
	// component bag are also refused by salvageableSourceFor.
	if !salvageableSourceFor(source, itm) {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You need to remove that before you can salvage it.</ansi>`)
		return true, nil
	}

	// Quest gear (#940): a bought copy of the same item goes first, as every
	// way out prefers (characters.FindInBackpackToLetGo). ComponentItems is
	// filtered through crafting.IsSalvageableCraftedItem so a quest copy can
	// never swap to a plain raw material in the component bag.
	itm = boughtCopyFirst(rest, itm,
		user.Character.FindInBackpackToLetGo,
		user.Character.FindInPotionsToLetGo,
		func(name string) (items.Item, bool) {
			return user.Character.FindInComponentsToLetGoWhere(name, crafting.IsSalvageableCraftedItem)
		})

	isSpoiledPotion := salvageSpoiledPotion(itm)

	if !salvageYields(itm) {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You can't find anything useful to salvage from that.</ansi>`)
		return true, nil
	}

	// A quest copy itself is destroyed at once and yields nothing (owner
	// ruling 2026-11-22): no salvage rounds, no roll, no award.
	if itm.IsQuestGiven() {
		user.Character.RemoveItem(itm)
		events.AddToQueue(events.ItemOwnership{UserId: user.UserId, Item: itm, Gained: false})
		user.SendText(messaging.CategoryCraft, fmt.Sprintf(actions.QuestGearSalvageLine, itm.DisplayName()))
		return true, nil
	}

	// Calculate rounds based on gold value via crafting.SalvageTotalGoldValue.
	bal := configs.GetBalanceConfig()
	totalGold := crafting.SalvageTotalGoldValue(itm, isSpoiledPotion)
	rounds := crafting.CalcSalvageRounds(totalGold,
		int(bal.SalvageGoldPerRound), int(bal.SalvageMaxRounds))

	// Transition Activity machine to Salvaging.
	salvageData := activity.SalvagingData{
		ItemUuid:      itm.UUID.String(),
		RoundsTotal:   rounds,
		SpoiledPotion: isSpoiledPotion,
	}
	if err := user.Character.Activity.TransitionToSalvaging(
		salvageData,
		state.TransitionReason{
			Trigger: activity.TriggerSalvageBegin,
			Actor:   state.ActorRef{UserId: user.UserId},
		},
	); err != nil {
		refusal.WhileBusy(user, "salvage")
		return true, nil
	}

	// Salvaging a potion the Vitalis holds takes it out, so it sours (#794);
	// the salvage above already reads it as spoiled.
	if user.Character.RotsOnRemoval(itm) {
		user.SendText(messaging.CategoryWarning, bandolierRotLine(user.Character.Equipment.Belt.DisplayName(), itm))
	}

	user.SendText(messaging.CategoryCraft, fmt.Sprintf(
		`<ansi fg="yellow">You begin carefully disassembling the <ansi fg="itemname">%s</ansi>...</ansi>`,
		itm.DisplayName()))

	return true, nil
}

// startCorpseSalvage initiates a corpse salvage activity. Called from
// Salvage when the player's argument matches a room corpse rather than
// an inventory item.
func startCorpseSalvage(user *users.UserRecord, room *rooms.Room, corpse rooms.Corpse) (bool, error) {

	// Player corpses are out of scope for v1.
	if corpse.MobId <= 0 {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You can't bring yourself to salvage that.</ansi>`)
		return true, nil
	}

	mobSpec := mobs.GetMobSpec(mobs.MobId(corpse.MobId))
	if mobSpec == nil {
		refusal.Failed(user, "salvage", fmt.Errorf("corpse mob %d has no spec", corpse.MobId), "userId", user.UserId)
		return true, nil
	}

	returns := crafting.LookupCorpseSalvage(mobSpec.Groups)
	if len(returns) == 0 {
		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">There's nothing useful to recover here.</ansi>`)
		return true, nil
	}

	// A corpse that still holds loot must be picked clean first — salvaging
	// removes the corpse and would destroy any loot on it.
	if corpse.HasLoot() {
		user.SendText(messaging.CategoryRefusal, `That corpse still has loot on it. Pick it clean first.`)
		return true, nil
	}

	bal := configs.GetBalanceConfig()
	totalGold := crafting.CalcSalvageReturnGoldValue(returns)
	rounds := crafting.CalcSalvageRounds(totalGold,
		int(bal.SalvageGoldPerRound), int(bal.SalvageMaxRounds))

	// Transition Activity machine to Salvaging (corpse variant).
	// ItemUuid is unused for corpse salvage; the corpse is identified
	// via MiscData keys below. RoundsTotal is set for data-shape parity.
	corpseData := activity.SalvagingData{
		ItemUuid:    fmt.Sprintf("corpse:%d", corpse.MobId),
		RoundsTotal: rounds,
	}
	if err := user.Character.Activity.TransitionToSalvaging(
		corpseData,
		state.TransitionReason{
			Trigger: activity.TriggerSalvageBegin,
			Actor:   state.ActorRef{UserId: user.UserId},
		},
	); err != nil {
		refusal.WhileBusy(user, "salvage")
		return true, nil
	}

	// Stash corpse identity for the resolver. The corpse's serial identifies
	// it within the room; mobid + roundCreated no longer does, as two corpses
	// of one mob made in the same round share both (D16). Store as int to
	// avoid type-assertion issues if MiscData ever round-trips through
	// YAML (uint64 can come back coerced).
	if user.Character.MiscData == nil {
		user.Character.MiscData = map[string]any{}
	}
	user.Character.SetMiscData(actions.SalvageCorpseRoundKey, int(corpse.RoundCreated))
	// The serial is the corpse's identity; the pair above only tells apart
	// corpses of different rounds (D16). An int, for the same reason.
	user.Character.SetMiscData(actions.SalvageCorpseSerialKey, int(corpse.Serial))

	// Named by the salvager's sight (#428 review), as loot names it.
	user.SendText(messaging.CategoryCraft, fmt.Sprintf(
		`<ansi fg="yellow">You begin carefully working over the %s...</ansi>`,
		corpseNameFor(user, room, &corpse)))

	return true, nil
}

// NOTE: Salvage resolution happens in hooks/NewRound_UserRoundTick.go resolveSalvage()

// boughtCopyFirst swaps a found quest copy (#940) for an ordinary copy of
// the same item that one of the let-go lookups finds (a handle or an
// explicit count keeps the quest copy, as there). A command that names its
// item through FindItem (salvage, appraise) passes the lookups for the carry
// lists it reads. It returns found when there is no such copy.
func boughtCopyFirst(name string, found items.Item, finders ...func(string) (items.Item, bool)) items.Item {
	if !found.IsQuestGiven() {
		return found
	}
	for _, find := range finders {
		if other, ok := find(name); ok && other.ItemId == found.ItemId && !other.IsQuestGiven() {
			return other
		}
	}
	return found
}

// salvageSpoiledPotion reports whether itm is a potion salvage scrapes for
// binding paste: spoiled or declining. AgingAt, not PotionAging: salvaging
// takes the potion out of any bandolier, and a preserved one rots as it
// leaves (#794).
func salvageSpoiledPotion(itm items.Item) bool {
	if itm.GetSpec().Type != items.Potion {
		return false
	}
	aging := itm.AgingAt(util.GetRoundCount())
	return aging.Ages && (aging.Phase == items.PhaseSpoiled || aging.Phase == items.PhaseDeclining)
}

// findSalvageItem resolves rest across carried and worn inventory via
// Character.FindItem, falling back to staged crafted components in the
// component bag when FindItem misses. Plain raw materials in the component bag
// are never matched.
func findSalvageItem(c *characters.Character, rest string) (items.Item, string, bool) {
	if itm, source, ok := c.FindItem(rest); ok {
		return itm, source, true
	}
	if itm, ok := c.FindInComponentsWhere(rest, crafting.IsSalvageableCraftedItem); ok {
		return itm, characters.InComponentBag, true
	}
	return items.Item{}, "", false
}

// salvageYields reports whether salvage finds anything useful in itm: staged
// crafted provenance with recorded inputs, a legacy recipe output (reverse
// lookup), explicit salvage returns, or a potion gone bad
// (salvageSpoiledPotion). Salvage refuses anything else; the touch deck's
// Items offers Salvage only where it would not (plan 3b-2c).
func salvageYields(itm items.Item) bool {
	if crafting.IsSalvageableCraftedItem(itm) {
		return true
	}
	spec := itm.GetSpec()
	return crafting.GetRecipeByOutputItemId(spec.ItemId) != nil || len(spec.SalvageReturns) > 0 || salvageSpoiledPotion(itm)
}

// salvageableSourceFor reports whether where, the place findSalvageItem says
// itm is in, is one salvage takes from: the backpack, the bandolier, or the
// component bag ONLY when itm is a salvageable staged crafted item
// (crafting.IsSalvageableCraftedItem). Plain raw materials in the component
// bag and worn or wielded items are rejected.
func salvageableSourceFor(where string, itm items.Item) bool {
	switch where {
	case characters.InBackpack, characters.InBandolier:
		return true
	case characters.InComponentBag:
		return crafting.IsSalvageableCraftedItem(itm)
	default:
		return false
	}
}
