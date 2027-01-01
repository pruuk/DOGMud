package forager

import "testing"

func testForestZoneGather() *ZoneGatherInput {
	return &ZoneGatherInput{
		Config: ZoneGatherConfig{
			Enabled:    true,
			MaxTier:    2,
			Categories: []string{"raw_herb", "raw_wood"},
		},
		Catalog: []GatherCandidateSpec{
			{ItemId: 40004, ComponentTag: "healers-root", MaterialTier: 1, MaterialCategories: []string{"raw_herb"}},
			{ItemId: 40082, ComponentTag: "rough-timber", MaterialTier: 1, MaterialCategories: []string{"raw_wood"}},
			{ItemId: 40046, ComponentTag: "moonpetal", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
		},
		RarityBase:     3.0,
		SharedWeight:   2.0,
		SpecificWeight: 1.0,
	}
}

func TestForageCore_UnconfiguredWhenZoneGatherNilOrDisabled(t *testing.T) {
	t.Run("nil ZoneGather returns Unconfigured: true", func(t *testing.T) {
		r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000})
		if !r.Unconfigured {
			t.Errorf("expected Unconfigured=true when ZoneGather is nil, got %+v", r)
		}
		if r.Found || r.ItemId != 0 {
			t.Errorf("expected Found=false ItemId=0 when Unconfigured, got %+v", r)
		}
	})

	t.Run("disabled ZoneGather returns Unconfigured: true", func(t *testing.T) {
		zg := testForestZoneGather()
		zg.Config.Enabled = false
		r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000, ZoneGather: zg})
		if !r.Unconfigured {
			t.Errorf("expected Unconfigured=true when ZoneGather.Config.Enabled is false, got %+v", r)
		}
		if r.Found || r.ItemId != 0 {
			t.Errorf("expected Found=false ItemId=0 when disabled, got %+v", r)
		}
	})

	t.Run("normal RNG miss returns Unconfigured: false and Found: false", func(t *testing.T) {
		zg := testForestZoneGather()
		for range 50 {
			r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1, ZoneGather: zg})
			if r.Unconfigured {
				t.Fatalf("expected Unconfigured=false on normal RNG miss, got %+v", r)
			}
			if r.Found {
				t.Fatalf("expected miss at SearchScore=1, got Found=true ItemId=%d", r.ItemId)
			}
		}
	})
}

func TestForageCore_UnknownBiomeReturnsEmpty(t *testing.T) {
	r := ForageCore(ForageAttempt{
		Biome:       "nonexistent",
		SearchScore: 1000,
		ZoneGather:  testForestZoneGather(),
	})
	if r.Found || r.Unconfigured {
		t.Errorf("expected unknown biome to return Found=false Unconfigured=false, got %+v", r)
	}
	if r.ItemId != 0 {
		t.Errorf("expected ItemId=0 for unknown biome, got %d", r.ItemId)
	}
}

func TestForageCore_HighScoreFinds(t *testing.T) {
	// Score 1000 vs forest difficulty 120 — should always find.
	zg := testForestZoneGather()
	found := false
	for i := 0; i < 50 && !found; i++ {
		r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000, ZoneGather: zg})
		if r.Found {
			found = true
			if r.ItemId == 0 {
				t.Errorf("Found=true but ItemId=0")
			}
		}
	}
	if !found {
		t.Error("expected at least one find in 50 attempts at SearchScore 1000")
	}
}

func TestForageCore_LowScoreMisses(t *testing.T) {
	// Score 1 vs any biome difficulty (110+) — should always miss.
	zg := testForestZoneGather()
	for range 50 {
		r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1, ZoneGather: zg})
		if r.Found || r.Unconfigured {
			t.Errorf("expected clean miss at SearchScore=1, got %+v", r)
		}
	}
}

func TestForageCore_NightYieldsAppendedForForestAtNight(t *testing.T) {
	// At night, night-gated moonpetal (40046) enters the zone pool.
	zg := testForestZoneGather()
	moonpetalSeen := false
	for range 200 {
		r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000, AtNight: true, ZoneGather: zg})
		if !r.Found {
			continue
		}
		switch r.ItemId {
		case 40004, 40082:
			// ok
		case 40046:
			moonpetalSeen = true
		default:
			t.Errorf("unexpected itemId %d in forest-night yields", r.ItemId)
		}
	}
	if !moonpetalSeen {
		t.Error("expected at least one moonpetal (40046) in 200 forest-night attempts")
	}
}

func TestForageCore_PopulatesContestResultOnSuccess(t *testing.T) {
	r := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000, ZoneGather: testForestZoneGather()})
	if !r.Found {
		t.Fatal("expected Found=true at SearchScore=1000 vs forest difficulty 120")
	}
	if !r.ContestResult.Success {
		t.Errorf("expected ContestResult.Success=true when Found=true, got false")
	}
	if r.ContestResult.Margin < 0 {
		t.Errorf("expected ContestResult.Margin >= 0 when Found=true, got %v", r.ContestResult.Margin)
	}
	if r.ContestResult.AttackRoll.StdDev <= 0 {
		t.Errorf("expected ContestResult.AttackRoll.StdDev > 0 when Found=true, got %v", r.ContestResult.AttackRoll.StdDev)
	}
}
