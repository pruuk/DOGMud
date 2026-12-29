// Package crafting implements the data-driven recipe and crafting framework (Stage 13.1).
// New recipes require only a YAML file in _datafiles/world/dogmud/recipes/<skill>/<id>.yaml.
package crafting

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Recipe stage constants classify how a recipe resolves its multiplier curve
// and output construction.
const (
	// StageLegacy indicates an unmigrated recipe using legacy craft completion.
	StageLegacy = ""
	// StageComponent produces a crafted component using the component multiplier curve without rolling gear affixes.
	StageComponent = "component"
	// StageSingle produces a finished single-stage item using the component multiplier curve and stat rolling.
	StageSingle = "single"
	// StageAssembly produces a finished multi-component item using the assembly multiplier curve and stat rolling.
	StageAssembly = "assembly"
	// StageCapstone produces a curated capstone item using the assembly multiplier curve while preserving curated template fields.
	StageCapstone = "capstone"
)

// RecipeIngredient describes a single ingredient requirement for a recipe.
type RecipeIngredient struct {
	ItemTag  string `yaml:"item_tag"`
	Quantity int    `yaml:"quantity"`
}

// RecipeOutput describes the item produced by a successful craft.
type RecipeOutput struct {
	ItemId   int `yaml:"item_id"`
	Quantity int `yaml:"quantity"`
}

// RecipeSpec is the data-driven definition of a crafting recipe loaded from YAML.
type RecipeSpec struct {
	RecipeId             string             `yaml:"id"`
	Name                 string             `yaml:"name"`
	Aliases              []string           `yaml:"aliases,omitempty"` // short single-word invocation forms
	Skill                string             `yaml:"skill"`
	Stage                string             `yaml:"stage,omitempty"` // "", "component", "single", "assembly", "capstone"
	SkillMinimum         int                `yaml:"skill_minimum"`
	RequireOwnComponents bool               `yaml:"require_own_components,omitempty"` // crafted-component ingredients must carry the crafter's MakerName
	LearnOnly            bool               `yaml:"learn_only,omitempty"`             // excluded from craft-discovery; taught only by a talk sale's teachesRecipes, a quest learn_recipe, or admin learn
	Station              string             `yaml:"station"`                          // "" = no station required
	TimeRounds           int                `yaml:"time_rounds"`
	Ingredients          []RecipeIngredient `yaml:"ingredients"`
	Output               RecipeOutput       `yaml:"output"`
	TargetType           string             `yaml:"target_type,omitempty"`  // equipment type consumed as enchanting input
	EnchantType          string             `yaml:"enchant_type,omitempty"` // enchantment ID to apply to target
	// The crafter's own line for each outcome. The authored keys name the
	// OUTCOME and then the AUDIENCE, in the canonical role vocabulary every
	// narration store shares since M4b-1; the crafter is the actor.
	SuccessMessage string `yaml:"success_actor"`
	FailureMessage string `yaml:"failure_actor"`
	// Observer slot for the room watching the crafter (M3 item 6). Unread
	// since messaging M6 row 7, which moved every craft's room line to the
	// per-skill crafting-messages store and actions.NarrateCraftPhase. It
	// stays in the schema for the crafting rework to keep as an override or
	// drop, and the validator still checks any that get authored.
	SuccessRoomMessage string `yaml:"success_observer,omitempty"`
	FailureRoomMessage string `yaml:"failure_observer,omitempty"`
}

// Id implements fileloader.Loadable.
func (r *RecipeSpec) Id() string { return r.RecipeId }

// Filepath implements fileloader.Loadable.
// Returns "skill/id.yaml" using the OS path separator so the fileloader path check passes.
func (r *RecipeSpec) Filepath() string {
	return util.FilePath(r.Skill + "/" + r.RecipeId + ".yaml")
}

// Validate implements fileloader.Loadable.
func (r *RecipeSpec) Validate() error {
	if r.RecipeId == "" {
		return fmt.Errorf("recipe id cannot be empty")
	}
	if r.Name == "" {
		return fmt.Errorf("recipe %q: name cannot be empty", r.RecipeId)
	}
	if r.Skill == "" {
		return fmt.Errorf("recipe %q: skill cannot be empty", r.RecipeId)
	}
	// Enchanting recipes use target_type instead of output
	if r.Output.ItemId < 1 && r.EnchantType == "" {
		return fmt.Errorf("recipe %q: output.item_id must be > 0 (or enchant_type must be set)", r.RecipeId)
	}
	// An instant craft (time_rounds <= 0) completes through completeCraft,
	// which makes the output item and never applies an enchant, so an
	// instant enchant would eat its ingredients for nothing (#692). Only the
	// timed path (NewRound_UserRoundTick) applies EnchantType.
	if r.EnchantType != "" && r.TimeRounds <= 0 {
		return fmt.Errorf("recipe %q: an enchant recipe needs time_rounds of 1 or more (instant crafts cannot apply an enchant)", r.RecipeId)
	}
	switch r.Stage {
	case StageLegacy, StageComponent, StageSingle, StageAssembly, StageCapstone:
	default:
		return fmt.Errorf("recipe %q: invalid stage %q (must be %q, %q, %q, %q, or %q)",
			r.RecipeId, r.Stage, StageLegacy, StageComponent, StageSingle, StageAssembly, StageCapstone)
	}
	seenUnique := make(map[int]string)
	for _, ing := range r.Ingredients {
		spec := items.FindSpecByComponentTag(ing.ItemTag)
		if spec == nil || spec.MaterialTier != items.MaterialTierUnique {
			continue
		}
		if ing.Quantity > 1 {
			return fmt.Errorf("recipe %q: unique-tier ingredient %q (item %d) cannot require quantity %d (max 1)",
				r.RecipeId, ing.ItemTag, spec.ItemId, ing.Quantity)
		}
		if prevTag, dup := seenUnique[spec.ItemId]; dup {
			return fmt.Errorf("recipe %q: unique-tier item %d referenced multiple times (%q and %q)",
				r.RecipeId, spec.ItemId, prevTag, ing.ItemTag)
		}
		seenUnique[spec.ItemId] = ing.ItemTag
	}
	return r.validateNarration()
}

// Package-level registry, populated by LoadRecipeFiles.
var allRecipes map[string]*RecipeSpec

// LoadRecipeFiles reads all YAML files from the recipes/ data directory and
// populates the in-memory registry. Called once at startup from main.go.
func LoadRecipeFiles() {
	start := time.Now()

	dataPath := string(configs.GetFilePathsConfig().DataFiles) + `/recipes`
	tmpAll, err := fileloader.LoadAllFlatFiles[string, *RecipeSpec](dataPath)
	if err != nil {
		panic(fmt.Errorf("filepath: %s: %w", dataPath, err))
	}

	allRecipes = tmpAll

	// Validate alias uniqueness within the recipe namespace and ensure no alias
	// collides with any RecipeId (panic on violation, mirroring the spell validator).
	seen := make(map[string]string, len(allRecipes)) // alias -> recipeId
	for _, r := range allRecipes {
		for _, a := range r.Aliases {
			a = strings.ToLower(strings.TrimSpace(a))
			if a == "" || a == r.RecipeId {
				continue // blank, or a redundant self-alias (already resolves via the id)
			}
			if _, clash := allRecipes[a]; clash {
				panic(fmt.Sprintf("recipe alias %q (on %s) collides with a recipe id", a, r.RecipeId))
			}
			if other, dup := seen[a]; dup {
				panic(fmt.Sprintf("duplicate recipe alias %q on %s and %s", a, other, r.RecipeId))
			}
			seen[a] = r.RecipeId
		}
	}

	mudlog.Info("crafting.LoadRecipeFiles()", "loadedCount", len(allRecipes), "Time Taken", time.Since(start))
}

// GetRecipe returns the RecipeSpec for a given id, or nil if not found.
func GetRecipe(id string) *RecipeSpec {
	if allRecipes == nil {
		return nil
	}
	return allRecipes[id]
}

// GetAll returns the full recipe registry map.
func GetAll() map[string]*RecipeSpec {
	return allRecipes
}

// recipeByOutputId is a lazy-built index from output item ID to recipe.
var recipeByOutputId map[int]*RecipeSpec

// GetRecipeByOutputItemId returns the recipe that produces the given item ID,
// or nil if no recipe outputs that item. Builds an index on first call.
func GetRecipeByOutputItemId(itemId int) *RecipeSpec {
	if recipeByOutputId == nil {
		recipeByOutputId = make(map[int]*RecipeSpec)
		for _, r := range allRecipes {
			if r.Output.ItemId > 0 {
				recipeByOutputId[r.Output.ItemId] = r
			}
		}
	}
	return recipeByOutputId[itemId]
}

// FindRecipesByName does a case-insensitive, TIERED search across recipes and
// returns every match from the highest-priority tier that has any:
//
//  1. exact recipe name
//  2. exact declared alias
//  3. substring of the recipe name
//
// Results are deterministically ordered — tightest name first (shortest name
// containing the query), alphabetical on ties — so callers that take the first
// element get the closest match every time. The old single-result search
// returned the first hit of a MAP iteration, which made `craft cloak`
// non-deterministic between cattail-down-cloak and wool-cloak (2026-08-03).
func FindRecipesByName(name string) []*RecipeSpec {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return nil
	}

	var exact, alias, sub []*RecipeSpec
	for _, r := range allRecipes {
		rn := strings.ToLower(r.Name)
		if rn == lower {
			exact = append(exact, r)
			continue
		}
		aliased := false
		for _, a := range r.Aliases {
			if strings.ToLower(strings.TrimSpace(a)) == lower {
				alias = append(alias, r)
				aliased = true
				break
			}
		}
		if aliased {
			continue
		}
		if strings.Contains(rn, lower) {
			sub = append(sub, r)
		}
	}

	pick := exact
	if len(pick) == 0 {
		pick = alias
	}
	if len(pick) == 0 {
		pick = sub
	}
	sort.Slice(pick, func(i, j int) bool {
		if len(pick[i].Name) != len(pick[j].Name) {
			return len(pick[i].Name) < len(pick[j].Name)
		}
		return pick[i].Name < pick[j].Name
	})
	return pick
}

// FindRecipeByName is the deterministic single-result wrapper over
// FindRecipesByName: the tightest match, or nil.
func FindRecipeByName(name string) *RecipeSpec {
	matches := FindRecipesByName(name)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

// GetAllForSkill returns all recipes for a given skill, sorted by name.
func GetAllForSkill(skill string) []*RecipeSpec {
	var result []*RecipeSpec
	for _, r := range allRecipes {
		if r.Skill == skill {
			result = append(result, r)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

// IsIngredientForSkill reports whether item is an ingredient of at least one
// recipe of skill, matched by component tag as HasIngredients matches. The
// eat command uses it to tell a player that raw meat is for cooking.
func IsIngredientForSkill(item items.Item, skill string) bool {
	tag := componentTagOf(item)
	if tag == "" {
		return false
	}
	for _, r := range allRecipes {
		if r.Skill != skill {
			continue
		}
		for _, ing := range r.Ingredients {
			if ing.ItemTag == tag {
				return true
			}
		}
	}
	return false
}

// componentTagOf returns the ComponentTag of item's spec, or "" if the item
// isn't tagged as a crafting component/material. Shared matcher used by
// HasIngredients, ConsumeIngredients, and CheckOwnComponents so tag-matching
// behavior stays consistent across all three.
func componentTagOf(item items.Item) string {
	return item.GetSpec().ComponentTag
}

// HasIngredients checks whether inv and componentInv together contain all
// required ingredients for recipe.
// Returns (true, "") on success; (false, firstMissingTag) on failure.
func HasIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) (bool, string) {
	counts := make(map[string]int)
	seenUnique := make(map[int]bool)
	countPool := func(pool []items.Item) {
		for _, item := range pool {
			tag := componentTagOf(item)
			if tag == "" {
				continue
			}
			if item.GetSpec().MaterialTier == items.MaterialTierUnique {
				if seenUnique[item.ItemId] {
					continue
				}
				seenUnique[item.ItemId] = true
			}
			counts[tag]++
		}
	}
	// Count from component bag first
	countPool(componentInv)
	// Then from backpack
	countPool(inv)
	for _, ing := range recipe.Ingredients {
		if counts[ing.ItemTag] < ing.Quantity {
			return false, ing.ItemTag
		}
	}
	return true, ""
}

// ingredientPick is one concrete position chosen to satisfy a recipe.
type ingredientPick struct {
	fromComponent bool
	index         int
}

// selectIngredientPicks is THE single traversal behind both SelectIngredients
// and ConsumeIngredients. They must agree exactly — difficulty is computed from
// what selection names and materials are destroyed by what consumption removes,
// so any divergence prices a craft against items the player did not spend.
//
// 🔴 CHEAPEST MATERIAL FIRST, and this is the rule that matters (owner,
// 2026-08-28). Within a tag, candidates are ordered by MaterialTier ASCENDING,
// then component bag before backpack, then inventory order.
//
// It replaces plain inventory order, which made craft difficulty depend on
// which physical item happened to sit first in the bag. Four items share
// component_tag "bottle" at tiers 1/1/3/4, so the same alchemy recipe swung
// between a 0.75 and a 1.125 difficulty multiplier for reasons the player could
// neither see nor control — and picking up materials in a different order, or
// running `sort`, silently changed their odds.
//
// Cheapest-first is also the safe default in the other direction: it spends the
// clay flask before the crystalline decanter, so a careless craft cannot burn
// the expensive bottle.
//
// ⚠️ Craft difficulty is therefore STABLE for the 94 recipes whose every tag
// resolves to one tier, and legitimately VARIABLE for alchemy, where the bottle
// is a real choice. Letting a player deliberately spend a better bottle needs an
// explicit selection verb; that is a follow-up, not something bag order should
// have been deciding by accident.
func selectIngredientPicks(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) []ingredientPick {
	type candidate struct {
		pick   ingredientPick
		tier   int
		itemId int
	}

	byTag := map[string][]candidate{}
	add := func(pool []items.Item, fromComponent bool) {
		for idx, item := range pool {
			tag := componentTagOf(item)
			if tag == "" {
				continue
			}
			byTag[tag] = append(byTag[tag], candidate{
				pick:   ingredientPick{fromComponent: fromComponent, index: idx},
				tier:   item.GetSpec().MaterialTier,
				itemId: item.ItemId,
			})
		}
	}
	add(componentInv, true)
	add(inv, false)

	picks := make([]ingredientPick, 0, len(recipe.Ingredients))
	usedPicks := map[ingredientPick]bool{}
	usedUniqueItemIds := map[int]bool{}
	for _, ing := range recipe.Ingredients {
		cands := byTag[ing.ItemTag]
		// Stable sort: preserves the component-bag-then-backpack, inventory-order
		// sequence built above for everything the tier does not separate.
		sort.SliceStable(cands, func(a, b int) bool { return cands[a].tier < cands[b].tier })
		picked := 0
		for _, c := range cands {
			if picked >= ing.Quantity {
				break
			}
			if usedPicks[c.pick] {
				continue
			}
			if c.tier == items.MaterialTierUnique && usedUniqueItemIds[c.itemId] {
				continue
			}
			usedPicks[c.pick] = true
			if c.tier == items.MaterialTierUnique {
				usedUniqueItemIds[c.itemId] = true
			}
			picks = append(picks, c.pick)
			picked++
		}
	}
	return picks
}

// SelectIngredients reports the CONCRETE items ConsumeIngredients will take,
// without taking them.
//
// Craft difficulty depends on the DEAREST MATERIAL ACTUALLY SPENT (spec
// 5.1.1.3), which has to be known before the roll while the same items are then
// the ones consumed. Both call selectIngredientPicks, so they cannot drift.
func SelectIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) []items.Item {
	picks := selectIngredientPicks(inv, componentInv, recipe)
	out := make([]items.Item, 0, len(picks))
	for _, p := range picks {
		if p.fromComponent {
			out = append(out, componentInv[p.index])
		} else {
			out = append(out, inv[p.index])
		}
	}
	return out
}

// ConsumeIngredients removes the selected items and returns the remainders of
// both pools. Items are matched by ComponentTag; exactly the needed quantity is
// consumed, cheapest material first.
func ConsumeIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) ([]items.Item, []items.Item) {
	picks := selectIngredientPicks(inv, componentInv, recipe)

	dropComponent := map[int]bool{}
	dropInv := map[int]bool{}
	for _, p := range picks {
		if p.fromComponent {
			dropComponent[p.index] = true
		} else {
			dropInv[p.index] = true
		}
	}

	newComponent := make([]items.Item, 0, len(componentInv))
	for idx, item := range componentInv {
		if !dropComponent[idx] {
			newComponent = append(newComponent, item)
		}
	}
	newInv := make([]items.Item, 0, len(inv))
	for idx, item := range inv {
		if !dropInv[idx] {
			newInv = append(newInv, item)
		}
	}
	return newInv, newComponent
}

// planAgainstStorage is THE single shortfall traversal behind both
// PlanStoragePull and HasIngredientsWithStorage. It counts recipe's
// requirement down against the component bag, then the backpack, then
// storage, and hands back both the concrete storage items it counted and
// whatever quantity each tag is STILL short by.
//
// It exists because PlanStoragePull computed the shortfall and then threw it
// away at `return nil, false`, which left the only honest answer to "what is
// actually missing?" unreachable. See the defect recorded on
// HasIngredientsWithStorage below.
//
// Tag-matching mirrors HasIngredients / ConsumeIngredients via componentTagOf.
func planAgainstStorage(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string) ([]items.Item, map[string]int) {
	shortfall := make(map[string]int)
	for _, ing := range recipe.Ingredients {
		shortfall[ing.ItemTag] = ing.Quantity
	}
	usedUniqueIds := make(map[int]bool)
	tryCount := func(it items.Item) bool {
		t := componentTagOf(it)
		if shortfall[t] <= 0 {
			return false
		}
		if it.GetSpec().MaterialTier == items.MaterialTierUnique {
			if usedUniqueIds[it.ItemId] {
				return false
			}
			usedUniqueIds[it.ItemId] = true
		}
		shortfall[t]--
		return true
	}
	for _, it := range componentInv {
		tryCount(it)
	}
	for _, it := range inv {
		tryCount(it)
	}
	pull := []items.Item{}
	for _, it := range storage {
		// Owner 2026-12-10: for a require_own_components recipe the pull
		// skips other crafters' components, so it takes the crafter's own or
		// reports what is missing. Only storage is filtered; a foreign part
		// carried in the pack or bag still counts above and CheckOwnComponents
		// refuses it, as before.
		if recipe.RequireOwnComponents && isForeignCraftedComponent(it, crafterName) {
			continue
		}
		if tryCount(it) {
			pull = append(pull, it)
		}
	}
	return pull, shortfall
}

// PlanStoragePull computes which storage items would complete recipe's
// ingredients given what the actor already holds (inv = backpack, componentInv
// = component bag). Returns the exact storage items to pull and whether pulling
// them makes the recipe craftable. All-or-nothing: if storage can't cover the
// full shortfall, returns (nil, false) — pull nothing.
//
// The all-or-nothing policy is deliberate and owner-ruled. What it must not do
// is decide the player-facing wording; ask HasIngredientsWithStorage for the
// tag to name.
func PlanStoragePull(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string) ([]items.Item, bool) {
	pull, shortfall := planAgainstStorage(recipe, inv, componentInv, storage, crafterName)
	// A map range is fine for a boolean and is NOT acceptable for picking a
	// name, which is why HasIngredientsWithStorage walks the ingredient list.
	for _, remaining := range shortfall {
		if remaining > 0 {
			return nil, false
		}
	}
	return pull, true
}

// HasIngredientsWithStorage is HasIngredients with the actor's storage counted
// alongside what they carry. Returns (true, "") when carried holdings plus
// storage cover the recipe, and (false, firstMissingTag) otherwise, where the
// tag is the FIRST ingredient in the recipe's own declared order that neither
// the actor nor storage can supply.
//
// 🐛 Prod defect, owner 2026-09-21. `craft setting` reported "You are missing:
// copper-wire." to a player holding 39 Copper Wire in their bank. The pull is
// all-or-nothing, so a shortfall storage cannot fully cover moves nothing at
// all, and the refusal was then written from HasIngredients, which only ever
// sees what is carried. chrysalis-setting lists copper-wire FIRST, so that is
// the first tag the carried-only count comes up short on, and the player was
// sent to fetch the one component they had in quantity. The real blocker was
// chrysalis-shard, listed second and absent everywhere.
//
// ⚠️ Recipe order, never map order. This tag becomes player-facing text, so it
// has to be the same tag every time it is asked.
//
// Storage hangs off the USER RECORD, not the character, so mobs have none and
// this is deliberately NOT what actions.InitiateCraft calls. The player
// command layer recomputes with it; see internal/usercommands/craft.go.
func HasIngredientsWithStorage(inv, componentInv, storage []items.Item, recipe *RecipeSpec, crafterName string) (bool, string) {
	_, shortfall := planAgainstStorage(recipe, inv, componentInv, storage, crafterName)
	for _, ing := range recipe.Ingredients {
		if shortfall[ing.ItemTag] > 0 {
			return false, ing.ItemTag
		}
	}
	return true, ""
}

// craftableComponentTags is the set of component_tags that some recipe
// produces as output — i.e. genuinely crafted sub-assemblies. Lazily built
// from allRecipes on first use. Used to scope require_own_components to
// crafted intermediates, exempting drop/forage reagents that are
// IsComponent (for bag routing only) but can never carry a maker's mark
// (e.g. boss-drop Folded-Space Silk, Warden Chassis-Loom).
var craftableComponentTags map[string]bool

// isCraftableComponentTag reports whether tag is produced as the output of
// some known recipe. Non-craftable tags (drop/forage reagents) are exempt
// from the require_own_components maker-mark check in CheckOwnComponents.
func isCraftableComponentTag(tag string) bool {
	if craftableComponentTags == nil {
		craftableComponentTags = make(map[string]bool)
		for _, r := range allRecipes {
			if r.Output.ItemId <= 0 {
				continue
			}
			if ct := componentTagOf(items.New(r.Output.ItemId)); ct != "" {
				craftableComponentTags[ct] = true
			}
		}
	}
	return craftableComponentTags[tag]
}

// ResetCraftableComponentTagsForTest clears the lazy craftableComponentTags
// cache so tests that register recipes via RegisterRecipeForTest (after the
// cache may have already been built by an earlier test in the same binary)
// are picked up on the next isCraftableComponentTag call. Production code
// should never call this.
func ResetCraftableComponentTagsForTest() {
	craftableComponentTags = nil
}

// CheckOwnComponents enforces require_own_components: every ingredient that
// is both (a) a crafted component (IsComponent) AND (b) genuinely craftable
// (some recipe outputs an item with that component_tag) must have been made
// by the crafter. Bulk materials and drop/forage reagents (IsComponent for
// bag-routing only, but never any recipe's output — e.g. boss-drop
// Folded-Space Silk) are exempt. Tag-matching mirrors HasIngredients /
// ConsumeIngredients via componentTagOf.
// Returns (true, "") on success; (false, offendingComponentName) on failure.
// Callers own all player-facing text (same convention as HasIngredients).
//
// NOTE: strict-any-match — if ANY matching-tag component in the pools is
// foreign, the craft refuses even if the crafter also carries their own
// copy of that component. This is deliberate: HasIngredients/ConsumeIngredients
// don't guarantee which matching item gets consumed first, so we can't
// safely assume the crafter's own copy is the one that would be used.
func CheckOwnComponents(recipe *RecipeSpec, inv, componentInv []items.Item, crafterName string) (bool, string) {
	if !recipe.RequireOwnComponents {
		return true, ""
	}

	pools := [][]items.Item{componentInv, inv}
	for _, ing := range recipe.Ingredients {
		for _, pool := range pools {
			for _, item := range pool {
				if componentTagOf(item) != ing.ItemTag {
					continue
				}
				if isForeignCraftedComponent(item, crafterName) {
					return false, item.GetSpec().Name
				}
			}
		}
	}
	return true, ""
}

// isForeignCraftedComponent is the one per-item rule of require_own_components:
// item is a crafted component made by someone other than crafterName. Both
// CheckOwnComponents (which refuses a craft over it) and planAgainstStorage
// (which leaves it in storage) ask it, so the two cannot drift.
//
// A drop/forage reagent (is_component only for bag routing, never a recipe's
// output) can never carry a maker's mark, so it is exempt, as is a bulk
// material (not IsComponent). Only crafted sub-assemblies are gated.
func isForeignCraftedComponent(item items.Item, crafterName string) bool {
	if !isCraftableComponentTag(componentTagOf(item)) {
		return false
	}
	if !item.GetSpec().IsComponent {
		return false
	}
	return item.MakerName != crafterName
}

// ShouldStampMakerName decides whether a freshly crafted output item gets the
// crafter's MakerName. Skilled crafters (skill 30+) stamp everything except
// ordinary Object-type outputs — but component outputs (IsComponent) stamp
// REGARDLESS of Type, since components are conventionally authored
// `type: object` and require_own_components pinnacle-assembly gating needs
// their provenance (see CheckOwnComponents). Shared by every craft-completion
// path (async round tick and immediate-complete).
func ShouldStampMakerName(craftSkill int, spec items.ItemSpec) bool {
	if craftSkill < 30 {
		return false
	}
	return spec.Type != items.Object || spec.IsComponent
}

// GetStarterRecipes returns a map of all recipes with SkillMinimum == 0,
// each set to value 1 (known). Used to seed new or existing characters.
func GetStarterRecipes() map[string]int {
	result := make(map[string]int)
	for id, r := range allRecipes {
		if r.SkillMinimum == 0 {
			result[id] = 1
		}
	}
	return result
}

// GetEligibleRecipes returns recipe IDs that the player could discover:
// not already known, the player's skill level meets the recipe's SkillMinimum,
// and the recipe belongs to currentSkill (so blacksmithing can't discover
// enchanting recipes).
func GetEligibleRecipes(knownRecipes map[string]int, skillLevels map[string]int, currentSkill string) []string {
	var eligible []string
	for id, r := range allRecipes {
		if r.Skill != currentSkill {
			continue
		}
		if r.LearnOnly {
			// learn_only recipes are never a discovery candidate: taught by a
			// talk sale (teachesRecipes), a quest learn_recipe, or admin learn.
			continue
		}
		if _, known := knownRecipes[id]; known {
			continue
		}
		if skillLevels[r.Skill] >= r.SkillMinimum {
			eligible = append(eligible, id)
		}
	}
	return eligible
}

// IsEnchantingRecipe returns true if this recipe produces an enchanted item
// rather than a normal crafted output.
func IsEnchantingRecipe(recipe *RecipeSpec) bool {
	return recipe.EnchantType != "" && recipe.TargetType != ""
}

// RegisterRecipeForTest injects a RecipeSpec into the global registry for
// unit tests that need GetRecipe() to return a spec without loading YAML
// files from disk. The entry persists for the lifetime of the test binary.
func RegisterRecipeForTest(spec *RecipeSpec) {
	if allRecipes == nil {
		allRecipes = map[string]*RecipeSpec{}
	}
	allRecipes[spec.RecipeId] = spec
}

// UnregisterRecipeForTest removes a test-injected recipe so fixtures don't
// leak into other tests in the same binary.
func UnregisterRecipeForTest(recipeId string) {
	delete(allRecipes, recipeId)
	recipeByOutputId = nil
}

// SkillMinimumsFor returns each recipe's skill_minimum, parallel to the input
// slice, for configs.WeightedDiscoveryPick. It is the recipe-side counterpart
// of spells.DifficultiesFor: skill_minimum IS a recipe's difficulty, and
// crafting has gated discovery on it all along (GetEligibleRecipes).
//
// An unknown id contributes 0 (treated as easiest) rather than dropping out, so
// the result always lines up with the caller's candidate slice -- a length
// mismatch there would silently learn the wrong recipe.
func SkillMinimumsFor(recipeIds []string) []int {
	out := make([]int, len(recipeIds))
	for i, id := range recipeIds {
		if r := GetRecipe(id); r != nil {
			out[i] = r.SkillMinimum
		}
	}
	return out
}
