package crafting

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

func TestChoiceKeyForItem_EncodeDecodeRoundTrip(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888101: {ItemId: 888101, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888102: {ItemId: 888102, Name: "dagger blade", Type: items.Object, ComponentTag: "comp_blade", MaterialCategories: []string{"comp_blade"}, MaterialTier: 2, IsComponent: true, Value: 50},
	}))

	// Homogeneous items collapse (ItemUuid == "") and group by (ItemId, MaterialQuality, MakerName).
	ironA := items.New(888101)
	ironA.MaterialQuality = items.QualityFine
	ironA.MakerName = "Aldric, the Smith: Jr."
	ironB := items.New(888101)
	ironB.MaterialQuality = items.QualityFine
	ironB.MakerName = "Aldric, the Smith: Jr."

	keyA := ChoiceKeyForItem(ironA)
	keyB := ChoiceKeyForItem(ironB)
	require.False(t, keyA.IsZero())
	require.Empty(t, keyA.ItemUuid, "homogeneous items must not carry ItemUuid")
	require.Equal(t, keyA, keyB, "identical homogeneous items must produce equal keys")
	require.True(t, keyA.Matches(ironB))

	encA := keyA.Encode()
	decA, ok := DecodeChoiceKey(encA)
	require.True(t, ok, "Encode/Decode must round-trip cleanly with spaces and punctuation in MakerName")
	require.Equal(t, keyA, decA)

	// Crafted components (CraftedData != nil) preserve distinct ItemUuid so two
	// components sharing a base ItemId never alias.
	bladeA := items.New(888102)
	bladeA.MakerName = "Veyra"
	bladeA.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}
	bladeB := items.New(888102)
	bladeB.MakerName = "Veyra"
	bladeB.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}

	keyBladeA := ChoiceKeyForItem(bladeA)
	keyBladeB := ChoiceKeyForItem(bladeB)
	require.NotEmpty(t, keyBladeA.ItemUuid)
	require.NotEmpty(t, keyBladeB.ItemUuid)
	require.NotEqual(t, keyBladeA, keyBladeB, "distinct crafted components must never alias")
	require.True(t, keyBladeA.Matches(bladeA))
	require.False(t, keyBladeA.Matches(bladeB))

	encBladeA := keyBladeA.Encode()
	decBladeA, ok := DecodeChoiceKey(encBladeA)
	require.True(t, ok)
	require.Equal(t, keyBladeA, decBladeA)

	// Malformed strings fail DecodeChoiceKey cleanly.
	_, ok = DecodeChoiceKey("")
	require.False(t, ok)
	_, ok = DecodeChoiceKey("not-a-key")
	require.False(t, ok)
	_, ok = DecodeChoiceKey("0:0::")
	require.False(t, ok)
}

func TestSolveIngredientSlots_ConstrainedByOrigPosAcrossMRVReorder(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888111: {ItemId: 888111, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888112: {ItemId: 888112, Name: "mithril ingot", Type: items.Object, ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 4, Value: 120},
	}))

	// origPos=0 is MaterialCategory("refined_metal"), origPos=1 is ItemTag("iron-ingot").
	// MRV always sorts ItemTag ahead of MaterialCategory, so post-MRV slotIdx=0 is origPos=1
	// and post-MRV slotIdx=1 is origPos=0.
	recipe := &RecipeSpec{
		RecipeId: "test-mrv-origpos",
		Name:     "test mrv origpos",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{ItemTag: "iron-ingot", Quantity: 1},
		},
	}

	iron1 := items.New(888111)
	iron2 := items.New(888111)
	mithril := items.New(888112)
	inv := []items.Item{iron1, iron2, mithril}

	choices := []IngredientChoiceKey{
		ChoiceKeyForItem(mithril), // origPos=0 -> Mithril
		ChoiceKeyForItem(iron1),   // origPos=1 -> Iron
	}

	selected, ok := SelectIngredientsWithChoices(inv, nil, recipe, choices)
	require.True(t, ok, "constrained solve must index constraints by slot.origPos, not post-MRV slotIdx")
	require.Len(t, selected, 2)
	require.Equal(t, 888112, selected[0].ItemId, "origPos=0 must receive Mithril")
	require.Equal(t, 888111, selected[1].ItemId, "origPos=1 must receive Iron")
}

func TestEnumerateSlotOptions_DeadEndPruningAndUniqueCap(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888121: {ItemId: 888121, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888122: {ItemId: 888122, Name: "mithril ingot", Type: items.Object, ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 4, Value: 120},
		888123: {ItemId: 888123, Name: "starsteel ingot", Type: items.Object, ComponentTag: "starsteel-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: items.MaterialTierUnique, Value: 500},
		888124: {ItemId: 888124, Name: "forged blade", Type: items.Object, ComponentTag: "test-forged-blade", MaterialCategories: []string{"comp_blade"}, MaterialTier: 2, IsComponent: true, Value: 80},
	}))

	RegisterRecipeForTest(&RecipeSpec{
		RecipeId: "test-craft-forged-blade",
		Name:     "craft forged blade",
		Skill:    "blacksmithing",
		Output:   RecipeOutput{ItemId: 888124, Quantity: 1},
	})
	t.Cleanup(func() { UnregisterRecipeForTest("test-craft-forged-blade") })

	// 1. Dead-end pruning: recipe needs [MaterialCategory("refined_metal"), ItemTag("iron-ingot")].
	// Player holds 1 Iron + 1 Mithril. Picking Iron for slot 0 would starve slot 1, so only Mithril is offered for slot 0.
	contentionRecipe := &RecipeSpec{
		RecipeId: "test-contention",
		Name:     "test contention",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{ItemTag: "iron-ingot", Quantity: 1},
		},
	}
	opts := EnumerateSlotOptions(contentionRecipe, 0, nil, []items.Item{items.New(888121), items.New(888122)}, nil, nil, "Smith")
	require.Len(t, opts, 1, "iron must be pruned as a dead-end for slot 0")
	require.Equal(t, 888122, opts[0].Key.ItemId)

	// 2. Max-1 MaterialTierUnique (T6) cap: recipe needs 2 refined_metal.
	// Player holds 2 Starsteel (T6) + 1 Iron (T1). After picking Starsteel for slot 0,
	// slot 1 must exclude Starsteel and offer only Iron.
	twoMetalRecipe := &RecipeSpec{
		RecipeId: "test-two-metal",
		Name:     "test two metal",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 2},
		},
	}
	star1 := items.New(888123)
	star2 := items.New(888123)
	iron := items.New(888121)
	prior := []IngredientChoiceKey{ChoiceKeyForItem(star1)}
	opts = EnumerateSlotOptions(twoMetalRecipe, 1, prior, []items.Item{star1, star2, iron}, nil, nil, "Smith")
	require.Len(t, opts, 1, "second T6 unique item of same ItemId must be excluded")
	require.Equal(t, 888121, opts[0].Key.ItemId)

	// 3. RequireOwnComponents excludes foreign-made crafted components (carried and storage).
	ownCompRecipe := &RecipeSpec{
		RecipeId:             "test-own-comp-enum",
		Name:                 "test own comp enum",
		Skill:                "blacksmithing",
		RequireOwnComponents: true,
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "comp_blade", Quantity: 1},
		},
	}
	myBlade := items.New(888124)
	myBlade.MakerName = "Smith"
	myBlade.CraftedData = &items.CraftedMeta{
		CraftStage: StageComponent,
		Inputs:     []items.CraftInputRecord{{ItemId: 888122, Name: "Mithril Ingot", Quality: items.QualityFine}},
	}
	foreignBlade := items.New(888124)
	foreignBlade.MakerName = "Stranger"
	foreignBlade.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}

	opts = EnumerateSlotOptions(ownCompRecipe, 0, nil, []items.Item{foreignBlade}, nil, []items.Item{myBlade}, "Smith")
	require.Len(t, opts, 1, "foreign crafted component must be excluded")
	require.Equal(t, myBlade.UUID.String(), opts[0].Key.ItemUuid)
	require.Equal(t, "Smith", opts[0].MakerName)
	require.Equal(t, "Fine Mithril", opts[0].ComponentSummary)
	require.Equal(t, 0, opts[0].CarriedCount)
	require.Equal(t, 1, opts[0].StorageCount)

	// 4. CarriedCount vs StorageCount split + cheapest-first ordering (Poor Iron < Standard Iron < Fine Iron < Mithril).
	poorIron := items.New(888121)
	poorIron.MaterialQuality = items.QualityPoor
	stdIronCarried := items.New(888121)
	stdIronStorage1 := items.New(888121)
	stdIronStorage2 := items.New(888121)
	fineIron := items.New(888121)
	fineIron.MaterialQuality = items.QualityFine
	mithril := items.New(888122)

	singleMetalRecipe := &RecipeSpec{
		RecipeId: "test-single-metal",
		Name:     "test single metal",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
	}
	opts = EnumerateSlotOptions(
		singleMetalRecipe, 0, nil,
		[]items.Item{mithril, stdIronCarried, fineIron},
		nil,
		[]items.Item{stdIronStorage1, stdIronStorage2, poorIron},
		"Smith",
	)
	require.Len(t, opts, 4)
	// Order: Poor Iron, Standard Iron, Fine Iron, Standard Mithril
	require.Equal(t, items.QualityPoor, opts[0].Key.MaterialQuality)
	require.Equal(t, "Poor", opts[0].QualityLabel)
	require.Equal(t, 0, opts[0].CarriedCount)
	require.Equal(t, 1, opts[0].StorageCount)

	require.Equal(t, items.QualityStandard, opts[1].Key.MaterialQuality)
	require.Empty(t, opts[1].QualityLabel)
	require.Equal(t, 1, opts[1].CarriedCount)
	require.Equal(t, 2, opts[1].StorageCount)

	require.Equal(t, items.QualityFine, opts[2].Key.MaterialQuality)
	require.Equal(t, "Fine", opts[2].QualityLabel)
	require.Equal(t, 1, opts[2].CarriedCount)
	require.Equal(t, 0, opts[2].StorageCount)

	require.Equal(t, 888122, opts[3].Key.ItemId)
	require.Equal(t, 1, opts[3].CarriedCount)
	require.Equal(t, 0, opts[3].StorageCount)
}

func TestPlanStoragePullWithChoices_PullsOnlyChosenItem(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888131: {ItemId: 888131, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888132: {ItemId: 888132, Name: "mithril ingot", Type: items.Object, ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 4, Value: 120},
	}))

	recipe := &RecipeSpec{
		RecipeId: "test-storage-pull-choice",
		Name:     "test storage pull choice",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
	}

	carriedIron := items.New(888131)
	bankedMithril := items.New(888132)

	pull, ok := PlanStoragePullWithChoices(
		recipe,
		[]items.Item{carriedIron},
		nil,
		[]items.Item{bankedMithril},
		"Smith",
		[]IngredientChoiceKey{ChoiceKeyForItem(bankedMithril)},
	)
	require.True(t, ok)
	require.Len(t, pull, 1, "choosing banked Mithril must pull Mithril rather than short-circuiting to carried Iron")
	require.Equal(t, 888132, pull[0].ItemId)
}

func TestConsumeIngredientsWithChoices_FailsCleanlyIfMissing(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888141: {ItemId: 888141, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888142: {ItemId: 888142, Name: "mithril ingot", Type: items.Object, ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 4, Value: 120},
	}))

	recipe := &RecipeSpec{
		RecipeId: "test-consume-missing",
		Name:     "test consume missing",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
	}

	iron := items.New(888141)
	missingMithril := items.New(888142)
	inv := []items.Item{iron}

	newInv, newComp, ok := ConsumeIngredientsWithChoices(inv, nil, recipe, []IngredientChoiceKey{ChoiceKeyForItem(missingMithril)})
	require.False(t, ok, "missing chosen material must fail without substituting carried Iron")
	require.Len(t, newInv, 1)
	require.Equal(t, iron.UUID, newInv[0].UUID)
	require.Nil(t, newComp)
}

func TestCheckOwnComponentsWithStorage_AndPrefixStorageChoices(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888151: {ItemId: 888151, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888152: {ItemId: 888152, Name: "mithril ingot", Type: items.Object, ComponentTag: "mithril-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 4, Value: 120},
		888153: {ItemId: 888153, Name: "forged hilt", Type: items.Object, ComponentTag: "test-forged-hilt", MaterialCategories: []string{"comp_hilt"}, MaterialTier: 2, IsComponent: true, Value: 60},
	}))

	RegisterRecipeForTest(&RecipeSpec{
		RecipeId: "test-craft-forged-hilt",
		Name:     "craft forged hilt",
		Skill:    "blacksmithing",
		Output:   RecipeOutput{ItemId: 888153, Quantity: 1},
	})
	t.Cleanup(func() { UnregisterRecipeForTest("test-craft-forged-hilt") })

	recipe := &RecipeSpec{
		RecipeId:             "test-prefix-and-own",
		Name:                 "test prefix and own",
		Skill:                "blacksmithing",
		RequireOwnComponents: true,
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 2},
			{ItemTag: "test-forged-hilt", Quantity: 1},
		},
	}

	// Metadata helpers
	require.Equal(t, 3, TotalRecipeUnits(recipe))
	require.True(t, RecipeHasMaterialCategory(recipe))
	ing0, u0, tot0, ok := SlotMetaForOrigPos(recipe, 0)
	require.True(t, ok)
	require.Equal(t, "refined_metal", ing0.MaterialCategory)
	require.Equal(t, 0, u0)
	require.Equal(t, 2, tot0)
	ing1, u1, tot1, ok := SlotMetaForOrigPos(recipe, 1)
	require.True(t, ok)
	require.Equal(t, "refined_metal", ing1.MaterialCategory)
	require.Equal(t, 1, u1)
	require.Equal(t, 2, tot1)
	ing2, u2, tot2, ok := SlotMetaForOrigPos(recipe, 2)
	require.True(t, ok)
	require.Equal(t, "test-forged-hilt", ing2.ItemTag)
	require.Equal(t, 0, u2)
	require.Equal(t, 1, tot2)
	_, _, _, ok = SlotMetaForOrigPos(recipe, 3)
	require.False(t, ok)

	iron := items.New(888151)
	mithril := items.New(888152)
	myHilt := items.New(888153)
	myHilt.MakerName = "Smith"
	foreignHilt := items.New(888153)
	foreignHilt.MakerName = "Stranger"

	// CheckOwnComponentsWithStorage: foreign hilt only -> refused.
	ok, offending := CheckOwnComponentsWithStorage(recipe, []items.Item{iron, foreignHilt}, nil, []items.Item{mithril}, "Smith")
	require.False(t, ok)
	require.Equal(t, "forged hilt", offending)

	// CheckOwnComponentsWithStorage: own hilt in storage alongside foreign hilt in pack -> allowed.
	ok, offending = CheckOwnComponentsWithStorage(recipe, []items.Item{iron, foreignHilt}, nil, []items.Item{mithril, myHilt}, "Smith")
	require.True(t, ok, "own hilt in storage satisfies RequireOwnComponents: offending=%q", offending)

	// CheckOwnComponentsWithChoices: choosing own hilt passes even when foreign hilt is carried.
	ok, offending = CheckOwnComponentsWithChoices(
		recipe,
		[]items.Item{iron, mithril, foreignHilt, myHilt},
		nil,
		"Smith",
		[]IngredientChoiceKey{ChoiceKeyForItem(iron), ChoiceKeyForItem(mithril), ChoiceKeyForItem(myHilt)},
	)
	require.True(t, ok, "choosing own hilt must pass: offending=%q", offending)

	// Prefix HasIngredientsWithStorageAndChoices: 1 of 3 slots chosen leaves suffix unconstrained.
	ok, missing := HasIngredientsWithStorageAndChoices(
		[]items.Item{iron},
		nil,
		[]items.Item{mithril, myHilt},
		recipe,
		"Smith",
		[]IngredientChoiceKey{ChoiceKeyForItem(mithril)},
	)
	require.True(t, ok, "prefix choice should succeed when suffix is satisfiable: missing=%q", missing)

	// Prefix fails if the chosen item vanished.
	ok, _ = HasIngredientsWithStorageAndChoices(
		[]items.Item{iron},
		nil,
		[]items.Item{myHilt},
		recipe,
		"Smith",
		[]IngredientChoiceKey{ChoiceKeyForItem(mithril)},
	)
	require.False(t, ok, "prefix choice must fail when chosen item is gone")
}

func TestCheckOwnComponentsWithStorage_OverlappingSlotsJointContention(t *testing.T) {
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		888161: {ItemId: 888161, Name: "iron ingot", Type: items.Object, ComponentTag: "iron-ingot", MaterialCategories: []string{"refined_metal"}, MaterialTier: 1, Value: 10},
		888162: {ItemId: 888162, Name: "forged dagger blade", Type: items.Object, ComponentTag: "test-forged-dagger-blade", MaterialCategories: []string{"comp_blade"}, MaterialTier: 2, IsComponent: true, Value: 80},
	}))

	RegisterRecipeForTest(&RecipeSpec{
		RecipeId: "test-craft-forged-dagger-blade",
		Name:     "craft forged dagger blade",
		Skill:    "blacksmithing",
		Output:   RecipeOutput{ItemId: 888162, Quantity: 1},
	})
	t.Cleanup(func() { UnregisterRecipeForTest("test-craft-forged-dagger-blade") })

	// Two overlapping slots that both match forged dagger blade: a single
	// own-crafted blade satisfies each slot individually, but cannot satisfy
	// both slots jointly without pulling in the foreign blade.
	overlappingRecipe := &RecipeSpec{
		RecipeId:             "test-overlapping-own-slots",
		Name:                 "test overlapping own slots",
		Skill:                "blacksmithing",
		RequireOwnComponents: true,
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "comp_blade", Quantity: 1},
			{ItemTag: "test-forged-dagger-blade", Quantity: 1},
		},
	}

	myBlade := items.New(888162)
	myBlade.MakerName = "Smith"
	myBlade.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}
	foreignBlade := items.New(888162)
	foreignBlade.MakerName = "Stranger"
	foreignBlade.CraftedData = &items.CraftedMeta{CraftStage: StageComponent}

	ok, offending := CheckOwnComponentsWithStorage(
		overlappingRecipe,
		[]items.Item{myBlade, foreignBlade},
		nil,
		nil,
		"Smith",
	)
	require.False(t, ok, "1 own + 1 foreign blade cannot satisfy two overlapping slots jointly")
	require.Equal(t, "forged dagger blade", offending)

	// Negative check: when an unrelated non-component ingredient is missing
	// alongside 1 own + 1 foreign blade for a single blade slot, do not emit
	// a false-positive maker's-mark refusal.
	missingUnrelatedRecipe := &RecipeSpec{
		RecipeId:             "test-missing-unrelated-own",
		Name:                 "test missing unrelated own",
		Skill:                "blacksmithing",
		RequireOwnComponents: true,
		Ingredients: []RecipeIngredient{
			{ItemTag: "iron-ingot", Quantity: 1},
			{MaterialCategory: "comp_blade", Quantity: 1},
		},
	}
	ok, offending = CheckOwnComponentsWithStorage(
		missingUnrelatedRecipe,
		[]items.Item{myBlade, foreignBlade},
		nil,
		nil,
		"Smith",
	)
	require.True(t, ok, "missing unrelated iron-ingot must not trigger a false-positive foreign component refusal: offending=%q", offending)
}
