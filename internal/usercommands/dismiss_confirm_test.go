package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// answerPrompt types line at the open question as world.go does
// (RoutePromptInput, then the prompt's own command runs again).
// It returns what the answering run printed.
func answerPrompt(t *testing.T, user *users.UserRecord, line string) string {
	t.Helper()
	require.NotNil(t, user.GetPrompt(), "premise: a question is open")
	next, had := user.RoutePromptInput(line, true)
	require.True(t, had)
	if next == `` {
		return ``
	}
	return strings.Join(runLine(t, user, next), "\n")
}

// dismissYes types dismiss name and answers Yes.
func dismissYes(t *testing.T, user *users.UserRecord, name string) {
	t.Helper()
	runLine(t, user, "dismiss "+name)
	answerPrompt(t, user, "1")
}

// spiritWolves gives user two summoned Spirit Wolves with no live creature:
// instance id 0 both (J27), told apart by template.
func spiritWolves(t *testing.T, user *users.UserRecord) {
	t.Helper()
	was := user.Character.Companions
	t.Cleanup(func() { user.Character.Companions = was; user.ClearPrompt() })
	user.Character.Companions = []characters.CompanionInfo{
		{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
		{MobId: 9902, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
	}
}

// Owner 2026-12-12 ("Both ask"): dismiss asks first and does nothing until
// Yes; the question says the gear is lost (no live creature: the record
// and the gear saved on it go, companions.go Items/Equipment).
func TestDismiss_AsksFirstAndWaitsForYes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	out := strings.Join(runLine(t, user, "dismiss Spirit Wolf"), "\n")
	require.Contains(t, out, "Dismiss Spirit Wolf? Anything it carries or wears is lost.")
	require.Len(t, user.Character.Companions, 2, "nothing happens before the answer")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1)
	require.Nil(t, user.GetPrompt(), "the question is closed")
}

// No and Enter cancel, and say so.
func TestDismiss_NoAndEnterCancel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	for _, line := range []string{"2", ""} {
		runLine(t, user, "dismiss Spirit Wolf")
		out := answerPrompt(t, user, line)
		require.Contains(t, out, "You keep ", "%q says so", line)
		require.Contains(t, out, "Spirit Wolf", "%q names the wolf", line)
		require.Len(t, user.Character.Companions, 2, "%q cancels", line)
		require.Nil(t, user.GetPrompt())
	}
}

// dismiss removes the record its name found. Two companions with no live
// instance share instance id 0 (a fallen bonded companion keeps its record
// so, hooks.bondedCompanionFell); dismiss 2.<name> took the first one.
func TestDismiss_TheSecondOfTwinsWithNoInstance(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	dismissYes(t, user, "2.Spirit Wolf")
	require.Len(t, user.Character.Companions, 1)
	require.Equal(t, 9901, user.Character.Companions[0].MobId, "the second was dismissed")
}

// A stale confirm: the companion asked about left before Yes (another
// client, a death). "Spirit Wolf" now finds the other wolf, so Yes is
// refused and nothing more is dismissed.
func TestDismiss_AStaleConfirmIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	runLine(t, user, "dismiss Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:]
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name finds the other wolf")
	require.Contains(t, answerPrompt(t, user, "1"), "Your companions changed before you answered. Nothing was dismissed.")
	require.Len(t, user.Character.Companions, 1, "the other wolf stays")
	require.Nil(t, user.GetPrompt())
}

// dismissDirectYes runs Dismiss as the fixtures that seed their own room
// call it, answers Yes, and runs it again as the answer does.
func dismissDirectYes(t *testing.T, u *users.UserRecord, room *rooms.Room, name string) (bool, error) {
	t.Helper()
	_, err := Dismiss(name, u, room, 0)
	require.NoError(t, err)
	_, had := u.RoutePromptInput("1", true)
	require.True(t, had, "premise: dismiss asked")
	return Dismiss(name, u, room, 0)
}

// A charmed creature walks off with its gear and, when here, attacks: the
// question says so and says nothing is lost; away, it says only the gear.
func TestDismiss_TheQuestionSaysWhatHappensToTheGear(t *testing.T) {
	for _, tc := range []struct {
		mobRoom int
		want    string
	}{
		{999911, "Dismiss Bandit Scout? It keeps what it carries and wears, and it will attack you."},
		{999912, "Dismiss Bandit Scout? It keeps what it carries and wears."},
	} {
		u, _, room, cleanup := seedCharmDismisser(t, 999911, tc.mobRoom)
		_, err := Dismiss("Bandit Scout", u, room, 0)
		require.NoError(t, err)
		// The menu wraps the question at the reader's width (80 here).
		out := strings.ReplaceAll(strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n"), "\n", " ")
		require.Contains(t, out, tc.want)
		u.ClearPrompt()
		cleanup()
	}
}

// The deck: a Dismiss press opens the question, and the deck shows its
// answers as choice buttons (plan 3f), 1 for Yes and 2 for No; pressing 1
// answers it.
func TestDismiss_TheDeckShowsTheQuestionAsChoices(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	spiritWolves(t, user)
	runLine(t, user, "dismiss Spirit Wolf")
	top := buttons.BuildTop(interactCtx(user, room))
	require.Equal(t, buttons.StatePrompt, top.State)
	arias := []string{}
	for _, b := range top.Top {
		arias = append(arias, b.Aria)
	}
	require.Contains(t, arias, "1. Yes")
	require.Contains(t, arias, "2. No")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1)
}

// #1078: a charmed companion moving rooms while the confirmation prompt is
// open changes the wording (whether it will attack). Dismiss must drop the
// old prompt and its answer and re-ask cleanly, so an earlier Yes can never
// be reused if the companion moves back and the player answers No.
func TestDismiss_CompanionMovingReasksAndDropsOldAnswer(t *testing.T) {
	u, mob, room, cleanup := seedCharmDismisser(t, 999911, 999911)
	defer cleanup()
	defer u.ClearPrompt()

	// 1. Ask while companion is in the room (wording warns of attack).
	_, err := Dismiss("Bandit Scout", u, room, 0)
	require.NoError(t, err)
	events.DrainQueuedMessagesForTest(u.UserId)
	require.NotNil(t, u.GetPrompt(), "premise: prompt open")

	// 2. Companion leaves the room; player answers Yes to the old question.
	//    Must NOT dismiss — must drop the old prompt and re-ask with away wording.
	mob.Character.RoomId = 999912
	_, had := u.RoutePromptInput("1", true)
	require.True(t, had)
	_, err = Dismiss("Bandit Scout", u, room, 0)
	require.NoError(t, err)
	require.Len(t, u.Character.Companions, 1, "must not dismiss when wording changed")
	out := strings.ReplaceAll(strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n"), "\n", " ")
	require.Contains(t, out, "Dismiss Bandit Scout? It keeps what it carries and wears.")
	require.NotContains(t, out, "will attack you")

	// 3. Companion moves back into the room; player answers No.
	//    The earlier Yes must have been dropped — must NOT dismiss.
	mob.Character.RoomId = 999911
	_, had = u.RoutePromptInput("2", true)
	require.True(t, had)
	_, err = Dismiss("Bandit Scout", u, room, 0)
	require.NoError(t, err)
	require.Len(t, u.Character.Companions, 1, "old Yes must not be reused when companion returns")
	out = strings.ReplaceAll(strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n"), "\n", " ")
	require.Contains(t, out, "will attack you")

	// 4. Answering No to the current wording cancels cleanly.
	_, had = u.RoutePromptInput("2", true)
	require.True(t, had)
	_, err = Dismiss("Bandit Scout", u, room, 0)
	require.NoError(t, err)
	require.Len(t, u.Character.Companions, 1)
	require.Nil(t, u.GetPrompt())
}
