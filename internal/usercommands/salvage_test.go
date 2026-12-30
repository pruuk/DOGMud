package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSalvageableSourceFor_ComponentBagGate verifies that salvageableSourceFor
// admits InComponentBag ONLY for staged crafted items (IsSalvageableCraftedItem)
// and rejects plain raw materials in ComponentItems even when they happen to
// have a legacy recipe output or SalvageReturns.
func TestSalvageableSourceFor_ComponentBagGate(t *testing.T) {
	const (
		bladeId    = 94801
		rawMatId   = 94802
		legacyId   = 94803
		recipeName = "test_salvage_bag_gate_legacy"
	)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		bladeId: {
			ItemId:      bladeId,
			Name:        "Iron Blade",
			IsComponent: true,
			Value:       40,
		},
		rawMatId: {
			ItemId:         rawMatId,
			Name:           "Iron Ore",
			IsComponent:    true,
			Value:          10,
			SalvageReturns: []items.SalvageReturn{{ItemTag: "scrap", Quantity: 1}},
		},
		legacyId: {
			ItemId:      legacyId,
			Name:        "Refined Bar",
			IsComponent: true,
			Value:       15,
		},
	}))
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:    recipeName,
		Name:        "Refined Bar",
		Output:      crafting.RecipeOutput{ItemId: legacyId},
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "iron-ore", Quantity: 1}},
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recipeName) })

	craftedComp := items.New(bladeId)
	craftedComp.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageComponent,
		Inputs:     []items.CraftInputRecord{{ItemId: rawMatId, Name: "Iron Ore", Quantity: 1}},
	}
	plainWithReturns := items.New(rawMatId)
	plainWithLegacyRecipe := items.New(legacyId)

	assert.True(t, salvageableSourceFor(characters.InBackpack, plainWithReturns), "backpack items are salvageable by source")
	assert.True(t, salvageableSourceFor(characters.InBandolier, plainWithReturns), "bandolier items are salvageable by source")
	assert.False(t, salvageableSourceFor("wielded", craftedComp), "worn/wielded items must be removed first")

	assert.True(t, salvageableSourceFor(characters.InComponentBag, craftedComp),
		"crafted component in ComponentItems must be allowed")
	assert.False(t, salvageableSourceFor(characters.InComponentBag, plainWithReturns),
		"plain raw material in ComponentItems with SalvageReturns must be rejected")
	assert.False(t, salvageableSourceFor(characters.InComponentBag, plainWithLegacyRecipe),
		"plain raw material in ComponentItems with legacy recipe must be rejected")
}

// TestSalvage_CraftedComponentInComponentBag verifies that `salvage <component>`
// (including diku numbering `2.blade`) finds a crafted component in
// ComponentItems and computes salvage rounds from crafting.SalvageTotalGoldValue.
func TestSalvage_CraftedComponentInComponentBag(t *testing.T) {
	const (
		bladeId = 94811
		ingotId = 94812
	)
	user, room := questGearHolder(t, items.Item{})
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		bladeId: {
			ItemId:      bladeId,
			Name:        "Iron Blade",
			NameSimple:  "blade",
			IsComponent: true,
			Value:       35,
		},
		ingotId: {
			ItemId:      ingotId,
			Name:        "Iron Ingot",
			IsComponent: true,
			Value:       10,
		},
	}))

	first := items.New(bladeId)
	first.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageComponent,
		Inputs:     []items.CraftInputRecord{{ItemId: ingotId, Name: "Iron Ingot", Quantity: 1}},
	}
	second := items.New(bladeId)
	second.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageComponent,
		Inputs:     []items.CraftInputRecord{{ItemId: ingotId, Name: "Iron Ingot", Quantity: 1}},
	}
	user.Character.ComponentItems = []items.Item{first, second}
	user.Character.Activity = activity.NewMachine()
	sentTo(user)

	_, err := Salvage("2.blade", user, room, 0)
	require.NoError(t, err)
	out := sentTo(user)
	assert.Contains(t, out, "You begin carefully disassembling")

	data, ok := user.Character.Activity.SalvagingData()
	require.True(t, ok, "salvage activity should have started")
	assert.Equal(t, second.UUID.String(), data.ItemUuid, "2.blade should select the second crafted component")

	bal := configs.GetBalanceConfig()
	wantRounds := crafting.CalcSalvageRounds(
		crafting.SalvageTotalGoldValue(second, false),
		int(bal.SalvageGoldPerRound),
		int(bal.SalvageMaxRounds),
	)
	assert.Equal(t, wantRounds, data.RoundsTotal, "rounds should come from SalvageTotalGoldValue")
}

// TestSalvage_RefusesPlainComponentBagMaterialAndDropLoot verifies that plain
// raw materials in ComponentItems (even with SalvageReturns) and non-crafted
// drop loot in the backpack are refused.
func TestSalvage_RefusesPlainComponentBagMaterialAndDropLoot(t *testing.T) {
	const (
		rawMatId   = 94821
		dropLootId = 94822
	)
	user, room := questGearHolder(t, items.Item{})
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		rawMatId: {
			ItemId:         rawMatId,
			Name:           "Iron Ore",
			NameSimple:     "ore",
			IsComponent:    true,
			Value:          10,
			SalvageReturns: []items.SalvageReturn{{ItemTag: "scrap", Quantity: 1}},
		},
		dropLootId: {
			ItemId:     dropLootId,
			Name:       "Rusty Relic",
			NameSimple: "relic",
			Type:       items.Object,
			Value:      25,
		},
	}))

	user.Character.ComponentItems = []items.Item{items.New(rawMatId)}
	user.Character.Items = []items.Item{items.New(dropLootId)}
	user.Character.Activity = activity.NewMachine()

	t.Run("plain raw material in component bag is not matched", func(t *testing.T) {
		sentTo(user)
		_, err := Salvage("ore", user, room, 0)
		require.NoError(t, err)
		out := sentTo(user)
		assert.Contains(t, out, "aren't carrying that")
		assert.True(t, user.Character.IsFree())
	})

	t.Run("non-crafted drop loot in backpack is refused", func(t *testing.T) {
		sentTo(user)
		_, err := Salvage("relic", user, room, 0)
		require.NoError(t, err)
		out := sentTo(user)
		assert.Contains(t, out, "can't find anything useful to salvage")
		assert.True(t, user.Character.IsFree())
	})
}

// TestTouchHeld_SalvageParityForComponentBag verifies that the touch-deck Items
// panel offers Salvage for crafted components in ComponentItems (and salvagesPile
// holds), while hiding Salvage for plain raw materials in ComponentItems (even
// with SalvageReturns) and non-crafted drop loot in the backpack.
func TestTouchHeld_SalvageParityForComponentBag(t *testing.T) {
	const (
		bladeId    = 94831
		rawMatId   = 94832
		dropLootId = 94833
	)
	user, room, put := heldScene(t)
	for _, s := range []*items.ItemSpec{
		{
			ItemId:      bladeId,
			Name:        "Crafted Blade",
			NameSimple:  "blade",
			IsComponent: true,
			Value:       40,
		},
		{
			ItemId:         rawMatId,
			Name:           "Plain Ore",
			NameSimple:     "ore",
			IsComponent:    true,
			Value:          10,
			SalvageReturns: []items.SalvageReturn{{ItemTag: "scrap", Quantity: 1}},
		},
		{
			ItemId:     dropLootId,
			Name:       "Drop Relic",
			NameSimple: "relic",
			Type:       items.Object,
			Value:      20,
		},
	} {
		items.RegisterTestItemSpec(s)
	}

	ctx := heldCtx(user, room, buttons.StateFree)

	t.Run("crafted component in component bag offers Salvage and executes", func(t *testing.T) {
		comp := items.New(bladeId)
		comp.CraftedData = &items.CraftedMeta{
			CraftStage: crafting.StageComponent,
			Inputs:     []items.CraftInputRecord{{ItemId: rawMatId, Name: "Plain Ore", Quantity: 1}},
		}
		put(nil, nil, []items.Item{comp}, nil)

		acts := onlyActions(t, ctx)
		assert.Contains(t, heldKeys(acts), "salvage", "crafted component in bag should offer Salvage")

		var salvBtn buttons.Item
		for _, a := range acts {
			if a.Key == "salvage" {
				salvBtn = a
				break
			}
		}
		require.NotNil(t, salvBtn.Holds)
		assert.True(t, salvBtn.Holds(ctx), "salvagesPile press check should hold for crafted component in bag")

		user.Character.Activity = activity.NewMachine()
		_, err := Salvage(salvBtn.Line[len("salvage "):], user, room, 0)
		require.NoError(t, err)
		data, ok := user.Character.Activity.SalvagingData()
		require.True(t, ok, "tapping Salvage button on crafted component in bag should start salvage")
		assert.Equal(t, comp.UUID.String(), data.ItemUuid)
	})

	t.Run("plain raw material in component bag hides Salvage even with SalvageReturns", func(t *testing.T) {
		raw := items.New(rawMatId)
		put(nil, nil, []items.Item{raw}, nil)

		acts := onlyActions(t, ctx)
		assert.NotContains(t, heldKeys(acts), "salvage", "plain raw material in bag must not offer Salvage")
		assert.False(t, salvagesPile(items.ItemHandleSigil+raw.UUID.String())(ctx),
			"salvagesPile must return false for plain raw material in bag")
	})

	t.Run("non-crafted drop loot in backpack hides Salvage", func(t *testing.T) {
		drop := items.New(dropLootId)
		put(nil, nil, nil, []items.Item{drop})

		acts := onlyActions(t, ctx)
		assert.NotContains(t, heldKeys(acts), "salvage", "non-crafted drop loot must not offer Salvage")
	})
}
