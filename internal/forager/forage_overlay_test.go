package forager

import "testing"

func TestZoneAndStormForageOverlays(t *testing.T) {
	catalog := []GatherCandidateSpec{
		{ItemId: 40005, ComponentTag: "common-herb", MaterialTier: 1, MaterialCategories: []string{"raw_herb"}},
		{ItemId: 999001, ComponentTag: "zone-rare", MaterialTier: 3, MaterialCategories: []string{"raw_herb"}},
		{ItemId: 999002, ComponentTag: "storm-reagent", MaterialTier: 3, MaterialCategories: []string{"raw_reagent"}, GatherCondition: "storm"},
		{ItemId: 999003, ComponentTag: "night-herb", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
	}

	matchingZone := ZoneGatherInput{
		Config: ZoneGatherConfig{
			Enabled:    true,
			MaxTier:    3,
			Categories: []string{"raw_herb", "raw_reagent"},
			Leans:      map[string]float64{"zone-rare": 3.0},
			StormLeans: map[string]float64{"storm-reagent": 4.0},
		},
		Catalog:        catalog,
		RarityBase:     3.0,
		SharedWeight:   2.0,
		SpecificWeight: 1.0,
	}

	otherZone := ZoneGatherInput{
		Config: ZoneGatherConfig{
			Enabled:    true,
			MaxTier:    3,
			Categories: []string{"raw_herb", "raw_reagent"},
			Leans:      map[string]float64{"zone-rare": 0},
		},
		Catalog:        catalog,
		RarityBase:     3.0,
		SharedWeight:   2.0,
		SpecificWeight: 1.0,
	}

	poolHas := func(pool map[int][]WeightedGatherCandidate, id int) bool {
		for _, entries := range pool {
			for _, e := range entries {
				if e.ItemId == id {
					return true
				}
			}
		}
		return false
	}

	// Zone-leaned item appears in matching zone and is excluded where lean == 0.
	if !poolHas(BuildZoneGatherPool(matchingZone, "clear", false), 999001) {
		t.Fatal("zone-leaned item missing in matching zone")
	}
	if poolHas(BuildZoneGatherPool(otherZone, "clear", false), 999001) {
		t.Fatal("zone-leaned item leaked into zone with lean 0")
	}

	// Storm-gated item appears only during storm weather.
	if !poolHas(BuildZoneGatherPool(matchingZone, "storm", false), 999002) {
		t.Fatal("storm-gated item missing during storm")
	}
	if poolHas(BuildZoneGatherPool(matchingZone, "clear", false), 999002) {
		t.Fatal("storm-gated item leaked in clear weather")
	}

	// Night-gated item appears only at night.
	if !poolHas(BuildZoneGatherPool(matchingZone, "clear", true), 999003) {
		t.Fatal("night-gated item missing at night")
	}
	if poolHas(BuildZoneGatherPool(matchingZone, "clear", false), 999003) {
		t.Fatal("night-gated item leaked during daytime")
	}

	// Base commons remain present in calm daytime pool.
	if !poolHas(BuildZoneGatherPool(matchingZone, "clear", false), 40005) {
		t.Fatal("base common herb missing from daytime clear pool")
	}
}
