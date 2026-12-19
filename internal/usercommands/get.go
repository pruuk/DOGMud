package usercommands

import (
	"errors"
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parser"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// getAllMatchingFromFloor picks up every item on the floor matching itemName,
// reporting the sweep as a single summary line rather than one line per item.
//
// Shared by the two spellings that mean the same thing: "get all.<name>" (dot
// form) and "get all <name>" (space form). It exists so those two cannot drift
// apart, which is exactly what went wrong before: only the dot form filtered,
// and the space form fell through to "grab the entire floor".
//
// Stops early on an exploding item (never swept up by accident; actions.TakeFloorItem
// refuses it) and on the first item the character cannot carry.
func getAllMatchingFromFloor(user *users.UserRecord, room *rooms.Room, itemName string) {
	// A household's bauble is never swept up: taking it is theft, and only
	// `steal <name>` attempts that. Each one the name matches is left, and
	// said so, once; the sweep goes on past it to everything else.
	left := 0
	var fixed []items.Item // fixtures the name matches: never swept (lighting 5e)
	for _, it := range room.Items {
		part, full := it.NameMatch(itemName, true)
		if !part && !full {
			continue
		}
		if it.IsFixture() {
			fixed = append(fixed, it)
			continue
		}
		if !it.BaubleBelongsTo(room.RoomId) {
			continue
		}
		leaveHouseholdBauble(user, it)
		left++
	}

	picked := 0
	for {
		matchItem, found := takeableOnFloor(room, itemName)
		if !found {
			break
		}

		err := actions.TakeFloorItem(&actions.UserActor{User: user, Room: room}, matchItem, false)
		if errors.Is(err, actions.ErrExploding) || errors.Is(err, actions.ErrTooDark) {
			break
		}
		user.Character.CancelConditionsWithFlag(conditions.Hidden)
		if err != nil {
			user.SendText(messaging.CategoryRefusal,
				fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
			)
			break
		}
		picked++
	}
	if picked == 0 {
		switch {
		case left > 0:
		case len(fixed) > 0:
			// The name only matched what is fixed in place: say so rather
			// than deny there is anything there.
			fixedInPlace(user, fixed[0])
		default:
			refusal.NotHereThing(user)
		}
		return
	}
	user.SendText(messaging.CategorySystem, fmt.Sprintf(`You pick up %s.`, itemCount(picked)))
	room.SendTextVisual(messaging.CategoryLoot,
		fmt.Sprintf(`<ansi fg="username">%s</ansi> picks up some items.`, user.Character.Name),
		user.UserId,
	)
	sendEncumbranceWarning(user)
}

// itemCount words a count of items for a sweep's summary line: "1 item",
// "2 items" (#409: "item(s)" read machine-made).
func itemCount(n int) string {
	if n == 1 {
		return `1 item`
	}
	return fmt.Sprintf(`%d items`, n)
}

// overloadedCarryLine refuses a pickup the player cannot carry: get, a take
// from a pet or a container, and loot. The item name arrives untagged.
const overloadedCarryLine = `You can't carry the <ansi fg="itemname">%s</ansi>. You're already overloaded!`

func Get(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	// Can't pick things up if you can't see anything at all (the shared
	// rule, actions.TooDarkToGet). Asked here, first, so the container,
	// corpse and bag branches below stay refused in the dark too.
	if actions.TooDarkToGet(&actions.UserActor{User: user, Room: room}) {
		user.SendText(messaging.CategoryRefusal, "You can't see anything to pick up!")
		return true, nil
	}

	args := util.SplitButRespectQuotes(strings.ToLower(rest))

	if len(args) == 0 {
		refusal.Prompt(user, "get", refusal.What, "get <item>")
		return true, nil
	}

	// De-quote `rest` so it matches the quote-stripped `args`. The floor/noun
	// lookups below use `rest` directly; without this, `get "iron sword"` would
	// carry the literal quote characters and never match. Case-preserving and a
	// no-op for unquoted input.
	rest = strings.Join(util.SplitButRespectQuotes(rest), " ")

	// Sealed crate short-circuit — players can't `get` from it.
	if len(args) > 0 && room.MatchesSealedCrate(strings.ToLower(args[len(args)-1])) {
		user.SendText(messaging.CategoryRefusal, `The shipping crate is sealed and bound for the caravan; you can't get into it.`)
		return true, nil
	}

	if args[0] == "all" {

		// get all bag/case/pouch — move everything from component bag to backpack
		if len(args) >= 2 {
			allLastArg := args[len(args)-1]
			if allLastArg == "bag" || allLastArg == "case" || allLastArg == "pouch" || allLastArg == "components" {
				if len(user.Character.ComponentItems) == 0 {
					user.SendText(messaging.CategoryRefusal, `Your component bag is empty.`)
				} else {
					ct := len(user.Character.ComponentItems)
					user.Character.Items = append(user.Character.Items, user.Character.ComponentItems...)
					user.Character.ComponentItems = nil
					user.SendText(messaging.CategorySystem, fmt.Sprintf(`You move %s from your component bag to your backpack.`, itemCount(ct)))
				}
				return true, nil
			}
			if allLastArg == "bandolier" || allLastArg == "potions" {
				if len(user.Character.PotionItems) == 0 {
					user.SendText(messaging.CategoryRefusal, `Your bandolier is empty.`)
				} else {
					ct := len(user.Character.PotionItems)
					var rotted []items.Item
					for _, p := range user.Character.PotionItems {
						if user.Character.RotsOnRemoval(p) {
							rotted = append(rotted, p)
						}
					}
					user.Character.Items = append(user.Character.Items, user.Character.PotionItems...)
					user.Character.PotionItems = nil
					user.SendText(messaging.CategorySystem, fmt.Sprintf(`You move %d potion(s) from your bandolier to your backpack.`, ct))
					for _, p := range rotted {
						user.SendText(messaging.CategoryWarning, bandolierRotLine(user.Character.Equipment.Belt.DisplayName(), p))
					}
				}
				return true, nil
			}
		}

		// get all <container> — grab everything from a specific container
		if len(args) >= 2 {
			cName := room.FindVisibleContainerByName(characterOf(user), args[len(args)-1])
			if cName != `` {
				container := room.Containers[cName]
				if container.Gold > 0 {
					Get(fmt.Sprintf("gold %s", cName), user, room, flags)
				}
				if len(container.Items) > 0 {
					iCopies := append([]items.Item{}, container.Items...)
					for _, item := range iCopies {
						Get(fmt.Sprintf("%s %s", item.Name(), cName), user, room, flags)
					}
				}
				if container.Gold < 1 && len(container.Items) < 1 {
					user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`There's nothing in the <ansi fg="container">%s</ansi>.`, cName))
				}
				return true, nil
			}
		}

		// get all <corpse> — sweep every item + gold from a corpse's loot.
		// Corpses aren't room Containers, so FindContainerByName above misses
		// them; resolve via parser.SplitTrailingContainer (FindCorpseIndex
		// underneath) and take from THAT corpse through
		// the same helpers as `get <item> from <corpse>`, so each item flows
		// through the loot-mode gate. Never re-resolve it by its full name:
		// below clear sight the lookup refuses the name, and the refusal
		// would print it (#435).
		// The corpse is the whole trailing span, as `get <item> <corpse>`
		// resolves it (the parser split below), not the last word: that made
		// `get all lookout corpse` sweep whichever corpse was newest (#217).
		if len(args) >= 2 {
			if _, cm, ok := parser.SplitTrailingContainer(parser.Scope{User: user, Room: room}, rest); ok && cm.Kind == parser.KindCorpse {
				corpse := &room.Corpses[cm.CorpseIdx]
				if !canLootCorpse(user, corpse) {
					user.SendText(messaging.CategoryRefusal, `This isn't your kill.`)
					return true, nil
				}
				hadGold := corpse.Loot.Gold > 0
				iCopies := append([]items.Item{}, corpse.Loot.Items...)
				if hadGold {
					takeCorpseGold(user, room, corpse)
				}
				for _, item := range iCopies {
					takeCorpseItem(user, room, corpse, item.Name())
				}
				if !hadGold && len(iCopies) == 0 {
					user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`There's nothing left on the %s.`, corpseNameFor(user, room, corpse)))
				}
				return true, nil
			}
		}

		// "get all <name>": the space form of "get all.<name>".
		//
		// Placed LAST inside this block on purpose: every branch above claims a
		// specific meaning for the trailing word (your component bag, your
		// bandolier, a room container, a corpse), and those must keep winning.
		// Only once none of them matched is the trailing word an item name.
		//
		// Without this branch the space form fell straight through to the
		// grab-the-whole-floor fallback below, so "get all stone" hoovered up
		// everything lying in the room, and its mirror "drop all stone" dumped
		// the player's whole inventory. Only the dot form was ever filtered,
		// because util.GetMatchNumber understands "all.stone" and not
		// "all stone".
		if len(args) >= 2 {
			// "get all gold" still means the gold, not an item called gold.
			if len(args) == 2 && args[1] == "gold" {
				// Propagate the delegate's result rather than discarding it: a
				// swallowed error here would report success on a failed get.
				return Get(`gold`, user, room, flags)
			}
			getAllMatchingFromFloor(user, room, strings.Join(args[1:], " "))
			return true, nil
		}

		// get all — grab everything from the floor
		// offered counts what the sweep answered for, so a floor with
		// nothing to take still gets a reply (#409).
		offered := 0
		if room.Gold > 0 {
			offered++
			Get(`gold`, user, room, flags)
		}

		if len(room.Items) > 0 {
			iCopies := append([]items.Item{}, room.Items...)

			for _, item := range iCopies {
				// A fixture is part of the room: a sweep passes it without a
				// word (lighting 5e).
				if item.IsFixture() {
					continue
				}
				offered++
				// Never by accident: see getAllMatchingFromFloor.
				if item.BaubleBelongsTo(room.RoomId) {
					leaveHouseholdBauble(user, item)
					continue
				}
				Get(item.Name(), user, room, flags)
			}
		}

		if offered == 0 {
			user.SendText(messaging.CategoryRefusal, `There is nothing here to pick up.`)
		}

		return true, nil
	}

	// Handle "get all.item" — pick up all matching items from the floor
	{
		itemName, matchNum := util.GetMatchNumber(args[0])
		if matchNum == -1 {
			getAllMatchingFromFloor(user, room, itemName)
			return true, nil
		}
	}

	getFromStash := false
	containerName := ``
	petUserId := 0
	corpseIdx := -1

	if len(args) >= 2 {
		// Detect "stash" or "from stash" at end and remove it
		if args[len(args)-1] == "stash" {
			getFromStash = true
			if args[len(args)-2] == "from" {
				rest = strings.Join(args[0:len(args)-2], " ")
			} else {
				rest = strings.Join(args[0:len(args)-1], " ")
			}
		}

		if args[len(args)-1] == "ground" {
			getFromStash = false
			if args[len(args)-2] == "from" {
				rest = strings.Join(args[0:len(args)-2], " ")
			} else {
				rest = strings.Join(args[0:len(args)-1], " ")
			}
		}

		// Check for "get X from bag/case/pouch/bandolier" — pull from component bag or bandolier
		lastArg := args[len(args)-1]
		isBagGet := lastArg == "bag" || lastArg == "case" || lastArg == "pouch" || lastArg == "components"
		isBandolierGet := lastArg == "bandolier" || lastArg == "potions"

		// Without an explicit "from", `get X bandolier` (or bag/pouch/case) is
		// ambiguous: it can mean "pull X from your bandolier", OR it can be an
		// item whose name simply ends in a container keyword (e.g. "Vitalis
		// Bandolier"). Prefer a real floor item in that case so such items stay
		// pickupable — both directly and via `get all`'s per-item recursion.
		explicitFrom := len(args) >= 3 && args[len(args)-2] == "from"
		if (isBagGet || isBandolierGet) && !explicitFrom {
			if _, onFloor := room.FindOnFloor(strings.Join(args, " "), getFromStash); onFloor {
				isBagGet = false
				isBandolierGet = false
			}
		}

		if isBagGet || isBandolierGet {
			if explicitFrom {
				rest = strings.Join(args[0:len(args)-2], " ")
			} else {
				rest = strings.Join(args[0:len(args)-1], " ")
			}

			var sourceItems *[]items.Item
			var label string
			if isBagGet {
				sourceItems = &user.Character.ComponentItems
				label = "component bag"
			} else {
				sourceItems = &user.Character.PotionItems
				label = "bandolier"
			}

			// A handle (the touch deck's Take out names a pile) is that item
			// and never falls through to a name.
			foundItem, _, isHandle := items.FindHandleIn(rest, *sourceItems, user.Character.SpoiledNow())
			if !isHandle {
				closeMatch, exactMatch := items.FindMatchIn(rest, *sourceItems...)
				foundItem = exactMatch
				if foundItem.ItemId == 0 {
					foundItem = closeMatch
				}
			}

			if foundItem.ItemId == 0 {
				refusal.NotCarrying(user, rest)
				return true, nil
			}

			// A preserving bandolier's potion rots as it leaves (#794).
			rots := isBandolierGet && user.Character.RotsOnRemoval(foundItem)

			// Remove from source and add to backpack
			for j := len(*sourceItems) - 1; j >= 0; j-- {
				if (*sourceItems)[j].Equals(foundItem) {
					*sourceItems = append((*sourceItems)[:j], (*sourceItems)[j+1:]...)
					break
				}
			}
			user.Character.Items = append(user.Character.Items, foundItem)
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You move the <ansi fg="itemname">%s</ansi> from your %s to your backpack.`, foundItem.DisplayName(), label))
			if rots {
				user.SendText(messaging.CategoryWarning, bandolierRotLine(user.Character.Equipment.Belt.DisplayName(), foundItem))
			}
			return true, nil
		}

		// Composition detection (Stage 1): the parser owns "is the trailing span
		// a container / corpse, and what's the item span?" — replacing the old
		// last-word-only ladder that mis-split multi-word container/corpse names
		// (the site of the corpse-loot bug). Branch bodies below (gates +
		// transfer) are unchanged.
		scope := parser.Scope{User: user, Room: room}
		if itemPart, cm, ok := parser.SplitTrailingContainer(scope, rest); ok {
			switch cm.Kind {
			case parser.KindRoomContainer:
				// Preserve the hidden-container discovery gate: only claim the
				// container if it's visible or already discovered.
				if room.ContainerVisibleTo(characterOf(user), cm.ContainerName) {
					containerName = cm.ContainerName
					getFromStash = false
					rest = itemPart
				}
			case parser.KindCorpse:
				corpseIdx = cm.CorpseIdx
				getFromStash = false
				rest = itemPart
			}
		}

		//
		// Look for any pets in the room — only if no container/corpse claimed the
		// trailing target. Kept as-is to preserve the literal "pet" keyword case
		// that the parser's name-based pet lookup doesn't cover.
		//
		// The own pet is always at hand; another player's pet is a typed
		// name, found only at full sight of its owner (#454), so below that
		// `get x from <their pet>` reads as if no pet were there.
		if containerName == `` && corpseIdx < 0 {
			if ownPetNamed(args[len(args)-1], user) {
				petUserId = user.UserId
			} else {
				petUserId = petOwnerInSight(args[len(args)-1], user, room)
			}
			if petUserId > 0 {

				if petUserId != user.UserId {
					user.SendText(messaging.CategoryRefusal, `You can only take things from your own pet.`)
					return true, nil
				}

				getFromStash = false
				if petUser := users.GetByUserId(petUserId); petUser != nil {

					if args[len(args)-2] == "from" {
						rest = strings.Join(args[0:len(args)-2], " ")
					} else {
						rest = strings.Join(args[0:len(args)-1], " ")
					}
				}
			}
		}
	}

	//
	// Corpse loot: operate on a POINTER into room.Corpses so mutations to
	// the loot container (item removal, gold drawdown) persist in place.
	//
	if corpseIdx >= 0 {
		corpse := &room.Corpses[corpseIdx]

		// Ownership/mode gate: enforces kill ownership and party loot mode.
		if !canLootCorpse(user, corpse) {
			user.SendText(messaging.CategoryRefusal, `This isn't your kill.`)
			return true, nil
		}

		// rest is the item span with "from <corpse>" removed; only the bare
		// word is the gold. "gold wire" is an item (#269).
		if strings.EqualFold(strings.TrimSpace(rest), `gold`) {
			takeCorpseGold(user, room, corpse)
			return true, nil
		}

		takeCorpseItem(user, room, corpse, rest)
		return true, nil
	}

	if petUserId == user.UserId {

		matchItem, found := user.Character.Pet.FindItem(rest)
		if !found {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You can't find a %s carried by %s.`, refusal.Echo(rest), user.Character.Pet.DisplayName()))
		} else {

			if user.Character.Pet.RemoveItem(matchItem) {
				if !acquire.AcquireItem(user, matchItem, acquire.AcquireGet) {
					user.SendText(messaging.CategoryRefusal,
						fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
					)
					// Back to the pet; should it refuse too, the item falls
					// at the player's feet rather than vanishing (#696).
					// Quest gear fades rather than fall (#940), its line
					// after the refusal that explains it.
					if !user.Character.Pet.StoreItem(matchItem) &&
						!actions.FadeQuestGivenOffHand(user.Character, user.UserId, 0, matchItem, room) {
						room.AddItem(matchItem, false)
					}
				} else {

					user.SendText(messaging.CategorySystem,
						fmt.Sprintf(`You remove %s<ansi fg="itemname">%s</ansi> from %s.`, items.ArticleFor(matchItem.ItemId, matchItem.DisplayName()), items.MidSentenceName(matchItem.DisplayName()), user.Character.Pet.DisplayName()),
					)
					room.SendTextVisual(messaging.CategoryLoot,
						fmt.Sprintf(`<ansi fg="username">%s</ansi> removes %s<ansi fg="itemname">%s</ansi> from %s...`, user.Character.Name, items.ArticleFor(matchItem.ItemId, matchItem.DisplayName()), items.MidSentenceName(matchItem.DisplayName()), user.Character.Pet.DisplayName()),
						user.UserId,
					)

					// Check encumbrance and warn player
					sendEncumbranceWarning(user)
				}

			}
		}

		return true, nil

	}

	if containerName != `` {
		container := room.Containers[containerName]

		// A locked container surrenders nothing until it is unlocked or picked.
		// Mirrors the gate every sibling command applies (look.go, put.go,
		// lock.go, unlock.go, picklock.go).
		if container.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`The <ansi fg="container">%s</ansi> is locked.`, containerName))
			return true, nil
		}

		// rest is the item span with "from <container>" removed; only the bare
		// word is the gold. "gold wire" is an item (#269).
		if strings.EqualFold(strings.TrimSpace(rest), `gold`) {

			if container.Gold < 1 {
				user.SendText(messaging.CategoryRefusal, "There's no gold to grab.")
			} else {

				user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

				goldAmt := container.Gold
				user.Character.Gold += goldAmt
				container.Gold -= goldAmt
				room.Containers[containerName] = container

				events.AddToQueue(events.EquipmentChange{
					UserId:     user.UserId,
					GoldChange: -goldAmt,
				})

				user.SendText(messaging.CategorySystem,
					fmt.Sprintf(`You pick up <ansi fg="gold">%s gold</ansi> from the <ansi fg="container">%s</ansi>.`, util.FormatNumber(goldAmt), containerName),
				)
				room.SendTextVisual(messaging.CategoryLoot,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> picks up some <ansi fg="gold">gold</ansi> from the <ansi fg="container">%s</ansi>.`, user.Character.Name, containerName),
					user.UserId,
				)
			}

			return true, nil
		}

		matchItem, found := container.FindItem(rest)

		if !found {
			refusal.NotHereThing(user)
		} else {

			user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

			// Trigger onFound event
			if acquire.AcquireItem(user, matchItem, acquire.AcquireGet) {

				// Swap the item location
				container.RemoveItem(matchItem)
				room.Containers[containerName] = container

				user.SendText(messaging.CategorySystem,
					fmt.Sprintf(`You take the <ansi fg="itemname">%s</ansi> from the <ansi fg="container">%s</ansi>.`, matchItem.DisplayName(), containerName),
				)
				room.SendTextVisual(messaging.CategoryLoot,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> picks up the <ansi fg="itemname">%s</ansi> from the <ansi fg="container">%s</ansi>...`, user.Character.Name, matchItem.DisplayName(), containerName),
					user.UserId,
				)

				// Check encumbrance and warn player
				sendEncumbranceWarning(user)

				return true, nil

			} else {
				user.SendText(messaging.CategoryRefusal,
					fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
				)
			}

		}

	} else {

		// Only the bare word is the gold pile. "gold wire" is an item, and
		// `get all` arrives here with each item's name (#269).
		if strings.EqualFold(strings.TrimSpace(rest), `gold`) {

			if room.Gold < 1 {
				user.SendText(messaging.CategoryRefusal, "There's no gold to grab.")
			} else {

				user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

				goldAmt := room.Gold
				if err := actions.GetGoldFromFloor(&actions.UserActor{User: user, Room: room}, goldAmt); err == nil {
					events.AddToQueue(events.EquipmentChange{
						UserId:     user.UserId,
						GoldChange: -goldAmt,
					})

					user.SendText(messaging.CategorySystem,
						fmt.Sprintf(`You pick up <ansi fg="gold">%s gold</ansi>.`, util.FormatNumber(goldAmt)),
					)
					room.SendTextVisual(messaging.CategoryLoot,
						fmt.Sprintf(`<ansi fg="username">%s</ansi> picks up some <ansi fg="gold">gold</ansi>.`, user.Character.Name),
						user.UserId,
					)
				}
			}

			return true, nil
		}

		// Check whether the user has an item in their inventory that matches
		var matchItem items.Item
		var found bool

		// First try the requested source (floor or stash). The shared pickup
		// runs every gate: dark, exploding, a household's bauble, capacity.
		{
			result := actions.GetItemFromFloor(&actions.UserActor{User: user, Room: room}, rest, getFromStash)
			if result.Found {
				matchItem = result.Item
				found = true
				switch {
				case errors.Is(result.Err, actions.ErrExploding):
					user.SendText(messaging.CategoryRefusal, `You can't pick that up, it's about to explode!`)
					return true, nil
				case errors.Is(result.Err, actions.ErrFixture):
					fixedInPlace(user, matchItem)
					return true, nil
				case errors.Is(result.Err, actions.ErrHouseholdBauble):
					// A bauble found in this household belongs to it.
					// `get` never commits a crime: the shared pickup
					// refuses it for every taker, and this names the
					// steal command, which is the theft.
					user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
						`The <ansi fg="itemname">%s</ansi> belongs to this household. Try <ansi fg="command">steal %s</ansi>.`,
						matchItem.DisplayName(), stealWord(matchItem)))
					return true, nil
				case result.Err != nil:
					// Capacity exceeded: item was rolled back to floor
					user.SendText(messaging.CategoryRefusal,
						fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
					)
					return true, nil
				}
			}
		}

		// Check if user is specifying an item they stashed (auto-detect)
		if !found && !getFromStash {
			stashItemMatch, stashFound := room.FindOnFloor(rest, true)
			if stashFound && stashItemMatch.StashedBy == user.UserId {
				getFromStash = true
				result := actions.GetItemFromFloor(&actions.UserActor{User: user, Room: room}, rest, true)
				if result.Found {
					found = true
					matchItem = result.Item
					if errors.Is(result.Err, actions.ErrExploding) {
						user.SendText(messaging.CategoryRefusal, `You can't pick that up, it's about to explode!`)
						return true, nil
					}
					if result.Err != nil {
						user.SendText(messaging.CategoryRefusal,
							fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
						)
						return true, nil
					}
					// Clear stash owner tag on the in-inventory copy
					for i, inv := range user.Character.Items {
						if inv.Equals(matchItem) && inv.StashedBy == user.UserId {
							user.Character.Items[i].StashedBy = 0
							matchItem = user.Character.Items[i]
							break
						}
					}
				}
			}
		}

		if found {
			user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

			if getFromStash {
				user.SendText(messaging.CategorySystem,
					fmt.Sprintf(`You dig out the <ansi fg="itemname">%s</ansi> from where it was stashed.`, matchItem.DisplayName()),
				)
				room.SendTextVisual(messaging.CategoryLoot,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> digs around in the area and picks something up...`, user.Character.Name),
					user.UserId,
				)
			} else {
				user.SendText(messaging.CategorySystem,
					fmt.Sprintf(`You pick up the <ansi fg="itemname">%s</ansi>.`, matchItem.DisplayName()),
				)
				room.SendTextVisual(messaging.CategoryLoot,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> picks up the <ansi fg="itemname">%s</ansi>...`, user.Character.Name, matchItem.DisplayName()),
					user.UserId,
				)
			}

			// Check encumbrance and warn player
			sendEncumbranceWarning(user)

			return true, nil
		}

		//
		// Look for any nouns in the room info
		//
		foundNoun, _ := room.FindNoun(rest)
		if len(foundNoun) > 0 {

			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You can't get %s`, rooms.NounWithTheLit(foundNoun)))
			room.SendTextVisual(messaging.CategoryLoot, fmt.Sprintf(`<ansi fg="username">%s</ansi> is grasping at the air.`, user.Character.Name), user.UserId)

			return true, nil
		}

	}

	if _, corpseFound := room.FindCorpse(rest, user.Character); corpseFound {
		user.SendText(messaging.CategoryRefusal, `You can't pick up corpses. What would people think?`)
		return true, nil
	}

	containerName = room.FindVisibleContainerByName(characterOf(user), rest)
	if containerName != `` {
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`You can't pick up the <ansi fg="container">%s</ansi>. Try looking at it.`, containerName))
	} else {
		refusal.NotHereThing(user)
	}

	return true, nil
}

// sendEncumbranceWarning checks the player's encumbrance level and sends appropriate warnings
func sendEncumbranceWarning(user *users.UserRecord) {
	weight := user.Character.GetCarriedWeight()
	capacity := user.Character.CarryCapacity()
	encPct := weight / capacity

	if encPct >= 2.0 {
		user.SendText(messaging.CategorySystem, `<ansi fg="red-bold">You are severely overloaded!</ansi> Your combat and movement are heavily penalized.`)
	} else if encPct >= 1.5 {
		user.SendText(messaging.CategorySystem, `<ansi fg="red">You are heavily encumbered.</ansi> Your combat and movement are significantly penalized.`)
	} else if encPct >= 1.0 {
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow">You are encumbered.</ansi> Your combat and movement are penalized.`)
	} else if encPct >= 0.75 {
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow">You are carrying a moderate load.</ansi>`)
	}
	// No message for light load or unencumbered
}

// canLootCorpse reports whether user is entitled to take loot from corpse.
//
// Kill-ownership gate (corpse-loot redesign Task 8): delegates to the pure,
// unit-tested Corpse.LootAllowed, feeding it the current round. Loot-mode
// round-robin/leaderhold gating (Task 10) layers on top of this.
func canLootCorpse(user *users.UserRecord, corpse *rooms.Corpse) bool {
	return corpse.LootAllowed(user.UserId, util.GetRoundCount())
}

// takeCorpseGold moves a corpse's gold to user. The caller has found the
// corpse and passed canLootCorpse; nothing here re-resolves it by name, so
// `get all <corpse>` works at any sight the lookup itself allowed (#435).
func takeCorpseGold(user *users.UserRecord, room *rooms.Room, corpse *rooms.Corpse) {
	if corpse.Loot.Gold < 1 {
		user.SendText(messaging.CategoryRefusal, "There's no gold to grab.")
		return
	}
	user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

	amt := corpse.Loot.Gold
	corpse.Loot.Gold -= amt
	grantCorpseGold(user, amt)

	user.SendText(messaging.CategorySystem,
		fmt.Sprintf(`You take <ansi fg="gold">%s gold</ansi> from the %s.`, util.FormatNumber(amt), corpseNameFor(user, room, corpse)),
	)
	// Both names hidden per bystander, as loot's room line (#428).
	room.SendTextVisualHidingNames(messaging.CategoryLoot,
		fmt.Sprintf(`<ansi fg="username">%s</ansi> loots some <ansi fg="gold">gold</ansi> from the <ansi fg="mob-corpse">%s</ansi>.`, user.Character.Name, corpse.ObservedName()),
		[]string{user.Character.Name, corpse.Character.Name},
		user.UserId,
	)
}

// takeCorpseItem moves the loot item matching itemName from a corpse to
// user, through the loot-mode gate. Same contract as takeCorpseGold.
func takeCorpseItem(user *users.UserRecord, room *rooms.Room, corpse *rooms.Corpse, itemName string) {
	matchItem, found := corpse.Loot.FindItem(itemName)
	if !found {
		refusal.NotHereThing(user)
		return
	}

	// Loot-mode gate (round-robin / leader-hold): ownership already passed
	// in the caller; this reserves specific items to specific members until
	// the free-for-all timeout.
	if !corpse.CanTakeItem(matchItem.UUID.String(), user.UserId, util.GetRoundCount()) {
		user.SendText(messaging.CategoryRefusal, corpseItemGateMessage(corpse.LootMode))
		return
	}

	user.Character.CancelConditionsWithFlag(conditions.Hidden) // No longer sneaking

	if !acquire.AcquireItem(user, matchItem, acquire.AcquireLoot) {
		user.SendText(messaging.CategoryRefusal,
			fmt.Sprintf(overloadedCarryLine, matchItem.DisplayName()),
		)
		return
	}
	corpse.Loot.RemoveItem(matchItem)

	user.SendText(messaging.CategorySystem,
		fmt.Sprintf(`You take the <ansi fg="itemname">%s</ansi> from the %s.`, matchItem.DisplayName(), corpseNameFor(user, room, corpse)),
	)
	room.SendTextVisualHidingNames(messaging.CategoryLoot,
		fmt.Sprintf(`<ansi fg="username">%s</ansi> loots the <ansi fg="itemname">%s</ansi> from the <ansi fg="mob-corpse">%s</ansi>...`, user.Character.Name, matchItem.DisplayName(), corpse.ObservedName()),
		[]string{user.Character.Name, corpse.Character.Name},
		user.UserId,
	)

	sendEncumbranceWarning(user)
}

// corpseItemGateMessage returns the refusal shown when a loot item is reserved
// to another party member (Corpse.CanTakeItem gate), keyed by the corpse's
// stamped loot mode.
func corpseItemGateMessage(mode string) string {
	switch mode {
	case "leaderhold":
		return `The leader is holding the loot.`
	default: // roundrobin
		return `That's not your share.`
	}
}

// grantCorpseGold credits gold looted from a corpse. In a party, the gold
// accrues into the shared party gold pool (settled/split out later when the
// pool pays out); solo, it goes straight to the looter's purse.
func grantCorpseGold(user *users.UserRecord, amt int) {
	if amt <= 0 {
		return
	}
	if p := parties.Get(user.UserId); p != nil {
		// Pooled: the coins aren't in anyone's purse yet — don't touch the
		// character's gold or emit the gold-sync event; the pool pays out later.
		p.AddGold(amt)
		user.SendText(messaging.CategoryLoot,
			fmt.Sprintf(`<ansi fg="yellow-bold">%s gold</ansi> goes into the party pool.`, util.FormatNumber(amt)))
		return
	}
	// Solo: straight to the purse (keep the prompt/GMCP gold-sync event).
	user.Character.Gold += amt
	events.AddToQueue(events.EquipmentChange{
		UserId:     user.UserId,
		GoldChange: -amt,
	})
}

// takeableOnFloor is room.FindOnFloor over what may be swept up: the floor
// without this room's household baubles and without its fixtures (lighting
// 5e).
func takeableOnFloor(room *rooms.Room, itemName string) (items.Item, bool) {
	takeable := make([]items.Item, 0, len(room.Items))
	for _, it := range room.Items {
		if !it.BaubleBelongsTo(room.RoomId) && !it.IsFixture() {
			takeable = append(takeable, it)
		}
	}
	closeMatch, match := items.FindMatchIn(itemName, takeable...)
	if match.ItemId != 0 {
		return match, true
	}
	if closeMatch.ItemId != 0 {
		return closeMatch, true
	}
	return items.Item{}, false
}

// fixedInPlace tells a player a fixture cannot be taken (lighting 5e).
func fixedInPlace(user *users.UserRecord, itm items.Item) {
	user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
		`The <ansi fg="itemname">%s</ansi> is fixed in place.`, itm.DisplayName()))
}

// leaveHouseholdBauble tells a player sweeping the floor with `get all` that
// a household's bauble was left alone.
func leaveHouseholdBauble(user *users.UserRecord, itm items.Item) {
	user.SendText(messaging.CategoryRefusal, fmt.Sprintf(
		`You leave the <ansi fg="itemname">%s</ansi>; it belongs to this household. Try <ansi fg="command">steal %s</ansi>.`,
		itm.DisplayName(), stealWord(itm)))
}

// stealWord is the word to steal a household's bauble by: its keyword, or
// "trinket" when the keyword is the generic one.
func stealWord(itm items.Item) string {
	if w := itm.GetSpec().NameSimple; w != `` {
		return w
	}
	return `trinket`
}
