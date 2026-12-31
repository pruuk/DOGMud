package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// checkSpoiledGrenades scans the player's backpack for spoiled throwable items.
// Each spoiled grenade has a 35% chance to detonate (applying its effect to the
// holder) or fizzle into putrid residue. Grenades in the bandolier are safe —
// they get ejected to the room floor by the regen tick instead.
func checkSpoiledGrenades(user *users.UserRecord, room *rooms.Room) {
	currentRound := util.GetRoundCount()
	detonated := 0
	fizzled := 0
	remaining := make([]items.Item, 0, len(user.Character.Items))

	for _, item := range user.Character.Items {
		spec := item.GetSpec()
		if !spec.IsThrowable() || !item.AgingAt(currentRound).Spoiled() {
			remaining = append(remaining, item)
			continue
		}

		// Spoiled grenade — 35% chance to detonate
		if util.Rand(100) < 35 {
			detonated++
			// Apply grenade effect to the holder
			if spec.DamageMultiplier > 0 {
				// Firebomb: self-damage
				rawDmg := combat.CalcRawDamage(
					user.Character.Stats.Dexterity.ValueAdj,
					user.Character.GetSkillLevel(skills.Skullduggery),
					spec.DamageMultiplier,
					combat.ChannelPhysical,
				)
				dmg := max(int(rawDmg), 1)
				user.Character.ApplyHarm(characters.PoolHealth, dmg,
					state.ActorRef{UserId: user.UserId})
				user.SendText(messaging.CategoryHitRanged, fmt.Sprintf(
					`<ansi fg="red-bold">A <ansi fg="itemname">%s</ansi> in your pack detonates! (%s)</ansi>`,
					item.DisplayName(),
					combat.GetDamageDescription(dmg, user.Character.HealthMax.Value)))
			} else {
				// Harmful condition grenade: apply conditions to self
				for _, conditionId := range spec.ConditionIds {
					user.AddCondition(conditionId, "grenade-accident")
				}
				user.SendText(messaging.CategoryHitRanged, fmt.Sprintf(
					`<ansi fg="red-bold">A <ansi fg="itemname">%s</ansi> in your pack goes off!</ansi>`,
					item.DisplayName()))
			}
		} else {
			// Fizzle into putrid residue
			fizzled++
			residue := items.New(40050)
			if residue.ItemId > 0 {
				remaining = append(remaining, residue)
			}
		}
	}

	if detonated > 0 || fizzled > 0 {
		user.Character.Items = remaining
		if fizzled > 0 {
			user.SendText(messaging.CategoryEquipment, fmt.Sprintf(
				`<ansi fg="yellow">%d grenade(s) have destabilized and dissolved into putrid residue.</ansi>`,
				fizzled))
		}
		if room != nil {
			room.SendTextVisual(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> fumbles with something in their pack...`,
					user.Character.Name),
				user.UserId)
		}
		events.AddToQueue(events.RedrawPrompt{UserId: user.UserId, OnlyIfChanged: true}, 100)
	}
}

func Inventory(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	// Check for spoiled grenades in backpack — risk of detonation
	checkSpoiledGrenades(user, room)

	itemNames := []string{}
	itemNamesFormatted := []string{}

	itemList := []items.Item{}

	typeSearchTerms := map[string]items.ItemType{
		`weapons`:   items.Weapon,
		`offhand`:   items.Offhand,
		`shields`:   items.Offhand,
		`head`:      items.Head,
		`neck`:      items.Neck,
		`body`:      items.Body,
		`armor`:     items.Body,
		`belts`:     items.Belt,
		`gloves`:    items.Gloves,
		`rings`:     items.Ring,
		`legs`:      items.Legs,
		`pants`:     items.Legs,
		`leggings`:  items.Legs,
		`feet`:      items.Feet,
		`potions`:   items.Potion,
		`food`:      items.Food,
		`drinks`:    items.Drink,
		`scrolls`:   items.Scroll,
		`grenades`:  items.Grenade,
		`keys`:      items.Key,
		`gemstones`: items.Gemstone,
	}

	subtypeSearchTerms := map[string]items.ItemSubType{
		`armor`:        items.Wearable,
		`clothing`:     items.Wearable,
		`clothes`:      items.Wearable,
		`wearable`:     items.Wearable,
		`drinks`:       items.Drinkable,
		`drinkable`:    items.Drinkable,
		`food`:         items.Edible,
		`usable`:       items.Usable,
		`throwable`:    items.Throwable,
		`bloudgeoning`: items.Bludgeoning,
		`cleaving`:     items.Cleaving,
		`stabbing`:     items.Stabbing,
		`slashing`:     items.Slashing,
		`shooting`:     items.Shooting,
		`claws`:        items.Claws,
	}

	for _, item := range user.Character.GetAllBackpackItems() {

		foundMatch := false
		if len(rest) > 0 {

			for term, itemType := range typeSearchTerms {
				if strings.HasPrefix(term, rest) {
					if item.GetSpec().Type == itemType {
						itemList = append(itemList, item)
						foundMatch = true
						break
					}
				}
			}

			if foundMatch {
				continue
			}

			for term, itemSubtype := range subtypeSearchTerms {
				if strings.HasPrefix(term, rest) {
					if item.GetSpec().Subtype == itemSubtype {
						itemList = append(itemList, item)
						foundMatch = true
						break
					}
				}
			}

			if foundMatch {
				continue
			}

			//
			// Did not find match, search item name for a possible match.
			//
			for _, part := range util.BreakIntoParts(items.WithMaterialQuality(item.NameFor(user.UserId), item.MaterialQuality)) {
				if strings.HasPrefix(part, rest) {
					itemList = append(itemList, item)
					break
				}

			}

		} else {
			itemList = append(itemList, item)
		}

	}

	// Identical items share a display row by items.Stacks (items.SameStack,
	// with spoiled potions kept apart from fresh ones where a spoiled test
	// is passed: the pack and the bandolier, not the component bag).
	for _, stack := range items.Stacks(itemList, user.Character.SpoiledNow()) {
		item := stack.Item
		iSpec := item.GetSpecFor(user.UserId) // their own view of a finder-only bauble

		// Use base name for stacked display — enchant adjectives are
		// revealed via look/identify, not the inventory list — while
		// preserving Poor/Fine material quality prefixes, authored
		// DisplayName/:colorpattern styling, and gear power-level color
		// bands (without nested itemname tags).
		baseName := items.WithMaterialQuality(iSpec.Name, item.MaterialQuality)
		iName := baseName
		styledName := item.BaseDisplayNameFrom(iSpec)
		iNameFormatted := styledName
		if !strings.Contains(styledName, `<ansi fg=`) {
			iNameFormatted = fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, styledName)
		}

		if iSpec.Subtype == items.Drinkable || iSpec.Subtype == items.Edible || iSpec.Subtype == items.Usable || iSpec.Type == items.Lockpicks {
			if iSpec.Uses > 0 {
				iName = fmt.Sprintf(`%s (%d)`, iName, item.Uses)
				iNameFormatted = fmt.Sprintf(`%s <ansi fg="uses-left">(%d)</ansi>`, iNameFormatted, item.Uses)
			}
		}
		// A turned row drops the uses count (markedListName starts it over).
		iName, iNameFormatted = markedListName(stack.Marks(), baseName, baseName, iName, iNameFormatted)

		if stack.Count > 1 {
			itemNames = append(itemNames, fmt.Sprintf(`%s (x%d)`, iName, stack.Count))
			itemNamesFormatted = append(itemNamesFormatted, fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, iNameFormatted, stack.Count))
		} else {
			itemNames = append(itemNames, iName)
			itemNamesFormatted = append(itemNamesFormatted, iNameFormatted)
		}
	}

	// Build stacked list of component bag items (no spoiled test: nothing
	// in the bag reads spoiled).
	componentNames := []string{}
	componentNamesFormatted := []string{}

	for _, stack := range items.Stacks(user.Character.ComponentItems, nil) {
		item := stack.Item
		iSpec := item.GetSpec()

		plainName := items.WithMaterialQuality(item.Name(), item.MaterialQuality)
		shownName := item.DisplayName()
		iName := plainName
		iNameFormatted := fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, shownName)

		if iSpec.Subtype == items.Drinkable || iSpec.Subtype == items.Edible || iSpec.Subtype == items.Usable || iSpec.Type == items.Lockpicks {
			if iSpec.Uses > 0 {
				iName = fmt.Sprintf(`%s (%d)`, iName, item.Uses)
				iNameFormatted = fmt.Sprintf(`%s <ansi fg="uses-left">(%d)</ansi>`, iNameFormatted, item.Uses)
			}
		}
		iName, iNameFormatted = markedListName(stack.Marks(), plainName, shownName, iName, iNameFormatted)

		if stack.Count > 1 {
			componentNames = append(componentNames, fmt.Sprintf(`%s (x%d)`, iName, stack.Count))
			componentNamesFormatted = append(componentNamesFormatted, fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, iNameFormatted, stack.Count))
		} else {
			componentNames = append(componentNames, iName)
			componentNamesFormatted = append(componentNamesFormatted, iNameFormatted)
		}
	}

	// Build stacked list of bandolier potion items
	potionNames := []string{}
	potionNamesFormatted := []string{}

	for _, stack := range items.Stacks(user.Character.PotionItems, user.Character.SpoiledNow()) {
		item := stack.Item

		iName := item.Name()
		iNameFormatted := fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, item.DisplayName())

		iName, iNameFormatted = markedListName(stack.Marks(), item.Name(), item.DisplayName(), iName, iNameFormatted)

		if stack.Count > 1 {
			potionNames = append(potionNames, fmt.Sprintf(`%s (x%d)`, iName, stack.Count))
			potionNamesFormatted = append(potionNamesFormatted, fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, iNameFormatted, stack.Count))
		} else {
			potionNames = append(potionNames, iName)
			potionNamesFormatted = append(potionNamesFormatted, iNameFormatted)
		}
	}

	raceInfo := species.GetSpecies(user.Character.SpeciesId)

	diceRoll := raceInfo.Damage.DiceRoll
	if user.Character.Equipment.Weapon.ItemId != 0 {
		iSpec := user.Character.Equipment.Weapon.GetSpec()
		diceRoll = iSpec.Damage.DiceRoll
	}

	encLabel, encColor := characters.EncumbranceTier(user.Character.GetCarriedWeight(), user.Character.CarryCapacity())

	invData := map[string]any{
		`Character`:               user.Character,
		`Equipment`:               &user.Character.Equipment,
		`ItemNames`:               itemNames,
		`ItemNamesFormatted`:      itemNamesFormatted,
		`ComponentNames`:          componentNames,
		`ComponentNamesFormatted`: componentNamesFormatted,
		`PotionNames`:             potionNames,
		`PotionNamesFormatted`:    potionNamesFormatted,
		`AttackDamage`:            diceRoll,
		`RaceInfo`:                raceInfo,
		`Searching`:               len(rest) > 0,
		`EncumbranceLabel`:        encLabel,
		`EncumbranceColor`:        encColor,
	}

	// A laid-out screen, sent as the skills screen is (#614).
	tplTxt, _ := templates.Process("character/inventory", invData, user.UserId)
	user.SendText(messaging.CategoryScreen, strings.TrimRight(tplTxt, "\r\n"))

	return true, nil
}

// markedListName puts a stack's marks (items.Stack.Marks, the one helper the
// web panel's tiles read too) on its inventory row, so same-named rows are
// told apart: "Firebomb" and "Firebomb (quest gear)" (#940), "Healing Salve"
// and "Healing Salve (turned)". A turned row starts over from the plain name
// in grey (plainBase for the text, shownBase inside the colour); any other
// mark is appended in brackets.
func markedListName(marks []string, plainBase, shownBase, name, nameFormatted string) (string, string) {
	for _, mark := range marks {
		if mark == items.SpoiledListTag {
			name = fmt.Sprintf(`%s (%s)`, plainBase, mark)
			nameFormatted = fmt.Sprintf(`<ansi fg="8">%s (%s)</ansi>`, shownBase, mark)
			continue
		}
		name = fmt.Sprintf(`%s (%s)`, name, mark)
		nameFormatted = fmt.Sprintf(`%s <ansi fg="uses-left">(%s)</ansi>`, nameFormatted, mark)
	}
	return name, nameFormatted
}
