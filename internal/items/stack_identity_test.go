package items

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// perturb sets field f of it to a value unlike its zero value, by kind.
func perturb(t *testing.T, it *Item, name string) {
	t.Helper()
	v := reflect.ValueOf(it).Elem().FieldByName(name)
	switch name {
	case "UUID":
		it.UUID = NewItemUUID()
		return
	case "Spec":
		it.Spec = &ItemSpec{ItemId: it.ItemId, Name: "renamed"}
		return
	case "EnchantBaseline":
		it.EnchantBaseline = &SpecBaseline{PhysicalMitigation: 3}
		return
	case "CraftedData":
		it.CraftedData = &CraftedMeta{CraftStage: "component", RollMultiplier: 1.1, BatchSize: 1}
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Int, reflect.Int64, reflect.Int32:
		v.SetInt(7)
	case reflect.Uint, reflect.Uint64, reflect.Uint8:
		v.SetUint(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Float64:
		v.SetFloat(0.5)
	case reflect.Slice:
		v.Set(reflect.ValueOf([]string{"x"}))
	default:
		t.Fatalf("perturb: field %s has kind %s; teach perturb this kind", name, v.Kind())
	}
}

// The spec's ignore set, written out here and NOT read from stackIgnored, so
// adding a field to the production set (MakerName, LastUsedRound...) fails
// this test until the spec and this list change too (review A-003).
var specIgnored = map[string]bool{
	"UUID": true, "Loaded": true, "DropChance": true, "StashedBy": true, "DetuneMigrated": true,
	"BaubleSpot": true, "BaubleHousehold": true, "BaubleLeftAt": true,
}

// The kinds whose CraftedRound splits a stack (owner A), written out here.
var roundSplits = map[int]bool{501: false, 502: true, 503: false, 504: true, 506: false, 508: true}

func TestStackIdentity_IgnoreSetIsTheSpecs(t *testing.T) {
	got := map[string]bool{}
	for name := range stackIgnored {
		got[name] = true
	}
	assert.Equal(t, specIgnored, got)
	for id, splits := range roundSplits {
		assert.Equal(t, splits, stacksByRound(Item{ItemId: id}), "item %d", id)
	}
}

// Every exported field of Item either splits a stack or is in the spec's
// ignore set, on a component, a potion, food, drink and a weapon.
func TestStackIdentity_FieldByField(t *testing.T) {
	typ := reflect.TypeFor[Item]()
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue // tempDataStore: unexported, unsaved
		}
		for id, splitsByRound := range roundSplits {
			base := Item{ItemId: id}
			a, b := base, base
			perturb(t, &b, f.Name)
			same := specIgnored[f.Name] || (f.Name == "CraftedRound" && !splitsByRound)
			assert.Equal(t, same, SameStack(a, b), "%s on item %d", f.Name, id)
			assert.Equal(t, same, StackKey(a, false) == StackKey(b, false), "%s on item %d: the key", f.Name, id)
		}
	}
}

func TestStackIdentity_NormalForms(t *testing.T) {
	never := Item{ItemId: 505}
	addedThenRemoved := Item{ItemId: 505}
	addedThenRemoved.SetAdjective("exploding", true)
	addedThenRemoved.SetAdjective("exploding", false)
	require.NotNil(t, addedThenRemoved.Adjectives, "premise: SetAdjective leaves an empty slice")
	assert.True(t, SameStack(never, addedThenRemoved), "nil and empty adjectives are one stack")
	assert.Equal(t, StackKey(never, false), StackKey(addedThenRemoved, false))

	oneWord := Item{ItemId: 505, Adjectives: []string{"a b"}}
	twoWords := Item{ItemId: 505, Adjectives: []string{"a", "b"}}
	assert.False(t, SameStack(oneWord, twoWords))
	assert.NotEqual(t, StackKey(oneWord, false), StackKey(twoWords, false))

	b1 := Item{ItemId: 503, EnchantBaseline: &SpecBaseline{PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 2}}}
	b2 := Item{ItemId: 503, EnchantBaseline: &SpecBaseline{PhysicalMitigation: 3, StatMods: map[string]int{"agi": 2, "str": 1}}}
	assert.True(t, SameStack(b1, b2), "equal baselines behind distinct pointers are one stack")
	assert.Equal(t, StackKey(b1, false), StackKey(b2, false))

	// Different contents behind the pointer split (review A-002).
	for name, other := range map[string]*SpecBaseline{
		"a scalar":    {PhysicalMitigation: 4, StatMods: map[string]int{"str": 1, "agi": 2}},
		"a map value": {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 3}},
		"a map key":   {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "dex": 2}},
		"a nested slice": {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 2},
			Damage: Damage{CritConditionIds: []int{9}}},
		"a float": {PhysicalMitigation: 3, StatMods: map[string]int{"str": 1, "agi": 2},
			DamageMultiplier: 1.25},
	} {
		c := Item{ItemId: 503, EnchantBaseline: other}
		assert.False(t, SameStack(b1, c), name)
		assert.NotEqual(t, StackKey(b1, false), StackKey(c, false), name)
	}
}

// Owner A: crafted copies stack only as exact twins; the round counts on
// food, drink and potions, by kind (review A-005).
func TestStackIdentity_CraftedTwins(t *testing.T) {
	mine := Item{ItemId: 501, MakerName: "Ana", CraftSkill: 40, CraftedRound: 100}
	assert.False(t, SameStack(mine, Item{ItemId: 501, MakerName: "Bo", CraftSkill: 40, CraftedRound: 100}), "another maker")
	assert.False(t, SameStack(mine, Item{ItemId: 501, MakerName: "Ana", CraftSkill: 41, CraftedRound: 100}), "another skill")
	assert.True(t, SameStack(mine, Item{ItemId: 501, MakerName: "Ana", CraftSkill: 40, CraftedRound: 900}), "a component from another round")
	for _, id := range []int{502, 504, 508} { // potion, food, drink
		a := Item{ItemId: id, MakerName: "Ana", CraftSkill: 40, CraftedRound: 100}
		b := Item{ItemId: id, MakerName: "Ana", CraftSkill: 40, CraftedRound: 900}
		assert.False(t, SameStack(a, b), "item %d from another round", id)
	}
}

func TestStackIdentity_DynamicCraftedNames(t *testing.T) {
	adamantiumSpec := &ItemSpec{
		ItemId:     503,
		Name:       "Adamantium Dagger",
		NameSimple: "dagger",
		Type:       Weapon,
		Value:      250,
	}
	ironSpec := &ItemSpec{
		ItemId:     503,
		Name:       "Iron Dagger",
		NameSimple: "dagger",
		Type:       Weapon,
		Value:      250,
	}
	adamantiumMeta := &CraftedMeta{
		CraftStage:     "assembly",
		RollMultiplier: 1.1,
		BatchSize:      1,
		Inputs:         []CraftInputRecord{{ItemId: 501, Name: "Adamantium Blade", Value: 200}},
	}
	ironMeta := &CraftedMeta{
		CraftStage:     "assembly",
		RollMultiplier: 1.1,
		BatchSize:      1,
		Inputs:         []CraftInputRecord{{ItemId: 501, Name: "Iron Blade", Value: 200}},
	}

	daggerA := Item{ItemId: 503, Spec: adamantiumSpec, MakerName: "Sera", CraftSkill: 50, CraftedData: adamantiumMeta}
	daggerTwin := daggerA.SplitCopy()
	ironDagger := Item{ItemId: 503, Spec: ironSpec, MakerName: "Sera", CraftSkill: 50, CraftedData: ironMeta}

	assert.True(t, SameStack(daggerA, daggerTwin), "identical Adamantium Daggers by same crafter share stackIdentity")
	assert.Equal(t, StackKey(daggerA, false), StackKey(daggerTwin, false))
	assert.False(t, SameStack(daggerA, ironDagger), "Iron Dagger and Adamantium Dagger stay distinct")
	assert.NotEqual(t, StackKey(daggerA, false), StackKey(ironDagger, false))

	// Stackable crafted components with distinct Spec pointers hash Spec by value.
	compA := Item{
		ItemId:      501,
		Spec:        &ItemSpec{ItemId: 501, Name: "Adamantium Blade", NameSimple: "blade", Type: Object, IsComponent: true, Value: 150},
		MakerName:   "Sera",
		CraftSkill:  50,
		CraftedData: &CraftedMeta{CraftStage: "component", RollMultiplier: 1.0, BatchSize: 1},
	}
	compB := Item{
		ItemId:      501,
		Spec:        &ItemSpec{ItemId: 501, Name: "Adamantium Blade", NameSimple: "blade", Type: Object, IsComponent: true, Value: 150},
		MakerName:   "Sera",
		CraftSkill:  50,
		CraftedData: &CraftedMeta{CraftStage: "component", RollMultiplier: 1.0, BatchSize: 1},
	}
	compIron := Item{
		ItemId:      501,
		Spec:        &ItemSpec{ItemId: 501, Name: "Iron Blade", NameSimple: "blade", Type: Object, IsComponent: true, Value: 150},
		MakerName:   "Sera",
		CraftSkill:  50,
		CraftedData: &CraftedMeta{CraftStage: "component", RollMultiplier: 1.0, BatchSize: 1},
	}
	assert.True(t, SameStack(compA, compB), "identical Adamantium Blades stack across distinct Spec pointers")
	assert.False(t, SameStack(compA, compIron), "Iron Blade and Adamantium Blade stay distinct")
}

// SplitCopy is a twin with its own id that shares no mutable memory but
// Spec, which it shares on purpose (review A-006).
func TestSplitCopy(t *testing.T) {
	a := New(505)
	a.SetAdjective("exploding", true)
	a.EnchantBaseline = &SpecBaseline{StatMods: map[string]int{"str": 1}, Damage: Damage{CritConditionIds: []int{4}}}
	b := a.SplitCopy()
	assert.NotEqual(t, a.UUID, b.UUID)
	assert.True(t, SameStack(a, b))
	b.Adjectives[0] = "changed"
	b.EnchantBaseline.StatMods["str"] = 9
	b.EnchantBaseline.Damage.CritConditionIds[0] = 8
	assert.Equal(t, "exploding", a.Adjectives[0])
	assert.Equal(t, 1, a.EnchantBaseline.StatMods["str"])
	assert.Equal(t, 4, a.EnchantBaseline.Damage.CritConditionIds[0])
}

// Every slice, map or pointer field of Item is either cloned by SplitCopy
// or shared on purpose; a new reference field fails until one is decided.
func TestSplitCopy_EveryReferenceFieldIsDecided(t *testing.T) {
	decided := map[string]string{
		"Adjectives":      "cloned",
		"EnchantBaseline": "cloned, with its map and slices",
		"CraftedData":     "cloned, with its inputs and stat biases",
		"Spec":            "shared on purpose: a copy with its own Spec pointer would never stack",
	}
	typ := reflect.TypeFor[Item]()
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		switch f.Type.Kind() {
		case reflect.Slice, reflect.Map, reflect.Pointer:
			_, ok := decided[f.Name]
			assert.True(t, ok, "SplitCopy: decide whether %s is cloned or shared", f.Name)
		}
	}
	// Same rule one level down: every slice or map inside SpecBaseline and
	// its Damage is cloned by SplitCopy.
	inBaseline := map[string]bool{"StatMods": true, "Damage.CritConditionIds": true}
	var walk func(prefix string, st reflect.Type)
	walk = func(prefix string, st reflect.Type) {
		for i := 0; i < st.NumField(); i++ {
			f := st.Field(i)
			switch f.Type.Kind() {
			case reflect.Struct:
				walk(prefix+f.Name+".", f.Type)
			case reflect.Slice, reflect.Map, reflect.Pointer:
				assert.True(t, inBaseline[prefix+f.Name], "SplitCopy: clone SpecBaseline.%s%s", prefix, f.Name)
			}
		}
	}
	walk("", reflect.TypeFor[SpecBaseline]())
}
