package crafting

import (
	"fmt"
	"maps"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// CraftCompletionRequest carries all inputs required by CompleteCraft to
// resolve a legacy or staged craft into output items or salvaged materials.
type CraftCompletionRequest struct {
	Recipe        *RecipeSpec
	CraftSkill    int
	MakerName     string
	CraftedRound  uint64
	ConsumedItems []items.Item
	ContestResult contest.Result
	HasContest    bool // false ONLY for legacy instant crafts (Stage == "" && TimeRounds <= 0)
	SalvageScore  float64
	SalvageDiff   float64
}

// CraftCompletionResult holds the pure outcome of a CompleteCraft invocation.
type CraftCompletionResult struct {
	Succeeded    bool
	Outputs      []items.Item
	Salvaged     []items.Item
	Multiplier   float64
	PerUnitValue int
}

// statBiasContribution captures one weighted stat-bias source (either a raw
// material's ItemSpec.StatBiases or a nested component's CraftInputRecord).
type statBiasContribution struct {
	weight float64
	biases map[string]float64
}

// collectBiasContributions flattens consumed items into weighted bias sources.
// Crafted components with recorded Inputs contribute their nested input
// records; raw materials contribute their ItemSpec.StatBiases directly.
func collectBiasContributions(consumed []items.Item) []statBiasContribution {
	var out []statBiasContribution
	for _, it := range consumed {
		compVal := max(it.EffectiveValue(), 1)
		if it.CraftedData != nil && len(it.CraftedData.Inputs) > 0 {
			rawSum := 0.0
			for _, in := range it.CraftedData.Inputs {
				v := max(in.Value, 1)
				q := max(in.Quantity, 1)
				rawSum += float64(v) * float64(q)
			}
			scale := 1.0
			if rawSum > 0 {
				scale = float64(compVal) / rawSum
			}
			for _, in := range it.CraftedData.Inputs {
				v := max(in.Value, 1)
				q := max(in.Quantity, 1)
				out = append(out, statBiasContribution{
					weight: float64(v) * float64(q) * scale,
					biases: in.StatBiases,
				})
			}
			continue
		}
		out = append(out, statBiasContribution{
			weight: float64(compVal),
			biases: it.GetSpec().StatBiases,
		})
	}
	return out
}

// AggregateStatBiases computes the value-weighted average of StatBiases across
// consumed raw materials (ItemSpec.StatBiases) and nested component
// CraftedData.Inputs. Inputs that do not declare a given stat contribute a
// neutral weight of 1.0 for that stat so neutral ingredients dilute biases
// proportionally without inverting bonuses into penalties.
func AggregateStatBiases(consumed []items.Item) map[string]float64 {
	contribs := collectBiasContributions(consumed)
	if len(contribs) == 0 {
		return nil
	}

	keys := make(map[string]struct{})
	totalWeight := 0.0
	for _, c := range contribs {
		totalWeight += c.weight
		for k, v := range c.biases {
			if v > 0 {
				keys[k] = struct{}{}
			}
		}
	}
	if len(keys) == 0 || totalWeight <= 0 {
		return nil
	}

	result := make(map[string]float64, len(keys))
	for k := range keys {
		weightedSum := 0.0
		for _, c := range contribs {
			bias := 1.0
			if v, ok := c.biases[k]; ok && v > 0 {
				bias = v
			}
			weightedSum += c.weight * bias
		}
		result[k] = weightedSum / totalWeight
	}
	return result
}

// minPositiveBottleMultiplier scans consumed items for bottles carrying a
// positive BottleAgingMultiplier and returns the lowest positive multiplier
// found (0 if none), since lower multipliers slow potion spoilage.
func minPositiveBottleMultiplier(consumed []items.Item) float64 {
	var best float64
	for _, it := range consumed {
		spec := it.GetSpec()
		if spec.ComponentTag == "bottle" && spec.BottleAgingMultiplier > 0 {
			if best == 0 || spec.BottleAgingMultiplier < best {
				best = spec.BottleAgingMultiplier
			}
		}
	}
	return best
}

// buildCraftInputRecords snapshots consumed items into CraftInputRecord entries
// for CraftedMeta.Inputs provenance, multi-hop salvaging, and downstream nested
// bias aggregation. Nested SubInputs are bounded so total SubInputs nesting
// never exceeds items.MaxCraftInputDepth.
func buildCraftInputRecords(consumed []items.Item) []items.CraftInputRecord {
	if len(consumed) == 0 {
		return nil
	}
	records := make([]items.CraftInputRecord, 0, len(consumed))
	for _, it := range consumed {
		spec := it.GetSpec()
		var (
			craftStage  string
			batchSize   int
			wasSalvaged bool
			subInputs   []items.CraftInputRecord
			biases      map[string]float64
		)
		if it.CraftedData != nil {
			craftStage = it.CraftedData.CraftStage
			if it.CraftedData.BatchSize > 1 {
				batchSize = it.CraftedData.BatchSize
			}
			wasSalvaged = it.CraftedData.WasSalvaged
			if len(it.CraftedData.Inputs) > 0 {
				subInputs = items.CloneCraftInputRecords(it.CraftedData.Inputs, items.MaxCraftInputDepth-1)
				biases = AggregateStatBiases([]items.Item{it})
			} else if len(spec.StatBiases) > 0 {
				biases = maps.Clone(spec.StatBiases)
			}
		} else if len(spec.StatBiases) > 0 {
			biases = maps.Clone(spec.StatBiases)
		}
		records = append(records, items.CraftInputRecord{
			ItemId:       it.ItemId,
			Name:         spec.Name,
			ComponentTag: spec.ComponentTag,
			CraftStage:   craftStage,
			BatchSize:    batchSize,
			MakerName:    it.MakerName,
			Quality:      it.MaterialQuality,
			Value:        it.EffectiveValue(),
			Quantity:     1,
			StatBiases:   biases,
			WasSalvaged:  wasSalvaged,
			SubInputs:    subInputs,
		})
	}
	return records
}

// anyInputSalvaged reports whether any consumed input was previously salvaged
// or itself built from salvaged parts.
func anyInputSalvaged(consumed []items.Item) bool {
	for _, it := range consumed {
		if it.CraftedData != nil && (it.CraftedData.WasSalvaged || it.CraftedData.UsedSalvagedParts) {
			return true
		}
	}
	return false
}

// stampCraftedOutput applies standard provenance fields (CraftSkill,
// CraftedRound, BottleMultiplier, and conditional MakerName) onto an output
// item instance.
func stampCraftedOutput(out *items.Item, req CraftCompletionRequest, bottleMult float64) {
	out.CraftSkill = req.CraftSkill
	out.CraftedRound = req.CraftedRound
	if bottleMult > 0 {
		out.BottleMultiplier = bottleMult
	}
	if ShouldStampMakerName(out.CraftSkill, out.GetSpec()) {
		out.MakerName = req.MakerName
	}
}

// applyDynamicCraftName stamps dynamicName onto out.Spec for regular staged
// crafts, clearing literal (non-":colorpattern") DisplayName overrides while
// preserving NameSimple as the base template noun for player targeting.
func applyDynamicCraftName(out *items.Item, baseSpec items.ItemSpec, dynamicName string) {
	if dynamicName == "" {
		return
	}
	if out.Spec == nil {
		specCopy := out.GetSpec()
		out.Spec = &specCopy
	}
	out.Spec.Name = dynamicName
	if out.Spec.DisplayName != "" && !strings.HasPrefix(out.Spec.DisplayName, ":") {
		out.Spec.DisplayName = ""
	}
	if baseSpec.NameSimple != "" {
		out.Spec.NameSimple = baseSpec.NameSimple
	} else {
		out.Spec.NameSimple = baseSpec.Name
	}
}

// CompleteCraft is the single pure completion seam shared by all crafting call
// sites (player instant, player timed, mob timed, and shopkeeper autonomous).
//
// For legacy recipes (Stage == ""), it preserves existing pass/fail semantics:
// HasContest == false succeeds unconditionally (legacy instant), and
// HasContest && !ContestResult.Success fails with no salvage.
//
// For staged recipes ("component", "single", "assembly", "capstone"), it
// resolves the multiplier curve via ResolveCraftOutcome, runs SalvageFailedCraft
// on failure, and produces stamped outputs (with ApplyValueStats for finished
// stages and Spec.Value-only stamping for components) on success.
func CompleteCraft(req CraftCompletionRequest) (CraftCompletionResult, error) {
	if req.Recipe == nil {
		return CraftCompletionResult{}, fmt.Errorf("CompleteCraft: recipe is nil")
	}

	if err := ValidateConsumedUniqueMaterials(req.ConsumedItems); err != nil {
		return CraftCompletionResult{}, err
	}

	qty := max(req.Recipe.Output.Quantity, 1)
	bottleMult := minPositiveBottleMultiplier(req.ConsumedItems)

	// ── Legacy passthrough (Stage == "") ──────────────────────────────────────
	if req.Recipe.Stage == StageLegacy {
		if req.HasContest && !req.ContestResult.Success {
			return CraftCompletionResult{Succeeded: false}, nil
		}
		outputs := make([]items.Item, 0, qty)
		for range qty {
			out := items.New(req.Recipe.Output.ItemId)
			stampCraftedOutput(&out, req, bottleMult)
			outputs = append(outputs, out)
		}
		perUnit := 0
		if len(outputs) > 0 {
			perUnit = outputs[0].EffectiveValue()
		}
		return CraftCompletionResult{
			Succeeded:    true,
			Outputs:      outputs,
			Multiplier:   1.0,
			PerUnitValue: perUnit,
		}, nil
	}

	// ── Staged craft ("component", "single", "assembly", "capstone") ──────────
	switch req.Recipe.Stage {
	case StageComponent, StageSingle, StageAssembly, StageCapstone:
	default:
		return CraftCompletionResult{}, fmt.Errorf("CompleteCraft: unknown recipe stage %q", req.Recipe.Stage)
	}

	totalInputValue := 0
	for _, it := range req.ConsumedItems {
		totalInputValue += it.EffectiveValue()
	}

	baseItem := items.New(req.Recipe.Output.ItemId)
	baseSpec := baseItem.GetSpec()
	outcome := ResolveCraftOutcome(
		req.Recipe.Stage,
		req.CraftSkill,
		req.ContestResult,
		totalInputValue,
		baseSpec.Value,
		qty,
	)

	if outcome.Failed {
		salvaged := SalvageFailedCraft(req.ConsumedItems, req.SalvageScore, req.SalvageDiff)
		return CraftCompletionResult{
			Succeeded:    false,
			Salvaged:     salvaged,
			Multiplier:   outcome.Multiplier,
			PerUnitValue: outcome.PerUnitValue,
		}, nil
	}

	meta := &items.CraftedMeta{
		CraftStage:        req.Recipe.Stage,
		RollMultiplier:    outcome.Multiplier,
		BatchSize:         qty,
		UsedSalvagedParts: anyInputSalvaged(req.ConsumedItems),
		Inputs:            buildCraftInputRecords(req.ConsumedItems),
	}

	dynamicName := DynamicCraftName(baseSpec, req.Recipe.Stage, meta.Inputs)

	outputs := make([]items.Item, 0, qty)
	if req.Recipe.Stage == StageComponent {
		for range qty {
			out := items.New(req.Recipe.Output.ItemId)
			specCopy := out.GetSpec()
			if !specCopy.Worthless {
				specCopy.Value = outcome.PerUnitValue
			}
			out.Spec = &specCopy
			applyDynamicCraftName(&out, baseSpec, dynamicName)
			out.CraftedData = meta.Clone()
			stampCraftedOutput(&out, req, bottleMult)
			outputs = append(outputs, out)
		}
	} else {
		b := configs.GetBalanceConfig()
		opts := items.ValueStatOptions{
			Scalar:                   float64(b.LootBudgetScalar),
			StatBiases:               AggregateStatBiases(req.ConsumedItems),
			MinDamageMultiplier:      float64(b.CraftMinDamageMultiplier),
			MinSpellDamageMultiplier: float64(b.CraftMinSpellDamageMultiplier),
			MaxStatPenalty:           int(b.CraftMaxStatPenalty),
		}
		for range qty {
			out := items.ApplyValueStats(items.New(req.Recipe.Output.ItemId), outcome.PerUnitValue, opts)
			applyDynamicCraftName(&out, baseSpec, dynamicName)
			out.CraftedData = meta.Clone()
			stampCraftedOutput(&out, req, bottleMult)
			outputs = append(outputs, out)
		}
	}

	return CraftCompletionResult{
		Succeeded:    true,
		Outputs:      outputs,
		Multiplier:   outcome.Multiplier,
		PerUnitValue: outcome.PerUnitValue,
	}, nil
}

// FormatCraftFailureWithSalvage combines a recipe's failure narration line with
// a concise summary of any auto-salvaged items into a single player-facing
// message. When salvaged is empty, failureLine is returned unchanged.
func FormatCraftFailureWithSalvage(failureLine string, salvaged []items.Item) string {
	if len(salvaged) == 0 {
		return failureLine
	}
	order := make([]string, 0, len(salvaged))
	counts := make(map[string]int, len(salvaged))
	for _, it := range salvaged {
		name := it.DisplayName()
		if counts[name] == 0 {
			order = append(order, name)
		}
		counts[name]++
	}
	parts := make([]string, 0, len(order))
	for _, name := range order {
		if counts[name] > 1 {
			parts = append(parts, fmt.Sprintf("%s (x%d)", name, counts[name]))
		} else {
			parts = append(parts, name)
		}
	}
	return fmt.Sprintf("%s You salvage what you can: %s.", strings.TrimSpace(failureLine), strings.Join(parts, ", "))
}
