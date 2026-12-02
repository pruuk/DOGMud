package usercommands

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/templates"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Guard 1 of the touch arc for the choice states (spec section 11; plan 3f
// Task 7): a talk list of 14 topics, a card, a two-question prompt, a page
// stop, and a talk's answer paging before its list (owner ruling 4). Every
// choice resolves against the object that issued it, and its line is
// answered by the rule typing meets; a choice issued for an earlier menu,
// question or page is refused. A fight closes the talk, and the deck follows
// it (owner ruling 3).

// topicsYAML is the Skeleton's dialogue with n info topics, "Topic number 1"
// on, keyed t1 on, in file order, the talk list's order for info topics
// (E9).
func topicsYAML(n int) string {
	var b strings.Builder
	b.WriteString("mobid: 1\nzone: TestZone\nopener:\n  text: \"Ask away.\"\ntopics:\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "  - key: t%d\n    kind: info\n    label: \"Topic number %d\"\n    text: \"Answer %d.\"\n", i, i, i)
	}
	return b.String()
}

// longAnswerYAML is the Skeleton's dialogue with one topic whose answer runs
// to several pages at a page size of 10, then two short ones. Info topics
// list in file order (E9), so the long one is 1.
func longAnswerYAML() string {
	return "mobid: 1\nzone: TestZone\nopener:\n  text: \"Ask away.\"\ntopics:\n" +
		"  - key: crypt\n    kind: info\n    label: \"Tell me about the crypt.\"\n    text: \"" +
		strings.Repeat("The crypt runs deep under the old chapel floor. ", 40) + "\"\n" +
		"  - key: bones\n    kind: info\n    label: \"Why do your bones rattle?\"\n    text: \"Old age.\"\n" +
		"  - key: altar\n    kind: info\n    label: \"Where is the key?\"\n    text: \"Under the altar.\"\n"
}

// choiceDeck is user's top on the upright phone, built as the watcher builds
// it, so its choice ids are issued.
func choiceDeck(t *testing.T, user *users.UserRecord, room *rooms.Room) buttons.Top {
	t.Helper()
	return buttons.BuildTop(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
}

// choiceIn is the button top shows in cell.
func choiceIn(t *testing.T, top buttons.Top, cell int) buttons.Button {
	t.Helper()
	for _, b := range top.Top {
		if b.Cell == cell {
			return b
		}
	}
	t.Fatalf("nothing in cell %d of %+v", cell, top)
	return buttons.Button{}
}

// choiceLabelled is the one button top shows labelled label.
func choiceLabelled(t *testing.T, top buttons.Top, label string) buttons.Button {
	t.Helper()
	for _, b := range top.Top {
		if b.Label == label {
			return b
		}
	}
	t.Fatalf("no %q in %+v", label, top)
	return buttons.Button{}
}

// pressChoice is the server's two checks on a choice press (plan 3f C8,
// C9): the id resolves to the line it was issued with, and the object it was
// issued for is still what the player is answering. ok false is the stale
// refusal.
func pressChoice(user *users.UserRecord, id string) (string, bool) {
	owner, line, ok := buttons.ResolveMenu(user.UserId, id)
	if !ok || owner != user.AnswerOwner() {
		return ``, false
	}
	return line, true
}

// routeChoiceLine hands a pressed or typed line to what takes it, in
// world.processInput's order (the pager, the game menu, the prompt
// question, world.go:1081-1133), and names which took it; out is the page
// the pager showed, when it was the pager. processInput is in package main,
// so the guard follows that order here; Task 4 tests processInput's own
// owner check.
func routeChoiceLine(user *users.UserRecord, line string) (who, out string) {
	if page, consumed := user.RoutePagerInput(line); consumed {
		return `pager`, page
	}
	if user.RouteMenuInput(line, true) {
		return `menu`, ``
	}
	if _, had := user.RoutePromptInput(line, true); had {
		return `prompt`, ``
	}
	return `command`, ``
}

// routedBy is routeChoiceLine's who alone.
func routedBy(user *users.UserRecord, line string) string {
	who, _ := routeChoiceLine(user, line)
	return who
}

// talkReply runs line as a typed line inside a talk, as the game handles
// one: the reply window open (events.OpenReply), the line routed, every
// message to the player held in queue order with its keep-together units,
// as hooks.Message_SendMessage holds a reply (Task 2A:
// HoldReply(AnsiParse(text), Units, Card)), then the line's InputDone
// (EndReply). It returns page one, what the player reads first. The real
// hooks.Message_SendMessage cannot be registered here: internal/hooks
// imports usercommands (NewRound_DoCombat_helpers.go), so importing it
// from this package's tests is an import cycle, and this listener copies
// the hook's hold instead.
func talkReply(t *testing.T, user *users.UserRecord, line string) string {
	t.Helper()
	restore := events.SwapListenersForTest()
	defer restore()
	events.RegisterListener(events.Message{}, func(e events.Event) events.ListenerReturn {
		if m, ok := e.(events.Message); ok && m.UserId == user.UserId && m.Reply {
			user.HoldReply(templates.AnsiParse(m.Text), m.Units, m.Card)
		}
		return events.Continue
	})
	events.OpenReply(user.UserId)
	require.Equal(t, `menu`, routedBy(user, line), "premise: the talk takes %q", line)
	events.CloseReply(user.UserId)
	events.ProcessEvents()
	return user.EndReply()
}

// Guard 1: a talk list of 14 topics. Each topic's button, pressed in turn
// (the list is shown again after each, a new object with new ids), lands on
// its own topic and no other; Leave, pinned after them with its word (C41),
// ends the talk without a word (E12).
func TestTouchGuard_ATalkListOf14TopicsLandsEveryPressOnItsTopic(t *testing.T) {
	user, mob, done := fixtureWith(t, topicsYAML(14))
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	require.True(t, user.HasOpenMenu(), "premise: the talk list is open")
	for n := 1; n <= 14; n++ {
		top := choiceDeck(t, user, room)
		require.Equal(t, buttons.StateDialogue, top.State)
		require.Len(t, top.Top, 15, "14 topics and Leave")
		b := choiceIn(t, top, n)
		require.Equal(t, strconv.Itoa(n), b.Label, "a topic shows its number (ruling 1)")
		require.Equal(t, fmt.Sprintf("%d. Topic number %d", n, n), b.Aria)
		line, ok := pressChoice(user, b.Id)
		require.True(t, ok, "topic %d: the press is current", n)
		drained(user.UserId)
		require.Equal(t, `menu`, routedBy(user, line), "topic %d", n)
		require.True(t, user.Character.HasHeard(fmt.Sprintf("1.t%d", n)), "topic %d: the press landed on its topic", n)
		for m := n + 1; m <= 14; m++ {
			require.False(t, user.Character.HasHeard(fmt.Sprintf("1.t%d", m)), "topic %d's press touched topic %d", n, m)
		}
		require.True(t, user.HasOpenMenu(), "the list is shown again")
		_, stale := pressChoice(user, b.Id)
		require.False(t, stale, "topic %d: its id was for the list before", n)
	}
	top := choiceDeck(t, user, room)
	leave := choiceLabelled(t, top, "Leave")
	require.True(t, leave.Pin)
	require.Equal(t, 15, leave.Cell, "pinned after the 14 topics")
	line, ok := pressChoice(user, leave.Id)
	require.True(t, ok)
	require.Equal(t, "15", line)
	drained(user.UserId)
	require.Equal(t, `menu`, routedBy(user, line))
	require.False(t, user.HasOpenMenu())
	out := drained(user.UserId)
	require.NotContains(t, out, "break off", "Leave is no interrupt")
	require.Contains(t, out, "You end your talk with", "a tapped Leave says the talk ended (C102)")
}

// Guard 1: a card. Accept, Topics and Leave each resolve against the card
// and show as words (ruling 1); Accept takes the quest, Topics shows the
// list again, Leave (the card's entry 3, C100) ends the talk with its one
// line (C102) and grants nothing; the
// list's "1", pressed late, never accepts the card (BAR round 3 C3).
func TestTouchGuard_ACardsAcceptTopicsAndLeaveEachResolve(t *testing.T) {
	for _, tc := range []struct {
		press, line string
		after       func(t *testing.T, user *users.UserRecord, room *rooms.Room, out string)
	}{
		{"Accept", "1", func(t *testing.T, user *users.UserRecord, _ *rooms.Room, _ string) {
			require.Contains(t, questTokensFor(user.UserId), "7-start", "Accept takes the quest")
		}},
		{"Topics", "2", func(t *testing.T, user *users.UserRecord, room *rooms.Room, out string) {
			require.True(t, user.HasOpenMenu())
			require.Contains(t, out, "Talking with Skeleton", "the list is shown again")
			require.Equal(t, "1 "+menu.MarkerQuest, choiceIn(t, choiceDeck(t, user, room), 1).Label, "the list's offer, as before")
			require.NotContains(t, questTokensFor(user.UserId), "7-start")
		}},
		{"Leave", "3", func(t *testing.T, user *users.UserRecord, _ *rooms.Room, out string) {
			require.False(t, user.HasOpenMenu(), "the card's Leave ends the talk (C100)")
			require.NotContains(t, out, "break off", "Leave is no interrupt")
			require.Equal(t, 1, strings.Count(out, "You end your talk with Skeleton."), "one line says so (C102): %q", out)
			require.NotContains(t, out, "Talking with", "and without the list")
			require.NotContains(t, questTokensFor(user.UserId), "7-start")
		}},
	} {
		t.Run(tc.press, func(t *testing.T) {
			user, mob, done := offerFixture(t)
			t.Cleanup(done)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			room := mustRoom(t, user)
			conversation.Talk(user, room, mob)
			offer := choiceIn(t, choiceDeck(t, user, room), 1)
			require.Equal(t, "1 "+menu.MarkerQuest, offer.Label, "premise: the offer is first, marked")
			line, ok := pressChoice(user, offer.Id)
			require.True(t, ok)
			require.Equal(t, `menu`, routedBy(user, line))
			// The late press is checked before the deck is rebuilt: the
			// list's id is still held then, so only the owner check (the card
			// is open now, not the list) can refuse it. Building the card's
			// deck re-issues the ids, after which the id would fail as unknown.
			_, _, held := buttons.ResolveMenu(user.UserId, offer.Id)
			require.True(t, held, "premise: the list's 1 is still held")
			_, late := pressChoice(user, offer.Id)
			require.False(t, late, "the list's 1 never answers the card")
			card := choiceDeck(t, user, room)
			require.Equal(t, buttons.KindBack, choiceIn(t, card, 0).Kind, "premise: the card, Topics in the back slot")

			b := choiceLabelled(t, card, tc.press)
			line, ok = pressChoice(user, b.Id)
			require.True(t, ok, "%s resolves against the card", tc.press)
			require.Equal(t, tc.line, line)
			drained(user.UserId)
			require.Equal(t, `menu`, routedBy(user, line))
			tc.after(t, user, room, drained(user.UserId))
		})
	}
}

// Guard 1: a two-question prompt. A question-1 choice answers question 1;
// once the handler has asked question 2, a question-1 press is refused, both
// while it is still held (queued before the deck changed) and after the
// deck was rebuilt. Each answer shows its number, its words in the aria
// (ruling 1, C29).
func TestTouchGuard_ATwoQuestionPromptRefusesAQuestionOnePressAtQuestionTwo(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	p, ok := user.StartPrompt(`touchchoice`, ``)
	require.True(t, ok)
	t.Cleanup(user.ClearPrompt)
	hand := menu.Menu{Heading: "Which hand?", Entries: []menu.Entry{{Id: "left", Label: "Left"}, {Id: "right", Label: "Right"}}}
	finger := menu.Menu{Heading: "Which finger?", Entries: []menu.Entry{
		{Id: "thumb", Label: "Thumb"}, {Id: "index", Label: "Index"}, {Id: "ring", Label: "Ring"}}}
	first := p.AskMenu(hand)

	q1 := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePrompt, q1.State)
	left, right := choiceIn(t, q1, 1), choiceIn(t, q1, 2)
	require.Equal(t, []string{"1", "2"}, []string{left.Label, right.Label}, "a prompt's answers show numbers (ruling 1)")
	require.Equal(t, []string{"1. Left", "2. Right"}, []string{left.Aria, right.Aria}, "and say their words")
	line, ok := pressChoice(user, right.Id)
	require.True(t, ok)
	require.Equal(t, `prompt`, routedBy(user, line))
	require.Equal(t, "right", first.Response)

	// The handler runs again (E22): question 1 again (a new menu, P29),
	// then question 2.
	p.AskMenu(hand)
	p.AskMenu(finger)
	_, ok = pressChoice(user, left.Id)
	require.False(t, ok, "a question-1 press still held is refused at question 2")
	q2 := choiceDeck(t, user, room)
	_, ok = pressChoice(user, left.Id)
	require.False(t, ok, "and after the deck was rebuilt")
	thumb := choiceIn(t, q2, 1)
	require.Equal(t, [2]string{"1", "1. Thumb"}, [2]string{thumb.Label, thumb.Aria})
	line, ok = pressChoice(user, thumb.Id)
	require.True(t, ok)
	require.Equal(t, `prompt`, routedBy(user, line))
	require.Equal(t, "thumb", p.Questions[1].Response)
}

// holdLongReply holds 25 numbered lines as one reply with no list in it and
// ends it, as a line's InputDone does; at a page size of 10 that is three
// pages.
func holdLongReply(t *testing.T, user *users.UserRecord) {
	t.Helper()
	for i := 1; i <= 25; i++ {
		user.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	user.EndReply()
	require.True(t, user.PagesWaiting(), "premise: the reply pages")
}

// Guard 1: a page stop (#976). A reply with no list shows Next and Stop.
// Next pages once: a second tap of the same Next is stale, its page gone; a
// Next issued for one reply never pages a newer one; Stop drops the rest.
func TestTouchGuard_AStaleNextNeverPagesALaterReply(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	size := user.PageSize
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = size; user.RoutePagerInput(`q`) })
	holdLongReply(t, user)

	top := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePages, top.State)
	require.Equal(t, "Page 1 of 3", top.Note)
	require.Equal(t, "Stop", choiceIn(t, top, 2).Label, "no list in the reply: Stop, never Topics")
	next := choiceIn(t, top, 1)
	line, ok := pressChoice(user, next.Id)
	require.True(t, ok)
	require.Equal(t, ``, line, "Next is Enter")
	require.Equal(t, `pager`, routedBy(user, line))
	_, ok = pressChoice(user, next.Id)
	require.False(t, ok, "a double tap pages once: the second Next's page has gone")

	second := choiceIn(t, choiceDeck(t, user, room), 1)
	holdLongReply(t, user) // a newer reply replaces the pages
	_, ok = pressChoice(user, second.Id)
	require.False(t, ok, "a Next issued for the first reply never pages the second")

	again := choiceDeck(t, user, room)
	require.Equal(t, "Page 1 of 3", again.Note)
	line, ok = pressChoice(user, choiceLabelled(t, again, "Stop").Id)
	require.True(t, ok)
	require.Equal(t, `q`, line)
	require.Equal(t, `pager`, routedBy(user, line))
	require.False(t, user.PagesWaiting())
}

// Guard 1, owner ruling 4 (option A): a talk's answer that pages shows Next
// and Topics, an ordinary choice whose line is the pager's q. Topics shows
// the page that holds the list, whole from its heading to its footer, and
// the talk's own choices follow; the page's Next is stale then. Enter on the
// list answers nothing and keeps the talk open (ruling 5).
func TestTouchGuard_ATalkAnswerPagesWithNextAndTopics(t *testing.T) {
	user, mob, done := fixtureWith(t, longAnswerYAML())
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	size := user.PageSize
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = size })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	events.DrainAllQueuedEventsForTest()

	first := talkReply(t, user, "1")
	require.True(t, user.PagesWaiting(), "premise: the answer pages")
	require.NotContains(t, first, "Talking with", "page one is the answer; the list waits, whole")
	top := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePages, top.State)
	require.Regexp(t, `^Page 1 of [2-9]$`, top.Note)
	require.Len(t, top.Top, 2)
	next, topics := choiceIn(t, top, 1), choiceIn(t, top, 2)
	require.Equal(t, [2]string{"Next", "Next page"}, [2]string{next.Label, next.Aria})
	require.Equal(t, [2]string{"Topics", "Skip to the topics"}, [2]string{topics.Label, topics.Aria})
	require.Equal(t, buttons.KindCommand, topics.Kind, "an ordinary choice, never the back slot")
	require.False(t, topics.Pin)

	line, ok := pressChoice(user, topics.Id)
	require.True(t, ok)
	require.Equal(t, `q`, line, "Topics is the pager's q")
	who, out := routeChoiceLine(user, line)
	require.Equal(t, `pager`, who)
	require.Contains(t, out, "Talking with Skeleton", "Topics shows the list")
	require.Contains(t, out, "Where is the key?")
	require.Contains(t, out, "Type a number.", "whole: the footer travels with the last entry (C46)")
	require.False(t, user.PagesWaiting(), "the list's page was the last")
	require.True(t, user.HasOpenMenu(), "the talk is still open")
	list := choiceDeck(t, user, room)
	require.Equal(t, buttons.StateDialogue, list.State, "the talk's choices follow")
	require.True(t, choiceLabelled(t, list, "Leave").Pin)
	_, stale := pressChoice(user, next.Id)
	require.False(t, stale, "the page's Next is stale once the pages are gone")

	drained(user.UserId)
	require.Equal(t, `menu`, routedBy(user, ``), "Enter reaches the talk")
	require.True(t, user.HasOpenMenu(), "Enter never leaves a talk (ruling 5)")
	require.Empty(t, drained(user.UserId), "and sends nothing")
}

// longOfferYAML is the offer fixture's quest (offerFixtureYAML,
// conversation_talk_test.go:50-59) with a pitch long enough to page at a
// page size of 10, so its card waits on a later page.
func longOfferYAML() string {
	return "mobid: 1\nzone: TestZone\ntopics:\n" +
		"  - key: hunt\n    kind: offer\n    quest: 7\n    label: \"The Wolf Hunt\"\n" +
		"    playerLine: \"Do you want the wolves dealt with?\"\n    text: \"" +
		strings.Repeat("The wolves come down from the ridge at dusk and take a lamb each night. ", 30) + "\"\n" +
		"    questExcluded: [7-start, 7-end]\n    grantsQuest: 7-start\n"
}

// Guard 1, C71 and C99 with owner ruling 4: an offer whose pitch pages
// shows Next and Choose, the pager's q said as "Skip to the choices".
// Choose lands on the page showing the card's Accept (C86), and the card's
// own choices follow: Accept and Leave both reachable, Topics in the back
// slot.
func TestTouchGuard_AnOfferPitchPagesWithNextAndChoose(t *testing.T) {
	user, mob, done := fixtureWith(t, longOfferYAML())
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	size := user.PageSize
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = size })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	events.DrainAllQueuedEventsForTest()

	first := talkReply(t, user, "1")
	require.True(t, user.PagesWaiting(), "premise: the pitch pages")
	require.NotContains(t, first, "Accept", "page one is the pitch; the card waits")
	top := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePages, top.State)
	require.Len(t, top.Top, 2)
	choices := choiceIn(t, top, 2)
	require.Equal(t, [2]string{"Choose", "Skip to the choices"}, [2]string{choices.Label, choices.Aria})

	line, ok := pressChoice(user, choices.Id)
	require.True(t, ok)
	require.Equal(t, `q`, line, "Choose is the pager's q")
	who, out := routeChoiceLine(user, line)
	require.Equal(t, `pager`, who)
	require.Contains(t, out, "Accept", "Choose lands on the page showing Accept (C86)")
	require.Contains(t, out, "Leave")
	require.False(t, user.PagesWaiting(), "the card's page was the last")

	card := choiceDeck(t, user, room)
	require.Equal(t, buttons.StateDialogue, card.State, "the card's choices follow")
	require.Equal(t, buttons.KindBack, choiceIn(t, card, 0).Kind, "Topics in the back slot")
	require.True(t, choiceLabelled(t, card, "Leave").Pin, "Leave reachable")
	accept := choiceLabelled(t, card, "Accept")
	line, ok = pressChoice(user, accept.Id)
	require.True(t, ok, "Accept reachable")
	drained(user.UserId)
	require.Equal(t, `menu`, routedBy(user, line))
	require.Contains(t, questTokensFor(user.UserId), "7-start", "Accept takes the quest")
}

// sidewaysPhone puts user on a web client 59 columns wide and 9 rows high,
// following the screen: the sideways phone, whose pages are 7 rows (Task
// 2A, C44: 9 less the stop line and the prompt).
func sidewaysPhone(t *testing.T, user *users.UserRecord) {
	t.Helper()
	id := user.ConnectionId()
	connections.RegisterTestWebsocketConnection(id)
	t.Cleanup(func() { connections.UnregisterTestConnection(id) })
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 59
		cs.Display.ScreenHeight = 9
	})
	size := user.PageSize
	user.PageSize = 0
	t.Cleanup(func() { user.PageSize = size })
	require.Equal(t, 7, user.PageRows(), "premise: 7-row pages sideways")
}

// Guard 1, C98 with C86, sideways: a card with a two-line body is taller
// than a 7-row page, so it pages between its two units (heading and body,
// then every entry with the footer) and Accept and Leave never split.
// Choose skips to the page showing Accept, which shows Leave too; that page
// is the last, and the deck then shows the card's own choices (Topics,
// Accept, Leave), not Next and Stop.
func TestTouchGuard_ASidewaysCardKeepsAcceptAndLeaveOnOnePage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sidewaysPhone(t, user)

	// The card conversation.cardMenu builds (C100), with a two-line body.
	card := menu.Confirm("The Wolf Hunt", "Accept", "Topics")
	card.NoEnter = true
	card.Leave = "Leave"
	card.Body = []string{"Wolves take a lamb each night.", "Bring three pelts to the gate."}
	card.Entries[1].Back = true
	_, opened := user.OpenMenu(card, menu.Session{})
	require.True(t, opened, "premise: the card is open")
	t.Cleanup(func() { user.CloseMenu(menu.CloseLeft) })
	events.DrainAllQueuedEventsForTest()

	// The reply as the game holds it: the pitch, then the card's text with
	// its units and the card flag (Task 2A's sendMenuText).
	text, units := menu.RenderParts(card, user.WrapWidth())
	require.Len(t, units, 2, "premise: a card is two units (C98)")
	require.Greater(t, units[0]+units[1], 7, "premise: taller than a 7-row page")
	require.LessOrEqual(t, units[1], 7, "premise: the entries and footer fit one page")
	for i := 1; i <= 12; i++ {
		user.HoldReply(fmt.Sprintf("The pitch, line %d.\n", i), nil, false)
	}
	// Held as the hook holds it, tags translated, so rows are counted as
	// the player sees them (pager.Rows strips escape sequences, not tags).
	user.HoldReply(templates.AnsiParse(text), units, true)
	user.EndReply()
	require.True(t, user.PagesWaiting(), "premise: the reply pages")

	top := choiceDeck(t, user, room)
	require.Equal(t, buttons.StatePages, top.State)
	choices := choiceIn(t, top, 2)
	require.Equal(t, "Choose", choices.Label, "a card lies ahead")
	line, ok := pressChoice(user, choices.Id)
	require.True(t, ok)
	who, out := routeChoiceLine(user, line)
	require.Equal(t, `pager`, who)
	require.Contains(t, out, "Accept", "Choose lands on the page showing Accept (C86)")
	require.Contains(t, out, "Leave", "and Leave on the same page (C98)")
	require.Contains(t, out, "Type a number.", "the footer travels with the entries")
	require.False(t, user.PagesWaiting(), "the entries' page was the last")

	deck := choiceDeck(t, user, room)
	require.Equal(t, buttons.StateDialogue, deck.State, "the card's choices, not Next and Stop")
	cells := map[int]string{}
	for _, b := range deck.Top {
		cells[b.Cell] = b.Label
	}
	require.Equal(t, map[int]string{0: "Topics", 1: "Accept", 2: "Leave"}, cells)
}

// Guard 1, owner ruling 4: Next pages the answer, Topics stays on offer on
// every page before the list's, no page but the last carries any of the
// list, and the last carries all of it.
func TestTouchGuard_NextPagesTheAnswerAndTheListNeverSplits(t *testing.T) {
	user, mob, done := fixtureWith(t, longAnswerYAML())
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	size := user.PageSize
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = size })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	events.DrainAllQueuedEventsForTest()

	pages := []string{talkReply(t, user, "1")}
	for user.PagesWaiting() {
		top := choiceDeck(t, user, room)
		require.Equal(t, "Topics", choiceIn(t, top, 2).Label, "the list still lies ahead at %s", top.Note)
		line, ok := pressChoice(user, choiceIn(t, top, 1).Id)
		require.True(t, ok)
		require.Equal(t, ``, line)
		who, out := routeChoiceLine(user, line)
		require.Equal(t, `pager`, who)
		pages = append(pages, out)
		require.Less(t, len(pages), 10, "the pages end")
	}
	require.GreaterOrEqual(t, len(pages), 2, "premise: the reply paged")
	for i, p := range pages[:len(pages)-1] {
		require.NotContains(t, p, "Talking with", "page %d", i+1)
		require.NotContains(t, p, "Where is the key?", "page %d", i+1)
		require.NotContains(t, p, "Type a number.", "page %d", i+1)
	}
	last := pages[len(pages)-1]
	for _, part := range []string{"Talking with Skeleton", "Tell me about the crypt.", "Where is the key?", "Leave", "Type a number."} {
		require.Contains(t, last, part)
	}
	require.Equal(t, buttons.StateDialogue, choiceDeck(t, user, room).State)
}

// C42, C72: a talk list taller than a page never sits under the answer
// (Task 2A's Cut starts it on its own page) and pages between whole
// entries. Page 1 is the answer's and offers Topics; Topics skips to the
// list's first page (C86). On the list's own pages nothing lies ahead to
// skip to, so the stop offers Stop, never Topics, and no topic button shows
// while the list pages; once the list is fully shown (Next to the end) or
// stopped (Stop drops the rest), the talk's 15 choices show. The player is
// never stuck: Next shows the rest of the list.
func TestTouchGuard_AListTallerThanAPageOffersStopOnItsOwnPages(t *testing.T) {
	for _, end := range []string{"Next", "Stop"} {
		t.Run(end, func(t *testing.T) {
			user, mob, done := fixtureWith(t, topicsYAML(14))
			t.Cleanup(done)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			size := user.PageSize
			user.PageSize = 10
			t.Cleanup(func() { user.PageSize = size })
			room := mustRoom(t, user)
			conversation.Talk(user, room, mob)
			events.DrainAllQueuedEventsForTest()

			first := talkReply(t, user, "1")
			require.True(t, user.PagesWaiting(), "premise: the reply pages")
			require.NotContains(t, first, "Talking with Skeleton", "page 1 is the answer's; the list starts its own page")
			answer := choiceDeck(t, user, room)
			require.Equal(t, buttons.StatePages, answer.State)
			topics := choiceIn(t, answer, 2)
			require.Equal(t, "Topics", topics.Label, "the answer's page offers Topics")
			line, ok := pressChoice(user, topics.Id)
			require.True(t, ok)
			who, out := routeChoiceLine(user, line)
			require.Equal(t, `pager`, who)
			require.Contains(t, out, "Talking with Skeleton", "Topics skips to the list's first page")
			require.True(t, user.PagesWaiting(), "premise: the list is taller than a page")
			for pressed := 0; user.PagesWaiting(); pressed++ {
				require.Less(t, pressed, 10, "the pages end")
				top := choiceDeck(t, user, room)
				require.Equal(t, buttons.StatePages, top.State, "no topic buttons while the list pages")
				require.Len(t, top.Top, 2)
				require.Equal(t, "Stop", choiceIn(t, top, 2).Label, "the list's own page %s offers Stop", top.Note)
				line, ok := pressChoice(user, choiceLabelled(t, top, end).Id)
				require.True(t, ok)
				who, _ := routeChoiceLine(user, line)
				require.Equal(t, `pager`, who)
			}
			list := choiceDeck(t, user, room)
			require.Equal(t, buttons.StateDialogue, list.State, "the topic buttons once the list is shown or stopped")
			require.Len(t, list.Top, 15, "14 topics and Leave")
		})
	}
}

// Owner ruling 3 (2026-11-30): a fight closes the talk on the deck too. The
// fight begins with the talk open; the busy push closes it with its line
// (menuGate via BusyStateChanged, userrecord.menu.go:27-33); the deck's next
// top is the fight's, with no choice id in it; a press of a talk id still
// held is refused as stale.
func TestTouchGuard_AFightClosesTheTalkOnTheDeckToo(t *testing.T) {
	user, mob, done := fixtureWith(t, topicsYAML(3))
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	talk := choiceDeck(t, user, room)
	require.Equal(t, buttons.StateDialogue, talk.State, "premise: the deck is the talk's")
	held := choiceIn(t, talk, 1)
	drained(user.UserId)

	// Every loaded character carries the busy push (Validate wires it);
	// users.NewTestUser builds one without Validate, so wire it here.
	user.Character.WireBusyObservers()
	user.Character.SetAggro(0, mob.InstanceId, characters.DefaultAttack)
	require.True(t, user.Character.IsInCombat(), "premise: the fight began")
	require.False(t, user.HasOpenMenu(), "the fight closes the talk")
	require.Contains(t, drained(user.UserId), "You break off your talk with Skeleton as the fight begins.")

	fight := choiceDeck(t, user, room)
	require.Equal(t, buttons.StateCombat, fight.State, "the deck's next top is the fight's")
	for _, b := range fight.Top {
		_, _, isChoice := buttons.ResolveMenu(user.UserId, b.Id)
		require.False(t, isChoice, "cell %d carries a choice id in a fight", b.Cell)
	}
	_, ok := pressChoice(user, held.Id)
	require.False(t, ok, "a talk button pressed after the fight began is stale")
}

// Guard 6 does not trip on choices (C30): with a talk open the deck is its
// choices, whose lines are answers, never a command with a home.
func TestTouchGuard_ChoicesHaveNoCommandHome(t *testing.T) {
	user, mob, done := fixtureWith(t, topicsYAML(3))
	t.Cleanup(done)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	room := mustRoom(t, user)
	conversation.Talk(user, room, mob)
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, buttons.StateDialogue, ctx.State, "premise")
	require.NotEmpty(t, buttons.BuildTop(ctx).Top, "premise: the choices show")
	require.Empty(t, homeRoots(ctx))
}
