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

// D25's order is prompt, then dialogue, then a fight, then sleep: each
// outranks the ones after it.
func TestStateOf_OrderOfPromptDialogueAndFight(t *testing.T) {
	openTalk := func(u *users.UserRecord) {
		t.Helper()
		_, opened := u.OpenMenu(menu.Menu{Heading: "Talk with the guard",
			Entries: []menu.Entry{{Id: "rumours", Label: "Rumours"}}, Leave: "Leave"}, menu.Session{})
		require.True(t, opened, "premise: the talk menu opened")
	}
	// A prompt and a menu never coexist through the users API (StartPrompt
	// closes the menu, OpenMenu refuses while a prompt is open), and neither
	// opens in a fight (OpenMenu's gate; StartPrompt's, plan 3c O1); so each
	// opens first and the fight starts after. The fixture wires no busy
	// observer, so nothing drops them here: these pin StateOf's order only.
	t.Run("a menu outranks a fight", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		openTalk(viewer)
		startFight(t, viewer)
		require.True(t, viewer.HasOpenMenu(), "premise: the menu survived the fight starting")
		require.Equal(t, StateDialogue, StateOf(viewer))
	})
	t.Run("a prompt outranks a fight", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		viewer.StartPrompt("mail", "Decker")
		t.Cleanup(viewer.ClearPrompt)
		startFight(t, viewer)
		require.NotNil(t, viewer.GetPrompt(), "premise: the prompt is open")
		require.Equal(t, StatePrompt, StateOf(viewer))
	})
	t.Run("no question opens in a fight (plan 3c O1)", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		startFight(t, viewer)
		p, _ := viewer.StartPrompt("mail", "Decker")
		require.Nil(t, p)
		require.Equal(t, StateCombat, StateOf(viewer))
	})
}

// C1: pages waiting outrank an open talk, as processInput reads the pager
// before the menu (E26).
func TestStateOf_PagesOutrankATalk(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	openFor(t, viewer, talkList())
	require.Equal(t, StateDialogue, StateOf(viewer), "premise")
	viewer.PageSize = 10
	longReply(t, viewer, 25)
	require.Equal(t, StatePages, StateOf(viewer))
}
