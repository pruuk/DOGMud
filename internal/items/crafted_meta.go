package items

import (
	"cmp"
	"maps"
	"math"

	"github.com/GoMudEngine/GoMud/internal/configs"
)

// MaterialQuality classifies a raw crafting material instance into one of three
// stackable grades. Zero-value is QualityStandard so all existing saved items
// grandfather seamlessly without migration.
type MaterialQuality uint8

const (
	// QualityStandard is the neutral baseline material grade (1.00x value).
	QualityStandard MaterialQuality = 0
	// QualityPoor is the below-average material grade (scaled by MaterialQualityPoorMult).
	QualityPoor MaterialQuality = 1
	// QualityFine is the above-average material grade (scaled by MaterialQualityFineMult).
	QualityFine MaterialQuality = 2
)

// SortRank returns the semantic ordering rank for cheapest-first material
// selection: QualityPoor (0) < QualityStandard (1) < QualityFine (2). Never
// compare raw MaterialQuality integers because QualityStandard is zero-valued.
func (q MaterialQuality) SortRank() int {
	switch q {
	case QualityPoor:
		return 0
	case QualityFine:
		return 2
	default:
		return 1
	}
}

// CompareCheapestMaterial orders two material items for cheapest-first
// selection by (MaterialTier ASC, SortRank() ASC, EffectiveValue() ASC,
// ItemId ASC, ContainerRank ASC). Returns -1, 0, or +1.
func CompareCheapestMaterial(a, b Item, containerRankA, containerRankB int) int {
	return cmp.Or(
		cmp.Compare(a.GetSpec().MaterialTier, b.GetSpec().MaterialTier),
		cmp.Compare(a.MaterialQuality.SortRank(), b.MaterialQuality.SortRank()),
		cmp.Compare(a.EffectiveValue(), b.EffectiveValue()),
		cmp.Compare(a.ItemId, b.ItemId),
		cmp.Compare(containerRankA, containerRankB),
	)
}

// ValueMultiplier returns the configured gold-value multiplier for this
// material quality grade.
func (q MaterialQuality) ValueMultiplier() float64 {
	switch q {
	case QualityPoor:
		return float64(configs.GetBalanceConfig().MaterialQualityPoorMult)
	case QualityFine:
		return float64(configs.GetBalanceConfig().MaterialQualityFineMult)
	default:
		return 1.0
	}
}

// MaxCraftInputDepth is the maximum nesting depth of SubInputs inside a
// CraftInputRecord tree. Depth 2 supports 3-stage provenance
// (component -> sub-assembly -> capstone) while strictly bounding YAML size.
const MaxCraftInputDepth = 2

// CraftInputRecord snapshots one consumed input used to produce a crafted item.
// It carries provenance and material stat-bias information for nested assembly,
// multi-hop salvaging, and inspection prose; it never duplicates live gold
// value on the output.
type CraftInputRecord struct {
	ItemId       int                `yaml:"item_id"`
	Name         string             `yaml:"name,omitempty"`
	ComponentTag string             `yaml:"component_tag,omitempty"`
	CraftStage   string             `yaml:"craft_stage,omitempty"`
	BatchSize    int                `yaml:"batch_size,omitempty"`
	MakerName    string             `yaml:"maker_name,omitempty"`
	Quality      MaterialQuality    `yaml:"quality,omitempty"`
	Value        int                `yaml:"value,omitempty"`
	Quantity     int                `yaml:"quantity,omitempty"`
	StatBiases   map[string]float64 `yaml:"stat_biases,omitempty"`
	WasSalvaged  bool               `yaml:"was_salvaged,omitempty"`
	SubInputs    []CraftInputRecord `yaml:"sub_inputs,omitempty"`
}

// CloneCraftInputRecords returns a deep copy of in, cloning each record's
// StatBiases map and recursively cloning SubInputs up to maxDepth levels.
// When maxDepth reaches 0, any deeper SubInputs are truncated to nil.
func CloneCraftInputRecords(in []CraftInputRecord, maxDepth int) []CraftInputRecord {
	if len(in) == 0 {
		return nil
	}
	out := make([]CraftInputRecord, len(in))
	for idx, rec := range in {
		cp := rec
		if rec.StatBiases != nil {
			cp.StatBiases = maps.Clone(rec.StatBiases)
		}
		if maxDepth > 0 && len(rec.SubInputs) > 0 {
			cp.SubInputs = CloneCraftInputRecords(rec.SubInputs, maxDepth-1)
		} else {
			cp.SubInputs = nil
		}
		out[idx] = cp
	}
	return out
}

// CraftedMeta records crafting provenance and salvage-wear flags on a crafted
// item instance. Live gold value always resides on Item.Spec.Value rather than
// here so there is a single value authority.
type CraftedMeta struct {
	CraftStage        string             `yaml:"craft_stage,omitempty"`
	RollMultiplier    float64            `yaml:"roll_multiplier,omitempty"`
	BatchSize         int                `yaml:"batch_size,omitempty"`
	WasSalvaged       bool               `yaml:"was_salvaged,omitempty"`
	UsedSalvagedParts bool               `yaml:"used_salvaged_parts,omitempty"`
	Inputs            []CraftInputRecord `yaml:"inputs,omitempty"`
}

// Clone returns a deep copy of CraftedMeta, including its Inputs slice, nested
// SubInputs (bounded by MaxCraftInputDepth), and each record's StatBiases map.
// Returns nil when the receiver is nil.
func (m *CraftedMeta) Clone() *CraftedMeta {
	if m == nil {
		return nil
	}
	cp := *m
	cp.Inputs = CloneCraftInputRecords(m.Inputs, MaxCraftInputDepth)
	return &cp
}

// IsCustomInstance reports whether the item carries custom instance state
// (affixed loot, staged crafted provenance, or a paid-instance zero-affix
// resale-discounted drop) that must be priced off EffectiveValue() and shelved
// as a distinct instance in shops rather than refused as special or melted
// into template stock.
func (i Item) IsCustomInstance() bool {
	if i.Affixed || i.CraftedData != nil {
		return true
	}
	if i.Spec != nil && i.EnchantType == "" && len(i.Blob) == 0 {
		if base := GetItemSpec(i.ItemId); base != nil && i.Spec.Value > 0 && i.Spec.Value < base.Value {
			return true
		}
	}
	return false
}

// effectiveValueFrom computes the live gold value for i using an already
// resolved spec without re-querying the item registry when i.Spec is nil.
func (i *Item) effectiveValueFrom(spec ItemSpec) int {
	if i.Spec != nil {
		return i.Spec.Value
	}
	if spec.Worthless || spec.Value <= 0 {
		return 0
	}
	if i.MaterialQuality == QualityStandard {
		return spec.Value
	}
	return max(int(math.Round(float64(spec.Value)*i.MaterialQuality.ValueMultiplier())), 1)
}

// EffectiveValue is the single live gold-value authority for an item instance.
// When the item carries a per-instance Spec override (affixed, crafted,
// enchanted, or salvaged), Spec.Value is authoritative. Otherwise it scales
// the resolved base spec's Value by MaterialQuality (minimum 1 unless the base
// spec is Worthless or has no positive value).
func (i Item) EffectiveValue() int {
	if i.Spec != nil {
		return i.Spec.Value
	}
	return i.effectiveValueFrom(i.GetSpec())
}
