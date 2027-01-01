package forager

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

func TestComputeTierWeightsAndProbabilities(t *testing.T) {
	t.Run("exact 1:3:9:27:81:243 ratios for T1..T6", func(t *testing.T) {
		tiers := []int{1, 2, 3, 4, 5, 6}
		weights := ComputeTierWeights(tiers, 6, 3.0)
		wantWeights := map[int]float64{
			1: 243,
			2: 81,
			3: 27,
			4: 9,
			5: 3,
			6: 1,
		}
		if len(weights) != len(wantWeights) {
			t.Fatalf("got %d weights, want %d", len(weights), len(wantWeights))
		}
		for tier, want := range wantWeights {
			if math.Abs(weights[tier]-want) > 1e-9 {
				t.Errorf("tier %d weight = %v, want %v", tier, weights[tier], want)
			}
		}

		probs := ComputeTierProbabilities(tiers, 6, 3.0)
		if len(probs) != 6 {
			t.Fatalf("got %d probs, want 6", len(probs))
		}
		const sum = 364.0
		if math.Abs(probs[1]-243.0/sum) > 1e-12 {
			t.Errorf("T1 prob = %.15f, want %.15f", probs[1], 243.0/sum)
		}
		if math.Abs(probs[6]-1.0/sum) > 1e-12 {
			t.Errorf("T6 prob = %.15f, want %.15f", probs[6], 1.0/sum)
		}
		totalProb := 0.0
		for _, p := range probs {
			totalProb += p
		}
		if math.Abs(totalProb-1.0) > 1e-12 {
			t.Errorf("sum of probs = %.15f, want 1.0", totalProb)
		}
	})

	t.Run("sparse active tiers", func(t *testing.T) {
		weights := ComputeTierWeights([]int{1, 3, 5}, 5, 3.0)
		if len(weights) != 3 {
			t.Fatalf("got %d weights, want 3", len(weights))
		}
		if weights[1] != 81 || weights[3] != 9 || weights[5] != 1 {
			t.Errorf("sparse weights = %v, want {1:81, 3:9, 5:1}", weights)
		}
		probs := ComputeTierProbabilities([]int{1, 3, 5}, 5, 3.0)
		if math.Abs(probs[1]-81.0/91.0) > 1e-12 || math.Abs(probs[3]-9.0/91.0) > 1e-12 || math.Abs(probs[5]-1.0/91.0) > 1e-12 {
			t.Errorf("sparse probs = %v, want 81/91, 9/91, 1/91", probs)
		}
	})

	t.Run("empty input returns nil", func(t *testing.T) {
		if w := ComputeTierWeights(nil, 6, 3.0); w != nil {
			t.Errorf("expected nil weights for empty activeTiers, got %v", w)
		}
		if p := ComputeTierProbabilities([]int{}, 6, 3.0); p != nil {
			t.Errorf("expected nil probs for empty activeTiers, got %v", p)
		}
	})

	t.Run("defensive rarityBase guards", func(t *testing.T) {
		for _, bad := range []float64{1.0, 0.5, 0.0, -3.0, math.NaN(), math.Inf(1), math.Inf(-1)} {
			w := ComputeTierWeights([]int{1, 2}, 2, bad)
			if w[1] != 3.0 || w[2] != 1.0 {
				t.Errorf("rarityBase=%v: got weights %v, want {1:3, 2:1} (fallback 3.0)", bad, w)
			}
		}
		// > 20.0 clamps to 20.0
		w := ComputeTierWeights([]int{1, 2}, 2, 50.0)
		if w[1] != 20.0 || w[2] != 1.0 {
			t.Errorf("rarityBase=50.0: got weights %v, want {1:20, 2:1} (clamped to 20.0)", w)
		}
	})
}

func TestBuildZoneGatherPool(t *testing.T) {
	catalog := []GatherCandidateSpec{
		{ItemId: 105, ComponentTag: "iron-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
		{ItemId: 102, ComponentTag: "flax", MaterialTier: 1, MaterialCategories: []string{"raw_fiber"}},
		{ItemId: 101, ComponentTag: "hybrid-ore-stone", MaterialTier: 1, MaterialCategories: []string{"raw_stone", "raw_ore"}},
		{ItemId: 103, ComponentTag: "drop-only-t1", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}, DropOnly: true},
		{ItemId: 201, ComponentTag: "moonpetal", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
		{ItemId: 202, ComponentTag: "storm-residue", MaterialTier: 2, MaterialCategories: []string{"raw_reagent"}, GatherCondition: "storm"},
		{ItemId: 301, ComponentTag: "silver-ore", MaterialTier: 3, MaterialCategories: []string{"raw_ore"}},
		{ItemId: 601, ComponentTag: "star-core", MaterialTier: 6, MaterialCategories: []string{"raw_essence"}},
		{ItemId: 602, ComponentTag: "boss-core", MaterialTier: 6, MaterialCategories: []string{"raw_essence"}, DropOnly: true},
		{ItemId: 603, ComponentTag: "unlisted-t6", MaterialTier: 6, MaterialCategories: []string{"raw_ore"}},
	}

	t.Run("disabled or max_tier<=0 or empty catalog returns nil", func(t *testing.T) {
		if p := BuildZoneGatherPool(ZoneGatherInput{
			Config:  ZoneGatherConfig{Enabled: false, MaxTier: 3, Categories: []string{"raw_ore"}},
			Catalog: catalog,
		}, "", false); p != nil {
			t.Errorf("disabled config should return nil, got %v", p)
		}
		if p := BuildZoneGatherPool(ZoneGatherInput{
			Config:  ZoneGatherConfig{Enabled: true, MaxTier: 0, Categories: []string{"raw_ore"}},
			Catalog: catalog,
		}, "", false); p != nil {
			t.Errorf("max_tier=0 should return nil, got %v", p)
		}
		if p := BuildZoneGatherPool(ZoneGatherInput{
			Config:  ZoneGatherConfig{Enabled: true, MaxTier: 3, Categories: []string{"raw_ore"}},
			Catalog: nil,
		}, "", false); p != nil {
			t.Errorf("empty catalog should return nil, got %v", p)
		}
	})

	t.Run("DropOnly excluded for T1-T5 and T6 even if allowlisted", func(t *testing.T) {
		pool := BuildZoneGatherPool(ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:     true,
				MaxTier:     6,
				Categories:  []string{"raw_ore"},
				T6Allowlist: []string{"star-core", "boss-core"},
			},
			Catalog:        catalog,
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}, "", false)

		for _, tierList := range pool {
			for _, c := range tierList {
				if c.ItemId == 103 || c.ItemId == 602 {
					t.Errorf("DropOnly item %d leaked into pool", c.ItemId)
				}
			}
		}
		// T6 should have star-core (601) without requiring raw_essence in Categories, and NOT unlisted-t6 (603)
		if len(pool[6]) != 1 || pool[6][0].ItemId != 601 {
			t.Errorf("T6 pool = %+v, want only item 601", pool[6])
		}
		if pool[6][0].Weight != 2.0 {
			t.Errorf("T6 star-core weight = %v, want 2.0 (raw_essence is shared)", pool[6][0].Weight)
		}
	})

	t.Run("T1-T5 filtered by MaxTier and Categories with shared-wins no double-counting and deterministic ASC order", func(t *testing.T) {
		pool := BuildZoneGatherPool(ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore", "raw_stone", "raw_fiber"},
			},
			Catalog:        catalog,
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}, "", false)

		if len(pool[3]) != 0 {
			t.Errorf("T3 item should be excluded when MaxTier=2, got %+v", pool[3])
		}
		if len(pool[6]) != 0 {
			t.Errorf("T6 item should be excluded when MaxTier=2, got %+v", pool[6])
		}
		// Tier 1 should contain 101 (shared wins -> 2.0, counted once), 102 (specific -> 1.0), 105 (shared -> 2.0) in ASC order.
		t1 := pool[1]
		if len(t1) != 3 {
			t.Fatalf("T1 pool len = %d, want 3: %+v", len(t1), t1)
		}
		wantIDs := []int{101, 102, 105}
		wantWeights := []float64{2.0, 1.0, 2.0}
		for i := range t1 {
			if t1[i].ItemId != wantIDs[i] {
				t.Errorf("T1[%d].ItemId = %d, want %d (must be ASC sorted)", i, t1[i].ItemId, wantIDs[i])
			}
			if t1[i].Weight != wantWeights[i] {
				t.Errorf("T1[%d] (ItemId %d) Weight = %v, want %v", i, t1[i].ItemId, t1[i].Weight, wantWeights[i])
			}
		}
	})

	t.Run("GatherCondition night and storm gating", func(t *testing.T) {
		in := ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_herb", "raw_reagent"},
			},
			Catalog:        catalog,
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}

		// Daytime, clear: neither moonpetal nor storm-residue
		if p := BuildZoneGatherPool(in, "", false); p != nil {
			t.Errorf("daytime clear should have empty pool, got %+v", p)
		}
		// Night, clear: only moonpetal (201)
		pNight := BuildZoneGatherPool(in, "", true)
		if len(pNight[2]) != 1 || pNight[2][0].ItemId != 201 {
			t.Errorf("night clear pool[2] = %+v, want [201]", pNight[2])
		}
		// Daytime, storm: only storm-residue (202)
		pStorm := BuildZoneGatherPool(in, "storm", false)
		if len(pStorm[2]) != 1 || pStorm[2][0].ItemId != 202 {
			t.Errorf("day storm pool[2] = %+v, want [202]", pStorm[2])
		}
		// Night + storm: both 201 and 202
		pBoth := BuildZoneGatherPool(in, "storm", true)
		if len(pBoth[2]) != 2 || pBoth[2][0].ItemId != 201 || pBoth[2][1].ItemId != 202 {
			t.Errorf("night+storm pool[2] = %+v, want [201, 202]", pBoth[2])
		}
	})

	t.Run("leans override semantics for daytime 0, night_leans, storm_leans, and night+storm product", func(t *testing.T) {
		in := ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:    true,
				MaxTier:    1,
				Categories: []string{"raw_ore", "raw_fiber"},
				Leans: map[string]float64{
					"iron-ore": 0.0, // excluded in daytime
					"flax":     1.5,
				},
				NightLeans: map[string]float64{
					"iron-ore": 2.0, // overrides daytime 0 at night
				},
				StormLeans: map[string]float64{
					"iron-ore": 3.0, // overrides daytime 0 in storm; multiplies with night_leans (2*3=6) when both active
				},
			},
			Catalog: []GatherCandidateSpec{
				{ItemId: 105, ComponentTag: "iron-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
				{ItemId: 102, ComponentTag: "flax", MaterialTier: 1, MaterialCategories: []string{"raw_fiber"}},
			},
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}

		// Daytime clear: iron-ore excluded (lean 0), flax weight = 1.0 * 1.5 = 1.5
		pDay := BuildZoneGatherPool(in, "", false)
		if len(pDay[1]) != 1 || pDay[1][0].ItemId != 102 || pDay[1][0].Weight != 1.5 {
			t.Errorf("daytime pool = %+v, want only flax with weight 1.5", pDay[1])
		}

		// Night clear: iron-ore overrides 0 -> 2.0 * 2.0 = 4.0
		pNight := BuildZoneGatherPool(in, "", true)
		if len(pNight[1]) != 2 || pNight[1][1].ItemId != 105 || pNight[1][1].Weight != 4.0 {
			t.Errorf("night pool = %+v, want iron-ore weight 4.0", pNight[1])
		}

		// Daytime storm: iron-ore overrides 0 -> 2.0 * 3.0 = 6.0
		pStorm := BuildZoneGatherPool(in, "storm", false)
		if len(pStorm[1]) != 2 || pStorm[1][1].ItemId != 105 || pStorm[1][1].Weight != 6.0 {
			t.Errorf("storm pool = %+v, want iron-ore weight 6.0", pStorm[1])
		}

		// Night + storm: iron-ore uses nightMult * stormMult = 2.0 * 3.0 = 6.0 -> base 2.0 * 6.0 = 12.0
		pBoth := BuildZoneGatherPool(in, "storm", true)
		if len(pBoth[1]) != 2 || pBoth[1][1].ItemId != 105 || pBoth[1][1].Weight != 12.0 {
			t.Errorf("night+storm pool = %+v, want iron-ore weight 12.0", pBoth[1])
		}
	})
}

func TestRollZoneGather(t *testing.T) {
	t.Run("empty pool returns 0, false", func(t *testing.T) {
		id, ok := RollZoneGather(nil, 4, 3.0, func() float64 { return 0.5 }, func() float64 { return 0.5 })
		if ok || id != 0 {
			t.Errorf("empty pool: got (%d, %v), want (0, false)", id, ok)
		}
	})

	t.Run("deterministic boundary rolls including out-of-range 1.0 clamp", func(t *testing.T) {
		// T1 weight = 3, T2 weight = 1 (total = 4; T1 is [0, 0.75), T2 is [0.75, 1.0))
		pool := map[int][]WeightedGatherCandidate{
			1: {
				{ItemId: 101, Tier: 1, Weight: 1.0}, // [0, 1/3)
				{ItemId: 102, Tier: 1, Weight: 2.0}, // [1/3, 1.0)
			},
			2: {
				{ItemId: 201, Tier: 2, Weight: 1.0},
				{ItemId: 202, Tier: 2, Weight: 1.0},
			},
		}

		cases := []struct {
			name     string
			rTier    float64
			rItem    float64
			wantItem int
		}{
			{"0.0 / 0.0 -> T1 first", 0.0, 0.0, 101},
			{"0.5 / 0.5 -> T1 second", 0.5, 0.5, 102},
			{"0.75 / 0.0 -> T2 first", 0.75, 0.0, 201},
			{"0.999999 / 0.999999 -> T2 last", 0.999999, 0.999999, 202},
			{"out-of-range 1.0 / 1.0 clamps to last", 1.0, 1.0, 202},
		}
		for _, tc := range cases {
			id, ok := RollZoneGather(pool, 2, 3.0, func() float64 { return tc.rTier }, func() float64 { return tc.rItem })
			if !ok || id != tc.wantItem {
				t.Errorf("%s: got (%d, %v), want (%d, true)", tc.name, id, ok, tc.wantItem)
			}
		}
	})

	t.Run("Monte Carlo 50000 trials over T1..T4 confirms ~27:9:3:1 ratios", func(t *testing.T) {
		pool := map[int][]WeightedGatherCandidate{
			1: {{ItemId: 1, Tier: 1, Weight: 1.0}},
			2: {{ItemId: 2, Tier: 2, Weight: 1.0}},
			3: {{ItemId: 3, Tier: 3, Weight: 1.0}},
			4: {{ItemId: 4, Tier: 4, Weight: 1.0}},
		}
		rng := rand.New(rand.NewPCG(42, 99))
		const trials = 50000
		counts := map[int]int{}
		for range trials {
			id, ok := RollZoneGather(pool, 4, 3.0, rng.Float64, rng.Float64)
			if !ok {
				t.Fatal("unexpected empty roll")
			}
			counts[id]++
		}
		// Expected probabilities: 27/40=0.675, 9/40=0.225, 3/40=0.075, 1/40=0.025
		want := map[int]float64{
			1: 27.0 / 40.0,
			2: 9.0 / 40.0,
			3: 3.0 / 40.0,
			4: 1.0 / 40.0,
		}
		for tier, wp := range want {
			got := float64(counts[tier]) / float64(trials)
			// 5-sigma tolerance is plenty tight while never flaking with fixed seed.
			tol := 0.015
			if math.Abs(got-wp) > tol {
				t.Errorf("tier %d empirical prob = %.4f (count %d), want %.4f +/- %.3f", tier, got, counts[tier], wp, tol)
			}
		}
	})
}

func TestForageCore_ZoneGatherAndLegacyFallback(t *testing.T) {
	t.Run("ZoneGather != nil uses zone path", func(t *testing.T) {
		zg := &ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_ore"},
			},
			Catalog: []GatherCandidateSpec{
				{ItemId: 90001, ComponentTag: "test-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
			},
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}
		found := false
		for range 30 {
			res := ForageCore(ForageAttempt{
				Biome:       "forest",
				SearchScore: 1000,
				ZoneGather:  zg,
			})
			if res.Found {
				found = true
				if res.ItemId != 90001 {
					t.Fatalf("expected zone-configured item 90001, got %d", res.ItemId)
				}
				if !res.ContestResult.Success {
					t.Errorf("expected ContestResult.Success=true")
				}
			}
		}
		if !found {
			t.Fatal("expected at least one find on zone-configured path")
		}
	})

	t.Run("ZoneGather with empty pool returns Found: false", func(t *testing.T) {
		zg := &ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:    true,
				MaxTier:    2,
				Categories: []string{"raw_gem"}, // no matching items in catalog
			},
			Catalog: []GatherCandidateSpec{
				{ItemId: 90001, ComponentTag: "test-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
			},
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}
		for range 20 {
			res := ForageCore(ForageAttempt{
				Biome:       "forest",
				SearchScore: 1000,
				ZoneGather:  zg,
			})
			if res.Found || res.ItemId != 0 {
				t.Fatalf("empty zone pool should return Found=false, got %+v", res)
			}
		}
	})

	t.Run("ZoneGather == nil preserves legacy ForageYields and honors DropOnlyFilter", func(t *testing.T) {
		// Forest yields include 40004, 40005, 40049, 40067, 40063, 40066, 40082.
		// Mark every forest item EXCEPT 40082 as drop_only; only 40082 may be returned.
		filter := func(id int) bool { return id != 40082 }
		found := false
		for range 40 {
			res := ForageCore(ForageAttempt{
				Biome:          "forest",
				SearchScore:    1000,
				DropOnlyFilter: filter,
			})
			if res.Found {
				found = true
				if res.ItemId != 40082 {
					t.Fatalf("DropOnlyFilter leaked item %d, want only 40082", res.ItemId)
				}
			}
		}
		if !found {
			t.Fatal("expected legacy path to find 40082 when other items filtered")
		}

		// If DropOnlyFilter excludes every item, Found must be false.
		allFiltered := func(int) bool { return true }
		for range 10 {
			res := ForageCore(ForageAttempt{
				Biome:          "forest",
				SearchScore:    1000,
				DropOnlyFilter: allFiltered,
			})
			if res.Found {
				t.Fatalf("expected Found=false when all legacy items filtered, got %+v", res)
			}
		}

		// Without DropOnlyFilter, legacy items from ForageYields["forest"] are returned.
		res := ForageCore(ForageAttempt{Biome: "forest", SearchScore: 1000})
		if res.Found && !slices.Contains(ForageYields["forest"], res.ItemId) {
			t.Errorf("legacy roll returned %d which is not in ForageYields[forest]", res.ItemId)
		}
	})
}

func TestForageBiomeDifficulty(t *testing.T) {
	all15 := []string{
		"farmland", "forest", "land", "swamp", "shore", "water", "cave", "mountains", "cliffs",
		"plains", "dense_forest", "river", "sewer", "spiderweb", "ether",
	}
	for _, biome := range all15 {
		diff, ok := ForageBiomeDifficulty(biome, false)
		if !ok || diff <= 0 {
			t.Errorf("ForageBiomeDifficulty(%q, false) = (%v, %v), want (>0, true)", biome, diff, ok)
		}
		diffAllow, okAllow := ForageBiomeDifficulty(biome, true)
		if !okAllow || diffAllow != diff {
			t.Errorf("ForageBiomeDifficulty(%q, true) = (%v, %v), want (%v, true)", biome, diffAllow, okAllow, diff)
		}
	}

	if diff, ok := ForageBiomeDifficulty("interior", false); ok || diff != 0 {
		t.Errorf("ForageBiomeDifficulty(interior, false) = (%v, %v), want (0, false)", diff, ok)
	}
	if diff, ok := ForageBiomeDifficulty("interior", true); !ok || diff != 140 {
		t.Errorf("ForageBiomeDifficulty(interior, true) = (%v, %v), want (140, true)", diff, ok)
	}

	for _, unknown := range []string{"", "city_thoroughfare", "bogus_biome"} {
		if diff, ok := ForageBiomeDifficulty(unknown, false); ok || diff != 0 {
			t.Errorf("ForageBiomeDifficulty(%q, false) = (%v, %v), want (0, false)", unknown, diff, ok)
		}
		if diff, ok := ForageBiomeDifficulty(unknown, true); ok || diff != 0 {
			t.Errorf("ForageBiomeDifficulty(%q, true) = (%v, %v), want (0, false)", unknown, diff, ok)
		}
	}
}

func TestProjectCatalogSpecs(t *testing.T) {
	specs := map[int]*items.ItemSpec{
		1: nil,
		2: {ItemId: 2, Name: "Tier Zero", MaterialTier: 0, MaterialCategories: []string{"raw_ore"}},
		3: {ItemId: 3, Name: "Drop Only", ComponentTag: "boss-drop", MaterialTier: 3, MaterialCategories: []string{"raw_ore"}, DropOnly: true},
		4: {ItemId: 4, Name: "Iron Ore", ComponentTag: "iron-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
		5: {ItemId: 5, Name: "Moonpetal", ComponentTag: "moonpetal", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
	}

	got := ProjectCatalogSpecs(specs)
	if len(got) != 3 {
		t.Fatalf("ProjectCatalogSpecs returned %d entries, want 3: %+v", len(got), got)
	}
	if got[0].ItemId != 3 || !got[0].DropOnly || got[0].ComponentTag != "boss-drop" {
		t.Errorf("got[0] = %+v, want ItemId=3 boss-drop DropOnly=true", got[0])
	}
	if got[1].ItemId != 4 || got[1].ComponentTag != "iron-ore" || got[1].MaterialTier != 1 || got[1].DropOnly {
		t.Errorf("got[1] = %+v, want ItemId=4 iron-ore T1 DropOnly=false", got[1])
	}
	if got[2].ItemId != 5 || got[2].ComponentTag != "moonpetal" || got[2].GatherCondition != "night" {
		t.Errorf("got[2] = %+v, want ItemId=5 moonpetal night", got[2])
	}
}

func TestReachableItemsForZone(t *testing.T) {
	catalog := []GatherCandidateSpec{
		{ItemId: 101, ComponentTag: "iron-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
		{ItemId: 102, ComponentTag: "excluded-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}},
		{ItemId: 103, ComponentTag: "drop-only-ore", MaterialTier: 1, MaterialCategories: []string{"raw_ore"}, DropOnly: true},
		{ItemId: 201, ComponentTag: "moonpetal", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
		{ItemId: 202, ComponentTag: "storm-residue", MaterialTier: 2, MaterialCategories: []string{"raw_reagent"}, GatherCondition: "storm"},
		{ItemId: 203, ComponentTag: "night-storm-herb", MaterialTier: 2, MaterialCategories: []string{"raw_herb"}, GatherCondition: "night"},
		{ItemId: 601, ComponentTag: "grey-relic", MaterialTier: 6, MaterialCategories: []string{"raw_essence"}},
		{ItemId: 602, ComponentTag: "unlisted-t6", MaterialTier: 6, MaterialCategories: []string{"raw_essence"}},
	}

	cfg := ZoneGatherConfig{
		Enabled:     true,
		MaxTier:     6,
		Categories:  []string{"raw_ore", "raw_herb", "raw_reagent"},
		Leans:       map[string]float64{"excluded-ore": 0, "night-storm-herb": 0},
		StormLeans:  map[string]float64{"night-storm-herb": 2.0},
		T6Allowlist: []string{"grey-relic"},
	}

	reachable := ReachableItemsForZone(cfg, catalog)
	for _, want := range []int{101, 201, 202, 203, 601} {
		if !reachable[want] {
			t.Errorf("expected item %d to be reachable, got %v", want, reachable)
		}
	}
	for _, unwanted := range []int{102, 103, 602} {
		if reachable[unwanted] {
			t.Errorf("expected item %d to be excluded, got %v", unwanted, reachable)
		}
	}

	disabled := cfg
	disabled.Enabled = false
	if got := ReachableItemsForZone(disabled, catalog); len(got) != 0 {
		t.Errorf("disabled zone returned reachable items %v, want empty", got)
	}
}

func TestForageCore_AllowInterior(t *testing.T) {
	catalog := []GatherCandidateSpec{
		{ItemId: 90101, ComponentTag: "titanium-ore", MaterialTier: 5, MaterialCategories: []string{"raw_ore"}},
	}

	t.Run("interior refused when AllowInterior is false", func(t *testing.T) {
		zg := &ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:       true,
				AllowInterior: false,
				MaxTier:       5,
				Categories:    []string{"raw_ore"},
			},
			Catalog:        catalog,
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}
		for range 20 {
			res := ForageCore(ForageAttempt{
				Biome:       "interior",
				SearchScore: 1000,
				ZoneGather:  zg,
			})
			if res.Found {
				t.Fatalf("interior forage succeeded with AllowInterior=false: %+v", res)
			}
		}
	})

	t.Run("interior succeeds when AllowInterior is true", func(t *testing.T) {
		zg := &ZoneGatherInput{
			Config: ZoneGatherConfig{
				Enabled:       true,
				AllowInterior: true,
				MaxTier:       5,
				Categories:    []string{"raw_ore"},
			},
			Catalog:        catalog,
			RarityBase:     3.0,
			SharedWeight:   2.0,
			SpecificWeight: 1.0,
		}
		found := false
		for range 30 {
			res := ForageCore(ForageAttempt{
				Biome:       "interior",
				SearchScore: 1000,
				ZoneGather:  zg,
			})
			if res.Found {
				found = true
				if res.ItemId != 90101 {
					t.Fatalf("got ItemId=%d, want 90101", res.ItemId)
				}
				break
			}
		}
		if !found {
			t.Fatal("expected interior forage to succeed when AllowInterior=true")
		}
	})
}
