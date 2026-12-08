package buttons

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// openFor opens m on u as a game menu and closes it when the test ends.
func openFor(t *testing.T, u *users.UserRecord, m menu.Menu) {
	t.Helper()
	_, opened := u.OpenMenu(m, menu.Session{})
	require.True(t, opened, "premise: the menu opened")
	t.Cleanup(func() { u.CloseMenu(menu.CloseLeft) })
}

// talkList is a talk list as dialogue builds one (E9, E10): an offer, a
// hand-in, a heard topic and a marked one, then Leave.
func talkList() menu.Menu {
	return menu.Menu{Heading: "Talking with the Gate Guard", Leave: "Leave", Entries: []menu.Entry{
		{Id: "hunt", Marker: menu.MarkerQuest, Label: "The Wolf Hunt"},
		{Id: "purse", Marker: menu.MarkerHandIn, Label: "The Lost Purse"},
		{Id: "bones", Label: "Why do your bones rattle?", Dim: true},
		{Id: "secret", Marker: menu.MarkerInfo, Label: "Tell me a secret"},
	}}
}

// deckCard is the offer card plan 3f's conversation.cardMenu builds (C100):
// 1 Accept, 2 Topics marked as the back slot, 3 the menu's own Leave.
func deckCard() menu.Menu {
	card := menu.Confirm("The Wolf Hunt", "Accept", "Topics")
	card.NoEnter = true
	card.Leave = "Leave"
	card.Entries[1].Back = true
	return card
}

// answers is what each button of top answers: its line, from the id, bound
// to what u is answering now (C6, C7).
func answers(t *testing.T, u *users.UserRecord, top Top) map[int]string {
	t.Helper()
	out := map[int]string{}
	for _, b := range top.Top {
		owner, line, ok := ResolveMenu(u.UserId, b.Id)
		require.True(t, ok, "cell %d: the id is held", b.Cell)
		require.True(t, owner == u.AnswerOwner(), "cell %d: bound to what the player is answering", b.Cell)
		out[b.Cell] = line
	}
	return out
}

// Ruling 1, C2, C5: a talk list draws each topic at its list position as
// its number followed by its text's marker (C104), with the words and the
// marker in the aria; a heard topic is dim; Leave is pinned and keeps its word (C41);
// cell 0 is empty; each press is the number typing would send.
func TestChoiceTop_ATalkListNumbersItsTopicsAndPinsLeave(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, talkList())
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateDialogue, top.State)
	require.Empty(t, top.Note)
	cells := cellsOf(top)
	require.Len(t, cells, 5)
	require.NotContains(t, cells, 0, "no back slot on a talk list")
	for cell, want := range map[int][2]string{
		1: {"1 [!]", "1. The Wolf Hunt, a quest offered"},
		2: {"2 [?]", "2. The Lost Purse, a quest to hand in"},
		3: {"3", "3. Why do your bones rattle?"},
		4: {"4 [*]", "4. Tell me a secret, worth asking"},
		5: {"Leave", "5. Leave"},
	} {
		require.Equal(t, want[0], cells[cell].Label, "cell %d", cell)
		require.Equal(t, want[1], cells[cell].Aria, "cell %d", cell)
		require.Equal(t, KindCommand, cells[cell].Kind, "cell %d", cell)
		require.Equal(t, HomeFixed, cells[cell].Home, "cell %d", cell)
	}
	require.True(t, cells[3].Dim, "a heard topic is drawn dim (C5)")
	require.True(t, cells[5].Pin, "Leave keeps one cell (C2)")
	require.False(t, cells[4].Pin)
	require.Equal(t, map[int]string{1: "1", 2: "2", 3: "3", 4: "4", 5: "5"}, answers(t, viewer, top))
}

// Ruling 1: topics short enough to fit the cell still show their numbers;
// only a card shows words. (C4's fit rule, dropped, would have shown
// "Rumours" and "Work" at eight characters a line.)
func TestChoiceTop_ShortTopicsStillShowTheirNumbers(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, menu.Menu{Heading: "Talking with the Gate Guard", Leave: "Leave", Entries: []menu.Entry{
		{Id: "rumours", Label: "Rumours"},
		{Id: "work", Marker: menu.MarkerQuest, Label: "Work"},
	}})
	wide := upright
	wide.CellChars = 8
	cells := cellsOf(BuildTop(ctxFor(viewer, room, wide)))
	require.Equal(t, []string{"1", "2 [!]", "Leave"}, []string{cells[1].Label, cells[2].Label, cells[3].Label})
	require.Equal(t, []string{"1. Rumours", "2. Work, a quest offered", "3. Leave"}, []string{cells[1].Aria, cells[2].Aria, cells[3].Aria})
}

// C104 (owner 2026-12-01, Malia's S21 check: "The numbers and ! are flipped
// in order from the text menu"): a marked choice's button reads as its text
// line does, the number, a space, then the menu's own marker string, the
// constant the text prints. At the deck's real six characters a line
// (upright and sideways alike, touchdeck.js cellCharsFor) a one or two digit
// number with its marker stays whole on one line.
func TestChoiceTop_AMarkerButtonReadsLikeItsTextLine(t *testing.T) {
	entries := []menu.Entry{{Id: "plain", Label: "Rumours"}}
	markers := []string{menu.MarkerQuest, menu.MarkerHandIn, menu.MarkerInfo, menu.MarkerChecked}
	for _, m := range markers {
		entries = append(entries, menu.Entry{Id: "m" + m, Marker: m, Label: "Topic " + m})
	}
	for len(entries) < 11 {
		entries = append(entries, menu.Entry{Id: "f" + strconv.Itoa(len(entries)), Label: "Filler"})
	}
	entries = append(entries, menu.Entry{Id: "twelve", Marker: menu.MarkerQuest, Label: "The twelfth"})
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		t.Run(name, func(t *testing.T) {
			deck.CellChars = NarrowestCellChars
			viewer, room := deckFixture(t, 60)
			openFor(t, viewer, menu.Menu{Heading: "Talking with the Gate Guard", Leave: "Leave", Entries: entries})
			cells := cellsOf(BuildTop(ctxFor(viewer, room, deck)))
			require.Equal(t, "1", cells[1].Label, "an unmarked choice is its number alone")
			for i, m := range markers {
				require.Equal(t, strconv.Itoa(i+2)+" "+m, cells[i+2].Label, "cell %d: the number, a space, the text's marker", i+2)
			}
			require.Equal(t, "12 "+menu.MarkerQuest, cells[12].Label, "a two digit number and its marker fit one line")
			require.Equal(t, "2. Topic [!], a quest offered", cells[2].Aria, "the aria is unchanged (markerArias)")
		})
	}
}

// C100, ruling 1: a card draws Topics (entry 2) in the back slot, Accept
// as a word, and its Leave (entry 3) pinned; each press is the number the
// text shows for it.
func TestChoiceTop_ACardHasTopicsInTheBackSlotAndAPinnedLeave(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, deckCard())
	top := BuildTop(ctxFor(viewer, room, upright))
	cells := cellsOf(top)
	require.Len(t, cells, 3)
	require.Equal(t, Button{Id: cells[0].Id, Cell: 0, Label: "Topics", Aria: "2. Topics", Kind: KindBack, Home: HomeFixed}, cells[0])
	require.Equal(t, Button{Id: cells[1].Id, Cell: 1, Label: "Accept", Aria: "1. Accept", Kind: KindCommand, Home: HomeFixed}, cells[1])
	require.Equal(t, Button{Id: cells[2].Id, Cell: 2, Label: "Leave", Aria: "3. Leave", Kind: KindCommand, Home: HomeFixed, Pin: true}, cells[2])
	require.Equal(t, map[int]string{0: "2", 1: "1", 2: "3"}, answers(t, viewer, top))
}

// C100 (owner 2026-12-01: "The buttons should match the text"): a card's
// deck words are its text's words, entry for entry. Each numbered line the
// card's text shows ("2. Topics") is one button whose aria is that line and
// whose label is that line's words, and there is no button the text lacks.
func TestChoiceTop_ACardsButtonsAreItsTextsEntries(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	card := deckCard()
	openFor(t, viewer, card)
	text := menu.Render(card, 80)
	byNumber := map[string]Button{}
	for _, b := range BuildTop(ctxFor(viewer, room, upright)).Top {
		num, words, ok := strings.Cut(b.Aria, ". ")
		require.True(t, ok, "every card button is numbered: %q", b.Aria)
		require.Equal(t, words, b.Label, "the button shows its aria's words")
		byNumber[num] = b
	}
	numbered := card.Numbered()
	require.Len(t, byNumber, len(numbered), "one button per text entry, no more")
	for i, e := range numbered {
		num := strconv.Itoa(i + 1)
		require.Contains(t, text, `<ansi fg="command">`+num+`.</ansi>     <ansi fg="menu-label">`+e.Label+`</ansi>`,
			"premise: the text shows entry %s as %q", num, e.Label)
		require.Equal(t, e.Label, byNumber[num].Label, "entry %s: the deck's word is the text's", num)
	}
}

// C25, C26: a word is fitted to the reported cell width (ShortLabel), so a
// narrower cell re-fits the card's words; the owner is the same, so the ids
// stay.
func TestChoiceTop_ANewCellWidthRefitsTheWordsAndKeepsTheIds(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, deckCard())
	whole := cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	narrow := upright
	narrow.CellChars = 4
	cut := cellsOf(BuildTop(ctxFor(viewer, room, narrow)))
	require.Equal(t, "Accept", whole[1].Label, "premise: an unreported width sends the word whole")
	require.Equal(t, ShortLabel("Accept", 4), cut[1].Label, "the word re-fitted to the narrower cell")
	require.NotEqual(t, whole[1].Label, cut[1].Label, "premise: four columns cut Accept")
	require.Len(t, cut, len(whole))
	for cell := range whole {
		require.Equal(t, whole[cell].Id, cut[cell].Id, "cell %d: a new cell width keeps the ids (C26)", cell)
	}
}

// C13: a question that wants typing greys the deck: no buttons, the note.
// A prompt with nothing asked shows nothing and no note.
func TestChoiceTop_AFreeTextQuestionGreysTheDeck(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	p, ok := viewer.StartPrompt("rename", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	empty := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, Top{State: StatePrompt, Top: []Button{}}, empty, "nothing asked yet")
	p.Ask("What will you call it?", nil)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StatePrompt, top.State)
	require.Empty(t, top.Top)
	require.Equal(t, "Type your answer", top.Note)
}

// R5, ruling 1: a yes or no question shows its answers as numbers, and
// says their words to a screen reader (C29).
func TestChoiceTop_AConfirmShowsNumbersAndSaysItsWords(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	p, ok := viewer.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	q := p.AskConfirm("Leave the guild?", "Yes", "No")
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StatePrompt, top.State)
	cells := cellsOf(top)
	require.Equal(t, []string{"1", "2"}, []string{cells[1].Label, cells[2].Label})
	require.Equal(t, []string{"1. Yes", "2. No"}, []string{cells[1].Aria, cells[2].Aria})
	require.Equal(t, map[int]string{1: "1", 2: "2"}, answers(t, viewer, top))
	owner, _, _ := ResolveMenu(viewer.UserId, cells[1].Id)
	require.True(t, owner == any(q.Menu), "P29: bound to the question's menu")
}

// longReply holds n numbered lines of free text as one reply and ends it, as
// a line's InputDone does (userrecord_pager_test.go's numbered and
// pagerUser).
func longReply(t *testing.T, u *users.UserRecord, n int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting(), "premise: the reply pages")
}

// C14 (#976): while pages wait, Next (an empty line) and Stop (q), and the
// note says which page.
func TestChoiceTop_PagesShowNextAndStop(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	viewer.PageSize = 10
	longReply(t, viewer, 25)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StatePages, top.State)
	require.Equal(t, "Page 1 of 3", top.Note)
	cells := cellsOf(top)
	require.Len(t, cells, 2)
	require.Equal(t, [2]string{"Next", "Next page"}, [2]string{cells[1].Label, cells[1].Aria})
	require.Equal(t, [2]string{"Stop", "Stop reading"}, [2]string{cells[2].Label, cells[2].Aria})
	require.Equal(t, map[int]string{1: "", 2: "q"}, answers(t, viewer, top))
}

// Ruling 4 (option A): while a talk's answer pages and its list lies on a
// later page, the deck shows Next and Topics; Topics sends the pager's q,
// which skips to the list, and then the talk's own choices show.
func TestChoiceTop_PagesBeforeTheTopicsShowNextAndTopics(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, talkList())
	viewer.PageSize = 10
	for i := 1; i <= 20; i++ {
		viewer.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	viewer.HoldReply("Talking with the Gate Guard\n  1. The Wolf Hunt\n  2. Leave\nType a number.\n", []int{2, 1, 1}, false)
	viewer.EndReply()
	require.True(t, viewer.PagesWaiting(), "premise: the reply pages")
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StatePages, top.State)
	require.Equal(t, "Page 1 of 3", top.Note)
	cells := cellsOf(top)
	require.Len(t, cells, 2)
	require.Equal(t, [2]string{"Next", "Next page"}, [2]string{cells[1].Label, cells[1].Aria})
	require.Equal(t, [2]string{"Topics", "Skip to the topics"}, [2]string{cells[2].Label, cells[2].Aria})
	require.Equal(t, map[int]string{1: "", 2: "q"}, answers(t, viewer, top))

	_, consumed := viewer.RoutePagerInput("q")
	require.True(t, consumed, "premise: q skipped to the list")
	require.Equal(t, StateDialogue, BuildTop(ctxFor(viewer, room, upright)).State, "the list shown, the talk's choices follow")
}

// C71, C99: while a card lies on a later page, the deck shows Next and
// Choose, the same q, said as "Skip to the choices". On the S21's 6-letter
// cell Choose stands whole, where "Choices" split as "Choic-" "es".
func TestChoiceTop_PagesBeforeACardShowNextAndChoose(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, deckCard())
	viewer.PageSize = 10
	for i := 1; i <= 20; i++ {
		viewer.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	viewer.HoldReply("The Wolf Hunt\n\nWolves take the north road.\n\n  1. Accept\n  2. Leave\n\nType a number.\n", []int{4, 4}, true)
	viewer.EndReply()
	require.True(t, viewer.PagesWaiting(), "premise: the reply pages")
	s21 := upright
	s21.CellChars = NarrowestCellChars
	top := BuildTop(ctxFor(viewer, room, s21))
	require.Equal(t, StatePages, top.State)
	cells := cellsOf(top)
	require.Len(t, cells, 2)
	require.Equal(t, [2]string{"Choose", "Skip to the choices"}, [2]string{cells[2].Label, cells[2].Aria})
	require.Equal(t, map[int]string{1: "", 2: "q"}, answers(t, viewer, top))
}

// C35: a prompt with nothing asked, with pages waiting behind it, is the
// prompt state with an empty top, and the round builds no choice for the
// pages it cannot show: it allocates nothing.
func TestChoiceTop_APromptWithPagesBehindItBuildsNothing(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	viewer.PageSize = 10
	longReply(t, viewer, 25)
	_, ok := viewer.StartPrompt("mail", "Keshd")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, StatePrompt, ctx.State, "premise: the prompt state")
	require.Equal(t, users.ChoicePages, viewer.AnswerKind(), "premise: the next line would page")
	require.Equal(t, Top{State: StatePrompt, Top: []Button{}}, BuildTop(ctx))
	require.Zero(t, testing.AllocsPerRun(50, func() { BuildTop(ctx) }), "no choice is built for the pages")
}

// C10: one owner keeps its ids, so idle builds have one signature; the same
// list shown again is a new object (E15) with new ids, and the old ones are
// stale. A question asked again is a new menu (P29) with new ids.
func TestChoiceTop_IdsStayForOneOwnerAndChangeWithIt(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, talkList())
	first := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, Signature(first), Signature(BuildTop(ctxFor(viewer, room, upright))), "idle: nothing to send")
	openFor(t, viewer, talkList())
	again := BuildTop(ctxFor(viewer, room, upright))
	require.NotEqual(t, Signature(first), Signature(again), "the same list shown again carries new ids")
	for _, b := range first.Top {
		_, _, held := ResolveMenu(viewer.UserId, b.Id)
		require.False(t, held, "cell %d of the list before is stale", b.Cell)
	}

	other := users.GetByUserId(fixtureOther)
	p, ok := other.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(other.ClearPrompt)
	p.AskConfirm("Leave the guild?", "Yes", "No")
	asked := BuildTop(ctxFor(other, room, upright))
	p.AskConfirm("Leave the guild?", "Yes", "No") // the handler ran again (E22)
	require.NotEqual(t, cellsOf(asked)[1].Id, cellsOf(BuildTop(ctxFor(other, room, upright)))[1].Id, "P29: a new menu, new ids")
}

// D25 and the choice states: a talk shows only its choices, never the T,
// the roles or a shortcut.
func TestChoiceTop_OnlyTheChoicesShow(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	openFor(t, viewer, talkList())
	for _, b := range BuildTop(ctxFor(viewer, room, sideways)).Top {
		require.NotEqual(t, KindMove, b.Kind)
		require.NotEqual(t, RoleId(viewer.UserId, RoleAttack), b.Id)
	}
}
