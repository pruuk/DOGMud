package actions

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// ---------------------------------------------------------------------------
// salvage-test-specific helpers
// ---------------------------------------------------------------------------

// salvageFakeActor is a minimal Actor with a configurable room. It records
// SendText messages for assertion. It satisfies the full Actor interface.
type salvageFakeActor struct {
	awardRecorder // records Actor.AwardResolved calls
	char          *characters.Character
	room          *rooms.Room
	name          string
	isPlayer      bool
	userId        int
	mobInstId     int
	sent          []string
}

func newSalvageFakeActor(t *testing.T, name string, room *rooms.Room, isPlayer bool, userId int) *salvageFakeActor {
	t.Helper()
	c := &characters.Character{
		Name:       name,
		Conditions: conditions.New(),
	}
	c.Stats.Perception.ValueAdj = 100
	return &salvageFakeActor{
		char:     c,
		room:     room,
		name:     name,
		isPlayer: isPlayer,
		userId:   userId,
	}
}

func newSalvageMobActor(t *testing.T, mob *mobs.Mob, room *rooms.Room) *salvageFakeActor {
	t.Helper()
	c := &characters.Character{
		Name:       mob.Character.Name,
		Conditions: conditions.New(),
	}
	return &salvageFakeActor{
		char:      c,
		room:      room,
		name:      mob.Character.Name,
		isPlayer:  false,
		mobInstId: mob.InstanceId,
	}
}

func (a *salvageFakeActor) GetCharacter() *characters.Character { return a.char }
func (a *salvageFakeActor) GetRoom() *rooms.Room                { return a.room }
func (a *salvageFakeActor) GetName() string                     { return a.name }
func (a *salvageFakeActor) IsPlayer() bool                      { return a.isPlayer }
func (a *salvageFakeActor) GetUserId() int                      { return a.userId }
func (a *salvageFakeActor) GetMobInstanceId() int               { return a.mobInstId }
func (a *salvageFakeActor) AddCondition(_ int, _ string)        {}
func (a *salvageFakeActor) OnSkillUse(_ string) bool            { return false }
func (a *salvageFakeActor) OnStatUse(_ string) bool             { return false }
func (a *salvageFakeActor) SendText(_ messaging.Category, msg string) {
	a.sent = append(a.sent, msg)
}

func (a *salvageFakeActor) SendBlankLine(_ messaging.Category) {
	a.sent = append(a.sent, "")
}

// newSalvageTestRoom builds a minimal Room with the specified RoomId.
func newSalvageTestRoom(t *testing.T, roomId int) *rooms.Room {
	t.Helper()
	return &rooms.Room{RoomId: roomId}
}

// newSalvageTestMob builds a minimal Mob with an InstanceId.
func newSalvageTestMob(t *testing.T, instId int, name string, roomId int) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{
		InstanceId: instId,
	}
	m.Character.Name = name
	m.Character.Conditions = conditions.New()
	m.Character.RoomId = roomId
	return m
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// TestSalvage_NoTargetFails confirms an empty options struct
// (no corpse, no item) returns a reason without rolling.
func TestSalvage_NoTargetFails(t *testing.T) {
	room := newSalvageTestRoom(t, 9401)
	user := newSalvageFakeActor(t, "SalvageTester", room, true, 1)

	result := Salvage(user, SalvageOptions{})

	if result.Succeeded {
		t.Error("expected Succeeded=false with no target")
	}
	if result.Reason == "" {
		t.Error("expected Reason to be set")
	}
	if result.RollHappened {
		t.Error("expected RollHappened=false with no target")
	}
}

// TestSalvage_CorpseModeNoCorpse confirms TargetCorpse with no
// eligible corpse in the room returns Failure cleanly.
func TestSalvage_CorpseModeNoCorpse(t *testing.T) {
	room := newSalvageTestRoom(t, 9402)
	mob := newSalvageTestMob(t, 9998, "SalvageMob", room.RoomId)
	actor := newSalvageMobActor(t, mob, room)

	result := Salvage(actor, SalvageOptions{TargetCorpse: true})

	if result.Succeeded {
		t.Error("expected Succeeded=false with no corpse in room")
	}
}

// TestSalvage_ItemModeInvalidUuid confirms TargetItemUuid pointing
// at a non-existent UUID returns Failure with a reason.
func TestSalvage_ItemModeInvalidUuid(t *testing.T) {
	room := newSalvageTestRoom(t, 9403)
	user := newSalvageFakeActor(t, "SalvageTester2", room, true, 2)

	result := Salvage(user, SalvageOptions{TargetItemUuid: "nonexistent-uuid"})

	if result.Succeeded {
		t.Error("expected Succeeded=false for invalid UUID")
	}
}

// TestSalvage_CorpseVanished_NamesTheMob verifies that when the player's
// specific target corpse has vanished by the final activity tick, the failure
// message names the mob ("The goblin corpse is no longer here.") rather than
// the generic fallback. Regression guard for the 2.9 lift that dropped the
// mob name from this message.
func TestSalvage_CorpseVanished_NamesTheMob(t *testing.T) {
	const mobId = 8801
	goblin := &mobs.Mob{}
	goblin.Character.Name = "goblin"
	cleanup := mobs.SeedMobsForTest(map[int]*mobs.Mob{mobId: goblin}, map[int]*mobs.Mob{})
	defer cleanup()

	room := newSalvageTestRoom(t, 9405) // no corpses present
	// Lit: below clear sight the line no longer names the mob (#428 review).
	room.Lamp = rooms.LampPtr(90)
	user := newSalvageFakeActor(t, "SalvageTester3", room, true, 3)

	result := Salvage(user, SalvageOptions{
		TargetCorpse:             true,
		TargetCorpseMobId:        mobId,
		TargetCorpseRoundCreated: 123,
	})

	if result.RollHappened {
		t.Error("expected RollHappened=false when the corpse has vanished")
	}
	if len(user.sent) == 0 {
		t.Fatal("expected a player-facing vanished-corpse message")
	}
	joined := strings.Join(user.sent, " ")
	if !strings.Contains(joined, "goblin") {
		t.Errorf("vanished-corpse message should name the mob 'goblin'; got %q", joined)
	}
}

// TestSalvage_MobActorSilent confirms MobActor.SendText is not called.
func TestSalvage_MobActorSilent(t *testing.T) {
	room := newSalvageTestRoom(t, 9404)
	mob := newSalvageTestMob(t, 9997, "SalvageSilentMob", room.RoomId)
	actor := newSalvageMobActor(t, mob, room)

	_ = Salvage(actor, SalvageOptions{TargetCorpse: true})

	if len(actor.sent) != 0 {
		t.Errorf("MobActor should be silent; got %d messages", len(actor.sent))
	}
}

// ---------------------------------------------------------------------------
// U10b-1 Task 16: the salvage award
// ---------------------------------------------------------------------------

// A salvage that recovers NOTHING still awards, at the loss weight, and awards
// exactly ONCE per command.
//
// Both halves matter and neither was pinned before:
//
//   - This site is a CUT. It paid a FULL event whether or not anything came
//     back, so a salvage that returned nothing trained as much as one that
//     returned everything.
//   - ONCE PER COMMAND, NOT PER UNIT. RollSalvageReturnsFromSpec rolls each
//     salvage_returns entry independently, so a rich item rolls many times.
//     They are one resolved action, the same rule Search follows across its six
//     tiers. THREE entries here, so a per-unit implementation reports 3.
//
// Driven through the ITEM path rather than the corpse path. A corpse is only
// eligible when crafting.LookupCorpseSalvage finds a group for it, so "recovers
// nothing" is unreachable there without a seam into that package's private
// table -- an earlier draft of this test aimed at the corpse path and silently
// SKIPPED, which is worse than no test.
//
// Determinism: the salvage CONTEST is pinned to a certain loss (huge difficulty,
// suppressed floor), so every per-entry roll fails. SalvageMin/MaxChance are
// retired and pinning them would assert nothing.
func TestSalvage_ARecoveryOfNothingAwardsOnceAtTheLossWeight(t *testing.T) {
	pinConfigForTest(t)
	cfg := configs.GetConfig()
	// U10b-1b: SalvageMin/MaxChance no longer decide anything — salvage is a
	// contest. Force a certain loss by inflating the difficulty and suppressing
	// the mercy floor, which otherwise rescues 15% of losses.
	//
	// A tiny POSITIVE floor rather than 0, for HONESTY rather than necessity:
	// 0 would in fact stick here (Config.Validate runs ONCE, at boot, and
	// SetConfigForTest/AddOverlayOverrides never re-validate), but 0 is not a
	// legal SHIPPED value and a test should not pin a state production forbids.
	cfg.Balance.CraftBaseDifficulty = 1000000
	cfg.Balance.CraftSkillMinWeight = 0
	cfg.Balance.SalvageFloor = configs.ConfigFloat(1e-12)
	configs.SetConfigForTest(t, cfg)

	const salvageItemId = 77401
	restoreItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		salvageItemId: {
			ItemId: salvageItemId,
			Name:   "test scrap",
			SalvageReturns: []items.SalvageReturn{
				{ItemTag: "scrap-a", Quantity: 1},
				{ItemTag: "scrap-b", Quantity: 1},
				{ItemTag: "scrap-c", Quantity: 1},
			},
		},
	})
	defer restoreItems()

	room := newSalvageTestRoom(t, 9410)
	actor := newSalvageFakeActor(t, "SalvageTester", room, true, 61)

	target := items.New(salvageItemId)
	actor.char.StoreItem(target)

	result := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})

	if !result.RollHappened {
		t.Fatalf("fixture did not reach the salvage roll (Reason=%q); this test must not skip", result.Reason)
	}
	if len(result.MaterialIds) > 0 {
		t.Fatalf("chance was pinned to 0 but %d materials came back", len(result.MaterialIds))
	}
	if got := len(actor.awards); got != 1 {
		t.Fatalf("a resolved salvage produced %d awards, want exactly 1 per command (3 salvage_returns entries rolled)", got)
	}
	if actor.awards[0].won {
		t.Error("a salvage that recovered nothing reported won=true; it must pay the failure fraction")
	}
	if _, n := actor.awardedCandidate(string(skills.Salvage)); n != 1 {
		t.Errorf("the award named the salvage skill %d times, want 1", n)
	}
}

// A salvage target in the BANDOLIER is found, not just one in the backpack.
//
// Character.StoreItem auto-routes potions and throwables into an equipped
// bandolier, and salvageItem used to scan char.Items alone -- so a carried item
// was invisible to the code meant to salvage it and the player got "no longer
// in your backpack" about something they were carrying.
//
// ⚠️ The live case is a DECLINING potion or a THROWABLE, not a spoiled one:
// NewRound_AutoHeal ejects PhaseSpoiled potions back to the backpack, but
// salvage accepts PhaseDeclining too and throwables are never age-ejected.
// This fixture uses a plain bandolier-routed item because the routing, not the
// aging phase, is what the lookup was blind to.
func TestSalvage_FindsATargetInTheBandolier(t *testing.T) {
	pinConfigForTest(t)
	cfg := configs.GetConfig()
	// U10b-1b: SalvageMin/MaxChance decide nothing now. This test is about the
	// bandolier LOOKUP, not the roll, so the outcome is pinned to a certain loss
	// to keep it deterministic.
	cfg.Balance.CraftBaseDifficulty = 1000000
	cfg.Balance.CraftSkillMinWeight = 0
	cfg.Balance.SalvageFloor = configs.ConfigFloat(1e-12)
	configs.SetConfigForTest(t, cfg)

	const bandolierItemId = 77402
	restoreItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		bandolierItemId: {
			ItemId:         bandolierItemId,
			Name:           "bandolier scrap",
			SalvageReturns: []items.SalvageReturn{{ItemTag: "scrap-a", Quantity: 1}},
		},
	})
	defer restoreItems()

	room := newSalvageTestRoom(t, 9411)
	actor := newSalvageFakeActor(t, "SalvageBandolier", room, true, 62)

	target := items.New(bandolierItemId)
	// Placed directly in the bandolier slice: StoreItem's routing needs an
	// equipped bandolier belt, and the lookup is what is under test here.
	actor.char.PotionItems = append(actor.char.PotionItems, target)

	result := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})

	if result.Reason == "item not found" {
		t.Fatal("salvage could not find an item in the bandolier; the lookup is still backpack-only")
	}
	if !result.RollHappened {
		t.Fatalf("salvage found the bandolier item but did not resolve (Reason=%q)", result.Reason)
	}
	if got := len(actor.awards); got != 1 {
		t.Errorf("a resolved bandolier salvage produced %d awards, want 1", got)
	}
}

// withStubCorpseSalvage replaces rollCorpseSalvageFn for the duration of a test.
func withStubCorpseSalvage(t *testing.T, fn func([]items.SalvageReturn, float64, float64) []crafting.SalvageRecoveredUnit) {
	t.Helper()
	prev := rollCorpseSalvageFn
	rollCorpseSalvageFn = fn
	t.Cleanup(func() { rollCorpseSalvageFn = prev })
}

// TestSalvageCorpse_StampsMaterialQualityByMarginAndTier verifies that
// salvageCorpse stamps Poor/Standard/Fine from each unit's resolved contest
// margin on MaterialTier > 0 materials and leaves MaterialTier == 0 items at
// QualityStandard.
func TestSalvageCorpse_StampsMaterialQualityByMarginAndTier(t *testing.T) {
	pinRefineBalanceForTest(t)

	const (
		mobId       = 88901
		hideItemId  = 77501
		meatItemId  = 77502
		sinewItemId = 77503
		scrapItemId = 77504
	)
	wolf := &mobs.Mob{}
	wolf.Character.Name = "Timber Wolf"
	wolf.Groups = []string{"animal"}
	cleanupMobs := mobs.SeedMobsForTest(map[int]*mobs.Mob{mobId: wolf}, map[int]*mobs.Mob{})
	defer cleanupMobs()

	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		hideItemId: {
			ItemId:       hideItemId,
			Name:         "Raw Hide",
			ComponentTag: "raw-hide",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
		sinewItemId: {
			ItemId:       sinewItemId,
			Name:         "Sinew",
			ComponentTag: "sinew",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
		meatItemId: {
			ItemId:       meatItemId,
			Name:         "Raw Meat",
			ComponentTag: "raw-meat",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
		scrapItemId: {
			ItemId:       scrapItemId,
			Name:         "Torn Trophy",
			ComponentTag: "torn-trophy",
			IsComponent:  false,
			MaterialTier: 0,
			Value:        5,
		},
	})
	defer cleanupItems()

	withStubCorpseSalvage(t, func(_ []items.SalvageReturn, _, _ float64) []crafting.SalvageRecoveredUnit {
		return []crafting.SalvageRecoveredUnit{
			{ItemTag: "raw-hide", NormMargin: 0.10},    // Poor
			{ItemTag: "sinew", NormMargin: 0.50},       // Standard
			{ItemTag: "raw-meat", NormMargin: 0.95},    // Fine
			{ItemTag: "torn-trophy", NormMargin: 0.95}, // MaterialTier == 0 -> stays Standard
		}
	})

	room := newSalvageTestRoom(t, 9460)
	room.Lamp = rooms.LampPtr(60)
	corpse := rooms.Corpse{MobId: mobId, RoundCreated: 10, Serial: 42}
	corpse.Character.Name = "Timber Wolf"
	room.Corpses = append(room.Corpses, corpse)

	actor := newSalvageFakeActor(t, "CorpseSalvager", room, true, 0)
	res := Salvage(actor, SalvageOptions{
		TargetCorpse:       true,
		TargetCorpseSerial: 42,
	})

	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}

	gotQuality := make(map[int]items.MaterialQuality)
	for _, pool := range CarriedMaterialPools(actor.char) {
		for _, it := range *pool {
			gotQuality[it.ItemId] = it.MaterialQuality
		}
	}

	if gotQuality[hideItemId] != items.QualityPoor {
		t.Errorf("raw-hide quality = %v, want QualityPoor", gotQuality[hideItemId])
	}
	if gotQuality[sinewItemId] != items.QualityStandard {
		t.Errorf("sinew quality = %v, want QualityStandard", gotQuality[sinewItemId])
	}
	if gotQuality[meatItemId] != items.QualityFine {
		t.Errorf("raw-meat quality = %v, want QualityFine", gotQuality[meatItemId])
	}
	if gotQuality[scrapItemId] != items.QualityStandard {
		t.Errorf("MaterialTier==0 item quality = %v, want QualityStandard", gotQuality[scrapItemId])
	}

	joined := strings.Join(actor.sent, "\n")
	if !strings.Contains(joined, "Poor Raw Hide") {
		t.Errorf("player recovery line %q should contain Poor Raw Hide", joined)
	}
	if !strings.Contains(joined, "Fine Raw Meat") {
		t.Errorf("player recovery line %q should contain Fine Raw Meat", joined)
	}
}

// TestSalvageItem_LeavesMaterialQualityStandard verifies that item salvage
// (through shared storeRecovered) never stamps non-Standard MaterialQuality
// onto recovered materials even on a massive contest win.
func TestSalvageItem_LeavesMaterialQualityStandard(t *testing.T) {
	pinRefineBalanceForTest(t)
	cfg := configs.GetConfig()
	cfg.Balance.CraftBaseDifficulty = 10
	cfg.Balance.CraftSkillMinWeight = 0
	configs.SetConfigForTest(t, cfg)

	const (
		craftedItemId = 77510
		ingotItemId   = 77511
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		craftedItemId: {
			ItemId:         craftedItemId,
			Name:           "Test Dagger",
			SalvageReturns: []items.SalvageReturn{{ItemTag: "test-ingot", Quantity: 2}},
		},
		ingotItemId: {
			ItemId:       ingotItemId,
			Name:         "Iron Ingot",
			ComponentTag: "test-ingot",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
	})
	defer cleanupItems()

	room := newSalvageTestRoom(t, 9461)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "ItemSalvager", room, true, 0)
	actor.char.Stats.Perception.Value = 5000    // GetStatValue reads Value
	actor.char.Stats.Perception.ValueAdj = 5000 // guarantee huge positive contest margin

	target := items.New(craftedItemId)
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if len(res.MaterialIds) == 0 {
		t.Fatal("expected at least 1 recovered material on huge margin win")
	}

	recoveredCount := 0
	for _, pool := range CarriedMaterialPools(actor.char) {
		for _, it := range *pool {
			if it.ItemId == ingotItemId {
				recoveredCount++
				if it.MaterialQuality != items.QualityStandard {
					t.Errorf("item salvage stamped MaterialQuality=%v, want QualityStandard", it.MaterialQuality)
				}
			}
		}
	}
	if recoveredCount == 0 {
		t.Fatal("expected recovered Iron Ingot in inventory")
	}
}

// withStubCraftedSalvage replaces salvageCraftedItemFn for the duration of a test.
func withStubCraftedSalvage(t *testing.T, fn func(items.Item, float64, float64) []items.Item) {
	t.Helper()
	prev := salvageCraftedItemFn
	salvageCraftedItemFn = fn
	t.Cleanup(func() { salvageCraftedItemFn = prev })
}

// TestSalvageItem_StagedAssemblyRecoversComponent verifies that salvaging a
// staged assembly item removes the target, awards salvage skill with won=true,
// populates MaterialIds, delivers the decayed WasSalvaged component preserving
// Name, MakerName, SubInputs, and StatBiases, and narrates via formatRecoveredNames.
func TestSalvageItem_StagedAssemblyRecoversComponent(t *testing.T) {
	pinRefineBalanceForTest(t)
	cfg := configs.GetConfig()
	cfg.Balance.CraftBaseDifficulty = 10
	cfg.Balance.CraftSkillMinWeight = 0
	cfg.Balance.SalvageFloor = 1e-12
	cfg.Balance.CraftFailSalvageRecoveryChance = 1.0
	cfg.Balance.CraftFailComponentValueDecay = 0.75
	configs.SetConfigForTest(t, cfg)

	const (
		swordId = 77601
		bladeId = 77602
		ingotId = 77603
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		swordId: {
			ItemId: swordId,
			Name:   "Staged Longsword",
			Type:   items.Weapon,
			Value:  120,
		},
		bladeId: {
			ItemId:      bladeId,
			Name:        "Tempered Blade",
			IsComponent: true,
			Value:       80,
		},
		ingotId: {
			ItemId:       ingotId,
			Name:         "Iron Ingot",
			ComponentTag: "iron-ingot",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        20,
		},
	})
	defer cleanupItems()

	room := newSalvageTestRoom(t, 9470)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "AssemblySalvager", room, true, 0)
	actor.char.Stats.Perception.Value = 5000
	actor.char.Stats.Perception.ValueAdj = 5000

	subInputs := []items.CraftInputRecord{
		{
			ItemId:   ingotId,
			Name:     "Iron Ingot",
			Quality:  items.QualityFine,
			Value:    20,
			Quantity: 1,
		},
	}
	target := items.New(swordId)
	target.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageAssembly,
		Inputs: []items.CraftInputRecord{
			{
				ItemId:     bladeId,
				Name:       "Masterwork Steel Blade",
				CraftStage: crafting.StageComponent,
				MakerName:  "Toren",
				Value:      80,
				Quantity:   1,
				StatBiases: map[string]float64{"damage": 1.15},
				SubInputs:  subInputs,
			},
		},
	}
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if !res.RollHappened {
		t.Error("expected RollHappened=true")
	}
	if len(res.MaterialIds) != 1 || res.MaterialIds[0] != bladeId {
		t.Fatalf("MaterialIds = %v, want [%d]", res.MaterialIds, bladeId)
	}
	if len(actor.awards) != 1 || !actor.awards[0].won {
		t.Fatalf("awards = %+v, want 1 award with won=true", actor.awards)
	}

	// Target sword must be removed.
	for _, it := range actor.char.Items {
		if it.UUID == target.UUID {
			t.Fatal("target assembly item was not removed after salvage")
		}
	}

	// Find recovered component across carried pools.
	var rec *items.Item
	for _, pool := range CarriedMaterialPools(actor.char) {
		for i := range *pool {
			if (*pool)[i].ItemId == bladeId {
				cp := (*pool)[i]
				rec = &cp
				break
			}
		}
	}
	if rec == nil {
		t.Fatal("expected recovered component in character inventory")
	}
	if rec.CraftedData == nil || !rec.CraftedData.WasSalvaged {
		t.Fatalf("recovered component WasSalvaged = false, want true (CraftedData=%+v)", rec.CraftedData)
	}
	if rec.Spec == nil || rec.Spec.Name != "Masterwork Steel Blade" {
		t.Errorf("recovered component Name = %q, want %q", rec.DisplayName(), "Masterwork Steel Blade")
	}
	if rec.Spec.Value != 60 {
		t.Errorf("recovered component Value = %d, want 60 (80 * 0.75)", rec.Spec.Value)
	}
	if rec.MakerName != "Toren" {
		t.Errorf("recovered component MakerName = %q, want %q", rec.MakerName, "Toren")
	}
	if len(rec.CraftedData.Inputs) != 1 || rec.CraftedData.Inputs[0].ItemId != ingotId {
		t.Errorf("recovered component SubInputs = %+v, want 1 input with ItemId=%d", rec.CraftedData.Inputs, ingotId)
	}
	if rec.Spec.StatBiases["damage"] != 1.15 {
		t.Errorf("recovered component StatBiases = %+v, want damage=1.15", rec.Spec.StatBiases)
	}

	joined := strings.Join(actor.sent, "\n")
	if !strings.Contains(joined, "1x Masterwork Steel Blade") {
		t.Errorf("player output %q should contain formatted component name", joined)
	}
}

// TestSalvageItem_StagedComponentInComponentBagRecoversMaterials verifies that
// salvaging a staged component stored in char.ComponentItems removes it from
// ComponentItems and delivers recovered materials with Poor/Fine labels
// narrated cleanly via formatRecoveredNames.
func TestSalvageItem_StagedComponentInComponentBagRecoversMaterials(t *testing.T) {
	pinRefineBalanceForTest(t)

	const (
		bladeId  = 77611
		ingotId  = 77612
		handleId = 77613
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		bladeId: {
			ItemId:      bladeId,
			Name:        "Iron Blade",
			IsComponent: true,
			Value:       40,
		},
		ingotId: {
			ItemId:       ingotId,
			Name:         "Iron Ingot",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        10,
		},
		handleId: {
			ItemId:       handleId,
			Name:         "Oak Handle",
			IsComponent:  true,
			MaterialTier: 1,
			Value:        10,
		},
	})
	defer cleanupItems()

	poorIngot := items.New(ingotId)
	poorIngot.MaterialQuality = items.QualityPoor
	fineHandle := items.New(handleId)
	fineHandle.MaterialQuality = items.QualityFine

	withStubCraftedSalvage(t, func(_ items.Item, _, _ float64) []items.Item {
		return []items.Item{poorIngot, fineHandle}
	})

	room := newSalvageTestRoom(t, 9471)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "ComponentSalvager", room, true, 0)

	target := items.New(bladeId)
	target.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageComponent,
		Inputs: []items.CraftInputRecord{
			{ItemId: ingotId, Name: "Iron Ingot", Quality: items.QualityStandard, Quantity: 1},
			{ItemId: handleId, Name: "Oak Handle", Quality: items.QualityFine, Quantity: 1},
		},
	}
	// Place directly in ComponentItems (simulating component bag auto-routing).
	actor.char.ComponentItems = append(actor.char.ComponentItems, target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if !res.RollHappened {
		t.Error("expected RollHappened=true")
	}
	if len(actor.char.ComponentItems) != 0 {
		t.Errorf("ComponentItems len = %d, want 0 after removing salvaged component", len(actor.char.ComponentItems))
	}
	if len(res.MaterialIds) != 2 || res.MaterialIds[0] != ingotId || res.MaterialIds[1] != handleId {
		t.Fatalf("MaterialIds = %v, want [%d %d]", res.MaterialIds, ingotId, handleId)
	}
	if len(actor.awards) != 1 || !actor.awards[0].won {
		t.Fatalf("awards = %+v, want 1 award with won=true", actor.awards)
	}

	joined := strings.Join(actor.sent, "\n")
	if !strings.Contains(joined, "1x Poor Iron Ingot") || !strings.Contains(joined, "1x Fine Oak Handle") {
		t.Errorf("player output %q should contain Poor Iron Ingot and Fine Oak Handle", joined)
	}
}

// TestSalvageItem_StagedZeroRecovery verifies that when salvaging a staged
// crafted item recovers nothing, the item is still removed, AwardResolved(false)
// fires, MaterialIds is empty, and the player receives "recover nothing useful".
func TestSalvageItem_StagedZeroRecovery(t *testing.T) {
	pinRefineBalanceForTest(t)

	const (
		bladeId = 77621
		ingotId = 77622
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		bladeId: {ItemId: bladeId, Name: "Brittle Blade", IsComponent: true, Value: 30},
		ingotId: {ItemId: ingotId, Name: "Iron Ingot", IsComponent: true, Value: 10},
	})
	defer cleanupItems()

	withStubCraftedSalvage(t, func(_ items.Item, _, _ float64) []items.Item {
		return nil
	})

	room := newSalvageTestRoom(t, 9472)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "ZeroRecoverySalvager", room, true, 0)

	target := items.New(bladeId)
	target.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageComponent,
		Inputs:     []items.CraftInputRecord{{ItemId: ingotId, Name: "Iron Ingot", Quantity: 1}},
	}
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if !res.RollHappened {
		t.Error("expected RollHappened=true")
	}
	if len(res.MaterialIds) != 0 {
		t.Errorf("MaterialIds = %v, want empty", res.MaterialIds)
	}
	if len(actor.char.Items) != 0 {
		t.Errorf("Items len = %d, want 0 after removing salvaged target", len(actor.char.Items))
	}
	if len(actor.awards) != 1 || actor.awards[0].won {
		t.Fatalf("awards = %+v, want 1 award with won=false", actor.awards)
	}
	joined := strings.Join(actor.sent, "\n")
	if !strings.Contains(joined, "recover nothing useful") {
		t.Errorf("player output %q should say recover nothing useful", joined)
	}
}

// TestSalvageItem_SpoiledStagedPotionHitsEnchantYield verifies that a spoiled
// staged potion still hits the EnchantSalvageYield branch BEFORE CraftedData.
func TestSalvageItem_SpoiledStagedPotionHitsEnchantYield(t *testing.T) {
	pinRefineBalanceForTest(t)

	const (
		potionId = 77631
		herbId   = 77632
		pasteId  = 77633
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		potionId: {
			ItemId: potionId,
			Name:   "Staged Healing Potion",
			Type:   items.Potion,
			Value:  25,
		},
		herbId: {
			ItemId:       herbId,
			Name:         "Silverleaf",
			ComponentTag: "silverleaf",
			IsComponent:  true,
			Value:        10,
		},
		pasteId: {
			ItemId:       pasteId,
			Name:         "Binding Paste",
			ComponentTag: "binding-paste",
			IsComponent:  true,
			Value:        5,
		},
	})
	defer cleanupItems()

	craftedCalled := false
	withStubCraftedSalvage(t, func(_ items.Item, _, _ float64) []items.Item {
		craftedCalled = true
		return []items.Item{items.New(herbId)}
	})

	room := newSalvageTestRoom(t, 9473)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "PotionSalvager", room, true, 0)

	target := items.New(potionId)
	target.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageSingle,
		Inputs:     []items.CraftInputRecord{{ItemId: herbId, Name: "Silverleaf", Quantity: 1}},
	}
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{
		TargetItemUuid: target.UUID.String(),
		SpoiledPotion:  true,
	})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if craftedCalled {
		t.Fatal("spoiled staged potion hit CraftedData branch instead of EnchantSalvageYield")
	}
	for _, id := range res.MaterialIds {
		if id == herbId {
			t.Fatalf("spoiled staged potion returned crafted input herbId=%d instead of enchanting yield", herbId)
		}
	}
}

// TestSalvageItem_QuestGivenStagedItemDestroysWithZeroRecovery verifies that a
// quest-given staged crafted item is destroyed with 0 recovery, no roll, and
// no skill award.
func TestSalvageItem_QuestGivenStagedItemDestroysWithZeroRecovery(t *testing.T) {
	pinRefineBalanceForTest(t)

	const (
		swordId = 77641
		bladeId = 77642
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		swordId: {ItemId: swordId, Name: "Quest Longsword", Type: items.Weapon, Value: 100},
		bladeId: {ItemId: bladeId, Name: "Iron Blade", IsComponent: true, Value: 40},
	})
	defer cleanupItems()

	craftedCalled := false
	withStubCraftedSalvage(t, func(_ items.Item, _, _ float64) []items.Item {
		craftedCalled = true
		return []items.Item{items.New(bladeId)}
	})

	room := newSalvageTestRoom(t, 9474)
	actor := newSalvageFakeActor(t, "QuestSalvager", room, true, 0)

	target := items.New(swordId)
	target.QuestGiven = true
	target.CraftedData = &items.CraftedMeta{
		CraftStage: crafting.StageAssembly,
		Inputs:     []items.CraftInputRecord{{ItemId: bladeId, Name: "Iron Blade", Quantity: 1}},
	}
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if res.Succeeded {
		t.Error("expected Succeeded=false for quest-given staged item")
	}
	if res.RollHappened {
		t.Error("expected RollHappened=false for quest-given staged item")
	}
	if res.Reason != "quest gear" {
		t.Errorf("Reason = %q, want %q", res.Reason, "quest gear")
	}
	if craftedCalled {
		t.Error("quest-given staged item must not call SalvageCraftedItem")
	}
	if len(res.MaterialIds) != 0 {
		t.Errorf("MaterialIds = %v, want empty", res.MaterialIds)
	}
	if len(actor.awards) != 0 {
		t.Errorf("awards = %+v, want none", actor.awards)
	}
	if len(actor.char.Items) != 0 {
		t.Errorf("Items len = %d, want 0 after destroying quest-given item", len(actor.char.Items))
	}
}

// TestSalvageItem_LegacyRecipeItemPreservesBehavior verifies that a legacy
// crafted item (CraftedData == nil) produced by a recipe still recovers its
// recipe ingredients through the legacy path.
func TestSalvageItem_LegacyRecipeItemPreservesBehavior(t *testing.T) {
	pinRefineBalanceForTest(t)
	cfg := configs.GetConfig()
	cfg.Balance.CraftBaseDifficulty = 10
	cfg.Balance.CraftSkillMinWeight = 0
	configs.SetConfigForTest(t, cfg)

	const (
		legacyId = 77651
		ingotId  = 77652
		recipeId = "test_legacy_salvage_dagger"
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		legacyId: {ItemId: legacyId, Name: "Legacy Dagger", Type: items.Weapon, Value: 30},
		ingotId:  {ItemId: ingotId, Name: "Iron Ingot", ComponentTag: "legacy-salvage-ingot", IsComponent: true, Value: 10},
	})
	defer cleanupItems()

	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{
		RecipeId:    recipeId,
		Name:        "Legacy Dagger",
		Output:      crafting.RecipeOutput{ItemId: legacyId},
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "legacy-salvage-ingot", Quantity: 2}},
	})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(recipeId) })

	craftedCalled := false
	withStubCraftedSalvage(t, func(_ items.Item, _, _ float64) []items.Item {
		craftedCalled = true
		return nil
	})

	room := newSalvageTestRoom(t, 9475)
	room.Lamp = rooms.LampPtr(60)
	actor := newSalvageFakeActor(t, "LegacySalvager", room, true, 0)
	actor.char.Stats.Perception.Value = 5000
	actor.char.Stats.Perception.ValueAdj = 5000

	target := items.New(legacyId) // CraftedData == nil
	actor.char.StoreItem(target)

	res := Salvage(actor, SalvageOptions{TargetItemUuid: target.UUID.String()})
	if !res.Succeeded {
		t.Fatalf("expected Succeeded=true, got Reason=%q", res.Reason)
	}
	if craftedCalled {
		t.Fatal("legacy CraftedData==nil item must not enter staged crafted salvage path")
	}
	if len(res.MaterialIds) == 0 {
		t.Fatal("expected recovered legacy recipe ingredients on huge margin win")
	}
	for _, id := range res.MaterialIds {
		if id != ingotId {
			t.Errorf("unexpected MaterialId %d, want %d", id, ingotId)
		}
	}
}
