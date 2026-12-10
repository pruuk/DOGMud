package crafting

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// For a require_own_components recipe the storage pull skips other crafters'
// components, so it takes the crafter's own or reports what is missing (owner
// 2026-12-10). Before this, the pull counted a stranger's component and
// CheckOwnComponents then refused the craft over the part the pull brought.

const (
	storageOwnSpecId = 777711
	storageCrafter   = "Megalomania"
)

func storageOwnRecipe(t *testing.T, requireOwn bool) *RecipeSpec {
	t.Helper()
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		storageOwnSpecId: {ItemId: storageOwnSpecId, Name: "warded hinge", Type: items.Object, ComponentTag: "warded-hinge", IsComponent: true},
	}))
	// The tag must be some recipe's output to be a crafted component.
	RegisterRecipeForTest(&RecipeSpec{
		RecipeId: "test-craft-warded-hinge",
		Name:     "craft warded hinge (test)",
		Skill:    "blacksmithing",
		Output:   RecipeOutput{ItemId: storageOwnSpecId, Quantity: 1},
	})
	ResetCraftableComponentTagsForTest()
	t.Cleanup(ResetCraftableComponentTagsForTest)
	return &RecipeSpec{
		RecipeId: "test-hinged-assembly", Name: "hinged assembly", Skill: "blacksmithing",
		RequireOwnComponents: requireOwn,
		Ingredients:          []RecipeIngredient{{ItemTag: "warded-hinge", Quantity: 1}},
	}
}

func hingeBy(maker string) items.Item {
	itm := items.New(storageOwnSpecId)
	itm.MakerName = maker
	return itm
}

func TestPlanStoragePull_OwnComponentsPullsTheCraftersOwn(t *testing.T) {
	recipe := storageOwnRecipe(t, true)
	storage := []items.Item{hingeBy("SomeoneElse"), hingeBy(storageCrafter)}

	pull, complete := PlanStoragePull(recipe, nil, nil, storage, storageCrafter)

	require.True(t, complete, "the crafter's own hinge is in storage")
	require.Len(t, pull, 1)
	require.Equal(t, storageCrafter, pull[0].MakerName, "the pull takes the crafter's own, not the stranger's ahead of it")
	ok, name := CheckOwnComponents(recipe, pull, nil, storageCrafter)
	require.True(t, ok, "the pulled part passes the own-components check: offending=%q", name)
}

func TestPlanStoragePull_OwnComponentsOnlyAStrangersReportsIncomplete(t *testing.T) {
	recipe := storageOwnRecipe(t, true)
	storage := []items.Item{hingeBy("SomeoneElse")}

	pull, complete := PlanStoragePull(recipe, nil, nil, storage, storageCrafter)

	require.False(t, complete, "a stranger's hinge does not complete the recipe")
	require.Empty(t, pull)
	ok, missing := HasIngredientsWithStorage(nil, nil, storage, recipe, storageCrafter)
	require.False(t, ok)
	require.Equal(t, "warded-hinge", missing, "the missing part is named")
}

func TestPlanStoragePull_WithoutTheFlagPullsTheFirstMatch(t *testing.T) {
	recipe := storageOwnRecipe(t, false)
	storage := []items.Item{hingeBy("SomeoneElse"), hingeBy(storageCrafter)}

	pull, complete := PlanStoragePull(recipe, nil, nil, storage, storageCrafter)

	require.True(t, complete)
	require.Len(t, pull, 1)
	require.Equal(t, "SomeoneElse", pull[0].MakerName, "a recipe without the flag pulls the first match")
}

func TestPlanStoragePull_OwnComponentsCarriedPartsCountAsBefore(t *testing.T) {
	// Only storage is filtered: a stranger's part carried in the pack still
	// counts toward the plan (CheckOwnComponents refuses it later, as before).
	recipe := storageOwnRecipe(t, true)

	pull, complete := PlanStoragePull(recipe, []items.Item{hingeBy("SomeoneElse")}, nil, nil, storageCrafter)

	require.True(t, complete)
	require.Empty(t, pull)
}
