package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/enchantments"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Interactive craft material selection prompt lines and recall keys.
const (
	// craftPromptSetAsideLine is shown when a non-modal craft prompt closes on another command.
	craftPromptSetAsideLine = "You set your crafting plans aside."
	// craftMaterialsChangedLine is shown when chosen materials vanish mid-prompt.
	craftMaterialsChangedLine = "Your materials changed; please start crafting again."
	// craftCancelledLine is shown when the player cancels the material menu or confirm step.
	craftCancelledLine = "Crafting cancelled."
	// craftConfirmHeadingKey stores the initial AskConfirm heading in prompt recall state.
	craftConfirmHeadingKey = "confirm_heading"
)

// craftSlotRecallKey returns the prompt recall key for unit slot origPos.
func craftSlotRecallKey(origPos int) string {
	return fmt.Sprintf("slot_%d", origPos)
}

// resolveCraftInputForMenu resolves the player's craft input while preserving
// known-recipe preference and ambiguity detection for normal crafts.
// When rest matches multiple known recipes (e.g. `craft cloak` when two cloak
// recipes are known), it returns recipe == nil so actions.InitiateCraftWithChoices
// emits the standard ambiguity refusal rather than opening a menu for one of them.
func resolveCraftInputForMenu(char *characters.Character, rest string) (*crafting.RecipeSpec, string) {
	recipe, specifier := parseCraftInput(rest)
	if candidates := crafting.FindRecipesByName(rest); len(candidates) > 0 {
		var known []*crafting.RecipeSpec
		for _, r := range candidates {
			if char.HasRecipe(r.RecipeId) {
				known = append(known, r)
			}
		}
		switch {
		case len(known) == 1:
			return known[0], ""
		case len(known) > 1:
			return nil, ""
		}
	}
	return recipe, specifier
}

// deliverCraftPreconditionFailure emits the standard player-facing refusal for
// a failed actions.ValidateCraftPreconditions result and returns true if res
// carried a failure.
func deliverCraftPreconditionFailure(user *users.UserRecord, res actions.CraftResult, rest string) bool {
	switch {
	case res.CannotSee:
		craftDeliver(user, messaging.CategoryRefusal, `You can't see well enough to work on anything here.`)
		return true
	case res.AlreadyCrafting:
		refusal.WhileBusy(user, "craft")
		return true
	case res.RecipeNotFound:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">No recipe matches '%s'.</ansi> Try <ansi fg="command">craft list</ansi>.`,
			refusal.Echo(rest)))
		return true
	case res.RecipeNotKnown:
		craftDeliver(user, messaging.CategoryRefusal, `<ansi fg="red">You don't know that recipe yet. Keep crafting to discover new ones!</ansi>`)
		return true
	case res.SkillTooLow:
		craftDeliver(user, messaging.CategoryRefusal,
			craftSkillTooLowText(res.SkillName, res.SkillMinimum, res.SkillLevel))
		return true
	case res.WrongStation:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">%s</ansi>`, actions.StationRefusalText("craft")))
		return true
	}
	return false
}

// validateEnchantTarget resolves the target equipment slot and checks the
// enchantment reservation cap before opening any material menu or pulling
// reagents from storage.
func validateEnchantTarget(user *users.UserRecord, recipe *crafting.RecipeSpec, specifier string) (string, *items.Item, string) {
	slotLabel, targetItem, errMsg := resolveEnchantSlot(&user.Character.Equipment, recipe.TargetType, specifier)
	if errMsg != "" {
		return "", nil, errMsg
	}
	if targetItem == nil {
		return "", nil, "Could not find a valid item in that slot."
	}
	if def := enchantments.GetEnchantment(recipe.EnchantType); def != nil && def.ReservePool != "" {
		pool := characters.Pool(def.ReservePool)
		added := user.Character.EnchantReserveAt(recipe.EnchantType, 0, targetItem.GetSpec().Hands, pool) -
			user.Character.ItemReserveOnPool(*targetItem, pool)
		if user.Character.WouldBreachReservationCap(pool, added) {
			return "", nil, user.Character.ReservationRefusal(pool, added)
		}
	}
	return slotLabel, targetItem, ""
}

// preValidateCraftBeforeMenu checks preconditions, carried+storage ingredient
// availability, maker-mark ownership, and (for enchanting) target slot +
// reservation cap before opening an interactive material menu or pulling items
// from storage. Returns true when crafting may proceed to material selection.
func preValidateCraftBeforeMenu(user *users.UserRecord, room *rooms.Room, recipe *crafting.RecipeSpec, specifier, rest string) bool {
	actor := &actions.UserActor{User: user, Room: room}
	preRes := actions.ValidateCraftPreconditions(actor, recipe)
	if deliverCraftPreconditionFailure(user, preRes, rest) {
		return false
	}

	char := user.Character
	storage := user.ItemStorage.GetItems()
	if ok, missing := crafting.HasIngredientsWithStorage(char.Items, char.ComponentItems, storage, recipe, char.Name); !ok {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">You are missing: %s.</ansi>`,
			recipe.IngredientDisplayName(missing)))
		return false
	}

	if ownOk, offendingName := crafting.CheckOwnComponentsWithStorage(recipe, char.Items, char.ComponentItems, storage, char.Name); !ownOk {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">The %s must be your own work. It bears another maker's mark.</ansi>`,
			offendingName))
		return false
	}

	if crafting.IsEnchantingRecipe(recipe) {
		if _, _, errMsg := validateEnchantTarget(user, recipe, specifier); errMsg != "" {
			craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, errMsg))
			return false
		}
	}

	return true
}

// craftSlotHeading builds the AskMenu heading for unit slot origPos of recipe.
func craftSlotHeading(recipe *crafting.RecipeSpec, origPos int) string {
	ing, unitIdx, totalInIng, ok := crafting.SlotMetaForOrigPos(recipe, origPos)
	if !ok {
		return fmt.Sprintf("Choose material for %s:", recipe.Name)
	}
	slotName := ing.DisplayName()
	if totalInIng > 1 {
		return fmt.Sprintf("Choose %s (%d of %d) for %s:", slotName, unitIdx+1, totalInIng, recipe.Name)
	}
	return fmt.Sprintf("Choose %s for %s:", slotName, recipe.Name)
}

// formatSlotOptionLabel formats one SlotOption for desktop menus and touch Aria labels.
func formatSlotOptionLabel(opt crafting.SlotOption) string {
	name := opt.DisplayName
	if opt.QualityLabel != "" {
		name = opt.QualityLabel + " " + name
	}

	parts := []string{name}
	switch {
	case opt.ComponentSummary != "" && opt.MakerName != "":
		parts = append(parts, fmt.Sprintf("(%s, by %s)", opt.ComponentSummary, opt.MakerName))
	case opt.ComponentSummary != "":
		parts = append(parts, fmt.Sprintf("(%s)", opt.ComponentSummary))
	case opt.MakerName != "":
		parts = append(parts, fmt.Sprintf("(by %s)", opt.MakerName))
	}

	total := opt.CarriedCount + opt.StorageCount
	parts = append(parts, fmt.Sprintf("x%d", total))

	switch {
	case opt.CarriedCount > 0 && opt.StorageCount > 0:
		parts = append(parts, "[carried + storage]")
	case opt.CarriedCount > 0:
		parts = append(parts, "[carried]")
	default:
		parts = append(parts, "[storage]")
	}

	return strings.Join(parts, " ")
}

// formatCraftChoicesSummary formats the concise confirmation summary of every
// selected ingredient and whether each unit comes from carried pools or storage.
func formatCraftChoicesSummary(
	recipe *crafting.RecipeSpec,
	choices []crafting.IngredientChoiceKey,
	inv, compInv, storage []items.Item,
	crafterName string,
) string {
	carriedCounts := make(map[crafting.IngredientChoiceKey]int)
	sampleItem := make(map[crafting.IngredientChoiceKey]items.Item)
	for _, pool := range [][]items.Item{compInv, inv} {
		for _, it := range pool {
			k := crafting.ChoiceKeyForItem(it)
			carriedCounts[k]++
			if _, exists := sampleItem[k]; !exists {
				sampleItem[k] = it
			}
		}
	}
	for _, it := range storage {
		k := crafting.ChoiceKeyForItem(it)
		if _, exists := sampleItem[k]; !exists {
			sampleItem[k] = it
		}
	}

	usedCarried := make(map[crafting.IngredientChoiceKey]int)
	parts := make([]string, 0, len(choices))
	for _, key := range choices {
		source := "[storage]"
		if usedCarried[key] < carriedCounts[key] {
			usedCarried[key]++
			source = "[carried]"
		}

		name := "material"
		if it, ok := sampleItem[key]; ok {
			name = casing.Title(it.GetSpec().Name)
		} else if spec := items.GetItemSpec(key.ItemId); spec != nil {
			name = casing.Title(spec.Name)
		}

		switch key.MaterialQuality {
		case items.QualityPoor:
			name = "Poor " + name
		case items.QualityFine:
			name = "Fine " + name
		}

		entry := name
		if key.MakerName != "" {
			entry += fmt.Sprintf(" (by %s)", key.MakerName)
		}
		entry += " " + source
		parts = append(parts, entry)
	}
	return strings.Join(parts, ", ")
}

// existingAnsweredQuestion returns a previously answered prompt question matching heading.
func existingAnsweredQuestion(p *prompt.Prompt, heading string) *prompt.Question {
	for _, q := range p.Questions {
		if q.Question == heading && q.Done {
			return q
		}
	}
	return nil
}

// resolveCraftMaterialChoices resolves per-unit-slot material choices for
// recipe, opening a non-modal AskMenu/AskConfirm flow when the recipe uses
// MaterialCategory or has multiple valid options for any slot.
//
// Fast path: when there is no active craft prompt, the recipe has no
// MaterialCategory slots, and every unit slot has exactly 1 option, it returns
// (autoChoices, true) immediately without opening any prompt.
func resolveCraftMaterialChoices(
	user *users.UserRecord,
	room *rooms.Room,
	recipe *crafting.RecipeSpec,
	specifier, rest string,
) ([]crafting.IngredientChoiceKey, bool) {
	hasActiveCraftPrompt := user.GetPrompt() != nil && user.GetPrompt().Command == "craft"
	totalUnits := crafting.TotalRecipeUnits(recipe)
	if totalUnits == 0 {
		if hasActiveCraftPrompt {
			user.ClearPrompt()
		}
		return nil, true
	}

	char := user.Character
	inv := char.Items
	compInv := char.ComponentItems
	storage := user.ItemStorage.GetItems()
	charName := char.Name

	// Fast path for unambiguous legacy ItemTag-only recipes.
	if !hasActiveCraftPrompt && !crafting.RecipeHasMaterialCategory(recipe) {
		autoChoices := make([]crafting.IngredientChoiceKey, 0, totalUnits)
		fastOK := true
		for origPos := range totalUnits {
			opts := crafting.EnumerateSlotOptions(recipe, origPos, autoChoices, inv, compInv, storage, charName)
			if len(opts) != 1 {
				fastOK = false
				break
			}
			autoChoices = append(autoChoices, opts[0].Key)
		}
		if fastOK && len(autoChoices) == totalUnits {
			return autoChoices, true
		}
	}

	cmdPrompt, _ := user.StartPrompt("craft", rest)
	if cmdPrompt == nil {
		return nil, false // refused in combat; StartPrompt already said why
	}
	cmdPrompt.NonModal = true
	cmdPrompt.SetAsideLine = craftPromptSetAsideLine

	// Load and re-validate previously recorded choices in cmdPrompt.Recall.
	prior := make([]crafting.IngredientChoiceKey, 0, totalUnits)
	for origPos := range totalUnits {
		raw, ok := cmdPrompt.Recall(craftSlotRecallKey(origPos))
		if !ok {
			break
		}
		encoded, ok := raw.(string)
		if !ok {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
			return nil, false
		}
		key, ok := crafting.DecodeChoiceKey(encoded)
		if !ok {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
			return nil, false
		}
		prior = append(prior, key)
	}
	if len(prior) > 0 {
		if ok, _ := crafting.HasIngredientsWithStorageAndChoices(inv, compInv, storage, recipe, charName, prior); !ok {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
			return nil, false
		}
	}

	// Walk remaining unit slots in original recipe order.
	for origPos := len(prior); origPos < totalUnits; origPos++ {
		heading := craftSlotHeading(recipe, origPos)

		// If the player just answered this slot's menu question, process their
		// exact response before re-enumerating so a mid-prompt disappearance of
		// the chosen item is detected rather than silently skipped.
		if answered := existingAnsweredQuestion(cmdPrompt, heading); answered != nil {
			if answered.Response == "cancel" {
				user.ClearPrompt()
				craftDeliver(user, messaging.CategorySystem, craftCancelledLine)
				return nil, false
			}
			chosenKey, ok := crafting.DecodeChoiceKey(answered.Response)
			if !ok {
				user.ClearPrompt()
				craftDeliver(user, messaging.CategorySystem, craftCancelledLine)
				return nil, false
			}
			candidatePrefix := append(append([]crafting.IngredientChoiceKey(nil), prior...), chosenKey)
			if ok, _ := crafting.HasIngredientsWithStorageAndChoices(inv, compInv, storage, recipe, charName, candidatePrefix); !ok {
				user.ClearPrompt()
				craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
				return nil, false
			}
			cmdPrompt.Store(craftSlotRecallKey(origPos), chosenKey.Encode())
			prior = append(prior, chosenKey)
			continue
		}

		opts := crafting.EnumerateSlotOptions(recipe, origPos, prior, inv, compInv, storage, charName)
		if len(opts) == 0 {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
			return nil, false
		}
		if len(opts) == 1 {
			cmdPrompt.Store(craftSlotRecallKey(origPos), opts[0].Key.Encode())
			prior = append(prior, opts[0].Key)
			continue
		}

		entries := make([]menu.Entry, len(opts))
		for i, opt := range opts {
			entries[i] = menu.Entry{
				Id:    opt.Key.Encode(),
				Label: formatSlotOptionLabel(opt),
			}
		}
		m := menu.Menu{
			Heading: heading,
			Entries: entries,
			Leave:   "Cancel",
		}
		q := cmdPrompt.AskMenu(m, "cancel")
		if !q.Done {
			user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
			return nil, false
		}
		if q.Response == "cancel" {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategorySystem, craftCancelledLine)
			return nil, false
		}
		chosenKey, ok := crafting.DecodeChoiceKey(q.Response)
		if !ok {
			user.ClearPrompt()
			craftDeliver(user, messaging.CategorySystem, craftCancelledLine)
			return nil, false
		}
		cmdPrompt.Store(craftSlotRecallKey(origPos), chosenKey.Encode())
		prior = append(prior, chosenKey)
	}

	// Final confirmation summary listing every chosen item and its source.
	summary := formatCraftChoicesSummary(recipe, prior, inv, compInv, storage, charName)
	confirmHeading := fmt.Sprintf("Craft %s using %s?", recipe.Name, summary)
	if prev, ok := cmdPrompt.Recall(craftConfirmHeadingKey); ok {
		if s, ok := prev.(string); ok && s != "" {
			confirmHeading = s
		}
	} else {
		cmdPrompt.Store(craftConfirmHeadingKey, confirmHeading)
	}

	q := cmdPrompt.AskConfirm(confirmHeading, "Yes, craft it", "Cancel")
	if !q.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return nil, false
	}
	user.ClearPrompt()
	if q.Response != "yes" {
		craftDeliver(user, messaging.CategorySystem, craftCancelledLine)
		return nil, false
	}

	// Re-validate preconditions and chosen ingredients after confirmation.
	actor := &actions.UserActor{User: user, Room: room}
	preRes := actions.ValidateCraftPreconditions(actor, recipe)
	if deliverCraftPreconditionFailure(user, preRes, rest) {
		return nil, false
	}
	if ok, _ := crafting.HasIngredientsWithStorageAndChoices(inv, compInv, storage, recipe, charName, prior); !ok {
		craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
		return nil, false
	}
	if ownOk, offendingName := crafting.CheckOwnComponentsWithStorage(recipe, inv, compInv, storage, charName); !ownOk {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">The %s must be your own work. It bears another maker's mark.</ansi>`,
			offendingName))
		return nil, false
	}
	if crafting.IsEnchantingRecipe(recipe) {
		if _, _, errMsg := validateEnchantTarget(user, recipe, specifier); errMsg != "" {
			craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, errMsg))
			return nil, false
		}
	}

	return prior, true
}
