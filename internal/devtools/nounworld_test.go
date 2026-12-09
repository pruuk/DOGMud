package devtools

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
)

// TestLoadNounZoneRooms reads one shipped zone with boot's loader and counts
// its room files on disk by its own walk: they agree, and a missing zone is
// an error.
func TestLoadNounZoneRooms(t *testing.T) {
	const world = `../../_datafiles/world/dogmud`
	zones, err := NounWorldZones(world)
	if err != nil || len(zones) < 40 {
		t.Fatalf("NounWorldZones = %d zones, %v", len(zones), err)
	}
	loaded, onDisk, err := LoadNounZoneRooms(world, `amber_valley`)
	if err != nil || len(loaded) == 0 || len(loaded) != onDisk {
		t.Fatalf("loaded %d rooms, %d files on disk, %v", len(loaded), onDisk, err)
	}
	if _, _, err := LoadNounZoneRooms(world, `no_such_zone`); err == nil {
		t.Error("a zone folder that does not exist must be an error")
	}
}

// TestSentenceAround holds the one-line sentence the 3n tools quote.
func TestSentenceAround(t *testing.T) {
	text := "First one.\nThe  market\ncross rises. Last?"
	i := strings.Index(text, "cross")
	if got := SentenceAround(text, i, i+5); got != "The market cross rises." {
		t.Errorf("got %q", got)
	}
}

// TestLoadNounWorldData_LoadsAndRestores holds what the 3n world checks and
// tools call into (skeptics A-002): the keyword table, the item specs and
// the mob specs of the shipped world load, and restore puts back what was
// seeded before.
func TestLoadNounWorldData_LoadsAndRestores(t *testing.T) {
	const world = `../../_datafiles/world/dogmud`
	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(world)
	configs.SetConfigForTest(t, cfg)

	const seededItem, seededMob = 99901, 99902
	t.Cleanup(keywords.SeedKeywordsForTest())
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{seededItem: {ItemId: seededItem, Name: "seeded thing"}}))
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{seededMob: {MobId: seededMob}}, map[int]*mobs.Mob{}))

	if _, err := LoadNounWorldData(`../../_datafiles/world/elsewhere`); err == nil {
		t.Fatal("a dataFiles the config does not name must be refused")
	}
	if items.GetItemSpec(seededItem) == nil || mobs.GetMobSpec(seededMob) == nil {
		t.Fatal("a refused call must load nothing")
	}

	start := time.Now()
	restore, err := LoadNounWorldData(world)
	if err != nil {
		t.Fatalf("LoadNounWorldData: %v", err)
	}
	t.Logf("LoadNounWorldData took %v", time.Since(start))

	if got := keywords.TryDirectionAlias("n"); got != "north" {
		t.Errorf(`direction alias "n" = %q, want "north"`, got)
	}
	if items.GetItemSpec(20097) == nil {
		t.Error("Hooded Lantern (20097) is not an item spec")
	}
	if mobs.GetMobSpec(9491) == nil {
		t.Error("Dewey (9491) is not a mob spec")
	}
	if items.GetItemSpec(seededItem) != nil || mobs.GetMobSpec(seededMob) != nil {
		t.Error("the seeded item and mob must give way to the world's")
	}

	restore()
	if items.GetItemSpec(seededItem) == nil {
		t.Error("restore must put the seeded item back")
	}
	if mobs.GetMobSpec(seededMob) == nil {
		t.Error("restore must put the seeded mob back")
	}
	if items.GetItemSpec(20097) != nil || mobs.GetMobSpec(9491) != nil {
		t.Error("restore must take the world's specs away")
	}
	if got := keywords.TryDirectionAlias("n"); got != "n" {
		t.Errorf(`after restore, "n" = %q, want the seeded empty table's "n"`, got)
	}
}

// TestLoadNounWorldData_RestoresCombatMessages holds that restore also puts
// back the attack and defence messages items.LoadDataFilesE swaps in beside
// the item specs (Task 6 review I3, 3n): seeded empty, they are the world's
// while loaded and empty again after restore.
func TestLoadNounWorldData_RestoresCombatMessages(t *testing.T) {
	const world = `../../_datafiles/world/dogmud`
	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(world)
	configs.SetConfigForTest(t, cfg)
	t.Cleanup(items.SeedAttackMessagesForTest(nil))
	t.Cleanup(items.SeedDefenseMessagesForTest(nil))

	attack := func() items.AttackOptions { return items.GetPreAttackMessage(items.Generic, items.Prepare) }
	defence := func() items.DefenseMessageTriad {
		return items.RenderDefenseMessage(items.DefencePoolFor(combatvocab.DefenceDodge), false, 0.5, nil, 0)
	}
	if !reflect.ValueOf(attack()).IsZero() || defence() != (items.DefenseMessageTriad{}) {
		t.Fatal("seeded empty, the attack and defence messages must be empty")
	}

	restore, err := LoadNounWorldData(world)
	if err != nil {
		t.Fatalf("LoadNounWorldData: %v", err)
	}
	if reflect.ValueOf(attack()).IsZero() || defence() == (items.DefenseMessageTriad{}) {
		t.Fatal("loaded, the world's attack and defence messages must be in place")
	}

	restore()
	if !reflect.ValueOf(attack()).IsZero() {
		t.Error("restore must put back the seeded empty attack messages")
	}
	if defence() != (items.DefenseMessageTriad{}) {
		t.Error("restore must put back the seeded empty defence messages")
	}
}
