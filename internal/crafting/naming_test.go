package crafting

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

func TestDynamicCraftName(t *testing.T) {
	// Register test material & component templates with distinct values, tiers,
	// and utilitarian categories.
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95101,
		Name:               "Adamantium Ingot",
		Type:               items.Object,
		MaterialTier:       4,
		MaterialCategories: []string{"refined_metal"},
		Value:              100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95102,
		Name:               "Fine Whetstone",
		Type:               items.Object,
		MaterialTier:       3,
		MaterialCategories: []string{"whetstone"},
		Value:              500, // higher value than metal, but utilitarian
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95103,
		Name:               "Pearl",
		Type:               items.Gemstone,
		MaterialTier:       3,
		MaterialCategories: []string{"gem"},
		Value:              80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95104,
		Name:               "Iron Ore",
		Type:               items.Object,
		MaterialTier:       1,
		MaterialCategories: []string{"raw_ore"},
		Value:              50,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95105,
		Name:               "Silver Ingot",
		Type:               items.Object,
		MaterialTier:       3,
		MaterialCategories: []string{"refined_metal"},
		Value:              50, // equal Value to Iron Ore, higher MaterialTier
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95106,
		Name:               "Bronze Ingot",
		Type:               items.Object,
		MaterialTier:       3,
		MaterialCategories: []string{"refined_metal"},
		Value:              50, // equal Value and MaterialTier to Silver Ingot
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95107,
		Name:               "Glass Vial",
		Type:               items.Object,
		MaterialTier:       1,
		MaterialCategories: []string{"vessel"},
		Value:              10,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95108,
		Name:               "Charcoal Fuel",
		Type:               items.Object,
		MaterialTier:       2,
		MaterialCategories: []string{"fuel"},
		Value:              40,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             95109,
		Name:               "Starlight Ore",
		Type:               items.Object,
		MaterialTier:       5,
		MaterialCategories: []string{"raw_ore"},
		Value:              500,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      95110,
		Name:        "Blade",
		NameSimple:  "blade",
		Type:        items.Object,
		IsComponent: true,
		Value:       100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      95111,
		Name:        "Hilt",
		NameSimple:  "hilt",
		Type:        items.Object,
		IsComponent: true,
		Value:       60,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      95112,
		Name:        "Sub-Assembly",
		NameSimple:  "sub-assembly",
		Type:        items.Object,
		IsComponent: true,
		Value:       150,
	})

	bladeSpec := items.ItemSpec{ItemId: 95110, Name: "Blade", NameSimple: "blade", Type: items.Object, IsComponent: true}
	daggerSpec := items.ItemSpec{ItemId: 95120, Name: "Dagger", NameSimple: "dagger", Type: items.Weapon}
	ironDaggerSpec := items.ItemSpec{ItemId: 95121, Name: "Iron Dagger", NameSimple: "dagger", Type: items.Weapon}
	capstoneSpec := items.ItemSpec{ItemId: 95122, Name: "Blackrazor", NameSimple: "sword", Type: items.Weapon}

	t.Run("StageComponent skips utilitarian whetstone and omits quality prefix", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{ItemId: 95102, Name: "Fine Whetstone", Quality: items.QualityFine, Value: 500},
			{ItemId: 95101, Name: "Fine Adamantium Ingot", Quality: items.QualityFine, Value: 115},
		}
		got := DynamicCraftName(bladeSpec, StageComponent, inputs)
		if got != "Adamantium Blade" {
			t.Fatalf("DynamicCraftName(StageComponent) = %q, want %q", got, "Adamantium Blade")
		}
		for _, forbidden := range []string{"Fine", "Poor", "Masterwork"} {
			if strings.Contains(got, forbidden) {
				t.Errorf("DynamicCraftName must never include quality prefix %q, got %q", forbidden, got)
			}
		}
	})

	t.Run("StageSingle uses primary structural material without quality prefix", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{ItemId: 95101, Name: "Fine Adamantium Ingot", Quality: items.QualityFine, Value: 115},
			{ItemId: 95102, Name: "Whetstone", Quality: items.QualityStandard, Value: 500},
		}
		got := DynamicCraftName(daggerSpec, StageSingle, inputs)
		if got != "Adamantium Dagger" {
			t.Fatalf("DynamicCraftName(StageSingle) = %q, want %q", got, "Adamantium Dagger")
		}
	})

	t.Run("StageAssembly picks highest-value component and recurses into SubInputs", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{
				ItemId:     95111,
				Name:       "Pearl Hilt",
				CraftStage: StageComponent,
				Value:      90,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 95103, Name: "Fine Pearl", Quality: items.QualityFine, Value: 92},
				},
			},
			{
				ItemId:     95110,
				Name:       "Adamantium Blade",
				CraftStage: StageComponent,
				Value:      200,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 95101, Name: "Fine Adamantium Ingot", Quality: items.QualityFine, Value: 115},
					{ItemId: 95102, Name: "Whetstone", Value: 500},
				},
			},
		}
		got := DynamicCraftName(daggerSpec, StageAssembly, inputs)
		if got != "Adamantium Dagger" {
			t.Fatalf("DynamicCraftName(StageAssembly) = %q, want %q", got, "Adamantium Dagger")
		}
	})

	t.Run("nested 3-stage component chain resolves deepest material root", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{
				ItemId:     95112,
				Name:       "Starlight Sub-Assembly",
				CraftStage: StageComponent,
				Value:      600,
				SubInputs: []items.CraftInputRecord{
					{
						ItemId:     95110,
						Name:       "Starlight Blade",
						CraftStage: StageComponent,
						Value:      550,
						SubInputs: []items.CraftInputRecord{
							{ItemId: 95109, Name: "Fine Starlight Ore", Quality: items.QualityFine, Value: 575},
						},
					},
				},
			},
		}
		got := DynamicCraftName(daggerSpec, StageAssembly, inputs)
		if got != "Starlight Dagger" {
			t.Fatalf("DynamicCraftName(3-stage) = %q, want %q", got, "Starlight Dagger")
		}
	})

	t.Run("tie-breaking: Value then MaterialTier then first declared", func(t *testing.T) {
		// Equal Value (50): Silver (tier 3) beats Iron (tier 1).
		gotTier := DynamicCraftName(daggerSpec, StageSingle, []items.CraftInputRecord{
			{ItemId: 95104, Name: "Iron Ore", Value: 50},
			{ItemId: 95105, Name: "Silver Ingot", Value: 50},
		})
		if gotTier != "Silver Dagger" {
			t.Fatalf("tier tie-break = %q, want %q", gotTier, "Silver Dagger")
		}

		// Equal Value (50) and equal MaterialTier (3): first declared wins.
		gotFirst := DynamicCraftName(daggerSpec, StageSingle, []items.CraftInputRecord{
			{ItemId: 95106, Name: "Bronze Ingot", Value: 50},
			{ItemId: 95105, Name: "Silver Ingot", Value: 50},
		})
		if gotFirst != "Bronze Dagger" {
			t.Fatalf("first-declared tie-break = %q, want %q", gotFirst, "Bronze Dagger")
		}
	})

	t.Run("StageAssembly equal-Value tie-break uses recursive SubInputs MaterialTier", func(t *testing.T) {
		// Both generic component templates (95110 Blade, 95111 Hilt) have MaterialTier == 0
		// and equal Value (100). The second component is made from T4 Adamantium Ingot (95101),
		// which must beat the first component made from T1 Iron Ore (95104).
		inputs := []items.CraftInputRecord{
			{
				ItemId:     95110,
				Name:       "Iron Blade",
				CraftStage: StageComponent,
				Value:      100,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 95104, Name: "Iron Ore", Value: 50},
				},
			},
			{
				ItemId:     95111,
				Name:       "Adamantium Hilt",
				CraftStage: StageComponent,
				Value:      100,
				SubInputs: []items.CraftInputRecord{
					{ItemId: 95101, Name: "Adamantium Ingot", Value: 100},
				},
			},
		}
		got := DynamicCraftName(daggerSpec, StageAssembly, inputs)
		if got != "Adamantium Dagger" {
			t.Fatalf("StageAssembly equal-Value tie-break = %q, want %q", got, "Adamantium Dagger")
		}
	})

	t.Run("utilitarian-only inputs fall back to highest-Value input", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{ItemId: 95107, Name: "Glass Vial", Value: 10},
			{ItemId: 95108, Name: "Charcoal Fuel", Value: 40},
		}
		got := DynamicCraftName(daggerSpec, StageSingle, inputs)
		if got != "Charcoal Fuel Dagger" {
			t.Fatalf("utilitarian-only fallback = %q, want %q", got, "Charcoal Fuel Dagger")
		}
	})

	t.Run("nil template fallback uses record Name safely without panicking", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{
				ItemId:     999999, // unregistered template
				Name:       "Fine Mythril Ingot",
				CraftStage: StageComponent,
				Value:      300,
			},
		}
		got := DynamicCraftName(daggerSpec, StageAssembly, inputs)
		if got != "Mythril Dagger" {
			t.Fatalf("nil-template fallback = %q, want %q", got, "Mythril Dagger")
		}
	})

	t.Run("no doubled leading material word (case-insensitive)", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{ItemId: 95104, Name: "iron ore", Value: 50},
		}
		got := DynamicCraftName(ironDaggerSpec, StageSingle, inputs)
		if got != "Iron Dagger" {
			t.Fatalf("no-doubled-prefix = %q, want %q", got, "Iron Dagger")
		}
	})

	t.Run("StageCapstone and StageLegacy return empty string", func(t *testing.T) {
		inputs := []items.CraftInputRecord{
			{ItemId: 95101, Name: "Adamantium Ingot", Value: 100},
		}
		if got := DynamicCraftName(capstoneSpec, StageCapstone, inputs); got != "" {
			t.Errorf("DynamicCraftName(StageCapstone) = %q, want empty", got)
		}
		if got := DynamicCraftName(daggerSpec, StageLegacy, inputs); got != "" {
			t.Errorf("DynamicCraftName(StageLegacy) = %q, want empty", got)
		}
	})
}
