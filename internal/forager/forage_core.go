package forager

// forage_core.go — pure dice-roll + yield-table data for the forage
// command. Lives in the leaf forager package so both usercommands
// (player Forage command) and behaviortree (forager_step NPC action)
// can use the same data without an import cycle.

import (
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// ForageDifficulty maps biome IDs to gaussian roll difficulty targets.
// Lower values are easier to forage in.
var ForageDifficulty = map[string]float64{
	"farmland":     110,
	"forest":       120,
	"land":         125,
	"plains":       125,
	"dense_forest": 125,
	"swamp":        130,
	"shore":        135,
	"water":        135,
	"river":        135,
	"sewer":        135,
	"cave":         135,
	"mountains":    140,
	"ether":        140,
	"cliffs":       145,
	"spiderweb":    145,
}

// ForageBiomeDifficulty returns the forage difficulty for biome and whether
// foraging is permitted in it. When allowInterior is true, "interior" is
// permitted at difficulty 140; otherwise only biomes in ForageDifficulty are
// accepted.
func ForageBiomeDifficulty(biome string, allowInterior bool) (float64, bool) {
	if biome == "interior" {
		if allowInterior {
			return 140, true
		}
		return 0, false
	}
	diff, ok := ForageDifficulty[biome]
	if !ok {
		return 0, false
	}
	return diff, true
}

// ForageYields maps biome IDs to lists of item IDs that can be found.
// Duplicate entries increase the probability of that item appearing.
var ForageYields = map[string][]int{
	"forest":    {40004, 40004, 40005, 40005, 40049, 40049, 40067, 40063, 40066, 40082, 40082},        // 40067 pine pitch; +40063 shadowcap, +40066 blood-moss; +40082 rough timber (T1 raw wood)
	"land":      {40004, 40005, 40049, 40047, 40121, 40122, 40151, 40081, 40082},                      // +40121 wild grapes, +40122 windfall fruit; +40151 gleaned grain; +40081 raw flax, +40082 rough timber
	"farmland":  {40004, 40004, 40005, 40007, 40121, 40121, 40122, 40122, 40150, 40151, 40081, 40081}, // cultivated land yields orchard/vine produce + 40081 raw flax (T1 raw fiber)
	"swamp":     {40005, 40005, 40004, 40055, 40055, 40056, 40057, 40057},
	"shore":     {40004, 40058, 40081},
	"water":     {40058, 40058, 40058, 40058, 40058, 40059, 40123, 40124},               // +40123 watercress, +40124 freshwater mussels (river country, e.g. River Road)
	"mountains": {40001, 40004, 40005, 40020, 40024, 40025, 40069, 40069, 40079, 40079}, // +40069 basalt-iron ore; +40079 iron ore (T1 raw ore)
	"cliffs":    {40005, 40020, 40024, 40079},
	"cave":      {40001, 40001, 40020, 40020, 40005, 40024, 40025, 40026, 40027, 40029, 40011, 40079, 40079}, // 40011 hive fragment; +40079 iron ore (T1 raw ore)
}

// NightForageYields are appended to the yield table when it's night.
var NightForageYields = map[string][]int{
	"forest":    {40046},
	"mountains": {40046},
	"cave":      {40046},
	"land":      {40046},
}

// ZoneForageYields adds zone-exclusive forageables (keyed by zone display
// name). Appended only when the player forages in that exact zone. Used for
// the pinnacle ultra-rare reagents (single entry among many biome commons =
// rarest outcome). Player-forage only — NOT applied to NPC foragers.
var ZoneForageYields = map[string][]int{
	"Stillwater Marsh":         {40198, 40202}, // Still-Glass Rosette, First-Bloom Nectar
	"Ironwind Steppe":          {40199},        // Mockingbird Amber
	"The Fernway South":        {40200},        // Ironwood Thorn-Heart
	"Labyrinth of Low Tunnels": {40201},        // Bloom-Saturated Geode
	"The Confluence":           {40203},        // Chorus-Shard
}

// StormForageYields adds weather-gated forageables (keyed by biome), appended
// only when the zone's current weather is "storm". Player-forage only.
var StormForageYields = map[string][]int{
	"mountains": {40204}, // Stormfront Residue — highland storms
}

// buildForagePool assembles the candidate yield slice for a forage attempt:
// the biome base + night overlay + zone overlay + storm overlay. Duplicate
// entries raise probability; a single appended ultra-rare is the rarest
// possible outcome.
func buildForagePool(biome, zone, weather string, atNight bool) []int {
	base := ForageYields[biome]
	pool := append([]int{}, base...)
	if atNight {
		pool = append(pool, NightForageYields[biome]...)
	}
	if zone != "" {
		pool = append(pool, ZoneForageYields[zone]...)
	}
	if weather == "storm" {
		pool = append(pool, StormForageYields[biome]...)
	}
	return pool
}

// ForageAttempt holds the inputs needed to run one forage roll. Used
// by both the player Forage command and NPC forager routines.
//
// When ZoneGather is non-nil, ForageCore uses the zone-configured gathering
// engine (BuildZoneGatherPool + RollZoneGatherLive) uniformly for both players
// and NPCs. When ZoneGather is nil, ForageCore falls back to legacy
// ForageYields (where Zone and Weather are player-forage-only fields so
// zone/weather-gated ultra-rare reagents are not leaked by NPC foragers) and
// excludes any item where DropOnlyFilter returns true.
type ForageAttempt struct {
	Biome          string
	SearchScore    float64 // perception + skill multiplier, times the forager's sight ramp, applied in actions.Forage
	AtNight        bool
	Zone           string // player-forage only in legacy mode; populated for all actors when ZoneGather != nil
	Weather        string // player-forage only in legacy mode; populated for all actors when ZoneGather != nil
	ZoneGather     *ZoneGatherInput
	DropOnlyFilter func(itemId int) bool // optional filter (legacy path): returns true for drop_only items to exclude
}

// ForageResult is the outcome of a single attempt. Caller is responsible
// for actually creating and storing the item; ForageCore is pure.
type ForageResult struct {
	Found         bool
	ItemId        int
	ContestResult contest.Result
}

// ForageCore runs the dice roll for one forage attempt. Pure: no
// side effects, no character mutation, no event publication. Caller
// handles cooldowns, item creation, inventory storage, and any
// quest-engine notifications.
//
// Returns Found=false (and ItemId=0) if the biome is unknown, the zone
// gathering pool is empty/disabled, or the roll missed difficulty.
func ForageCore(a ForageAttempt) ForageResult {
	allowInterior := a.ZoneGather != nil && a.ZoneGather.Config.AllowInterior
	difficulty, ok := ForageBiomeDifficulty(a.Biome, allowInterior)
	if !ok {
		return ForageResult{}
	}
	if difficulty == 0 {
		difficulty = 130
	}

	if a.ZoneGather != nil {
		if !a.ZoneGather.Config.Enabled || a.ZoneGather.Config.MaxTier <= 0 {
			return ForageResult{}
		}
		res := contest.AgainstDifficulty(a.SearchScore, difficulty)
		if !res.Success {
			return ForageResult{}
		}
		pool := BuildZoneGatherPool(*a.ZoneGather, a.Weather, a.AtNight)
		itemId, ok := RollZoneGatherLive(pool, a.ZoneGather.Config.MaxTier, a.ZoneGather.RarityBase)
		if !ok {
			return ForageResult{}
		}
		return ForageResult{
			Found:         true,
			ItemId:        itemId,
			ContestResult: res,
		}
	}

	if _, ok := ForageYields[a.Biome]; !ok {
		return ForageResult{}
	}
	pool := buildForagePool(a.Biome, a.Zone, a.Weather, a.AtNight)
	if a.DropOnlyFilter != nil && len(pool) > 0 {
		filtered := pool[:0]
		for _, id := range pool {
			if !a.DropOnlyFilter(id) {
				filtered = append(filtered, id)
			}
		}
		pool = filtered
	}
	if len(pool) == 0 {
		return ForageResult{}
	}
	// U10b-1b Phase A: a static-difficulty check, resolved on the contest core.
	// contest.AgainstDifficulty rolls the DIFFICULTY as well as the forager,
	// which WIDENS the distribution and compresses outcomes toward 50%: against
	// a 125 difficulty a score of 100 goes from 4.8% to ~11.9%, and a score of
	// 175 from 97.2% down to ~91.1%.
	//
	// ⚠️ It does NOT make success "depend on the ratio rather than the gap" --
	// an earlier version of this comment said so and was wrong. dice.RollStat
	// already drew at stdDev = RollSpread * score, so the old z was
	// (1 - difficulty/score)/RollSpread, which is ratio-only too. The whole
	// change is a sqrt(2) widening: P_new = phi(z_old / sqrt(2)).
	//
	// Deliberately UNFLOORED. combat.RunContest's doc comment reserves itself
	// for opposed contests and says static-difficulty rolls stay unfloored, so
	// routing this there to "unify" it would be against the arc's design.
	res := contest.AgainstDifficulty(a.SearchScore, difficulty)
	if !res.Success {
		return ForageResult{}
	}
	return ForageResult{
		Found:         true,
		ItemId:        pool[util.Rand(len(pool))],
		ContestResult: res,
	}
}
