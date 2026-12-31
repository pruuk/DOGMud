package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentifyTemplate_CraftedProseAndMakerRow(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	useDogmudTemplates(t)

	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		40101: {ItemId: 40101, Name: "Weapon Blade", NameSimple: "blade"},
		40102: {ItemId: 40102, Name: "Weapon Handle", NameSimple: "handle"},
	})
	defer cleanupItems()

	type identifyDetails struct {
		Item     *items.Item
		ItemSpec *items.ItemSpec
	}

	t.Run("staged assembly renders crafted prose and omits separate Maker row", func(t *testing.T) {
		spec := items.ItemSpec{
			ItemId:      10010,
			Name:        "Adamantium Dagger",
			NameSimple:  "dagger",
			Description: "Generic drop boilerplate.",
			Type:        items.Weapon,
			Subtype:     items.Stabbing,
			Value:       450,
		}
		itm := items.Item{
			ItemId:    10010,
			MakerName: "Sera",
			Spec:      &spec,
			CraftedData: &items.CraftedMeta{
				CraftStage: "assembly",
				Inputs: []items.CraftInputRecord{
					{
						ItemId:     40101,
						Name:       "Adamantium Blade",
						CraftStage: "component",
						MakerName:  "Meirok",
						SubInputs: []items.CraftInputRecord{
							{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: items.QualityFine},
						},
					},
					{
						ItemId:     40102,
						Name:       "Pearl Handle",
						CraftStage: "component",
						MakerName:  "Duard",
						SubInputs: []items.CraftInputRecord{
							{ItemId: 40002, Name: "Fine Pearl", Quality: items.QualityFine},
							{ItemId: 40003, Name: "Ruby", Quality: items.QualityStandard},
						},
					},
				},
			},
		}

		out, err := templates.Process("descriptions/identify", identifyDetails{
			Item:     &itm,
			ItemSpec: &spec,
		}, 0)
		require.NoError(t, err)
		assert.Contains(t, out, "This dagger has a blade of Fine Adamantium")
		assert.Contains(t, out, "Assembled by Sera.")
		assert.NotContains(t, out, "Generic drop boilerplate.")
		assert.NotContains(t, out, "Maker:")
	})

	t.Run("capstone preserves curated lore and renders Maker row", func(t *testing.T) {
		spec := items.ItemSpec{
			ItemId:      10999,
			Name:        "Blackrazor",
			NameSimple:  "blade",
			Description: "A blade darker than a starless pit.",
			Type:        items.Weapon,
			Subtype:     items.Slashing,
			Value:       2500,
		}
		itm := items.Item{
			ItemId:    10999,
			MakerName: "Sera",
			Spec:      &spec,
			CraftedData: &items.CraftedMeta{
				CraftStage: "capstone",
				Inputs: []items.CraftInputRecord{
					{ItemId: 40001, Name: "Fine Adamantium Ingot", Quality: items.QualityFine},
				},
			},
		}

		out, err := templates.Process("descriptions/identify", identifyDetails{
			Item:     &itm,
			ItemSpec: &spec,
		}, 0)
		require.NoError(t, err)
		assert.Contains(t, out, "A blade darker than a starless pit.")
		assert.Contains(t, out, "Maker:")
		assert.Contains(t, out, "Sera")
		assert.NotContains(t, out, "Adamantium")
	})

	t.Run("legacy item with maker renders template description and Maker row", func(t *testing.T) {
		spec := items.ItemSpec{
			ItemId:      10011,
			Name:        "Iron Shortsword",
			NameSimple:  "shortsword",
			Description: "A sturdy iron shortsword.",
			Type:        items.Weapon,
			Subtype:     items.Slashing,
			Value:       80,
		}
		itm := items.Item{
			ItemId:    10011,
			MakerName: "Meirok",
			Spec:      &spec,
		}

		out, err := templates.Process("descriptions/identify", identifyDetails{
			Item:     &itm,
			ItemSpec: &spec,
		}, 0)
		require.NoError(t, err)
		assert.Contains(t, out, "A sturdy iron shortsword.")
		assert.Contains(t, out, "Maker:")
		assert.Contains(t, out, "Meirok")
	})

	t.Run("uncrafted item without maker omits Maker row", func(t *testing.T) {
		spec := items.ItemSpec{
			ItemId:      10012,
			Name:        "Rusty Dagger",
			NameSimple:  "dagger",
			Description: "A dull rusty dagger.",
			Type:        items.Weapon,
			Subtype:     items.Stabbing,
			Value:       15,
		}
		itm := items.Item{
			ItemId: 10012,
			Spec:   &spec,
		}

		out, err := templates.Process("descriptions/identify", identifyDetails{
			Item:     &itm,
			ItemSpec: &spec,
		}, 0)
		require.NoError(t, err)
		assert.Contains(t, out, "A dull rusty dagger.")
		assert.NotContains(t, out, "Maker:")
	})
}
