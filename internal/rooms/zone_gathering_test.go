package rooms

import (
	"math"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

func TestZoneGatheringConfig_Validate(t *testing.T) {
	t.Run("nil gathering on ZoneConfig passes", func(t *testing.T) {
		z := NewZoneConfig("LegacyZone")
		if err := z.Validate(); err != nil {
			t.Fatalf("expected nil Gathering to pass, got %v", err)
		}
	})

	t.Run("nil receiver passes", func(t *testing.T) {
		var g *ZoneGatheringConfig
		if err := g.Validate("LegacyZone"); err != nil {
			t.Fatalf("expected nil receiver to pass, got %v", err)
		}
	})

	t.Run("disabled with max_tier 0 passes", func(t *testing.T) {
		z := NewZoneConfig("CityZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled: false,
			MaxTier: 0,
		}
		if err := z.Validate(); err != nil {
			t.Fatalf("expected disabled max_tier 0 to pass, got %v", err)
		}
	})

	t.Run("valid enabled zone with gatherable categories and zero lean passes", func(t *testing.T) {
		z := NewZoneConfig("ForestZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:    true,
			MaxTier:    3,
			Categories: []string{"raw_ore", "whetstone", "fuel"},
			Leans:      map[string]float64{"iron-ore": 0.0, "pine-log": 1.5},
			NightLeans: map[string]float64{"moonpetal": 2.0},
			StormLeans: map[string]float64{"stormfront-residue": 3.0},
		}
		if err := z.Validate(); err != nil {
			t.Fatalf("expected valid enabled zone to pass, got %v", err)
		}
	})

	t.Run("valid enabled max_tier 6 with t6_allowlist passes", func(t *testing.T) {
		z := NewZoneConfig("EndgameZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore", "raw_essence"},
			T6Allowlist: []string{"void-shard"},
		}
		if err := z.Validate(); err != nil {
			t.Fatalf("expected valid max_tier 6 zone to pass, got %v", err)
		}
	})

	cases := []struct {
		name    string
		cfg     ZoneGatheringConfig
		wantSub string
	}{
		{
			name: "enabled with max_tier 0 fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    0,
				Categories: []string{"raw_ore"},
			},
			wantSub: "max_tier",
		},
		{
			name: "negative max_tier fails",
			cfg: ZoneGatheringConfig{
				Enabled: false,
				MaxTier: -1,
			},
			wantSub: "max_tier",
		},
		{
			name: "max_tier above 6 fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    7,
				Categories: []string{"raw_ore"},
			},
			wantSub: "max_tier",
		},
		{
			name: "enabled with nil categories fails",
			cfg: ZoneGatheringConfig{
				Enabled: true,
				MaxTier: 2,
			},
			wantSub: "categories",
		},
		{
			name: "enabled with empty categories fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{},
			},
			wantSub: "categories",
		},
		{
			name: "refined category fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"refined_metal"},
			},
			wantSub: "refined_metal",
		},
		{
			name: "component category fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"comp_blade"},
			},
			wantSub: "comp_blade",
		},
		{
			name: "unknown category fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"totally_bogus"},
			},
			wantSub: "totally_bogus",
		},
		{
			name: "duplicate category fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore", "raw_ore"},
			},
			wantSub: "duplicate",
		},
		{
			name: "blank category fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore", ""},
			},
			wantSub: "categories",
		},
		{
			name: "blank lean key fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				Leans:      map[string]float64{"": 1.0},
			},
			wantSub: "leans",
		},
		{
			name: "whitespace lean key fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				NightLeans: map[string]float64{"   ": 1.0},
			},
			wantSub: "night_leans",
		},
		{
			name: "negative lean value fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				Leans:      map[string]float64{"iron-ore": -0.5},
			},
			wantSub: "leans",
		},
		{
			name: "NaN lean value fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				NightLeans: map[string]float64{"moonpetal": math.NaN()},
			},
			wantSub: "night_leans",
		},
		{
			name: "positive Inf lean value fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				StormLeans: map[string]float64{"stormfront-residue": math.Inf(1)},
			},
			wantSub: "storm_leans",
		},
		{
			name: "negative Inf lean value fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
				StormLeans: map[string]float64{"stormfront-residue": math.Inf(-1)},
			},
			wantSub: "storm_leans",
		},
		{
			name: "enabled max_tier 6 with empty t6_allowlist fails",
			cfg: ZoneGatheringConfig{
				Enabled:    true,
				MaxTier:    6,
				Categories: []string{"raw_ore"},
			},
			wantSub: "t6_allowlist",
		},
		{
			name: "max_tier below 6 with non-empty t6_allowlist fails",
			cfg: ZoneGatheringConfig{
				Enabled:     true,
				MaxTier:     5,
				Categories:  []string{"raw_ore"},
				T6Allowlist: []string{"void-shard"},
			},
			wantSub: "t6_allowlist",
		},
		{
			name: "duplicate t6_allowlist entry fails",
			cfg: ZoneGatheringConfig{
				Enabled:     true,
				MaxTier:     6,
				Categories:  []string{"raw_ore"},
				T6Allowlist: []string{"void-shard", "void-shard"},
			},
			wantSub: "duplicate",
		},
		{
			name: "blank t6_allowlist entry fails",
			cfg: ZoneGatheringConfig{
				Enabled:     true,
				MaxTier:     6,
				Categories:  []string{"raw_ore"},
				T6Allowlist: []string{"   "},
			},
			wantSub: "t6_allowlist",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			z := NewZoneConfig("BadZone")
			cfgCopy := tc.cfg
			z.Gathering = &cfgCopy
			err := z.Validate()
			if err == nil {
				t.Fatalf("expected validation error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), "BadZone") {
				t.Errorf("expected error to include zone name %q, got %v", "BadZone", err)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("expected error to contain %q, got %v", tc.wantSub, err)
			}
		})
	}
}

func TestValidateZoneGatheringAgainstCatalog(t *testing.T) {
	catalog := []items.ItemSpec{
		{
			ItemId:             1001,
			Name:               "Iron Ore",
			ComponentTag:       "iron-ore",
			MaterialTier:       1,
			MaterialCategories: []string{"raw_ore"},
		},
		{
			ItemId:             1002,
			Name:               "Moonpetal",
			ComponentTag:       "moonpetal",
			MaterialTier:       2,
			MaterialCategories: []string{"raw_herb"},
			GatherCondition:    "night",
		},
		{
			ItemId:             1003,
			Name:               "Stormfront Residue",
			ComponentTag:       "stormfront-residue",
			MaterialTier:       3,
			MaterialCategories: []string{"raw_reagent"},
			GatherCondition:    "storm",
		},
		{
			ItemId:             1005,
			Name:               "Starsteel Ore",
			ComponentTag:       "starsteel-ore",
			MaterialTier:       5,
			MaterialCategories: []string{"raw_ore"},
		},
		{
			ItemId:             1006,
			Name:               "Void Shard",
			ComponentTag:       "void-shard",
			MaterialTier:       6,
			MaterialCategories: []string{"raw_essence"},
			DropOnly:           false,
		},
		{
			ItemId:             1007,
			Name:               "Blackrazor Core",
			ComponentTag:       "blackrazor-core",
			MaterialTier:       6,
			MaterialCategories: []string{"raw_essence"},
			DropOnly:           true,
		},
	}

	t.Run("empty catalog fails closed", func(t *testing.T) {
		zones := []*ZoneConfig{
			NewZoneConfig("LegacyZone"),
		}
		if err := ValidateZoneConfigsGathering(zones, nil); err == nil {
			t.Fatal("expected empty catalog to fail closed, got nil")
		}
		if err := ValidateZoneConfigsGathering(zones, []items.ItemSpec{}); err == nil {
			t.Fatal("expected empty catalog slice to fail closed, got nil")
		}
	})

	t.Run("valid T6 non-DropOnly and valid leans pass", func(t *testing.T) {
		z := NewZoneConfig("AbyssalRift")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore", "raw_herb", "raw_reagent"},
			Leans:       map[string]float64{"iron-ore": 0.5},
			NightLeans:  map[string]float64{"moonpetal": 2.0},
			StormLeans:  map[string]float64{"stormfront-residue": 3.0},
			T6Allowlist: []string{"void-shard"},
		}
		legacy := NewZoneConfig("LegacyZone")
		if err := ValidateZoneConfigsGathering([]*ZoneConfig{legacy, z}, catalog); err != nil {
			t.Fatalf("expected valid zone gathering config to pass, got %v", err)
		}
	})

	t.Run("unknown tag in t6_allowlist fails", func(t *testing.T) {
		z := NewZoneConfig("AbyssalRift")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore"},
			T6Allowlist: []string{"nonexistent-t6"},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for unknown t6_allowlist tag, got nil")
		}
		if !strings.Contains(err.Error(), "AbyssalRift") || !strings.Contains(err.Error(), "t6_allowlist") || !strings.Contains(err.Error(), "nonexistent-t6") {
			t.Errorf("expected error with zone, field, and tag; got %v", err)
		}
	})

	t.Run("T5 item in t6_allowlist fails", func(t *testing.T) {
		z := NewZoneConfig("AbyssalRift")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore"},
			T6Allowlist: []string{"starsteel-ore"},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for T5 item in t6_allowlist, got nil")
		}
		if !strings.Contains(err.Error(), "starsteel-ore") {
			t.Errorf("expected error naming starsteel-ore, got %v", err)
		}
	})

	t.Run("T6 DropOnly item in t6_allowlist fails", func(t *testing.T) {
		z := NewZoneConfig("AbyssalRift")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore"},
			T6Allowlist: []string{"blackrazor-core"},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for DropOnly T6 item in t6_allowlist, got nil")
		}
		if !strings.Contains(err.Error(), "blackrazor-core") {
			t.Errorf("expected error naming blackrazor-core, got %v", err)
		}
	})

	t.Run("unknown tag in leans fails", func(t *testing.T) {
		z := NewZoneConfig("ForestZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:    true,
			MaxTier:    2,
			Categories: []string{"raw_ore"},
			Leans:      map[string]float64{"nonexistent-tag": 2.0},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for unknown leans tag, got nil")
		}
		if !strings.Contains(err.Error(), "ForestZone") || !strings.Contains(err.Error(), "leans") || !strings.Contains(err.Error(), "nonexistent-tag") {
			t.Errorf("expected error with zone, field, and tag; got %v", err)
		}
	})

	t.Run("unknown tag in night_leans fails", func(t *testing.T) {
		z := NewZoneConfig("ForestZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:    true,
			MaxTier:    2,
			Categories: []string{"raw_ore"},
			NightLeans: map[string]float64{"bogus-night": 2.0},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for unknown night_leans tag, got nil")
		}
		if !strings.Contains(err.Error(), "night_leans") || !strings.Contains(err.Error(), "bogus-night") {
			t.Errorf("expected error with field and tag; got %v", err)
		}
	})

	t.Run("unknown tag in storm_leans fails", func(t *testing.T) {
		z := NewZoneConfig("ForestZone")
		z.Gathering = &ZoneGatheringConfig{
			Enabled:    true,
			MaxTier:    2,
			Categories: []string{"raw_ore"},
			StormLeans: map[string]float64{"bogus-storm": 2.0},
		}
		err := ValidateZoneConfigsGathering([]*ZoneConfig{z}, catalog)
		if err == nil {
			t.Fatal("expected error for unknown storm_leans tag, got nil")
		}
		if !strings.Contains(err.Error(), "storm_leans") || !strings.Contains(err.Error(), "bogus-storm") {
			t.Errorf("expected error with field and tag; got %v", err)
		}
	})

	t.Run("ValidateZoneGatheringAgainstCatalog delegates loaded zones and catches drop_only T6 and unknown lean", func(t *testing.T) {
		const synthZone = "__test_synth_gather_zone__"
		prev, existed := roomManager.zones[synthZone]
		t.Cleanup(func() {
			if existed {
				roomManager.zones[synthZone] = prev
			} else {
				delete(roomManager.zones, synthZone)
			}
		})

		zDropOnly := NewZoneConfig(synthZone)
		zDropOnly.Gathering = &ZoneGatheringConfig{
			Enabled:     true,
			MaxTier:     6,
			Categories:  []string{"raw_ore"},
			T6Allowlist: []string{"blackrazor-core"},
		}
		roomManager.zones[synthZone] = zDropOnly
		if err := ValidateZoneGatheringAgainstCatalog(catalog); err == nil || !strings.Contains(err.Error(), "blackrazor-core") {
			t.Fatalf("expected drop_only T6 allowlist error via ValidateZoneGatheringAgainstCatalog, got %v", err)
		}

		zUnknownLean := NewZoneConfig(synthZone)
		zUnknownLean.Gathering = &ZoneGatheringConfig{
			Enabled:    true,
			MaxTier:    2,
			Categories: []string{"raw_ore"},
			Leans:      map[string]float64{"nonexistent-tag": 2.0},
		}
		roomManager.zones[synthZone] = zUnknownLean
		if err := ValidateZoneGatheringAgainstCatalog(catalog); err == nil || !strings.Contains(err.Error(), "nonexistent-tag") {
			t.Fatalf("expected unknown lean tag error via ValidateZoneGatheringAgainstCatalog, got %v", err)
		}
	})
}

func TestZoneGatheringConfigs_DeepCopiesAndExcludesNil(t *testing.T) {
	const (
		configuredZone = "__test_gathering_configured__"
		legacyZone     = "__test_gathering_legacy__"
	)
	cleanup := SeedRoomsForTest(nil, map[string]*ZoneConfig{
		configuredZone: {
			Name: configuredZone,
			Gathering: &ZoneGatheringConfig{
				Enabled:       true,
				AllowInterior: true,
				MaxTier:       6,
				Categories:    []string{"raw_ore", "raw_herb"},
				Leans:         map[string]float64{"iron-ore": 2.0},
				NightLeans:    map[string]float64{"moonpetal": 3.0},
				StormLeans:    map[string]float64{"stormfront-residue": 4.0},
				T6Allowlist:   []string{"grey-relic"},
			},
		},
		legacyZone: {
			Name:      legacyZone,
			Gathering: nil,
		},
	})
	defer cleanup()

	got := ZoneGatheringConfigs()
	if _, exists := got[legacyZone]; exists {
		t.Fatalf("ZoneGatheringConfigs included %q with Gathering == nil", legacyZone)
	}
	cfg, ok := got[configuredZone]
	if !ok {
		t.Fatalf("ZoneGatheringConfigs missing %q", configuredZone)
	}
	if !cfg.Enabled || !cfg.AllowInterior || cfg.MaxTier != 6 {
		t.Fatalf("unexpected scalar fields: %+v", cfg)
	}

	// Mutate every returned slice and map; roomManager.zones must stay intact.
	cfg.Categories[0] = "mutated_cat"
	cfg.T6Allowlist[0] = "mutated_t6"
	cfg.Leans["iron-ore"] = 999.0
	cfg.Leans["injected"] = 5.0
	cfg.NightLeans["moonpetal"] = 999.0
	cfg.StormLeans["stormfront-residue"] = 999.0

	orig := roomManager.zones[configuredZone].Gathering
	if orig.Categories[0] != "raw_ore" {
		t.Errorf("Categories mutated in roomManager: got %v", orig.Categories)
	}
	if orig.T6Allowlist[0] != "grey-relic" {
		t.Errorf("T6Allowlist mutated in roomManager: got %v", orig.T6Allowlist)
	}
	if orig.Leans["iron-ore"] != 2.0 || orig.Leans["injected"] != 0 {
		t.Errorf("Leans mutated in roomManager: got %v", orig.Leans)
	}
	if orig.NightLeans["moonpetal"] != 3.0 {
		t.Errorf("NightLeans mutated in roomManager: got %v", orig.NightLeans)
	}
	if orig.StormLeans["stormfront-residue"] != 4.0 {
		t.Errorf("StormLeans mutated in roomManager: got %v", orig.StormLeans)
	}
}
