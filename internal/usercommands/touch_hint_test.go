package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/stretchr/testify/require"
)

// Spec 3b section 2 (D7 amended) and section 6: one rule decides Hint, and
// the hint command and the shortcut agree on it. Forward with an active
// quest or no quest yet; upright as Interact's last item, sideways on row
// 5, never both; never asleep, in a fight or in The Void.
func TestHint_ForwardAndTheCommandAgree(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	withHintQuests(t) // quest 900004 is defined, so a bare hint can name it
	characters.StubSecretQuestsForTest(t, 21)

	for name, tc := range map[string]struct {
		prog    map[int]string
		forward bool
		answers bool // a bare hint names a quest (not hintNoQuestText)
	}{
		"an active quest":           {prog: map[int]string{900004: "start"}, forward: true, answers: true},
		"only finished":             {prog: map[int]string{44: "end"}},
		"a veteran start (30-end)":  {prog: map[int]string{30: "end"}},
		"only a secret quest":       {prog: map[int]string{21: "start"}, forward: true},
		"no quest yet (a newcomer)": {prog: map[int]string{}, forward: true},
	} {
		user.Character.QuestProgress, user.Character.LastQuestId = tc.prog, 0
		up := interactCtx(user, room)
		side := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: sidewaysTestDeck}

		it, inInteract := interactItemsOn(t, up)["hint"]
		require.Equal(t, tc.forward, inInteract, "%s: upright, Interact's last item", name)
		if inInteract {
			require.Equal(t, buttons.HomeShortcut, it.Home)
			require.Equal(t, `hint`, it.Kind)
			require.Equal(t, `hint`, it.Line)
		}
		_, onRow5 := hintProvider{}.Face(side)
		require.Equal(t, tc.forward, onRow5, "%s: sideways, row 5", name)
		_, upRow5 := hintProvider{}.Face(up)
		require.False(t, upRow5, "%s: upright has no row 5", name)
		_, sideInteract := interactItemsOn(t, side)["hint"]
		require.False(t, sideInteract, "%s: sideways, not in Interact", name)

		drainSentText(user.UserId)
		_, err := Hint("", user, room, 0)
		require.NoError(t, err)
		// The send wraps hintNoQuestText, so its first sentence stands for it.
		firstSentence, _, _ := strings.Cut(hintNoQuestText, `.`)
		require.Equal(t, !tc.answers, strings.Contains(drainSentText(user.UserId), firstSentence), "%s: the command says nothing-to-hint exactly when it has no quest", name)
	}

	user.Character.QuestProgress = map[int]string{44: "start"}
	fallAsleep(t, user)
	asleep := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: sidewaysTestDeck}
	_, onRow5 := hintProvider{}.Face(asleep)
	require.False(t, onRow5, "asleep: not on row 5 either")
}

// The Void (room -1): a newcomer with no quest would be forward anywhere
// else, but neither the sideways deck's row 5 nor Interact brings Hint there.
func TestHint_NotForwardInTheVoid(t *testing.T) {
	user, void := voidScene(t, 77)
	user.Character.QuestProgress = map[int]string{}
	up := interactCtx(user, void)
	side := &buttons.Context{User: user, Room: void, State: buttons.StateOf(user), Deck: sidewaysTestDeck}
	_, onRow5 := hintProvider{}.Face(side)
	require.False(t, onRow5, "The Void: not on row 5")
	_, inInteract := interactItemsOn(t, up)["hint"]
	require.False(t, inInteract, "The Void: not in Interact")
}

// In a fight neither place shows Hint: Interact hides it (its combat flag
// is false, D24) and shortcut-1 is not drawn in a fight.
func TestHint_NotForwardInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	fight := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	_, inInteract := interactItemsOn(t, fight)["hint"]
	require.False(t, inInteract)
	side := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: sidewaysTestDeck}
	_, onRow5 := hintProvider{}.Face(side)
	require.False(t, onRow5)
}
