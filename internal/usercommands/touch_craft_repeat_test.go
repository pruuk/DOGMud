package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// craftRecipes registers forge recipes Test Bar and Test Nail, a loom
// recipe Test Cloth and a forge enchant Test Glow, and has user know all
// four; everything is put back at cleanup.
func craftRecipes(t *testing.T, user *users.UserRecord) {
	t.Helper()
	ore := []crafting.RecipeIngredient{{ItemTag: "ore", Quantity: 1}}
	out := crafting.RecipeOutput{ItemId: 10001, Quantity: 1}
	for _, r := range []*crafting.RecipeSpec{
		{RecipeId: "t-bar", Name: "Test Bar", Skill: "smithing", Station: "forge", Ingredients: ore, Output: out},
		{RecipeId: "t-nail", Name: "Test Nail", Skill: "smithing", Station: "forge", Ingredients: ore, Output: out},
		{RecipeId: "t-cloth", Name: "Test Cloth", Skill: "tailoring", Station: "loom", Ingredients: ore, Output: out},
		{RecipeId: "t-glow", Name: "Test Glow", Skill: "smithing", Station: "forge", Ingredients: ore, Output: out,
			EnchantType: "fire", TargetType: "weapon"},
	} {
		crafting.RegisterRecipeForTest(r)
		id := r.RecipeId
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(id) })
	}
	require.True(t, crafting.IsEnchantingRecipe(crafting.GetRecipe("t-glow")), "premise: an enchant")
	orig := user.Character.KnownRecipes
	t.Cleanup(func() { user.Character.KnownRecipes = orig })
	user.Character.KnownRecipes = map[string]int{"t-bar": 1, "t-nail": 1, "t-cloth": 1, "t-glow": 1}
}

// B17, M7: with no craft recorded here Craft's tap opens the recipes and
// has no long mark; after a craft started at this forge its tap repeats it
// with that recipe's line, dim rule and press-time check, and its long
// press opens the recipes.
func TestInteract_CraftRepeatsTheLastCraftHere(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	craftRecipes(t, user)
	room.Station = "forge"
	t.Cleanup(func() { room.Station = "" })

	craft := interactItems(t, user, room)["craft"]
	require.True(t, craft.Opens, "no record: the tap opens the recipes")
	require.Equal(t, "craft", craft.Sub)
	require.Equal(t, "", craft.LongSub)

	buttons.SetLastCraft(user.UserId, "forge", "t-nail")
	craft = interactItems(t, user, room)["craft"]
	recipe := interactItems(t, user, room, "craft")["t-nail"]
	require.False(t, craft.Opens, "the tap repeats")
	require.Equal(t, "craft Test Nail", craft.Line, "exactly the recipe's own line")
	require.Equal(t, recipe.Line, craft.Line)
	require.Equal(t, "Craft", craft.Label)
	require.Equal(t, recipe.Aria, craft.Aria)
	require.True(t, craft.Dim, "no ore: dim, as the recipe is")
	require.Equal(t, "craft", craft.LongSub, "the long press opens the recipes")
	require.NotNil(t, craft.Holds)
	require.True(t, craft.Holds(interactCtx(user, room)))
	require.Contains(t, interactItems(t, user, room, "craft"), "t-bar", "the long level is the recipes")

	delete(user.Character.KnownRecipes, "t-nail")
	require.False(t, craft.Holds(interactCtx(user, room)), "forgotten since the build: stale")
	require.True(t, interactItems(t, user, room)["craft"].Opens, "forgotten: the tap opens the recipes")
}

// M7: the record is per station. At the loom, with the forge's craft
// recorded, the tap opens; a record at the loom of a recipe the loom locks
// opens too; an enchant (never recorded, but checked) never repeats.
func TestInteract_CraftRepeatsOnlyWhatThisStationMakes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	craftRecipes(t, user)
	t.Cleanup(func() { room.Station = "" })

	buttons.SetLastCraft(user.UserId, "forge", "t-bar")
	room.Station = "loom"
	require.True(t, interactItems(t, user, room)["craft"].Opens, "another station: the tap opens")

	buttons.SetLastCraft(user.UserId, "loom", "t-bar")
	require.Contains(t, interactItems(t, user, room, "craft"), "t-bar", "generic stations: any station crafts forge recipes")
	require.Equal(t, "craft Test Bar", interactItems(t, user, room)["craft"].Line, "generic stations: forge recipe repeats at loom")

	buttons.SetLastCraft(user.UserId, "loom", "t-cloth")
	require.Equal(t, "craft Test Cloth", interactItems(t, user, room)["craft"].Line, "the loom's own craft repeats")

	room.Station = "forge"
	buttons.SetLastCraft(user.UserId, "forge", "t-glow")
	require.Contains(t, interactItems(t, user, room, "craft"), "t-glow", "premise: the enchant is listed here")
	require.True(t, interactItems(t, user, room)["craft"].Opens, "an enchant never repeats")
}

// D30: a screen reader has no long press, so the framework folds Craft's
// long press into its tap: Craft opens a level whose first item is the
// repeat, then the recipes.
func TestInteract_CraftRepeatFoldsForAScreenReader(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	craftRecipes(t, user)
	room.Station = "forge"
	t.Cleanup(func() { room.Station = "" })
	buttons.SetLastCraft(user.UserId, "forge", "t-nail")

	ctx := interactCtx(user, room)
	ctx.ScreenReader = true
	var folded []string
	craftOpens := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root != buttons.RoleInteract || v.Item == nil {
			return
		}
		if len(v.Path) == 0 && v.Button.Label == "Craft" {
			craftOpens = v.Button.Opens
		}
		if len(v.Path) == 1 && v.Path[0] == "fold:craft" {
			folded = append(folded, v.Item.Line)
		}
	})
	require.True(t, craftOpens, "folded: Craft's tap opens")
	require.NotEmpty(t, folded)
	require.Equal(t, "craft Test Nail", folded[0], "the repeat first")
	require.Contains(t, folded, "craft Test Bar", "then the recipes")
}
