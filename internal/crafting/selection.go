package crafting

import (
	"cmp"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// IngredientChoiceKey uniquely identifies a selectable material or component
// for interactive craft material selection.
//
// Homogeneous materials (CraftedData == nil && Spec == nil) group by
// (ItemId, MaterialQuality, MakerName) with ItemUuid == "".
// Unique crafted or affixed items (CraftedData != nil || Spec != nil) carry
// ItemUuid == item.UUID.String() so distinct crafted components sharing a base
// ItemId never alias.
type IngredientChoiceKey struct {
	ItemId          int
	MaterialQuality items.MaterialQuality
	MakerName       string
	ItemUuid        string
}

// ChoiceKeyForItem builds the canonical IngredientChoiceKey for it.
func ChoiceKeyForItem(it items.Item) IngredientChoiceKey {
	key := IngredientChoiceKey{
		ItemId:          it.ItemId,
		MaterialQuality: it.MaterialQuality,
		MakerName:       it.MakerName,
	}
	if it.CraftedData != nil || it.Spec != nil {
		if !it.UUID.IsNil() {
			key.ItemUuid = it.UUID.String()
		}
	}
	return key
}

// IsZero reports whether k is the empty/unconstrained sentinel key.
func (k IngredientChoiceKey) IsZero() bool {
	return k == (IngredientChoiceKey{})
}

// Matches reports whether it satisfies the concrete choice key k.
// A zero key never matches; callers treat IsZero() as unconstrained.
func (k IngredientChoiceKey) Matches(it items.Item) bool {
	if k.IsZero() {
		return false
	}
	return ChoiceKeyForItem(it) == k
}

// Encode produces a deterministic, delimiter-safe string representation of k
// suitable for menu.Entry.Id and prompt recall storage, even when MakerName
// contains spaces or punctuation.
func (k IngredientChoiceKey) Encode() string {
	return fmt.Sprintf(
		"%d:%d:%s:%s",
		k.ItemId,
		uint8(k.MaterialQuality),
		hex.EncodeToString([]byte(k.MakerName)),
		hex.EncodeToString([]byte(k.ItemUuid)),
	)
}

// DecodeChoiceKey parses a string produced by IngredientChoiceKey.Encode.
func DecodeChoiceKey(raw string) (IngredientChoiceKey, bool) {
	parts := strings.Split(raw, ":")
	if len(parts) != 4 {
		return IngredientChoiceKey{}, false
	}
	itemId, err := strconv.Atoi(parts[0])
	if err != nil || itemId <= 0 {
		return IngredientChoiceKey{}, false
	}
	qVal, err := strconv.ParseUint(parts[1], 10, 8)
	if err != nil || qVal > uint64(items.QualityFine) {
		return IngredientChoiceKey{}, false
	}
	makerBytes, err := hex.DecodeString(parts[2])
	if err != nil {
		return IngredientChoiceKey{}, false
	}
	uuidBytes, err := hex.DecodeString(parts[3])
	if err != nil {
		return IngredientChoiceKey{}, false
	}
	return IngredientChoiceKey{
		ItemId:          itemId,
		MaterialQuality: items.MaterialQuality(qVal),
		MakerName:       string(makerBytes),
		ItemUuid:        string(uuidBytes),
	}, true
}

// SlotOption describes one valid, non-dead-end material or component option
// for a single unit slot of a recipe.
type SlotOption struct {
	Key              IngredientChoiceKey
	DisplayName      string
	QualityLabel     string // empty when QualityStandard
	MakerName        string
	ComponentSummary string // concise input summary when CraftedData != nil
	CarriedCount     int
	StorageCount     int
}

// TotalRecipeUnits returns the total number of single-unit ingredient slots
// required by recipe (sum of positive RecipeIngredient.Quantity values).
func TotalRecipeUnits(recipe *RecipeSpec) int {
	if recipe == nil {
		return 0
	}
	total := 0
	for _, ing := range recipe.Ingredients {
		if ing.Quantity > 0 {
			total += ing.Quantity
		}
	}
	return total
}

// SlotMetaForOrigPos resolves original recipe unit-slot position origPos into
// its parent RecipeIngredient, 0-based unitIdx within that ingredient, and the
// ingredient's total quantity.
func SlotMetaForOrigPos(recipe *RecipeSpec, origPos int) (ing RecipeIngredient, unitIdx int, totalInIng int, ok bool) {
	if recipe == nil || origPos < 0 {
		return RecipeIngredient{}, 0, 0, false
	}
	pos := 0
	for _, candidate := range recipe.Ingredients {
		if candidate.Quantity <= 0 {
			continue
		}
		if origPos < pos+candidate.Quantity {
			return candidate, origPos - pos, candidate.Quantity, true
		}
		pos += candidate.Quantity
	}
	return RecipeIngredient{}, 0, 0, false
}

// RecipeHasMaterialCategory reports whether recipe declares at least one
// positive-quantity MaterialCategory ingredient slot.
func RecipeHasMaterialCategory(recipe *RecipeSpec) bool {
	if recipe == nil {
		return false
	}
	for _, ing := range recipe.Ingredients {
		if ing.Quantity > 0 && ing.MaterialCategory != "" {
			return true
		}
	}
	return false
}

// MaterialQualityLabel returns the player-facing label for non-standard
// material quality grades, or "" for QualityStandard.
func MaterialQualityLabel(q items.MaterialQuality) string {
	switch q {
	case items.QualityPoor:
		return "Poor"
	case items.QualityFine:
		return "Fine"
	default:
		return ""
	}
}

// ComponentSummaryForItem builds a concise, player-facing summary of the
// inputs recorded on a crafted item's CraftedData, or "" if none exist.
func ComponentSummaryForItem(it items.Item) string {
	if it.CraftedData == nil || len(it.CraftedData.Inputs) == 0 {
		return ""
	}
	seen := make(map[string]struct{}, len(it.CraftedData.Inputs))
	parts := make([]string, 0, len(it.CraftedData.Inputs))
	for _, rec := range it.CraftedData.Inputs {
		raw := rec.Name
		if raw == "" {
			if spec := items.GetItemSpec(rec.ItemId); spec != nil {
				raw = spec.Name
			}
		}
		root := items.MaterialRootName(raw)
		if root == "" {
			continue
		}
		label := root
		if qLabel := MaterialQualityLabel(rec.Quality); qLabel != "" {
			label = qLabel + " " + root
		}
		if _, dup := seen[label]; dup {
			continue
		}
		seen[label] = struct{}{}
		parts = append(parts, label)
	}
	return strings.Join(parts, ", ")
}

// FormatChoiceDescriptor formats the player-facing name, optional quality
// prefix, and optional "(componentSummary, by makerName)" parenthetical
// shared by AskMenu option labels and AskConfirm summaries.
func FormatChoiceDescriptor(displayName, qualityLabel, componentSummary, makerName string) string {
	name := displayName
	if qualityLabel != "" {
		name = qualityLabel + " " + name
	}
	switch {
	case componentSummary != "" && makerName != "":
		return fmt.Sprintf("%s (%s, by %s)", name, componentSummary, makerName)
	case componentSummary != "":
		return fmt.Sprintf("%s (%s)", name, componentSummary)
	case makerName != "":
		return fmt.Sprintf("%s (by %s)", name, makerName)
	default:
		return name
	}
}

// EnumerateSlotOptions returns all valid, non-dead-end SlotOptions for
// origSlotIdx given priorChoices for earlier unit slots.
//
// Each returned option is verified via solveIngredientSlots with prefix
// constraints append(priorChoices[:origSlotIdx], candKey) so dead-end
// contention choices, max-1 MaterialTierUnique violations, and foreign crafted
// components (when recipe.RequireOwnComponents is true) are never offered.
// CarriedCount and StorageCount reflect remaining units after subtracting
// already-committed priorChoices (carried-first). Options are sorted
// deterministically cheapest-first via items.CompareCheapestMaterial.
func EnumerateSlotOptions(
	recipe *RecipeSpec,
	origSlotIdx int,
	priorChoices []IngredientChoiceKey,
	inv, componentInv, storage []items.Item,
	crafterName string,
) []SlotOption {
	ing, _, _, ok := SlotMetaForOrigPos(recipe, origSlotIdx)
	if !ok {
		return nil
	}

	ownCands := collectIngredientCandidates(inv, componentInv, storage, recipe, crafterName, true, true)
	if len(ownCands) == 0 {
		return nil
	}

	priorLen := min(len(priorChoices), origSlotIdx)
	committedByKey := make(map[IngredientChoiceKey]int, priorLen)
	for i := range priorLen {
		if !priorChoices[i].IsZero() {
			committedByKey[priorChoices[i]]++
		}
	}

	type optionAccum struct {
		rep          ingredientCandidate
		carriedCount int
		storageCount int
	}
	byKey := make(map[IngredientChoiceKey]*optionAccum)
	for _, c := range ownCands {
		if !itemMatchesIngredient(c.item, ing) {
			continue
		}
		key := ChoiceKeyForItem(c.item)
		acc, exists := byKey[key]
		if !exists {
			acc = &optionAccum{rep: c}
			byKey[key] = acc
		} else if items.CompareCheapestMaterial(c.item, acc.rep.item, c.pick.containerRank, acc.rep.pick.containerRank) < 0 {
			acc.rep = c
		}
		if c.pick.containerRank == containerRankStorage {
			acc.storageCount++
		} else {
			acc.carriedCount++
		}
	}
	if len(byKey) == 0 {
		return nil
	}

	type rankedOption struct {
		opt SlotOption
		rep ingredientCandidate
	}
	testConstraints := make([]IngredientChoiceKey, origSlotIdx+1)
	copy(testConstraints, priorChoices[:priorLen])

	ranked := make([]rankedOption, 0, len(byKey))
	for key, acc := range byKey {
		used := committedByKey[key]
		usedFromCarried := min(used, acc.carriedCount)
		availCarried := acc.carriedCount - usedFromCarried
		remUsed := used - usedFromCarried
		availStorage := max(acc.storageCount-remUsed, 0)
		if availCarried+availStorage <= 0 {
			continue
		}

		testConstraints[origSlotIdx] = key
		if _, satisfiable := solveIngredientSlots(recipe.Ingredients, ownCands, true, testConstraints); !satisfiable {
			continue
		}

		ranked = append(ranked, rankedOption{
			opt: SlotOption{
				Key:              key,
				DisplayName:      casing.Title(acc.rep.item.GetSpec().Name),
				QualityLabel:     MaterialQualityLabel(key.MaterialQuality),
				MakerName:        key.MakerName,
				ComponentSummary: ComponentSummaryForItem(acc.rep.item),
				CarriedCount:     availCarried,
				StorageCount:     availStorage,
			},
			rep: acc.rep,
		})
	}

	slices.SortStableFunc(ranked, func(a, b rankedOption) int {
		return cmp.Or(
			items.CompareCheapestMaterial(a.rep.item, b.rep.item, a.rep.pick.containerRank, b.rep.pick.containerRank),
			cmp.Compare(a.opt.DisplayName, b.opt.DisplayName),
			cmp.Compare(a.opt.MakerName, b.opt.MakerName),
			cmp.Compare(a.opt.Key.Encode(), b.opt.Key.Encode()),
		)
	})

	out := make([]SlotOption, len(ranked))
	for i, r := range ranked {
		out[i] = r.opt
	}
	return out
}

// HasIngredientsWithChoices checks whether inv and componentInv together
// satisfy recipe under optional per-unit-slot choices (indexed by origPos).
// Supports nil, prefix, and full choices slices.
func HasIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) (bool, string) {
	_, ok, missing := matchIngredientSlots(recipe, inv, componentInv, nil, "", false, choices)
	return ok, missing
}

// HasIngredientsWithStorageAndChoices checks whether carried holdings plus
// storage satisfy recipe under optional per-unit-slot choices (indexed by
// origPos). Supports both full choices and prefix choices (leaving suffix
// slots unconstrained) for mid-menu revalidation.
func HasIngredientsWithStorageAndChoices(inv, componentInv, storage []items.Item, recipe *RecipeSpec, crafterName string, choices []IngredientChoiceKey) (bool, string) {
	_, ok, missing := planAgainstStorage(recipe, inv, componentInv, storage, crafterName, choices)
	return ok, missing
}

// SelectIngredientsWithChoices returns the concrete carried items matching
// choices in original recipe unit-slot order, or (nil, false) if unsatisfied.
func SelectIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) ([]items.Item, bool) {
	picks, ok, _ := matchIngredientSlots(recipe, inv, componentInv, nil, "", false, choices)
	if !ok {
		return nil, false
	}
	out := make([]items.Item, 0, len(picks))
	for _, p := range picks {
		if p.containerRank == containerRankComponentBag {
			out = append(out, componentInv[p.index])
		} else {
			out = append(out, inv[p.index])
		}
	}
	return out, true
}

// ConsumeIngredientsWithChoices removes the carried items selected under
// choices and returns the remainders of both pools plus true. If the recipe
// cannot be satisfied under choices, it returns the original inv and
// componentInv slices untouched and false.
func ConsumeIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) ([]items.Item, []items.Item, bool) {
	picks, ok, _ := matchIngredientSlots(recipe, inv, componentInv, nil, "", false, choices)
	if !ok {
		return inv, componentInv, false
	}

	dropComponent := make(map[int]bool, len(picks))
	dropInv := make(map[int]bool, len(picks))
	for _, p := range picks {
		if p.containerRank == containerRankComponentBag {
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
	return newInv, newComponent, true
}

// StoragePullItem pairs one storage item to withdraw with the original
// recipe unit-slot position (origPos) it satisfies.
type StoragePullItem struct {
	OrigPos int
	Item    items.Item
}

// PlanStoragePullSlotsWithChoices computes which storage items must be pulled
// to satisfy recipe under choices, retaining each item's origPos so callers
// can rebind UUID-bound choice keys 1-to-1 after storage withdrawal.
func PlanStoragePullSlotsWithChoices(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, choices []IngredientChoiceKey) ([]StoragePullItem, bool) {
	pull, ok, _ := planAgainstStorageSlots(recipe, inv, componentInv, storage, crafterName, choices)
	if !ok {
		return nil, false
	}
	return pull, true
}

// PlanStoragePullWithChoices computes which storage items must be pulled to
// satisfy recipe under choices. All-or-nothing: returns (nil, false) if
// carried + storage cannot satisfy every constraint and slot.
func PlanStoragePullWithChoices(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, choices []IngredientChoiceKey) ([]items.Item, bool) {
	pull, ok, _ := planAgainstStorage(recipe, inv, componentInv, storage, crafterName, choices)
	if !ok {
		return nil, false
	}
	return pull, true
}

// CheckOwnComponentsWithChoices enforces recipe.RequireOwnComponents against
// the concrete items selected by choices (falling back to strict-any-match
// CheckOwnComponents when choices is empty).
func CheckOwnComponentsWithChoices(recipe *RecipeSpec, inv, componentInv []items.Item, crafterName string, choices []IngredientChoiceKey) (bool, string) {
	if recipe == nil || !recipe.RequireOwnComponents {
		return true, ""
	}
	if len(choices) == 0 {
		return CheckOwnComponents(recipe, inv, componentInv, crafterName)
	}
	if selected, ok := SelectIngredientsWithChoices(inv, componentInv, recipe, choices); ok {
		for _, item := range selected {
			if isForeignCraftedComponent(item, crafterName) {
				return false, item.GetSpec().Name
			}
		}
		return true, ""
	}
	pools := [][]items.Item{componentInv, inv}
	for _, key := range choices {
		if key.IsZero() {
			continue
		}
		for _, pool := range pools {
			for _, item := range pool {
				if key.Matches(item) && isForeignCraftedComponent(item, crafterName) {
					return false, item.GetSpec().Name
				}
			}
		}
	}
	return true, ""
}

// CheckOwnComponentsWithStorage enforces recipe.RequireOwnComponents jointly
// across carried holdings and storage before opening an interactive craft menu.
// If joint own-only solving fails while solving with foreign crafted components
// succeeds (on the full recipe or on an individual ingredient when an unrelated
// ingredient is also missing), it returns (false, offendingName).
func CheckOwnComponentsWithStorage(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string) (bool, string) {
	if recipe == nil || !recipe.RequireOwnComponents {
		return true, ""
	}
	ownCands := collectIngredientCandidates(inv, componentInv, storage, recipe, crafterName, true, true)
	if _, ok := solveIngredientSlots(recipe.Ingredients, ownCands, false, nil); ok {
		return true, ""
	}

	// Collect all candidates including foreign crafted components from all three
	// pools (passing nil recipe disables foreign-component filtering).
	allCands := collectIngredientCandidates(inv, componentInv, storage, nil, crafterName, true, false)
	itemForPick := func(p ingredientPick) items.Item {
		switch p.containerRank {
		case containerRankComponentBag:
			return componentInv[p.index]
		case containerRankBackpack:
			return inv[p.index]
		default:
			return storage[p.index]
		}
	}
	firstForeignIn := func(picks []ingredientPick) (string, bool) {
		for _, p := range picks {
			it := itemForPick(p)
			if isForeignCraftedComponent(it, crafterName) {
				return it.GetSpec().Name, true
			}
		}
		return "", false
	}

	if picks, ok := solveIngredientSlots(recipe.Ingredients, allCands, false, nil); ok {
		if name, found := firstForeignIn(picks); found {
			return false, name
		}
	}

	// When an unrelated non-component ingredient is also missing, only blame a
	// foreign component on an ingredient slot that fails with ownCands alone
	// yet succeeds when foreign candidates are included.
	for _, ing := range recipe.Ingredients {
		if ing.Quantity <= 0 {
			continue
		}
		if _, ok := solveIngredientSlots([]RecipeIngredient{ing}, ownCands, false, nil); ok {
			continue
		}
		if picks, ok := solveIngredientSlots([]RecipeIngredient{ing}, allCands, false, nil); ok {
			if name, found := firstForeignIn(picks); found {
				return false, name
			}
		}
	}
	return true, ""
}
