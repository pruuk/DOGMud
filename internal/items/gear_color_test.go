package items

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGearColorTag_Bands(t *testing.T) {
	tests := []struct {
		name  string
		value int
		want  string
	}{
		{name: "starter 1g", value: 1, want: "black-bold"},
		{name: "starter max 24g", value: 24, want: "black-bold"},
		{name: "common min 25g", value: 25, want: ""},
		{name: "common max 99g", value: 99, want: ""},
		{name: "good min 100g", value: 100, want: "green"},
		{name: "good max 299g", value: 299, want: "green"},
		{name: "rare min 300g", value: 300, want: "cyan"},
		{name: "rare max 749g", value: 749, want: "cyan"},
		{name: "epic min 750g", value: 750, want: "magenta-bold"},
		{name: "epic max 1999g", value: 1999, want: "magenta-bold"},
		{name: "legendary min 2000g", value: 2000, want: "yellow-bold"},
		{name: "legendary high 5000g", value: 5000, want: "yellow-bold"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec := ItemSpec{ItemId: 10001, Name: "Test Blade", Type: Weapon, Value: tc.value}
			item := &Item{ItemId: 10001}
			assert.Equal(t, tc.want, GearColorTag(item, spec))
		})
	}
}

func TestGearColorTag_AllGearTypes(t *testing.T) {
	gearTypes := []ItemType{
		Weapon, Offhand, Head, Neck, Body, Belt, Gloves,
		Ring, Wrist, Back, Shoulders, Legs, Feet, Tail,
	}
	for _, gt := range gearTypes {
		t.Run(string(gt), func(t *testing.T) {
			spec := ItemSpec{ItemId: 20001, Name: "Test Gear", Type: gt, Value: 350}
			item := &Item{ItemId: 20001}
			assert.Equal(t, "cyan", GearColorTag(item, spec))
		})
	}
}

func TestGearColorTag_Exclusions(t *testing.T) {
	nonGear := []ItemType{
		Object, Potion, Key, Food, Drink, Scroll, Gemstone,
		Lockpicks, Grenade, Junk, ComponentBag, Light, Botanical, Readable,
	}
	for _, ng := range nonGear {
		t.Run("non-gear "+string(ng), func(t *testing.T) {
			spec := ItemSpec{ItemId: 30001, Name: "Test Item", Type: ng, Value: 500}
			item := &Item{ItemId: 30001}
			assert.Equal(t, "", GearColorTag(item, spec))
		})
	}

	t.Run("nil item", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Sword", Type: Weapon, Value: 500}
		assert.Equal(t, "", GearColorTag(nil, spec))
	})

	t.Run("zero or disabled item", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Sword", Type: Weapon, Value: 500}
		assert.Equal(t, "", GearColorTag(&Item{ItemId: 0}, spec))
		assert.Equal(t, "", GearColorTag(&Item{ItemId: -1}, spec))
	})

	t.Run("worthless gear", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Training Sword", Type: Weapon, Value: 500, Worthless: true}
		assert.Equal(t, "", GearColorTag(&Item{ItemId: 10001}, spec))
	})

	t.Run("authored colorpattern DisplayName preserved", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Blackrazor", Type: Weapon, Value: 5000, DisplayName: ":gold"}
		assert.Equal(t, "", GearColorTag(&Item{ItemId: 10001}, spec))
	})

	t.Run("authored literal DisplayName preserved", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Singing Blade", Type: Weapon, Value: 5000, DisplayName: `<ansi fg="red">Singing Blade</ansi>`}
		assert.Equal(t, "", GearColorTag(&Item{ItemId: 10001}, spec))
	})
}

func TestGearColorTag_SpecOverrideAndMaterialQuality(t *testing.T) {
	t.Run("instance Spec.Value overrides base value", func(t *testing.T) {
		override := &ItemSpec{ItemId: 10001, Name: "Master Sword", Type: Weapon, Value: 900}
		item := &Item{ItemId: 10001, Spec: override}
		assert.Equal(t, "magenta-bold", GearColorTag(item, *override))
	})

	t.Run("nil Spec uses spec.Value scaled by MaterialQuality", func(t *testing.T) {
		spec := ItemSpec{ItemId: 10001, Name: "Iron Sword", Type: Weapon, Value: 100}
		std := &Item{ItemId: 10001, MaterialQuality: QualityStandard}
		poor := &Item{ItemId: 10001, MaterialQuality: QualityPoor}
		assert.Equal(t, "green", GearColorTag(std, spec))
		// QualityPoor scales 100 below GoodMin (100) into common band ("").
		assert.Equal(t, "", GearColorTag(poor, spec))
	})
}

func TestApplyGearColor_Idempotent(t *testing.T) {
	spec := ItemSpec{ItemId: 10001, Name: "Rare Blade", Type: Weapon, Value: 400}
	item := &Item{ItemId: 10001}

	wrapped := ApplyGearColor(item, spec, "Rare Blade")
	assert.Equal(t, `<ansi fg="cyan">Rare Blade</ansi>`, wrapped)

	// Calling ApplyGearColor a second time must be a no-op.
	assert.Equal(t, wrapped, ApplyGearColor(item, spec, wrapped))

	// Empty text stays empty.
	assert.Equal(t, "", ApplyGearColor(item, spec, ""))

	// Pre-colored text is never double-wrapped.
	precolored := `<ansi fg="red">Rare Blade</ansi>`
	assert.Equal(t, precolored, ApplyGearColor(item, spec, precolored))

	// Common-tier gear (no color tag) returns text unchanged.
	commonSpec := ItemSpec{ItemId: 10002, Name: "Common Blade", Type: Weapon, Value: 50}
	assert.Equal(t, "Common Blade", ApplyGearColor(&Item{ItemId: 10002}, commonSpec, "Common Blade"))
}

func TestDisplayName_GearColorBands(t *testing.T) {
	t.Cleanup(SeedItemsForTest(map[int]*ItemSpec{
		9401: {ItemId: 9401, Name: "rusty dagger", Type: Weapon, Value: 10},
		9402: {ItemId: 9402, Name: "iron sword", Type: Weapon, Value: 50},
		9403: {ItemId: 9403, Name: "steel blade", Type: Weapon, Value: 150, QuestToken: "quest-blade"},
		9404: {ItemId: 9404, Name: "blackrazor", Type: Weapon, Value: 3000, DisplayName: ":gold"},
		9405: {ItemId: 9405, Name: "iron ingot", Type: Object, IsComponent: true, Value: 500},
	}))

	t.Run("starter gear wraps in black-bold", func(t *testing.T) {
		it := Item{ItemId: 9401}
		assert.Equal(t, `<ansi fg="black-bold">Rusty Dagger</ansi>`, it.DisplayName())
	})

	t.Run("common gear has no extra color wrapper", func(t *testing.T) {
		it := Item{ItemId: 9402}
		assert.Equal(t, "Iron Sword", it.DisplayName())
	})

	t.Run("quest star and adjectives stay outside gear color tag", func(t *testing.T) {
		it := Item{ItemId: 9403, Adjectives: []string{"flaming"}}
		assert.Equal(t,
			`<ansi fg="questflag">★</ansi><ansi fg="green">Steel Blade</ansi> <ansi fg="black-bold">(flaming)</ansi>`,
			it.DisplayName(),
		)
	})

	t.Run("authored colorpattern DisplayName is preserved", func(t *testing.T) {
		it := Item{ItemId: 9404}
		got := it.DisplayName()
		require.NotContains(t, got, `<ansi fg="yellow-bold">`)
		assert.Contains(t, got, "Blackrazor")
	})

	t.Run("non-gear stays uncolored", func(t *testing.T) {
		it := Item{ItemId: 9405}
		assert.Equal(t, "Iron Ingot", it.DisplayName())
	})
}
