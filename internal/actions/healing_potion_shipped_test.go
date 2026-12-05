package actions

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/stretchr/testify/require"
)

// K10 on the shipped world: exactly these potions heal, by id, so a new or
// changed potion that starts or stops healing is a deliberate change here.
// Loads the world as TestPurgeableConditionIdsOnTheShippedWorld does
// (drink_purge_shipped_test.go): t.Chdir to the repo root, both registries
// swapped for empty seeds and restored after.
func TestIsHealingPotion_OnTheShippedWorld(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller(0) failed")
	}
	t.Chdir(filepath.Join(filepath.Dir(thisFile), "..", ".."))

	mudlog.SetupLogger(nil, `LOW`, ``, false)
	configs.SetConfigForTest(t, configs.GetConfig())
	require.NoError(t, configs.ReloadConfigForTest(t))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{}))
	conditions.LoadDataFiles()
	items.LoadDataFiles()
	require.GreaterOrEqual(t, len(items.GetAllItemSpecs()), 400, "this test is not seeing the shipped world")

	var healing []int
	for _, spec := range items.GetAllItemSpecs() {
		if IsHealingPotion(items.Item{ItemId: spec.ItemId}) {
			healing = append(healing, spec.ItemId)
		}
	}
	slices.Sort(healing)
	require.Equal(t, []int{
		30001, // Small Red Potion: health tick
		30028, // Minor Antidote: health tick
		30036, // Healing Salve: healthrecovery 3
		30039, // Warrior's Brew: healthrecovery 2
		30040, // Preacher's Tincture: healthrecovery 2
		30042, // Elixir of Renewal: healthrecovery 2
		30065, // Mire Renewal Draught: the Elixir's condition
	}, healing)

	// Potions the rule must refuse are really in the data, so their absence
	// above means something.
	for id, why := range map[int]string{
		30012: "a conviction tick",
		30037: "stamina recovery",
		40109: "health recovery below zero",
	} {
		spec := items.GetItemSpec(id)
		require.NotNil(t, spec, "item %d (%s) is no longer shipped; pick another refusal", id, why)
		require.Equal(t, items.Potion, spec.Type)
		require.Equal(t, items.Drinkable, spec.Subtype)
	}
}
