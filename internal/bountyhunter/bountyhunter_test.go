package bountyhunter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func TestScaledStatpool(t *testing.T) {
	// clamp(round(base + gold*perGold), min, max)
	// math.Round uses half-away-from-zero: Round(462.5) = 463
	cases := []struct{ gold, want int }{
		{300, 325},  // round(250 + 75.0)   = 325
		{600, 400},  // round(250 + 150.0)  = 400
		{850, 463},  // round(250 + 212.5)  = 463 (half-away-from-zero)
		{1000, 500}, // round(250 + 250.0)  = 500, at max cap
		{100, 300},  // round(250 + 25.0)   = 275, clamped to min 300
	}
	for _, c := range cases {
		got := scaledStatpool(c.gold, 250, 0.25, 300, 500)
		if got != c.want {
			t.Fatalf("scaledStatpool(%d) = %d, want %d", c.gold, got, c.want)
		}
	}
}

func TestGearGold(t *testing.T) {
	if g := gearGold(500, 3); g != 166 {
		t.Fatalf("gearGold(500,3) = %d, want 166", g)
	}
	if g := gearGold(300, 3); g != 100 {
		t.Fatalf("gearGold(300,3) = %d, want 100", g)
	}
	if g := gearGold(500, 0); g != 500 {
		t.Fatalf("gearGold with 0 divisor should guard to /1, got %d", g)
	}
}

// TestBountyHunterGearCalibration_Divisor3AndFullResale verifies CE-2 bounty
// hunter recalibration: with BountyHunterGearGoldDivisor=3, gearGold spans
// [100, 166] across statpool 300..500, delta affix budgets on 5-15g templates
// span [43, 75] points, and spawnHunter equips un-discounted gear (valueRatio
// = 1.0, not InstanceLootValueRatio = 0.55).
func TestBountyHunterGearCalibration_Divisor3AndFullResale(t *testing.T) {
	const (
		divisor = 3
		scalar  = 7.0
	)

	// 1. Verify gearGold range [100, 166] across statpool 300..500.
	minGG := gearGold(300, divisor)
	maxGG := gearGold(500, divisor)
	if minGG != 100 || maxGG != 166 {
		t.Fatalf("gearGold range with divisor %d = [%d, %d], want [100, 166]", divisor, minGG, maxGG)
	}

	// 2. Verify delta affix budgets on 5-15g templates fall in [43, 75] pts.
	minDelta := items.CalcValueBudgetDelta(minGG, 15, scalar)
	maxDelta := items.CalcValueBudgetDelta(maxGG, 5, scalar)
	if minDelta != 43 {
		t.Errorf("min delta budget (gg=%d, base=15g) = %d, want 43", minGG, minDelta)
	}
	if maxDelta != 75 {
		t.Errorf("max delta budget (gg=%d, base=5g) = %d, want 75", maxGG, maxDelta)
	}
	for _, baseVal := range []int{5, 10, 15} {
		for _, gg := range []int{minGG, 133, maxGG} {
			d := items.CalcValueBudgetDelta(gg, baseVal, scalar)
			if d < 43 || d > 75 {
				t.Errorf("CalcValueBudgetDelta(%d, %d, %.1f) = %d, want in [43, 75]", gg, baseVal, scalar, d)
			}
		}
	}

	// 3. Verify spawnHunter equips gear with valueRatio=1.0 (un-discounted),
	// NOT InstanceLootValueRatio=0.55.
	tmpDir := t.TempDir()
	factionsDir := filepath.Join(tmpDir, "factions")
	if err := os.MkdirAll(factionsDir, 0755); err != nil {
		t.Fatal(err)
	}
	factionYAML := `
faction_id: test_bounty_faction
display_name: "Test Bounty Faction"
description: "Test faction for bounty hunter calibration."
default_rep: 0
release_room: 7901
allies: []
enemies: []
`
	if err := os.WriteFile(filepath.Join(factionsDir, "test_bounty_faction.yaml"), []byte(factionYAML), 0644); err != nil {
		t.Fatal(err)
	}
	mudlog.SetupLogger(nil, "L", "", false)
	t.Setenv("DOGMUD_FACTIONS_DIR_OVERRIDE", factionsDir)
	if err := factions.LoadAllDefinitions(); err != nil {
		t.Fatalf("LoadAllDefinitions: %v", err)
	}

	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(tmpDir)
	cfg.Balance.BountyHunterBaseStatpool = 250
	cfg.Balance.BountyHunterStatpoolPerGold = 0.25
	cfg.Balance.BountyHunterMinStatpool = 300
	cfg.Balance.BountyHunterMaxStatpool = 500
	cfg.Balance.BountyHunterGearGoldDivisor = 3
	cfg.Balance.LootBudgetScalar = 7.0
	cfg.Balance.InstanceLootValueRatio = 0.55
	configs.SetConfigForTest(t, cfg)

	const itemId = 9901
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		itemId: {
			ItemId:  itemId,
			Name:    "Hunter Jerkin",
			Type:    items.Body,
			Subtype: items.Wearable,
			Value:   15,
		},
	}))

	const runs = 20
	var totalVal int
	for seed := int64(1); seed <= runs; seed++ {
		cleanupRooms := rooms.SeedRoomsForTest(map[int]*rooms.Room{
			7901: {RoomId: 7901, Zone: "Test Zone"},
		}, map[string]*rooms.ZoneConfig{})
		cleanupMobs := mobs.SeedMobsForTest(map[int]*mobs.Mob{
			hunterMobTemplateId: {
				MobId:    hunterMobTemplateId,
				Zone:     "Test Zone",
				LootPool: []int{itemId},
				Character: characters.Character{
					Name: "Bounty Hunter Probe",
				},
			},
		}, map[int]*mobs.Mob{})

		restoreRand := util.SetRandForTest(seed)
		instId := spawnHunter(88001, 1, 1000, "test_bounty_faction") // statpool=500 -> gg=166
		restoreRand()

		if instId == 0 {
			cleanupMobs()
			cleanupRooms()
			t.Fatalf("seed %d: spawnHunter returned 0", seed)
		}
		hunter := mobs.GetInstance(instId)
		if hunter == nil {
			cleanupMobs()
			cleanupRooms()
			t.Fatalf("seed %d: hunter instance %d not found", seed, instId)
		}

		worn := hunter.Character.Equipment.Body
		if worn.ItemId != itemId {
			cleanupMobs()
			cleanupRooms()
			t.Fatalf("seed %d: hunter body itemId = %d, want %d", seed, worn.ItemId, itemId)
		}
		if !worn.Affixed {
			cleanupMobs()
			cleanupRooms()
			t.Fatalf("seed %d: hunter gear should be Affixed=true", seed)
		}
		totalVal += worn.EffectiveValue()

		cleanupMobs()
		cleanupRooms()
	}

	meanVal := float64(totalVal) / float64(runs)
	// At gg=166 and valueRatio=1.0, mean EffectiveValue should be ~166g.
	// If InstanceLootValueRatio=0.55 were mistakenly passed, mean would be ~91g.
	if meanVal < 130 || meanVal > 210 {
		t.Fatalf("mean hunter gear EffectiveValue across %d spawns = %.1f, want within [130, 210] (~166g un-discounted at valueRatio=1.0)", runs, meanVal)
	}
}
