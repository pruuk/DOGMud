package buttons

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// StateOf picks u's one deck state (D25; plan 3f decision C1), in order: a
// prompt, a long reply's pages waiting, a game menu (dialogue), a fight,
// sleep, else free. Pages come before the menu because world.processInput
// gives a typed line to the pager first, so the deck offers what Enter would
// do. Pages are read through AnswerKind, which allocates nothing (guard 9);
// a prompt is still any open prompt, asked or not (E34). A nil player is
// free.
func StateOf(u *users.UserRecord) string {
	switch {
	case u == nil || u.Character == nil:
		return StateFree
	case u.GetPrompt() != nil:
		return StatePrompt
	case u.AnswerKind() == users.ChoicePages:
		return StatePages
	case u.HasOpenMenu():
		return StateDialogue
	case u.Character.IsInCombat():
		return StateCombat
	case u.Character.HasConditionFlag(conditions.Sleeping):
		return StateAsleep
	}
	return StateFree
}
