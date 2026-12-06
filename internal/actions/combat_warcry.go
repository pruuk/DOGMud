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

// WarcryResult reports the outcome of a warcry cooldown+condition application.
type WarcryResult struct {
	Cost          characters.CostCommitResult
	Executed      bool    // true if the warcry actually applied
	OnCooldown    bool    // blocked by shared special-move cooldown
	Crafting      bool    // blocked because the actor is mid-craft
	AlreadyActive bool    // blocked because the warcry condition is already on this actor
	Bonus         float64 // damage bonus the condition carries (0.05..0.20)
	Duration      int     // condition duration in rounds
}

// ExecuteWarcry performs the cooldown check + self-targeted condition application shared by
// both the player "warcry" command and the mob "warcry" command. Callers handle
// any fan-out (party members, companions, room broadcast) and player-facing
// text.
func ExecuteWarcry(actor Actor) WarcryResult {
	char := actor.GetCharacter()

	// IsActing applies universally — any active activity (cast/craft/salvage)
	// blocks warcry. Mobs can craft/cast too and should not interrupt their
	// activity to warcry.
	if char.IsActing() {
		return WarcryResult{Crafting: true}
	}

	// Skip if the warcry condition is already active on this actor —
	// re-casting would just burn the cooldown for no new effect.
	if WarcryActive(char) {
		return WarcryResult{AlreadyActive: true}
	}

	cfg := configs.GetBalanceConfig()
	if !SpecialMoveReady(char) {
		return WarcryResult{OnCooldown: true}
	}
	cost := admitFullCost(actor, costs.ActionWarcry, characters.PoolConviction,
		float64(cfg.RhetoricActionBaseConvictionCost))
	if cost.Status == characters.CostRefused {
		return WarcryResult{Cost: cost}
	}
	if !ClaimSpecialMove(char) {
		return WarcryResult{Cost: cost, OnCooldown: true}
	}

	// A warcry reveals only after paid admission and cooldown ownership.
	if char.IsHidden() {
		// Best effort: the only failure modes are an activity veto or an
		// already-Revealing state, both of which mean the actor is not quietly
		// hidden any more, which is all this call is for.
		_ = char.Awareness.TransitionToRevealing(state.TransitionReason{
			Trigger:  awareness.TriggerNoisyAction,
			Metadata: map[string]any{"command": "warcry"},
		})
	}

	bonus, duration := ApplyWarcryEffect(char)

	// Set combat wait if in combat (matches player + mob behavior).
	if char.CombatPhase != nil {
		char.SpendRoundOnAction()
	}

	// Rhetoric progression lives here rather than in the callers, matching the
	// other migrated special moves. It was previously caller-owned, and the mob
	// wrapper never implemented it — so mobs could warcry forever without ever
	// building Rhetoric. In combat: always. Out of combat: 50% (soft incentive).
	awardRhetoricUse(actor, char)

	return WarcryResult{
		Cost:     cost,
		Executed: true,
		Bonus:    bonus,
		Duration: duration,
	}
}

// ApplyWarcryEffect computes the war-cry magnitude (rhetoric + charisma, then
// shout-amp scaled) and applies the warcry condition to char, returning
// the bonus and duration for the caller to fan out to allies. It performs NO
// cooldown or activity gating — ExecuteWarcry owns those. Exposed so the
// shout-stacking mutation (Resonant Larynx) can loose a war cry as part of
// another shout in the same action, under that shout's single cooldown.
func ApplyWarcryEffect(char *characters.Character) (float64, int) {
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
	duration := int(configs.GetBalanceConfig().WarcryDurationRounds)

	// Booming Lungs (shout-amp) scales magnitude AND duration past the normal
	// cap — deliberately, that is the point of the amplification.
	if amp := mutations.GetShoutAmp(char.Mutations); amp > 0 {
		bonus *= 1.0 + amp
		duration = int(float64(duration) * (1.0 + amp))
	}

	// One record carries both the bookkeeping and the magnitude; the damage
	// multiplier the reader wants is 1 + bonus. duration is the exact integer
	// the shout computed (WarcryDurationRounds scaled by shout amp).
	_ = char.AddConditionMagnitude(conditions.ConditionIdWarcry, duration, 1.0+bonus, "warcry")
	return bonus, duration
}

// WarcryActive reports whether the warcry condition is already on char,
// which refuses another warcry (ExecuteWarcry) and keeps CommandIsReady
// false. The touch deck greys Warcry while it holds (owner ruling
// 2026-12-05).
func WarcryActive(char *characters.Character) bool {
	return char.HasCondition(conditions.ConditionIdWarcry)
}
