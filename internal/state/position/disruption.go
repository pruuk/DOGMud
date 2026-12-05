// Per-position spell-disruption damage%-equivalents (chunk 4f). Multiplied
// by ten and contested through combat.RunConcentrationContest in
// internal/hooks/combat_shared_helpers.go:processFoldRound to produce a
// per-round, Willpower-mediated disruption chance. Replaces the three
// deterministic 100% gates that chunks 4e and earlier shipped.
//
// The values are config knobs, not literals (plan 3e, owner rulings E9 and
// E10, 2026-12-05): the CastDisruption* keys in _datafiles/config.yaml, read
// through configs.GetBalanceConfig. Returns 0 only for Standing (no check);
// sitting rolls at CastDisruptionSitting. Higher = more disruption. Held-side
// values are generally >= holding-side values because the held side has hands
// and movement suppressed. Guard inverts: bottom (Controlling) has free hands
// and lower disruption than top (Controlled).
//
// See docs/superpowers/specs/completed/2026-05-19-state-chunk-4f-balance-smoke-design.md
// §3.1 for the original table + rationale.
package position

import (
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/state/control"
)

// PositionDisruptionDmgEquiv returns the damage%-equivalent for a caster in
// the given position + control role. Returns 0 for Standing (skip the
// check). The returned value is multiplied by ten and contested through
// combat.RunConcentrationContest in processFoldRound.
func PositionDisruptionDmgEquiv(pos State, role control.State) int {
	if pos == Standing {
		return 0
	}
	b := configs.GetBalanceConfig()
	// pick returns the holding value for the controlling side, else the held one.
	pick := func(holding, held configs.ConfigInt) int {
		if role == control.Controlling {
			return int(holding)
		}
		return int(held)
	}
	switch pos {
	case Sitting:
		return int(b.CastDisruptionSitting)
	case Prone:
		return int(b.CastDisruptionProne)
	case Supine:
		return int(b.CastDisruptionSupine)
	case Clinch:
		return int(b.CastDisruptionClinch)
	case BackStanding:
		return pick(b.CastDisruptionBackStandingHolding, b.CastDisruptionBackStandingHeld)
	case Mount:
		return pick(b.CastDisruptionMountHolding, b.CastDisruptionMountHeld)
	case SideControl:
		return pick(b.CastDisruptionSideControlHolding, b.CastDisruptionSideControlHeld)
	case KneeOnBelly:
		return pick(b.CastDisruptionKneeOnBellyHolding, b.CastDisruptionKneeOnBellyHeld)
	case NorthSouth:
		return pick(b.CastDisruptionNorthSouthHolding, b.CastDisruptionNorthSouthHeld)
	case Crucifix:
		return pick(b.CastDisruptionCrucifixHolding, b.CastDisruptionCrucifixHeld)
	case BackGround:
		return pick(b.CastDisruptionBackGroundHolding, b.CastDisruptionBackGroundHeld)
	case HalfGuard:
		return pick(b.CastDisruptionHalfGuardHolding, b.CastDisruptionHalfGuardHeld)
	case Guard:
		// Inverted: bottom (Controlling) has free hands; top (Controlled)
		// is stuck on someone's hips.
		return pick(b.CastDisruptionGuardHolding, b.CastDisruptionGuardHeld)
	case Turtle:
		return pick(b.CastDisruptionTurtleHolding, b.CastDisruptionTurtleHeld)
	}
	return 0
}
