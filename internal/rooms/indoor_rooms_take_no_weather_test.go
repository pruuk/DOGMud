package rooms

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v2"
)

// Owner ruling 2026-11-30 (#973): a room inside a building takes no weather.
// Weather, the season line (an outdoor-only mutator) and the indoor light
// notices all read the biome's `indoor`, and there is no room-level flag
// (plan 3c-1 chose a biome over one), so a building's room carries an indoor
// biome, usually `interior`. The tell of a building room wearing an outdoor
// biome is a room `skylight` override as low as interior's own: the
// merchants slice and #708 gave twelve such rooms interior's light while
// leaving their biome, and they printed frost on the hearth. This guard
// fails any room that does that again.

// roomLight is the part of a room file this guard reads.
type roomLight struct {
	RoomId   int      `yaml:"roomid"`
	Biome    string   `yaml:"biome"`
	SkyLight *float64 `yaml:"skylight"`
}

// outdoorRoomsLitAsIndoor names every room whose skylight override is at or
// below roof (interior's sky fraction) while its biome is not indoor.
func outdoorRoomsLitAsIndoor(list []roomLight, roof float64) []string {
	out := []string{}
	for _, r := range list {
		if r.SkyLight == nil || *r.SkyLight > roof {
			continue
		}
		if b, ok := GetBiome(r.Biome); ok && b.Indoor {
			continue
		}
		out = append(out, fmt.Sprintf("room %d (biome %q, skylight %v)", r.RoomId, r.Biome, *r.SkyLight))
	}
	sort.Strings(out)
	return out
}

func interiorRoof(t *testing.T) float64 {
	t.Helper()
	b, ok := GetBiome(`interior`)
	if !ok || b.SkyLight == nil {
		t.Fatal("premise: the interior biome ships with a skylight")
	}
	return *b.SkyLight
}

func TestNoRoomLitAsIndoorTakesOutdoorWeather(t *testing.T) {
	loadBiomesForTest(t)
	roof := interiorRoof(t)
	root := "../../_datafiles/world/dogmud/rooms"
	list := []roomLight{}
	err := util.WalkDirTolerant(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") || filepath.Base(path) == "zone-config.yaml" {
			return nil
		}
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var r roomLight
		if yaml.Unmarshal(b, &r) == nil && r.RoomId != 0 {
			list = append(list, r)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if len(list) < 1000 {
		t.Fatalf("premise: the world's rooms load, got %d", len(list))
	}
	if bad := outdoorRoomsLitAsIndoor(list, roof); len(bad) > 0 {
		t.Errorf("rooms lit like a building but on an outdoor biome print outdoor weather; give them an indoor biome (usually interior) and drop the light override:\n  %s",
			strings.Join(bad, "\n  "))
	}
}

// The check can fail: a farmland room lit at interior's sky is named, the
// same room on interior, or with a brighter sky, is not.
func TestNoRoomLitAsIndoorTakesOutdoorWeather_CanFail(t *testing.T) {
	loadBiomesForTest(t)
	roof := interiorRoof(t)
	low, open := roof, 0.7
	got := outdoorRoomsLitAsIndoor([]roomLight{
		{RoomId: 1, Biome: `farmland`, SkyLight: &low},
		{RoomId: 2, Biome: `interior`, SkyLight: &low},
		{RoomId: 3, Biome: `cliffs`, SkyLight: &open},
		{RoomId: 4, Biome: `farmland`},
	}, roof)
	if len(got) != 1 || !strings.HasPrefix(got[0], "room 1 ") {
		t.Errorf("want only room 1 named, got %v", got)
	}
}
