package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedCraftSelectionActor(t *testing.T, station string) (*users.UserRecord, *rooms.Room, Actor) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		0: {SpeciesId: 0, Name: "Human", Size: species.Medium, Selectable: true},
	}))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"city": {BiomeId: "city", Lamp: rooms.LampPtr(90)},
	}))
	const roomId = 9350
	const userId = 9351
	room := &rooms.Room{RoomId: roomId, Biome: "city", Station: station}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{roomId: room}, map[string]*rooms.ZoneConfig{}))

	u := users.NewTestUser(userId, "smith", "Smith", 99351)
	u.Character = characters.New()
	u.Character.Name = "Smith"
	u.Character.RoomId = roomId
	u.Character.SetUserId(userId)
	u.Character.KnownRecipes = map[string]int{}
	u.Character.Skills = map[string]int{"blacksmithing": 60, string(skills.Salvage): 50}
	u.Character.Stats.Strength.Base = 100
	u.Character.Stats.Perception.Base = 100
	u.Character.RecalculateStats()
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{userId: u}))
	room.AddPlayer(userId)

	return u, room, NewUserActorInRoom(u, room)
}

func pinActionsCraftConfig(t *testing.T, forceSuccess bool, recoveryChance float64) {
	t.Helper()
	cfg := configs.GetConfig()
	if forceSuccess {
		cfg.Balance.CraftBaseDifficulty = 1
	} else {
		cfg.Balance.CraftBaseDifficulty = 1000000
	}
	cfg.Balance.CraftSkillMinWeight = 0
	cfg.Balance.SkillWeight = 5
	cfg.Balance.CraftFloor = configs.ConfigFloat(1e-12)
	cfg.Balance.SalvageFloor = configs.ConfigFloat(1e-12)
	cfg.Balance.CraftComponentFloor = 0.50
	cfg.Balance.CraftComponentCeiling100 = 1.50
	cfg.Balance.CraftComponentGain125 = 0.05
	cfg.Balance.CraftAssemblyFloor = 0.75
	cfg.Balance.CraftAssemblyCeiling100 = 1.25
	cfg.Balance.CraftAssemblyGain125 = 0.05
	cfg.Balance.CraftMarginGainSlope = 0.35
	cfg.Balance.CraftMarginLossSlope = 0.25
	cfg.Balance.CraftRuinBelowBaseValue = false
	cfg.Balance.CraftFailSalvageRecoveryChance = configs.ConfigFloat(recoveryChance)
	cfg.Balance.CraftFailComponentValueDecay = 0.75
	if recoveryChance >= 1.0 {
		cfg.Balance.SalvageMaterialRetainChance = 1.0
		cfg.Balance.SalvageMaterialDowngradeChance = 0.0
		cfg.Balance.SalvageMaterialBrickChance = 0.0
	} else {
		cfg.Balance.SalvageMaterialRetainChance = 0.0
		cfg.Balance.SalvageMaterialDowngradeChance = 0.0
		cfg.Balance.SalvageMaterialBrickChance = 1.0
	}
	cfg.Balance.CraftMinDamageMultiplier = 0.50
	cfg.Balance.CraftMinSpellDamageMultiplier = 0.50
	cfg.Balance.CraftMaxStatPenalty = -5
	cfg.Balance.LootBudgetScalar = 7.0
	cfg.Balance.GoldPerAffixPoint = 3.0
	configs.SetConfigForTest(t, cfg)
}

func TestSelectedMaterialsConverterRoundTrip(t *testing.T) {
	assert.Nil(t, SelectedMaterialsFromChoices(nil))
	assert.Nil(t, SelectedMaterialsFromChoices([]crafting.IngredientChoiceKey{}))
	assert.Nil(t, ChoicesFromSelectedMaterials(nil))
	assert.Nil(t, ChoicesFromSelectedMaterials([]activity.SelectedMaterial{}))

	orig := []crafting.IngredientChoiceKey{
		{
			ItemId:          93501,
			MaterialQuality: items.QualityStandard,
			MakerName:       "",
			ItemUuid:        "",
		},
		{
			ItemId:          93502,
			MaterialQuality: items.QualityPoor,
			MakerName:       "Master Oren",
			ItemUuid:        "",
		},
		{
			ItemId:          93503,
			MaterialQuality: items.QualityFine,
			MakerName:       "Lady Vex, the Bold",
			ItemUuid:        "11111111-2222-3333-4444-555555555555",
		},
	}

	mats := SelectedMaterialsFromChoices(orig)
	require.Len(t, mats, len(orig))
	assert.Equal(t, "", mats[0].MaterialQuality)
	assert.Equal(t, "poor", mats[1].MaterialQuality)
	assert.Equal(t, "fine", mats[2].MaterialQuality)

	roundTripped := ChoicesFromSelectedMaterials(mats)
	assert.Equal(t, orig, roundTripped)
}

func TestValidateCraftPreconditions(t *testing.T) {
	const recId = "ce6b-precond-recipe"
	recipe := &crafting.RecipeSpec{
		RecipeId:     recId,
		Name:         "Precond Blade",
		Skill:        "blacksmithing",
		SkillMinimum: 40,
		Station:      "forge",
		TimeRounds:   3,
	}

	t.Run("happy path populates recipe metadata", func(t *testing.T) {
		u, _, actor := seedCraftSelectionActor(t, "forge")
		u.Character.KnownRecipes[recId] = 1
		u.Character.Skills["blacksmithing"] = 55

		res := ValidateCraftPreconditions(actor, recipe)
		assert.False(t, res.CannotSee)
		assert.False(t, res.AlreadyCrafting)
		assert.False(t, res.RecipeNotKnown)
		assert.False(t, res.SkillTooLow)
		assert.False(t, res.WrongStation)
		assert.Equal(t, "Precond Blade", res.RecipeName)
		assert.Equal(t, "blacksmithing", res.SkillName)
		assert.Equal(t, 55, res.SkillLevel)
		assert.Equal(t, 40, res.SkillMinimum)
		assert.Equal(t, 3, res.TimeRounds)
		assert.Equal(t, recipe, res.Recipe)
	})

	t.Run("checks RecipeNotKnown, SkillTooLow, WrongStation, AlreadyCrafting", func(t *testing.T) {
		u, _, actor := seedCraftSelectionActor(t, "")
		resUnknown := ValidateCraftPreconditions(actor, recipe)
		assert.True(t, resUnknown.RecipeNotKnown)

		u.Character.KnownRecipes[recId] = 1
		u.Character.Skills["blacksmithing"] = 10
		resLow := ValidateCraftPreconditions(actor, recipe)
		assert.True(t, resLow.SkillTooLow)
		assert.Equal(t, 10, resLow.SkillLevel)

		u.Character.Skills["blacksmithing"] = 55
		resStation := ValidateCraftPreconditions(actor, recipe)
		assert.True(t, resStation.WrongStation)
		assert.Equal(t, GenericStationName, resStation.StationNeeded)

		require.NoError(t, u.Character.Activity.TransitionToCrafting(
			activity.CraftingData{RecipeId: recId, RoundsTotal: 2},
			state.TransitionReason{Trigger: activity.TriggerCraftBegin},
		))
		resBusy := ValidateCraftPreconditions(actor, recipe)
		assert.True(t, resBusy.AlreadyCrafting)
	})
}

func TestInitiateCraftWithChoices_InstantCraftConsumesChosenOverCheaper(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93501,
		Name:               "Iron Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       1,
		Value:              20,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93502,
		Name:               "Mithril Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       4,
		Value:              200,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      93503,
		Name:        "Instant Selection Blade",
		Type:        items.Object,
		IsComponent: true,
		Value:       120,
	})

	const recId = "ce6b-instant-selection-blade"
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:   recId,
		Name:       "Instant Selection Blade",
		Skill:      "blacksmithing",
		Stage:      crafting.StageComponent,
		TimeRounds: 0,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output:         crafting.RecipeOutput{ItemId: 93503, Quantity: 1},
		SuccessMessage: "You forge a blade.",
		FailureMessage: "The blade cracks.",
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

	hasItemId := func(ch *characters.Character, itemId int) bool {
		for _, it := range ch.Items {
			if it.ItemId == itemId {
				return true
			}
		}
		for _, it := range ch.ComponentItems {
			if it.ItemId == itemId {
				return true
			}
		}
		return false
	}

	t.Run("instant success consumes chosen Mithril and leaves cheaper Iron intact", func(t *testing.T) {
		pinActionsCraftConfig(t, true, 0.0)
		u, _, actor := seedCraftSelectionActor(t, "forge")
		u.Character.KnownRecipes[recId] = 1
		u.Character.Stats.Strength.Base = 500
		u.Character.RecalculateStats()

		iron := items.New(93501)
		mithril := items.New(93502)
		mithril.MaterialQuality = items.QualityFine
		u.Character.StoreItem(iron)
		u.Character.StoreItem(mithril)

		choice := crafting.ChoiceKeyForItem(mithril)
		res := InitiateCraftWithChoices(actor, "Instant Selection Blade", []crafting.IngredientChoiceKey{choice})
		require.True(t, res.ImmediateComplete, "expected immediate success, got %+v", res)
		assert.True(t, hasItemId(u.Character, 93501), "cheaper Iron Ingot must remain untouched")
		assert.False(t, hasItemId(u.Character, 93502), "chosen Mithril Ingot must be consumed")
		assert.True(t, hasItemId(u.Character, 93503), "output blade must be produced")
	})

	t.Run("instant staged failure consumes chosen Mithril and leaves cheaper Iron intact", func(t *testing.T) {
		pinActionsCraftConfig(t, false, 0.0)
		u, _, actor := seedCraftSelectionActor(t, "forge")
		u.Character.KnownRecipes[recId] = 1

		iron := items.New(93501)
		mithril := items.New(93502)
		mithril.MaterialQuality = items.QualityFine
		u.Character.StoreItem(iron)
		u.Character.StoreItem(mithril)

		choice := crafting.ChoiceKeyForItem(mithril)
		res := InitiateCraftWithChoices(actor, "Instant Selection Blade", []crafting.IngredientChoiceKey{choice})
		require.True(t, res.ImmediateFailed, "expected staged instant failure, got %+v", res)
		assert.True(t, hasItemId(u.Character, 93501), "cheaper Iron Ingot must remain untouched on failure")
		assert.False(t, hasItemId(u.Character, 93502), "chosen Mithril Ingot must be consumed on failure")
		assert.False(t, hasItemId(u.Character, 93503), "output blade must not be produced on failure")
	})
}

func TestInitiateCraftWithChoices_MultiRoundStoresSelectedMaterials(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93511,
		Name:               "Multi Iron Ingot",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       1,
		Value:              20,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:             93512,
		Name:               "Multi Mithril Blade",
		Type:               items.Object,
		IsComponent:        true,
		MaterialCategories: []string{"refined_metal"},
		MaterialTier:       4,
		Value:              220,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93513,
		Name:   "Multi Round Sword",
		Type:   items.Weapon,
		Value:  300,
	})

	const recId = "ce6b-multi-round-sword"
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:   recId,
		Name:       "Multi Round Sword",
		Skill:      "blacksmithing",
		Stage:      crafting.StageAssembly,
		TimeRounds: 3,
		Ingredients: []crafting.RecipeIngredient{
			{MaterialCategory: "refined_metal", Quantity: 1},
		},
		Output:         crafting.RecipeOutput{ItemId: 93513, Quantity: 1},
		SuccessMessage: "You forge a sword.",
		FailureMessage: "The sword shatters.",
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

	u, _, actor := seedCraftSelectionActor(t, "forge")
	u.Character.KnownRecipes[recId] = 1

	iron := items.New(93511)
	mithrilComp := items.New(93512)
	mithrilComp.MaterialQuality = items.QualityFine
	mithrilComp.MakerName = "Smith"
	mithrilComp.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent}
	u.Character.StoreItem(iron)
	u.Character.StoreItem(mithrilComp)

	choice := crafting.ChoiceKeyForItem(mithrilComp)
	require.NotEmpty(t, choice.ItemUuid, "crafted component choice must preserve UUID")

	res := InitiateCraftWithChoices(actor, "Multi Round Sword", []crafting.IngredientChoiceKey{choice})
	require.True(t, res.Initiated, "expected multi-round craft to initiate, got %+v", res)

	cd, ok := u.Character.Activity.CraftingData()
	require.True(t, ok, "expected CraftingData to be populated")
	require.Len(t, cd.SelectedMaterials, 1)
	assert.Equal(t, activity.SelectedMaterial{
		ItemId:          93512,
		MaterialQuality: "fine",
		MakerName:       "Smith",
		ItemUuid:        mithrilComp.UUID.String(),
	}, cd.SelectedMaterials[0])
}
