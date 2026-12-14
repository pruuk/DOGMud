package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/stretchr/testify/require"
)

// recoverKeys is More > Recover's keys (and below it, path) on the upright
// deck in the state user is in.
func recoverKeys(t *testing.T, ctx *buttons.Context, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, ctx, append([]string{buttons.GroupRecover}, path...)...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2: Recover's posture row by position, from postureRow;
// every item speaks.
func TestRecover_PostureRowByPosition(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)

	setCombatPositionParallel(c, position.Standing)
	require.Equal(t, []string{"rest"}, recoverKeys(t, interactCtx(user, room)))
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	require.Equal(t, []string{"sleep", "stand"}, recoverKeys(t, interactCtx(user, room)))
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		require.NotEmpty(t, it.Aria, it.Key)
		require.Equal(t, it.Key, it.Line, "a posture runs its own word")
	}
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, []string{"stand"}, recoverKeys(t, interactCtx(user, room)))
	setCombatPositionParallel(c, position.Standing)
	fallAsleep(t, user)
	require.Equal(t, []string{"wake"}, recoverKeys(t, interactCtx(user, room)), "nothing carried: Wake alone")
}

// A posture button is bound to the position it was built for (B31): Stand
// built while sitting is refused once the player stood, and Stand built
// prone is refused once a fight starts (postureOffered, R16). Sitting to
// standing keeps the deck's state (J43), so the level is still current and
// Press runs Holds itself (J41); the fight case calls Holds directly, as a
// state change would rebuild the path first.
func TestRecover_StalePostureIsRefused(t *testing.T) {
	user, room := edqScene(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	ctx := interactCtx(user, room)
	recover := openPathOn(t, ctx, buttons.RoleMore, "Recover")
	stand := buttonByAria(t, recover, "Stand up")
	require.True(t, buttons.Press(ctx.Fresh(), stand.Id, false).OK, "probe: seated, Stand presses")
	runLine(t, user, "stand")
	require.Equal(t, buttons.StateFree, ctx.Fresh().State, "premise: the level is still current")
	require.False(t, buttons.Press(ctx.Fresh(), stand.Id, false).OK, "standing now: the old Stand is stale")

	setCombatPositionParallel(c, position.Prone)
	var prone buttons.Item
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		if it.Key == "stand" {
			prone = it
		}
	}
	require.NotNil(t, prone.Holds, "premise: prone, Recover offers Stand")
	require.True(t, prone.Holds(interactCtx(user, room)), "probe: prone out of a fight, Stand holds")
	fight(t, user)
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, buttons.StateCombat, interactCtx(user, room).State, "premise: in a fight")
	require.False(t, prone.Holds(interactCtx(user, room)), "in a fight the Flee cell has Stand")
}
