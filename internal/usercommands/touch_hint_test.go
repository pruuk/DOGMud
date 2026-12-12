package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// hintRow5 and hintAsleep are the forward Hint's two providers, as init
// registers them.
var (
	hintRow5   = hintProvider{slot: buttons.CellShortcut1}
	hintAsleep = hintProvider{slot: buttons.CellHint}
)

// hintCtx is user's context in room on deck, in the state the player is in.
func hintCtx(user *users.UserRecord, room *rooms.Room, deck connections.DeckReport) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck}
}

// hintCells is which of the forward Hint's cells show a face on ctx.
func hintCells(ctx *buttons.Context) (row5, asleep bool) {
	_, row5 = hintRow5.Face(ctx)
	_, asleep = hintAsleep.Face(ctx)
	return row5, asleep
}

// Spec 3b section 2 (D7 amended), plan 3b-1a M1: one rule decides Hint, and
// the hint command and the shortcut agree on it. Forward with an active
// quest or no quest yet: awake upright nowhere but More, awake sideways on
// row 5, asleep in Interact's place on both grids (never row 5 then).
// Interact never lists Hint.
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
		side := hintCtx(user, room, sidewaysTestDeck)

		_, inInteract := interactItemsOn(t, up)["hint"]
		require.False(t, inInteract, "%s: Interact has no Hint (M1)", name)
		row5, asleep := hintCells(up)
		require.False(t, row5 || asleep, "%s: awake upright, Hint is in More only", name)
		row5, asleep = hintCells(side)
		require.Equal(t, tc.forward, row5, "%s: awake sideways, row 5", name)
		require.False(t, asleep, "%s: awake, not in Interact's place", name)

		fallAsleep(t, user)
		for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck} {
			ctx := hintCtx(user, room, deck)
			require.Equal(t, buttons.StateAsleep, ctx.State)
			row5, asleep = hintCells(ctx)
			require.Equal(t, tc.forward, asleep, "%s: asleep on %dx%d, Interact's place", name, deck.Rows, deck.Cols)
			require.False(t, row5, "%s: asleep, not on row 5", name)
		}
		user.Character.RemoveCondition(sleepConditionId)

		drainSentText(user.UserId)
		_, err := Hint("", user, room, 0)
		require.NoError(t, err)
		// The send wraps hintNoQuestText, so its first sentence stands for it.
		firstSentence, _, _ := strings.Cut(hintNoQuestText, `.`)
		require.Equal(t, !tc.answers, strings.Contains(drainSentText(user.UserId), firstSentence), "%s: the command says nothing-to-hint exactly when it has no quest", name)
	}
}

// M1 (owner 2026-12-12: "I would just have it replace the interact
// button"): asleep, the deck's top has Hint in Interact's cell on both
// grids, a hint shortcut whose tap types hint, and no Interact.
func TestHint_AsleepTakesInteractsPlace(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	user.Character.QuestProgress = map[int]string{}
	fallAsleep(t, user)

	for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck} {
		idx, ok := buttons.CellIndex(deck, buttons.RoleInteract)
		require.True(t, ok)
		ctx := hintCtx(user, room, deck)
		var there []buttons.Button
		for _, b := range buttons.BuildTop(ctx).Top {
			if b.Cell == idx {
				there = append(there, b)
			}
		}
		require.Len(t, there, 1, "%dx%d: one button in Interact's place", deck.Rows, deck.Cols)
		hint := there[0]
		require.Equal(t, "Hint", hint.Label)
		require.Equal(t, buttons.HomeShortcut, hint.Home)
		require.Equal(t, buttons.ShortcutId(user.UserId, buttons.CellHint, "hint"), hint.Id)
		res := buttons.Press(hintCtx(user, room, deck), hint.Id, false)
		require.Equal(t, buttons.PressResult{Line: "hint", OK: true}, res)
	}
}

// The Void (room -1): a newcomer with no quest would be forward anywhere
// else, but no cell brings Hint there, awake or asleep.
func TestHint_NotForwardInTheVoid(t *testing.T) {
	user, void := voidScene(t, 77)
	user.Character.QuestProgress = map[int]string{}
	for _, state := range []string{buttons.StateFree, buttons.StateAsleep} {
		for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck} {
			row5, asleep := hintCells(&buttons.Context{User: user, Room: void, State: state, Deck: deck})
			require.False(t, row5 || asleep, "The Void, %s on %dx%d", state, deck.Rows, deck.Cols)
		}
	}
}

// In a fight no cell shows Hint, on either grid; it stays in More.
func TestHint_NotForwardInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	user.Character.QuestProgress = map[int]string{44: "start"}
	for _, deck := range []connections.DeckReport{uprightDeck, sidewaysTestDeck} {
		row5, asleep := hintCells(&buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: deck})
		require.False(t, row5 || asleep, "a fight on %dx%d", deck.Rows, deck.Cols)
	}
}
