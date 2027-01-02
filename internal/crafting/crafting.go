// Package crafting implements the data-driven recipe and crafting framework (Stage 13.1).
// New recipes require only a YAML file in _datafiles/world/dogmud/recipes/<skill>/<id>.yaml.
package crafting

import (
	"cmp"
	"fmt"
	"slices"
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
// Exactly one of ItemTag or MaterialCategory must be set.
type RecipeIngredient struct {
	ItemTag          string `yaml:"item_tag,omitempty"`
	MaterialCategory string `yaml:"material_category,omitempty"`
	Quantity         int    `yaml:"quantity"`
}

// Label returns the human-meaningful identifier for this ingredient slot:
// ItemTag when set, otherwise MaterialCategory.
func (ing RecipeIngredient) Label() string {
	if ing.ItemTag != "" {
		return ing.ItemTag
	}
	return ing.MaterialCategory
}

// DisplayName returns the player-facing name for this ingredient slot.
// Legacy ItemTag slots delegate to items.ComponentTagName; canonical
// MaterialCategory slots delegate to items.MaterialCategoryDisplayName so
// category slots never resolve to a single item's proper name or leak raw
// comp_* prefixes.
func (ing RecipeIngredient) DisplayName() string {
	if ing.ItemTag != "" {
		return items.ComponentTagName(ing.ItemTag)
	}
	return items.MaterialCategoryDisplayName(ing.MaterialCategory)
}

// IngredientDisplayName formats a missing-ingredient label returned by
// HasIngredients / HasIngredientsWithStorage for player-facing display,
// preserving the ItemTag vs MaterialCategory distinction from r.Ingredients.
func (r *RecipeSpec) IngredientDisplayName(label string) string {
	if r != nil {
		for _, ing := range r.Ingredients {
			if ing.Label() == label {
				return ing.DisplayName()
			}
		}
	}
	if items.ValidMaterialCategory(label) {
		return items.MaterialCategoryDisplayName(label)
	}
	return items.ComponentTagName(label)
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
		if (ing.ItemTag == "") == (ing.MaterialCategory == "") {
			return fmt.Errorf("recipe %q: each ingredient must set exclusively one of item_tag or material_category", r.RecipeId)
		}
		if ing.MaterialCategory != "" {
			if !items.ValidMaterialCategory(ing.MaterialCategory) {
				return fmt.Errorf("recipe %q: invalid material_category %q", r.RecipeId, ing.MaterialCategory)
			}
			continue
		}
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
	recipeByOutputId = nil
	craftableComponentTags = nil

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
// recipe of skill, matched by component tag or material category as
// HasIngredients matches. The eat command uses it to tell a player that raw
// meat is for cooking.
func IsIngredientForSkill(item items.Item, skill string) bool {
	for _, r := range allRecipes {
		if r.Skill != skill {
			continue
		}
		for _, ing := range r.Ingredients {
			if itemMatchesIngredient(item, ing) {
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

// itemMatchesIngredient reports whether item satisfies ing by exact
// ComponentTag or by canonical MaterialCategory membership.
func itemMatchesIngredient(item items.Item, ing RecipeIngredient) bool {
	if ing.ItemTag != "" {
		return componentTagOf(item) == ing.ItemTag
	}
	if ing.MaterialCategory != "" {
		return slices.Contains(item.GetSpec().MaterialCategories, ing.MaterialCategory)
	}
	return false
}

// maxBacktrackSteps bounds recursive slot assignment in matchIngredientSlots
// so adversarial multi-category inventories cannot cause exponential search.
const maxBacktrackSteps = 4096

// containerRankComponentBag, containerRankBackpack, and containerRankStorage
// order ingredient pools from component bag to backpack to bank storage.
const (
	containerRankComponentBag = 0
	containerRankBackpack     = 1
	containerRankStorage      = 2
)

// ingredientPick is one concrete position chosen to satisfy a recipe.
type ingredientPick struct {
	containerRank int
	index         int
}

// ingredientCandidate pairs a concrete pool item with its container rank and
// resolved material tier for sorting and bounded slot assignment.
type ingredientCandidate struct {
	pick ingredientPick
	item items.Item
	tier int
}

// unitSlot is one expanded single-unit ingredient requirement for the bounded
// slot matcher.
type unitSlot struct {
	ingIdx   int
	unitIdx  int
	origPos  int
	isTag    bool
	candIdxs []int
}

// collectIngredientCandidates gathers eligible items from the component bag,
// backpack, and (when includeStorage is true) storage. Foreign crafted
// components in storage are skipped for RequireOwnComponents recipes; when
// excludeForeignCarried is also true, foreign crafted components in carried
// pools are skipped as well.
func collectIngredientCandidates(inv, componentInv, storage []items.Item, recipe *RecipeSpec, crafterName string, includeStorage bool, excludeForeignCarried bool) []ingredientCandidate {
	capHint := len(componentInv) + len(inv)
	if includeStorage {
		capHint += len(storage)
	}
	cands := make([]ingredientCandidate, 0, capHint)
	addPool := func(pool []items.Item, rank int, excludeForeign bool) {
		for idx, it := range pool {
			if excludeForeign && recipe != nil && recipe.RequireOwnComponents && isForeignCraftedComponent(it, crafterName) {
				continue
			}
			cands = append(cands, ingredientCandidate{
				pick: ingredientPick{containerRank: rank, index: idx},
				item: it,
				tier: it.GetSpec().MaterialTier,
			})
		}
	}
	addPool(componentInv, containerRankComponentBag, excludeForeignCarried)
	addPool(inv, containerRankBackpack, excludeForeignCarried)
	if includeStorage {
		// Owner 2026-12-10: for a require_own_components recipe the pull
		// skips other crafters' components, so it takes the crafter's own or
		// reports what is missing. Only storage is filtered when
		// excludeForeignCarried is false; a foreign part carried in the pack
		// or bag still counts above and CheckOwnComponents refuses it.
		addPool(storage, containerRankStorage, true)
	}
	return cands
}

// solveIngredientSlots assigns distinct candidates to every unit slot of
// ingredients, enforcing:
//   - ItemTag slots evaluated before MaterialCategory slots, then MRV
//     (fewest matching candidates first).
//   - Optional per-slot IngredientChoiceKey constraints indexed strictly by
//     slot.origPos (original recipe unit-slot position), never post-MRV slotIdx.
//   - Candidate ordering via items.CompareCheapestMaterial (with carried pools
//     preferred before storage when preferCarried is true).
//   - Unconditional runtime per-recipe cap of at most 1 unit of any particular
//     MaterialTierUnique (tier 6) ItemId across and within all slots.
//   - Remaining-capacity pruning, suffix feasibility bounds, and per-frame
//     equivalence-class deduplication, plus a hard search cap of
//     maxBacktrackSteps recursive visits.
func solveIngredientSlots(ingredients []RecipeIngredient, cands []ingredientCandidate, preferCarried bool, constraints []IngredientChoiceKey) ([]ingredientPick, bool) {
	totalUnits := 0
	for _, ing := range ingredients {
		if ing.Quantity > 0 {
			totalUnits += ing.Quantity
		}
	}
	if totalUnits == 0 {
		return nil, true
	}

	slots := make([]unitSlot, 0, totalUnits)
	origPos := 0
	for ingIdx, ing := range ingredients {
		if ing.Quantity <= 0 {
			continue
		}
		var matching []int
		for ci, c := range cands {
			if itemMatchesIngredient(c.item, ing) {
				matching = append(matching, ci)
			}
		}
		if len(matching) < ing.Quantity {
			return nil, false
		}
		slices.SortStableFunc(matching, func(a, b int) int {
			ca, cb := cands[a], cands[b]
			if preferCarried {
				aStored := ca.pick.containerRank == containerRankStorage
				bStored := cb.pick.containerRank == containerRankStorage
				if aStored != bStored {
					if aStored {
						return 1
					}
					return -1
				}
			}
			return items.CompareCheapestMaterial(ca.item, cb.item, ca.pick.containerRank, cb.pick.containerRank)
		})
		isTag := ing.ItemTag != ""
		for u := range ing.Quantity {
			slots = append(slots, unitSlot{
				ingIdx:   ingIdx,
				unitIdx:  u,
				origPos:  origPos,
				isTag:    isTag,
				candIdxs: matching,
			})
			origPos++
		}
	}

	// Order exact ItemTag slots before broader MaterialCategory slots, then
	// fewest matching candidates first (MRV), with deterministic tie-breaking.
	slices.SortStableFunc(slots, func(a, b unitSlot) int {
		if a.isTag != b.isTag {
			if a.isTag {
				return -1
			}
			return 1
		}
		return cmp.Or(
			cmp.Compare(len(a.candIdxs), len(b.candIdxs)),
			cmp.Compare(a.ingIdx, b.ingIdx),
			cmp.Compare(a.unitIdx, b.unitIdx),
		)
	})

	// Apply optional per-slot choice constraints indexed strictly by
	// slot.origPos (never by post-MRV slotIdx).
	slotConstraints := make([]IngredientChoiceKey, len(slots))
	if len(constraints) > 0 {
		for slotIdx := range slots {
			pos := slots[slotIdx].origPos
			if pos >= len(constraints) || constraints[pos].IsZero() {
				continue
			}
			key := constraints[pos]
			slotConstraints[slotIdx] = key
			filtered := make([]int, 0, len(slots[slotIdx].candIdxs))
			for _, ci := range slots[slotIdx].candIdxs {
				if key.Matches(cands[ci].item) {
					filtered = append(filtered, ci)
				}
			}
			if len(filtered) == 0 {
				return nil, false
			}
			slots[slotIdx].candIdxs = filtered
		}
	}

	// Precompute remaining consecutive slots sharing the same (ingIdx, constraint)
	// group (inclusive) and group boundaries for fast remaining-capacity pruning.
	remainingSameGroup := make([]int, len(slots))
	for i := range slices.Backward(slots) {
		if i+1 < len(slots) && slots[i+1].ingIdx == slots[i].ingIdx && slotConstraints[i+1] == slotConstraints[i] {
			remainingSameGroup[i] = remainingSameGroup[i+1] + 1
		} else {
			remainingSameGroup[i] = 1
		}
	}

	slotGroup := make([]int, len(slots))
	type ingGroup struct {
		startSlot int
		candIdxs  []int
		need      int
	}
	groups := make([]ingGroup, 0, len(slots))
	for i, gid := 0, 0; i < len(slots); gid++ {
		n := remainingSameGroup[i]
		groups = append(groups, ingGroup{
			startSlot: i,
			candIdxs:  slots[i].candIdxs,
			need:      n,
		})
		for j := i; j < i+n; j++ {
			slotGroup[j] = gid
		}
		i += n
	}

	type candEquivKey struct {
		itemId        int
		quality       items.MaterialQuality
		bauble        string
		makerName     string
		isFromStorage bool
	}

	usedCand := make([]bool, len(cands))
	usedUniqueItemIds := make(map[int]bool)
	assigned := make([]int, len(slots))
	steps := 0
	aborted := false

	// hasRemainingCapacity checks that every future ingredient group still has
	// enough unused, Unique-legal candidates left to fill its required units.
	hasRemainingCapacity := func(nextSlotIdx int) bool {
		for _, g := range groups {
			if g.startSlot < nextSlotIdx {
				continue
			}
			avail := 0
			var seenUniqueInGroup map[int]bool
			for _, ci := range g.candIdxs {
				if usedCand[ci] {
					continue
				}
				if cands[ci].tier == items.MaterialTierUnique {
					id := cands[ci].item.ItemId
					if usedUniqueItemIds[id] || seenUniqueInGroup[id] {
						continue
					}
					if seenUniqueInGroup == nil {
						seenUniqueInGroup = make(map[int]bool)
					}
					seenUniqueInGroup[id] = true
				}
				avail++
				if avail >= g.need {
					break
				}
			}
			if avail < g.need {
				return false
			}
		}
		return true
	}

	var dfs func(slotIdx int, prevGroup int, prevCandPos int) bool
	dfs = func(slotIdx int, prevGroup int, prevCandPos int) bool {
		if slotIdx == len(slots) {
			return true
		}
		steps++
		if steps > maxBacktrackSteps {
			aborted = true
			return false
		}
		slot := slots[slotIdx]
		curGroup := slotGroup[slotIdx]
		startPos := 0
		if curGroup == prevGroup {
			startPos = prevCandPos + 1
		}
		needSame := remainingSameGroup[slotIdx]
		var failedEquiv map[candEquivKey]struct{}
		for pos := startPos; pos < len(slot.candIdxs); pos++ {
			if len(slot.candIdxs)-pos < needSame {
				break
			}
			ci := slot.candIdxs[pos]
			if usedCand[ci] {
				continue
			}
			c := cands[ci]
			isUnique := c.tier == items.MaterialTierUnique
			if isUnique && usedUniqueItemIds[c.item.ItemId] {
				continue
			}
			var eqKey candEquivKey
			canDedup := c.item.Spec == nil && c.item.CraftedData == nil
			if canDedup {
				eqKey = candEquivKey{
					itemId:        c.item.ItemId,
					quality:       c.item.MaterialQuality,
					bauble:        c.item.Bauble,
					makerName:     c.item.MakerName,
					isFromStorage: c.pick.containerRank == containerRankStorage,
				}
				if _, seen := failedEquiv[eqKey]; seen {
					continue
				}
			}
			usedCand[ci] = true
			if isUnique {
				usedUniqueItemIds[c.item.ItemId] = true
			}
			assigned[slotIdx] = ci
			if hasRemainingCapacity(slotIdx+1) && dfs(slotIdx+1, curGroup, pos) {
				return true
			}
			usedCand[ci] = false
			if isUnique {
				delete(usedUniqueItemIds, c.item.ItemId)
			}
			if aborted {
				return false
			}
			if canDedup {
				if failedEquiv == nil {
					failedEquiv = make(map[candEquivKey]struct{})
				}
				failedEquiv[eqKey] = struct{}{}
			}
		}
		return false
	}

	if !dfs(0, -1, -1) {
		return nil, false
	}

	// Reorder picks back into original recipe ingredient order.
	picks := make([]ingredientPick, len(slots))
	for i, s := range slots {
		picks[s.origPos] = cands[assigned[i]].pick
	}
	return picks, true
}

// firstMissingIngredient returns the first ingredient label in recipe order
// that cands cannot satisfy (checking individual slots first, then prefixes
// when contention or the max-1 Unique cap prevents satisfying all slots).
func firstMissingIngredient(recipe *RecipeSpec, cands []ingredientCandidate, constraints []IngredientChoiceKey) string {
	unitOffset := 0
	for _, ing := range recipe.Ingredients {
		if ing.Quantity <= 0 {
			continue
		}
		var subConstraints []IngredientChoiceKey
		if unitOffset < len(constraints) {
			end := min(unitOffset+ing.Quantity, len(constraints))
			subConstraints = constraints[unitOffset:end]
		}
		if _, ok := solveIngredientSlots([]RecipeIngredient{ing}, cands, false, subConstraints); !ok {
			return ing.Label()
		}
		unitOffset += ing.Quantity
	}
	for k := 1; k <= len(recipe.Ingredients); k++ {
		if _, ok := solveIngredientSlots(recipe.Ingredients[:k], cands, false, constraints); !ok {
			return recipe.Ingredients[k-1].Label()
		}
	}
	if len(recipe.Ingredients) > 0 {
		return recipe.Ingredients[0].Label()
	}
	return ""
}

// matchIngredientSlots is THE single unified slot matcher behind
// HasIngredients, selectIngredientPicks, and planAgainstStorage.
//
// It always attempts a carried-only match (component bag -> backpack) first
// and only appends storage (when includeStorage is true) if carried pools
// cannot satisfy the full recipe.
func matchIngredientSlots(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, includeStorage bool, constraints []IngredientChoiceKey) ([]ingredientPick, bool, string) {
	if recipe == nil {
		return nil, true, ""
	}
	carried := collectIngredientCandidates(inv, componentInv, nil, recipe, crafterName, false, false)
	if picks, ok := solveIngredientSlots(recipe.Ingredients, carried, false, constraints); ok {
		return picks, true, ""
	}
	if !includeStorage || len(storage) == 0 {
		return nil, false, firstMissingIngredient(recipe, carried, constraints)
	}
	combined := collectIngredientCandidates(inv, componentInv, storage, recipe, crafterName, true, false)
	if picks, ok := solveIngredientSlots(recipe.Ingredients, combined, true, constraints); ok {
		return picks, true, ""
	}
	return nil, false, firstMissingIngredient(recipe, combined, constraints)
}

// HasIngredients checks whether inv and componentInv together contain all
// required ingredients for recipe.
// Returns (true, "") on success; (false, firstMissingLabel) on failure.
func HasIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) (bool, string) {
	return HasIngredientsWithChoices(inv, componentInv, recipe, nil)
}

// SelectIngredients reports the CONCRETE items ConsumeIngredients will take,
// without taking them.
//
// Craft difficulty depends on the DEAREST MATERIAL ACTUALLY SPENT (spec
// 5.1.1.3), which has to be known before the roll while the same items are then
// the ones consumed. Both call matchIngredientSlots, so they cannot drift.
func SelectIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) []items.Item {
	out, ok := SelectIngredientsWithChoices(inv, componentInv, recipe, nil)
	if !ok {
		return nil
	}
	return out
}

// ConsumeIngredients removes the selected items and returns the remainders of
// both pools. Items are matched by ComponentTag or MaterialCategory; exactly
// the needed quantity is consumed, cheapest material first.
func ConsumeIngredients(inv []items.Item, componentInv []items.Item, recipe *RecipeSpec) ([]items.Item, []items.Item) {
	newInv, newComponent, _ := ConsumeIngredientsWithChoices(inv, componentInv, recipe, nil)
	return newInv, newComponent
}

// planAgainstStorageSlots is THE single shortfall traversal behind
// PlanStoragePull, PlanStoragePullWithChoices, PlanStoragePullSlotsWithChoices,
// and HasIngredientsWithStorage, returning each storage item paired with its
// original recipe unit-slot position (origPos).
func planAgainstStorageSlots(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, constraints []IngredientChoiceKey) ([]StoragePullItem, bool, string) {
	picks, ok, missing := matchIngredientSlots(recipe, inv, componentInv, storage, crafterName, true, constraints)
	if !ok {
		return nil, false, missing
	}
	pull := make([]StoragePullItem, 0)
	for origPos, p := range picks {
		if p.containerRank == containerRankStorage {
			pull = append(pull, StoragePullItem{OrigPos: origPos, Item: storage[p.index]})
		}
	}
	return pull, true, ""
}

// planAgainstStorage returns only the storage items from planAgainstStorageSlots.
func planAgainstStorage(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, constraints []IngredientChoiceKey) ([]items.Item, bool, string) {
	slots, ok, missing := planAgainstStorageSlots(recipe, inv, componentInv, storage, crafterName, constraints)
	if !ok {
		return nil, false, missing
	}
	pull := make([]items.Item, len(slots))
	for i, s := range slots {
		pull[i] = s.Item
	}
	return pull, true, ""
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
	return PlanStoragePullWithChoices(recipe, inv, componentInv, storage, crafterName, nil)
}

// HasIngredientsWithStorage is HasIngredients with the actor's storage counted
// alongside what they carry. Returns (true, "") when carried holdings plus
// storage cover the recipe, and (false, firstMissingLabel) otherwise, where the
// label is the FIRST ingredient in the recipe's own declared order that neither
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
	return HasIngredientsWithStorageAndChoices(inv, componentInv, storage, recipe, crafterName, nil)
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
	recipeByOutputId = nil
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
				if !itemMatchesIngredient(item, ing) {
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

// IsCraftableComponent reports whether item is a crafted sub-assembly subject
// to require_own_components maker-mark checks (spec.IsComponent and either its
// ComponentTag or ItemId is produced by a known recipe, or it carries
// CraftedData). Bulk materials and drop/forage reagents are exempt.
func IsCraftableComponent(item items.Item) bool {
	if !item.GetSpec().IsComponent {
		return false
	}
	return isCraftableComponentTag(componentTagOf(item)) ||
		(item.ItemId > 0 && GetRecipeByOutputItemId(item.ItemId) != nil) ||
		item.CraftedData != nil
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
	if !IsCraftableComponent(item) {
		return false
	}
	return item.MakerName != crafterName
}

// ShouldStampMakerName decides whether a freshly crafted output item gets the
// crafter's MakerName. Every crafter stamps gear, consumables, and crafted
// components regardless of skill level; only ordinary non-component Object
// outputs remain unstamped. Shared by every craft-completion path via
// CompleteCraft.
func ShouldStampMakerName(_ int, spec items.ItemSpec) bool {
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
	recipeByOutputId = nil
	craftableComponentTags = nil
}

// UnregisterRecipeForTest removes a test-injected recipe so fixtures don't
// leak into other tests in the same binary.
func UnregisterRecipeForTest(recipeId string) {
	delete(allRecipes, recipeId)
	recipeByOutputId = nil
	craftableComponentTags = nil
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
