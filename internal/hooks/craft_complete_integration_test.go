package hooks

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// pinStage5Config sets deterministic crafting/salvage balance knobs for Stage 5
// integration tests across all 4 craft completion call sites.
func pinStage5Config(t *testing.T, forceSuccess bool, recoveryChance float64) {
	t.Helper()
	pinConfigForTest(t)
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
	} else if recoveryChance <= 0 {
		cfg.Balance.SalvageMaterialRetainChance = 0.0
		cfg.Balance.SalvageMaterialDowngradeChance = 0.0
		cfg.Balance.SalvageMaterialBrickChance = 1.0
	}
	cfg.Balance.CraftMinDamageMultiplier = 0.50
	cfg.Balance.CraftMinSpellDamageMultiplier = 0.50
	cfg.Balance.CraftMaxStatPenalty = -5
	cfg.Balance.LootBudgetScalar = 7.0
	cfg.Balance.GoldPerAffixPoint = 3.0
	cfg.Balance.CrafterEnabled = true
	cfg.Balance.CrafterIngredientReservePct = 0.0
	cfg.Balance.ShopAffixedStockCap = 12
	configs.SetConfigForTest(t, cfg)
}

func TestCraftComplete_PlayerInstant_LegacyAndStaged(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93001,
		Name:         "Quick Herb",
		Type:         items.Object,
		ComponentTag: "ce1-quick-herb",
		Value:        50,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93002,
		Name:   "Quick Poultice",
		Type:   items.Potion,
		Value:  60,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:      93003,
		Name:        "Staged Quick Rivet",
		Type:        items.Object,
		IsComponent: true,
		Value:       40,
	})

	t.Run("legacy instant succeeds without contest", func(t *testing.T) {
		// Even with impossibly high CraftBaseDifficulty, legacy instant (Stage == "" && TimeRounds <= 0)
		// must succeed unconditionally without running a contest.
		pinStage5Config(t, false, 1.0)
		crafter := craftEndedScene(t)
		room := rooms.LoadRoom(craftEndedRoomId)

		const recId = "ce1-int-legacy-instant"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Quick Poultice",
			Skill:          craftEndedSkill,
			Stage:          crafting.StageLegacy,
			TimeRounds:     0,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-quick-herb", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93002, Quantity: 1},
			SuccessMessage: "You mash the herbs into a poultice.",
			FailureMessage: "You ruin the herbs.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		crafter.Character.LearnRecipe(recId)
		crafter.Character.Skills[craftEndedSkill] = 50
		crafter.Character.Stats.Perception.Base = 50000000
		crafter.Character.Stats.Perception.Recalculate()
		crafter.Character.StoreItem(items.New(93001))
		events.DrainQueuedMessagesForTest(craftEndedCrafterId)

		_, err := usercommands.Craft("Quick Poultice", crafter, room, events.CmdNone)
		if err != nil {
			t.Fatalf("usercommands.Craft returned error: %v", err)
		}

		found := false
		for _, it := range crafter.Character.Items {
			if it.ItemId == 93002 {
				found = true
				if it.CraftedData != nil {
					t.Errorf("legacy instant item should have CraftedData == nil, got %+v", it.CraftedData)
				}
			}
		}
		if !found {
			t.Fatalf("expected legacy instant craft to produce item 93002 without contest")
		}
	})

	t.Run("staged instant runs contest and auto-salvages on failure", func(t *testing.T) {
		pinStage5Config(t, false, 1.0)
		crafter := craftEndedScene(t)
		room := rooms.LoadRoom(craftEndedRoomId)
		crafter.Character.Stats.Strength.Base = 100
		crafter.Character.Stats.Perception.Base = 100
		crafter.Character.RecalculateStats()
		crafter.Character.Skills[string(skills.Salvage)] = 500000 // guarantee salvage contest wins against high test CraftBaseDifficulty

		const recId = "ce1-int-staged-instant-fail"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Staged Quick Rivet",
			Skill:          craftEndedSkill,
			Stage:          crafting.StageComponent,
			TimeRounds:     0,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-quick-herb", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93003, Quantity: 1},
			SuccessMessage: "You hammer out a rivet.",
			FailureMessage: "The rivet snaps in the mold.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		crafter.Character.LearnRecipe(recId)
		crafter.Character.Skills[craftEndedSkill] = 50
		crafter.Character.Stats.Perception.Base = 50000000
		crafter.Character.Stats.Perception.Recalculate()
		crafter.Character.StoreItem(items.New(93001))
		events.DrainQueuedMessagesForTest(craftEndedCrafterId)

		_, err := usercommands.Craft("Staged Quick Rivet", crafter, room, events.CmdNone)
		if err != nil {
			t.Fatalf("usercommands.Craft returned error: %v", err)
		}

		// Must NOT produce the output item 93003; must auto-salvage 93001 back to inventory.
		gotOutput := false
		gotSalvaged := false
		for _, it := range crafter.Character.Items {
			if it.ItemId == 93003 {
				gotOutput = true
			}
			if it.ItemId == 93001 {
				gotSalvaged = true
			}
		}
		if gotOutput {
			t.Fatalf("staged instant craft must fail when contest fails (output 93003 was produced)")
		}
		if !gotSalvaged {
			t.Fatalf("staged instant craft failure must auto-salvage consumed material 93001")
		}

		lines := craftEndedPlain(events.DrainQueuedMessagesForTest(craftEndedCrafterId))
		combinedFound := false
		for _, l := range lines {
			if strings.Contains(l, "The rivet snaps in the mold.") && strings.Contains(l, "Quick Herb") {
				combinedFound = true
			}
		}
		if !combinedFound {
			t.Fatalf("expected one combined failure+salvage narration line, got: %v", lines)
		}
	})
}

func TestCraftComplete_PlayerTimed_LegacyAlchemyBottleAndStagedFailureSalvage(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:                93010,
		Name:                  "Crystalline Phial",
		Type:                  items.Object,
		ComponentTag:          "bottle",
		BottleAgingMultiplier: 3.0,
		Value:                 60,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93011,
		Name:   "Elixir of Vigor",
		Type:   items.Potion,
		Value:  80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93012,
		Name:         "Forged Hilt",
		Type:         items.Object,
		ComponentTag: "ce1-timed-hilt",
		IsComponent:  true,
		Value:        100,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93013,
		Name:   "Assembled Saber",
		Type:   items.Weapon,
		Value:  150,
	})

	t.Run("legacy alchemy preserves BottleMultiplier", func(t *testing.T) {
		pinStage5Config(t, true, 0.35)
		crafter := craftEndedScene(t)
		room := rooms.LoadRoom(craftEndedRoomId)
		crafter.Character.Stats.Strength.Base = 500
		crafter.Character.Stats.Perception.Base = 500
		crafter.Character.RecalculateStats()

		const recId = "ce1-int-legacy-alchemy"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Elixir of Vigor",
			Skill:          craftEndedSkill,
			Stage:          crafting.StageLegacy,
			TimeRounds:     1,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "bottle", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93011, Quantity: 1},
			SuccessMessage: "You seal the elixir.",
			FailureMessage: "The elixir boils over.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		crafter.Character.Skills[craftEndedSkill] = 50
		crafter.Character.StoreItem(items.New(93010))
		if err := crafter.Character.Activity.TransitionToCrafting(
			activity.CraftingData{RecipeId: recId, RoundsTotal: 1},
			state.TransitionReason{Trigger: activity.TriggerCraftBegin},
		); err != nil {
			t.Fatalf("begin craft: %v", err)
		}

		tickUserCrafting(crafter, room)

		found := false
		for _, it := range crafter.Character.Items {
			if it.ItemId == 93011 {
				found = true
				if it.BottleMultiplier != 3.0 {
					t.Fatalf("legacy alchemy BottleMultiplier = %v, want 3.0", it.BottleMultiplier)
				}
			}
		}
		if !found {
			t.Fatalf("expected legacy timed alchemy to produce item 93011")
		}
	})

	t.Run("staged timed failure auto-salvages with combined narration", func(t *testing.T) {
		pinStage5Config(t, false, 1.0)
		crafter := craftEndedScene(t)
		room := rooms.LoadRoom(craftEndedRoomId)
		crafter.Character.Stats.Strength.Base = 100
		crafter.Character.Stats.Perception.Base = 100
		crafter.Character.RecalculateStats()
		crafter.Character.Skills[string(skills.Salvage)] = 500000 // guarantee salvage contest wins against high test CraftBaseDifficulty

		const recId = "ce1-int-staged-timed-fail"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Assembled Saber",
			Skill:          craftEndedSkill,
			Stage:          crafting.StageAssembly,
			TimeRounds:     1,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-timed-hilt", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93013, Quantity: 1},
			SuccessMessage: "You assemble the saber.",
			FailureMessage: "The saber tang cracks under the hammer.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		crafter.Character.Skills[craftEndedSkill] = 50
		hilt := items.New(93012)
		hiltSpec := hilt.GetSpec()
		hiltSpec.Value = 100
		hilt.Spec = &hiltSpec
		hilt.CraftedData = &items.CraftedMeta{CraftStage: crafting.StageComponent}
		crafter.Character.StoreItem(hilt)

		if err := crafter.Character.Activity.TransitionToCrafting(
			activity.CraftingData{RecipeId: recId, RoundsTotal: 1},
			state.TransitionReason{Trigger: activity.TriggerCraftBegin},
		); err != nil {
			t.Fatalf("begin craft: %v", err)
		}
		events.DrainQueuedMessagesForTest(craftEndedCrafterId)

		tickUserCrafting(crafter, room)

		var salvaged *items.Item
		for i := range crafter.Character.Items {
			it := &crafter.Character.Items[i]
			if it.ItemId == 93012 {
				salvaged = it
			}
			if it.ItemId == 93013 {
				t.Fatalf("failed staged craft must not produce output 93013")
			}
		}
		if salvaged == nil {
			// Check ComponentItems as well since IsComponent=true may route there.
			for i := range crafter.Character.ComponentItems {
				it := &crafter.Character.ComponentItems[i]
				if it.ItemId == 93012 {
					salvaged = it
				}
			}
		}
		if salvaged == nil {
			t.Fatalf("expected salvaged component 93012 to be delivered via AcquireItemOrDrop")
		}
		if salvaged.EffectiveValue() != 75 {
			t.Errorf("salvaged component value = %d, want 75 (0.75 decay)", salvaged.EffectiveValue())
		}
		if salvaged.CraftedData == nil || !salvaged.CraftedData.WasSalvaged {
			t.Errorf("salvaged component must have WasSalvaged=true")
		}

		lines := craftEndedPlain(events.DrainQueuedMessagesForTest(craftEndedCrafterId))
		combinedFound := false
		for _, l := range lines {
			if strings.Contains(l, "The saber tang cracks under the hammer.") && strings.Contains(l, "Forged Hilt") {
				combinedFound = true
			}
		}
		if !combinedFound {
			t.Fatalf("expected one combined failure+salvage narration line, got: %v", lines)
		}
	})
}

func TestCraftComplete_MobTimed_StampingAndStagedFailureSalvage(t *testing.T) {
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93020,
		Name:         "Mob Iron Bar",
		Type:         items.Object,
		ComponentTag: "ce1-mob-iron",
		Value:        80,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93021,
		Name:   "Mob Forged Mace",
		Type:   items.Weapon,
		Value:  100,
	})

	t.Run("mob timed success stamps CraftSkill, MakerName, CraftedRound", func(t *testing.T) {
		pinStage5Config(t, true, 0.35)
		const recId = "ce1-int-mob-success"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Mob Forged Mace",
			Skill:          "blacksmithing",
			Stage:          crafting.StageSingle,
			TimeRounds:     1,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-mob-iron", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93021, Quantity: 1},
			SuccessMessage: "Forged.",
			FailureMessage: "Failed.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		mob := craftProgressionMob(t, recId, "blacksmithing")
		mob.Character.Name = "Master Smith"
		mob.Character.Skills["blacksmithing"] = 60
		mob.Character.StoreItem(items.New(93020))

		tickMobCrafting(mob)

		var produced *items.Item
		for i := range mob.Character.Items {
			if mob.Character.Items[i].ItemId == 93021 {
				produced = &mob.Character.Items[i]
			}
		}
		if produced == nil {
			t.Fatalf("expected mob timed craft to produce item 93021")
		}
		if produced.CraftSkill != 60 {
			t.Errorf("CraftSkill = %d, want 60", produced.CraftSkill)
		}
		if produced.MakerName != "Master Smith" {
			t.Errorf("MakerName = %q, want %q", produced.MakerName, "Master Smith")
		}
		if produced.CraftedRound != util.GetRoundCount() {
			t.Errorf("CraftedRound = %d, want %d", produced.CraftedRound, util.GetRoundCount())
		}
		if produced.CraftedData == nil || produced.CraftedData.CraftStage != crafting.StageSingle {
			t.Errorf("CraftedData = %+v, want StageSingle", produced.CraftedData)
		}
	})

	t.Run("mob timed staged failure returns salvaged items to mob character", func(t *testing.T) {
		pinStage5Config(t, false, 1.0)
		const recId = "ce1-int-mob-fail"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Mob Forged Mace",
			Skill:          "blacksmithing",
			Stage:          crafting.StageSingle,
			TimeRounds:     1,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-mob-iron", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93021, Quantity: 1},
			SuccessMessage: "Forged.",
			FailureMessage: "Failed.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		mob := craftProgressionMob(t, recId, "blacksmithing")
		mob.Character.Stats.Strength.Base = 100
		mob.Character.Stats.Perception.Base = 50000000 // salvageScore >> 1e6 diff -> deterministic salvage win while craft (Strength) fails
		mob.Character.Stats.Strength.Recalculate()
		mob.Character.Stats.Perception.Recalculate()
		mob.Character.Skills["blacksmithing"] = 50
		mob.Character.StoreItem(items.New(93020))

		tickMobCrafting(mob)

		foundSalvaged := false
		for _, it := range mob.Character.Items {
			if it.ItemId == 93021 {
				t.Fatalf("failed mob staged craft must not produce output 93021")
			}
			if it.ItemId == 93020 {
				foundSalvaged = true
			}
		}
		if !foundSalvaged {
			t.Fatalf("expected failed mob staged craft to store salvaged item 93020 on mob.Character")
		}
	})
}

func TestCraftComplete_ShopkeeperAutonomous_LegacyStagedAndFailureSalvage(t *testing.T) {
	shops.IsolateForTest(t)

	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       93030,
		Name:         "Shop Bronze Bar",
		Type:         items.Object,
		ComponentTag: "ce1-shop-bronze",
		Value:        50,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93031,
		Name:   "Shop Legacy Dagger",
		Type:   items.Weapon,
		Value:  200,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId: 93032,
		Name:   "Shop Staged Dagger",
		Type:   items.Weapon,
		Value:  200,
	})

	newShopMob := func(zone string, mobId, roomId int, recipeId string, stockEntries []shops.StockEntry) (*mobs.Mob, *shops.ShopInventory) {
		mob := &mobs.Mob{
			MobId:            mobs.MobId(mobId),
			Zone:             zone,
			HomeRoomId:       roomId,
			Crafter:          true,
			CrafterRecipeIds: []string{recipeId},
		}
		mob.Character.Name = "Shopkeeper " + recipeId
		mob.Character.Skills = map[string]int{"blacksmithing": 60}
		mob.Character.Stats.Strength.Base = 500
		mob.Character.Stats.Perception.Base = 500
		mob.Character.Stats.Strength.Recalculate()
		mob.Character.Stats.Perception.Recalculate()

		shopInv := shops.RegisterShop(zone, mobId, roomId, shops.ShopInventory{
			Gold:         1000,
			StartingGold: 1000,
			KnownRecipes: []string{recipeId},
			Stock:        stockEntries,
		})
		for _, se := range stockEntries {
			if se.Current > 0 {
				shopInv.AddStock(se.ItemId, se.Current)
			}
		}
		return mob, shopInv
	}

	t.Run("legacy recipe stocks template ItemId", func(t *testing.T) {
		pinStage5Config(t, true, 0.35)
		const recId = "ce1-int-shop-legacy"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Shop Legacy Dagger",
			Skill:          "blacksmithing",
			Stage:          crafting.StageLegacy,
			TimeRounds:     2,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-shop-bronze", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93031, Quantity: 1},
			SuccessMessage: "Forged.",
			FailureMessage: "Failed.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		mob, shopInv := newShopMob("ce1-zone-legacy", 93101, 93101, recId, []shops.StockEntry{
			{ItemId: 93030, Current: 5, MaxStock: 10},
			{ItemId: 93031, Current: 0, MaxStock: 5},
		})

		res := mobs.TickMobCraft(mob, nil)
		if res == nil || !res.Success {
			t.Fatalf("expected legacy shopkeeper craft to succeed, got %+v", res)
		}
		if entry := shopInv.GetStock(93031); entry == nil || entry.Current != 1 {
			t.Fatalf("expected legacy shopkeeper craft to stock template ItemId 93031 (Current=1), got %+v", entry)
		}
		if len(shopInv.AffixedStock) != 0 {
			t.Fatalf("legacy shopkeeper craft must not stock into AffixedStock, got %d", len(shopInv.AffixedStock))
		}
	})

	t.Run("staged recipe stocks produced instance in AffixedStock", func(t *testing.T) {
		pinStage5Config(t, true, 0.35)
		const recId = "ce1-int-shop-staged"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Shop Staged Dagger",
			Skill:          "blacksmithing",
			Stage:          crafting.StageSingle,
			TimeRounds:     2,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-shop-bronze", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93032, Quantity: 1},
			SuccessMessage: "Forged.",
			FailureMessage: "Failed.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		mob, shopInv := newShopMob("ce1-zone-staged", 93102, 93102, recId, []shops.StockEntry{
			{ItemId: 93030, Current: 5, MaxStock: 10},
			{ItemId: 93032, Current: 0, MaxStock: 5},
		})

		res := mobs.TickMobCraft(mob, nil)
		if res == nil || !res.Success {
			t.Fatalf("expected staged shopkeeper craft to succeed, got %+v", res)
		}
		if len(shopInv.AffixedStock) != 1 {
			t.Fatalf("expected staged shopkeeper craft to add 1 instance to AffixedStock, got %d", len(shopInv.AffixedStock))
		}
		stocked := shopInv.AffixedStock[0]
		if stocked.Item.ItemId != 93032 {
			t.Errorf("AffixedStock[0].Item.ItemId = %d, want 93032", stocked.Item.ItemId)
		}
		if stocked.Item.CraftedData == nil || stocked.Item.CraftedData.CraftStage != crafting.StageSingle {
			t.Errorf("AffixedStock[0].Item.CraftedData = %+v, want StageSingle", stocked.Item.CraftedData)
		}
		if entry := shopInv.GetStock(93032); entry != nil && entry.Current != 0 {
			t.Errorf("staged shopkeeper craft should not increment template StockEntry, got Current=%d", entry.Current)
		}
	})

	t.Run("staged failure returns salvaged plain materials to template stock", func(t *testing.T) {
		pinStage5Config(t, false, 1.0)
		const recId = "ce1-int-shop-staged-fail"
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
			RecipeId:       recId,
			Name:           "Shop Staged Dagger",
			Skill:          "blacksmithing",
			Stage:          crafting.StageSingle,
			TimeRounds:     2,
			Ingredients:    []crafting.RecipeIngredient{{ItemTag: "ce1-shop-bronze", Quantity: 1}},
			Output:         crafting.RecipeOutput{ItemId: 93032, Quantity: 1},
			SuccessMessage: "Forged.",
			FailureMessage: "Failed.",
		})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(recId) })

		mob, shopInv := newShopMob("ce1-zone-staged-fail", 93103, 93103, recId, []shops.StockEntry{
			{ItemId: 93030, Current: 5, MaxStock: 10},
			{ItemId: 93032, Current: 0, MaxStock: 5},
		})
		mob.Character.Stats.Strength.Base = 100
		mob.Character.Stats.Perception.Base = 50000000 // salvageScore >> 1e6 diff -> deterministic salvage win while craft (Strength) fails
		mob.Character.Stats.Strength.Recalculate()
		mob.Character.Stats.Perception.Recalculate()

		res := mobs.TickMobCraft(mob, nil)
		if res == nil || res.Success {
			t.Fatalf("expected staged shopkeeper craft to fail, got %+v", res)
		}
		// 5 -> consumed 1 (=4) -> auto-salvaged 1 plain mat back into template stock (=5).
		if entry := shopInv.GetStock(93030); entry == nil || entry.Current != 5 {
			t.Fatalf("expected salvaged plain material 93030 returned to template stock (Current=5), got %+v", entry)
		}
		if len(shopInv.AffixedStock) != 0 {
			t.Fatalf("plain salvaged material should go to template stock, not AffixedStock (got %d)", len(shopInv.AffixedStock))
		}
	})
}
