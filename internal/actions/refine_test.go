package actions

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRefineRawT1Id      = 98101
	testRefineOutT1Id      = 98102
	testRefineRawT3Id      = 98103
	testRefineOutT3Id      = 98104
	testRefineNonRefinable = 98105
)

// seedRefineTestSpecs registers deterministic T1 and T3 raw/refined pairs plus
// a non-refinable item for refine unit tests.
func seedRefineTestSpecs(t *testing.T) {
	t.Helper()
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       testRefineRawT1Id,
		Name:         "Iron Ore",
		NameSimple:   "ore",
		IsComponent:  true,
		MaterialTier: 1,
		Value:        5,
		RefinesTo:    testRefineOutT1Id,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       testRefineOutT1Id,
		Name:         "Iron Ingot",
		NameSimple:   "ingot",
		IsComponent:  true,
		MaterialTier: 1,
		Value:        5,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       testRefineRawT3Id,
		Name:         "Mithril Ore",
		NameSimple:   "ore",
		IsComponent:  true,
		MaterialTier: 3,
		Value:        25,
		RefinesTo:    testRefineOutT3Id,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       testRefineOutT3Id,
		Name:         "Mithril Ingot",
		NameSimple:   "ingot",
		IsComponent:  true,
		MaterialTier: 3,
		Value:        25,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       testRefineNonRefinable,
		Name:         "Plain Pebble",
		NameSimple:   "pebble",
		IsComponent:  true,
		MaterialTier: 1,
		Value:        5,
		RefinesTo:    0,
	})
}

// pinRefineBalanceForTest pins CE-3 refining and quality knobs for deterministic tests.
func pinRefineBalanceForTest(t *testing.T) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Balance.GatherPoorMarginThreshold = 0.25
	cfg.Balance.GatherFineMarginThreshold = 0.85
	cfg.Balance.RefineInputQualityNudge = 0.35
	cfg.Balance.RefineBaseDifficulty = 100
	cfg.Balance.RefineTierDifficultyStep = 20
	cfg.Balance.CraftFloor = 0.05
	configs.SetConfigForTest(t, cfg)
}

// newRefineTestActor builds a lit test actor with configurable station and light.
func newRefineTestActor(t *testing.T, station string, lamp int) (*forageFakeActor, *rooms.Room) {
	t.Helper()
	room := &rooms.Room{
		RoomId:  98200,
		Station: station,
		Lamp:    rooms.LampPtr(lamp),
	}
	actor := newForageFakeActor(t, "Refiner", room, true, 77)
	actor.char.Stats.Strength.ValueAdj = 100
	actor.char.Stats.Perception.ValueAdj = 100
	actor.char.Conditions = conditions.New()
	return actor, room
}

// withStubRefineContest replaces refineContestFn for the duration of a test.
func withStubRefineContest(t *testing.T, fn func(score, difficulty float64) contest.Result) {
	t.Helper()
	prev := refineContestFn
	refineContestFn = fn
	t.Cleanup(func() { refineContestFn = prev })
}

// syntheticContestResult returns a contest.Result whose normalized margin equals normMargin.
func syntheticContestResult(success bool, normMargin float64) contest.Result {
	const sd = 10.0
	return contest.Result{
		AttackRoll: dice.RollResult{StdDev: sd},
		Margin:     normMargin * sd * math.Sqrt2,
		Contested:  true,
		Success:    success,
	}
}

func TestCarriedMaterialPools_OrderAndNilSafe(t *testing.T) {
	assert.Nil(t, CarriedMaterialPools(nil))

	c := characters.New()
	pools := CarriedMaterialPools(c)
	require.Len(t, pools, 3)
	assert.Same(t, &c.ComponentItems, pools[0], "pool 0 must be component bag")
	assert.Same(t, &c.Items, pools[1], "pool 1 must be backpack")
	assert.Same(t, &c.PotionItems, pools[2], "pool 2 must be bandolier")
}

func TestRefine_StationAndWalkingChrysalis(t *testing.T) {
	seedRefineTestSpecs(t)
	pinRefineBalanceForTest(t)

	t.Run("refuses when room has no station and actor lacks Walking Chrysalis", func(t *testing.T) {
		actor, _ := newRefineTestActor(t, "", 60)
		actor.char.Items = []items.Item{items.New(testRefineRawT1Id)}

		res := Refine(actor, "iron ore")
		assert.False(t, res.Succeeded)
		assert.True(t, res.WrongStation)
		assert.False(t, res.RollHappened)
		assert.Len(t, actor.char.Items, 1, "raw item must not be consumed on station refusal")
	})

	t.Run("accepts any non-empty room station", func(t *testing.T) {
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			return syntheticContestResult(true, 0.5)
		})
		actor, _ := newRefineTestActor(t, "loom", 60)
		actor.char.Items = []items.Item{items.New(testRefineRawT1Id)}

		res := Refine(actor, "iron ore")
		assert.True(t, res.Succeeded)
		assert.Equal(t, testRefineOutT1Id, res.ItemId)
	})

	t.Run("accepts Walking Chrysalis portable-workshop anywhere", func(t *testing.T) {
		t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
			"walking-chrysalis": {
				Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}},
			},
		}))
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			return syntheticContestResult(true, 0.5)
		})
		actor, _ := newRefineTestActor(t, "", 60)
		actor.char.Mutations = map[string]int{"walking-chrysalis": 1}
		actor.char.Items = []items.Item{items.New(testRefineRawT1Id)}

		res := Refine(actor, "iron ore")
		assert.True(t, res.Succeeded)
		assert.Equal(t, testRefineOutT1Id, res.ItemId)
	})
}

func TestRefine_SightGateAndSightMult(t *testing.T) {
	seedRefineTestSpecs(t)
	pinRefineBalanceForTest(t)

	t.Run("refuses when too dark to craft", func(t *testing.T) {
		actor, room := newRefineTestActor(t, "forge", 0)
		room.Biome = "cave"
		actor.char.Items = []items.Item{items.New(testRefineRawT1Id)}
		require.True(t, TooDarkToCraft(actor), "fixture premise: unlit cave must be too dark to craft")

		res := Refine(actor, "iron ore")
		assert.False(t, res.Succeeded)
		assert.True(t, res.CannotSee)
		assert.False(t, res.RollHappened)
		assert.Len(t, actor.char.Items, 1)
	})

	t.Run("multiplies CraftScore by SightMult in bright vs dazzling light", func(t *testing.T) {
		var brightScore, dazzleScore float64
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			brightScore = score
			return syntheticContestResult(true, 0.5)
		})
		brightActor, brightRoom := newRefineTestActor(t, "forge", 60)
		brightActor.char.Skills = map[string]int{string(skills.Search): 10}
		brightActor.char.Items = []items.Item{items.New(testRefineRawT1Id)}
		require.InDelta(t, 1.0, messaging.SightMult(brightActor.char, brightRoom), 1e-9)
		Refine(brightActor, "iron ore")

		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			dazzleScore = score
			return syntheticContestResult(true, 0.5)
		})
		dazzleActor, dazzleRoom := newRefineTestActor(t, "forge", 90)
		dazzleActor.char.Skills = map[string]int{string(skills.Search): 10}
		dazzleActor.char.Items = []items.Item{items.New(testRefineRawT1Id)}
		dazzleMult := messaging.SightMult(dazzleActor.char, dazzleRoom)
		require.Less(t, dazzleMult, 1.0, "fixture premise: lamp 90 must apply sight penalty")
		Refine(dazzleActor, "iron ore")

		wantBase := crafting.CraftScore(100, 10)
		assert.InDelta(t, wantBase, brightScore, 1e-9)
		assert.InDelta(t, wantBase*dazzleMult, dazzleScore, 1e-9)
	})
}

func TestRefine_TargetingCheapestAndQualityPrefix(t *testing.T) {
	seedRefineTestSpecs(t)
	pinRefineBalanceForTest(t)

	t.Run("bare query picks cheapest tier and quality grade first", func(t *testing.T) {
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			return syntheticContestResult(true, 0.5)
		})
		actor, _ := newRefineTestActor(t, "forge", 60)
		fineT1 := items.New(testRefineRawT1Id)
		fineT1.MaterialQuality = items.QualityFine
		stdT1 := items.New(testRefineRawT1Id)
		stdT1.MaterialQuality = items.QualityStandard
		poorT1 := items.New(testRefineRawT1Id)
		poorT1.MaterialQuality = items.QualityPoor
		poorT3 := items.New(testRefineRawT3Id)
		poorT3.MaterialQuality = items.QualityPoor
		actor.char.Items = []items.Item{poorT3, fineT1, stdT1, poorT1}

		res := Refine(actor, "ore")
		require.True(t, res.Succeeded)
		assert.Equal(t, testRefineRawT1Id, res.RawItemId, "must prefer T1 over T3")
		assert.Equal(t, items.QualityPoor, res.RawQuality, "must prefer Poor over Standard and Fine")
	})

	t.Run("fine prefix targets fine material even when poor exists", func(t *testing.T) {
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			return syntheticContestResult(true, 0.55)
		})
		actor, _ := newRefineTestActor(t, "forge", 60)
		poorT1 := items.New(testRefineRawT1Id)
		poorT1.MaterialQuality = items.QualityPoor
		fineT1 := items.New(testRefineRawT1Id)
		fineT1.MaterialQuality = items.QualityFine
		actor.char.Items = []items.Item{poorT1, fineT1}

		res := Refine(actor, "fine iron ore")
		require.True(t, res.Succeeded)
		assert.Equal(t, items.QualityFine, res.RawQuality)
		// 0.55 + 0.35 nudge = 0.90 >= 0.85 -> QualityFine output.
		assert.Equal(t, items.QualityFine, res.Quality, "Fine input must nudge output quality upward")
	})

	t.Run("poor prefix targets poor material", func(t *testing.T) {
		withStubRefineContest(t, func(score, difficulty float64) contest.Result {
			return syntheticContestResult(true, 0.55)
		})
		actor, _ := newRefineTestActor(t, "forge", 60)
		fineT1 := items.New(testRefineRawT1Id)
		fineT1.MaterialQuality = items.QualityFine
		poorT1 := items.New(testRefineRawT1Id)
		poorT1.MaterialQuality = items.QualityPoor
		actor.char.Items = []items.Item{fineT1, poorT1}

		res := Refine(actor, "poor iron ore")
		require.True(t, res.Succeeded)
		assert.Equal(t, items.QualityPoor, res.RawQuality)
		// 0.55 - 0.35 nudge = 0.20 < 0.25 -> QualityPoor output.
		assert.Equal(t, items.QualityPoor, res.Quality, "Poor input must nudge output quality downward")
	})

	t.Run("non-refinable item is refused without consuming it", func(t *testing.T) {
		actor, _ := newRefineTestActor(t, "forge", 60)
		actor.char.Items = []items.Item{items.New(testRefineNonRefinable)}

		res := Refine(actor, "pebble")
		assert.False(t, res.Succeeded)
		assert.True(t, res.NotRefinable)
		assert.False(t, res.RollHappened)
		assert.Len(t, actor.char.Items, 1, "non-refinable item must not be consumed")
	})
}

func TestRefine_TierScaledDifficulty(t *testing.T) {
	seedRefineTestSpecs(t)
	pinRefineBalanceForTest(t)

	var gotT1Diff, gotT3Diff float64
	withStubRefineContest(t, func(score, difficulty float64) contest.Result {
		gotT1Diff = difficulty
		return syntheticContestResult(true, 0.5)
	})
	actor1, _ := newRefineTestActor(t, "forge", 60)
	actor1.char.Items = []items.Item{items.New(testRefineRawT1Id)}
	Refine(actor1, "iron ore")

	withStubRefineContest(t, func(score, difficulty float64) contest.Result {
		gotT3Diff = difficulty
		return syntheticContestResult(true, 0.5)
	})
	actor3, _ := newRefineTestActor(t, "forge", 60)
	actor3.char.Items = []items.Item{items.New(testRefineRawT3Id)}
	Refine(actor3, "mithril ore")

	assert.InDelta(t, 100.0, gotT1Diff, 1e-9, "T1 difficulty = 100 + 0*20")
	assert.InDelta(t, 140.0, gotT3Diff, 1e-9, "T3 difficulty = 100 + 2*20")
}

func TestRefine_ConsumesExactlyOneUnitAndAwardsProgression(t *testing.T) {
	seedRefineTestSpecs(t)
	pinRefineBalanceForTest(t)

	containers := []struct {
		name string
		put  func(c *characters.Character, list []items.Item)
		get  func(c *characters.Character) []items.Item
	}{
		{
			name: "component bag",
			put:  func(c *characters.Character, list []items.Item) { c.ComponentItems = list },
			get:  func(c *characters.Character) []items.Item { return c.ComponentItems },
		},
		{
			name: "backpack",
			put:  func(c *characters.Character, list []items.Item) { c.Items = list },
			get:  func(c *characters.Character) []items.Item { return c.Items },
		},
		{
			name: "bandolier",
			put:  func(c *characters.Character, list []items.Item) { c.PotionItems = list },
			get:  func(c *characters.Character) []items.Item { return c.PotionItems },
		},
	}

	for _, cont := range containers {
		t.Run(cont.name+" success removes exactly 1 of 3 identical raw items and delivers refined output", func(t *testing.T) {
			withStubRefineContest(t, func(score, difficulty float64) contest.Result {
				return syntheticContestResult(true, 0.90)
			})
			actor, _ := newRefineTestActor(t, "forge", 60)
			cont.put(actor.char, []items.Item{
				items.New(testRefineRawT1Id),
				items.New(testRefineRawT1Id),
				items.New(testRefineRawT1Id),
			})

			res := Refine(actor, "iron ore")
			require.True(t, res.Succeeded)
			assert.True(t, res.RollHappened)
			assert.Equal(t, testRefineOutT1Id, res.ItemId)
			assert.Equal(t, items.QualityFine, res.Quality)

			// Count remaining raw items across all pools: must be 2.
			rawRemaining := 0
			outCount := 0
			var outQuality items.MaterialQuality
			for _, pool := range CarriedMaterialPools(actor.char) {
				for _, it := range *pool {
					switch it.ItemId {
					case testRefineRawT1Id:
						rawRemaining++
					case testRefineOutT1Id:
						outCount++
						outQuality = it.MaterialQuality
					}
				}
			}
			assert.Equal(t, 2, rawRemaining, "must consume exactly 1 unit out of 3")
			assert.Equal(t, 1, outCount, "must deliver 1 refined output item")
			assert.Equal(t, items.QualityFine, outQuality)

			// Verify Search progression awarded with won=true.
			_, n := actor.awardedCandidate(string(skills.Search))
			assert.Equal(t, 1, n)
			require.Len(t, actor.awards, 1)
			assert.True(t, actor.awards[0].won)
		})

		t.Run(cont.name+" failure destroys exactly 1 of 3 identical raw items and awards failure progression", func(t *testing.T) {
			withStubRefineContest(t, func(score, difficulty float64) contest.Result {
				return syntheticContestResult(false, -0.50)
			})
			actor, _ := newRefineTestActor(t, "forge", 60)
			cont.put(actor.char, []items.Item{
				items.New(testRefineRawT1Id),
				items.New(testRefineRawT1Id),
				items.New(testRefineRawT1Id),
			})

			res := Refine(actor, "iron ore")
			assert.False(t, res.Succeeded)
			assert.True(t, res.RollHappened)
			assert.Equal(t, 0, res.ItemId)
			assert.NotEmpty(t, res.Reason)

			assert.Len(t, cont.get(actor.char), 2, "failure must destroy exactly 1 unit out of 3")

			// Verify Search progression awarded with won=false.
			_, n := actor.awardedCandidate(string(skills.Search))
			assert.Equal(t, 1, n)
			require.Len(t, actor.awards, 1)
			assert.False(t, actor.awards[0].won)
		})
	}
}

func TestListRefinableMaterials(t *testing.T) {
	seedRefineTestSpecs(t)
	assert.Empty(t, ListRefinableMaterials(nil))

	c := characters.New()
	poorOre := items.New(testRefineRawT1Id)
	poorOre.MaterialQuality = items.QualityPoor
	fineOre := items.New(testRefineRawT1Id)
	fineOre.MaterialQuality = items.QualityFine
	t3Ore := items.New(testRefineRawT3Id)
	pebble := items.New(testRefineNonRefinable)

	c.ComponentItems = []items.Item{fineOre, pebble}
	c.Items = []items.Item{t3Ore, poorOre}
	c.PotionItems = []items.Item{poorOre}

	list := ListRefinableMaterials(c)
	require.Len(t, list, 3, "pebble must be excluded; two Poor Iron Ore must group into one summary")
	// Ordered cheapest first: T1 Poor -> T1 Fine -> T3 Standard.
	assert.Equal(t, testRefineRawT1Id, list[0].ItemId)
	assert.Equal(t, items.QualityPoor, list[0].Quality)
	assert.Equal(t, 2, list[0].Count)
	assert.Equal(t, "Poor Iron Ore", list[0].DisplayName)
	assert.Equal(t, "Iron Ingot", list[0].RefinedName)

	assert.Equal(t, testRefineRawT1Id, list[1].ItemId)
	assert.Equal(t, items.QualityFine, list[1].Quality)
	assert.Equal(t, 1, list[1].Count)

	assert.Equal(t, testRefineRawT3Id, list[2].ItemId)
	assert.Equal(t, items.QualityStandard, list[2].Quality)
	assert.Equal(t, 1, list[2].Count)
}
