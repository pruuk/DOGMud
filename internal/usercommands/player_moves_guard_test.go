package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/actionspec"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Plan 3c K3, spec guard 3's table half: every move the touch deck can show
// is a command a player can type, open to every player and allowed in a
// fight, and none is a Rhetoric verb (those live under Cast, D13). It lives
// here because this package sees both actions.PlayerMoves and the command
// registry; internal/actions cannot import internal/usercommands. Guard 3's
// config half (Touch.CombatMoveOrder as shipped) is internal/guards'
// TestTouchCombatMoveOrder_HoldsOnlyPlayerMoves, plan 3c Task 10.
func TestPlayerMoves_AreFightingPlayerCommandsAndNoRhetoric(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	require.NotEmpty(t, actions.PlayerMoves)
	for _, m := range actions.PlayerMoves {
		access, ok := userCommands[m.Verb]
		if !assert.True(t, ok, "%q is in actions.PlayerMoves but is not a registered player command", m.Verb) {
			continue
		}
		assert.False(t, access.AdminOnly, "%q must be open to every player", m.Verb)
		assert.True(t, access.AllowedInCombat, "%q must be allowed in a fight", m.Verb)
		assert.NotEqual(t, skills.Rhetoric, actionspec.SpecFor(actionspec.Action(m.Verb)).Skill,
			"%q is a Rhetoric verb; it belongs under Cast (D13)", m.Verb)
	}
	// The check above can see a Rhetoric verb: these three are registered
	// and priced as Rhetoric, and the table holds none of them.
	for _, verb := range []string{`taunt`, `rally`, `warcry`} {
		_, registered := userCommands[verb]
		require.True(t, registered, "premise: %q is a player command", verb)
		require.Equal(t, skills.Rhetoric, actionspec.SpecFor(actionspec.Action(verb)).Skill, "premise: %q is Rhetoric", verb)
		_, inTable := actions.PlayerMoveFor(verb)
		assert.False(t, inTable, "%q must not be a deck move", verb)
	}
}
