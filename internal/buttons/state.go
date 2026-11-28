package buttons

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// StateOf picks u's one deck state (D25), in order: a prompt, a game menu
// (dialogue), a fight, sleep, else free. A nil player is free.
func StateOf(u *users.UserRecord) string {
	switch {
	case u == nil || u.Character == nil:
		return StateFree
	case u.GetPrompt() != nil:
		return StatePrompt
	case u.HasOpenMenu():
		return StateDialogue
	case u.Character.IsInCombat():
		return StateCombat
	case u.Character.HasConditionFlag(conditions.Sleeping):
		return StateAsleep
	}
	return StateFree
}
