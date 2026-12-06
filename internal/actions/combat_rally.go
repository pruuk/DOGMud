package actions

import (
	"math"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/costs"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
)

// RallyResult reports the outcome of a rally cooldown+condition application.
type RallyResult struct {
	Cost          characters.CostCommitResult
	Executed      bool    // true if the rally actually applied
	OnCooldown    bool    // blocked by shared special-move cooldown
	Crafting      bool    // blocked because the actor is mid-craft
	AlreadyActive bool    // blocked because the rally condition is already on this actor
	Bonus         float64 // mitigation bonus the condition carries (0.05..0.20)
	Duration      int     // condition duration in rounds
}

// ExecuteRally performs the cooldown check + self-targeted condition application shared by
// both the player "rally" command and the mob "rally" command. Callers handle
// any fan-out (party members, companions, room broadcast) and player-facing
// text.
func ExecuteRally(actor Actor) RallyResult {
	char := actor.GetCharacter()

	// IsActing applies universally — any active activity (cast/craft/salvage)
	// blocks rally. Mobs can craft/cast too and should not interrupt their
	// activity to rally.
	if char.IsActing() {
		return RallyResult{Crafting: true}
	}

	// Skip if the rally condition is already active on this actor —
	// re-casting would just burn the cooldown for no new effect.
	if RallyActive(char) {
		return RallyResult{AlreadyActive: true}
	}

	cfg := configs.GetBalanceConfig()
	if !SpecialMoveReady(char) {
		return RallyResult{OnCooldown: true}
	}
	cost := admitFullCost(actor, costs.ActionRally, characters.PoolConviction,
		float64(cfg.RhetoricActionBaseConvictionCost))
	if cost.Status == characters.CostRefused {
		return RallyResult{Cost: cost}
	}
	if !ClaimSpecialMove(char) {
		return RallyResult{Cost: cost, OnCooldown: true}
	}

	// Rallying is noisy only after paid admission and cooldown ownership.
	if char.IsHidden() {
		// Best effort: the only failure modes are an activity veto or an
		// already-Revealing state, both of which mean the actor is not quietly
		// hidden any more, which is all this call is for.
		_ = char.Awareness.TransitionToRevealing(state.TransitionReason{
			Trigger:  awareness.TriggerNoisyAction,
			Metadata: map[string]any{"command": "rally"},
		})
	}

	bonus, duration := ApplyRallyEffect(char)

	// Set combat wait if in combat (matches player + mob behavior).
	if char.CombatPhase != nil {
		char.SpendRoundOnAction()
	}

	// See ExecuteWarcry: progression is owned here, not by the callers, so both
	// Actor implementations get it. The mob wrapper previously had none.
	awardRhetoricUse(actor, char)

	return RallyResult{
		Cost:     cost,
		Executed: true,
		Bonus:    bonus,
		Duration: duration,
	}
}

// ApplyRallyEffect computes the rally magnitude (rhetoric + charisma, then
// shout-amp scaled) and applies the rally condition to char, returning
// the bonus and duration for the caller to fan out to allies. It performs NO
// cooldown or activity gating — ExecuteRally owns those. Exposed so the
// shout-stacking mutation (Resonant Larynx) can loose a rally as part of another
// shout in the same action, under that shout's single cooldown.
func ApplyRallyEffect(char *characters.Character) (float64, int) {
	// Magnitude: 0.05 + 0.15 * sqrt((rhetoric/75) * (charisma/175)), clamped.
	rhetoric := float64(char.GetSkillLevel(skills.Rhetoric))
	charisma := float64(char.Stats.Charisma.ValueAdj)
	bonus := 0.05 + 0.15*math.Sqrt((rhetoric/75.0)*(charisma/175.0))
	if bonus < 0.05 {
		bonus = 0.05
	}
	if bonus > 0.20 {
		bonus = 0.20
	}
	duration := int(configs.GetBalanceConfig().RallyDurationRounds)

	// Booming Lungs (shout-amp) scales magnitude AND duration past the normal
	// cap — deliberately, that is the point of the amplification.
	if amp := mutations.GetShoutAmp(char.Mutations); amp > 0 {
		bonus *= 1.0 + amp
		duration = int(float64(duration) * (1.0 + amp))
	}

	// One record carries both the bookkeeping and the magnitude; the defense
	// multiplier the reader wants is 1 + bonus. duration is the exact integer
	// the shout computed (RallyDurationRounds scaled by shout amp).
	_ = char.AddConditionMagnitude(conditions.ConditionIdRally, duration, 1.0+bonus, "rally")
	return bonus, duration
}

// RallyActive reports whether the rally condition is already on char, which
// refuses another rally (ExecuteRally) and keeps CommandIsReady false. The
// touch deck greys Rally while it holds (owner ruling 2026-12-05).
func RallyActive(char *characters.Character) bool {
	return char.HasCondition(conditions.ConditionIdRally)
}
