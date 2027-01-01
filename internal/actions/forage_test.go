package actions

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
)

// ---------------------------------------------------------------------------
// forage-test-specific helpers
// ---------------------------------------------------------------------------

// forageFakeActor is a minimal Actor with a configurable room. It records
// SendText messages for assertion. It satisfies the full Actor interface.
type forageFakeActor struct {
	awardRecorder // records Actor.AwardResolved calls
	char          *characters.Character
	room          *rooms.Room
	name          string
	isPlayer      bool
	userId        int
	mobInstId     int
	sent          []string
}

func newForageFakeActor(t *testing.T, name string, room *rooms.Room, isPlayer bool, userId int) *forageFakeActor {
	t.Helper()
	c := &characters.Character{
		Name:       name,
		Conditions: conditions.New(),
	}
	c.Stats.Perception.ValueAdj = 100
	return &forageFakeActor{
		char:     c,
		room:     room,
		name:     name,
		isPlayer: isPlayer,
		userId:   userId,
	}
}

func newForageMobActor(t *testing.T, mob *mobs.Mob, room *rooms.Room) *forageFakeActor {
	t.Helper()
	c := &characters.Character{
		Name:       mob.Character.Name,
		Conditions: conditions.New(),
	}
	return &forageFakeActor{
		char:      c,
		room:      room,
		name:      mob.Character.Name,
		isPlayer:  false,
		mobInstId: mob.InstanceId,
	}
}

func (a *forageFakeActor) GetCharacter() *characters.Character { return a.char }
func (a *forageFakeActor) GetRoom() *rooms.Room                { return a.room }
func (a *forageFakeActor) GetName() string                     { return a.name }
func (a *forageFakeActor) IsPlayer() bool                      { return a.isPlayer }
func (a *forageFakeActor) GetUserId() int                      { return a.userId }
func (a *forageFakeActor) GetMobInstanceId() int               { return a.mobInstId }
func (a *forageFakeActor) AddCondition(_ int, _ string)        {}
func (a *forageFakeActor) OnSkillUse(_ string) bool            { return false }
func (a *forageFakeActor) OnStatUse(_ string) bool             { return false }
func (a *forageFakeActor) SendText(_ messaging.Category, msg string) {
	a.sent = append(a.sent, msg)
}

func (a *forageFakeActor) SendBlankLine(_ messaging.Category) {
	a.sent = append(a.sent, "")
}

// newForageTestRoom builds a minimal Room with the specified biome string.
// biomeId is written directly to Room.Biome; the biome registry lookup in
// GetBiome() will either find it (if seeded) or fall back to "default".
func newForageTestRoom(t *testing.T, roomId int, biomeId string) *rooms.Room {
	t.Helper()
	return &rooms.Room{RoomId: roomId, Biome: biomeId}
}

// newForageTestMob builds a minimal Mob with an InstanceId.
func newForageTestMob(t *testing.T, instId int, name string, roomId int) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{
		InstanceId: instId,
	}
	m.Character.Name = name
	m.Character.Conditions = conditions.New()
	m.Character.RoomId = roomId
	return m
}

// seedForageBiomes registers a minimal forest biome so that rooms with
// Biome: "forest" resolve correctly via rooms.GetBiome in test context.
// Returns a cleanup function to restore the original registry.
func seedForageBiomes(t *testing.T) func() {
	t.Helper()
	return rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"forest": {
			BiomeId:      "forest",
			Name:         "Forest",
			Symbol:       "T",
			MovementCost: 1.5,
		},
		"default": {
			BiomeId:      "default",
			Name:         "Default",
			Symbol:       "•",
			MovementCost: 1.0,
		},
	})
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// TestForage_NonForagableBiomeReturnsEmpty confirms the action
// returns Found=false with a reason when the actor's biome has
// no entry in forager.ForageYields. An empty/unset biome resolves
// to the "default" biomeId which is not in ForageYields.
func TestForage_NonForagableBiomeReturnsEmpty(t *testing.T) {
	// Room.Biome="" → GetBiome() falls back to "default" (BiomeId="default").
	// "default" is not in ForageYields → biome gate fires.
	room := newForageTestRoom(t, 9301, "")
	user := newForageFakeActor(t, "ForageTester", room, true, 1)

	result := Forage(user, ForageOptions{})

	if result.Found {
		t.Error("expected Found=false for non-foragable biome")
	}
	if result.Reason == "" {
		t.Error("expected Reason to be set on biome failure")
	}
	if result.RollHappened {
		t.Error("expected RollHappened=false (no roll on biome failure)")
	}
}

// TestForage_CooldownGate confirms a second call within 6 rounds
// returns OnCooldown=true and skips the roll.
func TestForage_CooldownGate(t *testing.T) {
	cleanup := seedForageBiomes(t)
	defer cleanup()

	room := newForageTestRoom(t, 9302, "forest")
	user := newForageFakeActor(t, "ForageTester2", room, true, 2)

	_ = Forage(user, ForageOptions{})
	second := Forage(user, ForageOptions{})

	if !second.OnCooldown {
		t.Error("second call within 6-round window should return OnCooldown=true")
	}
	if second.RollHappened {
		t.Error("OnCooldown path should not roll")
	}
}

// TestForage_ZoneOverlayPlayerOnly proves the zone-forage overlay is gated
// on IsPlayer(). Forage() is a SHARED entry point — both the player command
// and the NPC forager path (behaviortree/mobcommands → actions.Forage) call
// it — so the zone/weather overlay must only apply for player actors. Here a
// UserActor foraging in a zone with a seeded overlay CAN receive the overlay
// item, while a MobActor foraging in the SAME zone NEVER does. That gate is
// the guard against zone/weather-gated ultra-rare reagents leaking into
// vendor stock via forager NPCs.
func TestForage_ZoneOverlayPlayerOnly(t *testing.T) {
	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	// Seed ONLY the overlay item as a valid spec. Every base forest
	// forageable is therefore invalid, so the ONLY way Forage() reports
	// Found=true is by picking the overlay item — a clean observable signal
	// (items aren't loaded in unit-test context, so an unseeded pick yields
	// IsValid()=false → Found stays false).
	const overlayItemId = 999123
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		overlayItemId: {
			ItemId:  overlayItemId,
			Name:    "Overlay Reagent",
			Type:    items.Object,
			Subtype: items.Mundane,
		},
	})
	defer cleanupItems()

	const zone = "Overlay Test Zone"
	forager.ZoneForageYields[zone] = []int{overlayItemId}
	defer delete(forager.ZoneForageYields, zone)

	const trials = 200

	// forageOnce runs one fresh forage attempt (fresh actor each call so the
	// 6-round cooldown never collides) and reports whether the overlay item
	// was received. A very high Perception guarantees the search roll clears
	// the forest difficulty essentially every time, so a pool pick happens.
	forageOnce := func(isPlayer bool) bool {
		room := &rooms.Room{RoomId: 9400, Biome: "forest", Zone: zone}
		var actor *forageFakeActor
		if isPlayer {
			// userId 0 keeps the test hermetic (skips the ItemOwnership
			// event); IsPlayer() reads the bool field, not the userId.
			actor = newForageFakeActor(t, "OverlayPlayer", room, true, 0)
		} else {
			mob := newForageTestMob(t, 9400, "OverlayMob", room.RoomId)
			actor = newForageMobActor(t, mob, room)
		}
		actor.char.Stats.Perception.ValueAdj = 500
		res := Forage(actor, ForageOptions{})
		return res.Found && res.ItemId == overlayItemId
	}

	mobHits := 0
	for range trials {
		if forageOnce(false) {
			mobHits++
		}
	}
	if mobHits != 0 {
		t.Fatalf("MobActor received the zone-overlay item %d time(s) over %d forages; the overlay MUST be gated on IsPlayer and never reach NPC foragers", mobHits, trials)
	}

	playerHits := 0
	for range trials {
		if forageOnce(true) {
			playerHits++
		}
	}
	if playerHits == 0 {
		t.Fatalf("UserActor never received the zone-overlay item over %d forages; the player overlay path is not wiring Zone into ForageCore", trials)
	}
}

// TestForage_MobActorSilent confirms MobActor.SendText is not called.
func TestForage_MobActorSilent(t *testing.T) {
	cleanup := seedForageBiomes(t)
	defer cleanup()

	room := newForageTestRoom(t, 9303, "forest")
	mob := newForageTestMob(t, 9999, "ForageMob", room.RoomId)
	actor := newForageMobActor(t, mob, room)

	_ = Forage(actor, ForageOptions{})

	if len(actor.sent) != 0 {
		t.Errorf("MobActor should be silent; got %d messages", len(actor.sent))
	}
}

// ---------------------------------------------------------------------------
// U10b-1 Task 15: the forage award
// ---------------------------------------------------------------------------

// A resolved forage awards exactly once, whatever it turned up, and the weight
// follows the find.
//
// ⚠️ THIS SITE IS A GAIN, and it is the only one in Phase C that is. Forage was
// SUCCESS-ONLY -- the award sat inside the found-an-item path, so a forager who
// turned up nothing trained nothing at all. A fruitless forage is a resolved
// contest and now pays ProgressionFailureFraction.
//
// Both outcomes are asserted through one run rather than forced, because
// ForageCore's find odds are not pinnable from here without reaching into the
// forager package. The award count and the won/Found agreement hold for either
// outcome, so nothing flakes.
func TestForage_AwardsOncePerResolvedForageAndFollowsTheFind(t *testing.T) {
	pinConfigForTest(t)
	cleanup := seedForageBiomes(t)
	defer cleanup()

	room := newForageTestRoom(t, 9401, "forest")
	actor := newForageFakeActor(t, "ForageAward", room, true, 41)

	result := Forage(actor, ForageOptions{})

	if !result.RollHappened {
		t.Fatal("fixture did not resolve a forage; nothing to assert")
	}
	if got := len(actor.awards); got != 1 {
		t.Fatalf("a resolved forage produced %d awards, want exactly 1", got)
	}

	// won follows the CONTEST, not whether an item reached the backpack.
	//
	// The "crumbles in your hands" branch is a found item that failed to
	// construct -- items.New returned an invalid item -- and it leaves
	// result.Found false while Reason is "item invalid". That is a data
	// problem, not a contest the forager lost, so it counts as a win.
	//
	// This distinction is not academic here: a test binary seeds no item
	// registry, so in THIS fixture the crumbles path is the common outcome,
	// not a corner. An earlier draft asserted won == result.Found and failed
	// for exactly that reason.
	wonTheContest := result.Found || result.Reason == "item invalid"
	if actor.awards[0].won != wonTheContest {
		t.Errorf("forage reported won=%v but the contest outcome was %v (Found=%v, Reason=%q)",
			actor.awards[0].won, wonTheContest, result.Found, result.Reason)
	}
	if _, n := actor.awardedCandidate(string(skills.Search)); n != 1 {
		t.Errorf("the award named the search skill %d times, want 1", n)
	}
}

// A forage that never ROLLED awards nothing.
//
// The biome gate returns before RollHappened is set, so there is no contest and
// no loss to pay a fraction on. Without this, foraging a paved street would
// have become a free progression tick the moment losing started paying -- the
// same hazard Search's rolledAgainstSomething gate guards.
func TestForage_ANonForagableBiomeAwardsNothing(t *testing.T) {
	pinConfigForTest(t)

	room := newForageTestRoom(t, 9402, "") // falls back to "default", not foragable
	actor := newForageFakeActor(t, "ForageNoBiome", room, true, 42)

	result := Forage(actor, ForageOptions{})

	if result.RollHappened {
		t.Fatal("fixture premise: the biome gate must stop this before any roll")
	}
	if got := len(actor.awards); got != 0 {
		t.Errorf("a forage that never rolled produced %d awards, want 0", got)
	}
}

// withStubForageCore replaces forageCoreFn for the duration of a test.
func withStubForageCore(t *testing.T, fn func(forager.ForageAttempt) forager.ForageResult) {
	t.Helper()
	prev := forageCoreFn
	forageCoreFn = fn
	t.Cleanup(func() { forageCoreFn = prev })
}

// TestForage_StampsMaterialQualityByTierAndMargin verifies that actions.Forage
// stamps Poor/Standard/Fine quality onto found items with MaterialTier > 0
// before rendering DisplayName and acquiring, while leaving MaterialTier == 0
// items at QualityStandard.
func TestForage_StampsMaterialQualityByTierAndMargin(t *testing.T) {
	pinRefineBalanceForTest(t)
	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	const (
		tieredItemId    = 99801
		nonTieredItemId = 99802
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		tieredItemId: {
			ItemId:       tieredItemId,
			Name:         "Iron Ore",
			Type:         items.Object,
			Subtype:      items.Mundane,
			IsComponent:  true,
			MaterialTier: 1,
			Value:        5,
		},
		nonTieredItemId: {
			ItemId:       nonTieredItemId,
			Name:         "Wild Apple",
			Type:         items.Food,
			Subtype:      items.Edible,
			MaterialTier: 0,
			Value:        5,
		},
	})
	defer cleanupItems()

	cases := []struct {
		name        string
		itemId      int
		normMargin  float64
		wantQuality items.MaterialQuality
		wantName    string
	}{
		{"tiered poor margin", tieredItemId, 0.10, items.QualityPoor, "Poor Iron Ore"},
		{"tiered standard margin", tieredItemId, 0.50, items.QualityStandard, "Iron Ore"},
		{"tiered fine margin", tieredItemId, 0.95, items.QualityFine, "Fine Iron Ore"},
		{"non-tiered low margin stays standard", nonTieredItemId, 0.10, items.QualityStandard, "Wild Apple"},
		{"non-tiered high margin stays standard", nonTieredItemId, 0.95, items.QualityStandard, "Wild Apple"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withStubForageCore(t, func(forager.ForageAttempt) forager.ForageResult {
				return forager.ForageResult{
					Found:         true,
					ItemId:        tc.itemId,
					ContestResult: syntheticContestResult(true, tc.normMargin),
				}
			})

			room := newForageTestRoom(t, 9450, "forest")
			actor := newForageFakeActor(t, "QualityForager", room, true, 0)
			res := Forage(actor, ForageOptions{})

			if !res.Found {
				t.Fatalf("expected Found=true, got Reason=%q", res.Reason)
			}
			if res.ItemName != tc.wantName {
				t.Errorf("ItemName = %q, want %q", res.ItemName, tc.wantName)
			}

			joined := strings.Join(actor.sent, "\n")
			if !strings.Contains(joined, items.MidSentenceName(tc.wantName)) {
				t.Errorf("player find message %q should contain %q", joined, items.MidSentenceName(tc.wantName))
			}

			var foundItem *items.Item
			for _, pool := range CarriedMaterialPools(actor.char) {
				for i := range *pool {
					if (*pool)[i].ItemId == tc.itemId {
						foundItem = &(*pool)[i]
						break
					}
				}
			}
			if foundItem == nil {
				t.Fatalf("expected item %d in actor inventory", tc.itemId)
			}
			if foundItem.MaterialQuality != tc.wantQuality {
				t.Errorf("carried item MaterialQuality = %v, want %v", foundItem.MaterialQuality, tc.wantQuality)
			}
		})
	}
}

type stubWeatherExporter struct {
	weatherType string
}

func (s stubWeatherExporter) GetExportedFunction(funcName string) (any, bool) {
	if funcName != "GetWeather" {
		return nil, false
	}
	return func(string) map[string]any {
		return map[string]any{"type": s.weatherType}
	}, true
}

func withStubWeather(t *testing.T, weatherType string) {
	t.Helper()
	prev := functionExporters
	functionExporters = []FunctionExporter{stubWeatherExporter{weatherType: weatherType}}
	t.Cleanup(func() { functionExporters = prev })
}

// TestForage_ZoneGatheringDisabledRefusesWithoutCooldown confirms that a zone
// with gathering.enabled=false refuses foraging with Reason "zone gathering
// disabled", emits the player refusal line, and does NOT consume the "forage"
// cooldown.
func TestForage_ZoneGatheringDisabledRefusesWithoutCooldown(t *testing.T) {
	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	const disabledZone = "Barren Sanctuary"
	cleanupRooms := rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		disabledZone: {
			Name: disabledZone,
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled: false,
			},
		},
	})
	defer cleanupRooms()

	room := &rooms.Room{RoomId: 9460, Biome: "forest", Zone: disabledZone}
	if ForageableBiome(room) {
		t.Error("ForageableBiome(room) = true, want false when zone gathering is disabled")
	}
	user := newForageFakeActor(t, "DisabledZonePlayer", room, true, 0)

	res := Forage(user, ForageOptions{})

	if res.Found {
		t.Error("expected Found=false when zone gathering is disabled")
	}
	if res.Reason != "zone gathering disabled" {
		t.Errorf("Reason = %q, want %q", res.Reason, "zone gathering disabled")
	}
	if res.RollHappened {
		t.Error("expected RollHappened=false when zone gathering is disabled")
	}
	if res.OnCooldown {
		t.Error("expected OnCooldown=false when zone gathering is disabled")
	}
	if cd := user.char.GetCooldown("forage"); cd != 0 {
		t.Errorf("forage cooldown = %d, want 0 (must not burn cooldown on disabled zone)", cd)
	}
	joined := strings.Join(user.sent, "\n")
	if !strings.Contains(joined, "There is nothing here worth foraging.") {
		t.Errorf("expected player refusal message, got %q", joined)
	}
}

// TestForage_ZoneGatheringUnifiedPlayerAndMob confirms that when a zone has
// Gathering configured, actions.Forage projects the full ZoneGatherInput plus
// Zone and Weather identically for both UserActor and MobActor.
func TestForage_ZoneGatheringUnifiedPlayerAndMob(t *testing.T) {
	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	cfg := configs.GetConfig()
	cfg.Balance.GatherTierRarityBase = 3.0
	cfg.Balance.GatherSharedMaterialWeight = 2.0
	cfg.Balance.GatherSpecificMaterialWeight = 1.0
	configs.SetConfigForTest(t, cfg)

	withStubWeather(t, "storm")

	const oreId = 99810
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		oreId: {
			ItemId:             oreId,
			Name:               "Iron Ore",
			Type:               items.Object,
			Subtype:            items.Mundane,
			IsComponent:        true,
			ComponentTag:       "iron-ore",
			MaterialTier:       1,
			MaterialCategories: []string{"raw_ore"},
		},
	})
	defer cleanupItems()

	const zone = "Configured Highland"
	cleanupRooms := rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		zone: {
			Name: zone,
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:       true,
				AllowInterior: true,
				MaxTier:       6,
				Categories:    []string{"raw_ore", "raw_herb"},
				Leans:         map[string]float64{"iron-ore": 1.5},
				NightLeans:    map[string]float64{"moonpetal": 2.0},
				StormLeans:    map[string]float64{"stormfront-residue": 3.0},
				T6Allowlist:   []string{"starheart-crystal"},
			},
		},
	})
	defer cleanupRooms()

	for _, isPlayer := range []bool{true, false} {
		label := "MobActor"
		if isPlayer {
			label = "UserActor"
		}
		t.Run(label, func(t *testing.T) {
			var captured forager.ForageAttempt
			withStubForageCore(t, func(a forager.ForageAttempt) forager.ForageResult {
				captured = a
				return forager.ForageResult{}
			})

			room := &rooms.Room{RoomId: 9461, Biome: "forest", Zone: zone}
			var actor *forageFakeActor
			if isPlayer {
				actor = newForageFakeActor(t, "UnifiedPlayer", room, true, 0)
			} else {
				mob := newForageTestMob(t, 9461, "UnifiedMob", room.RoomId)
				actor = newForageMobActor(t, mob, room)
			}

			_ = Forage(actor, ForageOptions{})

			if captured.Zone != zone {
				t.Errorf("Zone = %q, want %q", captured.Zone, zone)
			}
			if captured.Weather != "storm" {
				t.Errorf("Weather = %q, want %q", captured.Weather, "storm")
			}
			if captured.ZoneGather == nil {
				t.Fatal("ZoneGather is nil, want populated ZoneGatherInput")
			}
			zg := captured.ZoneGather
			if !zg.Config.Enabled || !zg.Config.AllowInterior || zg.Config.MaxTier != 6 {
				t.Errorf("Config Enabled=%v AllowInterior=%v MaxTier=%d, want true / true / 6",
					zg.Config.Enabled, zg.Config.AllowInterior, zg.Config.MaxTier)
			}
			if !slices.Equal(zg.Config.Categories, []string{"raw_ore", "raw_herb"}) {
				t.Errorf("Categories = %v, want [raw_ore raw_herb]", zg.Config.Categories)
			}
			if zg.Config.Leans["iron-ore"] != 1.5 {
				t.Errorf("Leans[iron-ore] = %v, want 1.5", zg.Config.Leans["iron-ore"])
			}
			if zg.Config.NightLeans["moonpetal"] != 2.0 {
				t.Errorf("NightLeans[moonpetal] = %v, want 2.0", zg.Config.NightLeans["moonpetal"])
			}
			if zg.Config.StormLeans["stormfront-residue"] != 3.0 {
				t.Errorf("StormLeans[stormfront-residue] = %v, want 3.0", zg.Config.StormLeans["stormfront-residue"])
			}
			if !slices.Equal(zg.Config.T6Allowlist, []string{"starheart-crystal"}) {
				t.Errorf("T6Allowlist = %v, want [starheart-crystal]", zg.Config.T6Allowlist)
			}
			if zg.RarityBase != 3.0 || zg.SharedWeight != 2.0 || zg.SpecificWeight != 1.0 {
				t.Errorf("weights = (RarityBase=%v, Shared=%v, Specific=%v), want (3, 2, 1)",
					zg.RarityBase, zg.SharedWeight, zg.SpecificWeight)
			}
			if len(zg.Catalog) == 0 {
				t.Fatal("Catalog is empty, want projected item specs")
			}
			foundOre := false
			for _, c := range zg.Catalog {
				if c.ItemId == oreId && c.ComponentTag == "iron-ore" && c.MaterialTier == 1 {
					foundOre = true
					break
				}
			}
			if !foundOre {
				t.Errorf("Catalog missing projected ore spec (id=%d)", oreId)
			}
		})
	}
}

// TestForage_ZoneGatheringEndToEndStampsQuality runs actions.Forage through
// live forager.ForageCore on a configured zone and confirms the resulting
// material lands in inventory with CE-3 MaterialQuality stamped.
func TestForage_ZoneGatheringEndToEndStampsQuality(t *testing.T) {
	pinRefineBalanceForTest(t)
	cfg := configs.GetConfig()
	cfg.Balance.GatherTierRarityBase = 3.0
	cfg.Balance.GatherSharedMaterialWeight = 2.0
	cfg.Balance.GatherSpecificMaterialWeight = 1.0
	configs.SetConfigForTest(t, cfg)

	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	const oreId = 99820
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		oreId: {
			ItemId:             oreId,
			Name:               "Iron Ore",
			Type:               items.Object,
			Subtype:            items.Mundane,
			IsComponent:        true,
			ComponentTag:       "iron-ore",
			MaterialTier:       1,
			MaterialCategories: []string{"raw_ore"},
			Value:              5,
		},
	})
	defer cleanupItems()

	const zone = "Live Configured Quarry"
	cleanupRooms := rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		zone: {
			Name: zone,
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    1,
				Categories: []string{"raw_ore"},
			},
		},
	})
	defer cleanupRooms()

	room := &rooms.Room{RoomId: 9462, Biome: "forest", Zone: zone}
	actor := newForageFakeActor(t, "EndToEndForager", room, true, 0)
	// Very high Perception guarantees the static-difficulty search roll clears
	// forest difficulty (120) with a strong margin, stamping Fine quality.
	actor.char.Stats.Perception.ValueAdj = 500

	res := Forage(actor, ForageOptions{})
	if !res.Found {
		t.Fatalf("expected Found=true on live zone-configured forage, got Reason=%q", res.Reason)
	}
	if res.ItemId != oreId {
		t.Fatalf("ItemId = %d, want %d", res.ItemId, oreId)
	}

	var foundItem *items.Item
	for _, pool := range CarriedMaterialPools(actor.char) {
		for i := range *pool {
			if (*pool)[i].ItemId == oreId {
				foundItem = &(*pool)[i]
				break
			}
		}
	}
	if foundItem == nil {
		t.Fatalf("expected item %d in actor inventory", oreId)
	}
	if foundItem.MaterialQuality != items.QualityFine {
		t.Errorf("carried item MaterialQuality = %v, want %v (high-margin roll)", foundItem.MaterialQuality, items.QualityFine)
	}
}

// TestForage_LegacyZonePreservesMobIsolationAndDropOnlyFilter confirms that an
// unconfigured zone (Gathering == nil) keeps Zone/Weather empty for MobActor,
// populates DropOnlyFilter, and excludes DropOnly items from live legacy rolls.
func TestForage_LegacyZonePreservesMobIsolationAndDropOnlyFilter(t *testing.T) {
	cleanupBiomes := seedForageBiomes(t)
	defer cleanupBiomes()

	withStubWeather(t, "storm")

	const (
		dropOnlyId = 99830
		normalId   = 99831
	)
	cleanupItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		dropOnlyId: {
			ItemId:   dropOnlyId,
			Name:     "Boss Core",
			Type:     items.Object,
			Subtype:  items.Mundane,
			DropOnly: true,
		},
		normalId: {
			ItemId:   normalId,
			Name:     "Common Herb",
			Type:     items.Object,
			Subtype:  items.Mundane,
			DropOnly: false,
		},
	})
	defer cleanupItems()

	const legacyZone = "Legacy Unconfigured Wilds"
	cleanupRooms := rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		legacyZone: {
			Name:      legacyZone,
			Gathering: nil,
		},
	})
	defer cleanupRooms()

	t.Run("mob actor keeps Zone and Weather empty and gets DropOnlyFilter", func(t *testing.T) {
		var captured forager.ForageAttempt
		withStubForageCore(t, func(a forager.ForageAttempt) forager.ForageResult {
			captured = a
			return forager.ForageResult{}
		})

		room := &rooms.Room{RoomId: 9463, Biome: "forest", Zone: legacyZone}
		mob := newForageTestMob(t, 9463, "LegacyMob", room.RoomId)
		actor := newForageMobActor(t, mob, room)

		_ = Forage(actor, ForageOptions{})

		if captured.ZoneGather != nil {
			t.Error("ZoneGather should be nil for legacy zone")
		}
		if captured.Zone != "" {
			t.Errorf("MobActor Zone = %q, want empty in legacy zone", captured.Zone)
		}
		if captured.Weather != "" {
			t.Errorf("MobActor Weather = %q, want empty in legacy zone", captured.Weather)
		}
		if captured.DropOnlyFilter == nil {
			t.Fatal("DropOnlyFilter is nil, want non-nil filter on legacy path")
		}
		if !captured.DropOnlyFilter(dropOnlyId) {
			t.Errorf("DropOnlyFilter(%d) = false, want true", dropOnlyId)
		}
		if captured.DropOnlyFilter(normalId) {
			t.Errorf("DropOnlyFilter(%d) = true, want false", normalId)
		}
	})

	t.Run("live legacy roll excludes DropOnly item", func(t *testing.T) {
		prevYields := forager.ForageYields["forest"]
		forager.ForageYields["forest"] = []int{dropOnlyId}
		defer func() { forager.ForageYields["forest"] = prevYields }()

		room := &rooms.Room{RoomId: 9464, Biome: "forest", Zone: legacyZone}
		actor := newForageFakeActor(t, "LegacyPlayer", room, true, 0)
		actor.char.Stats.Perception.ValueAdj = 500

		res := Forage(actor, ForageOptions{})
		if res.Found {
			t.Fatalf("legacy roll returned DropOnly item %d; DropOnlyFilter must exclude it", res.ItemId)
		}
	})
}

// TestZoneGatherConfigFieldParity guards against silent drift between
// rooms.ZoneGatheringConfig and its pure mirror forager.ZoneGatherConfig
// projected by buildZoneGatherInput.
func TestZoneGatherConfigFieldParity(t *testing.T) {
	rt := reflect.TypeFor[rooms.ZoneGatheringConfig]()
	ft := reflect.TypeFor[forager.ZoneGatherConfig]()
	if rt.NumField() != ft.NumField() {
		t.Fatalf("rooms.ZoneGatheringConfig has %d fields, forager.ZoneGatherConfig has %d; update buildZoneGatherInput projection",
			rt.NumField(), ft.NumField())
	}
	for i := range rt.NumField() {
		if rt.Field(i).Name != ft.Field(i).Name {
			t.Errorf("field %d mismatch: rooms=%q vs forager=%q", i, rt.Field(i).Name, ft.Field(i).Name)
		}
	}
}

func TestForageableBiome_AllowInteriorAndLegacyFallback(t *testing.T) {
	cleanupBiomes := rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"forest":   {BiomeId: "forest", Name: "Forest"},
		"interior": {BiomeId: "interior", Name: "Interior"},
		"plains":   {BiomeId: "plains", Name: "Plains"},
		"default":  {BiomeId: "default", Name: "Default"},
	})
	defer cleanupBiomes()

	cleanupRooms := rooms.SeedRoomsForTest(nil, map[string]*rooms.ZoneConfig{
		"LegacyZone": {
			Name:      "LegacyZone",
			Gathering: nil,
		},
		"StandardZone": {
			Name: "StandardZone",
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:       true,
				AllowInterior: false,
				MaxTier:       2,
				Categories:    []string{"raw_ore"},
			},
		},
		"CrashInterior": {
			Name: "CrashInterior",
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:       true,
				AllowInterior: true,
				MaxTier:       5,
				Categories:    []string{"raw_ore"},
			},
		},
		"DisabledInterior": {
			Name: "DisabledInterior",
			Gathering: &rooms.ZoneGatheringConfig{
				Enabled:       false,
				AllowInterior: true,
			},
		},
	})
	defer cleanupRooms()

	cases := []struct {
		name string
		room *rooms.Room
		want bool
	}{
		{"legacy forest allowed via ForageYields", &rooms.Room{RoomId: 1, Zone: "LegacyZone", Biome: "forest"}, true},
		{"legacy plains refused (not in ForageYields)", &rooms.Room{RoomId: 2, Zone: "LegacyZone", Biome: "plains"}, false},
		{"legacy interior refused", &rooms.Room{RoomId: 3, Zone: "LegacyZone", Biome: "interior"}, false},
		{"configured plains allowed", &rooms.Room{RoomId: 4, Zone: "StandardZone", Biome: "plains"}, true},
		{"configured interior refused when AllowInterior=false", &rooms.Room{RoomId: 5, Zone: "StandardZone", Biome: "interior"}, false},
		{"configured interior allowed when Enabled && AllowInterior", &rooms.Room{RoomId: 6, Zone: "CrashInterior", Biome: "interior"}, true},
		{"disabled zone interior refused even if AllowInterior=true", &rooms.Room{RoomId: 7, Zone: "DisabledInterior", Biome: "interior"}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ForageableBiome(tc.room); got != tc.want {
				t.Errorf("ForageableBiome(%+v) = %v, want %v", tc.room, got, tc.want)
			}
		})
	}
}
