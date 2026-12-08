package usercommands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/itemlight"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mapper"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// trimLookFiller drops the filler words that lead what a look names: a
// preposition ("at", "in", "inside") and then "the". "look in strongbox" must
// name the strongbox, not the three words "in strongbox", which the noun
// matcher would otherwise settle for one word of and so read the room noun
// out from under a container of the same name (#761). The look_at quest
// event is raised on the same trimmed words (TryCommand), so "look in x" and
// "look x" fire the same triggers.
func trimLookFiller(rest string) string {
	for _, prep := range []string{`at `, `inside `, `in `} {
		if strings.HasPrefix(strings.ToLower(rest), prep) && len(rest) > len(prep) {
			rest = rest[len(prep):]
			break
		}
	}
	if strings.HasPrefix(strings.ToLower(rest), `the `) && len(rest) > len(`the `) {
		rest = rest[len(`the `):]
	}
	return rest
}

func Look(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	secretLook := flags.Has(events.CmdSecretly)

	isSneaking := user.Character.IsHidden()

	// trim off some fluff
	rest = trimLookFiller(rest)

	lookAt := rest

	// Every sight rule of look lives in actions.ResolveLook, shared with the
	// mob look (slice 5a): the no-sight refusal, the creature named only at
	// clear sight and only if perceived, the exit's through-sight and lock,
	// the pet at clear sight. This function only words the answer.
	res := actions.ResolveLook(&actions.UserActor{User: user, Room: room}, lookAt)
	if res.Kind == actions.LookOwnGearByTouch {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(
			`You run your hands over your <ansi fg="item">%s</ansi>.`, res.TouchItem.DisplayNameFor(user.UserId)))
		return true, nil
	}
	if line, refused := actions.NoSightLine(res.Kind); refused {
		user.SendText(messaging.CategoryRefusal, line)
		return true, nil
	}
	sight := res.Sight

	events.AddToQueue(events.Looking{
		UserId: user.UserId,
		RoomId: room.RoomId,
		Target: lookAt,
		Hidden: isSneaking,
	})

	switch res.Kind {
	case actions.LookRoom:

		if !secretLook && !isSneaking {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking around.`, user.Character.Name),
				[]string{user.Character.Name},
				user.UserId,
			)

			// Make it a "secret looks" now because we don't want another look message sent out by the lookRoom() func
			secretLook = true
		}
		lookRoom(user, room.RoomId, secretLook || isSneaking)
		return true, nil

	case actions.LookCreature:

		target := res.Target

		if target.IsPlayer() {

			u := target.(*actions.UserActor).User

			// Looking at yourself (#606) tells no one: "X is looking at
			// you." would go to X.
			if !isSneaking && u.UserId != user.UserId {
				u.SendText(messaging.CategoryMobEmote,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at you.`, user.Character.Name),
				)

				// The looker and the looked-at each have their own line.
				room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at <ansi fg="username">%s</ansi>.`, user.Character.Name, u.Character.Name),
					[]string{user.Character.Name, u.Character.Name},
					user.UserId, u.UserId)
			}

			descTxt, _ := templates.Process("character/description", u.Character, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, descTxt)

			itemNames := []string{}
			for _, item := range u.Character.Items {
				itemNames = append(itemNames, item.DisplayName())
			}

			invData := map[string]any{
				`Character`: u.Character,
				`Equipment`: &u.Character.Equipment,
				`ItemNames`: itemNames,
			}

			inventoryTxt, _ := templates.Process("character/inventory-look", invData, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, inventoryTxt)

		} else {

			m := target.(*actions.MobActor).Mob

			if !isSneaking {
				targetName := m.Character.GetMobName(0).String()
				room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
					fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at %s.`, user.Character.Name, targetName),
					[]string{user.Character.Name},
					user.UserId,
				)
			}

			descTxt, _ := templates.Process("character/description", &m.Character, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, descTxt)

			itemNames := []string{}
			for _, item := range m.Character.Items {
				itemNames = append(itemNames, item.DisplayName())
			}

			invData := map[string]any{
				`Character`:     &m.Character,
				`Equipment`:     &m.Character.Equipment,
				`ItemNames`:     itemNames,
				`HideEquipment`: m.HideEquipmentSlots,
			}

			inventoryTxt, _ := templates.Process("character/inventory-look", invData, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, inventoryTxt)
		}

		// O14: a look at a creature is the action quests key on, whatever
		// words named it (a typed name, a button's #N).
		questengine.NotifyCommand(user, room.RoomId, `look`,
			questengine.TargetActor(user.UserId, target.GetUserId(), target.GetMobInstanceId()))

		return true, nil

	case actions.LookFigure:
		// A figure at shapes (owner ruling 2026-10-17): read as a corpse is
		// read there, naming no one to the looker. The looked-at player and
		// the room read the looker as their own sight allows, as the
		// clear-sight creature look tells them.
		fig := messaging.UnseenFigure(messaging.SightShapes)
		user.SendText(messaging.CategoryRoomDescription, fmt.Sprintf(`You look at %s.`, fig))
		user.SendText(messaging.CategoryRoomDescription, lookShapeOnlyLine)
		if !isSneaking {
			targetName := res.Target.GetCharacter().Name
			tag := `mobname`
			skip := []int{user.UserId}
			if res.Target.IsPlayer() {
				tag = `username`
				u := res.Target.(*actions.UserActor).User
				skip = append(skip, u.UserId)
				// A look is seen, not heard: one who sees nothing is not told.
				if d := res.TargetSight; d != messaging.SightNone {
					u.SendText(messaging.CategoryMobEmote, messaging.CapitalizeStart(messaging.HideNames(
						fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at you.`, user.Character.Name),
						[]string{user.Character.Name}, d)))
				}
			}
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at <ansi fg="%s">%s</ansi>.`, user.Character.Name, tag, targetName),
				[]string{user.Character.Name, targetName}, skip...)
		}
		return true, nil

	case actions.LookExitTooDark:
		user.SendText(messaging.CategoryRefusal, `It's too dark to see anything in that direction.`)
		return true, nil

	case actions.LookExitLocked:
		// A room_gate says why in its own words, the line the step would read.
		if res.ExitGated {
			if dest := rooms.LoadRoom(res.ExitRoomId); dest != nil && actions.QuestGateRefuses(user, room, dest) {
				return true, nil
			}
		}
		user.SendText(messaging.CategoryRefusal, fmt.Sprintf("The %s exit is locked.", res.ExitName))
		return true, nil

	case actions.LookExitShapes:
		// Too dark to see through, but heat shows the next room's
		// occupants (lighting plan 6, owner ruling O6): the roster's
		// anonymous figures, never a name, the room's description or its
		// items.
		user.SendText(messaging.CategorySystem, fmt.Sprintf("You peer %s.", exit.TowardPhrase(res.ExitName)))
		if !isSneaking {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> peers %s.`, user.Character.Name, exit.TowardPhrase(res.ExitName)), []string{user.Character.Name}, user.UserId)
			// #781 ruling 15: whoever saw the peer learns a secret exit.
			actions.LearnSecretExitWatchingNow(room, res.ExitName, user.Character)
		}
		figures := actions.FiguresSensedIn(user.Character, rooms.LoadRoom(res.ExitRoomId), user.UserId)
		if len(figures) == 0 {
			user.SendText(messaging.CategorySystem, `It's too dark to see that way, and nothing warm moves there.`)
		} else {
			// One sentence: a trailing colon would pick up a period from
			// messaging.Normalize (appendEndPunct).
			user.SendText(messaging.CategorySystem, `It's too dark to see that way, but you sense the warmth of `+strings.Join(figures, `, `)+`.`)
		}
		return true, nil

	case actions.LookExit:
		user.SendText(messaging.CategorySystem, fmt.Sprintf("You peer %s.", exit.TowardPhrase(res.ExitName)))
		if !isSneaking {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> peers %s.`, user.Character.Name, exit.TowardPhrase(res.ExitName)), []string{user.Character.Name}, user.UserId)
			// #781 ruling 15: whoever saw the peer learns a secret exit.
			actions.LearnSecretExitWatchingNow(room, res.ExitName, user.Character)
		}

		lookRoom(user, res.ExitRoomId, secretLook || isSneaking)

		return true, nil
	}
	// fall through to container / noun / pet lookup branches below (LookOther)

	if room.MatchesSealedCrate(strings.ToLower(lookAt)) {
		user.SendText(messaging.CategoryRoomDescription, `A heavy iron-banded shipping crate sits at the roadside, its lid`+
			` latched shut and its sides marked with the caravan's burned-in seal.`+
			` The wood is weather-stained and the latch is recently oiled.`)
		return true, nil
	}

	containerName := room.FindVisibleContainerByName(characterOf(user), lookAt)
	if containerName != `` {

		itemNames := []string{}
		itemNamesFormatted := []string{}

		container := room.Containers[containerName]

		if container.Lock.IsLocked() {
			user.SendText(messaging.CategoryRefusal, fmt.Sprintf(`The <ansi fg="container">%s</ansi> is locked.`, containerName))
			return true, nil
		}

		if container.Gold > 0 {
			itemNames = append(itemNames, fmt.Sprintf(`%s gold`, util.FormatNumber(container.Gold)))
			itemNamesFormatted = append(itemNamesFormatted, fmt.Sprintf(`<ansi fg="gold">%s gold</ansi>`, util.FormatNumber(container.Gold)))
		}

		for _, item := range container.Items {
			if !item.IsValid() {
				room.RemoveItem(item, false)
				continue
			}

			// As the looker sees it (a finder reads their own bauble, as
			// the touch deck's Take buttons name it); ItemNames measures
			// the line breaks, so it reads the same name.
			itemNames = append(itemNames, item.NameFor(user.UserId))
			itemNamesFormatted = append(itemNamesFormatted, fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, item.DisplayNameFor(user.UserId)))
		}

		if len(container.Recipes) > 0 {

			user.SendBlankLine(messaging.CategorySystem)
			user.SendText(messaging.CategorySystem, fmt.Sprintf(`You can <ansi fg="command">use</ansi> the <ansi fg="container">%s</ansi> if you put the following objects inside:`, containerName))

			// Recipes by output id and inputs in the recipe's own order, so
			// the screen reads the same every time (maps range at random).
			finalIds := make([]int, 0, len(container.Recipes))
			for finalItemId := range container.Recipes {
				finalIds = append(finalIds, finalItemId)
			}
			sort.Ints(finalIds)
			formWidth := users.RedrawnFormWidth(user.WrapWidth())

			for _, finalItemId := range finalIds {

				neededItems := map[int]int{}
				order := []int{}
				for _, inputItemId := range container.Recipes[finalItemId] {
					if neededItems[inputItemId] == 0 {
						order = append(order, inputItemId)
					}
					neededItems[inputItemId] += 1
				}

				user.SendBlankLine(messaging.CategorySystem)

				finalItem := items.New(finalItemId)
				inputs := make([]containerRecipeInput, 0, len(order))
				for _, inputItemId := range order {
					tmpItem := items.New(inputItemId)
					inputs = append(inputs, containerRecipeInput{have: container.Count(inputItemId),
						need: neededItems[inputItemId], name: tmpItem.DisplayName()})
				}
				finalName := finalItem.DisplayName()
				for _, line := range containerRecipeLines(finalItem.ItemId, finalName, inputs, formWidth) {
					user.SendText(messaging.CategoryScreen, line)
				}
			}

		}

		chestStuff := map[string]any{
			`ItemNames`:          itemNames,
			`ItemNamesFormatted`: itemNamesFormatted,
		}

		textOut, _ := templates.Process("descriptions/insidecontainer", chestStuff, user.UserId)

		user.SendBlankLine(messaging.CategoryRoomDescription)
		user.SendText(messaging.CategoryRoomDescription, textOut)
		user.SendBlankLine(messaging.CategoryRoomDescription)

		return true, nil
	}

	// If the input is a recognized direction alias but no exit exists,
	// stop here — never fall through to item/mob matching.
	if alias := keywords.TryDirectionAlias(lookAt); alias != lookAt {
		user.SendText(messaging.CategoryRefusal, "There is no exit in that direction.")
		return true, nil
	}

	//
	// A noun on something you wear or carry (lighting plan 5a). Exact match,
	// and before item matching, so "hood" reaches the lantern's hood rather
	// than the lantern.
	//
	if noun, desc, ok := user.Character.FindItemNoun(lookAt); ok {
		user.SendBlankLine(messaging.CategoryRoomDescription)
		user.SendText(messaging.CategoryRoomDescription, fmt.Sprintf(`You look at the <ansi fg="noun">%s</ansi>:`, noun))
		user.SendBlankLine(messaging.CategoryRoomDescription)
		user.SendText(messaging.CategoryRoomDescription, util.SplitStringNL(desc, user.WrapWidth()))
		user.SendBlankLine(messaging.CategoryRoomDescription)
		return true, nil
	}

	//
	// Check for anything in their backpack they might want to look at
	//
	lookItem, lookDestination, foundItem := user.Character.FindItem(lookAt)
	// A room noun named in full beats an item not named by its full name
	// (owner 2026-12-07, "Noun in full wins"; after BAR round 8, "Noun
	// wins": a short name such as the Hooded Lantern's "lantern" gives way
	// too). "look stone" in a room with a stone shows the stone, not a
	// carried sunstone. An item named by its full name still wins.
	if foundItem && !rooms.NamedExactly(lookItem.Name(), lookAt) {
		if _, _, _, named := room.NounNamedInFull(user.Character, lookAt); named {
			foundItem = false
		}
	}

	if foundItem {

		user.SendBlankLine(messaging.CategoryRoomDescription)

		user.SendText(messaging.CategoryRoomDescription,
			fmt.Sprintf(`You look at the <ansi fg="item">%s</ansi> %s:`, lookItem.DisplayNameFor(user.UserId), lookDestination),
		)

		user.SendBlankLine(messaging.CategoryRoomDescription)

		if !isSneaking {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is admiring their <ansi fg="item">%s</ansi>.`, user.Character.Name, lookItem.DisplayName()),
				[]string{user.Character.Name},
				user.UserId,
			)
		}

		// Light the item's nouns by the one finder, each only where the text
		// is the key as written (FindItemNoun matches exactly; 3n), then
		// wrap, the same order the room-noun branch below uses, so a
		// multi-word noun is never split by a wrap before it can be matched.
		// The wrap is rooms.wrapDescriptionParts' chain: util.SplitString
		// breaks "hood</ansi>'s" at a fold, so each noun's close is held past
		// a contraction for the wrap and put back after
		// (rooms.HoldNounContractions; Task 2 review), and a noun tag the
		// wrap split or left empty at a line's end is balanced per line
		// (rooms.BalanceNounTags). All of it goes with #1012.
		itemDesc := rooms.HighlightItemNouns(lookItem.LongDescriptionFor(user.UserId), lookItem.GetSpec().Nouns)
		user.SendText(messaging.CategoryRoomDescription, strings.Join(rooms.BalanceNounTags(
			rooms.ReleaseNounContractions(util.SplitString(rooms.HoldNounContractions(itemDesc), user.WrapWidth()))), term.CRLFStr))

		// Show potion aging info based on alchemy skill
		lookSpec := lookItem.GetSpec()
		// PotionAging: a preserving bandolier's potion reads at peak, one
		// that has left it reads spoiled (#794).
		if aging := user.Character.PotionAging(lookItem, util.GetRoundCount()); aging.Ages {
			alchSkill := user.Character.GetSkillLevel(skills.Alchemy)
			desc := items.GetPhaseDescription(
				aging.Phase, alchSkill, aging.Elapsed, lookSpec.Aging, aging.Speed)
			if desc == `` && aging.Spoiled() && alchSkill >= 6 {
				// A potion with no aging of its own that rotted on leaving a
				// preserving bandolier has no phase text; say it plainly.
				desc = `It has gone bad.`
			}
			if desc != "" {
				user.SendText(messaging.CategoryRoomDescription,
					fmt.Sprintf(` - <ansi fg="yellow-bold">%s</ansi>`, desc),
				)
			}
		}

		// Quest gear says so, so no one loses it by surprise (#940).
		if lookItem.IsQuestGiven() {
			user.SendText(messaging.CategoryRoomDescription,
				util.SplitStringNL(actions.QuestGearLookLine, user.WrapWidth()))
		}

		user.SendBlankLine(messaging.CategoryRoomDescription)

		return true, nil
	}

	//
	// A floor item named in full, in more than one word ("arch lantern"),
	// beats a room noun one of those words matches ("arch").
	//
	if floorItem, found := floorItemNamedInFull(room, lookAt); found {
		lookAtFloorItem(user, room, floorItem, isSneaking)
		return true, nil
	}

	//
	// Look for any nouns in the room info
	//
	// One resolver for a room noun or a hidden noun this character has found
	// (rooms.Room.FindLookNoun; 3n): a noun named in full, then a word of a
	// room noun, then a found hidden noun by part. A hidden noun comes back
	// with its Description.
	foundNoun, foundDesc, _ := room.FindLookNoun(user.Character, lookAt)
	if len(foundNoun) > 0 {

		user.SendBlankLine(messaging.CategoryRoomDescription)

		user.SendText(messaging.CategoryRoomDescription,
			fmt.Sprintf(`You look at the <ansi fg="noun">%s</ansi>:`, foundNoun),
		)

		user.SendBlankLine(messaging.CategoryRoomDescription)

		// Nouns in a noun's own text are lit for every looker (3n; universal
		// since 2026-06-12), by the one finder.
		foundDesc = room.HighlightText(foundDesc)

		if !isSneaking {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is examining the <ansi fg="noun">%s</ansi>.`, user.Character.Name, foundNoun),
				[]string{user.Character.Name},
				user.UserId,
			)
		}

		// Wrapped as an item's text is above (contraction hold, balanced tags).
		user.SendText(messaging.CategoryRoomDescription, strings.Join(rooms.BalanceNounTags(
			rooms.ReleaseNounContractions(util.SplitString(rooms.HoldNounContractions(foundDesc), user.WrapWidth()))), term.CRLFStr))

		user.SendBlankLine(messaging.CategoryRoomDescription)

		return true, nil
	}

	//
	// Look for any pets in the room
	//
	// A pet is a creature too: by name only with faces (see above).
	if petUserId := res.PetUserId; petUserId > 0 {
		if petUser := users.GetByUserId(petUserId); petUser != nil {

			user.SendText(messaging.CategoryRoomDescription, fmt.Sprintf(`You look at %s`, petUser.Character.Pet.DisplayName()))

			room.SendTextVisualHidingNames(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at %s.`, user.Character.Name, petUser.Character.Pet.DisplayName()), []string{user.Character.Name}, user.UserId)

			textOut, _ := templates.Process("character/pet", petUser, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, textOut)

			return true, nil
		}
	}

	if len(room.Corpses) > 0 {

		// Corpse name resolution lives in room.FindCorpse below. An earlier
		// deduplicating index was built here (two maps and two slices) whose
		// only consumers were each other, so it computed a lookup table and
		// then threw it away on every look. Removed; see review finding 31.
		if corpse, corpseFound := room.FindCorpse(rest, user.Character); corpseFound {

			corpseColor := `mob-corpse`
			if corpse.UserId > 0 {
				corpseColor = `user-corpse`
			}
			// A corpse is named inside a mob-corpse or user-corpse tag,
			// neither an identity tag Anonymize strips, so the dead one's
			// name, mob or player, is hidden from a shapes-only observer by
			// name (#428 review). The observer line uses ObservedName ("the
			// corpse of <name>") so the hidden form reads "the corpse of a
			// figure", not "the a figure corpse".
			hidden := []string{user.Character.Name, corpse.Character.Name}
			observedCorpse := corpse.ObservedName()

			// The looker's own line follows the looker's sight (#428 review):
			// below clear sight FindCorpse matches only the word "corpse"
			// (#435), so a shapes-only looker reaches a corpse without naming
			// it and must not be told whose it is, nor shown a description
			// that would say. The hidden form
			// is uncolored by kind, as the ground listing is.
			selfCorpse := fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, corpseColor, corpse.DisplayName())
			if sight != messaging.SightFull {
				selfCorpse = corpse.NameAt(sight)
			}
			user.SendText(messaging.CategoryRoomDescription, fmt.Sprintf(`You look at the %s.`, selfCorpse))
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote, fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at the <ansi fg="%s">%s</ansi>.`, user.Character.Name, corpseColor, observedCorpse), hidden, user.UserId)

			if sight != messaging.SightFull {
				user.SendText(messaging.CategoryRoomDescription, lookShapeOnlyLine)
			} else if corpse.CorpseDescription != "" {
				user.SendText(messaging.CategoryRoomDescription, corpse.CorpseDescription)
			} else {
				descTxt, _ := templates.Process("character/description-corpse", &corpse.Character, user.UserId)
				user.SendText(messaging.CategoryRoomDescription, descTxt)
			}

			// Corpse-loot redesign (2026-07-07): show what can be looted,
			// mirroring the room-container listing.
			if corpse.HasLoot() {

				itemNames := []string{}
				itemNamesFormatted := []string{}

				if corpse.Loot.Gold > 0 {
					itemNames = append(itemNames, fmt.Sprintf(`%s gold`, util.FormatNumber(corpse.Loot.Gold)))
					itemNamesFormatted = append(itemNamesFormatted, fmt.Sprintf(`<ansi fg="gold">%s gold</ansi>`, util.FormatNumber(corpse.Loot.Gold)))
				}

				for _, item := range corpse.Loot.Items {
					if !item.IsValid() {
						continue
					}
					itemNames = append(itemNames, item.Name())
					itemNamesFormatted = append(itemNamesFormatted, fmt.Sprintf(`<ansi fg="itemname">%s</ansi>`, item.DisplayName()))
				}

				corpseStuff := map[string]any{
					`ItemNames`:          itemNames,
					`ItemNamesFormatted`: itemNamesFormatted,
				}

				textOut, _ := templates.Process("descriptions/insidecontainer", corpseStuff, user.UserId)
				user.SendText(messaging.CategoryRoomDescription, textOut)
			}

			return true, nil

		}

	}

	//
	// Items lying on the floor. Checked last, so an exit, a noun, a creature
	// or a corpse of the same name always wins. A bauble left lying (in a
	// household, or its finder could not carry it) is found here by any word
	// of its name.
	//
	// Not gated beyond the SightNone refusal at the top: at shapes the room
	// look still lists what lies on the ground (lookRoom), and only a
	// creature's name is withheld there (lighting plan 5c), so an item the
	// listing shows can be looked at.
	//
	if floorItem, found := room.FindOnFloor(lookAt, false); found {
		lookAtFloorItem(user, room, floorItem, isSneaking)
		return true, nil
	}

	// Nothing found (#609, owner ruling 2026-10-17). The aim word (`figure`,
	// `3.figure`, `shape#3`) names a creature, so it reads the creature line,
	// as every aiming verb's does; anything else the thing line, at every
	// light. At shapes a creature's own name was deliberately not resolved
	// above, and it reads the thing line too, exactly as a name that matches
	// nothing does, so the answer is not an oracle for who is standing there.
	if actions.NamesAFigure(lookAt) {
		refusal.NotHereCreature(user)
		return true, nil
	}
	refusal.NotHereThing(user)

	return true, nil

}

// lookShapeOnlyLine is what a looker below clear sight reads of what they
// looked at: a corpse, or a figure (`look figure`, owner ruling 2026-10-17).
const lookShapeOnlyLine = `You can make out no more than its shape.`

// floorItemNamedInFull finds a floor item the words name by its full name
// (rooms.NamedExactly), in more than one word ("arch lantern"). A multi-word
// full name is specific: it outranks a room noun or a carried item that only
// one of its words matches. Only the full name counts (owner 2026-12-08,
// "Seems fine"): a short name such as "lamp oil" falls through to the room
// nouns and, if none takes it, to FindOnFloor.
func floorItemNamedInFull(room *rooms.Room, lookAt string) (items.Item, bool) {
	if !strings.Contains(strings.TrimSpace(lookAt), ` `) {
		return items.Item{}, false
	}
	for i := range room.Items {
		if rooms.NamedExactly(room.Items[i].Name(), lookAt) {
			return room.Items[i], true
		}
	}
	return items.Item{}, false
}

// lookAtFloorItem shows an item lying on (or fixed in) the room's floor.
func lookAtFloorItem(user *users.UserRecord, room *rooms.Room, floorItem items.Item, isSneaking bool) {
	// A found bauble lies somewhere in particular ("on the bookshelf").
	where := `on the ground`
	if floorItem.IsBauble() && floorItem.BaubleSpot != `` {
		where = floorItem.BaubleSpot
	}
	// A fixture is part of the room, not lying on its floor (R9).
	if floorItem.IsFixture() {
		where = `here`
	}

	user.SendBlankLine(messaging.CategoryRoomDescription)
	user.SendText(messaging.CategoryRoomDescription,
		fmt.Sprintf(`You look at the <ansi fg="item">%s</ansi> %s:`, floorItem.DisplayNameFor(user.UserId), where),
	)
	user.SendBlankLine(messaging.CategoryRoomDescription)

	if !isSneaking {
		room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
			fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking at the <ansi fg="item">%s</ansi> %s.`, user.Character.Name, floorItem.DisplayName(), where),
			[]string{user.Character.Name},
			user.UserId,
		)
	}

	user.SendText(messaging.CategoryRoomDescription,
		util.SplitStringNL(floorItem.LongDescriptionFor(user.UserId), user.WrapWidth()),
	)
	if floorItem.BaubleBelongsTo(room.RoomId) {
		user.SendText(messaging.CategoryRoomDescription,
			`It belongs to this household. Taking it would be theft.`)
	}
	user.SendBlankLine(messaging.CategoryRoomDescription)
}

func lookRoom(user *users.UserRecord, roomId int, secretLook bool) {

	room := rooms.LoadRoom(roomId)

	if room == nil {
		return
	}

	// Make sure to prepare the room before anyone looks in if this is the first time someone has dealt with it in a while.
	if room.PlayerCt() < 1 {
		room.Prepare(true)
	}

	if !secretLook {
		// Find the exit back
		lookFromName := room.FindExitTo(user.Character.RoomId)
		if lookFromName == "" {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking into the room from somewhere...`, user.Character.Name),
				[]string{user.Character.Name},
				user.UserId,
			)
		} else {
			room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
				fmt.Sprintf(`<ansi fg="username">%s</ansi> is looking into the room %s.`, user.Character.Name, exit.FromPhrase(lookFromName)),
				[]string{user.Character.Name},
				user.UserId,
			)
			// #781 ruling 15, the far side of a peer (as ruling 14 teaches
			// the far side of a move): whoever saw it learns the secret exit
			// here the line names. The one peering learns nothing by it.
			actions.LearnSecretExitWatchingNow(room, lookFromName, user.Character)
		}
	}

	var details rooms.RoomTemplateDetails

	tinyMapOn := user.GetConfigOption(`tinymap`)
	if tinyMapOn == nil {
		tinyMapOn = true
	}

	if user.ScreenReader {
		tinyMapOn = false
	}

	// Web-client sessions already have the graphical Map panel, so the inline
	// ASCII minimap beside room descriptions is redundant and only steals
	// horizontal space from the room text. Suppress it automatically for them.
	if connections.IsWebsocket(user.ConnectionId()) {
		tinyMapOn = false
	}

	if tinyMapOn.(bool) && roomId > 0 {

		zMapper := mapper.GetMapper(room.RoomId)
		if zMapper == nil {

			mudlog.Error("Map", "error", "Could not find mapper for zone:"+room.Zone)

			details = rooms.GetDetails(room, user)

		} else {

			c := mapper.Config{
				ZoomLevel: 1,
				Width:     5,
				Height:    5,
				UserId:    user.UserId,
			}

			c.OverrideSymbol(roomId, '@', `You`)

			output := zMapper.GetLimitedMap(room.RoomId, c)
			legend := output.GetLegend(keywords.GetAllLegendAliases(room.Zone))
			if user.AsciiMode {
				// Same map cell forms as the map command (mapper.AsciiMapSymbol).
				output.AsciiCells()
				legend = mapper.AsciiLegend(legend)
			}
			tinyMap := []string{}
			tinyMap = append(tinyMap, `╔═════╗`)
			for _, mapLine := range output.Render {
				tinyMap = append(tinyMap, `║`+string(mapLine)+`║`)
			}
			tinyMap = append(tinyMap, `╚═════╝`)
			// This additional check is for ephemeral room copies,
			// which can slightly mess with the map render of the @
			if tinyMap[3][3] != '@' {
				youLine := []rune(tinyMap[3])
				youLine[3] = '@'
				tinyMap[3] = string(youLine)
			}

			for i := 1; i <= c.Height; i++ {
				tinyMap[i] = mapper.ColorizeLegendLine(tinyMap[i], legend)
			}

			details = rooms.GetDetails(room, user, tinyMap)

		}

	} else {
		details = rooms.GetDetails(room, user)
	}

	textOut, _ := templates.Process("descriptions/room-title", details, user.UserId)
	user.SendText(messaging.CategoryRoomDescription, textOut)

	textOut, _ = templates.Process("descriptions/room", details, user.UserId)
	user.SendText(messaging.CategoryRoomDescription, textOut)

	// Fixtures are part of the room, not things lying on its floor (lighting
	// 5e, ruling R9): a line each, lit or unlit, right after the description
	// and under its sight rule.
	if lines := fixtureLines(room); len(lines) > 0 {
		textOut, _ = templates.Process("descriptions/fixtures", map[string]any{
			`Fixtures`: lines,
			`IsDark`:   details.IsDark,
			`IsNight`:  details.IsNight,
		}, user.UserId)
		user.SendText(messaging.CategoryRoomDescription, textOut)
	}

	// Append discovered hidden noun descriptions.
	// No user nil check: command dispatch always supplies a live user, and
	// user is already dereferenced above (mapper config, template calls).
	// The old check here was unreachable and made the earlier dereferences
	// look like bugs to static analysis.
	if room.HiddenNouns != nil {
		hiddenKeys := make([]string, 0, len(room.HiddenNouns))
		for k := range room.HiddenNouns {
			hiddenKeys = append(hiddenKeys, k)
		}
		sort.Strings(hiddenKeys)
		for _, key := range hiddenKeys {
			if user.Character.HasDiscovery(room.RoomId, key) {
				hn := room.HiddenNouns[key]
				if hn.HiddenDescription != "" {
					user.SendText(messaging.CategoryRoomDescription, hn.HiddenDescription)
				}
			}
		}
	}

	signCt := 0
	privateSigns := room.GetPrivateSigns()
	for _, sign := range privateSigns {
		if sign.VisibleUserId == user.UserId {
			signCt++
			textOut, _ = templates.Process("descriptions/rune", sign, user.UserId)
			user.SendText(messaging.CategoryRoomDescription, textOut)
		}
	}

	publicSigns := room.GetPublicSigns()
	for _, sign := range publicSigns {
		signCt++
		textOut, _ = templates.Process("descriptions/sign", sign, user.UserId)
		user.SendText(messaging.CategoryRoomDescription, textOut)
	}

	if signCt > 0 {
		user.SendBlankLine(messaging.CategoryRoomDescription)
	}

	textOut = actions.RenderRoster(details, user.UserId)
	if len(textOut) > 0 {
		user.SendText(messaging.CategoryRoomDescription, textOut)
	}

	groundStuff := []string{}
	for containerName, container := range room.Containers {

		// Skip hidden containers the user hasn't discovered
		if !room.ContainerVisibleTo(characterOf(user), containerName) {
			continue
		}

		chestName := fmt.Sprintf(`<ansi fg="container">%s</ansi>`, containerName)

		if container.HasLock() {
			if container.Lock.IsLocked() {
				chestName += ` <ansi fg="white">(locked)</ansi>`
			} else {
				chestName += ` <ansi fg="white">(unlocked)</ansi>`
			}
		}

		groundStuff = append(groundStuff, chestName)

	}

	if room.Gold > 0 {
		groundStuff = append(groundStuff, fmt.Sprintf(`<ansi fg="gold">%s gold</ansi>`, util.FormatNumber(room.Gold)))
	}

	// Stack identical floor items for display
	type groundStack struct {
		name  string
		count int
	}
	groundStackOrder := []string{}
	groundStacks := map[string]*groundStack{}

	for _, item := range room.Items {
		if !item.IsValid() {
			room.RemoveItem(item, false)
			continue
		}
		// A fixture shows as part of the room, above (R9).
		if item.IsFixture() {
			continue
		}
		// Baubles share one ItemId; each is its own object with its own name.
		key := fmt.Sprintf("%d|%s|%d|%s", item.ItemId, item.EnchantType, item.EnchantTier, item.Bauble)
		if entry, exists := groundStacks[key]; exists {
			entry.count++
		} else {
			// A found bauble left lying shows where: "(on the bookshelf)".
			groundStacks[key] = &groundStack{name: item.DisplayNameFor(user.UserId) + item.BaubleSpotSuffix(), count: 1}
			groundStackOrder = append(groundStackOrder, key)
		}
	}
	for _, key := range groundStackOrder {
		entry := groundStacks[key]
		if entry.count > 1 {
			groundStuff = append(groundStuff, fmt.Sprintf(`%s <ansi fg="uses-left">(x%d)</ansi>`, entry.name, entry.count))
		} else {
			groundStuff = append(groundStuff, entry.name)
		}
	}

	// Find stashed items
	for _, item := range room.Stash {
		if !item.IsValid() {
			room.RemoveItem(item, true)
		}
		if item.StashedBy != user.UserId {
			continue
		}
		name := item.DisplayNameFor(user.UserId) + ` <ansi fg="item-stashed">(stashed)</ansi>`
		groundStuff = append(groundStuff, name)
	}

	groundStuff = append(groundStuff, details.VisibleCorpses...)

	textOut = actions.RenderGround(groundStuff, !room.IsLit(), gametime.IsNight(), user.UserId)
	if len(textOut) > 0 {
		user.SendText(messaging.CategoryRoomDescription, textOut)
	}

	// Peering into a pitch-dark room lists none of its exits (rooms.KnownExits,
	// #781). The line is left out, as the roster is, rather than reading
	// "Exits: None", which would not be true.
	if !details.ExitsDark {
		textOut, _ = templates.Process("descriptions/exits", details, user.UserId)
		user.SendText(messaging.CategoryRoomDescription, textOut)
	}

}

// fixtureLine is one fixture in the room look's descriptions/fixtures
// template (lighting 5e, R9).
type fixtureLine struct {
	Name     string
	Lit      bool // gives light, or darkens, right now
	Darkness bool // a darkness fixture: the template words it differently
}

// fixtureLines lists the room's fixtures in floor order, each lit or unlit
// from its current output (internal/itemlight).
func fixtureLines(room *rooms.Room) []fixtureLine {
	var out []fixtureLine
	for _, it := range room.Items {
		if it.IsFixture() {
			out = append(out, fixtureLine{
				Name:     it.DisplayName(),
				Lit:      itemlight.Lit(room.RoomId, it.UUID),
				Darkness: it.GetSpec().Fixture == items.FixtureDarkness,
			})
		}
	}
	return out
}

// containerRecipeInput is one input of a container recipe as look shows it:
// how many are inside, how many the recipe needs, and its display name.
type containerRecipeInput struct {
	have, need int
	name       string
}

// containerRecipeLines are the messages look sends for one container recipe:
// what it makes, then each input with its count, for a form formWidth wide
// (users.RedrawnFormWidth). Plan 3b-3, from the drawing container_recipe
// (narrow-screens-3b3-mock). The output takes its article mid-sentence (`To
// receive a Fair Copy`, items.ArticlePrefix and MidSentenceName, as `You
// receive` lines do). At 80 the lead sits at 4 and the inputs at 8; at 42 at
// 2 and 4; at 30 at 1 and 2. A line that does not fit breaks between its
// units (`To receive`, the output name, `[have/need]`, the input name), the
// rest 2 past the line's start; a name wider than the room there splits at
// a space and keeps that indent (ruling 3).
func containerRecipeLines(outputId int, output string, inputs []containerRecipeInput, formWidth int) []string {
	lead, row := 4, 8
	switch {
	case formWidth < 42:
		lead, row = 1, 2
	case formWidth < 80:
		lead, row = 2, 4
	}
	msgs := []string{strings.Join(messaging.PackUnits([]string{`<ansi fg="230">To receive</ansi>`,
		fmt.Sprintf(`<ansi fg="230">%s<ansi fg="itemname">%s</ansi>:</ansi>`, items.ArticleFor(outputId, output), items.MidSentenceName(output))},
		lead, lead+2, formWidth), "\n")}
	for _, in := range inputs {
		colorClass := "8" // None fulfilled
		if in.have == in.need {
			colorClass = "10"
		} else if in.have > 0 {
			colorClass = "3"
		}
		msgs = append(msgs, strings.Join(messaging.PackUnits([]string{
			fmt.Sprintf(`<ansi fg="%s">[%d/%d]</ansi>`, colorClass, in.have, in.need),
			`<ansi fg="itemname">` + in.name + `</ansi>`}, row, row+2, formWidth), "\n"))
	}
	return msgs
}
