package crafting

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// utilitarianCategories lists material categories skipped during primary
// material selection whenever a structural (non-utilitarian) material is
// present.
var utilitarianCategories = map[string]struct{}{
	"vessel":        {},
	"fuel":          {},
	"binding_agent": {},
	"whetstone":     {},
}

// isUtilitarianInput reports whether rec's template ItemSpec declares at least
// one MaterialCategory and every declared category is utilitarian. Unknown or
// uncategorized inputs return false so they are never silently dropped.
func isUtilitarianInput(rec items.CraftInputRecord) bool {
	spec := items.GetItemSpec(rec.ItemId)
	if spec == nil || len(spec.MaterialCategories) == 0 {
		return false
	}
	for _, cat := range spec.MaterialCategories {
		if _, ok := utilitarianCategories[cat]; !ok {
			return false
		}
	}
	return true
}

// templateMaterialTier returns the template MaterialTier for rec, or 0 if no
// template spec is registered for rec.ItemId.
func templateMaterialTier(rec items.CraftInputRecord) int {
	if spec := items.GetItemSpec(rec.ItemId); spec != nil {
		return spec.MaterialTier
	}
	return 0
}

// recordMaterialRoot resolves the clean root material name from rec, falling
// back to the template spec name only when rec.Name is empty.
func recordMaterialRoot(rec items.CraftInputRecord) string {
	raw := rec.Name
	if raw == "" {
		if spec := items.GetItemSpec(rec.ItemId); spec != nil {
			raw = spec.Name
		}
	}
	return items.MaterialRootName(raw)
}

// resolvePrimaryMaterialRecord recursively resolves the winning primary
// material record and its template MaterialTier from inputs, bounded by
// items.MaxCraftInputDepth. Components are preferred over direct materials,
// and structural materials over utilitarian ones; candidates are ranked by
// highest Value, tie-breaking by the candidate's resolved primary material's
// MaterialTier, then first declared.
func resolvePrimaryMaterialRecord(inputs []items.CraftInputRecord, depth int) (items.CraftInputRecord, int, bool) {
	if len(inputs) == 0 {
		return items.CraftInputRecord{}, 0, false
	}

	var components []items.CraftInputRecord
	for _, rec := range inputs {
		if rec.CraftStage != "" || len(rec.SubInputs) > 0 {
			components = append(components, rec)
		}
	}
	if len(components) > 0 {
		resolveComp := func(rec items.CraftInputRecord) (items.CraftInputRecord, int) {
			if depth < items.MaxCraftInputDepth && len(rec.SubInputs) > 0 {
				if leaf, tier, ok := resolvePrimaryMaterialRecord(rec.SubInputs, depth+1); ok {
					return leaf, tier
				}
			}
			return rec, templateMaterialTier(rec)
		}

		bestVal := components[0].Value
		bestLeaf, bestTier := resolveComp(components[0])
		for _, rec := range components[1:] {
			leaf, tier := resolveComp(rec)
			if rec.Value > bestVal || (rec.Value == bestVal && tier > bestTier) {
				bestVal = rec.Value
				bestLeaf = leaf
				bestTier = tier
			}
		}
		return bestLeaf, bestTier, true
	}

	var structural []items.CraftInputRecord
	for _, rec := range inputs {
		if !isUtilitarianInput(rec) {
			structural = append(structural, rec)
		}
	}
	pool := structural
	if len(pool) == 0 {
		pool = inputs
	}

	best := pool[0]
	bestTier := templateMaterialTier(best)
	for _, rec := range pool[1:] {
		tier := templateMaterialTier(rec)
		if rec.Value > best.Value || (rec.Value == best.Value && tier > bestTier) {
			best = rec
			bestTier = tier
		}
	}
	return best, bestTier, true
}

// resolvePrimaryMaterial recursively resolves the primary material root name
// from inputs, bounded by items.MaxCraftInputDepth.
func resolvePrimaryMaterial(inputs []items.CraftInputRecord, depth int) string {
	rec, _, ok := resolvePrimaryMaterialRecord(inputs, depth)
	if !ok {
		return ""
	}
	return recordMaterialRoot(rec)
}

// DynamicCraftName builds a concise "<PrimaryMaterial> <BaseName>" name for
// regular staged crafts (StageComponent, StageSingle, StageAssembly) with no
// quality prefix and no doubled leading material word. It returns "" for
// StageLegacy, StageCapstone, empty inputs, or an unnamed baseSpec.
func DynamicCraftName(baseSpec items.ItemSpec, stage string, inputs []items.CraftInputRecord) string {
	switch stage {
	case StageComponent, StageSingle, StageAssembly:
	default:
		return ""
	}
	baseName := strings.TrimSpace(baseSpec.Name)
	if baseName == "" || len(inputs) == 0 {
		return ""
	}
	primary := resolvePrimaryMaterial(inputs, 0)
	if primary == "" {
		return ""
	}
	lowerBase := strings.ToLower(baseName)
	lowerPrimary := strings.ToLower(primary)
	if lowerBase == lowerPrimary || strings.HasPrefix(lowerBase, lowerPrimary+" ") {
		return baseName
	}
	return primary + " " + baseName
}
