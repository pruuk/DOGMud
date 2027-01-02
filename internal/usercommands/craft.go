package usercommands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/narration"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/textutil"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// craftDeliver sends a self-only crafting response through SendTrio. Every
// line the craft command's own delivery switch sends is addressed to the
// crafter alone -- a recipe refusal, a station or skill gate, a "you begin"
// notice -- with no second party and no room broadcast, so Actee and Observer
// are always NoLine and Room is left unset. That absence is what makes the
// move text-identical: SendTrio only hides a name when it has a room to judge
// sight by (see messaging.hideForReader), so a self-only line with no Room
// passes through unchanged regardless of what it contains.
func craftDeliver(user *users.UserRecord, cat messaging.Category, text string) {
	messaging.SendTrio(messaging.Trio{
		Actor:    messaging.Say(cat, text),
		Actee:    messaging.NoLine,
		Observer: messaging.NoLine,
	}, messaging.Audience{
		Actor:     user,
		ActorId:   user.UserId,
		ActorName: user.Character.Name,
		ActeeName: messaging.NoName,
	})
}

// craftDeliverInstant sends an instant-complete craft's lines: the crafter's
// own success line here, and the room's start and success lines through
// actions.NarrateCraftPhase (messaging M6 row 7). An instant craft tells the
// room both moments a timed craft does. Shared by both instant-complete
// sites: case result.ImmediateComplete in Craft(), and completeCraft (the
// enchanting instant path).
func craftDeliverInstant(user *users.UserRecord, room *rooms.Room, recipe *crafting.RecipeSpec, roles narration.Roles) {
	craftDeliver(user, messaging.CategoryCraft, fmt.Sprintf(`<ansi fg="green">%s</ansi>`, roles.Actor))
	actor := actions.NewUserActorInRoom(user, room)
	actions.NarrateCraftPhase(actor, recipe, crafting.PhaseStart, room)
	actions.NarrateCraftPhase(actor, recipe, crafting.PhaseSuccess, room)
}

// Craft handles the `craft` and `craft list` commands (Stage 13.1).
func Craft(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {

	rest = strings.TrimSpace(rest)

	// ── craft (bare) → only recipes craftable right now, here ─────────────────
	if rest == "" {
		return craftCraftableNow(user, room), nil
	}
	// ── craft list / craft all → full sectioned view ──────────────────────────
	if lc := strings.ToLower(rest); lc == "list" || lc == "all" {
		return craftList(user, room), nil
	}

	// ── You cannot craft what you cannot see ──────────────────────────────────
	//
	// Owner ruling 2026-09-21. Listing what you know is memory and stays
	// allowed above; an ATTEMPT to make something is refused.
	//
	// Clear sight, not shapes (actions.TooDarkToCraft): it folds blindness, an
	// unlit room and NightVision into one verdict, and crafting is fine work,
	// so making out warm shapes by infrared is not enough to do it. Sibling
	// refusals live in get.go, loot.go and shoot.go.
	hasActiveCraftPrompt := user.GetPrompt() != nil && user.GetPrompt().Command == "craft"
	if actions.TooDarkToCraft(&actions.UserActor{User: user, Room: room}) {
		if hasActiveCraftPrompt {
			user.ClearPrompt()
		}
		user.SendText(messaging.CategoryRefusal, `You can't see well enough to work on anything here.`)
		return true, nil
	}

	// ── Resolve recipe & interactive material selection ───────────────────────
	recipe, specifier := resolveCraftInputForMenu(user.Character, rest)

	var choices []crafting.IngredientChoiceKey
	if hasActiveCraftPrompt {
		// Prompt-lifecycle safety: resume an active craft prompt FIRST so any
		// cancellation or mid-prompt failure clears the prompt cleanly.
		if recipe == nil || len(recipe.Ingredients) == 0 {
			user.ClearPrompt()
		} else {
			var ready bool
			choices, ready = resolveCraftMaterialChoices(user, room, recipe, specifier, rest)
			if !ready {
				return true, nil
			}
		}
	} else if recipe != nil && len(recipe.Ingredients) > 0 {
		// Pre-validate preconditions, storage-aware ingredients, maker-mark
		// ownership, and enchanting target BEFORE opening any menu or pulling
		// from storage.
		if !preValidateCraftBeforeMenu(user, room, recipe, specifier, rest) {
			return true, nil
		}
		var ready bool
		choices, ready = resolveCraftMaterialChoices(user, room, recipe, specifier, rest)
		if !ready {
			return true, nil
		}
	}

	// ⚠️ MUST RUN BEFORE EVERY DISPATCH BELOW. See the function's own comment.
	if !ensureComponentsFromStorageWithChoices(user, room, recipe, choices) {
		return true, nil
	}

	// Enchanting dispatches here, AFTER the pull above. It used to sit before it
	// and return, which is why enchanting never drew from storage.
	if recipe != nil && crafting.IsEnchantingRecipe(recipe) {
		return craftEnchanting(specifier, recipe, choices, user, room)
	}

	// ── Normal craft path: delegate to shared action ──────────────────────────
	actor := &actions.UserActor{User: user, Room: room}
	recipeQuery := rest
	if recipe != nil {
		recipeQuery = recipe.Name
	}
	result := actions.InitiateCraftWithChoices(actor, recipeQuery, choices)

	switch {
	case result.CannotSee:
		// Unreachable today: the early refusal above already returns before
		// InitiateCraft runs. The case exists because CannotSee is part of the
		// result's contract for every caller, including mobs and the companion.
		craftDeliver(user, messaging.CategoryRefusal, `You can't see well enough to work on anything here.`)
		return true, nil

	case len(result.AmbiguousRecipes) > 0:
		list := make([]string, 0, len(result.AmbiguousRecipes))
		for _, n := range result.AmbiguousRecipes {
			list = append(list, fmt.Sprintf(`<ansi fg="cyan-bold">%s</ansi>`, n))
		}
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`You know more than one recipe like that: %s. Type more of the name to pick one.`,
			strings.Join(list, `, `)))
		return true, nil

	case result.RecipeNotFound:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">No recipe matches '%s'.</ansi> Try <ansi fg="command">craft list</ansi>.`,
			refusal.Echo(rest)))
		return true, nil

	case result.RecipeNotKnown:
		craftDeliver(user, messaging.CategoryRefusal, `<ansi fg="red">You don't know that recipe yet. Keep crafting to discover new ones!</ansi>`)
		return true, nil

	case result.AlreadyCrafting:
		refusal.WhileBusy(user, "craft")
		return true, nil

	case result.SkillTooLow:
		craftDeliver(user, messaging.CategoryRefusal,
			craftSkillTooLowText(result.SkillName, result.SkillMinimum, result.SkillLevel))
		return true, nil

	case result.WrongStation:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">%s</ansi>`, actions.StationRefusalText("craft")))
		return true, nil

	case result.MissingIngredients:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">You are missing: %s.</ansi>`,
			result.Recipe.IngredientDisplayName(storageAwareMissingTag(user, result.Recipe, result.MissingTag))))
		return true, nil

	case result.ForeignComponent:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">The %s must be your own work. It bears another maker's mark.</ansi>`,
			result.ForeignComponentName))
		return true, nil

	case result.CraftError != nil:
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, result.CraftError.Error()))
		return true, nil

	case result.ImmediateFailed:
		buttons.SetLastCraft(user.UserId, room.Station, result.Recipe.RecipeId)
		user.Character.AwardResolved(user.UserId, false,
			user.Character.CandidateFor(result.SkillName))
		roles := result.Recipe.Narrate(crafting.PhaseFailure, textutil.TokenContext{
			ActorName:      user.Character.GetCharacterName(true),
			ActorPlainName: user.Character.GetCharacterName(false),
		})
		failLine := crafting.FormatCraftFailureWithSalvage(roles.Actor, result.SalvagedItems)
		craftDeliver(user, messaging.CategoryCraft, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, failLine))
		actor := actions.NewUserActorInRoom(user, room)
		actions.NarrateCraftPhase(actor, result.Recipe, crafting.PhaseStart, room)
		actions.NarrateCraftPhase(actor, result.Recipe, crafting.PhaseFailure, room)
		return true, nil

	case result.ImmediateComplete:
		buttons.SetLastCraft(user.UserId, room.Station, result.Recipe.RecipeId)
		// InitiateCraft leaves skill progression to the caller (see its doc
		// comment), and every other completion path awards it: the multi-round
		// player path (NewRound_UserRoundTick.go), the multi-round mob path
		// (NewRound_MobRoundTick.go), and the mob immediate path
		// (mobcommands/craft.go). This one was missed, so instant recipes gave
		// players no crafting progression while mobs got it.
		// U10b-1 Task 16. won is unconditionally TRUE here, and that is not a
		// shortcut: ImmediateComplete means the recipe had TimeRounds <= 0, and
		// InitiateCraft completes those without ever running the craft contest.
		// An instant recipe cannot fail, so there is no loss branch to pay a
		// fraction on. Only the two MULTI-ROUND sites roll
		// (NewRound_UserRoundTick, NewRound_MobRoundTick).
		//
		// U10b-3: recipe difficulty moved to discovery, so there is no bonus
		// left to carry and plain AwardResolved is correct.
		user.Character.AwardResolved(user.UserId, true,
			user.Character.CandidateFor(result.SkillName))
		roles := result.Recipe.Narrate(crafting.PhaseSuccess, textutil.TokenContext{
			ActorName:      user.Character.GetCharacterName(true),
			ActorPlainName: user.Character.GetCharacterName(false),
		})
		craftDeliverInstant(user, room, result.Recipe, roles)
		notifyCraftQuest(user, room, result.Recipe.Output.ItemId)
		return true, nil

	case result.Initiated:
		// The tap repeats the last craft started at this station (M7); the
		// enchant path above never gets here, so an enchant is never recorded.
		buttons.SetLastCraft(user.UserId, room.Station, result.Recipe.RecipeId)
		craftDeliver(user, messaging.CategoryCraft, fmt.Sprintf(
			`<ansi fg="yellow">You begin crafting %s... (%s)</ansi>`,
			result.RecipeName, craftTimeDesc(result.TimeRounds)))
		actions.NarrateCraftPhase(actions.NewUserActorInRoom(user, room), result.Recipe, crafting.PhaseStart, room)
		// No quest event yet: the craft contest at the last round can still
		// fail. tickUserCrafting (hooks/NewRound_UserRoundTick.go) sends it
		// when the work succeeds.
		return true, nil
	}

	return true, nil
}

// ensureComponentsFromStorage draws any missing components for recipe out of
// the player's storage so a craft can proceed. No-op when the components are
// already carried, when the recipe is nil or unknown, or when the player could
// not craft here anyway. All-or-nothing: PlanStoragePull returns
// complete=false if storage cannot cover the whole shortfall, and then nothing
// moves.
//
// ⚠️ THIS MUST RUN BEFORE EVERY DISPATCH IN Craft(), AND ITS POSITION IS THE
// ONLY THING THAT MAKES IT CORRECT. It was previously an inline block sitting
// BELOW the enchanting route, which returned first — so enchanting never pulled
// at all and `craft honed-edge weapon` reported "You are missing:
// binding-paste" with 152 of them in storage. Both halves were individually
// right; only the order was wrong, which is exactly the kind of defect a unit
// test on either half cannot see.
//
// It is a named function rather than an inline block so that the next dispatch
// path added to Craft() has something obvious to sit below, and so the guard in
// craft_storage_order_test.go can assert no `return` sneaks in above it.
//
// ⚠️ THE SAME FAMILY OF DEFECT CAME BACK ON 2026-09-21, and the earlier fix
// above did not cover it. `craft setting` reported "You are missing:
// copper-wire." with 39 Copper Wire in the bank. This time the ORDER was
// right: the pull ran, found it could not cover chrysalis-shard as well, and
// correctly moved nothing. What was wrong was the REPORT. Every refusal below
// was written from crafting.HasIngredients, which sees only what is carried
// and names the first short tag in recipe order, and copper-wire is listed
// first. So the fix is not ordering but crafting.HasIngredientsWithStorage,
// reached through storageAwareMissingTag at all three player-facing sites.
//
// Read those two together: running before the dispatch is necessary and is
// not sufficient. A path that runs after the pull still has to ask a
// storage-aware question, because all-or-nothing means the pull legitimately
// leaves a shortfall in place.
//
// ⚠️ Running before the dispatch also means this function owns every gate
// that would refuse the craft anyway. IsCrafting is one: it is not returned
// until actions.InitiateCraft below, so without the guard in the clause
// below, a busy player had their bank emptied onto their person and was then
// told to finish what they were doing. Take such a gate INTO the clause; an
// early return in Craft() would skip the pull for every path beneath it,
// which is the original defect again.
//
// ⚠️ The station clause MUST track actions.StationSatisfied, which honours
// Chrysifier's Walking Chrysalis. When those two disagreed, a Chrysifier could
// craft anywhere but never receive components off-station, which read as the
// mutation doing nothing at all.
func ensureComponentsFromStorage(user *users.UserRecord, room *rooms.Room, recipe *crafting.RecipeSpec) {
	_ = ensureComponentsFromStorageWithChoices(user, room, recipe, nil)
}

// ensureComponentsFromStorageWithChoices draws any missing components needed
// to satisfy recipe under optional per-unit-slot choices out of storage.
// Returns true when crafting may proceed, or false when an encumbrance refusal
// or mid-prompt material loss must abort dispatch.
func ensureComponentsFromStorageWithChoices(
	user *users.UserRecord,
	room *rooms.Room,
	recipe *crafting.RecipeSpec,
	choices []crafting.IngredientChoiceKey,
) bool {
	// char.IsCrafting() is the SAME predicate actions.InitiateCraft uses for
	// its AlreadyCrafting result, and the two must not drift: this function
	// runs above the dispatch, so a busy player used to have components
	// hauled out of the bank onto their person and then be refused anyway
	// with "You are already working on something."
	if recipe == nil ||
		user.Character.IsCrafting() ||
		!actions.StationSatisfied(user.Character, recipe.Station, room.Station) ||
		!user.Character.HasRecipe(recipe.RecipeId) {
		return true
	}
	if ok, _ := crafting.HasIngredientsWithChoices(user.Character.Items, user.Character.ComponentItems, recipe, choices); ok {
		return true
	}
	pull, complete := crafting.PlanStoragePullWithChoices(recipe, user.Character.Items, user.Character.ComponentItems, user.ItemStorage.GetItems(), user.Character.Name, choices)
	if !complete {
		if len(choices) > 0 {
			craftDeliver(user, messaging.CategoryRefusal, craftMaterialsChangedLine)
			return false
		}
		return true
	}
	for _, itm := range pull {
		// storageRemoveQuiet takes one unit out of storage and puts storage
		// back as it was when the character cannot carry it, so an
		// over-encumbered player cannot destroy banked components.
		if storageRemoveQuiet(user, itm) {
			craftDeliver(user, messaging.CategoryLoot, fmt.Sprintf(`You draw <ansi fg="item">%s</ansi> from storage.`, itm.DisplayName()))
		} else {
			craftDeliver(user, messaging.CategoryRefusal, `You're too encumbered to draw any more from storage.`)
			return false
		}
	}
	return true
}

// craftSkillCloseFraction is the share of a recipe's skill minimum at which
// the refusal reads "just beyond" rather than "well beyond". A ratio, not a
// point gap, because recipe minimums run from single digits to 65.
const craftSkillCloseFraction = 0.8

// craftSkillTooLowText is the one skill-too-low refusal for craft. It never
// prints the recipe minimum or the player's skill (owner ruling 2026-09-13).
func craftSkillTooLowText(skillName string, minimum, level int) string {
	if float64(level) >= float64(minimum)*craftSkillCloseFraction {
		return fmt.Sprintf(
			`<ansi fg="red">That recipe is just beyond your %s skill. A little more practice should do it.</ansi>`,
			skillName)
	}
	return fmt.Sprintf(
		`<ansi fg="red">That recipe is well beyond your %s skill for now.</ansi>`,
		skillName)
}

// parseCraftInput is the one reading of craft's input (typed craft and the
// touch deck's guard share it): the recipe it names and the enchant slot
// specifier after the recipe's name ("ring#2"; "" with none). Input may be
// "recipe-name item-name", so progressively shorter prefixes are tried:
// "honed-edge knuckles", then "honed-edge". This handles hyphenated recipe
// names with an item target. The specifier is what follows the recipe's
// name, or its id, at the start of the input; recipe is nil when no prefix
// names one.
func parseCraftInput(rest string) (*crafting.RecipeSpec, string) {
	rest = strings.TrimSpace(rest)
	recipe := crafting.FindRecipeByName(rest)
	if recipe == nil {
		words := strings.Fields(rest)
		for i := len(words) - 1; i >= 1; i-- {
			candidate := strings.Join(words[:i], " ")
			if r := crafting.FindRecipeByName(candidate); r != nil {
				recipe = r
				break
			}
		}
	}
	if recipe == nil {
		return nil, ""
	}
	specifier := ""
	restLower := strings.ToLower(rest)
	if recipeName := strings.ToLower(recipe.Name); strings.HasPrefix(restLower, recipeName) {
		specifier = strings.TrimSpace(rest[len(recipeName):])
	} else if strings.HasPrefix(restLower, strings.ToLower(recipe.RecipeId)) {
		specifier = strings.TrimSpace(rest[len(recipe.RecipeId):])
	}
	return recipe, specifier
}

// craftEnchanting handles the enchanting sub-path of craft, which requires
// player-specific target disambiguation not available to mob actors.
// specifier is the slot the player named after the recipe (parseCraftInput),
// "" for none.
func craftEnchanting(specifier string, recipe *crafting.RecipeSpec, choices []crafting.IngredientChoiceKey, user *users.UserRecord, room *rooms.Room) (bool, error) {
	// Known-recipe gate
	if !user.Character.HasRecipe(recipe.RecipeId) {
		craftDeliver(user, messaging.CategoryRefusal, `<ansi fg="red">You don't know that recipe yet. Keep crafting to discover new ones!</ansi>`)
		return true, nil
	}

	// Already crafting?
	if user.Character.IsCrafting() {
		refusal.WhileBusy(user, "craft")
		return true, nil
	}

	// Skill gate
	skillLevel := user.Character.GetSkillLevel(skills.SkillTag(recipe.Skill))
	if skillLevel < recipe.SkillMinimum {
		craftDeliver(user, messaging.CategoryRefusal,
			craftSkillTooLowText(recipe.Skill, recipe.SkillMinimum, skillLevel))
		return true, nil
	}

	// Station check
	if !actions.StationSatisfied(user.Character, recipe.Station, room.Station) {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">%s</ansi>`, actions.StationRefusalText("craft")))
		return true, nil
	}

	// Ingredient check
	ok, missing := crafting.HasIngredientsWithChoices(user.Character.Items, user.Character.ComponentItems, recipe, choices)
	if !ok {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">You are missing: %s.</ansi>`,
			recipe.IngredientDisplayName(storageAwareMissingTag(user, recipe, missing))))
		return true, nil
	}

	// Self-crafted-component check (require_own_components)
	if ownOk, offendingName := crafting.CheckOwnComponentsWithChoices(recipe, user.Character.Items, user.Character.ComponentItems, user.Character.Name, choices); !ownOk {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(
			`<ansi fg="red">The %s must be your own work. It bears another maker's mark.</ansi>`,
			offendingName))
		return true, nil
	}

	// Slot-based target resolution + reservation cap check.
	slotLabel, targetItem, errMsg := validateEnchantTarget(user, recipe, specifier)
	if errMsg != "" {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, errMsg))
		return true, nil
	}

	// Safety: complete immediately if time_rounds <= 0
	if recipe.TimeRounds <= 0 {
		completeCraftWithChoices(user, room, recipe, choices)
		return true, nil
	}

	// Start multi-round enchanting with the resolved slot and chosen reagents.
	craftData := activity.CraftingData{
		RecipeId:          recipe.RecipeId,
		RoundsTotal:       recipe.TimeRounds,
		TargetSlot:        slotLabel,
		SelectedMaterials: actions.SelectedMaterialsFromChoices(choices),
	}
	if err := user.Character.Activity.TransitionToCrafting(
		craftData,
		state.TransitionReason{
			Trigger: activity.TriggerCraftBegin,
			Actor:   state.ActorRef{UserId: user.UserId},
		},
	); err != nil {
		refusal.WhileBusy(user, "craft")
		return true, nil
	}
	craftDeliver(user, messaging.CategoryCraft, fmt.Sprintf(
		`<ansi fg="yellow">You begin enchanting <ansi fg="itemname">%s</ansi>... (%s)</ansi>`,
		targetItem.DisplayName(), craftTimeDesc(recipe.TimeRounds)))
	actions.NarrateCraftPhase(actions.NewUserActorInRoom(user, room), recipe, crafting.PhaseStart, room)
	// No quest event yet: the enchant lands, or not, at the last round
	// (tickUserCrafting sends it then).

	return true, nil
}

// notifyCraftQuest sends the `craft` command event to the quest engine. It is
// sent when a craft COMPLETES and succeeds, never when one begins: a timed
// craft rolls its contest at the last round and can fail, and a quest step
// advances only when the action succeeds (owner, 2026-10-17; a failed brew
// used to grant quest 38's brew step). The timed-craft twin of this call is in
// tickUserCrafting (hooks/NewRound_UserRoundTick.go).
func notifyCraftQuest(user *users.UserRecord, room *rooms.Room, itemId int) {
	questengine.NotifyCommand(user, room.RoomId, "craft", questengine.TargetItem(itemId))
}

// classifyRecipe buckets a known recipe for the current room: "ready" (makeable
// now, incl. from this room's storage), "missing" (skill+station OK, lack mats),
// or "locked" (wrong/absent station or skill too low).
func classifyRecipe(user *users.UserRecord, room *rooms.Room, r *crafting.RecipeSpec) string {
	lvl := user.Character.GetSkillLevel(skills.SkillTag(r.Skill))
	if lvl < r.SkillMinimum {
		return "locked"
	}
	if !actions.StationSatisfied(user.Character, r.Station, room.Station) {
		return "locked"
	}
	if ok, _ := crafting.HasIngredients(user.Character.Items, user.Character.ComponentItems, r); ok {
		return "ready"
	}
	// Completable by pulling from the player's storage (auto-pulled at craft time).
	if storageCompletable(user, r) {
		return "ready"
	}
	return "missing"
}

// craftCraftableNow prints only the recipes the player can craft right now in
// the current room (materials in hand or completable from this room's storage),
// each as a craftRow laid out for the reader's width (craftRowLines).
func craftCraftableNow(user *users.UserRecord, room *rooms.Room) bool {
	formWidth := users.RedrawnFormWidth(user.WrapWidth())
	all := crafting.GetAll()

	// Collect known + ready recipes, grouped by skill for a stable ordering.
	bySkill := make(map[string][]*crafting.RecipeSpec)
	skillSet := make(map[string]struct{})
	ready := 0
	for id, r := range all {
		if !user.Character.HasRecipe(id) {
			continue
		}
		if classifyRecipe(user, room, r) != "ready" {
			continue
		}
		bySkill[r.Skill] = append(bySkill[r.Skill], r)
		skillSet[r.Skill] = struct{}{}
		ready++
	}

	user.SendBlankLine(messaging.CategorySystem)
	user.SendText(messaging.CategoryScreen, `<ansi fg="green-bold"> .:. Ready to Craft .:.</ansi>`)

	if ready == 0 {
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow">Nothing you can craft here right now. Try <ansi fg="cyan-bold">craft list</ansi> to see everything you know.</ansi>`)
		user.SendBlankLine(messaging.CategorySystem)
		return true
	}

	skillNames := make([]string, 0, len(skillSet))
	for sk := range skillSet {
		skillNames = append(skillNames, sk)
	}
	sort.Strings(skillNames)

	for _, skillName := range skillNames {
		recipes := bySkill[skillName]
		sort.SliceStable(recipes, func(i, j int) bool { return recipes[i].Name < recipes[j].Name })
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategoryScreen, fmt.Sprintf(
			`<ansi fg="yellow">%s</ansi>`,
			titleCase(strings.ReplaceAll(skillName, "-", " "))))
		for _, r := range recipes {
			user.SendText(messaging.CategoryScreen, strings.Join(craftRowLines(newCraftRow(r, "V", ""), 2, formWidth), "\n"))
		}
	}

	user.SendBlankLine(messaging.CategorySystem)
	user.SendText(messaging.CategorySystem, `<ansi fg="cyan">Type <ansi fg="cyan-bold">craft list</ansi> to see every recipe you know.</ansi>`)
	user.SendBlankLine(messaging.CategorySystem)
	return true
}

// craftList prints all known recipes, sectioned by craftability — Ready to
// craft, Missing ingredients, then Locked — with per-recipe status details.
func craftList(user *users.UserRecord, room *rooms.Room) bool {
	all := crafting.GetAll()
	if len(all) == 0 {
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow">No crafting recipes are currently available.</ansi>`)
		return true
	}

	// Filter to only known recipes
	known := make(map[string]*crafting.RecipeSpec)
	for id, r := range all {
		if user.Character.HasRecipe(id) {
			known[id] = r
		}
	}

	if len(known) == 0 {
		user.SendText(messaging.CategorySystem, `<ansi fg="yellow">You haven't discovered any crafting recipes yet.</ansi>`)
		return true
	}

	// Bucket every known recipe by craftability, keyed by skill within the
	// bucket so we can preserve the existing per-skill grouping inside sections.
	type bucket struct {
		bySkill map[string][]*crafting.RecipeSpec
	}
	buckets := map[string]*bucket{
		"ready":   {bySkill: map[string][]*crafting.RecipeSpec{}},
		"missing": {bySkill: map[string][]*crafting.RecipeSpec{}},
		"locked":  {bySkill: map[string][]*crafting.RecipeSpec{}},
	}
	for _, r := range known {
		b := buckets[classifyRecipe(user, room, r)]
		b.bySkill[r.Skill] = append(b.bySkill[r.Skill], r)
	}

	// Overall completion accounting (known vs total across all skills).
	totalKnown := 0
	grandTotal := 0
	{
		countedSkills := make(map[string]struct{})
		for _, r := range known {
			countedSkills[r.Skill] = struct{}{}
		}
		for skillName := range countedSkills {
			allForSkill := crafting.GetAllForSkill(skillName)
			for _, r := range allForSkill {
				grandTotal++
				if user.Character.HasRecipe(r.RecipeId) {
					totalKnown++
				}
			}
		}
	}

	// Each row is a craftRow laid out for the reader's width
	// (craftRowLines): 4 in under its skill heading, 3 at 30 columns.
	formWidth := users.RedrawnFormWidth(user.WrapWidth())
	rowIndent := 4
	if formWidth < 42 {
		rowIndent = 3
	}

	user.SendBlankLine(messaging.CategorySystem)
	user.SendText(messaging.CategoryScreen, `<ansi fg="cyan-bold"> .:. Crafting Recipes .:.</ansi>`)

	// Ordered sections, actionable ones first.
	sections := []struct {
		key    string
		header string
	}{
		{"ready", `<ansi fg="green-bold">Ready to craft</ansi>`},
		{"missing", `<ansi fg="yellow-bold">Missing ingredients</ansi>`},
		{"locked", `<ansi fg="red-bold">Locked (station or skill)</ansi>`},
	}

	for _, sec := range sections {
		b := buckets[sec.key]
		if len(b.bySkill) == 0 {
			continue
		}
		user.SendBlankLine(messaging.CategorySystem)
		user.SendText(messaging.CategoryScreen, fmt.Sprintf(` %s`, sec.header))

		// Sort skill names within the section for stable output.
		skillNames := make([]string, 0, len(b.bySkill))
		for sk := range b.bySkill {
			skillNames = append(skillNames, sk)
		}
		sort.Strings(skillNames)

		for _, skillName := range skillNames {
			skillLevel := user.Character.GetSkillLevel(skills.SkillTag(skillName))

			recipes := b.bySkill[skillName]
			sort.SliceStable(recipes, func(i, j int) bool { return recipes[i].Name < recipes[j].Name })

			user.SendText(messaging.CategoryScreen, fmt.Sprintf(
				`  <ansi fg="yellow">%s</ansi> <ansi fg="white">(%s)</ansi>`,
				titleCase(strings.ReplaceAll(skillName, "-", " ")), skills.GetSkillRankDescription(skillLevel)))

			for _, r := range recipes {
				indicator, reason := recipeStatus(user, room, r, skillLevel)
				user.SendText(messaging.CategoryScreen, strings.Join(craftRowLines(newCraftRow(r, indicator, reason), rowIndent, formWidth), "\n"))
			}
		}
	}

	// Overall completion
	overallDesc := recipeCompletionTier(totalKnown, grandTotal)
	user.SendBlankLine(messaging.CategorySystem)
	user.SendText(messaging.CategoryScreen, strings.Join(craftFooterLines("cyan", "Overall recipe knowledge:", overallDesc, formWidth), "\n"))
	user.SendBlankLine(messaging.CategorySystem)
	return true
}

// recipeCompletionTier returns a descriptive tier for how many recipes
// are known out of a total. No hard numbers shown to the player.
func recipeCompletionTier(known, total int) string {
	if total <= 0 {
		return "unknown"
	}
	pct := float64(known) / float64(total) * 100
	switch {
	case pct < 15:
		return "a handful of recipes"
	case pct < 35:
		return "a modest collection"
	case pct < 60:
		return "a solid repertoire"
	case pct < 85:
		return "an extensive catalog"
	default:
		return "near-complete mastery"
	}
}

// recipeStatus returns the indicator character and a blocking reason string.
// indicator is "✓" if craftable, "✗" otherwise. reason is "" if craftable.
func recipeStatus(user *users.UserRecord, room *rooms.Room, r *crafting.RecipeSpec, skillLevel int) (string, string) {
	if skillLevel < r.SkillMinimum {
		return "X", fmt.Sprintf("%s skill required", skills.GetSkillRankDescription(r.SkillMinimum))
	}
	if !actions.StationSatisfied(user.Character, r.Station, room.Station) {
		return "X", "need " + actions.GenericStationName
	}
	// Storage counts toward BOTH halves of this answer. Components are
	// auto-pulled at craft time, so a recipe the bank can complete shows as
	// ready (matching the "Ready to craft" section), and one it cannot is
	// short of whatever the bank ALSO lacks, which is not necessarily the
	// first tag a carried-only count comes up short on.
	ok, missing := crafting.HasIngredientsWithStorage(
		user.Character.Items, user.Character.ComponentItems, user.ItemStorage.GetItems(), r, user.Character.Name)
	if !ok {
		return "X", fmt.Sprintf("missing %s", r.IngredientDisplayName(missing))
	}
	return "V", ""
}

// storageAwareMissingTag re-answers "what are you actually missing?" with the
// player's storage counted alongside what they carry, and is what every
// player-facing craft refusal must print.
//
// 🐛 Prod defect, owner 2026-09-21. `craft setting` said "You are missing:
// copper-wire." to a player with 39 Copper Wire in the bank. The storage pull
// is all-or-nothing by owner ruling, so a shortfall the bank cannot fully
// cover moves nothing at all, and the refusal was then written from a
// carried-only count that names the FIRST short tag in recipe order.
// chrysalis-setting lists copper-wire first; the real blocker was
// chrysalis-shard, listed second and absent everywhere.
//
// ⚠️ This lives in the command layer, not in actions.InitiateCraft, because
// storage hangs off the USER RECORD and InitiateCraft is shared with mobs,
// which have none. storageCompletable is the same split for the same reason.
//
// fallback is the carried-only tag the caller already has. It is returned
// when there is no recipe to recompute against, and when the storage-aware
// count says the recipe IS satisfiable -- which only happens if the pull was
// cut short by encumbrance, and in that case the carried-only answer is the
// truthful one.
func storageAwareMissingTag(user *users.UserRecord, r *crafting.RecipeSpec, fallback string) string {
	if r == nil {
		return fallback
	}
	ok, missing := crafting.HasIngredientsWithStorage(
		user.Character.Items, user.Character.ComponentItems, user.ItemStorage.GetItems(), r, user.Character.Name)
	if ok {
		return fallback
	}
	return missing
}

// storageCompletable reports whether recipe r could be crafted right now by
// auto-pulling its missing components from the player's storage.
//
// ⚠️ Enchanting recipes USED to be excluded here, on the grounds that they
// "route to craftEnchanting, which does not pull". They pull now — the route
// moved below the pull in Craft() — so excluding them would make the recipe
// list claim a craft is impossible that would in fact succeed.
func storageCompletable(user *users.UserRecord, r *crafting.RecipeSpec) bool {
	_, complete := crafting.PlanStoragePull(r, user.Character.Items, user.Character.ComponentItems, user.ItemStorage.GetItems(), user.Character.Name)
	return complete
}

// completeCraft resolves a craft instantly (used when time_rounds <= 0).
func completeCraft(user *users.UserRecord, room *rooms.Room, recipe *crafting.RecipeSpec) {
	completeCraftWithChoices(user, room, recipe, nil)
}

// completeCraftWithChoices resolves an instant craft (time_rounds <= 0) using
// the selected ingredient choices.
func completeCraftWithChoices(user *users.UserRecord, room *rooms.Room, recipe *crafting.RecipeSpec, choices []crafting.IngredientChoiceKey) {
	consumed, ok := crafting.SelectIngredientsWithChoices(user.Character.Items, user.Character.ComponentItems, recipe, choices)
	if !ok {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">You no longer have the materials you selected for %s.</ansi>`, recipe.Name))
		return
	}
	skillLevel := user.Character.GetSkillLevel(skills.SkillTag(recipe.Skill))
	compRes, err := crafting.CompleteCraft(crafting.CraftCompletionRequest{
		Recipe:        recipe,
		CraftSkill:    user.Character.CraftQualityLevel(skillLevel),
		MakerName:     user.Character.Name,
		CraftedRound:  util.GetRoundCount(),
		ConsumedItems: consumed,
		HasContest:    false,
	})
	if err != nil {
		craftDeliver(user, messaging.CategoryRefusal, fmt.Sprintf(`<ansi fg="red">%s</ansi>`, err.Error()))
		return
	}
	user.Character.Items, user.Character.ComponentItems, _ = crafting.ConsumeIngredientsWithChoices(user.Character.Items, user.Character.ComponentItems, recipe, choices)
	for _, out := range compRes.Outputs {
		acquire.AcquireItemOrDrop(user, out, acquire.AcquireCraft)
	}
	roles := recipe.Narrate(crafting.PhaseSuccess, textutil.TokenContext{
		ActorName:      user.Character.GetCharacterName(true),
		ActorPlainName: user.Character.GetCharacterName(false),
	})
	craftDeliverInstant(user, room, recipe, roles)
	notifyCraftQuest(user, room, recipe.Output.ItemId)
}

// titleCase capitalises the first letter of each space-separated word.
func titleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// craftTimeDesc returns a qualitative description for crafting duration.
func craftTimeDesc(rounds int) string {
	switch {
	case rounds <= 1:
		return "instant"
	case rounds <= 3:
		return "quick"
	case rounds <= 6:
		return "moderate"
	case rounds <= 10:
		return "lengthy"
	default:
		return "prolonged"
	}
}
