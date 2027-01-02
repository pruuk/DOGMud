package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	craftMenuIronIngotId   = 99601
	craftMenuMithrilId     = 99602
	craftMenuAdamantiumId  = 99603
	craftMenuOutputId      = 99604
	craftMenuSwordId       = 99605
	craftMenuReagentAId    = 99606
	craftMenuReagentBId    = 99607
	craftMenuRecipeLegacy  = "ce6b-test-legacy-bar"
	craftMenuRecipeMatCat  = "ce6b-test-blade"
	craftMenuRecipeTwoUnit = "ce6b-test-twin-blade"
	craftMenuRecipeEnchant = "ce6b-test-enchant"
)

func seedCraftMenuFixture(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())

	itemMap := map[int]*items.ItemSpec{
		craftMenuIronIngotId: {
			ItemId:             craftMenuIronIngotId,
			Name:               "iron ingot",
			NameSimple:         "iron ingot",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "iron-ingot",
			MaterialCategories: []string{"refined_metal"},
			MaterialTier:       1,
			Value:              20,
			Weight:             2,
		},
		craftMenuMithrilId: {
			ItemId:             craftMenuMithrilId,
			Name:               "mithril ingot",
			NameSimple:         "mithril ingot",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "mithril-ingot",
			MaterialCategories: []string{"refined_metal"},
			MaterialTier:       4,
			Value:              200,
			Weight:             2,
		},
		craftMenuAdamantiumId: {
			ItemId:             craftMenuAdamantiumId,
			Name:               "adamantium ingot",
			NameSimple:         "adamantium ingot",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "adamantium-ingot",
			MaterialCategories: []string{"refined_metal"},
			MaterialTier:       5,
			Value:              500,
			Weight:             2,
		},
		craftMenuOutputId: {
			ItemId:      craftMenuOutputId,
			Name:        "test blade",
			NameSimple:  "test blade",
			Type:        items.Object,
			IsComponent: true,
			Value:       100,
			Weight:      3,
		},
		craftMenuSwordId: {
			ItemId:     craftMenuSwordId,
			Name:       "iron sword",
			NameSimple: "sword",
			Type:       items.Weapon,
			Subtype:    items.Slashing,
			Value:      50,
			Weight:     5,
		},
		craftMenuReagentAId: {
			ItemId:             craftMenuReagentAId,
			Name:               "ember dust",
			NameSimple:         "ember dust",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "ember-dust",
			MaterialCategories: []string{"reagent"},
			MaterialTier:       1,
			Value:              15,
			Weight:             1,
		},
		craftMenuReagentBId: {
			ItemId:             craftMenuReagentBId,
			Name:               "sunfire dust",
			NameSimple:         "sunfire dust",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "sunfire-dust",
			MaterialCategories: []string{"reagent"},
			MaterialTier:       3,
			Value:              90,
			Weight:             1,
		},
	}
	t.Cleanup(items.SeedItemsForTest(itemMap))

	recipes := []*crafting.RecipeSpec{
		{
			RecipeId:     craftMenuRecipeLegacy,
			Name:         "Legacy Iron Bar",
			Skill:        "smithing",
			SkillMinimum: 1,
			Station:      "forge",
			TimeRounds:   2,
			Ingredients:  []crafting.RecipeIngredient{{ItemTag: "iron-ingot", Quantity: 1}},
			Output:       crafting.RecipeOutput{ItemId: craftMenuOutputId, Quantity: 1},
		},
		{
			RecipeId:     craftMenuRecipeMatCat,
			Name:         "Forged Dagger Blade",
			Skill:        "smithing",
			SkillMinimum: 1,
			Station:      "forge",
			TimeRounds:   2,
			Ingredients:  []crafting.RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 1}},
			Output:       crafting.RecipeOutput{ItemId: craftMenuOutputId, Quantity: 1},
		},
		{
			RecipeId:     craftMenuRecipeTwoUnit,
			Name:         "Twin Metal Blade",
			Skill:        "smithing",
			SkillMinimum: 1,
			Station:      "forge",
			TimeRounds:   2,
			Ingredients:  []crafting.RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 2}},
			Output:       crafting.RecipeOutput{ItemId: craftMenuOutputId, Quantity: 1},
		},
		{
			RecipeId:     craftMenuRecipeEnchant,
			Name:         "Flame Edge",
			Skill:        "enchanting",
			SkillMinimum: 1,
			Station:      "forge",
			TimeRounds:   2,
			EnchantType:  "fire",
			TargetType:   "weapon",
			Ingredients:  []crafting.RecipeIngredient{{MaterialCategory: "reagent", Quantity: 1}},
			Output:       crafting.RecipeOutput{ItemId: craftMenuOutputId, Quantity: 1},
		},
	}
	for _, r := range recipes {
		crafting.RegisterRecipeForTest(r)
		id := r.RecipeId
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(id) })
	}

	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	room.Lamp = rooms.LampPtr(90)
	origStation := room.Station
	room.Station = "forge"
	t.Cleanup(func() { room.Station = origStation })

	user.ClearPrompt()
	t.Cleanup(user.ClearPrompt)

	user.Character.Activity = activity.NewMachine()
	user.Character.Items = nil
	user.Character.ComponentItems = nil
	user.ItemStorage = users.Storage{}
	user.Character.SetSkill("smithing", 10)
	user.Character.SetSkill(string(skills.Enchanting), 10)
	origKnown := user.Character.KnownRecipes
	t.Cleanup(func() { user.Character.KnownRecipes = origKnown })
	user.Character.KnownRecipes = map[string]int{
		craftMenuRecipeLegacy:  1,
		craftMenuRecipeMatCat:  1,
		craftMenuRecipeTwoUnit: 1,
		craftMenuRecipeEnchant: 1,
	}
	events.DrainQueuedMessagesForTest(user.UserId)
	return user, room
}

func makeTestItem(itemId int, q items.MaterialQuality) items.Item {
	it := items.New(itemId)
	it.UUID = items.NewItemUUID()
	it.MaterialQuality = q
	return it
}

func TestCraftMenu_PureItemTagSingleOptionSkipsPrompt(t *testing.T) {
	user, room := seedCraftMenuFixture(t)
	user.Character.ComponentItems = []items.Item{makeTestItem(craftMenuIronIngotId, items.QualityStandard)}

	_, err := Craft("Legacy Iron Bar", user, room, 0)
	require.NoError(t, err)
	assert.Nil(t, user.GetPrompt(), "unambiguous pure ItemTag craft must skip prompt completely")
	assert.True(t, user.Character.IsCrafting(), "craft must start immediately")
	out := drainSentText(user.UserId)
	assert.Contains(t, out, "You begin crafting Legacy Iron Bar")
}

func TestCraftMenu_SingleOptionMaterialCategoryShowsConfirm(t *testing.T) {
	t.Run("cancel leaves storage untouched", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		adam := makeTestItem(craftMenuAdamantiumId, items.QualityStandard)
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{{Item: adam, Count: 1}}}
		run := func() { _, _ = Craft("Forged Dagger Blade", user, room, 0) }

		out := drive(t, user, run)
		require.NotNil(t, user.GetPrompt(), "single-option MaterialCategory craft must still ask for confirmation")
		assert.Contains(t, out, "Craft Forged Dagger Blade using")
		assert.Contains(t, out, "Adamantium Ingot")
		assert.Contains(t, out, "[storage]")
		assert.Equal(t, 1, user.ItemStorage.SlotCount(), "nothing pulled before confirm")

		out = drive(t, user, run, "2")
		assert.Nil(t, user.GetPrompt())
		assert.Contains(t, out, "Crafting cancelled.")
		assert.False(t, user.Character.IsCrafting())
		assert.Equal(t, 1, user.ItemStorage.SlotCount(), "cancel must leave storage untouched")
	})

	t.Run("confirm pulls from storage and starts craft", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		adam := makeTestItem(craftMenuAdamantiumId, items.QualityStandard)
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{{Item: adam, Count: 1}}}
		run := func() { _, _ = Craft("Forged Dagger Blade", user, room, 0) }

		drive(t, user, run)
		require.NotNil(t, user.GetPrompt())

		out := drive(t, user, run, "1")
		assert.Nil(t, user.GetPrompt())
		assert.Equal(t, 0, user.ItemStorage.SlotCount(), "confirmed craft pulls Adamantium from storage")
		assert.True(t, user.Character.IsCrafting())
		assert.Contains(t, out, "You begin crafting Forged Dagger Blade")

		cd, ok := user.Character.Activity.CraftingData()
		require.True(t, ok)
		require.Len(t, cd.SelectedMaterials, 1)
		assert.Equal(t, craftMenuAdamantiumId, cd.SelectedMaterials[0].ItemId)
	})
}

func TestCraftMenu_MultiOptionSelectionAndTouchscreenRoundTrip(t *testing.T) {
	user, room := seedCraftMenuFixture(t)
	iron := makeTestItem(craftMenuIronIngotId, items.QualityStandard)
	fineMithril := makeTestItem(craftMenuMithrilId, items.QualityFine)
	user.Character.ComponentItems = []items.Item{iron}
	user.ItemStorage = users.Storage{Slots: []users.StorageSlot{{Item: fineMithril, Count: 2}}}

	// 1. Touchscreen Interact -> Craft -> Forged Dagger Blade
	top := buttons.BuildTop(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
	var interactBtn buttons.Button
	for _, b := range top.Top {
		if b.Label == "Interact" {
			interactBtn = b
			break
		}
	}
	require.NotEmpty(t, interactBtn.Id, "Interact button must exist on top deck")

	openInteract := buttons.Open(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}, interactBtn.Id, 1, false)
	require.False(t, openInteract.Reset, "Interact opens a level")
	var craftBtn buttons.Button
	for _, b := range openInteract.Level.Items {
		if b.Label == "Craft" {
			craftBtn = b
			break
		}
	}
	require.NotEmpty(t, craftBtn.Id, "Craft button must exist in Interact level")

	openCraft := buttons.Open(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}, craftBtn.Id, 2, false)
	require.False(t, openCraft.Reset, "Craft opens recipe list")
	var recipeBtn buttons.Button
	for _, b := range openCraft.Level.Items {
		if strings.Contains(b.Aria, "Forged Dagger Blade") || strings.Contains(b.Label, "Forged") {
			recipeBtn = b
			break
		}
	}
	require.NotEmpty(t, recipeBtn.Id, "Forged Dagger Blade button must exist in Craft level")

	res := buttons.Press(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}, recipeBtn.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "craft Forged Dagger Blade", res.Line)

	// Execute the command the touch deck produced.
	_, err := Craft(strings.TrimPrefix(res.Line, "craft "), user, room, 0)
	require.NoError(t, err)
	require.NotNil(t, user.GetPrompt(), "multi-option craft must open material menu prompt")

	// 2. Deck enters StatePrompt with numbered options and pinned Cancel word button.
	promptTop := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePrompt, promptTop.State)

	opt1 := choiceIn(t, promptTop, 1)
	opt2 := choiceIn(t, promptTop, 2)
	cancelBtn := choiceLabelled(t, promptTop, "Cancel")
	assert.Equal(t, "1", opt1.Label)
	assert.Equal(t, "2", opt2.Label)
	assert.Contains(t, opt1.Aria, "Iron Ingot")
	assert.Contains(t, opt1.Aria, "[carried]")
	assert.Contains(t, opt2.Aria, "Fine Mithril Ingot")
	assert.Contains(t, opt2.Aria, "x2")
	assert.Contains(t, opt2.Aria, "[storage]")
	assert.True(t, cancelBtn.Pin, "Cancel must be pinned (Leave: \"Cancel\") on the touch deck")

	// 3. Tap option 2 (Fine Mithril Ingot from storage).
	line, ok := pressChoice(user, opt2.Id)
	require.True(t, ok)
	require.Equal(t, "prompt", routedBy(user, line))
	_, err = Craft("Forged Dagger Blade", user, room, 0)
	require.NoError(t, err)

	// 4. Deck transitions to AskConfirm in StatePrompt.
	confirmTop := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePrompt, confirmTop.State)
	yesBtn := choiceIn(t, confirmTop, 1)
	assert.Contains(t, yesBtn.Aria, "Yes, craft it")

	// 5. Tap confirm -> pulls ONLY Fine Mithril Ingot, starts craft, records LastCraft.
	line, ok = pressChoice(user, yesBtn.Id)
	require.True(t, ok)
	require.Equal(t, "prompt", routedBy(user, line))
	_, err = Craft("Forged Dagger Blade", user, room, 0)
	require.NoError(t, err)

	assert.Nil(t, user.GetPrompt())
	assert.True(t, user.Character.IsCrafting())
	assert.Equal(t, 1, user.ItemStorage.SlotCount(), "exactly 1 Fine Mithril Ingot remains in storage")
	assert.Equal(t, 1, user.ItemStorage.Slots[0].Count)

	cd, ok := user.Character.Activity.CraftingData()
	require.True(t, ok)
	require.Len(t, cd.SelectedMaterials, 1)
	assert.Equal(t, craftMenuMithrilId, cd.SelectedMaterials[0].ItemId)
	assert.Equal(t, "fine", cd.SelectedMaterials[0].MaterialQuality)

	lastId, ok := buttons.LastCraftOf(user.UserId, room.Station)
	assert.True(t, ok, "SetLastCraft must record the started recipe")
	assert.Equal(t, craftMenuRecipeMatCat, lastId)
}

func TestCraftMenu_MultiUnitPromptingAndCancel(t *testing.T) {
	t.Run("deliberate mix Mithril + Iron with (1 of 2) and (2 of 2)", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.ComponentItems = []items.Item{
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
		}
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
			{Item: makeTestItem(craftMenuMithrilId, items.QualityStandard), Count: 2},
		}}
		run := func() { _, _ = Craft("Twin Metal Blade", user, room, 0) }

		out := drive(t, user, run)
		assert.Contains(t, out, "(1 of 2)")
		// Pick option 2 (Mithril) for slot 0.
		out = drive(t, user, run, "2")
		assert.Contains(t, out, "(2 of 2)")
		// Pick option 1 (Iron) for slot 1.
		out = drive(t, user, run, "1")
		assert.Contains(t, out, "Craft Twin Metal Blade using")
		assert.Contains(t, out, "Mithril Ingot")
		assert.Contains(t, out, "Iron Ingot")
		// Confirm.
		drive(t, user, run, "1")
		assert.True(t, user.Character.IsCrafting())
		cd, ok := user.Character.Activity.CraftingData()
		require.True(t, ok)
		require.Len(t, cd.SelectedMaterials, 2)
		assert.Equal(t, craftMenuMithrilId, cd.SelectedMaterials[0].ItemId)
		assert.Equal(t, craftMenuIronIngotId, cd.SelectedMaterials[1].ItemId)
	})

	t.Run("auto-skips unit 2 when only 1 option remains", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.ComponentItems = []items.Item{
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
		}
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
			{Item: makeTestItem(craftMenuMithrilId, items.QualityStandard), Count: 1},
		}}
		run := func() { _, _ = Craft("Twin Metal Blade", user, room, 0) }

		out := drive(t, user, run)
		assert.Contains(t, out, "(1 of 2)")
		// Pick Mithril (only 1 Mithril exists, so unit 2 has only Iron left -> auto-skips straight to confirm!).
		out = drive(t, user, run, "2")
		assert.NotContains(t, out, "(2 of 2)", "unit 2 must auto-skip when only 1 option remains")
		assert.Contains(t, out, "Craft Twin Metal Blade using")
	})

	t.Run("cancel via cancel, Enter, and confirm no leaves storage intact", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			answers []string
		}{
			{"typed cancel at AskMenu", []string{"cancel"}},
			{"Enter default at AskMenu", []string{""}},
			{"no at AskConfirm", []string{"1", "1", "no"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				user, room := seedCraftMenuFixture(t)
				user.Character.ComponentItems = []items.Item{
					makeTestItem(craftMenuIronIngotId, items.QualityStandard),
					makeTestItem(craftMenuIronIngotId, items.QualityStandard),
				}
				user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
					{Item: makeTestItem(craftMenuMithrilId, items.QualityStandard), Count: 2},
				}}
				run := func() { _, _ = Craft("Twin Metal Blade", user, room, 0) }

				out := drive(t, user, run, tc.answers...)
				assert.Nil(t, user.GetPrompt())
				assert.Contains(t, out, "Crafting cancelled.")
				assert.False(t, user.Character.IsCrafting())
				assert.Equal(t, 1, user.ItemStorage.SlotCount())
				assert.Equal(t, 2, user.ItemStorage.Slots[0].Count)
			})
		}
	})
}

func TestCraftMenu_MidPromptMutationAndEncumbranceAbort(t *testing.T) {
	t.Run("mid-prompt item loss clears prompt cleanly", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.ComponentItems = []items.Item{
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
		}
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
			{Item: makeTestItem(craftMenuMithrilId, items.QualityStandard), Count: 1},
		}}
		run := func() { _, _ = Craft("Forged Dagger Blade", user, room, 0) }

		// Step 1: open menu, pick Mithril (option 2) -> lands on AskConfirm.
		drive(t, user, run, "2")
		require.NotNil(t, user.GetPrompt())

		// Remove Mithril from storage before player confirms!
		user.ItemStorage = users.Storage{}
		events.DrainQueuedMessagesForTest(user.UserId)

		user.RoutePromptInput("1", true)
		run()
		out := drainSentText(user.UserId)
		assert.Nil(t, user.GetPrompt(), "prompt must be cleared on mid-prompt material change")
		assert.Contains(t, out, "Your materials changed; please start crafting again.")
		assert.False(t, user.Character.IsCrafting(), "must NOT silently fall back to Iron")
	})

	t.Run("over-encumbered storage pull aborts cleanly before dispatch", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		mithril := makeTestItem(craftMenuMithrilId, items.QualityStandard)
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{{Item: mithril, Count: 1}}}

		// Make the player unable to carry any weight so storageRemoveQuiet refuses.
		origStrength := user.Character.Stats.Strength.ValueAdj
		user.Character.Stats.Strength.ValueAdj = 0
		t.Cleanup(func() { user.Character.Stats.Strength.ValueAdj = origStrength })
		require.False(t, user.Character.CanCarry(mithril), "fixture: player must not be able to carry mithril")

		run := func() { _, _ = Craft("Forged Dagger Blade", user, room, 0) }
		drive(t, user, run)
		require.NotNil(t, user.GetPrompt())

		out := drive(t, user, run, "1")
		assert.Nil(t, user.GetPrompt())
		assert.Contains(t, out, "too encumbered")
		assert.False(t, user.Character.IsCrafting(), "failed storage pull must abort before InitiateCraftWithChoices")
		assert.Equal(t, 1, user.ItemStorage.SlotCount(), "item stays safely in storage")
	})
}

func TestCraftMenu_NonModalCancelOnOtherCommand(t *testing.T) {
	user, room := seedCraftMenuFixture(t)
	user.Character.ComponentItems = []items.Item{makeTestItem(craftMenuIronIngotId, items.QualityStandard)}
	user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
		{Item: makeTestItem(craftMenuMithrilId, items.QualityStandard), Count: 1},
	}}

	_, err := Craft("Forged Dagger Blade", user, room, 0)
	require.NoError(t, err)
	require.NotNil(t, user.GetPrompt())
	events.DrainQueuedMessagesForTest(user.UserId)

	routeNonAnswer(t, user, "look")
	out := drainSentText(user.UserId)
	assert.Contains(t, out, "You set your crafting plans aside.")
	assert.Equal(t, 1, user.ItemStorage.SlotCount(), "storage untouched on non-modal set-aside")
	assert.False(t, user.Character.IsCrafting())
}

func TestCraftMenu_EnchantingValidatesTargetBeforeMenuAndPropagatesChoices(t *testing.T) {
	t.Run("invalid target refuses before opening menu or pulling storage", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		// No weapon equipped!
		user.Character.Equipment.Weapon = items.Item{}
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
			{Item: makeTestItem(craftMenuReagentAId, items.QualityStandard), Count: 1},
			{Item: makeTestItem(craftMenuReagentBId, items.QualityStandard), Count: 1},
		}}

		_, err := Craft("Flame Edge", user, room, 0)
		require.NoError(t, err)
		assert.Nil(t, user.GetPrompt(), "invalid enchanting target must refuse BEFORE opening material menu")
		assert.Equal(t, 2, user.ItemStorage.SlotCount(), "invalid enchanting target must NOT pull from storage")
		assert.False(t, user.Character.IsCrafting())
	})

	t.Run("valid target opens menu and propagates chosen reagent into CraftingData", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.Equipment.Weapon = makeTestItem(craftMenuSwordId, items.QualityStandard)
		user.Character.ComponentItems = []items.Item{makeTestItem(craftMenuReagentAId, items.QualityStandard)}
		user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
			{Item: makeTestItem(craftMenuReagentBId, items.QualityStandard), Count: 1},
		}}
		run := func() { _, _ = Craft("Flame Edge", user, room, 0) }

		out := drive(t, user, run)
		require.NotNil(t, user.GetPrompt(), "valid enchanting target opens reagent menu")
		assert.Contains(t, out, "Ember Dust")
		assert.Contains(t, out, "Sunfire Dust")

		// Pick option 2 (Sunfire Dust from storage), then confirm.
		drive(t, user, run, "2", "1")
		assert.Nil(t, user.GetPrompt())
		assert.True(t, user.Character.IsCrafting())
		assert.Equal(t, 0, user.ItemStorage.SlotCount(), "chosen Sunfire Dust pulled from storage")

		cd, ok := user.Character.Activity.CraftingData()
		require.True(t, ok)
		require.Len(t, cd.SelectedMaterials, 1)
		assert.Equal(t, craftMenuReagentBId, cd.SelectedMaterials[0].ItemId)
		assert.Equal(t, actions.SelectedMaterialsFromChoices([]crafting.IngredientChoiceKey{{ItemId: craftMenuReagentBId}}), cd.SelectedMaterials)
	})
}

func TestCraftMenu_CraftedComponentFromStorageRebindsUUIDAndShowsComponentSummary(t *testing.T) {
	const (
		craftedBladeId = 99610
		assemblyRecId  = "ce6b-test-assemble-dagger"
	)

	for _, tc := range []struct {
		name         string
		storageCount int
	}{
		{"single crafted component in storage (Count == 1)", 1},
		{"stacked crafted component in storage (Count == 2, mints fresh UUID)", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user, room := seedCraftMenuFixture(t)

			// Seed a crafted StageComponent item spec and an assembly recipe consuming it.
			t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
				craftedBladeId: {
					ItemId:             craftedBladeId,
					Name:               "forged dagger blade",
					NameSimple:         "dagger blade",
					Type:               items.Object,
					IsComponent:        true,
					ComponentTag:       "forged-dagger-blade",
					MaterialCategories: []string{"comp_blade"},
					MaterialTier:       5,
					Value:              400,
					Weight:             2,
				},
				craftMenuOutputId: {
					ItemId:     craftMenuOutputId,
					Name:       "assembled dagger",
					NameSimple: "dagger",
					Type:       items.Weapon,
					Subtype:    items.Slashing,
					Value:      600,
					Weight:     3,
				},
			}))
			assemblyRecipe := &crafting.RecipeSpec{
				RecipeId:     assemblyRecId,
				Name:         "Assembled Dagger",
				Skill:        "smithing",
				SkillMinimum: 1,
				Station:      "forge",
				TimeRounds:   2,
				Ingredients:  []crafting.RecipeIngredient{{MaterialCategory: "comp_blade", Quantity: 1}},
				Output:       crafting.RecipeOutput{ItemId: craftMenuOutputId, Quantity: 1},
			}
			crafting.RegisterRecipeForTest(assemblyRecipe)
			t.Cleanup(func() { crafting.UnregisterRecipeForTest(assemblyRecId) })
			user.Character.KnownRecipes[assemblyRecId] = 1

			blade := makeTestItem(craftedBladeId, items.QualityStandard)
			blade.MakerName = "Smith"
			blade.CraftedData = &items.CraftedMeta{
				CraftStage: crafting.StageComponent,
				Inputs: []items.CraftInputRecord{
					{ItemId: craftMenuAdamantiumId, Name: "Adamantium Ingot", Quality: items.QualityFine},
				},
			}
			bankedUUID := blade.UUID.String()
			user.ItemStorage = users.Storage{Slots: []users.StorageSlot{{Item: blade, Count: tc.storageCount}}}

			run := func() { _, _ = Craft("Assembled Dagger", user, room, 0) }

			// Step 1: Single-option MaterialCategory craft lands on AskConfirm
			// and MUST display ComponentSummary ("Fine Adamantium") + maker.
			out := drive(t, user, run)
			require.NotNil(t, user.GetPrompt(), "single-option MaterialCategory assembly must show AskConfirm")
			assert.Contains(t, out, "Craft Assembled Dagger using")
			assert.Contains(t, out, "Forged Dagger Blade")
			assert.Contains(t, out, "Fine Adamantium")
			assert.Contains(t, out, "by Smith")
			assert.Contains(t, out, "[storage]")

			// Step 2: Confirm -> pulls from storage, rebinds post-pull UUID,
			// and starts crafting without failing with MissingIngredients.
			out = drive(t, user, run, "1")
			assert.Nil(t, user.GetPrompt())
			assert.NotContains(t, out, "You are missing:", "post-pull UUID rebinding must prevent MissingIngredients")
			assert.Contains(t, out, "You begin crafting Assembled Dagger")
			require.True(t, user.Character.IsCrafting(), "craft must start cleanly after storage pull")

			cd, ok := user.Character.Activity.CraftingData()
			require.True(t, ok)
			require.Len(t, cd.SelectedMaterials, 1)
			assert.Equal(t, craftedBladeId, cd.SelectedMaterials[0].ItemId)
			assert.NotEmpty(t, cd.SelectedMaterials[0].ItemUuid)
			if tc.storageCount > 1 {
				assert.NotEqual(t, bankedUUID, cd.SelectedMaterials[0].ItemUuid,
					"stacked storage pull mints a fresh UUID that must be rebound into SelectedMaterials")
			}
			// Verify the rebound UUID actually matches the carried item now on the character.
			reboundChoices := actions.ChoicesFromSelectedMaterials(cd.SelectedMaterials)
			hasOk, missing := crafting.HasIngredientsWithChoices(user.Character.Items, user.Character.ComponentItems, assemblyRecipe, reboundChoices)
			assert.True(t, hasOk, "rebound choices must match the pulled carried item (missing=%q)", missing)
		})
	}
}

func TestCraftMenu_NonEnchantingTrailingWordsAndAmbiguity(t *testing.T) {
	t.Run("non-enchanting recipe with trailing words refuses with RecipeNotFound", func(t *testing.T) {
		for _, input := range []string{
			"Legacy Iron Bar with mithril",
			"Legacy Iron Bar mold",
		} {
			t.Run(input, func(t *testing.T) {
				user, room := seedCraftMenuFixture(t)
				user.ItemStorage = users.Storage{Slots: []users.StorageSlot{
					{Item: makeTestItem(craftMenuIronIngotId, items.QualityStandard), Count: 1},
				}}

				_, err := Craft(input, user, room, 0)
				require.NoError(t, err)
				out := drainSentText(user.UserId)
				assert.Contains(t, out, "No recipe matches")
				assert.Nil(t, user.GetPrompt())
				assert.False(t, user.Character.IsCrafting(), "trailing words must NOT silently craft the prefix recipe")
				assert.Equal(t, 1, user.ItemStorage.SlotCount(), "storage must NOT be pulled on RecipeNotFound")
			})
		}
	})

	t.Run("ambiguous known recipes return ambiguity refusal", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.ComponentItems = []items.Item{
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
		}

		// User knows both "Forged Dagger Blade" and "Twin Metal Blade".
		_, err := Craft("blade", user, room, 0)
		require.NoError(t, err)
		out := drainSentText(user.UserId)
		assert.Contains(t, out, "more than one recipe")
		assert.Nil(t, user.GetPrompt())
		assert.False(t, user.Character.IsCrafting())
	})

	t.Run("ambiguous prefix with trailing words returns RecipeNotFound", func(t *testing.T) {
		user, room := seedCraftMenuFixture(t)
		user.Character.ComponentItems = []items.Item{
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
			makeTestItem(craftMenuIronIngotId, items.QualityStandard),
		}

		_, err := Craft("blade extra", user, room, 0)
		require.NoError(t, err)
		out := drainSentText(user.UserId)
		assert.Contains(t, out, "No recipe matches")
		assert.Nil(t, user.GetPrompt())
		assert.False(t, user.Character.IsCrafting())
	})
}
