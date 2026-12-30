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
	b := configs.GetBalanceConfig()
	switch q {
	case QualityPoor:
		return float64(b.MaterialQualityPoorMult)
	case QualityFine:
		return float64(b.MaterialQualityFineMult)
	default:
		return 1.0
	}
}

// CraftInputRecord snapshots one consumed input used to produce a crafted item.
// It carries provenance and material stat-bias information for nested assembly
// and inspection prose; it never duplicates live gold value on the output.
type CraftInputRecord struct {
	ItemId       int                `yaml:"item_id"`
	Name         string             `yaml:"name,omitempty"`
	ComponentTag string             `yaml:"component_tag,omitempty"`
	Quality      MaterialQuality    `yaml:"quality,omitempty"`
	Value        int                `yaml:"value,omitempty"`
	Quantity     int                `yaml:"quantity,omitempty"`
	StatBiases   map[string]float64 `yaml:"stat_biases,omitempty"`
	WasSalvaged  bool               `yaml:"was_salvaged,omitempty"`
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

// Clone returns a deep copy of CraftedMeta, including its Inputs slice and each
// input record's StatBiases map. Returns nil when the receiver is nil.
func (m *CraftedMeta) Clone() *CraftedMeta {
	if m == nil {
		return nil
	}
	cp := *m
	if m.Inputs != nil {
		cp.Inputs = make([]CraftInputRecord, len(m.Inputs))
		for idx, in := range m.Inputs {
			inCopy := in
			if in.StatBiases != nil {
				inCopy.StatBiases = maps.Clone(in.StatBiases)
			}
			cp.Inputs[idx] = inCopy
		}
	}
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

// EffectiveValue is the single live gold-value authority for an item instance.
// When the item carries a per-instance Spec override (affixed, crafted,
// enchanted, or salvaged), Spec.Value is authoritative. Otherwise it scales
// the resolved base spec's Value by MaterialQuality (minimum 1 unless the base
// spec is Worthless or has no positive value).
func (i Item) EffectiveValue() int {
	if i.Spec != nil {
		return i.Spec.Value
	}
	baseSpec := i.GetSpec()
	if baseSpec.Worthless || baseSpec.Value <= 0 {
		return 0
	}
	v := int(math.Round(float64(baseSpec.Value) * i.MaterialQuality.ValueMultiplier()))
	if v < 1 {
		return 1
	}
	return v
}
