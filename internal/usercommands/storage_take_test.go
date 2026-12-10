package usercommands

import (
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// storageRemoveQuiet hands out one unit as its own copy, and puts storage
// back as it was when the player cannot carry it.

const takeTestCompId = 990301

// takeTestUser is test user 1 with empty storage and an empty pack, its
// strength set to str (0 carries nothing with weight), and a registered
// component spec of weight 1 that some recipe makes.
func takeTestUser(t *testing.T, str int) *users.UserRecord {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: takeTestCompId, Name: "test frame", Type: items.Object,
		IsComponent: true, ComponentTag: "take-test-frame", Weight: 1, Value: 10,
	})
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId: "take-test-frame", Name: "test frame", Skill: "tailoring",
		Output: crafting.RecipeOutput{ItemId: takeTestCompId, Quantity: 1},
	})
	crafting.ResetCraftableComponentTagsForTest()
	t.Cleanup(func() {
		crafting.UnregisterRecipeForTest("take-test-frame")
		crafting.ResetCraftableComponentTagsForTest()
	})

	user, _ := getTestUserAndRoom(t)
	origStorage, origItems, origComps := user.ItemStorage, user.Character.Items, user.Character.ComponentItems
	origStrength := user.Character.Stats.Strength.ValueAdj
	t.Cleanup(func() {
		user.ItemStorage = origStorage
		user.Character.Items, user.Character.ComponentItems = origItems, origComps
		user.Character.Stats.Strength.ValueAdj = origStrength
	})
	user.ItemStorage = users.Storage{}
	user.Character.Items, user.Character.ComponentItems = nil, nil
	user.Character.Stats.Strength.ValueAdj = str
	return user
}

// carriedFrames is every test frame the player carries, pack and component
// bag both (StoreItem routes a component to the bag when one is worn).
func carriedFrames(user *users.UserRecord) []items.Item {
	var out []items.Item
	for _, pool := range [][]items.Item{user.Character.Items, user.Character.ComponentItems} {
		for _, itm := range pool {
			if itm.ItemId == takeTestCompId {
				out = append(out, itm)
			}
		}
	}
	return out
}

func TestStorageRemoveQuiet_RefusedLeavesStorageAsItWas(t *testing.T) {
	user := takeTestUser(t, 0)
	frame := items.New(takeTestCompId)
	for range 3 {
		require.True(t, user.ItemStorage.AddItem(frame))
	}
	require.False(t, user.Character.CanCarry(frame), "the fixture must not be able to carry the frame")
	before := user.ItemStorage.GetSlots()
	packBefore := slices.Clone(user.Character.Items)

	assert.False(t, storageRemoveQuiet(user, frame))
	assert.Equal(t, before, user.ItemStorage.GetSlots(), "storage is as it was")
	assert.Equal(t, packBefore, user.Character.Items, "the pack is as it was")
	assert.Empty(t, carriedFrames(user))
}

func TestStorageRemoveQuiet_EachUnitItsOwnId(t *testing.T) {
	user := takeTestUser(t, 1000)
	frame := items.New(takeTestCompId)
	for range 3 {
		require.True(t, user.ItemStorage.AddItem(frame))
	}
	require.Equal(t, 1, user.ItemStorage.SlotCount())

	for range 3 {
		require.True(t, storageRemoveQuiet(user, frame))
	}

	got := carriedFrames(user)
	require.Len(t, got, 3)
	ids := map[string]bool{}
	for _, itm := range got {
		ids[itm.UUID.String()] = true
	}
	assert.Len(t, ids, 3, "each unit taken out has its own id")
	assert.Equal(t, 0, user.ItemStorage.SlotCount(), "the slot is empty")
}

func TestStorageRemoveQuiet_OwnComponentsStayOwn(t *testing.T) {
	user := takeTestUser(t, 1000)
	mine, theirs := items.New(takeTestCompId), items.New(takeTestCompId)
	mine.MakerName = user.Character.Name
	theirs.MakerName = "Someoneelse"
	require.NotEmpty(t, mine.MakerName)
	require.NotEqual(t, mine.MakerName, theirs.MakerName)
	require.True(t, user.ItemStorage.AddItem(mine))
	require.True(t, user.ItemStorage.AddItem(theirs))

	for _, slot := range user.ItemStorage.GetSlots() {
		require.True(t, storageRemoveQuiet(user, slot.Item))
	}
	require.Equal(t, 0, user.ItemStorage.SlotCount())

	var gotMine, gotTheirs []items.Item
	for _, itm := range carriedFrames(user) {
		if itm.MakerName == user.Character.Name {
			gotMine = append(gotMine, itm)
		} else {
			gotTheirs = append(gotTheirs, itm)
		}
	}
	require.Len(t, gotMine, 1, "the player's own copy comes out as theirs")
	require.Len(t, gotTheirs, 1)

	recipe := &crafting.RecipeSpec{
		RecipeId: "take-test-assembly", Name: "test assembly", Skill: "tailoring",
		RequireOwnComponents: true,
		Ingredients:          []crafting.RecipeIngredient{{ItemTag: "take-test-frame", Quantity: 1}},
	}
	ok, _ := crafting.CheckOwnComponents(recipe, gotMine, nil, user.Character.Name)
	assert.True(t, ok, "the player's own component is accepted")
	ok, name := crafting.CheckOwnComponents(recipe, gotTheirs, nil, user.Character.Name)
	assert.False(t, ok, "another maker's component is refused")
	assert.Equal(t, "test frame", name)
}
