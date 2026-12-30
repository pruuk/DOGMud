package actions

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/acquire"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// refineContestFn is the contest runner used by Refine, defaulting to
// crafting.RunCraftContest so unit tests may substitute a deterministic seam.
var refineContestFn = crafting.RunCraftContest

// RefinableMaterialSummary summarizes one carried stack of a refinable raw
// material grouped by (ItemId, MaterialQuality). It holds scalar fields only.
type RefinableMaterialSummary struct {
	ItemId       int
	DisplayName  string
	Quality      items.MaterialQuality
	MaterialTier int
	Count        int
	RefinesToId  int
	RefinedName  string
}

// RefineResult describes the structured outcome of an actions.Refine call.
// It holds scalar fields only so it never retains an items.Item reference.
type RefineResult struct {
	Succeeded    bool
	CannotSee    bool
	WrongStation bool
	NotFound     bool
	NotRefinable bool
	RollHappened bool
	RawItemId    int
	RawItemName  string
	RawQuality   items.MaterialQuality
	ItemId       int
	ItemName     string
	Quality      items.MaterialQuality
	Reason       string
}

// refineCandidate identifies one matched carried item by container rank and
// slice index without retaining an items.Item field.
type refineCandidate struct {
	poolIdx   int
	itemIdx   int
	fullMatch bool
}

// refineSummaryKey groups identical carried raw materials by item ID and grade.
type refineSummaryKey struct {
	itemId  int
	quality items.MaterialQuality
}

// CarriedMaterialPools returns pointers to char's carried item slices in
// deterministic container precedence order: component bag (0) -> backpack (1)
// -> bandolier (2). Returns nil when char is nil.
func CarriedMaterialPools(char *characters.Character) []*[]items.Item {
	if char == nil {
		return nil
	}
	return []*[]items.Item{
		&char.ComponentItems,
		&char.Items,
		&char.PotionItems,
	}
}

// ListRefinableMaterials returns a deterministic, cheapest-first summary of
// every carried raw material (RefinesTo > 0) across char's carried pools.
func ListRefinableMaterials(char *characters.Character) []RefinableMaterialSummary {
	pools := CarriedMaterialPools(char)
	if len(pools) == 0 {
		return nil
	}

	byKey := make(map[refineSummaryKey]*RefinableMaterialSummary)
	var summaries []*RefinableMaterialSummary

	for _, pool := range pools {
		for _, it := range *pool {
			if it.ItemId <= 0 {
				continue
			}
			spec := it.GetSpec()
			if spec.RefinesTo <= 0 {
				continue
			}
			key := refineSummaryKey{itemId: it.ItemId, quality: it.MaterialQuality}
			if existing, ok := byKey[key]; ok {
				existing.Count++
				continue
			}
			refinedName := ""
			if targetSpec := items.GetItemSpec(spec.RefinesTo); targetSpec != nil {
				refinedName = targetSpec.Name
			}
			entry := &RefinableMaterialSummary{
				ItemId:       it.ItemId,
				DisplayName:  it.DisplayName(),
				Quality:      it.MaterialQuality,
				MaterialTier: spec.MaterialTier,
				Count:        1,
				RefinesToId:  spec.RefinesTo,
				RefinedName:  refinedName,
			}
			byKey[key] = entry
			summaries = append(summaries, entry)
		}
	}

	slices.SortFunc(summaries, func(a, b *RefinableMaterialSummary) int {
		return cmp.Or(
			cmp.Compare(a.MaterialTier, b.MaterialTier),
			cmp.Compare(a.Quality.SortRank(), b.Quality.SortRank()),
			cmp.Compare(a.ItemId, b.ItemId),
		)
	})

	out := make([]RefinableMaterialSummary, len(summaries))
	for i, s := range summaries {
		out[i] = *s
	}
	return out
}

// RefineDifficulty returns the contest difficulty for refining a raw material
// of the given tier: RefineBaseDifficulty + max(tier-1, 0) * RefineTierDifficultyStep.
func RefineDifficulty(tier int) float64 {
	b := configs.GetBalanceConfig()
	return float64(b.RefineBaseDifficulty) + float64(max(tier-1, 0))*float64(b.RefineTierDifficultyStep)
}

// parseRefineTarget splits an optional "poor ", "fine ", or "standard "
// quality prefix from raw and returns the trimmed material query plus whether
// a quality filter was requested.
func parseRefineTarget(raw string) (query string, hasFilter bool, qualityFilter items.MaterialQuality) {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	for _, prefix := range []struct {
		text    string
		quality items.MaterialQuality
	}{
		{"poor ", items.QualityPoor},
		{"fine ", items.QualityFine},
		{"standard ", items.QualityStandard},
	} {
		if strings.HasPrefix(lower, prefix.text) {
			rest := strings.TrimSpace(trimmed[len(prefix.text):])
			if rest != "" {
				return rest, true, prefix.quality
			}
		}
	}
	return trimmed, false, items.QualityStandard
}

// Refine attempts to refine one unit of a carried raw material matching target
// using the Search skill at any crafting station (or Walking Chrysalis).
// On failure, the raw unit is destroyed. On success, one refined item with
// margin-rolled MaterialQuality (nudged by input quality) is delivered via
// acquire.AcquireOrDrop.
func Refine(actor Actor, target string) RefineResult {
	if actor == nil {
		return RefineResult{Reason: "no actor"}
	}
	char := actor.GetCharacter()
	room := actor.GetRoom()
	if char == nil || room == nil {
		return RefineResult{Reason: "no character or room"}
	}

	if TooDarkToCraft(actor) {
		return RefineResult{
			CannotSee: true,
			Reason:    "It is too dark to refine materials here.",
		}
	}

	if !StationSatisfied(char, "station", room.Station) {
		return RefineResult{
			WrongStation: true,
			Reason:       StationRefusalText("refine"),
		}
	}

	query, hasFilter, qualityFilter := parseRefineTarget(target)
	if query == "" {
		return RefineResult{
			NotFound: true,
			Reason:   "no material specified",
		}
	}

	pools := CarriedMaterialPools(char)
	var best refineCandidate
	hasBest := false
	var nonRefinableId int
	var nonRefinableName string
	hasNonRefinable := false

	for poolIdx, pool := range pools {
		slice := *pool
		for itemIdx, it := range slice {
			if it.ItemId <= 0 {
				continue
			}
			if hasFilter && it.MaterialQuality != qualityFilter {
				continue
			}
			part, full := it.NameMatch(query, false)
			if !part && !full {
				continue
			}
			spec := it.GetSpec()
			if spec.RefinesTo <= 0 {
				if !hasNonRefinable {
					hasNonRefinable = true
					nonRefinableId = it.ItemId
					nonRefinableName = it.DisplayName()
				}
				continue
			}
			cand := refineCandidate{poolIdx: poolIdx, itemIdx: itemIdx, fullMatch: full}
			if !hasBest {
				best = cand
				hasBest = true
				continue
			}
			// Prefer full name match over partial; break ties by cheapest material.
			if cand.fullMatch != best.fullMatch {
				if cand.fullMatch {
					best = cand
				}
				continue
			}
			bestItem := (*pools[best.poolIdx])[best.itemIdx]
			if items.CompareCheapestMaterial(it, bestItem, poolIdx, best.poolIdx) < 0 {
				best = cand
			}
		}
	}

	if !hasBest {
		if hasNonRefinable {
			return RefineResult{
				NotRefinable: true,
				RawItemId:    nonRefinableId,
				RawItemName:  nonRefinableName,
				Reason:       fmt.Sprintf("You cannot refine %s.", nonRefinableName),
			}
		}
		return RefineResult{
			NotFound: true,
			Reason:   fmt.Sprintf("You are not carrying any %s to refine.", strings.TrimSpace(target)),
		}
	}

	pool := pools[best.poolIdx]
	rawItem := (*pool)[best.itemIdx]
	rawSpec := rawItem.GetSpec()

	score := crafting.CraftScore(float64(char.Stats.Perception.ValueAdj), char.GetSkillLevel(skills.Search)) * messaging.SightMult(char, room)
	diff := RefineDifficulty(rawSpec.MaterialTier)
	contestRes := refineContestFn(score, diff)

	actor.AwardResolved(contestRes.Success, char.CandidateFor(string(skills.Search)))

	// Consume exactly 1 unit from the matched container slice.
	*pool = append((*pool)[:best.itemIdx], (*pool)[best.itemIdx+1:]...)

	res := RefineResult{
		RollHappened: true,
		RawItemId:    rawItem.ItemId,
		RawItemName:  rawItem.DisplayName(),
		RawQuality:   rawItem.MaterialQuality,
	}

	if !contestRes.Success {
		res.Reason = fmt.Sprintf("Your attempt to refine %s fails, ruining the material.", rawItem.DisplayName())
		return res
	}

	out := items.New(rawSpec.RefinesTo)
	out.MaterialQuality = crafting.RollMaterialQuality(
		crafting.NormalizeContestMargin(contestRes),
		rawItem.MaterialQuality,
		true,
	)
	acquire.AcquireOrDrop(char, actor.GetUserId(), actor.GetMobInstanceId(), out, acquire.AcquireCraft)

	res.Succeeded = true
	res.ItemId = out.ItemId
	res.ItemName = out.DisplayName()
	res.Quality = out.MaterialQuality
	return res
}
