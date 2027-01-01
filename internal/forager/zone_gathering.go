package forager

// zone_gathering.go — pure, data-driven zone gathering pool builder,
// geometric tier probability math, and two-stage weighted roller.
//
// Purity invariant: this file MUST NOT import internal/rooms or
// internal/configs and MUST NOT read global item registries. Callers
// project zone config, item catalog snapshots, and balance knobs into
// plain value structs (ZoneGatherInput). Only the pure taxonomy predicate
// items.IsSharedGatherCategory is called on passed values.

import (
	"cmp"
	"math"
	randv2 "math/rand/v2"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/items"
)

const (
	// defaultGatherTierRarityBase is the fallback geometric rarity base per tier.
	defaultGatherTierRarityBase = 3.0
	// maxGatherTierRarityBase caps rarityBase to avoid overflow in math.Pow.
	maxGatherTierRarityBase = 20.0
	// defaultGatherSharedWeight is the fallback base weight for shared categories.
	defaultGatherSharedWeight = 2.0
	// defaultGatherSpecificWeight is the fallback base weight for single-discipline categories.
	defaultGatherSpecificWeight = 1.0
	// maxGatherMaterialWeight caps per-material gather weights to finite bounds.
	maxGatherMaterialWeight = 1000.0
	// maxGatherTier is the highest valid crafting material tier (Unique).
	maxGatherTier = items.MaterialTierUnique
)

// ZoneGatherConfig is a pure value mirror of rooms.ZoneGatheringConfig.
type ZoneGatherConfig struct {
	Enabled       bool
	AllowInterior bool
	MaxTier       int
	Categories    []string
	Leans         map[string]float64
	NightLeans    map[string]float64
	StormLeans    map[string]float64
	T6Allowlist   []string
}

// GatherCandidateSpec is a pure value projection of an items.ItemSpec.
type GatherCandidateSpec struct {
	ItemId             int
	ComponentTag       string
	MaterialTier       int
	MaterialCategories []string
	DropOnly           bool
	GatherCondition    string
}

// ZoneGatherInput bundles all pure inputs required to build and roll a
// zone-configured gathering pool without reading global singletons.
type ZoneGatherInput struct {
	Config         ZoneGatherConfig
	Catalog        []GatherCandidateSpec
	RarityBase     float64
	SharedWeight   float64
	SpecificWeight float64
}

// WeightedGatherCandidate is an eligible material entry in a single tier
// bucket of a zone gathering pool.
type WeightedGatherCandidate struct {
	ItemId       int
	ComponentTag string
	Tier         int
	Weight       float64
}

// sanitizeRarityBase returns rarityBase clamped to (1.0, maxGatherTierRarityBase],
// falling back to defaultGatherTierRarityBase for NaN, Inf, or <= 1.0.
func sanitizeRarityBase(rarityBase float64) float64 {
	if math.IsNaN(rarityBase) || math.IsInf(rarityBase, 0) || rarityBase <= 1.0 {
		return defaultGatherTierRarityBase
	}
	if rarityBase > maxGatherTierRarityBase {
		return maxGatherTierRarityBase
	}
	return rarityBase
}

// sanitizeWeight returns w clamped to (0, maxGatherMaterialWeight], falling back
// to fallback for NaN, Inf, or <= 0.
func sanitizeWeight(w, fallback float64) float64 {
	if math.IsNaN(w) || math.IsInf(w, 0) || w <= 0 {
		return fallback
	}
	if w > maxGatherMaterialWeight {
		return maxGatherMaterialWeight
	}
	return w
}

// clampUnit clamps u into [0.0, 1.0], treating NaN as 0.0.
func clampUnit(u float64) float64 {
	if math.IsNaN(u) || u < 0 {
		return 0
	}
	if u > 1.0 {
		return 1.0
	}
	return u
}

// ComputeTierWeights returns the unnormalized geometric rarity weights for
// each valid tier t in activeTiers (1 <= t <= maxTier):
//
//	weight(t) = rarityBase^(maxTier - t)
//
// Returns nil if activeTiers is empty, maxTier <= 0, or no valid tiers exist.
// Invalid rarityBase (<= 1.0, NaN, Inf) falls back to 3.0; values > 20.0 clamp
// to 20.0.
func ComputeTierWeights(activeTiers []int, maxTier int, rarityBase float64) map[int]float64 {
	if len(activeTiers) == 0 || maxTier <= 0 {
		return nil
	}
	base := sanitizeRarityBase(rarityBase)
	weights := make(map[int]float64, len(activeTiers))
	for _, t := range activeTiers {
		if t <= 0 || t > maxTier {
			continue
		}
		weights[t] = math.Pow(base, float64(maxTier-t))
	}
	if len(weights) == 0 {
		return nil
	}
	return weights
}

// ComputeTierProbabilities normalizes ComputeTierWeights so the returned
// probabilities sum to 1.0 across all valid active tiers. Exposed publicly so
// live rolls and admin tooling read identical tier drop rates.
func ComputeTierProbabilities(activeTiers []int, maxTier int, rarityBase float64) map[int]float64 {
	weights := ComputeTierWeights(activeTiers, maxTier, rarityBase)
	if len(weights) == 0 {
		return nil
	}
	tiers := make([]int, 0, len(weights))
	for t := range weights {
		tiers = append(tiers, t)
	}
	slices.Sort(tiers)

	total := 0.0
	for _, t := range tiers {
		total += weights[t]
	}
	if total <= 0 || math.IsNaN(total) || math.IsInf(total, 0) {
		return nil
	}

	probs := make(map[int]float64, len(weights))
	for _, t := range tiers {
		probs[t] = weights[t] / total
	}
	return probs
}

// BuildZoneGatherPool filters input.Catalog according to input.Config,
// weather, and atNight, returning a map keyed by material tier (1..MaxTier)
// with each tier slice deterministically sorted by ItemId ascending.
// Returns nil if gathering is disabled, MaxTier <= 0, catalog is empty, or
// no items are eligible.
func BuildZoneGatherPool(input ZoneGatherInput, weather string, atNight bool) map[int][]WeightedGatherCandidate {
	cfg := input.Config
	if !cfg.Enabled || cfg.MaxTier <= 0 || len(input.Catalog) == 0 {
		return nil
	}

	maxTier := min(cfg.MaxTier, maxGatherTier)
	sharedW := sanitizeWeight(input.SharedWeight, defaultGatherSharedWeight)
	specificW := sanitizeWeight(input.SpecificWeight, defaultGatherSpecificWeight)

	allowedCats := make(map[string]struct{}, len(cfg.Categories))
	for _, cat := range cfg.Categories {
		allowedCats[cat] = struct{}{}
	}
	t6Allowed := make(map[string]struct{}, len(cfg.T6Allowlist))
	for _, tag := range cfg.T6Allowlist {
		t6Allowed[tag] = struct{}{}
	}

	pool := make(map[int][]WeightedGatherCandidate)
	t5Cap := min(maxTier, 5)

	for _, spec := range input.Catalog {
		if spec.ItemId <= 0 || spec.DropOnly {
			continue
		}

		// Environmental gate on the item itself.
		switch spec.GatherCondition {
		case "":
			// always eligible
		case "night":
			if !atNight {
				continue
			}
		case "storm":
			if weather != "storm" {
				continue
			}
		default:
			continue
		}

		isShared := false
		switch {
		case spec.MaterialTier >= 1 && spec.MaterialTier <= t5Cap:
			matched := false
			for _, cat := range spec.MaterialCategories {
				if _, ok := allowedCats[cat]; ok {
					matched = true
					if items.IsSharedGatherCategory(cat) {
						isShared = true
					}
				}
			}
			if !matched {
				continue
			}
		case spec.MaterialTier == maxGatherTier:
			if maxTier != maxGatherTier || spec.ComponentTag == "" {
				continue
			}
			if _, ok := t6Allowed[spec.ComponentTag]; !ok {
				continue
			}
			isShared = slices.ContainsFunc(spec.MaterialCategories, items.IsSharedGatherCategory)
		default:
			continue
		}

		baseWeight := specificW
		if isShared {
			baseWeight = sharedW
		}

		mult := 1.0
		if spec.ComponentTag != "" {
			if v, ok := cfg.Leans[spec.ComponentTag]; ok {
				mult = v
			}
			nightVal, hasNight := cfg.NightLeans[spec.ComponentTag]
			stormVal, hasStorm := cfg.StormLeans[spec.ComponentTag]
			nightActive := atNight && hasNight
			stormActive := weather == "storm" && hasStorm
			switch {
			case nightActive && stormActive:
				mult = nightVal * stormVal
			case nightActive:
				mult = nightVal
			case stormActive:
				mult = stormVal
			}
		}

		effectiveWeight := baseWeight * mult
		if math.IsNaN(effectiveWeight) || math.IsInf(effectiveWeight, 0) || effectiveWeight <= 0 {
			continue
		}

		pool[spec.MaterialTier] = append(pool[spec.MaterialTier], WeightedGatherCandidate{
			ItemId:       spec.ItemId,
			ComponentTag: spec.ComponentTag,
			Tier:         spec.MaterialTier,
			Weight:       effectiveWeight,
		})
	}

	if len(pool) == 0 {
		return nil
	}

	for tier := range pool {
		slices.SortFunc(pool[tier], func(a, b WeightedGatherCandidate) int {
			return cmp.Compare(a.ItemId, b.ItemId)
		})
	}
	return pool
}

// RollZoneGather performs a two-stage weighted roll:
//  1. Roll an active tier using ComputeTierWeights.
//  2. Roll an item within that tier using candidate effective weights.
//
// rollTier and rollItem must return values in [0, 1); out-of-range values
// (including 1.0) are safely clamped so the final candidate is selected
// instead of failing or panicking. Returns (0, false) if pool is empty or
// has no positive-weight candidates.
func RollZoneGather(
	pool map[int][]WeightedGatherCandidate,
	maxTier int,
	rarityBase float64,
	rollTier, rollItem func() float64,
) (int, bool) {
	if len(pool) == 0 || maxTier <= 0 {
		return 0, false
	}

	activeTiers := make([]int, 0, len(pool))
	for tier, candidates := range pool {
		if tier <= 0 || tier > maxTier {
			continue
		}
		tierSum := 0.0
		for _, c := range candidates {
			if !math.IsNaN(c.Weight) && !math.IsInf(c.Weight, 0) && c.Weight > 0 {
				tierSum += c.Weight
			}
		}
		if tierSum > 0 && !math.IsInf(tierSum, 0) {
			activeTiers = append(activeTiers, tier)
		}
	}
	if len(activeTiers) == 0 {
		return 0, false
	}
	slices.Sort(activeTiers)

	tierWeights := ComputeTierWeights(activeTiers, maxTier, rarityBase)
	if len(tierWeights) == 0 {
		return 0, false
	}
	totalTierWeight := 0.0
	for _, t := range activeTiers {
		totalTierWeight += tierWeights[t]
	}
	if totalTierWeight <= 0 || math.IsNaN(totalTierWeight) || math.IsInf(totalTierWeight, 0) {
		return 0, false
	}

	if rollTier == nil {
		rollTier = randv2.Float64
	}
	if rollItem == nil {
		rollItem = randv2.Float64
	}

	tierTarget := clampUnit(rollTier()) * totalTierWeight
	chosenTier := activeTiers[len(activeTiers)-1]
	acc := 0.0
	for _, t := range activeTiers {
		acc += tierWeights[t]
		if tierTarget < acc {
			chosenTier = t
			break
		}
	}

	candidates := pool[chosenTier]
	totalItemWeight := 0.0
	lastValidIdx := -1
	for i, c := range candidates {
		if !math.IsNaN(c.Weight) && !math.IsInf(c.Weight, 0) && c.Weight > 0 {
			totalItemWeight += c.Weight
			lastValidIdx = i
		}
	}
	if lastValidIdx < 0 || totalItemWeight <= 0 || math.IsNaN(totalItemWeight) || math.IsInf(totalItemWeight, 0) {
		return 0, false
	}

	itemTarget := clampUnit(rollItem()) * totalItemWeight
	chosenItem := candidates[lastValidIdx].ItemId
	acc = 0.0
	for _, c := range candidates {
		if math.IsNaN(c.Weight) || math.IsInf(c.Weight, 0) || c.Weight <= 0 {
			continue
		}
		acc += c.Weight
		if itemTarget < acc {
			chosenItem = c.ItemId
			break
		}
	}
	return chosenItem, true
}

// RollZoneGatherLive rolls from pool using math/rand/v2.Float64 for full
// 53-bit [0, 1) precision so high-tier finds remain rollable even at maximum
// GatherTierRarityBase (20.0).
func RollZoneGatherLive(pool map[int][]WeightedGatherCandidate, maxTier int, rarityBase float64) (int, bool) {
	return RollZoneGather(pool, maxTier, rarityBase, randv2.Float64, randv2.Float64)
}

// ProjectCatalogSpecs projects an item spec map into pure GatherCandidateSpecs,
// filtering out nil entries and items with MaterialTier < 1 while preserving
// DropOnly so BuildZoneGatherPool remains the single authoritative DropOnly
// gate. Returned slice is deterministically sorted by ItemId ascending.
func ProjectCatalogSpecs(specs map[int]*items.ItemSpec) []GatherCandidateSpec {
	if len(specs) == 0 {
		return nil
	}
	out := make([]GatherCandidateSpec, 0, len(specs)/4)
	for _, sp := range specs {
		if sp == nil || sp.MaterialTier < 1 {
			continue
		}
		out = append(out, GatherCandidateSpec{
			ItemId:             sp.ItemId,
			ComponentTag:       sp.ComponentTag,
			MaterialTier:       sp.MaterialTier,
			MaterialCategories: slices.Clone(sp.MaterialCategories),
			DropOnly:           sp.DropOnly,
			GatherCondition:    sp.GatherCondition,
		})
	}
	slices.SortFunc(out, func(a, b GatherCandidateSpec) int {
		return cmp.Compare(a.ItemId, b.ItemId)
	})
	return out
}

// ReachableItemsForZone returns the set of item IDs reachable in a zone's
// gathering pool across all four (weather, atNight) states: day/calm,
// night/calm, day/storm, and night/storm. Excludes DropOnly items and items
// with zero effective weight in all four states.
func ReachableItemsForZone(cfg ZoneGatherConfig, catalog []GatherCandidateSpec) map[int]bool {
	if !cfg.Enabled || cfg.MaxTier <= 0 || len(catalog) == 0 {
		return nil
	}
	input := ZoneGatherInput{
		Config:         cfg,
		Catalog:        catalog,
		RarityBase:     defaultGatherTierRarityBase,
		SharedWeight:   defaultGatherSharedWeight,
		SpecificWeight: defaultGatherSpecificWeight,
	}
	reachable := make(map[int]bool)
	states := [4]struct {
		weather string
		atNight bool
	}{
		{weather: "", atNight: false},
		{weather: "", atNight: true},
		{weather: "storm", atNight: false},
		{weather: "storm", atNight: true},
	}
	for _, st := range states {
		pool := BuildZoneGatherPool(input, st.weather, st.atNight)
		for _, candidates := range pool {
			for _, c := range candidates {
				reachable[c.ItemId] = true
			}
		}
	}
	return reachable
}
