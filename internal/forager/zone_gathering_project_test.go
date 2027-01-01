package forager

import (
	"reflect"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/rooms"
)

func TestProjectZoneGatherConfig_AllFieldsCopiedAndCloned(t *testing.T) {
	src := rooms.ZoneGatheringConfig{
		Enabled:       true,
		AllowInterior: true,
		MaxTier:       6,
		Categories:    []string{"raw_ore", "raw_gem"},
		Leans:         map[string]float64{"titanium-ore": 5.0},
		NightLeans:    map[string]float64{"moonpetal": 3.0},
		StormLeans:    map[string]float64{"stormfront-residue": 4.0},
		T6Allowlist:   []string{"grey-relic"},
	}

	// Guard against silently forgetting to populate a new field in this test.
	srcVal := reflect.ValueOf(src)
	for i := range srcVal.NumField() {
		if srcVal.Field(i).IsZero() {
			t.Fatalf("test fixture field rooms.ZoneGatheringConfig.%s is zero; populate it to keep reflection guard active", srcVal.Type().Field(i).Name)
		}
	}

	got := ProjectZoneGatherConfig(src)

	gotVal := reflect.ValueOf(got)
	if srcVal.NumField() != gotVal.NumField() {
		t.Fatalf("field count mismatch: rooms.ZoneGatheringConfig has %d, forager.ZoneGatherConfig has %d", srcVal.NumField(), gotVal.NumField())
	}
	for i := range srcVal.NumField() {
		sf := srcVal.Type().Field(i)
		gf := gotVal.Type().Field(i)
		if sf.Name != gf.Name {
			t.Fatalf("field %d name mismatch: rooms.%s vs forager.%s", i, sf.Name, gf.Name)
		}
		if !reflect.DeepEqual(srcVal.Field(i).Interface(), gotVal.Field(i).Interface()) {
			t.Errorf("field %s not faithfully projected: got %#v, want %#v", sf.Name, gotVal.Field(i).Interface(), srcVal.Field(i).Interface())
		}
	}

	// Mutating projected slices/maps must not mutate src.
	got.Categories[0] = "mutated"
	got.Leans["titanium-ore"] = 0
	got.NightLeans["moonpetal"] = 0
	got.StormLeans["stormfront-residue"] = 0
	got.T6Allowlist[0] = "mutated"

	if src.Categories[0] != "raw_ore" || src.Leans["titanium-ore"] != 5.0 ||
		src.NightLeans["moonpetal"] != 3.0 || src.StormLeans["stormfront-residue"] != 4.0 ||
		src.T6Allowlist[0] != "grey-relic" {
		t.Fatalf("mutating projected ZoneGatherConfig leaked back into source: %+v", src)
	}
}
