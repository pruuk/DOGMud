package users

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/stretchr/testify/require"
)

// A connection on the AI port (AI players and the playtest harness) never
// pages: an agent's next command is rarely Enter, so a stop would drop the
// rest of the reply.
func TestEndReply_AnAIPortConnectionGetsTheWholeReply(t *testing.T) {
	const connId = 18842
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.Get(connId).SetConnType(connections.ConnAI)

	u := NewTestUser(1, "agent", "Agentia", connId)
	u.PageSize = 10
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(25), ""), u.EndReply())
	require.False(t, u.PagesWaiting())

	// The same reply on a human connection pages, so the test can fail.
	connections.Get(connId).SetConnType(connections.ConnHuman)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting())
}

// phoneUser is a reader on a web client 36 columns wide and 16 rows high,
// following the screen: the playtest phone (ruling 6).
func phoneUser(t *testing.T) *UserRecord {
	t.Helper()
	const connId = 18843
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 36
		cs.Display.ScreenHeight = 16
	})
	return NewTestUser(1, "phone", "Phonia", connId)
}

// colouredLines is n lines of 39 visible characters in a colour, as held
// messages carry them after AnsiParse: 2 rows each at 36 columns.
func colouredLines(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("\x1b[1;33m%-39s\x1b[0m\n", fmt.Sprintf("entry %d", i+1))
	}
	return out
}

// Ruling 6: a line the client wraps counts for each row it fills. Ten
// 39-column lines fit a 16-row screen as lines but fill 20 rows at 36
// columns, so they page, 7 lines (14 rows) to a page.
func TestEndReply_CountsRowsAtTheReaderWidth(t *testing.T) {
	u := phoneUser(t)
	for _, l := range colouredLines(10) {
		u.HoldReply(l, nil, false)
	}
	first := u.EndReply()
	require.True(t, u.PagesWaiting(), "a reply that fits in lines but not in rows pages")
	require.Equal(t, 7, strings.Count(first, "entry "), "14 rows hold 7 two-row lines")
}

// Ruling 6: the stop line's own rows are reserved. At 36 columns it fits one
// row, so a 16-row screen holds 14 rows of reply (16 less 1 less 1 for the
// prompt) and 15 one-row lines page.
func TestEndReply_ReservesTheStopLinesRows(t *testing.T) {
	u := phoneUser(t)
	for _, l := range numbered(14) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(14), ""), u.EndReply(), "14 rows fit")
	require.False(t, u.PagesWaiting())

	for _, l := range numbered(15) {
		u.HoldReply(l, nil, false)
	}
	first := u.EndReply()
	require.True(t, u.PagesWaiting(), "15 rows do not")
	require.Contains(t, first, "line 14\n")
	require.NotContains(t, first, "line 15\n")
}

// The stop line is drawn wrapped at WrapWidth, so `set linewidth 20` on an
// 80-column telnet screen makes it two lines, and both are reserved: a 16-row
// screen holds 13 one-row lines, not 14.
func TestEndReply_ReservesTheStopLineWrappedAtTheLineWidth(t *testing.T) {
	const connId = 18846
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 80
		cs.Display.ScreenHeight = 16
	})
	u := NewTestUser(1, "narrow", "Narrowia", connId)
	u.LineWidth = 20
	require.Equal(t, 20, u.WrapWidth())
	require.Equal(t, 13, u.PageRows())
	for _, l := range numbered(14) {
		u.HoldReply(l, nil, false)
	}
	first := u.EndReply()
	require.True(t, u.PagesWaiting(), "14 rows do not fit beside a two-line stop line")
	require.Contains(t, first, "line 13\n")
	require.NotContains(t, first, "line 14\n")
}

// A telnet reader is measured at its NAWS width when its client sent one.
func TestEndReply_TelnetCountsRowsAtTheNAWSWidth(t *testing.T) {
	const connId = 18844
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.NAWSReported = true
		cs.Display.ScreenWidth = 36
		cs.Display.ScreenHeight = 16
	})
	u := NewTestUser(1, "telly", "Tellia", connId)
	for _, l := range colouredLines(10) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting())
}

// A telnet client that reported its size by the cursor-position report has a
// width in Display.ScreenWidth without NAWSReported; that width counts too.
// Ten 80-column lines fill 2 rows each at 40 columns, so a page holds 6 (the
// 16-row screen less the stop line's row and the prompt row leaves 14), where
// at the 80-column fallback all ten fit.
func TestEndReply_TelnetCountsRowsAtAnAnsiReportedWidth(t *testing.T) {
	const connId = 18845
	connections.RegisterTestConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = 40
		cs.Display.ScreenHeight = 16
	})
	u := NewTestUser(1, "ansi", "Ansia", connId)
	for i := 1; i <= 10; i++ {
		u.HoldReply(fmt.Sprintf("%-79s\n", fmt.Sprintf("row %d", i)), nil, false)
	}
	first := u.EndReply()
	require.True(t, u.PagesWaiting(), "ten 2-row lines do not fit 16 rows")
	require.Equal(t, 7, strings.Count(first, "row "), "7 two-row lines fill 14 rows")
}

// numbered is n lines "line 1" .. "line n", each ending in a line break, as
// held messages arrive.
func numbered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("line %d\n", i+1)
	}
	return out
}

func pagerUser(t *testing.T, pageSize int) *UserRecord {
	t.Helper()
	u := NewTestUser(1, "alice", "Aliceia", 0)
	u.PageSize = pageSize
	return u
}

func TestEndReply_AReplyThatFitsIsSentWhole(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(10) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(10), ""), u.EndReply())
	require.False(t, u.PagesWaiting())
	require.Equal(t, "", u.EndReply(), "nothing held, nothing to send")
}

func TestEndReply_ALongReplySendsPageOneAndWaits(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	first := u.EndReply()
	require.Equal(t, pager.Join(pager.Lines(strings.Join(numbered(10), ""))), first)
	require.True(t, u.PagesWaiting())
	require.Equal(t, pager.StopLine(1, 3, ""), u.pagerStopLine())
}

func TestRoutePagerInput(t *testing.T) {
	long := func() *UserRecord {
		u := pagerUser(t, 10)
		for _, l := range numbered(25) {
			u.HoldReply(l, nil, false)
		}
		u.EndReply()
		return u
	}

	t.Run("Enter shows each page, then hands Enter back", func(t *testing.T) {
		u := long()
		out, consumed := u.RoutePagerInput("")
		require.True(t, consumed)
		require.Contains(t, out, "line 11\n")
		require.Equal(t, pager.StopLine(2, 3, ""), u.pagerStopLine())
		out, consumed = u.RoutePagerInput("  ")
		require.True(t, consumed)
		require.Contains(t, out, "line 25\n")
		require.False(t, u.PagesWaiting())
		_, consumed = u.RoutePagerInput("")
		require.False(t, consumed, "with no pages left Enter is the menu's again")
	})
	t.Run("q drops the rest", func(t *testing.T) {
		u := long()
		out, consumed := u.RoutePagerInput("Q")
		require.True(t, consumed)
		require.Equal(t, "", out)
		require.False(t, u.PagesWaiting())
	})
	t.Run("anything else drops the rest and runs", func(t *testing.T) {
		u := long()
		out, consumed := u.RoutePagerInput("3")
		require.False(t, consumed)
		require.Equal(t, "", out)
		require.False(t, u.PagesWaiting())
	})
}

func TestEndReply_PagingOffSendsWhole(t *testing.T) {
	u := pagerUser(t, pager.SettingOff)
	for _, l := range numbered(40) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(40), ""), u.EndReply())
	require.False(t, u.PagesWaiting())
}

func inCombat(t *testing.T, u *UserRecord) {
	t.Helper()
	u.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, u.Character.CombatPhase.Inner().TransitionTo(combatphase.Engaging, state.TransitionReason{}))
}

func TestEndReply_InCombatSendsWhole(t *testing.T) {
	u := pagerUser(t, 10)
	inCombat(t, u)
	for _, l := range numbered(40) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(40), ""), u.EndReply())
	require.False(t, u.PagesWaiting())
}

func TestFlushPagesInCombat(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.Equal(t, "", u.FlushPagesInCombat(), "not fighting: the pages wait")
	require.True(t, u.PagesWaiting())

	inCombat(t, u)
	rest := u.FlushPagesInCombat()
	require.Contains(t, rest, "line 11\n")
	require.Contains(t, rest, "line 25\n")
	require.False(t, u.PagesWaiting())
}

func TestEndReply_ANewReplyReplacesWaitingPages(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	u.HoldReply("short\n", nil, false)
	require.Equal(t, "short\n", u.EndReply())
	require.False(t, u.PagesWaiting())
}

func TestEndReply_AnEmptyReplyKeepsWaitingPages(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.Equal(t, "", u.EndReply(), "Enter at a stop holds nothing")
	require.True(t, u.PagesWaiting())
}

func TestEndReply_BlankLinesDroppedToOnePageSendsWhole(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(10) {
		u.HoldReply(l, nil, false)
	}
	u.HoldReply("\n\n\n", nil, false)
	want := strings.Join(numbered(10), "") + "\n\n\n"
	require.Equal(t, want, u.EndReply())
	require.False(t, u.PagesWaiting(), "one page is never kept as 'page 1 of 1'")
	require.NotPanics(t, func() {
		_, consumed := u.RoutePagerInput("")
		require.False(t, consumed)
	})
}

func openQuestion(t *testing.T, u *UserRecord) {
	t.Helper()
	p, _ := u.StartPrompt("portalstake", "")
	p.Ask("How much gold will you stake?", []string{})
}

func TestPager_AnOpenQuestionBeatsTheStopLine(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting())

	openQuestion(t, u)
	prompt := u.CommandPromptBody()
	require.Contains(t, prompt, "How much gold will you stake?")
	require.NotContains(t, prompt, "q Stop")

	out, consumed := u.RoutePagerInput("50")
	require.False(t, consumed)
	require.Equal(t, "", out)
	require.True(t, u.PagesWaiting(), "the pages keep waiting while the question is open")

	u.ClearPrompt()
	require.Contains(t, u.CommandPromptBody(), pager.StopLine(1, 3, ""))
}

func TestEndReply_AnOpenQuestionSendsWhole(t *testing.T) {
	u := pagerUser(t, 10)
	openQuestion(t, u)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	require.Equal(t, strings.Join(numbered(25), ""), u.EndReply())
	require.False(t, u.PagesWaiting())
}

func TestCommandPromptBody_IsTheStopLineWhilePagesWait(t *testing.T) {
	u := pagerUser(t, 10)
	for _, l := range numbered(25) {
		u.HoldReply(l, nil, false)
	}
	u.EndReply()
	require.Contains(t, u.CommandPromptBody(), pager.StopLine(1, 3, ""))
	u.RoutePagerInput("q")
	require.NotContains(t, u.CommandPromptBody(), "q Stop")
}

// screenUser is a web reader whose client reported cols columns and rows
// rows, following the screen (PageSize 0). The S21 is 38 by 21 upright and
// 59 by 9 sideways (the live run of 2026-11-30).
func screenUser(t *testing.T, connId uint64, cols, rows int) *UserRecord {
	t.Helper()
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) {
		cs.Display.ScreenWidth = uint32(cols)
		cs.Display.ScreenHeight = uint32(rows)
	})
	return NewTestUser(1, "s21", "Essia", connId)
}

// garveFree, garveList and garveUnits are Caravan Guard Garve's reply to
// "Drillmaster Vorn sent me to help you." on the S21 upright, as the live
// run of 2026-11-30 drew it (C:/tmp/dogmud-3f-context/paging-research/
// run-up4.log:33-51, 61-79, 91-107): the player's line, the quest banner,
// the narration, his 859-character answer and the hint (42 lines), then the
// talk list with the NoEnter footer (12 lines). Live it was 3 pages with
// the whole list on page 3, and q on page 1 dropped pages 2 and 3, list
// included.
var garveFree = []string{
	`You say, "Drillmaster Vorn sent me to`,
	`help you."`,
	``,
	`**************************************`,
	``,
	` You've made progress on the quest:`,
	` Hold the Wash!`,
	` type quests to track your progress on`,
	` quests.`,
	``,
	`**************************************`,
	`Garve has told you what the wash`,
	`needs. Start with the scout. Go north`,
	`to the Lower Wash and type attack`,
	`scout.`,
	`Caravan Guard Garve says, "Here is`,
	`what I am asking. There is a scout in`,
	`the Lower Wash, just north of here,`,
	`and more of them up the bend. East of`,
	`this hollow, a squatter has claimed`,
	`the old cistern. Between them they own`,
	`the lower wash and I cannot push them`,
	`without this arm. You can. Scout`,
	`first, then the squatter, then come`,
	`back to me. One piece of advice that`,
	`is not optional: if a fight turns`,
	`against you, use flee. The wash will`,
	`kill a careless fighter, and dead is`,
	`not what either of us needs right now.`,
	`And if you do go down, if the worst`,
	`happens, you wake at the Mending Hut,`,
	`back in the coulee, two rooms west of`,
	`the Drill Yard. Not in a ditch. Not`,
	`gone. You walk back and try again.`,
	`That is how the coulee works. One more`,
	`thing. Look over what they leave`,
	`behind. Most of their gear does not`,
	`survive the fight, but what does will`,
	`do you more good than it does a dead`,
	`bandit."`,
	` [Go north from Squatter's Hollow to`,
	`the Lower Wash and type attack scout.]`,
}

var garveList = []string{
	`Talking with Caravan Guard Garve`,
	``,
	`  1.     Where do I find the scout?`,
	`  2.     What happened to your arm?`,
	`  3.     How did the ambush happen?`,
	`  4.     Why do your eyes catch the`,
	`         light?`,
	`  5.     What is that stone tower up`,
	`         the wash?`,
	`  6.     Leave`,
	``,
	`Type a number.`,
}

var garveUnits = []int{3, 1, 1, 2, 2, 3}

// offerFree, offerCard and offerUnits are Crier Toke's pitch for Find Your
// Footing and its card on the S21 sideways, 59 columns (run-side.log:286-295,
// 314-323, 348-351): the player's line, his answer and the hint (14 lines),
// then the card with the NoEnter footer and a card's two units (C98):
// heading and body (7), then Accept, Topics, Leave, blank and footer (5;
// the card's three entries, C100, where the live run showed Accept and
// Leave). Live it was 3 pages of 10 rows, Accept and Leave alone on page 3.
var offerFree = []string{
	`You say, "Will you show me around the town?"`,
	`Crier Toke says, "Newly Opened and nowhere to be? Perfect.`,
	`Learn the town before the town has to learn you. Three`,
	`stops. First the Chrysalis School Hall up past the pool.`,
	`Then kit yourself out at Trader Onna's shelves in Coulee`,
	`Provisions. Buy a shirt and put it on. And last The Drowned`,
	`Lantern, the inn with the best taps in the coulee. Do it in`,
	`that order and come tell me what you saw. I will hear about`,
	`it anyway, but I like it firsthand. And if you lose your`,
	`place, the hint command tells you the next stop, and quests`,
	`lists everything you have taken on."`,
	` [Go north past the Awakening Pool and keep north up the`,
	`basalt stair to the Chrysalis School Hall. Walking in is`,
	`enough.]`,
}

var offerCard = []string{
	`Find Your Footing`,
	``,
	`Crier Toke wants you to learn the town before the town has`,
	`to learn you. Start at the Chrysalis School Hall. If you`,
	`lose your way, the map command shows where you have been.`,
	`Reward: 20 gold.`,
	``,
	`  1.     Accept`,
	`  2.     Topics`,
	`  3.     Leave`,
	``,
	`Type a number.`,
}

var offerUnits = []int{7, 5}

// holdLive holds a reply of free lines then a menu with its units, as
// Message_SendMessage holds a talk's messages; card marks the menu as a
// card.
func holdLive(u *UserRecord, free, list []string, units []int, card bool) {
	u.HoldReply(strings.Join(free, "\n")+"\n", nil, false)
	u.HoldReply(strings.Join(list, "\n")+"\n", units, card)
}

// Option A: in a talk q skips the rest of the answer to the topics. Garve's
// answer pages 3 times at 19 rows; its last 4 lines leave 15 rows on page
// 3, and the 12-row list fits them, so it sits under the answer there. The stop line
// names the topics, and q on page 1 shows page 3, the list whole.
func TestPager_GarvesAnswerQSkipsToTheTopics(t *testing.T) {
	u := screenUser(t, 18861, 38, 21)
	holdLive(u, garveFree, garveList, garveUnits, false)
	first := u.EndReply()
	require.Contains(t, first, "and more of them up the bend. East of\n")
	require.NotContains(t, first, "this hollow", "page 1 is 19 rows")
	require.Equal(t, "Page 1 of 3: Enter Next, q Topics ", u.pagerStopLine(), "the stop line names the topics")

	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "do you more good than it does a dead\n"), "q shows page 3: %q", out)
	require.Contains(t, out, "Talking with Caravan Guard Garve\n\n  1.     Where do I find the scout?\n")
	require.Contains(t, out, "  6.     Leave\n\nType a number.\n")
	require.NotContains(t, out, "this hollow", "page 2 is skipped")
	require.False(t, u.PagesWaiting(), "page 3 was the last")
}

// The same from page 2: Enter shows page 2, the stop line still names the
// topics, and q shows page 3.
func TestPager_GarvesAnswerQFromPageTwo(t *testing.T) {
	u := screenUser(t, 18862, 38, 21)
	holdLive(u, garveFree, garveList, garveUnits, false)
	u.EndReply()
	out, consumed := u.RoutePagerInput("")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "this hollow, a squatter has claimed\n"), "%q", out)
	require.Equal(t, "Page 2 of 3: Enter Next, q Topics ", u.pagerStopLine())
	out, consumed = u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "do you more good than it does a dead\n"), "%q", out)
	require.False(t, u.PagesWaiting())
}

// C71, C86, C99, C101: on a card q skips to its choices, so the stop line
// says "q Choose", and q lands on the page that shows them. Toke's pitch
// sideways: 7-row pages; his words fill pages 1 and 2; the card (12 rows)
// starts page 3 with its heading and body (7 rows), and its choices (5
// rows) do not fit after them, so page 4 is Accept, Topics, Leave and the
// footer. q on page 1 shows page 4. Read with Enter, page 3 still offers
// "q Choose", since the choices are still ahead.
func TestPager_TokesOfferSidewaysQSkipsToTheChoices(t *testing.T) {
	u := screenUser(t, 18864, 59, 9)
	holdLive(u, offerFree, offerCard, offerUnits, true)
	first := u.EndReply()
	require.Contains(t, first, "Lantern, the inn with the best taps in the coulee. Do it in\n")
	require.NotContains(t, first, "that order", "page 1 is 7 rows")
	require.Equal(t, "Page 1 of 4: Enter Next, q Choose ", u.pagerStopLine(), "a card's skip names the choices")

	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "  1.     Accept\n  2.     Topics\n  3.     Leave\n\nType a number.\n"), "q shows the card's choices: %q", out)
	require.False(t, u.PagesWaiting(), "page 4 was the last")

	holdLive(u, offerFree, offerCard, offerUnits, true)
	u.EndReply()
	u.RoutePagerInput("")
	out, _ = u.RoutePagerInput("")
	require.True(t, strings.HasPrefix(out, "Find Your Footing\n\nCrier Toke wants you"), "page 3 is the card's heading and body: %q", out)
	require.Equal(t, "Page 3 of 4: Enter Next, q Choose ", u.pagerStopLine(), "the choices are still ahead")
	out, consumed = u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "  1.     Accept\n"), "%q", out)
}

// The S21 sideways reports 9 rows. Live they were stored as 10
// (pager.MinSize) and a page was 10 rows, taller than the screen
// (run-side.log:60-71). Stored as reported, a page is 7 rows (C44); a report
// under 4 rows is read as 4 (pager.MinScreenRows).
func TestStoreReportedRows_TheSidewaysPhonePagesAtItsOwnHeight(t *testing.T) {
	const connId = 18863
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	require.Equal(t, 9, StoreReportedRows(connId, 9))
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Display.ScreenWidth = 59 })
	u := NewTestUser(1, "side", "Sidia", connId)
	require.Equal(t, 7, u.PageRows(), "9 rows less the stop line and the prompt")
	require.Equal(t, 4, StoreReportedRows(connId, 2), "a report under pager.MinScreenRows")
}

// Plan 3f option A: OpenMenu sends the menu with its keep-together units
// (menu.RenderParts) on both of its paths, the units cover the text as
// sent, and Card is set for a menu with a back-slot entry (a card, C71);
// any other text carries neither.
func TestOpenMenu_SendsTheMenusUnits(t *testing.T) {
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	m := menu.Menu{
		Heading: "Talking with Kael",
		Entries: []menu.Entry{
			{Id: "feud", Label: "The Feud at the Well", Detail: "Do you want help settling the feud?"},
			{Id: "pass", Label: "How do I reach the high pass?"},
		},
		Leave:   "Leave",
		NoEnter: true,
	}
	card := menu.Confirm("The Wolf Hunt", "Accept", "Topics")
	card.Entries[1].Back = true
	card.Leave = "Leave"
	for _, tc := range []struct {
		m        menu.Menu
		showLast bool
		card     bool
	}{{m, false, false}, {m, true, false}, {card, true, true}} {
		u := menuUser()
		events.DrainQueuedMessageEventsForTest(u.UserId)
		_, ok := u.OpenMenu(tc.m, menu.Session{ShowLast: tc.showLast})
		require.True(t, ok)
		msgs := events.DrainQueuedMessageEventsForTest(u.UserId)
		require.Len(t, msgs, 1, "%q ShowLast %v", tc.m.Heading, tc.showLast)
		_, units := menu.RenderParts(tc.m, u.WrapWidth())
		require.Equal(t, units, msgs[0].Units, "%q ShowLast %v", tc.m.Heading, tc.showLast)
		require.Equal(t, tc.card, msgs[0].Card, tc.m.Heading)
		sum := 0
		for _, n := range units {
			sum += n
		}
		require.Len(t, pager.Lines(msgs[0].Text), sum, "the units cover the text as sent")
	}
	u := menuUser()
	u.SendText(messaging.CategorySystem, "Plain words.")
	msgs := events.DrainQueuedMessageEventsForTest(u.UserId)
	require.Len(t, msgs, 1)
	require.Nil(t, msgs[0].Units)
	require.False(t, msgs[0].Card)
}

// Every game menu reaches the player through sendMenuText, so the pager
// always has its units: no other code in this package renders a menu.
func TestGameMenusAreSentWithTheirUnits(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	seen := false
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		if strings.Contains(string(src), "menu.RenderParts(") {
			seen = true
		}
		require.NotContains(t, string(src), "menu.Render(", f)
	}
	require.True(t, seen, "the glob found the file that renders menus, so the check could fail")
}

// C42: q on the list's own pages drops the rest as before. A 12-entry list
// with nothing above it opens page 1, so no list page is ahead: the plain
// stop line, and q drops page 2. The next Enter shows the list again once
// (C87, TestRouteMenuInput_EnterAfterQCutTheListShowsItOnce); `leave`, a
// number or any command works throughout, since the menu stays open.
func TestRoutePagerInput_QOnTheListsOwnPagesDropsTheRest(t *testing.T) {
	u := pagerUser(t, 10)
	list := []string{"Talking with Kael", ""}
	units := []int{3}
	for i := 1; i <= 12; i++ {
		list = append(list, fmt.Sprintf("  %2d.     Topic %d", i, i))
		if i > 1 {
			units = append(units, 1)
		}
	}
	list = append(list, "", "Type a number.")
	units[len(units)-1] += 2
	u.HoldReply(strings.Join(list, "\n")+"\n", units, false)

	first := u.EndReply()
	require.True(t, strings.HasPrefix(first, "Talking with Kael\n"))
	require.Equal(t, pager.StopLine(1, 2, ""), u.pagerStopLine(), "the list began on this page")
	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.Equal(t, "", out)
	require.False(t, u.PagesWaiting())
}

// C45: a menu whose units do not add up to its lines is paged as free text
// (and logged): its heading may share page 1 with the lines above it. The
// same menu with good units moves whole to page 2.
func TestEndReply_AMenuWhoseUnitsDoNotAddUpPagesAsFreeText(t *testing.T) {
	const kael = "Talking with Kael\n\n  1.     Bones\n  2.     Leave\n\nType a number.\n"
	u := pagerUser(t, 10)
	u.HoldReply(strings.Join(numbered(8), ""), nil, false)
	u.HoldReply(kael, []int{3, 3}, false)
	require.NotContains(t, u.EndReply(), "Talking with Kael", "premise: good units keep the menu whole")

	u.HoldReply(strings.Join(numbered(8), ""), nil, false)
	u.HoldReply(kael, []int{2, 1}, false)
	require.Contains(t, u.EndReply(), "line 8\nTalking with Kael\n", "cut by rows, as free text")
	require.Equal(t, pager.StopLine(1, 2, ""), u.pagerStopLine(), "no list, so the plain stop line")
}

// kaelTwelve is a talk list of 12 topics (16 rows, NoEnter), taller than a
// 10-row page.
func kaelTwelve() menu.Menu {
	m := menu.Menu{Heading: "Talking with Kael", Leave: "Leave", NoEnter: true}
	for i := 1; i <= 12; i++ {
		m.Entries = append(m.Entries, menu.Entry{Id: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Topic %d", i)})
	}
	return m
}

// openPagedList opens m for u at 10-row pages, after the free text free
// ("" for none), and pages the reply as the hooks do (Message_SendMessage,
// Pager_ReplyEnd).
func openPagedList(t *testing.T, free string, m menu.Menu) *UserRecord {
	t.Helper()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	u := menuUser()
	u.PageSize = 10
	events.DrainQueuedMessageEventsForTest(u.UserId)
	if free != "" {
		u.HoldReply(free, nil, false)
	}
	_, ok := u.OpenMenu(m, menu.Session{})
	require.True(t, ok)
	for _, msg := range events.DrainQueuedMessageEventsForTest(u.UserId) {
		// The hook holds the text after templates.AnsiParse, whose escapes
		// take no columns; strip the tags to the same visible lines.
		u.HoldReply(promptSlotsTagRE.ReplaceAllString(msg.Text, ""), msg.Units, msg.Card)
	}
	u.EndReply()
	require.True(t, u.PagesWaiting(), "premise: the list pages at 10 rows")
	return u
}

// C87: q on a list's own pages cuts it short (C42). The next Enter reaches
// the open menu and shows it again, once, so a telnet player can still read
// every topic; a second Enter is silent again (ruling 5).
func TestRouteMenuInput_EnterAfterQCutTheListShowsItOnce(t *testing.T) {
	u := openPagedList(t, "", kaelTwelve())
	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.Equal(t, "", out, "the list opened page 1, so q drops the rest (C42)")

	require.True(t, u.RouteMenuInput("", true))
	msgs := events.DrainQueuedMessageEventsForTest(u.UserId)
	require.Len(t, msgs, 1, "the list again")
	require.Contains(t, msgs[0].Text, "Topic 12")
	require.NotNil(t, msgs[0].Units, "sent through sendMenuText, so it pages by option A")
	require.True(t, u.HasOpenMenu())

	require.True(t, u.RouteMenuInput("", true))
	require.Empty(t, events.DrainQueuedMessageEventsForTest(u.UserId), "only once")
}

// C87: a list read to its end was never cut, so Enter stays silent.
func TestRouteMenuInput_EnterAfterAFullyShownListIsSilent(t *testing.T) {
	u := openPagedList(t, "", kaelTwelve())
	for u.PagesWaiting() {
		_, consumed := u.RoutePagerInput("")
		require.True(t, consumed)
	}
	require.True(t, u.RouteMenuInput("", true))
	require.Empty(t, events.DrainQueuedMessageEventsForTest(u.UserId))
	require.True(t, u.HasOpenMenu())
}

// Toke's shape upright (TestPages_TokeUprightNeverSplitsAnEntry, whose lines
// live in internal/pager): the NPC's words, then a list taller than a page
// on pages of its own. q on page 1 skips to the list's first page; q there,
// on the list's own page, drops the rest (C42) and marks the list cut, so
// Enter can show it again (C87).
func TestRoutePagerInput_QSkipsThenQOnTheListCutsIt(t *testing.T) {
	u := openPagedList(t, "Crier Toke says, \"Hoy yourself!\"\n", kaelTwelve())
	require.Equal(t, pager.StopLine(1, 3, pager.SkipTopics), u.pagerStopLine())
	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "Talking with Kael\n"), "q on page 1 shows page 2, the list: %q", out)
	require.Equal(t, pager.StopLine(2, 3, ""), u.pagerStopLine(), "on the list's own page q stops")

	out, consumed = u.RoutePagerInput("q")
	require.True(t, consumed)
	require.Equal(t, "", out)
	require.False(t, u.PagesWaiting())
	require.True(t, u.pager.listCut, "q cut the list short")
}

// C87: opening a menu forgets a cut one. After q cut a list and the player
// left it (a typed leave closes silently, clearing nothing else), a new
// menu's Enter is silent, as ruling 5 says.
func TestOpenMenu_ForgetsACutList(t *testing.T) {
	u := openPagedList(t, "", kaelTwelve())
	u.RoutePagerInput("q")
	require.True(t, u.pager.listCut, "premise: the list was cut")
	require.True(t, u.RouteMenuInput("leave", true))
	_, ok := u.OpenMenu(kaelTwelve(), menu.Session{})
	require.True(t, ok)
	events.DrainQueuedMessageEventsForTest(u.UserId)
	require.False(t, u.pager.listCut)
	require.True(t, u.RouteMenuInput("", true))
	require.Empty(t, events.DrainQueuedMessageEventsForTest(u.UserId), "the new list was never cut")
}

// C98, C100: a card's choices never split. A card with a 2-line body on the
// S21 sideways (59 columns, 7-row pages) is 10 rows: its heading and body
// make one page, and Accept, Topics, Leave and the footer the next,
// together. With C46's units (heading, body and Accept; then each entry) q
// would show Leave without Accept.
func TestPager_ACardsChoicesStayTogetherSideways(t *testing.T) {
	u := screenUser(t, 18865, 59, 9)
	card := menu.Confirm("Cull the Wash", "Accept", "Topics")
	card.Body = []string{"Thin out the bandits in the wash: a scout, then a squatter.", "Reward: 6 gold, and training in weapon combat."}
	card.Entries[1].Back = true
	card.Leave = "Leave"
	card.NoEnter = true
	text, units := menu.RenderParts(card, u.WrapWidth())
	require.Equal(t, []int{5, 5}, units)
	u.HoldReply("You say, \"Do you need a hand with the wash?\"\nCaravan Guard Garve says, \"I do.\"\n", nil, false)
	u.HoldReply(promptSlotsTagRE.ReplaceAllString(text, "")+"\n", units, true)

	u.EndReply()
	require.Equal(t, "Page 1 of 3: Enter Next, q Choose ", u.pagerStopLine())
	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "  1.     Accept\n  2.     Topics\n  3.     Leave\n\nType a number.\n"), "the card's choices on one page: %q", out)
	require.False(t, u.PagesWaiting())
}
