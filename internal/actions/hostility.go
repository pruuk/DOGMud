package actions

import (
	"sync/atomic"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// HostileToCalls counts HostileTo calls. Test-only: nothing in the game
// reads it; the touch deck's guards read it to pin how many hostility reads
// one top build makes (#779 plan 3d), since each may allocate.
var HostileToCalls atomic.Int64

// HostileTo reports whether mob is hostile to the player (plan 3c, K14): it
// is already fighting them, or it would pick a fight with them. The second
// half is the one statement of the rule mobcommands.LookForTrouble uses to
// choose a player to attack, and the touch deck's Attack reads it too:
//
//   - a non-combatant or a charmed mob never picks a fight;
//   - a player under respawn grace (conditions.NoAggroTarget) is invisible
//     to it;
//   - a player whose species is unknown is skipped (and logged, as
//     LookForTrouble always logged it);
//   - a faction at peace with the player (factions.IsPeacefulToward) leaves
//     them alone;
//   - otherwise it attacks when it attacks players on sight (AutoAggro) or
//     hates the player's species.
//
// A mob busy fighting someone else is still hostile to a player it would
// attack; LookForTrouble's own "already in combat" skip is about whether to
// look for a new fight, and stays there, as do its downed and hidden skips
// (who to pick, not who is hostile).
func HostileTo(mob *mobs.Mob, user *users.UserRecord) bool {
	HostileToCalls.Add(1)
	if mob == nil || user == nil || user.Character == nil {
		return false
	}
	if user.UserId > 0 && mob.Character.IsInCombat() && mob.Character.CurrentCombatTarget().UserId == user.UserId {
		return true
	}
	if mob.IsNonCombatant() || mob.Character.IsCharmed() {
		return false
	}
	if user.Character.HasConditionFlag(conditions.NoAggroTarget) {
		return false
	}
	raceInfo := species.GetSpecies(user.Character.SpeciesId)
	if raceInfo == nil {
		mudlog.Error("SpeciesError", "Not Found", user.Character.SpeciesId)
		return false
	}
	if factions.IsPeacefulToward(mob, user.UserId) {
		return false
	}
	return mob.AutoAggro || mob.HatesSpecies(raceInfo.Name)
}
