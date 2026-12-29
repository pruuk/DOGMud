package guards

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v2"
)

type instancedZoneConfig struct {
	Name      string `yaml:"name"`
	Instanced bool   `yaml:"instanced"`
}

type behaviorFile struct {
	Tree *behaviorNode `yaml:"tree"`
}

type behaviorNode struct {
	Do       string            `yaml:"do"`
	Zone     string            `yaml:"zone"`
	MinGold  int               `yaml:"min_gold"`
	Zones    map[string]string `yaml:"zones"`
	Children []*behaviorNode   `yaml:"children"`
}

type guardMobSpec struct {
	MobId     int `yaml:"mobid"`
	Zone      string
	Character struct {
		Name string `yaml:"name"`
	} `yaml:"character"`
	LootPool []int `yaml:"loot_pool"`
}

func collectPortalMinGold(node *behaviorNode, out map[string]int) {
	if node == nil {
		return
	}
	if node.Do == "open_instance_portal" && node.MinGold > 0 {
		if targetZone := node.Zones[node.Zone]; targetZone != "" {
			if existing, ok := out[targetZone]; !ok || node.MinGold < existing {
				out[targetZone] = node.MinGold
			}
		}
	}
	for _, child := range node.Children {
		collectPortalMinGold(child, out)
	}
}

// TestInstanceLootPoolValuesAtOrBelowZoneMinEntry is a fail-closed, data-driven
// world guard protecting CE-2's delta-budget parity invariant: every item in a
// mob's loot_pool inside any instanced: true zone must have a base template
// Value <= that zone's minimum portal entry fee. If a template's base Value
// exceeds the minimum entry fee, low entries produce dead-zone zero-delta drops
// or high entries double-dip on base stats. Any new instanced: true zone with
// loot_pool mobs must also have a mapped open_instance_portal min_gold entry
// fee or this guard fails closed.
func TestInstanceLootPoolValuesAtOrBelowZoneMinEntry(t *testing.T) {
	root := repoRoot(t)
	worldRoot := filepath.Join(root, "_datafiles", "world", "dogmud")

	// 1. Discover every instanced: true zone from rooms/*/zone-config.yaml.
	type instancedZone struct {
		dir  string
		name string
	}
	zonesByDir := make(map[string]instancedZone)
	zonesByName := make(map[string]instancedZone)

	roomsRoot := filepath.Join(worldRoot, "rooms")
	err := util.WalkDirTolerant(roomsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || d.Name() != "zone-config.yaml" {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var zc instancedZoneConfig
		if unmarshalErr := yaml.Unmarshal(raw, &zc); unmarshalErr != nil {
			t.Errorf("failed to parse %s: %v", path, unmarshalErr)
			return nil
		}
		if !zc.Instanced {
			return nil
		}
		dirName := filepath.Base(filepath.Dir(path))
		iz := instancedZone{dir: dirName, name: zc.Name}
		zonesByDir[dirName] = iz
		if zc.Name != "" {
			zonesByName[zc.Name] = iz
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking rooms for zone-config.yaml: %v", err)
	}
	if len(zonesByDir) == 0 {
		t.Fatal("found zero instanced: true zones; guard is not seeing world data")
	}

	// 2. Parse portal behaviors for open_instance_portal min_gold per zone.
	portalMinGold := make(map[string]int)
	behaviorsRoot := filepath.Join(worldRoot, "behaviors")
	err = util.WalkDirTolerant(behaviorsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var bf behaviorFile
		if unmarshalErr := yaml.Unmarshal(raw, &bf); unmarshalErr != nil {
			return nil
		}
		collectPortalMinGold(bf.Tree, portalMinGold)
		return nil
	})
	if err != nil {
		t.Fatalf("walking behaviors for portal min_gold: %v", err)
	}

	// Verify the known paid instanced zones match their portal behavior min_gold.
	expectedMinEntry := map[string]int{
		"instance_arena":        100,
		"instance_planar_oasis": 100,
		"crash_site_interior":   400,
	}
	for dirName, wantMin := range expectedMinEntry {
		iz, ok := zonesByDir[dirName]
		if !ok {
			t.Fatalf("expected instanced zone %q not found in rooms/*/zone-config.yaml", dirName)
		}
		gotMin, ok := portalMinGold[iz.name]
		if !ok {
			t.Fatalf("portal behavior for %q (%s) did not declare open_instance_portal min_gold", dirName, iz.name)
		}
		if gotMin != wantMin {
			t.Errorf("portal min_gold drift for %q (%s): behavior has %d, expected %d", dirName, iz.name, gotMin, wantMin)
		}
	}

	// 3. Load all item templates (id -> name, effective value).
	itemsByID := make(map[int]items.ItemSpec)
	itemsRoot := filepath.Join(worldRoot, "items")
	err = util.WalkDirTolerant(itemsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var it items.ItemSpec
		if unmarshalErr := yaml.Unmarshal(raw, &it); unmarshalErr != nil {
			return fmt.Errorf("unmarshal item %s: %w", path, unmarshalErr)
		}
		if it.ItemId != 0 {
			if it.Value < 1 && !it.Worthless {
				it.AutoCalculateValue()
			}
			itemsByID[it.ItemId] = it
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking items: %v", err)
	}
	if len(itemsByID) == 0 {
		t.Fatal("loaded zero items; guard is not seeing world data")
	}

	// 4. Walk all mobs and check every loot_pool item in every instanced: true zone.
	checkedByZone := make(map[string]int)
	mobsRoot := filepath.Join(worldRoot, "mobs")
	err = util.WalkDirTolerant(mobsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var m guardMobSpec
		if unmarshalErr := yaml.Unmarshal(raw, &m); unmarshalErr != nil {
			return nil
		}
		if len(m.LootPool) == 0 {
			return nil
		}

		// Match mob to an instanced: true zone by zone field or parent directory.
		parentDir := filepath.Base(filepath.Dir(path))
		iz, ok := zonesByName[m.Zone]
		if !ok {
			iz, ok = zonesByDir[parentDir]
		}
		if !ok {
			return nil
		}

		// Fail closed if an instanced: true zone with loot_pool mobs has no portal min_gold.
		minEntry, hasPortal := portalMinGold[iz.name]
		if !hasPortal || minEntry <= 0 {
			t.Errorf("instanced zone %q (%s) has loot_pool mob %d (%s) but no mapped open_instance_portal min_gold (fail-closed)",
				iz.dir, iz.name, m.MobId, m.Character.Name)
			return nil
		}

		for _, itemID := range m.LootPool {
			checkedByZone[iz.dir]++
			spec, exists := itemsByID[itemID]
			if !exists {
				t.Errorf("instanced zone %q (%s): mob %d (%s) references missing loot_pool item %d",
					iz.dir, iz.name, m.MobId, m.Character.Name, itemID)
				continue
			}
			if spec.Value > minEntry {
				t.Errorf("instanced zone %q (%s): mob %d (%s) loot_pool item %d (%s) has template value %d > zone min entry %d",
					iz.dir, iz.name, m.MobId, m.Character.Name, itemID, spec.Name, spec.Value, minEntry)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking mobs: %v", err)
	}

	for dirName := range expectedMinEntry {
		if checkedByZone[dirName] == 0 {
			t.Errorf("expected loot_pool items in instanced zone %q, checked 0", dirName)
		}
	}
}
