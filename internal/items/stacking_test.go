package items

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Register a few minimal item specs for stacking tests.
	RegisterTestItemSpec(&ItemSpec{ItemId: 501, Name: "test-component", Type: Object, IsComponent: true, Value: 5})
	RegisterTestItemSpec(&ItemSpec{ItemId: 502, Name: "test-potion", Type: Potion, Value: 20})
	RegisterTestItemSpec(&ItemSpec{ItemId: 503, Name: "test-sword", Type: Weapon, Value: 50})
	RegisterTestItemSpec(&ItemSpec{ItemId: 504, Name: "test-food", Type: Food, Value: 3})
	RegisterTestItemSpec(&ItemSpec{ItemId: 505, Name: "test-grenade", Type: Grenade, Value: 15})
	RegisterTestItemSpec(&ItemSpec{ItemId: 506, Name: "test-ammo", Type: Ammo, Value: 1})
	RegisterTestItemSpec(&ItemSpec{ItemId: 507, Name: "test-botanical", Type: Botanical, Value: 4})
	RegisterTestItemSpec(&ItemSpec{ItemId: 508, Name: "test-drink", Type: Drink, Value: 2})
}

// ─── SameStack ───────────────────────────────────────────────────────────────

func TestSameStack_IdenticalItems(t *testing.T) {
	a := Item{ItemId: 501, Uses: 0}
	b := Item{ItemId: 501, Uses: 0}
	assert.True(t, SameStack(a, b))
}

func TestSameStack_DifferentItemId(t *testing.T) {
	a := Item{ItemId: 501}
	b := Item{ItemId: 502}
	assert.False(t, SameStack(a, b))
}

func TestSameStack_DifferentUses(t *testing.T) {
	a := Item{ItemId: 502, Uses: 3}
	b := Item{ItemId: 502, Uses: 2}
	assert.False(t, SameStack(a, b))
}

func TestSameStack_DifferentEnchantType(t *testing.T) {
	a := Item{ItemId: 501, EnchantType: "fire"}
	b := Item{ItemId: 501, EnchantType: "ice"}
	assert.False(t, SameStack(a, b))
}

func TestSameStack_DifferentEnchantTier(t *testing.T) {
	a := Item{ItemId: 501, EnchantTier: 1}
	b := Item{ItemId: 501, EnchantTier: 2}
	assert.False(t, SameStack(a, b))
}

func TestSameStack_DifferentBottleMultiplier(t *testing.T) {
	a := Item{ItemId: 502, BottleMultiplier: 1.0}
	b := Item{ItemId: 502, BottleMultiplier: 0.5}
	assert.False(t, SameStack(a, b), "different bottle multipliers mean different aging profiles")
}

func TestSameStack_SameBottleMultiplier(t *testing.T) {
	a := Item{ItemId: 502, BottleMultiplier: 0.5}
	b := Item{ItemId: 502, BottleMultiplier: 0.5}
	assert.True(t, SameStack(a, b))
}

func TestSameStack_CustomSpecPreventsStack(t *testing.T) {
	spec := &ItemSpec{ItemId: 501, Name: "custom"}
	a := Item{ItemId: 501, Spec: spec}
	b := Item{ItemId: 501} // no custom Spec
	assert.False(t, SameStack(a, b), "item with Spec override should not stack with plain item")
}

func TestSameStack_BothNilSpec(t *testing.T) {
	a := Item{ItemId: 501}
	b := Item{ItemId: 501}
	assert.True(t, SameStack(a, b), "two plain items with no Spec override should stack")
}

// ─── IsStackable ─────────────────────────────────────────────────────────────

func TestIsStackable_Component(t *testing.T) {
	spec := GetItemSpec(501)
	assert.True(t, spec.IsStackable(), "is_component items should be stackable")
}

func TestIsStackable_Potion(t *testing.T) {
	spec := GetItemSpec(502)
	assert.True(t, spec.IsStackable())
}

func TestIsStackable_Weapon(t *testing.T) {
	spec := GetItemSpec(503)
	assert.False(t, spec.IsStackable())
}

func TestIsStackable_Food(t *testing.T) {
	spec := GetItemSpec(504)
	assert.True(t, spec.IsStackable())
}

func TestIsStackable_Grenade(t *testing.T) {
	spec := GetItemSpec(505)
	assert.True(t, spec.IsStackable())
}

func TestIsStackable_Ammo(t *testing.T) {
	spec := GetItemSpec(506)
	assert.True(t, spec.IsStackable(), "Ammo type should be stackable (forward-declared for arrows/bolts)")
}

func TestIsStackable_Botanical(t *testing.T) {
	spec := GetItemSpec(507)
	assert.True(t, spec.IsStackable())
}

// ─── Stacks ──────────────────────────────────────────────────────────────────

func TestStacks_GroupsBySameStackInFirstSeenOrder(t *testing.T) {
	a, b := Item{ItemId: 501}, Item{ItemId: 502}
	q := Item{ItemId: 501, QuestGiven: true}
	got := Stacks([]Item{a, b, a, q, a}, nil)
	require.Len(t, got, 3)
	require.Equal(t, 3, got[0].Count)
	require.Equal(t, 502, got[1].Item.ItemId)
	require.True(t, got[2].Item.QuestGiven, "a quest copy is its own stack (#940)")
}

func TestStacks_Members(t *testing.T) {
	a, b := Item{ItemId: 501}, Item{ItemId: 502}
	got := Stacks([]Item{a, b, a, a}, nil)
	require.Len(t, got, 2)
	require.Equal(t, []int{0, 2, 3}, got[0].Members)
	require.Equal(t, []int{1}, got[1].Members)
}

func TestStacks_SpoiledSplits(t *testing.T) {
	// Two potions SameStack calls identical (only their UUIDs differ), so
	// only the spoiled check can split them: the test fails without it.
	fresh, old := New(502), New(502)
	require.NotEqual(t, fresh.UUID, old.UUID, "premise: two instances")
	require.True(t, SameStack(fresh, old), "premise: identical but for the instance")
	spoiled := func(i Item) bool { return i.UUID == old.UUID }
	got := Stacks([]Item{fresh, old, fresh}, spoiled)
	require.Len(t, got, 2)
	require.Equal(t, 2, got[0].Count)
	require.False(t, got[0].Spoiled)
	require.True(t, got[1].Spoiled)
}

func TestStacks_NilSpoiledNeverMarksSpoiled(t *testing.T) {
	fresh, old := New(502), New(502)
	got := Stacks([]Item{fresh, old}, nil)
	require.Len(t, got, 1)
	require.Equal(t, 2, got[0].Count)
	require.False(t, got[0].Spoiled)
}

// Marks name what tells a stack from a same-named one, in inventory's row
// order: turned, then quest gear.
func TestStackMarks(t *testing.T) {
	assert.Empty(t, Stack{Item: Item{ItemId: 501}}.Marks())
	assert.Equal(t, []string{QuestGearListTag}, Stack{Item: Item{ItemId: 501, QuestGiven: true}}.Marks())
	assert.Equal(t, []string{SpoiledListTag}, Stack{Item: Item{ItemId: 501}, Spoiled: true}.Marks())
	assert.Equal(t, []string{"turned", "quest gear"}, Stack{Item: Item{ItemId: 501, QuestGiven: true}, Spoiled: true}.Marks())
	assert.Equal(t, "turned, quest gear", Stack{Item: Item{ItemId: 501, QuestGiven: true}, Spoiled: true}.Mark())
}

// StackKey agrees with SameStack on every field it compares: two items
// share a key exactly when SameStack holds, over a base item and one variant
// per field (a twin and a shared Spec override pointer included). It fails
// when StackKey drops a field SameStack reads.
func TestStackKey_AgreesWithSameStack(t *testing.T) {
	shared := &ItemSpec{ItemId: 502, Name: "renamed"}
	variants := []Item{
		{ItemId: 502, Uses: 2},
		{ItemId: 502, Uses: 2, UUID: New(502).UUID}, // a twin: another instance
		{ItemId: 501, Uses: 2},
		{ItemId: 502, Uses: 3},
		{ItemId: 502, Uses: 2, Bauble: "Ring.One"},
		{ItemId: 502, Uses: 2, Bauble: "ring.one"},
		{ItemId: 502, Uses: 2, Preserved: true},
		{ItemId: 502, Uses: 2, QuestGiven: true},
		{ItemId: 502, Uses: 2, EnchantType: "Fire"},
		{ItemId: 502, Uses: 2, EnchantTier: 1},
		{ItemId: 502, Uses: 2, BottleMultiplier: 0.5},
		{ItemId: 502, Uses: 2, BottleMultiplier: 0.75},
		// Within 1e-9 of each other, across a rounding boundary (review
		// A-004): one quantisation decides both rules, so they agree.
		{ItemId: 502, Uses: 2, BottleMultiplier: 1.0000000004},
		{ItemId: 502, Uses: 2, BottleMultiplier: 1.0000000006},
		{ItemId: 502, Uses: 2, Spec: shared},
		{ItemId: 502, Uses: 2, Spec: shared}, // the same override pointer stacks
		{ItemId: 502, Uses: 2, Spec: &ItemSpec{ItemId: 502, Name: "renamed"}},
		{ItemId: 501, MakerName: "Ana"},
		{ItemId: 501, MakerName: "Bo"},
		{ItemId: 502, CraftedRound: 5},
		{ItemId: 502, CraftedRound: 6},
		{ItemId: 501, CraftedRound: 5},
		{ItemId: 501, CraftedRound: 6},
	}
	for i, a := range variants {
		for j, b := range variants {
			assert.Equal(t, SameStack(a, b), StackKey(a, false) == StackKey(b, false),
				"variants %d and %d: %q vs %q", i, j, StackKey(a, false), StackKey(b, false))
			// TwinOf and SameStack's ItemId shortcut must not change any answer.
			assert.Equal(t, SameStack(a, b), TwinOf(a)(b), "variants %d and %d: TwinOf", i, j)
			assert.Equal(t, bytes.Equal(stackIdentity(a), stackIdentity(b)), SameStack(a, b),
				"variants %d and %d: the shortcut", i, j)
		}
	}
}

// A Spec override's key keeps its identity but never shows its address,
// since the key goes to the client (review A-002): no %p form, no hex
// digits of the pointer, only the key's own characters.
func TestStackKey_SpecOverrideHidesItsAddress(t *testing.T) {
	spec, other := &ItemSpec{ItemId: 502, Name: "renamed"}, &ItemSpec{ItemId: 502, Name: "renamed"}
	k := StackKey(Item{ItemId: 502, Spec: spec}, false)
	assert.Equal(t, k, StackKey(Item{ItemId: 502, Spec: spec}, false), "one override, one key")
	assert.NotEqual(t, k, StackKey(Item{ItemId: 502, Spec: other}, false), "two overrides, two keys")
	addr := fmt.Sprintf("%p", spec)
	assert.NotContains(t, k, addr)
	assert.NotContains(t, k, strings.TrimPrefix(addr, "0x"))
	assert.Regexp(t, `^[0-9a-f]{32}$`, k)
}

// The spoiled split is part of the key, as Stacks keeps it apart.
func TestStackKey_SpoiledSplits(t *testing.T) {
	it := Item{ItemId: 502}
	assert.NotEqual(t, StackKey(it, false), StackKey(it, true))
}

// A stack's key survives its first copy leaving and the list being rebuilt,
// and it is one lowercase word: a typed line that lowercases (give, plant)
// or splits on spaces keeps it whole.
func TestStackKey_StableAndOneLowercaseWord(t *testing.T) {
	a, b, c := New(502), New(502), New(502)
	a.EnchantType, b.EnchantType, c.EnchantType = "Frost Bite", "Frost Bite", "Frost Bite"
	before := Stacks([]Item{a, b, c}, nil)
	after := Stacks([]Item{b, c}, nil)
	require.Len(t, before, 1)
	require.Len(t, after, 1)
	assert.Equal(t, before[0].Key(), after[0].Key())
	k := before[0].Key()
	assert.Equal(t, strings.ToLower(k), k)
	assert.NotContains(t, k, " ")
}
