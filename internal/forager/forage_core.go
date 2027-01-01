package forager

// forage_core.go — pure dice-roll + biome difficulty logic for the forage
// command. Lives in the leaf forager package so both actions (player Forage
// command) and behaviortree (forager_step NPC action) can share the same
// pure entry point without an import cycle.

import (
	"github.com/GoMudEngine/GoMud/internal/contest"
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

// ForageAttempt holds the inputs needed to run one forage roll. Used
// by both the player Forage command and NPC forager routines.
//
// ZoneGather is required; ForageCore uses the zone-configured gathering
// engine (BuildZoneGatherPool + RollZoneGatherLive) uniformly for both
// players and NPCs.
type ForageAttempt struct {
	Biome       string
	SearchScore float64 // perception + skill multiplier, times the forager's sight ramp, applied in actions.Forage
	AtNight     bool
	Zone        string
	Weather     string
	ZoneGather  *ZoneGatherInput
}

// ForageResult is the outcome of a single attempt. Caller is responsible
// for actually creating and storing the item; ForageCore is pure.
// Unconfigured is true when ZoneGather is nil or disabled, distinguishing
// miswired callers from normal RNG misses.
type ForageResult struct {
	Found         bool
	ItemId        int
	ContestResult contest.Result
	Unconfigured  bool
}

// ForageCore runs the dice roll for one forage attempt. Pure: no
// side effects, no character mutation, no event publication. Caller
// handles cooldowns, item creation, inventory storage, and any
// quest-engine notifications.
//
// Returns Unconfigured=true if ZoneGather is nil or disabled. Returns
// Found=false (and ItemId=0, Unconfigured=false) if the biome is unknown,
// the zone gathering pool is empty, or the roll missed difficulty.
func ForageCore(a ForageAttempt) ForageResult {
	if a.ZoneGather == nil || !a.ZoneGather.Config.Enabled {
		return ForageResult{Unconfigured: true}
	}
	difficulty, ok := ForageBiomeDifficulty(a.Biome, a.ZoneGather.Config.AllowInterior)
	if !ok {
		return ForageResult{}
	}
	if difficulty == 0 {
		difficulty = 130
	}
	if a.ZoneGather.Config.MaxTier <= 0 {
		return ForageResult{}
	}

	// U10b-1b Phase A: a static-difficulty check, resolved on the contest core.
	// Deliberately UNFLOORED. combat.RunContest's doc comment reserves itself
	// for opposed contests and says static-difficulty rolls stay unfloored.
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
