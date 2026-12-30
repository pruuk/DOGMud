package actions

import (
	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// CraftResult describes the outcome of an InitiateCraft call.
// Callers are responsible for all player-facing messaging.
type CraftResult struct {
	// Initiated is true when multi-round crafting has been started
	// (Activity machine transitioned to Crafting).
	Initiated bool
	// ImmediateComplete is true when the recipe had TimeRounds <= 0 and
	// completed successfully in a single call.
	ImmediateComplete bool
	// ImmediateFailed is true when a staged instant recipe (Stage != "" &&
	// TimeRounds <= 0) ran its craft contest and failed.
	ImmediateFailed bool
	// RecipeNotFound is true when no recipe matched the given name.
	RecipeNotFound bool
	// RecipeNotKnown is true when the actor's character doesn't have the recipe
	// in their KnownRecipes map.
	RecipeNotKnown bool
	// SkillTooLow is true when the actor's skill rank is below the recipe
	// minimum.
	SkillTooLow bool
	// WrongStation is true when the recipe requires a station the current room
	// does not provide.
	WrongStation bool
	// MissingIngredients is true when the actor lacks one or more ingredients.
	MissingIngredients bool
	// ForeignComponent is true when the recipe requires self-crafted
	// components (RequireOwnComponents) and a matching ingredient in the
	// actor's pools was made by someone else (or has no maker at all).
	ForeignComponent bool
	// AlreadyCrafting is true when the character already has an active
	// CraftingState.
	AlreadyCrafting bool
	// AmbiguousRecipes holds the display names of multiple KNOWN recipes that
	// all matched the query (e.g. `craft cloak` when the player knows both
	// cloak recipes). Player-only: mob actors always take the tightest match.
	AmbiguousRecipes []string
	// CannotSee is true when the actor cannot see clearly enough to work
	// (TooDarkToCraft). Checked first.
	CannotSee bool

	// Descriptive data filled in on all non-error paths (for messaging).
	RecipeName           string
	SkillName            string
	SkillLevel           int
	SkillMinimum         int
	TimeRounds           int // recipe.TimeRounds — for duration-description messaging
	StationNeeded        string
	MissingTag           string
	ForeignComponentName string               // name of the offending component (ForeignComponent only)
	OutputName           string               // display name of the produced item (immediate-complete only)
	SalvagedItems        []items.Item         // recovered items on staged ImmediateFailed
	CraftError           error                // validation error from CompleteCraft (e.g. duplicate unique material)
	Recipe               *crafting.RecipeSpec // resolved recipe; render its text through Recipe.Narrate
}

// resolveCraftRecipe resolves a craft query with known-recipe preference:
//
//   - exactly one KNOWN match → that recipe
//   - multiple KNOWN matches → nil + their names, tightest first (caller
//     prompts the player to be more specific)
//   - no known match but candidates exist → the tightest candidate (the
//     known-recipe gate downstream yields the discovery message)
//   - nothing matched → nil, nil
func resolveCraftRecipe(char *characters.Character, name string) (*crafting.RecipeSpec, []string) {
	candidates := crafting.FindRecipesByName(name)
	if len(candidates) == 0 {
		return nil, nil
	}
	var known []*crafting.RecipeSpec
	for _, r := range candidates {
		if char.HasRecipe(r.RecipeId) {
			known = append(known, r)
		}
	}
	switch {
	case len(known) == 1:
		return known[0], nil
	case len(known) > 1:
		names := make([]string, 0, len(known))
		for _, r := range known {
			names = append(names, r.Name)
		}
		return nil, names
	default:
		return candidates[0], nil
	}
}

// GenericStationName is the player-facing label for any crafting station.
const GenericStationName = "crafting station"

// StationRefusalText returns the player-facing refusal sentence when an actor
// lacks a crafting station for verb (for example "craft" or "refine").
func StationRefusalText(verb string) string {
	return "You need to be at a " + GenericStationName + " to " + verb + " that."
}

// StationSatisfied reports whether char may craft a recipe requiring
// recipeStation while standing in a room whose station is roomStation.
// Any non-empty roomStation satisfies any non-empty recipeStation; Walking
// Chrysalis (portable-workshop) satisfies any station anywhere.
//
// ⚠️ THIS IS THE ONLY PLACE THE RULE LIVES, and it exists because it was
// previously copied into FIVE separate checks of which exactly ONE honoured
// Chrysifier's Walking Chrysalis (the `portable-workshop` flag). The mutation
// promises "no forge, no loom, no bench of any kind — make anything,
// anywhere", and a player holding it reported it doing nothing at all. It was
// half-working in the least visible way possible: the craft itself was allowed,
// while the recipe list said `locked`, the status column said `need forge`,
// enchanting refused outright, and storage would not release components
// off-station. Four of five signals said no, so the one that said yes was
// invisible.
//
// Take a station rule to this function. Do not re-inline it.
func StationSatisfied(char *characters.Character, recipeStation, roomStation string) bool {
	if recipeStation == "" || roomStation != "" {
		return true
	}
	if char == nil {
		return false
	}
	// Walking Chrysalis makes the body itself the workshop.
	return mutations.HasPortableWorkshop(char.Mutations)
}

// TooDarkToCraft is the one statement of the craft sight rule for both
// actors (slice 5a): crafting is fine work, so shapes by infrared are not
// enough; it needs clear sight (awake, SightFull). The player's command also
// asks it before its storage pull and enchanting branch.
func TooDarkToCraft(actor Actor) bool {
	return !messaging.CanSeeClearly(actor.GetCharacter(), actor.GetRoom())
}

// InitiateCraft attempts to begin (or immediately complete) a crafting
// operation for actor using the recipe identified by recipeName.
//
// Enchanting recipes are intentionally NOT handled here — that path requires
// player-specific target disambiguation and stays in the user command wrapper.
//
// Callers are responsible for:
//   - Skill progression (OnSkillUse)
//   - Quest engine notifications
//   - All player-facing text
func InitiateCraft(actor Actor, recipeName string) CraftResult {
	char := actor.GetCharacter()
	room := actor.GetRoom()

	// ── Can the actor see to work? ────────────────────────────────────────────
	if TooDarkToCraft(actor) {
		return CraftResult{CannotSee: true}
	}

	// ── Already crafting? ─────────────────────────────────────────────────────
	if char.IsCrafting() {
		return CraftResult{AlreadyCrafting: true}
	}

	// ── Recipe lookup ─────────────────────────────────────────────────────────
	// Known-recipe preference: `craft cloak` resolves against the recipes the
	// actor KNOWS before falling back to the tightest overall match (whose
	// known-gate below then produces the keep-crafting-to-discover message).
	recipe, ambiguous := resolveCraftRecipe(char, recipeName)
	if recipe == nil && len(ambiguous) == 0 {
		return CraftResult{RecipeNotFound: true}
	}
	if len(ambiguous) > 0 {
		if actor.IsPlayer() {
			return CraftResult{AmbiguousRecipes: ambiguous}
		}
		// Mobs can't answer a prompt — take the tightest known match.
		recipe = crafting.FindRecipeByName(ambiguous[0])
	}

	res := CraftResult{
		RecipeName:   recipe.Name,
		SkillName:    recipe.Skill,
		SkillMinimum: recipe.SkillMinimum,
		TimeRounds:   recipe.TimeRounds,
		Recipe:       recipe,
	}

	// ── Known-recipe gate ─────────────────────────────────────────────────────
	if !char.HasRecipe(recipe.RecipeId) {
		res.RecipeNotKnown = true
		return res
	}

	// ── Skill level gate ──────────────────────────────────────────────────────
	skillLevel := char.GetSkillLevel(skills.SkillTag(recipe.Skill))
	res.SkillLevel = skillLevel
	if skillLevel < recipe.SkillMinimum {
		res.SkillTooLow = true
		return res
	}

	// ── Station check ─────────────────────────────────────────────────────────
	if !StationSatisfied(char, recipe.Station, room.Station) {
		res.StationNeeded = GenericStationName
		res.WrongStation = true
		return res
	}

	// ── Ingredient check ──────────────────────────────────────────────────────
	ok, missingTag := crafting.HasIngredients(char.Items, char.ComponentItems, recipe)
	if !ok {
		res.MissingTag = missingTag
		res.MissingIngredients = true
		return res
	}

	// ── Self-crafted-component gate (require_own_components) ─────────────────
	if ownOk, offendingName := crafting.CheckOwnComponents(recipe, char.Items, char.ComponentItems, char.Name); !ownOk {
		res.ForeignComponentName = offendingName
		res.ForeignComponent = true
		return res
	}

	// ── Enchanting recipes: caller handles these (user-only complexity) ───────
	// We only proceed for normal crafting recipes here.
	if crafting.IsEnchantingRecipe(recipe) {
		// Return as if recipe not found so the user wrapper can take over.
		// Mob callers simply won't request enchanting recipes.
		return CraftResult{RecipeNotFound: true}
	}

	// ── Immediate completion (TimeRounds <= 0) ────────────────────────────────
	if recipe.TimeRounds <= 0 {
		consumed := crafting.SelectIngredients(char.Items, char.ComponentItems, recipe)
		hasContest := recipe.Stage != crafting.StageLegacy
		var contestRes contest.Result
		var salvageScore, salvageDiff float64
		if hasContest {
			sightMult := messaging.SightMult(char, room)
			craftScore := crafting.CraftScore(
				float64(char.GetStatValue(crafting.CraftPrimaryStat(recipe))), skillLevel)
			craftScore *= sightMult
			craftDiff := crafting.CraftDifficulty(
				recipe.SkillMinimum, crafting.DearestMaterialTier(consumed))
			contestRes = crafting.RunCraftContest(craftScore, craftDiff)
			salvageScore = crafting.CraftScore(
				float64(char.GetStatValue(skills.GetSkillPrimaryStat(string(skills.Salvage)))),
				char.GetSkillLevel(skills.Salvage)) * sightMult
			salvageDiff = craftDiff
		}
		compRes, err := crafting.CompleteCraft(crafting.CraftCompletionRequest{
			Recipe:        recipe,
			CraftSkill:    char.CraftQualityLevel(skillLevel),
			MakerName:     char.Name,
			CraftedRound:  util.GetRoundCount(),
			ConsumedItems: consumed,
			ContestResult: contestRes,
			HasContest:    hasContest,
			SalvageScore:  salvageScore,
			SalvageDiff:   salvageDiff,
		})
		if err != nil {
			res.CraftError = err
			return res
		}
		if compRes.Succeeded {
			// Provident Hands may preserve the materials entirely (efficient craft).
			if !char.CraftMaterialsSaved() {
				char.Items, char.ComponentItems = crafting.ConsumeIngredients(
					char.Items, char.ComponentItems, recipe)
			}
			for _, out := range compRes.Outputs {
				acquire.AcquireOrDrop(char, actor.GetUserId(), actor.GetMobInstanceId(), out, acquire.AcquireCraft)
			}
			if len(compRes.Outputs) > 0 {
				res.OutputName = compRes.Outputs[0].DisplayName()
			}
			res.ImmediateComplete = true
			return res
		}
		// Failed staged instant craft: consume ingredients and deliver auto-salvaged returns.
		char.Items, char.ComponentItems = crafting.ConsumeIngredients(
			char.Items, char.ComponentItems, recipe)
		for _, salv := range compRes.Salvaged {
			acquire.AcquireOrDrop(char, actor.GetUserId(), actor.GetMobInstanceId(), salv, acquire.AcquireCraft)
		}
		res.SalvagedItems = compRes.Salvaged
		res.ImmediateFailed = true
		return res
	}

	// ── Start multi-round crafting ────────────────────────────────────────────
	craftData := activity.CraftingData{
		RecipeId:    recipe.RecipeId,
		RoundsTotal: recipe.TimeRounds,
	}
	actorRef := state.ActorRef{
		UserId:        actor.GetUserId(),
		MobInstanceId: actor.GetMobInstanceId(),
	}
	if err := char.Activity.TransitionToCrafting(
		craftData,
		state.TransitionReason{
			Trigger: activity.TriggerCraftBegin,
			Actor:   actorRef,
		},
	); err != nil {
		res.AlreadyCrafting = true
		return res
	}

	res.Initiated = true
	return res
}
