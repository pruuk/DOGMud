package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/guilds"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// fightLine is what a command that would ask a question says in a fight
// (plan 3c O1, K23): the line TryCommand gives any command combat refuses.
const fightLine = "You can't do that while fighting."

// saidIn is every line u was sent since the last drain, joined.
func saidIn(u *users.UserRecord) string {
	return strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
}

// lockDrawing is picklock's drawing of an untouched lock, trimmed: the sent
// text wraps it in a screen tag, so its own leading and trailing newlines
// are not kept as they are.
func lockDrawing(seq string, userId int) string {
	return strings.TrimSpace(GetLockRender(seq, ``, userId))
}

// Plan 3c O1: password, picklock and guild disband each ask a question; in
// a fight each is refused with the fight line and changes nothing; out of a
// fight each still asks.
func TestPromptFight_QuestionsAreRefusedInAFight(t *testing.T) {
	t.Run("password", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		t.Cleanup(user.ClearPrompt)
		fight(t, user)
		saidIn(user)
		handled, err := Password("", user, room, 0)
		require.True(t, handled)
		require.NoError(t, err)
		require.Nil(t, user.GetPrompt())
		require.Contains(t, saidIn(user), fightLine)
	})
	t.Run("picklock", func(t *testing.T) {
		u, room, _, seq := picklockFixture(t)
		fight(t, u)
		saidIn(u)
		_, _ = Picklock("chest", u, room, 0)
		require.Nil(t, u.GetPrompt())
		out := saidIn(u)
		require.Contains(t, out, fightLine)
		// The lock is drawn only when the question opens (isNew,
		// picklock.go:178-180); the subtest below proves this text can be
		// found, so this check can fail.
		require.NotContains(t, out, lockDrawing(seq, u.UserId), "no lock was drawn")
	})
	t.Run("guild disband", func(t *testing.T) {
		t.Cleanup(guilds.SetDataDirForTest(t.TempDir()))
		leader := users.NewTestUser(811, "leader", "Leader", 0)
		confirmUsers(t, leader)
		_, err := guilds.Create("TQ", "Test Quorum", leader.UserId, leader.Character.Name)
		require.NoError(t, err)
		t.Cleanup(func() { guilds.Delete("TQ") })
		fight(t, leader)
		saidIn(leader)
		_, _ = Guild("disband", leader, &rooms.Room{}, 0)
		require.Nil(t, leader.GetPrompt())
		require.Contains(t, saidIn(leader), fightLine)
		_, still := guilds.Get("TQ")
		require.True(t, still, "the guild stands")
	})
	t.Run("out of a fight each still asks", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		t.Cleanup(user.ClearPrompt)
		_, _ = Password("", user, room, 0)
		require.NotNil(t, user.GetPrompt())
		u, lockRoom, _, seq := picklockFixture(t)
		saidIn(u)
		_, _ = Picklock("chest", u, lockRoom, 0)
		require.NotNil(t, u.GetPrompt())
		require.Contains(t, saidIn(u), lockDrawing(seq, u.UserId), "premise: the lock drawing is found as sent")
	})
}

// Plan 3c O1, K26: a question open when a fight starts is dropped with the
// break-off line, and the next typed line is not its answer: the command
// that asked never runs again.
func TestPromptFight_AFightDropsTheQuestionAndItsAnswerNeverRuns(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(user.ClearPrompt)
	_, _ = Password("", user, room, 0)
	require.NotNil(t, user.GetPrompt(), "premise: the password question is open (modal)")
	user.Character.WireBusyObservers() // the test user has no busy wiring
	saidIn(user)
	fight(t, user)
	require.Nil(t, user.GetPrompt(), "the fight drops the question")
	require.Contains(t, saidIn(user), "You break off as the fight begins.")
	next, had := user.RoutePromptInput("hunter2", true)
	require.False(t, had, "no question to answer")
	require.Equal(t, "hunter2", next, "the line runs as itself, never as password's answer")
}
