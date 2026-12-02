package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/statmods"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test conditions for the healing-potion rule.
const (
	healTickConditionId       = 9801 // health tick, positive
	harmTickConditionId       = 9802 // health tick, negative (a poison)
	convictionTickConditionId = 9803 // conviction tick, positive
	healRecoveryConditionId   = 9804 // healthrecovery +3
	slowRecoveryConditionId   = 9805 // healthrecovery -2
	plainConditionId          = 9806 // no tick, no statmods
)

// seedHealingConditions registers the six test conditions.
func seedHealingConditions(t *testing.T) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		healTickConditionId:       {ConditionId: healTickConditionId, Name: "Test Heal Tick", TickPool: "health", TickPercent: 0.08},
		harmTickConditionId:       {ConditionId: harmTickConditionId, Name: "Test Harm Tick", TickPool: "health", TickPercent: -0.05},
		convictionTickConditionId: {ConditionId: convictionTickConditionId, Name: "Test Conviction Tick", TickPool: "conviction", TickPercent: 0.08},
		healRecoveryConditionId:   {ConditionId: healRecoveryConditionId, Name: "Test Mending", StatMods: statmods.StatMods{"healthrecovery": 3}},
		slowRecoveryConditionId:   {ConditionId: slowRecoveryConditionId, Name: "Test Sapping", StatMods: statmods.StatMods{"healthrecovery": -2}},
		plainConditionId:          {ConditionId: plainConditionId, Name: "Test Plain"},
	}))
}

// testPotion is an item of the given type and subtype applying conditionIds.
func testPotion(id int, typ items.ItemType, sub items.ItemSubType, conditionIds ...int) items.Item {
	return items.Item{ItemId: id, Spec: &items.ItemSpec{
		ItemId: id, Name: "test potion", Type: typ, Subtype: sub, ConditionIds: conditionIds,
	}}
}

// K10: a drinkable potion heals when one of its conditions ticks health up
// or raises health recovery; nothing else counts.
func TestIsHealingPotion(t *testing.T) {
	seedHealingConditions(t)
	cases := []struct {
		name string
		it   items.Item
		want bool
	}{
		{"a health tick", testPotion(9901, items.Potion, items.Drinkable, healTickConditionId), true},
		{"health recovery", testPotion(9902, items.Potion, items.Drinkable, healRecoveryConditionId), true},
		{"a healing condition after a plain one", testPotion(9903, items.Potion, items.Drinkable, plainConditionId, healTickConditionId), true},
		{"a harmful health tick", testPotion(9904, items.Potion, items.Drinkable, harmTickConditionId), false},
		{"a conviction tick", testPotion(9905, items.Potion, items.Drinkable, convictionTickConditionId), false},
		{"slowed health recovery", testPotion(9906, items.Potion, items.Drinkable, slowRecoveryConditionId), false},
		{"no conditions", testPotion(9907, items.Potion, items.Drinkable), false},
		{"a condition that does not exist", testPotion(9908, items.Potion, items.Drinkable, 9899), false},
		{"a thrown flask", testPotion(9909, items.Potion, items.Throwable, healTickConditionId), false},
		{"a cooked drink", testPotion(9910, items.Drink, items.Drinkable, healTickConditionId), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsHealingPotion(tc.it))
		})
	}
}

// K10: the first healing potion in quaff's own search order, the bandolier
// before the backpack, skipping anything that does not heal.
func TestFirstHealingPotion_QuaffsOrder(t *testing.T) {
	seedHealingConditions(t)
	packHealer := testPotion(9921, items.Potion, items.Drinkable, healRecoveryConditionId)
	beltHealer := testPotion(9922, items.Potion, items.Drinkable, healTickConditionId)
	tonic := testPotion(9923, items.Potion, items.Drinkable, convictionTickConditionId)

	char := &characters.Character{
		Items:       []items.Item{tonic, packHealer},
		PotionItems: []items.Item{tonic, beltHealer},
	}
	got, ok := FirstHealingPotion(char)
	require.True(t, ok)
	assert.Equal(t, 9922, got.ItemId, "the bandolier comes first")

	char.PotionItems = []items.Item{tonic}
	got, ok = FirstHealingPotion(char)
	require.True(t, ok)
	assert.Equal(t, 9921, got.ItemId, "then the backpack")

	char.Items = []items.Item{tonic}
	_, ok = FirstHealingPotion(char)
	assert.False(t, ok, "nothing that heals")
}
