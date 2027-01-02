package shops

import (
	"cmp"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// ReserveMode controls how ResolveRecipeIngredients computes the per-entry
// stock reserve on ShopInventory.Stock. ShopInventory.AffixedStock always
// uses a reserve floor of 0.
type ReserveMode int

const (
	// ReservePercent reserves max(1, int(float64(entry.MaxStock)*reserveVal))
	// units of each Stock entry.
	ReservePercent ReserveMode = iota
	// ReserveFixed reserves max(int(reserveVal), 0) units of each Stock entry,
	// explicitly honoring 0 with no floor clamp.
	ReserveFixed
)

// ShopIngredientPick represents ONE concrete unit selected from a ShopInventory
// to satisfy one recipe unit slot (1 pick == 1 item, so len(picks) equals the
// recipe's total unit count and DearestMaterialTier / ConsumedByCrafterCount
// are always exact).
type ShopIngredientPick struct {
	FromAffixed  bool
	ItemId       int
	ItemUuid     string // stable identity for AffixedStock removal (primary when non-empty)
	AffixedIndex int    // fallback slice index when ItemUuid is empty (unhydrated struct literals); -1 for Stock
	UnitPrice    int
	Item         items.Item // full concrete item (preserves CraftedData/MakerName/MaterialQuality)
}

// maxShopBacktrackSteps bounds recursive slot assignment in
// ResolveRecipeIngredients so adversarial multi-category shop inventories
// cannot cause exponential search.
const maxShopBacktrackSteps = 4096

// shopIngredientCandidate represents one eligible Stock or AffixedStock source
// considered during ResolveRecipeIngredients.
type shopIngredientCandidate struct {
	fromAffixed bool
	sliceIdx    int
	itemId      int
	itemUuid    string
	unitPrice   int
	item        items.Item
	tier        int
	available   int // available units for Stock; 1 for AffixedStock
}

// shopUnitSlot represents one single-unit ingredient requirement expanded from
// a recipe for bounded slot assignment.
type shopUnitSlot struct {
	ingIdx          int
	unitIdx         int
	origPos         int
	isTag           bool
	candIdxs        []int
	totalUnitsAvail int
}

// shopItemMatchesIngredient reports whether spec satisfies ing by exact
// ComponentTag or canonical MaterialCategory membership.
func shopItemMatchesIngredient(spec items.ItemSpec, ing crafting.RecipeIngredient) bool {
	if ing.ItemTag != "" {
		return spec.ComponentTag == ing.ItemTag
	}
	if ing.MaterialCategory != "" {
		return slices.Contains(spec.MaterialCategories, ing.MaterialCategory)
	}
	return false
}

// ResolveRecipeIngredients resolves every unit slot of recipe against shopInv
// (both Stock and AffixedStock) using bounded backtracking mirroring
// crafting.solveIngredientSlots:
//   - ItemTag slots are assigned before MaterialCategory slots, then MRV.
//   - Candidates are ordered by items.CompareCheapestMaterial, tie-breaking
//     Stock before AffixedStock, then slice index ASC.
//   - Stock entries honor mode/reserveVal; AffixedStock entries use reserve 0.
//   - When recipe.RequireOwnComponents is true, unmarked Stock entries for
//     craftable components are ineligible and AffixedStock craftable components
//     must have MakerName == crafterName (non-empty).
//   - At most 1 unit of any particular MaterialTierUnique (tier 6) ItemId may
//     be used across all slots.
//
// Returns 1 ShopIngredientPick per recipe unit slot in original recipe order.
func ResolveRecipeIngredients(
	recipe *crafting.RecipeSpec,
	shopInv *ShopInventory,
	cfg PricingConfig,
	mode ReserveMode,
	reserveVal float64,
	crafterName string,
) ([]ShopIngredientPick, bool) {
	if recipe == nil || shopInv == nil {
		return nil, false
	}

	totalUnits := 0
	for _, ing := range recipe.Ingredients {
		if ing.Quantity > 0 {
			totalUnits += ing.Quantity
		}
	}
	if totalUnits == 0 {
		return nil, true
	}

	now := ShelfNow()
	cands := make([]shopIngredientCandidate, 0, len(shopInv.Stock)+len(shopInv.AffixedStock))

	for i := range shopInv.Stock {
		entry := &shopInv.Stock[i]
		spec := items.GetItemSpec(entry.ItemId)
		if spec == nil {
			continue
		}
		var effectiveReserve int
		switch mode {
		case ReservePercent:
			effectiveReserve = max(1, int(float64(entry.MaxStock)*reserveVal))
		case ReserveFixed:
			effectiveReserve = max(int(reserveVal), 0)
		default:
			effectiveReserve = max(1, int(float64(entry.MaxStock)*reserveVal))
		}
		avail := entry.Current - effectiveReserve
		if avail <= 0 {
			continue
		}
		it := items.New(entry.ItemId)
		if recipe.RequireOwnComponents && crafting.IsCraftableComponent(it) {
			// Unmarked Stock entries never carry a maker's mark.
			continue
		}
		unitPrice := CalcSellPrice(spec.Value, entry.Current, PricingBaseline(entry, cfg), cfg)
		cands = append(cands, shopIngredientCandidate{
			fromAffixed: false,
			sliceIdx:    i,
			itemId:      entry.ItemId,
			unitPrice:   unitPrice,
			item:        it,
			tier:        spec.MaterialTier,
			available:   avail,
		})
	}

	for i := range shopInv.AffixedStock {
		entry := &shopInv.AffixedStock[i]
		if entry.Held(now) {
			continue
		}
		spec := items.GetItemSpec(entry.Item.ItemId)
		if spec == nil {
			continue
		}
		if recipe.RequireOwnComponents && crafting.IsCraftableComponent(entry.Item) {
			if entry.Item.MakerName == "" || entry.Item.MakerName != crafterName {
				continue
			}
		}
		// Never mutate entry.Item.UUID in-place here: ResolveRecipeIngredients
		// is strictly read-only. Hydrated entries carry a stable UUID; nil-UUID
		// struct literals fall back to AffixedIndex in ConsumeShopIngredients.
		itemUuid := ""
		if !entry.Item.UUID.IsNil() {
			itemUuid = entry.Item.UUID.String()
		}
		unitPrice := entry.Price
		if unitPrice <= 0 {
			unitPrice = entry.Item.EffectiveValue()
		}
		cands = append(cands, shopIngredientCandidate{
			fromAffixed: true,
			sliceIdx:    i,
			itemId:      entry.Item.ItemId,
			itemUuid:    itemUuid,
			unitPrice:   unitPrice,
			item:        entry.Item,
			tier:        spec.MaterialTier,
			available:   1,
		})
	}

	poolRank := func(c shopIngredientCandidate) int {
		if c.fromAffixed {
			return 1
		}
		return 0
	}

	slots := make([]shopUnitSlot, 0, totalUnits)
	origPos := 0
	for ingIdx, ing := range recipe.Ingredients {
		if ing.Quantity <= 0 {
			continue
		}
		var matching []int
		totalAvail := 0
		for ci, c := range cands {
			if shopItemMatchesIngredient(c.item.GetSpec(), ing) {
				matching = append(matching, ci)
				totalAvail += c.available
			}
		}
		if totalAvail < ing.Quantity {
			return nil, false
		}
		slices.SortStableFunc(matching, func(a, b int) int {
			ca, cb := cands[a], cands[b]
			return cmp.Or(
				items.CompareCheapestMaterial(ca.item, cb.item, poolRank(ca), poolRank(cb)),
				cmp.Compare(ca.sliceIdx, cb.sliceIdx),
			)
		})
		isTag := ing.ItemTag != ""
		for u := range ing.Quantity {
			slots = append(slots, shopUnitSlot{
				ingIdx:          ingIdx,
				unitIdx:         u,
				origPos:         origPos,
				isTag:           isTag,
				candIdxs:        matching,
				totalUnitsAvail: totalAvail,
			})
			origPos++
		}
	}

	// Order exact ItemTag slots before broader MaterialCategory slots, then
	// fewest available units (MRV), with deterministic tie-breaking.
	slices.SortStableFunc(slots, func(a, b shopUnitSlot) int {
		if a.isTag != b.isTag {
			if a.isTag {
				return -1
			}
			return 1
		}
		return cmp.Or(
			cmp.Compare(a.totalUnitsAvail, b.totalUnitsAvail),
			cmp.Compare(len(a.candIdxs), len(b.candIdxs)),
			cmp.Compare(a.ingIdx, b.ingIdx),
			cmp.Compare(a.unitIdx, b.unitIdx),
		)
	})

	// Group consecutive slots belonging to the same ingredient for fast
	// remaining-capacity pruning.
	type shopIngGroup struct {
		startSlot int
		candIdxs  []int
		need      int
	}
	groups := make([]shopIngGroup, 0, len(slots))
	for i := 0; i < len(slots); {
		j := i + 1
		for j < len(slots) && slots[j].ingIdx == slots[i].ingIdx {
			j++
		}
		groups = append(groups, shopIngGroup{
			startSlot: i,
			candIdxs:  slots[i].candIdxs,
			need:      j - i,
		})
		i = j
	}

	remAvail := make([]int, len(cands))
	for i, c := range cands {
		remAvail[i] = c.available
	}
	usedUniqueItemIds := make(map[int]bool)
	assigned := make([]int, len(slots))
	steps := 0
	aborted := false

	hasRemainingCapacity := func(nextSlotIdx int) bool {
		for _, g := range groups {
			endSlot := g.startSlot + g.need
			if endSlot <= nextSlotIdx {
				continue
			}
			need := endSlot - max(g.startSlot, nextSlotIdx)
			avail := 0
			var groupUnique map[int]bool
			for _, ci := range g.candIdxs {
				if remAvail[ci] <= 0 {
					continue
				}
				c := cands[ci]
				if c.tier == items.MaterialTierUnique {
					if usedUniqueItemIds[c.itemId] {
						continue
					}
					if groupUnique == nil {
						groupUnique = make(map[int]bool)
					}
					if groupUnique[c.itemId] {
						continue
					}
					groupUnique[c.itemId] = true
					avail++
				} else {
					avail += remAvail[ci]
				}
				if avail >= need {
					break
				}
			}
			if avail < need {
				return false
			}
		}
		return true
	}

	var backtrack func(slotIdx, minCandPos int) bool
	backtrack = func(slotIdx, minCandPos int) bool {
		if slotIdx == len(slots) {
			return true
		}
		if steps >= maxShopBacktrackSteps {
			aborted = true
			return false
		}
		steps++
		if !hasRemainingCapacity(slotIdx) {
			return false
		}

		s := slots[slotIdx]
		for pos := minCandPos; pos < len(s.candIdxs); pos++ {
			ci := s.candIdxs[pos]
			if remAvail[ci] <= 0 {
				continue
			}
			c := cands[ci]
			if c.tier == items.MaterialTierUnique && usedUniqueItemIds[c.itemId] {
				continue
			}

			remAvail[ci]--
			if c.tier == items.MaterialTierUnique {
				usedUniqueItemIds[c.itemId] = true
			}
			assigned[slotIdx] = ci

			nextMin := 0
			if slotIdx+1 < len(slots) && slots[slotIdx+1].ingIdx == s.ingIdx {
				nextMin = pos
			}
			if backtrack(slotIdx+1, nextMin) {
				return true
			}

			remAvail[ci]++
			if c.tier == items.MaterialTierUnique {
				delete(usedUniqueItemIds, c.itemId)
			}
			if aborted {
				return false
			}
		}
		return false
	}

	if !backtrack(0, 0) {
		return nil, false
	}

	picks := make([]ShopIngredientPick, len(slots))
	for slotIdx, s := range slots {
		c := cands[assigned[slotIdx]]
		it := c.item
		affixedIdx := -1
		if c.fromAffixed {
			affixedIdx = c.sliceIdx
		} else {
			// Mint a fresh concrete item per Stock unit so each pick has a
			// distinct UUID.
			it = items.New(c.itemId)
		}
		picks[s.origPos] = ShopIngredientPick{
			FromAffixed:  c.fromAffixed,
			ItemId:       c.itemId,
			ItemUuid:     c.itemUuid,
			AffixedIndex: affixedIdx,
			UnitPrice:    c.unitPrice,
			Item:         it,
		}
	}
	return picks, true
}

// ConsumeShopIngredients atomically deducts picks from shopInv.
// It pre-validates aggregated Stock counts per ItemId and every AffixedStock
// pick before mutating anything; if any pick is no longer available, it
// returns (nil, false) with ZERO mutations.
//
// Stock picks are deducted via shopInv.RemoveStockAtRound(itemId, qty, round)
// and increment shopInv.ConsumedByCrafterCount. AffixedStock picks are matched
// by stable ItemUuid when non-empty (falling back to AffixedIndex only for
// unhydrated nil-UUID entries), returning the exact len(picks) slice of
// consumed items.Item (preserving CraftedData, MakerName, and MaterialQuality).
func ConsumeShopIngredients(shopInv *ShopInventory, picks []ShopIngredientPick, round uint64) ([]items.Item, bool) {
	if len(picks) == 0 {
		return nil, true
	}
	if shopInv == nil {
		return nil, false
	}

	// Pre-validation pass: aggregate Stock requirements and resolve every
	// AffixedStock pick to a distinct live slice index before mutating anything.
	stockNeeded := make(map[int]int)
	stockOrder := make([]int, 0)
	seenAffixedUuids := make(map[string]bool)
	seenAffixedIdxs := make(map[int]bool)
	pickAffixedIdx := make([]int, len(picks))
	removeIdxs := make([]int, 0)

	for i, p := range picks {
		pickAffixedIdx[i] = -1
		if !p.FromAffixed {
			if _, seen := stockNeeded[p.ItemId]; !seen {
				stockOrder = append(stockOrder, p.ItemId)
			}
			stockNeeded[p.ItemId]++
			continue
		}
		matchedIdx := -1
		if p.ItemUuid != "" {
			if seenAffixedUuids[p.ItemUuid] {
				return nil, false
			}
			seenAffixedUuids[p.ItemUuid] = true
			for idx := range shopInv.AffixedStock {
				it := shopInv.AffixedStock[idx].Item
				if !it.UUID.IsNil() && it.UUID.String() == p.ItemUuid && it.ItemId == p.ItemId {
					matchedIdx = idx
					break
				}
			}
		} else if p.AffixedIndex >= 0 && p.AffixedIndex < len(shopInv.AffixedStock) {
			it := shopInv.AffixedStock[p.AffixedIndex].Item
			if it.UUID.IsNil() && it.ItemId == p.ItemId {
				matchedIdx = p.AffixedIndex
			}
		}
		if matchedIdx < 0 || seenAffixedIdxs[matchedIdx] {
			return nil, false
		}
		seenAffixedIdxs[matchedIdx] = true
		pickAffixedIdx[i] = matchedIdx
		removeIdxs = append(removeIdxs, matchedIdx)
	}

	for _, itemId := range stockOrder {
		entry := shopInv.GetStock(itemId)
		if entry == nil || entry.Current < stockNeeded[itemId] {
			return nil, false
		}
	}

	// Mutation pass: all pre-checks passed, so every removal is guaranteed.
	for _, itemId := range stockOrder {
		removed := shopInv.RemoveStockAtRound(itemId, stockNeeded[itemId], round)
		shopInv.ConsumedByCrafterCount += removed
	}

	consumed := make([]items.Item, len(picks))
	for i, p := range picks {
		if !p.FromAffixed {
			consumed[i] = items.New(p.ItemId)
			continue
		}
		consumed[i] = shopInv.AffixedStock[pickAffixedIdx[i]].Item
	}

	// Delete matched AffixedStock entries in descending index order so lower
	// indices never shift.
	slices.SortFunc(removeIdxs, func(a, b int) int { return cmp.Compare(b, a) })
	for _, idx := range removeIdxs {
		shopInv.RemoveAffixedStock(idx)
	}
	return consumed, true
}

// FindStockedIngredient resolves a recipe ingredient tag to the specific item a
// shop crafter will actually consume, choosing from what the shop HAS.
//
// 🔴 IT EXISTS TO REPLACE items.FindSpecByComponentTag ON THIS PATH, which
// ranges a Go map (`for _, spec := range items`) and therefore answers
// differently between calls. Four items share component_tag "bottle" (Clay
// Flask, Glass Vial, Sealed Phial, Crystalline Decanter). Two independent
// callers drew from that map and could disagree with each other:
//
//	HasMaterialsWithReservePct verified there was enough GLASS VIAL stock,
//	then executeCraft deducted a CRYSTALLINE DECANTER.
//
// That is not merely the wrong item. RemoveStockAtRound returns 0 when the
// drawn item is not stocked at all, so the mismatch could deduct NOTHING and
// the shop crafted for free — an unbounded goods faucet with no material cost,
// invisible because both halves looked correct in isolation.
//
// Resolution is deterministic and drawn from ShopInventory.Stock, which is a
// SLICE and so has a stable order:
//
//   - only items the shop actually stocks are considered, which is the whole
//     point: the availability check and the deduction now ask the same question
//     of the same data;
//   - among those, the LOWEST MaterialTier wins, matching the cheapest-material
//     rule player crafting uses, so a shop spends its clay flasks before its
//     decanters;
//   - ties break on stock order.
//
// Returns nil when the shop stocks nothing matching the tag. Callers must treat
// that as "cannot craft" rather than as "free".
func FindStockedIngredient(shopInv *ShopInventory, tag string) *items.ItemSpec {
	if shopInv == nil || tag == "" {
		return nil
	}

	var best *items.ItemSpec
	for i := range shopInv.Stock {
		spec := items.GetItemSpec(shopInv.Stock[i].ItemId)
		if spec == nil || spec.ComponentTag != tag {
			continue
		}
		if best == nil || spec.MaterialTier < best.MaterialTier {
			best = spec
		}
	}
	return best
}
