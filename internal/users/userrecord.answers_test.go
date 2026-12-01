package users

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/stretchr/testify/require"
)

// answersUser is menuUser (menu gate open) with paging at 10 rows, and the
// event queue cleared after the test (OpenMenu queues MenuChanged).
func answersUser(t *testing.T) *UserRecord {
	t.Helper()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	u := menuUser()
	u.PageSize = 10
	t.Cleanup(u.ClearPrompt)
	return u
}

// longReply holds a 25-line reply of free text and ends it: page 1 of 3 is
// shown.
func longReply(u *UserRecord) {
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
}

// topicsReply holds a 20-line answer and then a talk list of four lines in
// three keep-together units (the heading with the first topic, then each
// further line; Task 2A's menu.RenderParts) and ends it, as a talk's reply
// arrives. At 10 rows the list fits a page whole, so it starts page 3 of 3
// (pager.Cut: a unit that does not fit the room left starts a new page).
func topicsReply(u *UserRecord) {
	for _, l := range numbered(20) {
		u.HoldReply(l, nil, false)
	}
	u.HoldReply("Talking with Kael\n  1. The Feud\n  2. Leave\nType a number.\n", []int{2, 1, 1}, false)
	u.EndReply()
}

// cardReply is topicsReply with an offer card in place of the list: eight
// lines in two units (C98: heading and body; then Accept, Leave, the blank
// line and the footer), held as a card (Task 2A's events.Message.Card), so the
// stop skips to the choices (decision C71).
func cardReply(u *UserRecord) {
	for _, l := range numbered(20) {
		u.HoldReply(l, nil, false)
	}
	u.HoldReply("The Wolf Hunt\n\nWolves take the north road.\n\n  1. Accept\n  2. Leave\n\nType a number.\n", []int{4, 4}, true)
	u.EndReply()
}

// ownPagesReply holds a list of 15 one-line units and nothing above it,
// taller than a 10-row page, and ends it: the list starts page 1 and pages
// between its units, so page 1 of 2 already shows it. (A list taller than a
// page never sits under an answer: Task 2A's Cut starts it on its own page,
// so with an answer above it page 1 would be the answer's and offer Topics.)
func ownPagesReply(u *UserRecord) {
	var list strings.Builder
	units := make([]int, 15)
	for i := range units {
		fmt.Fprintf(&list, "  %d. Topic %d\n", i+1, i+1)
		units[i] = 1
	}
	u.HoldReply(list.String(), units, false)
	u.EndReply()
}

// deckCardMenu is the card plan 3f's conversation.cardMenu builds (C100):
// NoEnter, 1 Accept, 2 Topics marked as the back slot, 3 the menu's own
// Leave.
func deckCardMenu() menu.Menu {
	card := menu.Confirm("The Wolf Hunt", "Accept", "Topics")
	card.NoEnter = true
	card.Leave = "Leave"
	card.Entries[1].Back = true
	return card
}

// Nothing open: no owner, no choices.
func TestAnswerOwner_NoneWhenNothingWaits(t *testing.T) {
	u := answersUser(t)
	require.Nil(t, u.AnswerOwner())
	require.Equal(t, ChoiceNone, u.AnswerKind())
	require.Equal(t, ChoiceView{}, u.ChoiceView())
}

// C6: the open game menu owns; its choices are its numbered entries in
// number order (Leave last, empty Id), worded as the text words them
// (C100); a re-shown
// list is a new owner (E15).
func TestChoiceView_ATalkListAndACard(t *testing.T) {
	u := answersUser(t)
	list := menu.Menu{Heading: "Talking with Kael", Leave: "Leave", Entries: []menu.Entry{
		{Id: "feud", Marker: menu.MarkerQuest, Label: "The Feud at the Well"},
		{Id: "carve", Label: "What do you carve?", Dim: true},
	}}
	_, ok := u.OpenMenu(list, menu.Session{})
	require.True(t, ok)
	v := u.ChoiceView()
	require.Equal(t, ChoiceDialogue, v.Kind)
	require.True(t, v.Owner == u.AnswerOwner())
	require.Equal(t, []Choice{
		{Number: 1, Line: "1", Id: "feud", Label: "The Feud at the Well", Marker: menu.MarkerQuest},
		{Number: 2, Line: "2", Id: "carve", Label: "What do you carve?", Dim: true},
		{Number: 3, Line: "3", Label: "Leave", Leave: true},
	}, v.Choices)

	first := v.Owner
	_, ok = u.OpenMenu(list, menu.Session{})
	require.True(t, ok)
	require.True(t, u.AnswerOwner() != first, "the list shown again is a new owner")

	_, ok = u.OpenMenu(deckCardMenu(), menu.Session{})
	require.True(t, ok)
	require.Equal(t, []Choice{
		{Number: 1, Line: "1", Id: "yes", Label: "Accept"},
		{Number: 2, Line: "2", Id: "no", Label: "Topics", Back: true},
		{Number: 3, Line: "3", Label: "Leave", Leave: true},
	}, u.ChoiceView().Choices)
}

// C7: each choice's Line is what typing would send, so through menu.Resolve
// it picks the entry the choice shows, and the Leave choice leaves; for a
// talk list, a card (Accept, Topics, Leave), and a builder menu whose Leave
// also answers "0".
func TestChoiceView_EachLineResolvesToItsEntry(t *testing.T) {
	builder := menu.Menu{Heading: "Edit what?", Leave: "Quit", LeaveAliases: []string{"0"}, Entries: []menu.Entry{
		{Id: "title", Label: "Title"}, {Id: "desc", Label: "Description"},
	}}
	talk := menu.Menu{Heading: "Talking with Kael", Leave: "Leave", Entries: []menu.Entry{{Id: "feud", Label: "The Feud"}}}
	for name, m := range map[string]menu.Menu{"talk": talk, "card": deckCardMenu(), "builder": builder} {
		t.Run(name, func(t *testing.T) {
			u := answersUser(t)
			_, ok := u.OpenMenu(m, menu.Session{})
			require.True(t, ok)
			choices := u.ChoiceView().Choices
			require.NotEmpty(t, choices)
			for _, c := range choices {
				r := menu.Resolve(m, c.Line)
				if c.Leave {
					require.Equal(t, menu.Leave, r.Kind, "%+v", c)
					continue
				}
				require.Equal(t, menu.Chosen, r.Kind, "%+v", c)
				require.Equal(t, c.Id, r.Entry.Id, "%+v", c)
			}
		})
	}
}

// P29: a menu question's owner is its menu, and every AskMenu (a handler
// re-run, E22) makes a new one; when the first question is answered and a
// second asked, the second's menu owns.
func TestChoiceView_APromptMenuQuestionIsOwnedByItsMenu(t *testing.T) {
	u := answersUser(t)
	p, _ := u.StartPrompt("zzpick", "")
	q1 := p.AskMenu(menu.Confirm("Pick the lock?", "Yes", "No"))
	v := u.ChoiceView()
	require.Equal(t, ChoicePromptMenu, v.Kind)
	require.Same(t, q1.Menu, v.Owner.(*menu.Menu))
	require.Equal(t, []Choice{{Number: 1, Line: "1", Id: "yes", Label: "Yes"}, {Number: 2, Line: "2", Id: "no", Label: "No"}}, v.Choices)

	p.AskMenu(menu.Confirm("Pick the lock?", "Yes", "No"))
	require.True(t, u.AnswerOwner() != v.Owner, "the same question asked again is a new owner (P29)")

	q1.Answer("1")
	q2 := p.AskMenu(menu.Confirm("Are you sure?", "Yes", "No"))
	require.Same(t, q2.Menu, u.AnswerOwner().(*menu.Menu), "the second question owns now")
}

// C13: a free-text question owns by the question itself, which Ask returns
// again for the same text, and offers no choices.
func TestChoiceView_AFreeTextQuestion(t *testing.T) {
	u := answersUser(t)
	p, _ := u.StartPrompt("mail", "Bob")
	q := p.Ask("Subject?", nil)
	v := u.ChoiceView()
	require.Equal(t, ChoicePromptText, v.Kind)
	require.Same(t, q, v.Owner.(*prompt.Question))
	require.Empty(t, v.Choices)
	p.Ask("Subject?", nil)
	require.Same(t, q, u.AnswerOwner().(*prompt.Question))
}

// C6, C14, section 8: each page shown is a new stop, so a double tap of
// Next pages once. Next's line is Enter and Stop's is the pager's q. A
// reply with no list offers Stop. A line's InputDone that holds nothing
// (EndReply with nothing held, as after Enter at a stop) keeps the stop.
func TestPageStop_ANewOwnerForEveryPageShown(t *testing.T) {
	u := answersUser(t)
	longReply(u)
	v := u.ChoiceView()
	require.Equal(t, ChoicePages, v.Kind)
	s1 := u.PageStopView()
	require.Equal(t, &PageStop{Page: 1, Of: 3}, s1)
	require.True(t, v.Owner == any(s1))
	require.Equal(t, 1, v.Page)
	require.Equal(t, 3, v.Of)
	require.Equal(t, []Choice{{Id: "next", Label: "Next"}, {Id: "stop", Line: "q", Label: "Stop"}}, v.Choices)

	_, consumed := u.RoutePagerInput(v.Choices[0].Line)
	require.True(t, consumed, "Next's line is Enter")
	s2 := u.PageStopView()
	require.Equal(t, &PageStop{Page: 2, Of: 3}, s2)
	require.True(t, s1 != s2, "a new stop for page 2")
	require.Equal(t, pager.StopLine(s2.Page, s2.Of, s2.SkipTo), u.pagerStopLine(), "the stop the text shows")
	require.Equal(t, ``, u.EndReply(), "premise: the line that paged held nothing")
	require.True(t, u.PageStopView() == s2, "a reply that held nothing keeps the stop")

	_, consumed = u.RoutePagerInput(u.ChoiceView().Choices[1].Line)
	require.True(t, consumed, "Stop's line is the pager's q")
	require.Nil(t, u.PageStopView())
	require.Nil(t, u.AnswerOwner())
}

// Ruling 4 (option A): while a talk's list lies on a later page the stop
// offers Topics, whose line is the pager's q, which skips to the list's
// page (Task 2A). The text's stop line names the topics too (C71). Page 2
// still has the list ahead on page 3.
func TestPageStop_BeforeTheTopicsOffersTopics(t *testing.T) {
	u := answersUser(t)
	topicsReply(u)
	s1 := u.PageStopView()
	require.Equal(t, &PageStop{Page: 1, Of: 3, SkipTo: pager.SkipTopics}, s1)
	require.Equal(t, pager.StopLine(1, 3, pager.SkipTopics), u.pagerStopLine(), "the text's stop offers the topics too")
	v := u.ChoiceView()
	require.Equal(t, []Choice{{Id: "next", Label: "Next"}, {Id: "topics", Line: "q", Label: "Topics"}}, v.Choices)

	u.RoutePagerInput(v.Choices[0].Line)
	require.Equal(t, &PageStop{Page: 2, Of: 3, SkipTo: pager.SkipTopics}, u.PageStopView(), "the list still lies ahead on page 3")

	topicsReply(u)
	out, consumed := u.RoutePagerInput(u.ChoiceView().Choices[1].Line)
	require.True(t, consumed, "Topics' line is the pager's q")
	require.Contains(t, out, "Talking with Kael", "q skips to the list's page")
	require.NotContains(t, out, "line 11\n", "and over the answer's page 2")
	require.Nil(t, u.PageStopView(), "the list's page was the last")
}

// C101 (owner 2026-12-01: "The buttons should match the text"): a page
// stop's button words and the telnet stop line come from the pager's one
// table. For every skip target, each choice's Label is that table's word
// and appears in the stop line after its key: Next after Enter, and Stop,
// Topics or Choose after q.
func TestPageChoices_WordsAreTheStopLinesWords(t *testing.T) {
	for _, skip := range []string{"", pager.SkipTopics, pager.SkipChoices} {
		enter, q := pager.StopWords(skip)
		choices := pageChoices(skip)
		require.Len(t, choices, 2)
		require.Equal(t, enter, choices[0].Label, "%q: Next is the table's word", skip)
		require.Equal(t, q, choices[1].Label, "%q: the q button is the table's word", skip)
		line := pager.StopLine(1, 3, skip)
		require.Contains(t, line, "Enter "+choices[0].Label+",", "%q: %q", skip, line)
		require.Contains(t, line, "q "+choices[1].Label+" ", "%q: %q", skip, line)
	}
}

// C71, C99, C101: before a card the stop offers Choose, the same q, and the
// text's stop line says "q Choose".
func TestPageStop_BeforeACardOffersChoose(t *testing.T) {
	u := answersUser(t)
	cardReply(u)
	require.Equal(t, &PageStop{Page: 1, Of: 3, SkipTo: pager.SkipChoices}, u.PageStopView())
	require.Equal(t, pager.StopLine(1, 3, pager.SkipChoices), u.pagerStopLine())
	require.Equal(t, []Choice{{Id: "next", Label: "Next"}, {Id: "choices", Line: "q", Label: "Choose"}}, u.ChoiceView().Choices)
	out, consumed := u.RoutePagerInput(u.ChoiceView().Choices[1].Line)
	require.True(t, consumed)
	require.Contains(t, out, "Accept", "q skips to the card")
}

// C42, C72: inside the list's own pages nothing lies ahead to skip to, so
// the stop offers Stop, as q there drops the rest. With an answer above it
// the same list starts its own page: page 1 is the answer's and offers
// Topics, and once q has skipped to the list, its own page offers Stop.
func TestPageStop_InsideTheListsOwnPagesOffersStop(t *testing.T) {
	u := answersUser(t)
	ownPagesReply(u)
	require.Equal(t, &PageStop{Page: 1, Of: 2}, u.PageStopView(), "premise: page 1 already shows the list")
	require.Equal(t, `stop`, u.ChoiceView().Choices[1].Id)

	for _, l := range numbered(5) {
		u.HoldReply(l, nil, false)
	}
	ownPagesReply(u) // the 5 answer lines, then the list, as one reply
	require.Equal(t, &PageStop{Page: 1, Of: 3, SkipTo: pager.SkipTopics}, u.PageStopView(), "the answer's page; the list starts page 2")
	_, consumed := u.RoutePagerInput(u.ChoiceView().Choices[1].Line)
	require.True(t, consumed)
	require.Equal(t, &PageStop{Page: 2, Of: 3}, u.PageStopView(), "the list's own page offers Stop")
	require.Equal(t, `stop`, u.ChoiceView().Choices[1].Id)
}

// The last page and a flush end the stop.
func TestPageStop_GoneAfterTheLastPageAndAFlush(t *testing.T) {
	u := answersUser(t)
	longReply(u)
	u.RoutePagerInput("")
	u.RoutePagerInput("")
	require.Nil(t, u.PageStopView(), "page 3 of 3 shown: nothing waits")

	longReply(u)
	inCombat(t, u)
	u.FlushPagesInCombat()
	require.Nil(t, u.PageStopView())
}

// The owner follows processInput's order (E26, E31): a question beats the
// pages (the pager consumes nothing while one is open), the pages beat the
// open game menu (the pager reads a typed line first).
func TestAnswerOwner_FollowsProcessInputsOrder(t *testing.T) {
	u := answersUser(t)
	_, ok := u.OpenMenu(testMenu(), menu.Session{})
	require.True(t, ok)
	longReply(u)
	require.Equal(t, ChoicePages, u.AnswerKind(), "the pager reads a typed line before the menu")
	u.RoutePagerInput("q")
	require.Equal(t, ChoiceDialogue, u.AnswerKind(), "the menu once the pages are gone")

	longReply(u)
	openQuestion(t, u)
	require.Equal(t, ChoicePromptText, u.AnswerKind(), "a question takes the typed line")
	require.Nil(t, u.PageStopView(), "no stop while a question is open")
	require.True(t, u.PagesWaiting(), "the pages still wait behind it")
	u.ClearPrompt()
	require.Equal(t, ChoicePages, u.AnswerKind())
}

// C8: CommandAnswer queues the press's line as CommandFlagged does, carrying
// its owner; every other queued line carries none.
func TestCommandAnswer_QueuesTheLineWithItsOwner(t *testing.T) {
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	u := NewTestUser(1, "alice", "Aliceia", 0)
	owner := &PageStop{Page: 1, Of: 2}
	require.True(t, u.CommandAnswer("2", events.CmdTyped|events.CmdButton, owner))
	got := events.DrainQueuedByTypeForTest(`Input`)
	require.Len(t, got, 1)
	in := got[0].(events.Input)
	require.Equal(t, "2", in.InputText)
	require.Equal(t, events.CmdTyped|events.CmdButton, in.Flags)
	require.True(t, in.Owner == any(owner))

	require.True(t, u.CommandFlagged("look", events.CmdTyped))
	got = events.DrainQueuedByTypeForTest(`Input`)
	require.Len(t, got, 1)
	require.Nil(t, got[0].(events.Input).Owner)
}
