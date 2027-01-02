package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
)

func charHasItemId(ch *characters.Character, itemId int) bool {
	for _, it := range ch.Items {
		if it.ItemId == itemId {
			return true
		}
	}
	for _, it := range ch.ComponentItems {
		if it.ItemId == itemId {
			return true
		}
	}
	return false
}

func TestTickUserCrafting_ConsumesSelectedMaterialsAtCompletion(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93601,
		Name:               "Tick Iron Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       1,
		Value:              20,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93602,
		Name:               "Tick Mithril Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       4,
		Value:              250,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      93603,
		Name:        "Tick Forged Blade",
		Type:        items.Object,
		IsComponent: true,
		Value:       150,
	})

	pinStage5Config(t, true, 0.0)
	crafter := craftEndedScene(t)
	room := rooms.LoadRoom(craftEndedRoomId)
	crafter.Character.Stats.Strength.Base = 500
	crafter.Character.Stats.Perception.Base = 500
	crafter.Character.RecalculateStats()
	crafter.Character.Skills[craftEndedSkill] = 60

	const recId = "ce6b-tick-selected-mat"
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:   recId,
		Name:       "Tick Forged Blade",
		Skill:      craftEndedSkill,
		Stage:      crafting.StageComponent,
		TimeRounds: 1,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output:         crafting.RecipeOutput{ItemId: 93603, Quantity: 1},
		SuccessMessage: "You forge the blade.",
		FailureMessage: "The blade fails.",
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

	iron := items.New(93601)
	mithril := items.New(93602)
	mithril.MaterialQuality = items.QualityFine
	crafter.Character.StoreItem(iron)
	crafter.Character.StoreItem(mithril)

	selected := actions.SelectedMaterialsFromChoices([]crafting.IngredientChoiceKey{
		crafting.ChoiceKeyForItem(mithril),
	})
	if err := crafter.Character.Activity.TransitionToCrafting(
		activity.CraftingData{
			RecipeId:          recId,
			RoundsTotal:       1,
			SelectedMaterials: selected,
		},
		state.TransitionReason{Trigger: activity.TriggerCraftBegin},
	); err != nil {
		t.Fatalf("begin craft: %v", err)
	}
	events.DrainQueuedMessagesForTest(craftEndedCrafterId)

	tickUserCrafting(crafter, room)

	if !charHasItemId(crafter.Character, 93603) {
		t.Fatalf("expected multi-round craft to produce output 93603")
	}
	if !charHasItemId(crafter.Character, 93601) {
		t.Fatalf("cheaper Iron Ingot (93601) must remain untouched when Mithril was selected")
	}
	if charHasItemId(crafter.Character, 93602) {
		t.Fatalf("selected Mithril Ingot (93602) must be consumed at completion")
	}
}

func TestTickUserCrafting_AbortsCleanlyWhenSelectedMaterialDroppedMidCraft(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93611,
		Name:               "Drop Iron Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       1,
		Value:              20,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93612,
		Name:               "Drop Mithril Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       4,
		Value:              250,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      93613,
		Name:        "Drop Forged Blade",
		Type:        items.Object,
		IsComponent: true,
		Value:       150,
	})

	pinStage5Config(t, true, 0.0)
	crafter := craftEndedScene(t)
	room := rooms.LoadRoom(craftEndedRoomId)
	crafter.Character.Stats.Strength.Base = 500
	crafter.Character.Stats.Perception.Base = 500
	crafter.Character.RecalculateStats()
	crafter.Character.Skills[craftEndedSkill] = 60

	const recId = "ce6b-tick-dropped-mat"
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:   recId,
		Name:       "Drop Forged Blade",
		Skill:      craftEndedSkill,
		Stage:      crafting.StageComponent,
		TimeRounds: 1,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output:         crafting.RecipeOutput{ItemId: 93613, Quantity: 1},
		SuccessMessage: "You forge the blade.",
		FailureMessage: "The blade fails.",
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

	iron := items.New(93611)
	mithril := items.New(93612)
	crafter.Character.StoreItem(iron)
	crafter.Character.StoreItem(mithril)

	selected := actions.SelectedMaterialsFromChoices([]crafting.IngredientChoiceKey{
		crafting.ChoiceKeyForItem(mithril),
	})
	if err := crafter.Character.Activity.TransitionToCrafting(
		activity.CraftingData{
			RecipeId:          recId,
			RoundsTotal:       1,
			SelectedMaterials: selected,
		},
		state.TransitionReason{Trigger: activity.TriggerCraftBegin},
	); err != nil {
		t.Fatalf("begin craft: %v", err)
	}

	// Drop Mithril mid-craft while keeping cheaper Iron carried.
	crafter.Character.RemoveItem(mithril)
	events.DrainQueuedMessagesForTest(craftEndedCrafterId)

	tickUserCrafting(crafter, room)

	if !crafter.Character.Activity.IsFree() {
		t.Fatalf("expected activity to transition back to Free after missing selected material")
	}
	if charHasItemId(crafter.Character, 93613) {
		t.Fatalf("craft must abort and produce no output when selected material vanished")
	}
	if !charHasItemId(crafter.Character, 93611) {
		t.Fatalf("cheaper Iron Ingot must NOT be silently substituted when selected Mithril was dropped")
	}

	lines := craftEndedPlain(events.DrainQueuedMessagesForTest(craftEndedCrafterId))
	wantMsg := "You no longer have the materials you selected for Drop Forged Blade."
	found := false
	for _, l := range lines {
		if strings.Contains(l, wantMsg) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected message %q, got %v", wantMsg, lines)
	}
}
