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

// inputMaterialTier returns the template MaterialTier for rec, or 0 if no
// template spec is registered for rec.ItemId.
func inputMaterialTier(rec items.CraftInputRecord) int {
	if spec := items.GetItemSpec(rec.ItemId); spec != nil {
		return spec.MaterialTier
	}
	return 0
}

// pickPrimaryInput chooses the winning CraftInputRecord by highest Value,
// tie-breaking by highest template MaterialTier, then first declared.
func pickPrimaryInput(candidates []items.CraftInputRecord) (items.CraftInputRecord, bool) {
	if len(candidates) == 0 {
		return items.CraftInputRecord{}, false
	}
	best := candidates[0]
	bestTier := inputMaterialTier(best)
	for _, rec := range candidates[1:] {
		tier := inputMaterialTier(rec)
		if rec.Value > best.Value || (rec.Value == best.Value && tier > bestTier) {
			best = rec
			bestTier = tier
		}
	}
	return best, true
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

// resolvePrimaryMaterial recursively resolves the primary material root name
// from inputs, bounded by items.MaxCraftInputDepth.
func resolvePrimaryMaterial(inputs []items.CraftInputRecord, depth int) string {
	if len(inputs) == 0 {
		return ""
	}

	var components []items.CraftInputRecord
	for _, rec := range inputs {
		if rec.CraftStage != "" || len(rec.SubInputs) > 0 {
			components = append(components, rec)
		}
	}
	if len(components) > 0 {
		best, ok := pickPrimaryInput(components)
		if !ok {
			return ""
		}
		if depth < items.MaxCraftInputDepth && len(best.SubInputs) > 0 {
			if mat := resolvePrimaryMaterial(best.SubInputs, depth+1); mat != "" {
				return mat
			}
		}
		return recordMaterialRoot(best)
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
	best, ok := pickPrimaryInput(pool)
	if !ok {
		return ""
	}
	return recordMaterialRoot(best)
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
