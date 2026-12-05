package main

import (
	"fmt"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// pressUser seeds one player for the press tests and clears the queue around
// them.
func pressUser(t *testing.T, id int) *users.UserRecord {
	t.Helper()
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	u := users.NewTestUser(id, "presser", "Presser", uint64(id)+90000)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{id: u}))
	t.Cleanup(u.ClearPrompt)
	return u
}

// runInputNoWorld runs processInput and reports whether the line got past
// the menu and prompt routing to a command. With no world loaded a command
// panics inside usercommands.TryCommand (no keywords, rooms or logger); that
// panic is caught and reported as true, after the prompt routing has already
// done its work, so the caller's assertions on the prompt still read what
// happened.
//
// It must not hang on the world being unloaded: the boot smoke tests load
// the whole world into this binary's globals (boot_smoke_test.go's
// loadAllDataFiles) and nothing unloads it, after which a command runs
// without panicking. So every registered command is swapped for a probe for
// the length of the call, and a command handler reached counts as well; a
// panic counts only when it came from inside usercommands.TryCommand.
func runInputNoWorld(userId int, line string, flags events.EventFlag) (reachedCommand bool) {
	registry := usercommands.GetCommandRegistry()
	for verb, acc := range registry {
		usercommands.RegisterCommand(verb, func(string, *users.UserRecord, *rooms.Room, events.EventFlag) (bool, error) {
			reachedCommand = true
			return true, nil
		}, acc.AllowedWhenDowned, acc.AllowedInCombat, acc.AdminOnly)
	}
	defer func() {
		for verb, acc := range registry {
			usercommands.RegisterCommand(verb, acc.Func, acc.AllowedWhenDowned, acc.AllowedInCombat, acc.AdminOnly)
		}
	}()
	defer func() {
		if r := recover(); r != nil {
			if !strings.Contains(string(debug.Stack()), "usercommands.TryCommand") {
				panic(r)
			}
			reachedCommand = true
		}
	}()
	(&World{}).processInput(userId, line, flags, 0, nil)
	return reachedCommand
}

// #781, D13: a press queued before a prompt opened (a line typed ahead of it
// opened the prompt) never answers it, whether the question is free text or
// a menu that takes free text (AcceptText). The line is dropped silently and
// its InputDone still fires.
func TestProcessInput_AButtonPressNeverAnswersAPrompt(t *testing.T) {
	for name, ask := range map[string]func(*testing.T, *users.UserRecord){
		"a free-text question": func(t *testing.T, u *users.UserRecord) {
			p, ok := u.StartPrompt("mail", "Bob")
			require.True(t, ok)
			p.Ask("Subject?", nil)
		},
		"an AcceptText menu question": func(t *testing.T, u *users.UserRecord) {
			p, ok := u.StartPrompt("server", "config")
			require.True(t, ok)
			p.AskMenu(menu.Menu{Heading: "Pick one:", Leave: "Quit", AcceptText: true,
				Entries: []menu.Entry{{Id: "a", Label: "Alpha"}}}, "quit")
		},
	} {
		t.Run(name, func(t *testing.T) {
			u := pressUser(t, 984311)
			ask(t, u)

			reachedCommand := runInputNoWorld(u.UserId, "north", events.CmdTyped|events.CmdButton)

			p := u.GetPrompt()
			require.NotNil(t, p, "the prompt is still open")
			q := p.GetNextQuestion()
			require.NotNil(t, q, "the question is still unanswered")
			require.False(t, q.Done)
			require.Empty(t, q.Response)
			require.False(t, reachedCommand, "the press stopped before running as a command")
			require.Empty(t, events.DrainQueuedMessagesForTest(u.UserId), "dropped without a word")
			require.Len(t, events.DrainQueuedByTypeForTest(`InputDone`), 1, "the line is still marked done")
		})
	}
}

// A press dropped because a prompt opened ahead of it frees its place in the
// player's pending inputs: through the queue and the world's handler the
// count returns to zero, the prompt is still unanswered, and nothing is said.
func TestInputQueue_ADroppedPressFreesItsSlot(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Network.MaxPendingInputs = 10
	configs.SetConfigForTest(t, cfg)

	restore := events.SwapListenersForTest()
	t.Cleanup(restore)
	u := pressUser(t, 984314)
	p, ok := u.StartPrompt("mail", "Bob")
	require.True(t, ok)
	q := p.Ask("Subject?", nil)

	w := testWorld()
	events.RegisterListener(events.Input{}, w.HandleInputEvents)

	events.AddToQueue(events.Input{UserId: u.UserId, InputText: "north", ReadyTurn: util.GetTurnCount(),
		Flags: events.CmdTyped | events.CmdFromClient | events.CmdButton})
	require.Equal(t, 1, events.PendingInputs(u.UserId), "the press counts while it waits")

	w.EventLoop()
	require.Equal(t, 0, events.PendingInputs(u.UserId), "the dropped press holds no slot")
	require.Same(t, p, u.GetPrompt(), "the prompt is still open")
	require.False(t, q.Done, "the press did not answer it")
	require.Empty(t, events.DrainQueuedMessagesForTest(u.UserId), "dropped without a word")
}

// The drop's partner: through processInput, the same fixture answers a
// prompt from a typed line from the client, so the checks above can see an
// answer, and the button drop takes only a press (not a typed line, and not
// CmdFromClient, which once shared CmdButton's bit).
func TestProcessInput_ATypedLineStillAnswersAPrompt(t *testing.T) {
	u := pressUser(t, 984312)
	p, ok := u.StartPrompt("mail", "Bob")
	require.True(t, ok)
	q := p.Ask("Subject?", nil)
	// A finished prompt goes on to run its command, which panics here
	// (runInputNoWorld catches it); the answer is recorded before that.
	runInputNoWorld(u.UserId, "north", events.CmdTyped|events.CmdFromClient)
	require.True(t, q.Done, "the typed line answered the prompt")
	require.Equal(t, "north", q.Response)
}

// An AcceptText game menu (not a prompt question) never takes free text:
// RouteMenuInput has no Text case, so an unmatched line closes the menu and
// runs as a command, as typing it would. That is why processInput needs no
// button drop before RouteMenuInput.
func TestRouteMenuInput_AnAcceptTextGameMenuTakesNoFreeText(t *testing.T) {
	u := pressUser(t, 984313)
	chosen := false
	_, ok := u.OpenMenu(menu.Menu{Heading: "Pick one:", AcceptText: true,
		Entries: []menu.Entry{{Id: "a", Label: "Alpha"}}},
		menu.Session{OnChoose: func(menu.Entry) { chosen = true }})
	require.True(t, ok)
	require.False(t, u.RouteMenuInput("north", true), "the line runs as a command")
	require.False(t, chosen)
	require.False(t, u.HasOpenMenu(), "the menu closed")
}

// runPressNoWorld is runInputNoWorld for a touch choice press bound to owner
// (plan 3f, C8).
func runPressNoWorld(userId int, line string, owner any) (reachedCommand bool) {
	defer func() {
		if recover() != nil {
			reachedCommand = true
		}
	}()
	(&World{}).processInput(userId, line, events.CmdTyped|events.CmdFromClient|events.CmdButton, 0, owner)
	return false
}

// Section 6, C8: a press answers only the menu it was issued for. The talk
// list shown again is a new menu (E15), so a press issued for the list as it
// was is refused as stale before any routing: nothing chosen, the line never
// runs as a command, its InputDone still fires. A press for the list now
// open answers it.
func TestProcessInput_AMenuPressAnswersOnlyTheMenuItWasIssuedFor(t *testing.T) {
	u := pressUser(t, 984320)
	var chosen []string
	m := menu.Menu{Heading: "Talking with Kael", Leave: "Leave", Entries: []menu.Entry{{Id: "a", Label: "Alpha"}, {Id: "b", Label: "Beta"}}}
	s := menu.Session{OnChoose: func(e menu.Entry) { chosen = append(chosen, e.Id) }}
	_, ok := u.OpenMenu(m, s)
	require.True(t, ok)
	old := u.AnswerOwner()
	_, ok = u.OpenMenu(m, s)
	require.True(t, ok)
	events.DrainAllQueuedEventsForTest()

	require.False(t, runPressNoWorld(u.UserId, "2", old), "a stale press never runs as a command")
	require.Empty(t, chosen, "and never answers the list now open")
	require.True(t, u.HasOpenMenu())
	require.Len(t, events.DrainQueuedByTypeForTest(`ButtonStale`), 1, "answered as stale")
	require.Len(t, events.DrainQueuedByTypeForTest(`InputDone`), 1, "the line is still marked done")

	runPressNoWorld(u.UserId, "2", u.AnswerOwner())
	require.Equal(t, []string{"b"}, chosen)
	require.Empty(t, events.DrainQueuedByTypeForTest(`ButtonStale`))
}

// R5, C8: a press bound to its question's menu passes the button drop and
// answers it, as the typed number would. (The answered prompt then runs its
// command, which with no world panics or finishes the prompt; either way the
// answer is recorded first, so only the question is asserted.)
func TestProcessInput_APressBoundToItsQuestionAnswersIt(t *testing.T) {
	u := pressUser(t, 984323)
	p, ok := u.StartPrompt("zzanswer", "")
	require.True(t, ok)
	q := p.AskMenu(menu.Confirm("First?", "Yes", "No"))
	runPressNoWorld(u.UserId, "1", u.AnswerOwner())
	require.True(t, q.Done, "a press bound to its question passes the button drop")
	require.Equal(t, "yes", q.Response)
}

// Guard 1's prompt half at the routing (C8): once the handler has asked
// question 2, a press issued for question 1 is refused before any routing,
// and a press issued for question 2 answers it.
func TestProcessInput_AQuestionOnePressIsRefusedAtQuestionTwo(t *testing.T) {
	u := pressUser(t, 984321)
	p, ok := u.StartPrompt("zzanswer", "")
	require.True(t, ok)
	q1 := p.AskMenu(menu.Confirm("First?", "Yes", "No"))
	first := u.AnswerOwner()
	q1.Answer("1") // answered as the typed line would, then the handler asks on
	q2 := p.AskMenu(menu.Confirm("Second?", "Yes", "No"))
	events.DrainAllQueuedEventsForTest()

	require.False(t, runPressNoWorld(u.UserId, "1", first), "a stale press never runs as a command")
	require.False(t, q2.Done, "a question-1 press never answers question 2")
	require.Len(t, events.DrainQueuedByTypeForTest(`ButtonStale`), 1)

	runPressNoWorld(u.UserId, "2", u.AnswerOwner())
	require.True(t, q2.Done)
	require.Equal(t, "no", q2.Response)
}

// Section 8 (#976): a Next press pages once. A second tap of the same Next,
// issued for page 1's stop, is refused while page 2's stop shows; Stop
// bound to the stop showing drops the rest.
func TestProcessInput_AStaleNextNeverPagesALaterPage(t *testing.T) {
	u := pressUser(t, 984322)
	u.PageSize = 10
	for i := range 25 {
		u.HoldReply(fmt.Sprintf("line %d\n", i+1), nil, false)
	}
	u.EndReply()
	s1 := u.PageStopView()
	require.NotNil(t, s1, "premise: page 1 of 3 waits")

	runPressNoWorld(u.UserId, "", s1)
	require.NotNil(t, u.PageStopView(), "Next left a page waiting")
	require.Equal(t, 2, u.PageStopView().Page, "Next showed page 2")

	events.DrainAllQueuedEventsForTest()
	require.False(t, runPressNoWorld(u.UserId, "", s1))
	require.NotNil(t, u.PageStopView(), "the same Next pages once: page 3 still waits")
	require.Equal(t, 2, u.PageStopView().Page, "the same Next pages once")
	require.Len(t, events.DrainQueuedByTypeForTest(`ButtonStale`), 1)

	runPressNoWorld(u.UserId, "q", u.AnswerOwner())
	require.False(t, u.PagesWaiting(), "Stop dropped the rest")
}
