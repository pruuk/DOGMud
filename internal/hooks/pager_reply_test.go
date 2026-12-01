package hooks

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// replyOf sends n marked lines to user 1, as a typed line's reply arrives.
func replyOf(n int) {
	for i := 1; i <= n; i++ {
		Message_SendMessage(events.Message{UserId: 1, Text: fmt.Sprintf("reply %d\n", i), Reply: true})
	}
}

// lf is the screen as written with its telnet line ends (\r\n) read as \n.
func lf(s *screenCapture) string {
	return strings.ReplaceAll(s.bytes(), "\r\n", "\n")
}

func pagerFixture(t *testing.T) (*users.UserRecord, *screenCapture) {
	t.Helper()
	cleanup := seedAllRegistries()
	t.Cleanup(cleanup)
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	connId, screen := captureConnection(t)
	u := users.NewTestUser(1, "alice", "Aliceia", connId)
	u.PageSize = 10
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{1: u}))
	return u, screen
}

func TestPager_ALongReplyShowsPageOneAndTheStopLine(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(25)
	require.Never(t, func() bool { return strings.Contains(lf(screen), "reply 1\n") },
		100*time.Millisecond, 10*time.Millisecond, "nothing of the reply goes out before its end")

	Pager_ReplyEnd(events.InputDone{UserId: 1})
	RedrawPrompt_SendRedraw(events.RedrawPrompt{UserId: 1})
	require.Eventually(t, func() bool {
		s := lf(screen)
		return strings.Contains(s, "reply 10\n") && !strings.Contains(s, "reply 11\n") &&
			strings.Contains(visibleLastLine(s), "Page 1 of 3: Enter Next, q Stop")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
}

func TestPager_AShortReplyIsSentUnchanged(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(3)
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	require.Eventually(t, func() bool {
		return strings.Contains(lf(screen), "reply 1\nreply 2\nreply 3\n")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
	require.NotContains(t, screen.bytes(), "q Stop")
}

func TestPager_AnUnmarkedLineGoesOutDuringAStop(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(25)
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	Message_SendMessage(events.Message{UserId: 1, Text: "A wolf bites you!\n"})
	RedrawPrompt_SendRedraw(events.RedrawPrompt{UserId: 1})
	require.Eventually(t, func() bool {
		s := screen.bytes()
		return strings.Contains(s, "A wolf bites you!") && strings.Contains(visibleLastLine(s), "Page 1 of 3: Enter Next, q Stop")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
}

func TestPager_AFightSendsTheWaitingPagesFirst(t *testing.T) {
	u, screen := pagerFixture(t)
	replyOf(25)
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	u.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, u.Character.CombatPhase.Inner().TransitionTo(combatphase.Engaging, state.TransitionReason{}))
	Message_SendMessage(events.Message{UserId: 1, Text: "A wolf bites you!\n"})
	require.Eventually(t, func() bool {
		s := lf(screen)
		i, j := strings.Index(s, "reply 25\n"), strings.Index(s, "A wolf bites you!")
		return i >= 0 && j > i
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
	require.False(t, u.PagesWaiting())
}

// Enter at a stop opens no reply window (processInput), so another player's
// line arriving in the same pass goes straight out and the line's InputDone
// leaves the remaining pages waiting.
func TestPager_EnterAtAStopKeepsThePagesWhenChatArrives(t *testing.T) {
	u, screen := pagerFixture(t)
	replyOf(25)
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	require.True(t, u.PagesWaiting())

	_, consumed := u.RoutePagerInput("")
	require.True(t, consumed, "Enter at a stop is the pager's")
	events.AddToQueue(events.Message{UserId: 1, Text: "Bob says hi\n"})
	for _, m := range events.DrainQueuedMessageEventsForTest(1) {
		Message_SendMessage(m)
	}
	Pager_ReplyEnd(events.InputDone{UserId: 1})

	require.True(t, u.PagesWaiting(), "the rest of the reply still waits")
	require.Eventually(t, func() bool { return strings.Contains(screen.bytes(), "Bob says hi") },
		time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
}

// Plan 3f option A: Message_SendMessage hands a menu's units to the pager.
// Hunter Delk's 3-entry list (the live run, run-up3.log:576-583, where its
// footer stood alone on page 2) moves whole to page 2, and the stop line
// names the topics.
func TestPager_AMenusUnitsReachThePager(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(8)
	Message_SendMessage(events.Message{UserId: 1, Reply: true, Units: []int{4, 1, 3},
		Text: "Talking with Hunter Delk\n\n  1. [*] How do I rest and cook in the\n         field?\n" +
			"  2.     What happened to your hands?\n  3.     Leave\n\nType a number.\n"})
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	RedrawPrompt_SendRedraw(events.RedrawPrompt{UserId: 1})
	require.Eventually(t, func() bool {
		s := lf(screen)
		return strings.Contains(s, "reply 8\n") && strings.Contains(visibleLastLine(s), "Page 1 of 2: Enter Next, q Topics")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
	require.NotContains(t, lf(screen), "Talking with Hunter Delk", "the list waits, whole, on page 2")
}

// C71, C99, C101: a card's Card flag reaches the pager too: the stop line
// says "q Choose".
func TestPager_ACardsFlagReachesThePager(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(8)
	Message_SendMessage(events.Message{UserId: 1, Reply: true, Units: []int{2, 5}, Card: true,
		Text: "Find Your Footing\n\n  1.     Accept\n  2.     Topics\n  3.     Leave\n\nType a number.\n"})
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	RedrawPrompt_SendRedraw(events.RedrawPrompt{UserId: 1})
	require.Eventually(t, func() bool {
		return strings.Contains(visibleLastLine(lf(screen)), "Page 1 of 2: Enter Next, q Choose")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
}
