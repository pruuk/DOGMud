package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// D25: free, then asleep, then a fight, which outranks sleep.
func TestStateOf_FreeAsleepAndAFight(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	require.Equal(t, StateFree, StateOf(viewer))
	putToSleep(t, viewer)
	require.Equal(t, StateAsleep, StateOf(viewer))
	startFight(t, viewer)
	require.Equal(t, StateCombat, StateOf(viewer), "a fight outranks sleep")
}

// D25: an open game menu is the dialogue state; an open prompt is the
// prompt state.
func TestStateOf_DialogueAndPrompt(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	_, opened := viewer.OpenMenu(menu.Menu{Heading: "Talk with the guard",
		Entries: []menu.Entry{{Id: "rumours", Label: "Rumours"}}, Leave: "Leave"}, menu.Session{})
	require.True(t, opened, "premise: the talk menu opened")
	require.Equal(t, StateDialogue, StateOf(viewer))

	other := users.GetByUserId(fixtureOther)
	other.StartPrompt("mail", "Decker")
	require.NotNil(t, other.GetPrompt(), "premise: the prompt opened")
	require.Equal(t, StatePrompt, StateOf(other))
	require.Equal(t, StateFree, StateOf(nil))
}
