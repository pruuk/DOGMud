package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// stayPress presses the button of lv whose aria starts with aria, as the
// deck does: the press must be a stay press, it is noted, and its line runs.
func stayPress(t *testing.T, ctx *buttons.Context, lv buttons.Level, aria string) {
	t.Helper()
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, lv, aria).Id, false)
	require.True(t, res.OK, "%s presses", aria)
	require.True(t, res.Stay, "premise: %s's level stays open", aria)
	buttons.NoteStay(ctx.User.UserId)
	runLine(t, ctx.User, res.Line)
}

// threeCompanions is a conjured Gravelfist, a summoned Spirit Wolf and a
// conjured Ember Sprite.
func threeCompanions() []characters.CompanionInfo {
	return []characters.CompanionInfo{
		{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured},
		{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
		{MobId: 9903, Name: "Ember Sprite", SourceType: characters.CompanionConjured},
	}
}

// Owner 2026-12-21 ("Back one step"), Recover: Quaff the last potion and the
// Quaff list, which no longer builds, comes back as Recover, the level
// above, with the Quaff level's seq so the client takes it.
func TestStayBack_RecoverQuaffTheLastPotionLandsOnRecover(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = nil
	user.Character.PotionItems = []items.Item{items.New(edqTonicId)}
	ctx := interactCtx(user, room)
	quaff := openPathOn(t, ctx, buttons.RoleMore, "Recover", "Quaff")
	stayPress(t, ctx, quaff, "Quaff ")
	require.Empty(t, user.Character.PotionItems, "premise: the last potion is gone")

	res, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "Recover still builds")
	require.Equal(t, quaff.Seq, res.Level.Seq)
	require.Equal(t, quaff.Parent, res.Level.Parent)
	require.NotNil(t, res.Level.Back)
	require.Equal(t, "Back to More", res.Level.Back.Aria, "Recover, under More")
	for _, b := range res.Level.Items {
		require.NotEqual(t, "Quaff", b.Label, "no potion left to quaff")
	}
}

// dismissFrom opens Companions > name (path, the steps the deck shows),
// presses Dismiss, answers Yes, and returns the stay refresh.
func dismissFrom(t *testing.T, ctx *buttons.Context, name string, path ...string) (buttons.Level, buttons.OpenResult) {
	t.Helper()
	lv := openPathOn(t, ctx, buttons.RoleMore, path...)
	stayPress(t, ctx, lv, "Dismiss "+name)
	answerPrompt(t, ctx.User, "1")
	res, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	return lv, res
}

// Owner 2026-12-21, Companions: once Dismiss has gone through, the
// companion's level comes back as the level Back would open from it. With
// two left that is the Companions list. With one left the list holds one
// companion, a menu Back passes over (it opens straight to that companion's
// actions, #1044), so the landing is More. With none left Companions was
// skipped on the way in ("Back to More") and is now empty, so backOf passes
// over it to More as well. The question Dismiss asks is answered before the
// rebuild here; TestStayBack_DismissAsksFirstSoTheDeckGoesToTheQuestion is
// the order play takes.
func TestStayBack_CompanionsDismissLandsOnTheList(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, threeCompanions()...)
	t.Cleanup(user.ClearPrompt)
	ctx := interactCtx(user, room)

	one, res := dismissFrom(t, ctx, "Gravelfist", "Companions", "Gravelfist")
	require.Len(t, user.Character.Companions, 2, "premise: Gravelfist is gone")
	require.False(t, res.Reset, "the list still builds")
	require.Equal(t, one.Seq, res.Level.Seq)
	require.Equal(t, one.Parent, res.Level.Parent)
	require.Equal(t, []string{"Spirit Wolf", "Ember Sprite"}, levelLabels(res.Level))
	require.Equal(t, "Back to More", res.Level.Back.Aria)

	_, res = dismissFrom(t, ctx, "Spirit Wolf", "Companions", "Spirit Wolf")
	require.Len(t, user.Character.Companions, 1, "premise")
	require.False(t, res.Reset)
	require.Contains(t, levelLabels(res.Level), "Companions", "More, past the list of one")
	require.Nil(t, res.Level.Back, "More is the first level")

	_, res = dismissFrom(t, ctx, "Ember Sprite", "Companions")
	require.Empty(t, user.Character.Companions, "premise: none is left")
	require.False(t, res.Reset, "Companions was skipped on the way in, so backOf passes over it to More")
	require.NotContains(t, levelLabels(res.Level), "Companions", "no companion left to open")
	require.Nil(t, res.Level.Back, "More is the first level")
}

// In play the stay refresh runs when Dismiss's line has run, and that line
// opens Dismiss's question: the deck is in the question's state, so the
// level expires and the deck goes to the question, as before this rule.
// After the answer no refresh is waiting.
func TestStayBack_DismissAsksFirstSoTheDeckGoesToTheQuestion(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, threeCompanions()...)
	t.Cleanup(user.ClearPrompt)
	ctx := interactCtx(user, room)
	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Gravelfist")
	stayPress(t, ctx, one, "Dismiss Gravelfist")
	require.Equal(t, buttons.StatePrompt, buttons.StateOf(user), "premise: Dismiss asks")

	res, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset, "the level's state has gone")
	answerPrompt(t, user, "1")
	_, ok = buttons.RefreshStay(ctx.Fresh())
	require.False(t, ok, "nothing waits after the answer")
}
