package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenericStationRefusalCopy verifies that every StationSatisfied caller in
// the craft command surface (normal craft, enchanting, recipeStatus, and
// craftRow) emits generic "crafting station" wording rather than bench-specific
// names, and accepts any non-empty room station.
func TestGenericStationRefusalCopy(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()

	forgeRecipe := &crafting.RecipeSpec{
		RecipeId:       "ce3-test-forge",
		Name:           "CE3 Test Forge Blade",
		Skill:          "blacksmithing",
		SkillMinimum:   0,
		Station:        "forge",
		TimeRounds:     2,
		Ingredients:    []crafting.RecipeIngredient{{ItemTag: "iron-ingot", Quantity: 1}},
		Output:         crafting.RecipeOutput{ItemId: 10001, Quantity: 1},
		SuccessMessage: "You forge a blade.",
		FailureMessage: "You ruin the blade.",
	}
	enchantRecipe := &crafting.RecipeSpec{
		RecipeId:       "ce3-test-enchant",
		Name:           "CE3 Test Keen",
		Skill:          "enchanting",
		SkillMinimum:   0,
		Station:        "enchanting_circle",
		TimeRounds:     3,
		TargetType:     "weapon",
		EnchantType:    "keen",
		Ingredients:    []crafting.RecipeIngredient{{ItemTag: "iron-ingot", Quantity: 1}},
		SuccessMessage: "You enchant the weapon.",
		FailureMessage: "The enchantment fizzles.",
	}
	crafting.RegisterRecipeForTest(forgeRecipe)
	crafting.RegisterRecipeForTest(enchantRecipe)
	t.Cleanup(func() {
		crafting.UnregisterRecipeForTest(forgeRecipe.RecipeId)
		crafting.UnregisterRecipeForTest(enchantRecipe.RecipeId)
	})

	u, noStationRoom := getTestUserAndRoom(t)
	prevKnown := u.Character.KnownRecipes
	prevStation := noStationRoom.Station
	t.Cleanup(func() {
		u.Character.KnownRecipes = prevKnown
		noStationRoom.Station = prevStation
	})
	noStationRoom.Station = ""
	u.Character.KnownRecipes = map[string]int{
		forgeRecipe.RecipeId:   1,
		enchantRecipe.RecipeId: 1,
	}

	ind, reason := recipeStatus(u, noStationRoom, forgeRecipe, 10)
	assert.Equal(t, "X", ind)
	assert.Equal(t, "need crafting station", reason)

	indEnch, reasonEnch := recipeStatus(u, noStationRoom, enchantRecipe, 10)
	assert.Equal(t, "X", indEnch)
	assert.Equal(t, "need crafting station", reasonEnch)

	row := newCraftRow(forgeRecipe, ind, reason)
	assert.Equal(t, actions.GenericStationName, row.station)

	// Normal craft refusal when off-station.
	res := actions.InitiateCraft(&actions.UserActor{User: u, Room: noStationRoom}, forgeRecipe.Name)
	require.True(t, res.WrongStation)
	assert.Equal(t, actions.GenericStationName, res.StationNeeded)

	// Any non-empty room station (e.g. loom) satisfies both forge and enchanting_circle.
	loomRoom := &rooms.Room{RoomId: 77702, Station: "loom"}
	_, statusForge := recipeStatus(u, loomRoom, forgeRecipe, 10)
	assert.NotContains(t, statusForge, "need ")
	_, statusEnch := recipeStatus(u, loomRoom, enchantRecipe, 10)
	assert.NotContains(t, statusEnch, "need ")

	// Enchanting command refusal off-station uses generic "crafting station" wording.
	events.DrainQueuedMessagesForTest(u.UserId)
	_, err := Craft(enchantRecipe.Name, u, noStationRoom, events.CmdNone)
	require.NoError(t, err)
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "")
	assert.Contains(t, out, actions.StationRefusalText("craft"))
	assert.NotContains(t, out, "enchanting circle")

	// Normal craft command refusal off-station uses generic "crafting station" wording.
	events.DrainQueuedMessagesForTest(u.UserId)
	_, err = Craft(forgeRecipe.Name, u, noStationRoom, events.CmdNone)
	require.NoError(t, err)
	outNormal := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "")
	assert.Contains(t, outNormal, actions.StationRefusalText("craft"))
	assert.NotContains(t, outNormal, "forge")
}
