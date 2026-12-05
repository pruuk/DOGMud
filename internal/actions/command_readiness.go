package actions

// CommandIsReady returns true iff the named mob command would actually
// execute its effect right now. Mirrors the early-return gates in each
// Execute* function so the behavior tree's command_best_of action can
// self-gate and fall through cleanly.
//
// Takes an Actor (not a *mobs.Mob) so player-side callers can self-gate
// too if needed in the future. Actor also gives us GetCharacter() for
// the universal state checks.
//
// Unknown command names return false. This lets a behavior tree safely
// include commands that don't exist yet without firing a spurious
// Success.
//
// SYNC POINT: if this function gains a new gate, update the
// corresponding Execute* function. Drift is caught by
// TestCommandReadinessDrift in command_readiness_drift_test.go.
//
// The availability half of each case (body, species, weapon, voice) is the
// per-verb check MoveAvailable also calls (player_moves.go), so the two read
// one gate. Combat, target, cooldown and acting stay here.
func CommandIsReady(actor Actor, cmd string) bool {
	if actor == nil {
		return false
	}
	char := actor.GetCharacter()
	if char == nil {
		return false
	}

	// Universal gates (apply to every command).
	// IsActing() blocks bash/kick/taunt/rally/warcry/trip/grapple while
	// Casting, Crafting, or Salvaging — any active Activity state.
	if char.IsActing() {
		return false
	}
	if !SpecialMoveReady(char) {
		return false
	}

	switch cmd {
	case "taunt":
		// A silenced taunter is refused by ExecuteTaunt (M6 slice 3).
		return char.IsInCombat() && tauntAvailable(actor, char)

	case "rally":
		return !char.HasCondition(80)

	case "warcry":
		return !char.HasCondition(79)

	case "trip":
		if !char.IsInCombat() {
			return false
		}
		target := ResolveAggroTarget(char.CurrentCombatTarget())
		if !target.Found {
			return false
		}
		if !tripAvailable(actor, char) {
			return false
		}
		return !target.Char.IsOnFloor()

	case "bash":
		if !char.IsInCombat() {
			return false
		}
		return bashAvailable(actor, char)

	case "grapple":
		if !char.IsInCombat() {
			return false
		}
		target := ResolveAggroTarget(char.CurrentCombatTarget())
		if !target.Found {
			return false
		}
		if !grappleAvailable(actor, char) {
			return false
		}
		return !target.Char.IsGrappling()

	case "kick":
		if !char.IsInCombat() {
			return false
		}
		return kickAvailable(actor, char)

	// Beast moves: each reads the species' beast_moves list
	// (combat.SpeciesHasBeastMove) beside its anatomy check, never the
	// attack family.
	case "rake":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "rake")

	case "maul":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "maul")

	case "throttle":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "throttle")

	case "pounce":
		return char.IsInCombat() && !char.IsGrappling() && pounceAvailable(actor, char)

	case "gore":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "gore")

	case "hamstring":
		return char.IsInCombat() && hamstringAvailable(actor, char)

	case "drain":
		return char.IsInCombat() && drainAvailable(actor, char)

	case "smother":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "smother")

	// A shot waits for the shared special-move cooldown (owner ruling
	// 2026-10-19, #265), checked above. Beyond it ExecuteFire refuses, before
	// any target is named, a shooter with no ranged weapon (NoWeapon) and one
	// with an empty weapon and nothing to chamber (NotLoaded). No combat gate:
	// a shot can open a fight or reach the next room. Target, sight and range
	// depend on the words after the verb, which readiness does not see.
	case "fire", "shoot":
		return fireAvailable(actor, char)
	}

	return false
}
