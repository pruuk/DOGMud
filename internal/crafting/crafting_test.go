package crafting

import (
	"strings"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// seedRegistry populates the in-memory registry for tests without disk access.
func seedRegistry() {
	allRecipes = map[string]*RecipeSpec{
		"iron-dagger": {
			RecipeId:     "iron-dagger",
			Name:         "Iron Dagger",
			Skill:        "blacksmithing",
			SkillMinimum: 0,
			Station:      "forge",
			TimeRounds:   3,
			Ingredients: []RecipeIngredient{
				{ItemTag: "iron-ingot", Quantity: 1},
				{ItemTag: "leather-strip", Quantity: 1},
			},
			Output:         RecipeOutput{ItemId: 10005, Quantity: 1},
			SuccessMessage: "You hammer the iron into shape.",
			FailureMessage: "The iron cracks.",
		},
		"iron-buckler": {
			RecipeId:     "iron-buckler",
			Name:         "Iron Buckler",
			Skill:        "blacksmithing",
			SkillMinimum: 5,
			Station:      "forge",
			TimeRounds:   4,
			Ingredients: []RecipeIngredient{
				{ItemTag: "iron-ingot", Quantity: 2},
				{ItemTag: "wooden-plank", Quantity: 1},
			},
			Output:         RecipeOutput{ItemId: 20010, Quantity: 1},
			SuccessMessage: "You beat the iron into a shield.",
			FailureMessage: "The iron warps badly.",
		},
		"healing-poultice": {
			RecipeId:     "healing-poultice",
			Name:         "Healing Poultice",
			Skill:        "alchemy",
			SkillMinimum: 1,
			Station:      "alchemy_bench",
			TimeRounds:   2,
			Ingredients: []RecipeIngredient{
				{ItemTag: "healers-root", Quantity: 2},
				{ItemTag: "cloth-strip", Quantity: 1},
			},
			Output:         RecipeOutput{ItemId: 30010, Quantity: 1},
			SuccessMessage: "You grind the roots into cloth.",
			FailureMessage: "The mixture crumbles.",
		},
		"healing-salve": {
			RecipeId:     "healing-salve",
			Name:         "Healing Salve",
			Skill:        "alchemy",
			SkillMinimum: 0,
			Station:      "alchemy_bench",
			TimeRounds:   3,
			Ingredients: []RecipeIngredient{
				{ItemTag: "healers-root", Quantity: 2},
				{ItemTag: "bottle", Quantity: 1},
			},
			Output:         RecipeOutput{ItemId: 30036, Quantity: 1},
			SuccessMessage: "You seal the salve in the bottle.",
			FailureMessage: "The mixture separates.",
		},
	}
}

// makeItem creates a test item with a given ComponentTag, without touching the global registry.
func makeItem(tag string) items.Item {
	return items.Item{Spec: &items.ItemSpec{ComponentTag: tag}}
}

// ─── GetRecipeByOutputItemId ─────────────────────────────────────────────────

func TestGetRecipeByOutputItemId(t *testing.T) {
	seedRegistry()
	recipeByOutputId = nil // force rebuild

	// Should find iron dagger recipe by its output item ID
	recipe := GetRecipeByOutputItemId(10005)
	if recipe == nil {
		t.Fatal("expected to find recipe for item 10005")
	}
	if recipe.RecipeId != "iron-dagger" {
		t.Errorf("expected iron-dagger, got %s", recipe.RecipeId)
	}

	// Should return nil for unknown item ID
	recipe = GetRecipeByOutputItemId(999999)
	if recipe != nil {
		t.Errorf("expected nil for unknown item ID, got %s", recipe.RecipeId)
	}
}

// ─── CalcSuccessChance ────────────────────────────────────────────────────────

// ─── HasIngredients ───────────────────────────────────────────────────────────

func TestHasIngredients(t *testing.T) {
	seedRegistry()
	recipe := allRecipes["iron-dagger"] // needs 1x iron-ingot + 1x leather-strip

	// Empty inventory → missing iron-ingot
	ok, missing := HasIngredients([]items.Item{}, []items.Item{}, recipe)
	if ok {
		t.Error("empty inv: expected false")
	}
	if missing == "" {
		t.Error("empty inv: expected non-empty missing tag")
	}

	// Has iron-ingot but not leather-strip
	inv := []items.Item{makeItem("iron-ingot")}
	ok, missing = HasIngredients(inv, []items.Item{}, recipe)
	if ok {
		t.Error("missing leather-strip: expected false")
	}
	if missing != "leather-strip" {
		t.Errorf("missing tag: want leather-strip, got %q", missing)
	}

	// Has both → success
	inv = []items.Item{makeItem("iron-ingot"), makeItem("leather-strip")}
	ok, missing = HasIngredients(inv, []items.Item{}, recipe)
	if !ok {
		t.Errorf("exact match: expected true, missing=%q", missing)
	}

	// Short count for iron-buckler (needs 2x iron-ingot)
	buckler := allRecipes["iron-buckler"]
	inv = []items.Item{makeItem("iron-ingot"), makeItem("wooden-plank")}
	ok, missing = HasIngredients(inv, []items.Item{}, buckler)
	if ok {
		t.Error("only 1 iron-ingot for buckler: expected false")
	}
	if missing != "iron-ingot" {
		t.Errorf("missing tag: want iron-ingot, got %q", missing)
	}

	// Exactly 2x iron-ingot + 1x wooden-plank → success
	inv = []items.Item{makeItem("iron-ingot"), makeItem("iron-ingot"), makeItem("wooden-plank")}
	ok, _ = HasIngredients(inv, []items.Item{}, buckler)
	if !ok {
		t.Error("2x iron-ingot + wooden-plank: expected true")
	}
}

// ─── ConsumeIngredients ───────────────────────────────────────────────────────

func TestConsumeIngredients(t *testing.T) {
	seedRegistry()
	recipe := allRecipes["iron-dagger"] // consumes 1x iron-ingot + 1x leather-strip

	extra := makeItem("other-item")
	inv := []items.Item{
		makeItem("iron-ingot"),
		makeItem("leather-strip"),
		extra,
		makeItem("iron-ingot"), // extra iron-ingot should NOT be consumed
	}

	result, _ := ConsumeIngredients(inv, []items.Item{}, recipe)

	if len(result) != 2 {
		t.Errorf("expected 2 items remaining, got %d", len(result))
	}

	// The extra iron-ingot and the other-item should remain
	tagCount := make(map[string]int)
	for _, it := range result {
		tagCount[it.GetSpec().ComponentTag]++
	}
	if tagCount["iron-ingot"] != 1 {
		t.Errorf("expected 1 remaining iron-ingot, got %d", tagCount["iron-ingot"])
	}
	if tagCount["other-item"] != 1 {
		t.Errorf("expected 1 remaining other-item, got %d", tagCount["other-item"])
	}
	if tagCount["leather-strip"] != 0 {
		t.Errorf("leather-strip should have been consumed, got %d", tagCount["leather-strip"])
	}
}

// ─── FindRecipeByName ─────────────────────────────────────────────────────────

func TestFindRecipeByName(t *testing.T) {
	seedRegistry()

	// Exact match
	r := FindRecipeByName("Iron Dagger")
	if r == nil || r.RecipeId != "iron-dagger" {
		t.Error("exact name: expected iron-dagger")
	}

	// Case-insensitive
	r = FindRecipeByName("iron dagger")
	if r == nil || r.RecipeId != "iron-dagger" {
		t.Error("lowercase: expected iron-dagger")
	}

	// Partial substring
	r = FindRecipeByName("poultice")
	if r == nil || r.RecipeId != "healing-poultice" {
		t.Error("partial 'poultice': expected healing-poultice")
	}

	// No match
	r = FindRecipeByName("nonexistent recipe xyz")
	if r != nil {
		t.Error("no match: expected nil")
	}
}

// ─── GetStarterRecipes ───────────────────────────────────────────────────────

func TestGetStarterRecipes(t *testing.T) {
	seedRegistry()

	starters := GetStarterRecipes()

	// iron-dagger (SkillMinimum=0) should be a starter
	if _, ok := starters["iron-dagger"]; !ok {
		t.Error("expected iron-dagger in starter recipes")
	}
	// healing-poultice (SkillMinimum=1) should NOT be a starter
	if _, ok := starters["healing-poultice"]; ok {
		t.Error("healing-poultice should not be a starter recipe (SkillMinimum=1)")
	}
	// iron-buckler (SkillMinimum=5) should NOT be a starter
	if _, ok := starters["iron-buckler"]; ok {
		t.Error("iron-buckler should not be a starter recipe (SkillMinimum=5)")
	}
	// All values should be 1
	for id, v := range starters {
		if v != 1 {
			t.Errorf("starter %q value = %d, want 1", id, v)
		}
	}
}

// ─── GetEligibleRecipes ──────────────────────────────────────────────────────

func TestGetEligibleRecipes(t *testing.T) {
	seedRegistry()

	// Player knows iron-dagger and healing-poultice, has blacksmithing=5, alchemy=0
	known := map[string]int{
		"iron-dagger":      1,
		"healing-poultice": 1,
	}
	skills := map[string]int{
		"blacksmithing": 5,
		"alchemy":       0,
	}

	eligible := GetEligibleRecipes(known, skills, "blacksmithing")

	// iron-buckler (SkillMinimum=5, blacksmithing) should be eligible
	found := false
	for _, id := range eligible {
		if id == "iron-buckler" {
			found = true
		}
		// Known recipes should never appear
		if id == "iron-dagger" || id == "healing-poultice" {
			t.Errorf("known recipe %q should not be eligible", id)
		}
	}
	if !found {
		t.Error("expected iron-buckler to be eligible")
	}

	// If skill is too low, nothing should be eligible
	skills["blacksmithing"] = 3
	eligible = GetEligibleRecipes(known, skills, "blacksmithing")
	for _, id := range eligible {
		if id == "iron-buckler" {
			t.Error("iron-buckler should not be eligible with blacksmithing=3")
		}
	}

	// Recipes from a different skill should never appear when filtering by blacksmithing
	skills["blacksmithing"] = 5
	eligible = GetEligibleRecipes(known, skills, "blacksmithing")
	for _, id := range eligible {
		if r := GetRecipe(id); r != nil && r.Skill != "blacksmithing" {
			t.Errorf("recipe %q (skill=%s) should not appear when filtering for blacksmithing", id, r.Skill)
		}
	}

	// If everything is known, nothing eligible
	allKnown := map[string]int{
		"iron-dagger":      1,
		"healing-poultice": 1,
		"iron-buckler":     1,
	}
	eligible = GetEligibleRecipes(allKnown, map[string]int{"blacksmithing": 50, "alchemy": 50}, "blacksmithing")
	if len(eligible) != 0 {
		t.Errorf("all known: expected 0 eligible, got %d", len(eligible))
	}
}

// #692: an enchant with time_rounds <= 0 took the instant-craft branch,
// which consumes the ingredients and makes the output item without applying
// the enchant. No shipped recipe does it (all have 3 or more); the load now
// refuses one, so none can be authored by accident.
func TestRecipeValidateRefusesAnInstantEnchant(t *testing.T) {
	r := RecipeSpec{RecipeId: "instant-enchant", Name: "Instant", Skill: "enchanting",
		EnchantType: "keen", TargetType: "weapon", TimeRounds: 0}
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "time_rounds") {
		t.Fatalf("an enchant with time_rounds 0 must fail the load naming time_rounds, got %v", err)
	}
	r.TimeRounds = 3
	if err := r.Validate(); err != nil && strings.Contains(err.Error(), "time_rounds") {
		t.Fatalf("a timed enchant passes the time_rounds rule, got %v", err)
	}
}

func TestRecipeValidateRejectsUnknownToken(t *testing.T) {
	r := RecipeSpec{RecipeId: "test-recipe", SuccessMessage: "You forge {sorce} a blade."}
	problems := r.ValidateNarrationTokens()
	if len(problems) == 0 {
		t.Fatal("expected {sorce} to be reported as an unknown token")
	}
}

// ─── CE-3 Stage 2: MaterialCategory Validation & Unified Bounded Slot Matcher ─

func TestRecipeValidate_MaterialCategoryRules(t *testing.T) {
	base := func(ings []RecipeIngredient) RecipeSpec {
		return RecipeSpec{
			RecipeId:       "ce3-test-recipe",
			Name:           "CE3 Test Recipe",
			Skill:          "blacksmithing",
			Output:         RecipeOutput{ItemId: 10001, Quantity: 1},
			Ingredients:    ings,
			SuccessMessage: "You forge the item.",
			FailureMessage: "You ruin the item.",
		}
	}

	t.Run("accepts valid MaterialCategory slot", func(t *testing.T) {
		r := base([]RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 2}})
		if err := r.Validate(); err != nil {
			t.Fatalf("expected valid MaterialCategory recipe, got %v", err)
		}
	})

	t.Run("rejects ingredient with both ItemTag and MaterialCategory", func(t *testing.T) {
		r := base([]RecipeIngredient{{ItemTag: "iron-ingot", MaterialCategory: "refined_metal", Quantity: 1}})
		if err := r.Validate(); err == nil {
			t.Fatal("expected error when both ItemTag and MaterialCategory are set")
		}
	})

	t.Run("rejects ingredient with neither ItemTag nor MaterialCategory", func(t *testing.T) {
		r := base([]RecipeIngredient{{Quantity: 1}})
		if err := r.Validate(); err == nil {
			t.Fatal("expected error when neither ItemTag nor MaterialCategory is set")
		}
	})

	t.Run("rejects unknown MaterialCategory", func(t *testing.T) {
		r := base([]RecipeIngredient{{MaterialCategory: "bogus_metal", Quantity: 1}})
		if err := r.Validate(); err == nil {
			t.Fatal("expected error for unknown MaterialCategory")
		}
	})
}

func TestMatchIngredientSlots_CheapestQualityFirst(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94001: {
			ItemId:             94001,
			Name:               "Iron Ingot",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal"},
		},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId:    "test-cheapest-quality",
		Name:        "Test Cheapest Quality",
		Skill:       "blacksmithing",
		Ingredients: []RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 1}},
	}

	// Put Fine first, Standard second, Poor third in inventory.
	inv := []items.Item{
		{ItemId: 94001, MaterialQuality: items.QualityFine},
		{ItemId: 94001, MaterialQuality: items.QualityStandard},
		{ItemId: 94001, MaterialQuality: items.QualityPoor},
	}

	picked := SelectIngredients(inv, nil, recipe)
	if len(picked) != 1 || picked[0].MaterialQuality != items.QualityPoor {
		t.Fatalf("expected QualityPoor to be selected first, got %+v", picked)
	}

	// Consume Poor, then Standard must be selected before Fine.
	remInv, remComp := ConsumeIngredients(inv, nil, recipe)
	if len(remInv) != 2 || len(remComp) != 0 {
		t.Fatalf("expected 2 remaining items in inv, got %d", len(remInv))
	}
	picked2 := SelectIngredients(remInv, nil, recipe)
	if len(picked2) != 1 || picked2[0].MaterialQuality != items.QualityStandard {
		t.Fatalf("expected QualityStandard to be selected second, got %+v", picked2)
	}
}

func TestMatchIngredientSlots_ExactItemTagBeforeMaterialCategory(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94010: {
			ItemId:             94010,
			Name:               "Iron Ingot",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "iron-ingot",
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal"},
		},
		94011: {
			ItemId:             94011,
			Name:               "Steel Ingot",
			Type:               items.Object,
			IsComponent:        true,
			ComponentTag:       "steel-ingot",
			MaterialTier:       2,
			Value:              10,
			MaterialCategories: []string{"refined_metal"},
		},
	})
	defer restore()

	// MaterialCategory listed BEFORE ItemTag; Iron Ingot is cheaper (T1) than
	// Steel Ingot (T2), but ItemTag must claim Iron Ingot first so the recipe
	// succeeds instead of starving the exact-tag slot.
	recipe := &RecipeSpec{
		RecipeId: "test-tag-priority",
		Name:     "Tag Priority",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{ItemTag: "iron-ingot", Quantity: 1},
		},
	}

	inv := []items.Item{{ItemId: 94010}, {ItemId: 94011}}
	ok, missing := HasIngredients(inv, nil, recipe)
	if !ok || missing != "" {
		t.Fatalf("expected recipe to succeed with exact-tag priority, got ok=%v missing=%q", ok, missing)
	}
	picked := SelectIngredients(inv, nil, recipe)
	if len(picked) != 2 {
		t.Fatalf("expected 2 picked items, got %d", len(picked))
	}
	if picked[0].ItemId != 94011 || picked[1].ItemId != 94010 {
		t.Errorf("expected category slot=94011 and tag slot=94010, got [%d, %d]", picked[0].ItemId, picked[1].ItemId)
	}
}

func TestMatchIngredientSlots_MultiCategoryNoStarvationRegardlessOfOrder(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94020: {
			ItemId:             94020,
			Name:               "Gilded Bar",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal", "inlay"},
		},
		94021: {
			ItemId:             94021,
			Name:               "Plain Bar",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       2,
			Value:              10,
			MaterialCategories: []string{"refined_metal"},
		},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId: "test-multi-cat",
		Name:     "Multi Cat",
		Skill:    "jewelcrafting",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
			{MaterialCategory: "inlay", Quantity: 1},
		},
	}

	for _, order := range [][]items.Item{
		{{ItemId: 94020}, {ItemId: 94021}},
		{{ItemId: 94021}, {ItemId: 94020}},
	} {
		ok, missing := HasIngredients(order, nil, recipe)
		if !ok || missing != "" {
			t.Fatalf("multi-category inventory failed for order %+v: missing=%q", order, missing)
		}
		picked := SelectIngredients(order, nil, recipe)
		if len(picked) != 2 {
			t.Fatalf("expected 2 picked items, got %d", len(picked))
		}
	}
}

func TestMatchIngredientSlots_CategoryUniqueCap(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94030: {
			ItemId:             94030,
			Name:               "Star Metal A",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       items.MaterialTierUnique,
			Value:              5000,
			MaterialCategories: []string{"refined_metal"},
		},
		94031: {
			ItemId:             94031,
			Name:               "Star Metal B",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       items.MaterialTierUnique,
			Value:              5000,
			MaterialCategories: []string{"refined_metal"},
		},
		94032: {
			ItemId:             94032,
			Name:               "Iron Ingot",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal"},
		},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId:    "test-unique-cat",
		Name:        "Unique Cat",
		Skill:       "blacksmithing",
		Ingredients: []RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 2}},
	}

	// 1 T6 + 1 lower-tier succeeds.
	if ok, missing := HasIngredients([]items.Item{{ItemId: 94030}, {ItemId: 94032}}, nil, recipe); !ok || missing != "" {
		t.Fatalf("expected 1 T6 + 1 T1 to succeed, got ok=%v missing=%q", ok, missing)
	}

	// 2 copies of the SAME T6 ItemId must be rejected.
	if ok, missing := HasIngredients([]items.Item{{ItemId: 94030}, {ItemId: 94030}}, nil, recipe); ok || missing != "refined_metal" {
		t.Fatalf("expected 2 copies of the same T6 ItemId to be rejected with missing=refined_metal, got ok=%v missing=%q", ok, missing)
	}

	// 2 DISTINCT T6 ItemIds succeed (max 1 of any particular Unique ItemId per recipe).
	if ok, missing := HasIngredients([]items.Item{{ItemId: 94030}, {ItemId: 94031}}, nil, recipe); !ok || missing != "" {
		t.Fatalf("expected 2 distinct T6 ItemIds to succeed, got ok=%v missing=%q", ok, missing)
	}
}

func TestMatchIngredientSlots_CarriedOnlyFastPathDoesNotPullStorage(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94040: {
			ItemId:             94040,
			Name:               "Iron Ingot",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal"},
		},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId:    "test-carried-fast-path",
		Name:        "Carried Fast Path",
		Skill:       "blacksmithing",
		Ingredients: []RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 1}},
	}

	carried := []items.Item{{ItemId: 94040, MaterialQuality: items.QualityFine}}
	storage := []items.Item{{ItemId: 94040, MaterialQuality: items.QualityPoor}}

	pull, complete := PlanStoragePull(recipe, carried, nil, storage, "Hero")
	if !complete {
		t.Fatal("expected recipe to be complete from carried items")
	}
	if len(pull) != 0 {
		t.Fatalf("carried-only fast path must NOT pull from storage even when storage has cheaper items, pulled %+v", pull)
	}
}

func TestMatchIngredientSlots_LegacyStoneAndClothUnchanged(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94050: {ItemId: 94050, Name: "Weighted Stone", Type: items.Object, ComponentTag: "stone", Value: 2},
		94051: {ItemId: 94051, Name: "Cloth Scrap", Type: items.Object, ComponentTag: "cloth", Value: 2},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId: "test-legacy-tags",
		Name:     "Legacy Tags",
		Skill:    "tailoring",
		Ingredients: []RecipeIngredient{
			{ItemTag: "stone", Quantity: 1},
			{ItemTag: "cloth", Quantity: 1},
		},
	}

	inv := []items.Item{{ItemId: 94050}, {ItemId: 94051}}
	if ok, missing := HasIngredients(inv, nil, recipe); !ok || missing != "" {
		t.Fatalf("legacy stone/cloth tags must keep working, got ok=%v missing=%q", ok, missing)
	}
}

func TestMatchIngredientSlots_SkillCheckAndOwnComponentsWithCategory(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94060: {
			ItemId:             94060,
			Name:               "Wild Venison",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"raw_meat"},
		},
		94061: {
			ItemId:             94061,
			Name:               "Forged Blade Blank",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              10,
			MaterialCategories: []string{"comp_blade"},
		},
	})
	defer restore()

	origRecipes := allRecipes
	defer func() {
		allRecipes = origRecipes
		ResetCraftableComponentTagsForTest()
	}()
	allRecipes = map[string]*RecipeSpec{
		"cat-roast": {
			RecipeId:    "cat-roast",
			Name:        "Cat Roast",
			Skill:       "cooking",
			Ingredients: []RecipeIngredient{{MaterialCategory: "raw_meat", Quantity: 1}},
			Output:      RecipeOutput{ItemId: 94062, Quantity: 1},
		},
		"make-blade-blank": {
			RecipeId:    "make-blade-blank",
			Name:        "Make Blade Blank",
			Skill:       "blacksmithing",
			Ingredients: []RecipeIngredient{{MaterialCategory: "refined_metal", Quantity: 1}},
			Output:      RecipeOutput{ItemId: 94061, Quantity: 1},
		},
		"assemble-sword": {
			RecipeId:             "assemble-sword",
			Name:                 "Assemble Sword",
			Skill:                "blacksmithing",
			RequireOwnComponents: true,
			Ingredients:          []RecipeIngredient{{MaterialCategory: "comp_blade", Quantity: 1}},
			Output:               RecipeOutput{ItemId: 94063, Quantity: 1},
		},
	}
	ResetCraftableComponentTagsForTest()

	if !IsIngredientForSkill(items.Item{ItemId: 94060}, "cooking") {
		t.Error("expected raw_meat item to satisfy IsIngredientForSkill for cooking")
	}
	if IsIngredientForSkill(items.Item{ItemId: 94060}, "blacksmithing") {
		t.Error("raw_meat item must not match blacksmithing")
	}

	foreignBlade := items.Item{ItemId: 94061, MakerName: "OtherSmith"}
	ownBlade := items.Item{ItemId: 94061, MakerName: "Hero"}
	if ok, name := CheckOwnComponents(allRecipes["assemble-sword"], []items.Item{foreignBlade}, nil, "Hero"); ok || name != "Forged Blade Blank" {
		t.Errorf("expected foreign MaterialCategory-only component to be rejected, got ok=%v name=%q", ok, name)
	}
	if ok, name := CheckOwnComponents(allRecipes["assemble-sword"], []items.Item{ownBlade}, nil, "Hero"); !ok || name != "" {
		t.Errorf("expected crafter's own MaterialCategory-only component to be accepted, got ok=%v name=%q", ok, name)
	}
	if ok, missing := HasIngredientsWithStorage(nil, nil, []items.Item{foreignBlade}, allRecipes["assemble-sword"], "Hero"); ok || missing != "comp_blade" {
		t.Errorf("expected storage foreign MaterialCategory-only component to be skipped with missing=comp_blade, got ok=%v missing=%q", ok, missing)
	}
	if ok, missing := HasIngredientsWithStorage(nil, nil, []items.Item{foreignBlade, ownBlade}, allRecipes["assemble-sword"], "Hero"); !ok || missing != "" {
		t.Errorf("expected storage own MaterialCategory-only component to be used when foreign is skipped, got ok=%v missing=%q", ok, missing)
	}
}

func TestMatchIngredientSlots_BoundedBacktrackStress(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94070: {
			ItemId:             94070,
			Name:               "Universal Alloy",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal", "inlay", "whetstone", "laminate"},
		},
		94071: {
			ItemId:             94071,
			Name:               "Unique Relic",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       items.MaterialTierUnique,
			Value:              5000,
			MaterialCategories: []string{"cut_gem", "inlay", "refined_metal", "whetstone"},
		},
	})
	defer restore()

	// 12 overlapping multi-category slots, but the last 2 require cut_gem and
	// only T6 items carry cut_gem -> unsatisfiable under max-1 Unique cap,
	// forcing deep backtracking across 50 items.
	recipe := &RecipeSpec{
		RecipeId: "stress-recipe",
		Name:     "Stress Recipe",
		Skill:    "jewelcrafting",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 3},
			{MaterialCategory: "inlay", Quantity: 3},
			{MaterialCategory: "whetstone", Quantity: 2},
			{MaterialCategory: "laminate", Quantity: 2},
			{MaterialCategory: "cut_gem", Quantity: 2},
		},
	}

	inv := make([]items.Item, 0, 50)
	for range 40 {
		inv = append(inv, items.Item{ItemId: 94070})
	}
	for range 10 {
		inv = append(inv, items.Item{ItemId: 94071})
	}

	start := time.Now()
	ok, missing := HasIngredients(inv, nil, recipe)
	elapsed := time.Since(start)
	if ok {
		t.Fatal("expected stress recipe to be unsatisfiable (needs 2 cut_gem, all cut_gem are T6)")
	}
	if missing != "cut_gem" {
		t.Errorf("expected missing=cut_gem, got %q", missing)
	}
	if elapsed > 20*time.Millisecond {
		t.Errorf("bounded slot matcher took too long: %v (expected sub-millisecond)", elapsed)
	}
}

func TestMatchIngredientSlots_StackedItemsDFSPruningFindsValidAssignment(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94080: {
			ItemId:             94080,
			Name:               "Iron Ingot",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       1,
			Value:              5,
			MaterialCategories: []string{"refined_metal", "inlay"},
		},
		94081: {
			ItemId:             94081,
			Name:               "Steel Ingot",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       2,
			Value:              15,
			MaterialCategories: []string{"refined_metal"},
		},
		94082: {
			ItemId:             94082,
			Name:               "Star Inlay",
			Type:               items.Object,
			IsComponent:        true,
			MaterialTier:       items.MaterialTierUnique,
			Value:              5000,
			MaterialCategories: []string{"inlay"},
		},
	})
	defer restore()

	// 50 identical stacked T1 items [refined_metal, inlay] + 1 T2 [refined_metal]
	// + 2 identical T6 [inlay]. Recipe needs 5 refined_metal + 47 inlay = 52 units.
	// Valid assignment: 4x T1 + 1x T2 for refined_metal; 46x T1 + 1x T6 for inlay.
	// Without suffix bounds + equivalence-class deduplication, trying 5x T1 first
	// would exhaust maxBacktrackSteps across the 50 identical stacked items.
	recipe := &RecipeSpec{
		RecipeId: "stacked-overlap-recipe",
		Name:     "Stacked Overlap Recipe",
		Skill:    "blacksmithing",
		Ingredients: []RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 5},
			{MaterialCategory: "inlay", Quantity: 47},
		},
	}

	inv := make([]items.Item, 0, 53)
	for range 50 {
		inv = append(inv, items.Item{ItemId: 94080})
	}
	inv = append(inv, items.Item{ItemId: 94081})
	inv = append(inv, items.Item{ItemId: 94082}, items.Item{ItemId: 94082})

	start := time.Now()
	picked := SelectIngredients(inv, nil, recipe)
	elapsed := time.Since(start)
	if len(picked) != 52 {
		t.Fatalf("SelectIngredients picked %d items, want 52 (DFS pruning should find valid assignment without exhausting maxBacktrackSteps)", len(picked))
	}
	if err := ValidateConsumedUniqueMaterials(picked); err != nil {
		t.Fatalf("picked items violated unique material cap: %v", err)
	}
	if elapsed > 20*time.Millisecond {
		t.Errorf("DFS pruning took too long: %v", elapsed)
	}
}

func TestRecipeIngredient_DisplayName(t *testing.T) {
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{
		94090: {ItemId: 94090, Name: "Healer's Root", ComponentTag: "healers-root"},
		94091: {ItemId: 94091, Name: "Tanned Hide", ComponentTag: "leather"},
	})
	defer restore()

	recipe := &RecipeSpec{
		RecipeId: "display-name-test",
		Ingredients: []RecipeIngredient{
			{ItemTag: "healers-root", Quantity: 1},
			{MaterialCategory: "comp_blade", Quantity: 1},
			{MaterialCategory: "comp_enchant_vessel", Quantity: 1},
			{MaterialCategory: "leather", Quantity: 1},
		},
	}

	if got := recipe.Ingredients[0].DisplayName(); got != "Healer's Root" {
		t.Errorf("ItemTag DisplayName = %q, want %q", got, "Healer's Root")
	}
	if got := recipe.Ingredients[1].DisplayName(); got != "blade" {
		t.Errorf("comp_blade DisplayName = %q, want %q", got, "blade")
	}
	if got := recipe.Ingredients[2].DisplayName(); got != "enchant vessel" {
		t.Errorf("comp_enchant_vessel DisplayName = %q, want %q", got, "enchant vessel")
	}
	// Bare MaterialCategory "leather" must NOT resolve to single item "Tanned Hide".
	if got := recipe.Ingredients[3].DisplayName(); got != "leather" {
		t.Errorf("leather MaterialCategory DisplayName = %q, want %q", got, "leather")
	}
	if got := recipe.IngredientDisplayName("comp_blade"); got != "blade" {
		t.Errorf("IngredientDisplayName(comp_blade) = %q, want %q", got, "blade")
	}
	if got := recipe.IngredientDisplayName("leather"); got != "leather" {
		t.Errorf("IngredientDisplayName(leather) = %q, want %q", got, "leather")
	}
}
