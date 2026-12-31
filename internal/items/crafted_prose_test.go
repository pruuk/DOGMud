package items

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMaterialRootName(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "fine ingot", raw: "Fine Adamantium Ingot", want: "Adamantium"},
		{name: "leading article and ore", raw: "a rough iron ore", want: "Rough Iron"},
		{name: "plank suffix", raw: "Ironbark Plank", want: "Ironbark"},
		{name: "no suffix", raw: "Whetstone", want: "Whetstone"},
		{name: "article plus quality plus suffix", raw: "a fine silver bar", want: "Silver"},
		{name: "an article plus timber", raw: "An Oak Timber", want: "Oak"},
		{name: "poor quality plus hide", raw: "poor wolf hide", want: "Wolf"},
		{name: "standard quality plus pelt", raw: "Standard Bear Pelt", want: "Bear"},
		{name: "strip suffix", raw: "Cured Leather Strip", want: "Cured Leather"},
		{name: "cloth suffix", raw: "Fine Silk Cloth", want: "Silk"},
		{name: "thread suffix", raw: "Spider Thread", want: "Spider"},
		{name: "spool suffix", raw: "Copper Spool", want: "Copper"},
		{name: "dust suffix", raw: "Moonstone Dust", want: "Moonstone"},
		{name: "shaving suffix", raw: "Bronze Shaving", want: "Bronze"},
		{name: "nodule suffix", raw: "Sulfur Nodule", want: "Sulfur"},
		{name: "vial suffix", raw: "Venom Vial", want: "Venom"},
		{name: "flask suffix", raw: "Alchemical Oil Flask", want: "Alchemical Oil"},
		{name: "empty", raw: "   ", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, MaterialRootName(tc.raw))
		})
	}
}

func TestCraftedDescription_Assembly(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		40101: {ItemId: 40101, Name: "Weapon Blade", NameSimple: "blade"},
		40102: {ItemId: 40102, Name: "Weapon Handle", NameSimple: "handle"},
		40103: {ItemId: 40103, Name: "Crossguard", NameSimple: ""},
	})
	defer cleanup()

	daggerSpec := ItemSpec{
		ItemId:      10010,
		Name:        "Adamantium Dagger",
		NameSimple:  "dagger",
		Description: "A generic template dagger.",
		Type:        Weapon,
		Hands:       1,
	}

	t.Run("distinct makers and template role noun prevents doubling", func(t *testing.T) {
		itm := &Item{
			ItemId:    10010,
			MakerName: "Sera",
			Spec:      &daggerSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Adamantium Blade", // Must NOT produce "adamantium blade of Fine Adamantium"
						CraftStage: "component",
						MakerName:  "Meirok",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
						},
					},
					{
						ItemId:     40102,
						Name:       "Pearl Handle",
						CraftStage: "component",
						MakerName:  "Duard",
						SubInputs: []CraftInputRecord{
							{ItemId: 40002, Name: "Fine Pearl", Quality: QualityFine},
							{ItemId: 40003, Name: "Ruby", Quality: QualityStandard},
						},
					},
				},
			},
		}

		got := itm.CraftedDescription(daggerSpec)
		want := "This dagger has a blade of Fine Adamantium and a handle of Fine Pearl with Ruby. The blade was made by Meirok and the handle by Duard. Assembled by Sera."
		assert.Equal(t, want, got)
		assert.NotContains(t, strings.ToLower(got), "adamantium blade of")
		assert.Equal(t, want, itm.EffectiveDescription(daggerSpec))
		assert.True(t, itm.HasEmbeddedMaker(daggerSpec))
	})

	t.Run("same maker collapses to Crafted and assembled by", func(t *testing.T) {
		itm := &Item{
			ItemId:    10010,
			MakerName: "Meirok",
			Spec:      &daggerSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Steel Blade",
						CraftStage: "component",
						MakerName:  "Meirok",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Steel Ingot", Quality: QualityStandard},
						},
					},
					{
						ItemId:     40102,
						Name:       "Oak Handle",
						CraftStage: "component",
						MakerName:  "Meirok",
						SubInputs: []CraftInputRecord{
							{ItemId: 40002, Name: "Oak Plank", Quality: QualityPoor},
						},
					},
				},
			},
		}

		want := "This dagger has a blade of Steel and a handle of Poor Oak. Crafted and assembled by Meirok."
		assert.Equal(t, want, itm.CraftedDescription(daggerSpec))
		assert.True(t, itm.HasEmbeddedMaker(daggerSpec))
	})

	t.Run("missing template falls back to rec.Name without panic", func(t *testing.T) {
		itm := &Item{
			ItemId:    10010,
			MakerName: "Sera",
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     999999, // Not registered in spec map
						Name:       "Edge",
						CraftStage: "component",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Iron Ingot", Quality: QualityStandard},
						},
					},
				},
			},
		}

		got := itm.CraftedDescription(daggerSpec)
		assert.Equal(t, "This dagger has an edge of Iron. Made by Sera.", got)
	})

	t.Run("empty makers and empty SubInputs produce clean prose without dangling punctuation", func(t *testing.T) {
		itm := &Item{
			ItemId: 10010,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Iron Blade",
						CraftStage: "component",
					},
					{
						ItemId:     40103, // NameSimple empty -> uses Name ("Crossguard")
						Name:       "Iron Crossguard",
						CraftStage: "component",
					},
				},
			},
		}

		got := itm.CraftedDescription(daggerSpec)
		assert.Equal(t, "This dagger has a blade and a crossguard.", got)
		assert.NotContains(t, got, " of ")
		assert.False(t, itm.HasEmbeddedMaker(daggerSpec))
	})

	t.Run("direct non-component material input renders cleanly", func(t *testing.T) {
		itm := &Item{
			ItemId:    10010,
			MakerName: "Sera",
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Iron Blade",
						CraftStage: "component",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Iron Ingot", Quality: QualityStandard},
						},
					},
					{
						ItemId:  40004,
						Name:    "Leather Strip",
						Quality: QualityFine,
					},
				},
			},
		}

		got := itm.CraftedDescription(daggerSpec)
		assert.Equal(t, "This dagger has a blade of Iron, with Fine Leather. Made by Sera.", got)
	})

	t.Run("multi-copy identical components deduplicate phrases and maker clauses", func(t *testing.T) {
		plateCleanup := SeedItemsForTest(map[int]*ItemSpec{
			40101: {ItemId: 40101, Name: "Weapon Blade", NameSimple: "blade"},
			40102: {ItemId: 40102, Name: "Weapon Handle", NameSimple: "handle"},
			40103: {ItemId: 40103, Name: "Crossguard", NameSimple: ""},
			40104: {ItemId: 40104, Name: "Armor Plate", NameSimple: "plate"},
			40105: {ItemId: 40105, Name: "Leather Strap", NameSimple: "strap"},
		})
		defer plateCleanup()

		plateSpec := ItemSpec{
			ItemId:     10020,
			Name:       "Steel Breastplate",
			NameSimple: "breastplate",
			Type:       Body,
		}

		// Two identical Steel plates both made by Ana + one Leather strap by Duard, assembled by Sera.
		itmSameMaker := &Item{
			ItemId:    10020,
			MakerName: "Sera",
			Spec:      &plateSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40104,
						Name:       "Steel Plate",
						CraftStage: "component",
						MakerName:  "Ana",
						SubInputs:  []CraftInputRecord{{ItemId: 40001, Name: "Steel Ingot", Quality: QualityStandard}},
					},
					{
						ItemId:     40104,
						Name:       "Steel Plate",
						CraftStage: "component",
						MakerName:  "Ana",
						SubInputs:  []CraftInputRecord{{ItemId: 40001, Name: "Steel Ingot", Quality: QualityStandard}},
					},
					{
						ItemId:     40105,
						Name:       "Leather Strap",
						CraftStage: "component",
						MakerName:  "Duard",
						SubInputs:  []CraftInputRecord{{ItemId: 40004, Name: "Leather Strip", Quality: QualityStandard}},
					},
				},
			},
		}
		gotSame := itmSameMaker.CraftedDescription(plateSpec)
		assert.Equal(t, "This breastplate has a plate of Steel and a strap of Leather. The plate was made by Ana and the strap by Duard. Assembled by Sera.", gotSame)

		// Two identical Steel plates made by different crafters (Ana and Bram): phrase deduplicated, both makers preserved.
		itmDiffMaker := &Item{
			ItemId:    10020,
			MakerName: "Sera",
			Spec:      &plateSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40104,
						Name:       "Steel Plate",
						CraftStage: "component",
						MakerName:  "Ana",
						SubInputs:  []CraftInputRecord{{ItemId: 40001, Name: "Steel Ingot", Quality: QualityStandard}},
					},
					{
						ItemId:     40104,
						Name:       "Steel Plate",
						CraftStage: "component",
						MakerName:  "Bram",
						SubInputs:  []CraftInputRecord{{ItemId: 40001, Name: "Steel Ingot", Quality: QualityStandard}},
					},
				},
			},
		}
		gotDiff := itmDiffMaker.CraftedDescription(plateSpec)
		assert.Equal(t, "This breastplate has a plate of Steel. The plate was made by Ana and the plate by Bram. Assembled by Sera.", gotDiff)
	})

	t.Run("mixed marked and unmarked components never falsely collapse to Crafted and assembled by", func(t *testing.T) {
		itm := &Item{
			ItemId:    10010,
			MakerName: "Sera",
			Spec:      &daggerSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Adamantium Blade",
						CraftStage: "component",
						MakerName:  "Sera",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
						},
					},
					{
						ItemId:     40102,
						Name:       "Oak Handle",
						CraftStage: "component",
						MakerName:  "", // unmarked component
						SubInputs: []CraftInputRecord{
							{ItemId: 40002, Name: "Oak Plank", Quality: QualityStandard},
						},
					},
				},
			},
		}

		got := itm.CraftedDescription(daggerSpec)
		assert.Equal(t, "This dagger has a blade of Fine Adamantium and a handle of Oak. The blade was made by Sera. Assembled by Sera.", got)
		assert.NotContains(t, got, "Crafted and assembled by")
	})
}

func TestCraftedDescription_ComponentAndSingle(t *testing.T) {
	bladeSpec := ItemSpec{
		ItemId:      40101,
		Name:        "Adamantium Blade",
		NameSimple:  "blade",
		Description: "A generic template blade.",
		Type:        Object,
		IsComponent: true,
	}

	t.Run("component two materials with maker", func(t *testing.T) {
		itm := &Item{
			ItemId:    40101,
			MakerName: "Meirok",
			CraftedData: &CraftedMeta{
				CraftStage: "component",
				Inputs: []CraftInputRecord{
					{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
					{ItemId: 40002, Name: "Whetstone", Quality: QualityStandard},
				},
			},
		}

		want := "Crafted from Fine Adamantium and Whetstone. Made by Meirok."
		assert.Equal(t, want, itm.CraftedDescription(bladeSpec))
		assert.Equal(t, want, itm.EffectiveDescription(bladeSpec))
		assert.True(t, itm.HasEmbeddedMaker(bladeSpec))
	})

	t.Run("single stage three materials deduplicated with Oxford comma and no maker", func(t *testing.T) {
		itm := &Item{
			ItemId: 40101,
			CraftedData: &CraftedMeta{
				CraftStage: "single",
				Inputs: []CraftInputRecord{
					{ItemId: 40001, Name: "Poor Iron Ore", Quality: QualityPoor},
					{ItemId: 40001, Name: "Poor Iron Ingot", Quality: QualityPoor}, // Deduplicates to "Poor Iron"
					{ItemId: 40002, Name: "Oak Plank", Quality: QualityStandard},
					{ItemId: 40003, Name: "Fine Silk Thread", Quality: QualityFine},
				},
			},
		}

		want := "Crafted from Poor Iron, Oak, and Fine Silk."
		assert.Equal(t, want, itm.CraftedDescription(bladeSpec))
		assert.False(t, itm.HasEmbeddedMaker(bladeSpec))
	})
}

func TestCraftedDescription_CapstoneLegacyAndEmptyInputs(t *testing.T) {
	curatedSpec := ItemSpec{
		ItemId:      10999,
		Name:        "Blackrazor",
		NameSimple:  "blade",
		Description: "A blade darker than a starless pit.",
		Type:        Weapon,
		Hands:       2,
	}

	t.Run("capstone preserves curated lore and does not embed maker", func(t *testing.T) {
		itm := &Item{
			ItemId:    10999,
			MakerName: "Sera",
			Spec:      &curatedSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "capstone",
				Inputs: []CraftInputRecord{
					{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
				},
			},
		}

		assert.Equal(t, "", itm.CraftedDescription(curatedSpec))
		assert.Equal(t, curatedSpec.Description, itm.EffectiveDescription(curatedSpec))
		assert.False(t, itm.HasEmbeddedMaker(curatedSpec))
	})

	t.Run("legacy stage preserves template description", func(t *testing.T) {
		itm := &Item{
			ItemId:    10999,
			MakerName: "Sera",
			Spec:      &curatedSpec,
			CraftedData: &CraftedMeta{
				CraftStage: "",
				Inputs: []CraftInputRecord{
					{ItemId: 40001, Name: "Iron Ingot", Quality: QualityStandard},
				},
			},
		}

		assert.Equal(t, "", itm.CraftedDescription(curatedSpec))
		assert.Equal(t, curatedSpec.Description, itm.EffectiveDescription(curatedSpec))
		assert.False(t, itm.HasEmbeddedMaker(curatedSpec))
	})

	t.Run("nil CraftedData or empty Inputs preserves template description", func(t *testing.T) {
		nilMeta := &Item{ItemId: 10999, MakerName: "Sera", Spec: &curatedSpec}
		assert.Equal(t, "", nilMeta.CraftedDescription(curatedSpec))
		assert.Equal(t, curatedSpec.Description, nilMeta.EffectiveDescription(curatedSpec))
		assert.False(t, nilMeta.HasEmbeddedMaker(curatedSpec))

		emptyInputs := &Item{
			ItemId:      10999,
			MakerName:   "Sera",
			Spec:        &curatedSpec,
			CraftedData: &CraftedMeta{CraftStage: "assembly"},
		}
		assert.Equal(t, "", emptyInputs.CraftedDescription(curatedSpec))
		assert.Equal(t, curatedSpec.Description, emptyInputs.EffectiveDescription(curatedSpec))
		assert.False(t, emptyInputs.HasEmbeddedMaker(curatedSpec))
	})
}

func TestCraftedDescription_ProseGuards(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		40101: {ItemId: 40101, Name: "Weapon Blade", NameSimple: "blade"},
	})
	defer cleanup()

	spec := ItemSpec{
		ItemId:      10010,
		Name:        "Adamantium Dagger",
		NameSimple:  "dagger",
		Description: "Template description.",
		Type:        Weapon,
	}

	itm := &Item{
		ItemId:    10010,
		MakerName: "Sera",
		Spec:      &spec,
		CraftedData: &CraftedMeta{
			CraftStage:        "assembly",
			RollMultiplier:    1.37,
			BatchSize:         2,
			WasSalvaged:       true,
			UsedSalvagedParts: true,
			Inputs: []CraftInputRecord{
				{
					ItemId:      40101,
					Name:        "Adamantium Blade",
					CraftStage:  "component",
					MakerName:   "Meirok",
					Value:       420,
					WasSalvaged: true,
					SubInputs: []CraftInputRecord{
						{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine, Value: 250, WasSalvaged: true},
					},
				},
			},
		},
	}

	prose := itm.CraftedDescription(spec)
	require.NotEmpty(t, prose)
	assert.NotContains(t, strings.ToLower(prose), "salvaged", "salvaged-wear text must never be rendered")
	assert.NotContains(t, prose, "—", "crafted prose must never contain em dashes")
	assert.NotContains(t, prose, "1.37", "crafted prose must never contain raw multipliers")
	assert.NotContains(t, prose, "420", "crafted prose must never contain raw input values")
	assert.NotContains(t, prose, "250", "crafted prose must never contain raw sub-input values")
}

func TestGetLongDescription_CraftedAndMakerGating(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		40101: {ItemId: 40101, Name: "Weapon Blade", NameSimple: "blade"},
	})
	defer cleanup()

	t.Run("staged craft replaces description and omits duplicate Made by footer", func(t *testing.T) {
		spec := ItemSpec{
			ItemId:      10010,
			Name:        "Adamantium Dagger",
			NameSimple:  "dagger",
			Description: "Generic drop boilerplate.",
			Type:        Weapon,
			Hands:       1,
		}
		itm := Item{
			ItemId:    10010,
			MakerName: "Sera",
			Spec:      &spec,
			CraftedData: &CraftedMeta{
				CraftStage: "assembly",
				Inputs: []CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Adamantium Blade",
						CraftStage: "component",
						MakerName:  "Sera",
						SubInputs: []CraftInputRecord{
							{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
						},
					},
				},
			},
		}

		longDesc := itm.GetLongDescription()
		assert.Contains(t, longDesc, "This dagger has a blade of Fine Adamantium. Crafted and assembled by Sera.")
		assert.NotContains(t, longDesc, "Generic drop boilerplate.")
		assert.NotContains(t, longDesc, "Made by Sera")
	})

	t.Run("capstone keeps curated lore and shows Made by footer", func(t *testing.T) {
		spec := ItemSpec{
			ItemId:      10999,
			Name:        "Blackrazor",
			NameSimple:  "blade",
			Description: "A blade darker than a starless pit.",
			Type:        Weapon,
			Hands:       2,
		}
		itm := Item{
			ItemId:    10999,
			MakerName: "Sera",
			Spec:      &spec,
			CraftedData: &CraftedMeta{
				CraftStage: "capstone",
				Inputs: []CraftInputRecord{
					{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: QualityFine},
				},
			},
		}

		longDesc := itm.GetLongDescription()
		assert.Contains(t, longDesc, "A blade darker than a starless pit.")
		assert.Contains(t, longDesc, "Made by Sera")
		assert.NotContains(t, longDesc, "Adamantium")
	})
}
