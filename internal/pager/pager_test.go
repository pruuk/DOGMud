package pager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/stretchr/testify/require"
)

func TestSize(t *testing.T) {
	cases := []struct {
		name                                string
		reported, width, wrapWidth, setting int
		screenReader                        bool
		wantSize                            int
		wantOn                              bool
	}{
		{"off wins over everything", 50, 80, 80, SettingOff, true, 0, false},
		{"a setting wins over the screen", 50, 80, 80, 30, false, 30, true},
		{"a setting wins for a screen reader too", 50, 80, 80, 30, true, 30, true},
		{"a screen reader without a setting gets the fixed size", 50, 80, 80, 0, true, ScreenReaderSize, true},
		{"the screen less a one-row stop line and the prompt", 24, 80, 80, 0, false, 22, true},
		{"a 36-column phone: the stop line fits 1 row", 16, 36, 36, 0, false, 14, true},
		{"a 32-column phone: the 32-column stop line fits 1 row", 16, 32, 32, 0, false, 14, true},
		{"a 30-column phone: the stop line fills 2 rows", 16, 30, 30, 0, false, 13, true},
		{"a 20-column screen: the stop line fills 2 rows", 16, 20, 20, 0, false, 13, true},
		{"a 12-column screen: the stop line fills 3 rows", 16, 12, 12, 0, false, 12, true},
		{"an 80-column screen wrapping at 20 (set linewidth): the stop line is 2 lines", 16, 80, 20, 0, false, 13, true},
		{"a short screen pages at its own height: no 10-row floor (C44)", 6, 80, 80, 0, false, 4, true},
		{"the sideways S21: 9 rows less the stop line and the prompt", 9, 59, 59, 0, false, 7, true},
		{"a height under MinScreenRows counts as MinScreenRows", 2, 80, 80, 0, false, MinScreenRows - 2, true},
		{"a 4-row, 12-column screen: a 3-row stop line leaves 0 rows, read as 1", 4, 12, 12, 0, false, 1, true},
		{"a setting is clamped to the ceiling", 50, 80, 80, 500, false, MaxSize, true},
		{"a setting below the floor is raised", 50, 80, 80, 3, false, MinSize, true},
		{"a huge report is clamped to the ceiling", 999, 80, 80, 0, false, MaxSize, true},
		{"a huge report is clamped for a screen reader's setting too", 0, 80, 80, 999, false, MaxSize, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			size, on := Size(c.reported, c.width, c.wrapWidth, c.setting, c.screenReader)
			require.Equal(t, c.wantOn, on)
			require.Equal(t, c.wantSize, size)
		})
	}
}

// colouredLine is n visible x's wrapped in a colour, as a held reply carries
// them after AnsiParse.
func colouredLine(n int) string {
	return "\x1b[1;33m" + strings.Repeat("x", n) + "\x1b[0m"
}

func TestRows(t *testing.T) {
	require.Equal(t, 1, Rows("", 36), "a blank line is a row")
	require.Equal(t, 1, Rows(strings.Repeat("x", 36), 36), "an exact fit is one row")
	require.Equal(t, 2, Rows(strings.Repeat("x", 37), 36))
	require.Equal(t, 2, Rows(colouredLine(39), 36), "colour codes take no columns")
	require.Equal(t, 1, Rows(colouredLine(36), 36))
	require.Equal(t, 1, Rows("abc\r", 3), "a carriage return takes no column")
	require.Equal(t, 2, Rows(strings.Repeat("日", 19), 36), "a wide character takes two columns")
	require.Equal(t, 1, Rows(strings.Repeat("x", 99), 0), "no width counts one row")
}

// A 36-column reader sees each 39-column line as 2 rows, so a 13-row page
// holds 6 of them: what fits in lines does not fit in rows.
func TestCut_CountsRowsAtTheWidth(t *testing.T) {
	var lines []string
	for range 10 {
		lines = append(lines, colouredLine(39))
	}
	pages := cutLines(t, lines, 13, 36)
	require.Len(t, pages, 2)
	require.Len(t, pages[0], 6)
	require.Len(t, pages[1], 4)
}

// A line taller than the page gets a page of its own.
func TestCut_ATallLineGetsItsOwnPage(t *testing.T) {
	tall := strings.Repeat("x", 36*5)
	pages := cutLines(t, []string{"a", tall, "b"}, 3, 36)
	require.Equal(t, [][]string{{"a"}, {tall}, {"b"}}, pages)
}

// The stop line grows with the page count: at 32 columns "Page 1 of 1" fits
// one row and "Page 10 of 10" needs two, so the pages are cut again for the
// longer stop line.
func TestPages_ReservesTheStopLineForThePageCount(t *testing.T) {
	require.Equal(t, 1, Rows(StopLine(1, 1, ""), 32))
	require.Equal(t, 2, Rows(StopLine(10, 10, ""), 32))
	lines := make([]string, 180)
	for i := range lines {
		lines[i] = "x"
	}
	pages, list := Pages([]Part{{Lines: lines}}, 32, 32, 20, 0, false)
	require.Equal(t, -1, list)
	require.Len(t, pages, 11, "17 rows a page once the stop line takes two")
	for _, p := range pages {
		require.LessOrEqual(t, len(p), 17)
	}
	off, _ := Pages([]Part{{Lines: lines}}, 70, 70, 20, SettingOff, false)
	require.Nil(t, off, "paging off cuts nothing")
}

// The stop line is shown word wrapped (messaging.WrapPrompt, as
// users.CommandPromptBody wraps every prompt), so the rows reserved for it are
// the rows of its wrapped lines, which word wrapping can make more than its
// columns divided by the width.
func TestStopRows_CountsTheWrappedStopLine(t *testing.T) {
	for _, tt := range []struct {
		name             string
		width, wrapWidth int
		want             int
	}{
		{"a 38-column phone: one line", 38, 38, 1},
		{"a 33-column phone: one line", 33, 33, 1},
		{"80 columns: one line", 80, 80, 1},
		{"a 20-column screen: two lines", 20, 20, 2},
		// 32 columns over 16 is 2 rows, but no word is split, so it takes 3.
		{"word wrapping needs a row more than the columns", 16, 16, 3},
		// set linewidth 20 on an 80-column screen: wrapped to 2 lines of 1 row.
		{"wrapped narrower than the screen", 80, 20, 2},
		// Wrapped at the 30-column floor on a 20-column telnet screen: the
		// first line, 26 columns, fills 2 rows, and "Stop" one more.
		{"wrapped wider than the screen", 20, 30, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, stopRows(StopLine(1, 1, ""), tt.width, tt.wrapWidth))
		})
	}
	require.Equal(t, 2, Rows(StopLine(1, 1, ""), 16), "the column count alone says 2 at 16")
}

// A page on a 20-column reader leaves the wrapped stop line its two rows and
// the prompt its row: a 16-row screen holds 13 one-row lines.
func TestPages_ReservesTheWrappedStopLine(t *testing.T) {
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = "x"
	}
	pages, _ := Pages([]Part{{Lines: lines}}, 80, 20, 16, 0, false)
	require.Len(t, pages[0], 13, "16 rows less 2 for the stop line wrapped at 20, less the prompt row")
}

func TestLines(t *testing.T) {
	require.Equal(t, []string{"a", "", "b"}, Lines("a\n\nb\n"))
	require.Equal(t, []string{"a"}, Lines("a"))
	require.Empty(t, Lines(""))
}

func TestCut(t *testing.T) {
	lines := []string{"1", "2", "3", "4", "5"}
	require.Equal(t, [][]string{{"1", "2"}, {"3", "4"}, {"5"}}, cutLines(t, lines, 2, 80))
	require.Equal(t, [][]string{{"1", "2", "3", "4", "5"}}, cutLines(t, lines, 5, 80), "an exact fit is one page")
	require.Equal(t, [][]string{{"1"}, {"2"}, {"3"}, {"4"}, {"5"}}, cutLines(t, lines, 0, 80), "a size below 1 counts as 1")
	require.Equal(t, [][]string{{"1", "2"}, {"3"}}, cutLines(t, []string{"1", "2", "", "3"}, 2, 80),
		"a blank line is not carried to the top of the next page")
	require.Equal(t, [][]string{{"x"}}, cutLines(t, []string{"", "", "x"}, 2, 80), "page 1 does not open blank either")
	require.Empty(t, cutLines(t, []string{"", ""}, 2, 80), "all-blank input has no pages")
	require.Empty(t, cutLines(t, nil, 3, 80))
}

func TestJoin(t *testing.T) {
	require.Equal(t, "a\nb\n"+resetColour, Join([]string{"a", "b"}))
}

func TestStopLine(t *testing.T) {
	s := StopLine(1, 3, "")
	require.Equal(t, "Page 1 of 3: Enter Next, q Stop ", s)
	require.False(t, strings.HasSuffix(s, "\n"), "the stop line is a prompt, with no line break")
}

// C101: the stop line's widths, trailing space included, as the comments
// on StopLine, Size and PageRows give them: 32 and 34 columns at page 1 of
// 1, 34 and 36 at page 10 of 12. The Stop line fits one row on a 34-column
// screen even at page 10 of 12.
func TestStopLine_Widths(t *testing.T) {
	for _, tc := range []struct {
		page, of int
		skip     string
		cols     int
	}{
		{1, 1, "", 32}, {1, 1, SkipTopics, 34}, {1, 1, SkipChoices, 34},
		{10, 12, "", 34}, {10, 12, SkipTopics, 36}, {10, 12, SkipChoices, 36},
	} {
		require.Len(t, StopLine(tc.page, tc.of, tc.skip), tc.cols, "%d of %d %q", tc.page, tc.of, tc.skip)
	}
	require.NotContains(t, messaging.WrapPrompt(StopLine(10, 12, ""), 34), "\n")
	require.Equal(t, 1, stopRows(StopLine(10, 12, ""), 34, 34))
}

// C101 (owner 2026-12-01: "The buttons should match the text"): one table
// holds a stop's words. Each key in the line is followed by its word from
// StopWords, so the deck's buttons (users.pageChoices) and the telnet line
// say the same thing.
func TestStopLine_WordsComeFromTheOneTable(t *testing.T) {
	for skip, want := range map[string]string{"": "Stop", SkipTopics: "Topics", SkipChoices: "Choose"} {
		enter, q := StopWords(skip)
		require.Equal(t, "Next", enter)
		require.Equal(t, want, q, "%q", skip)
		require.Equal(t, "Page 1 of 3: Enter "+enter+", q "+q+" ", StopLine(1, 3, skip), "%q", skip)
	}
	_, q := StopWords("nowhere")
	require.Equal(t, "Stop", q, "an unknown skip target reads as Stop")
}

// liveReply is a talk reply as the S21 drew it in the live run of
// 2026-11-30 (master c774d4c88; C:/tmp/dogmud-3f-context/paging-research):
// the free lines above the menu (the NPC's words and the hint), the menu's
// lines, and the keep-together units menu.RenderParts gives them (C46). The
// footer is the NoEnter one, "Type a number." (Task 2), where the run showed
// the old two-row "press Enter to leave".
type liveReply struct {
	free  []string
	list  []string
	units []int
}

// tokeUpright is `talk toke` fresh at 38 columns (run-up1.log:48-62, then
// 63-123 for the list): 15 free lines and a 22-row list.
func tokeUpright() liveReply {
	return liveReply{
		free: []string{
			`Crier Toke says, "Hoy yourself! Stand`,
			`close, the throat does the loud part.`,
			`Toke, town crier, both mouths at your`,
			`service. The top one is for talk, the`,
			`low one for distance. Whatever`,
			`happened in the coulee today, I knew`,
			`it yesterday."`,
			`Crier Toke says, "Walk the town with`,
			`me first. After that, I can send you`,
			`down any of the eight trails."`,
			` [Choose Find Your Footing, the line`,
			`marked [!], for a walk around the`,
			`town. Other lines tell you about the`,
			`news and the seven mouths of the`,
			`coulee.]`,
		},
		list: []string{
			`Talking with Crier Toke`,
			``,
			`   1. [!] Find Your Footing`,
			`          Will you show me around the`,
			`          town?`,
			`   2. [*] I'm new here. How do I talk`,
			`          to other people?`,
			`   3. [*] What are the seven mouths of`,
			`          the coulee?`,
			`   4.     How do I get to the Drill`,
			`          Yard?`,
			`   5.     How do I get to the Long`,
			`          Terrace?`,
			`   6.     Where can I find Scout Tarn?`,
			`   7.     How do I get to the Mine`,
			`          Head?`,
			`   8.     What is the news today?`,
			`   9.     How do you speak with two`,
			`          mouths?`,
			`  10.     Leave`,
			``,
			`Type a number.`,
		},
		units: []int{5, 2, 2, 2, 2, 1, 2, 1, 2, 3},
	}
}

// delkUpright is `talk delk` at 38 columns (run-up3.log:564-583): 12 free
// lines and an 8-row list.
func delkUpright() liveReply {
	return liveReply{
		free: []string{
			`Hunter Delk says, "You are not ready`,
			`for the fringe. Go back to Tarn on the`,
			`steppe and learn to read ground first.`,
			`Out here, not seeing the sign is how`,
			`you become the kill. Come find me when`,
			`she says you can track."`,
			`Hunter Delk says, "Learn the hunt`,
			`first. The pack to the south is the`,
			`hard work, and it will wait for you."`,
			` [Return north to Scout Tarn and`,
			`finish her tracking lesson before`,
			`coming to Hunter Delk.]`,
		},
		list: []string{
			`Talking with Hunter Delk`,
			``,
			`  1. [*] How do I rest and cook in the`,
			`         field?`,
			`  2.     What happened to your hands?`,
			`  3.     Leave`,
			``,
			`Type a number.`,
		},
		units: []int{4, 1, 3},
	}
}

// tokeSideways is `talk toke` at 59 columns on the 9-row screen
// (run-side.log:33-42, then 61-98 for the list): 10 free lines and a
// 15-row list.
func tokeSideways() liveReply {
	return liveReply{
		free: []string{
			`Crier Toke says, "Hoy yourself! Stand close, the throat`,
			`does the loud part. Toke, town crier, both mouths at your`,
			`service. The top one is for talk, the low one for distance.`,
			`Whatever happened in the coulee today, I knew it`,
			`yesterday."`,
			`Crier Toke says, "Walk the town with me first. After that,`,
			`I can send you down any of the eight trails."`,
			` [Choose Find Your Footing, the line marked [!], for a walk`,
			`around the town. Other lines tell you about the news and`,
			`the seven mouths of the coulee.]`,
		},
		list: []string{
			`Talking with Crier Toke`,
			``,
			`   1. [!] Find Your Footing`,
			`          Will you show me around the town?`,
			`   2.     I'm new here. How do I talk to other people?`,
			`   3.     What are the seven mouths of the coulee?`,
			`   4.     How do I get to the Drill Yard?`,
			`   5.     How do I get to the Long Terrace?`,
			`   6.     Where can I find Scout Tarn?`,
			`   7.     How do I get to the Mine Head?`,
			`   8.     What is the news today?`,
			`   9.     How do you speak with two mouths?`,
			`  10.     Leave`,
			``,
			`Type a number.`,
		},
		units: []int{4, 1, 1, 1, 1, 1, 1, 1, 1, 3},
	}
}

// parts is r as the pager receives it: its free lines, then its list with
// its units.
func (r liveReply) parts() []Part {
	return []Part{{Lines: r.free}, {Lines: r.list, Units: r.units}}
}

// pagesLive is Pages for r on a reader width columns wide (prompts wrapped
// at the same width) whose screen reports reported rows, following the
// screen, and the index of the page r's list starts on.
func pagesLive(r liveReply, width, reported int) ([][]string, int) {
	return Pages(r.parts(), width, width, reported, 0, false)
}

// pageRows is the screen rows page fills at width.
func pageRows(page []string, width int) int {
	n := 0
	for _, l := range page {
		n += Rows(l, width)
	}
	return n
}

// requireListUnitsWhole fails when a page opens inside one of r's list
// units: between an entry's label and its detail, or on the footer without
// its last entry. pages must hold r's lines in order, a blank line dropped
// only where it would open a page (Cut), and every line once.
func requireListUnitsWhole(t *testing.T, r liveReply, pages [][]string) {
	t.Helper()
	all := append(append([]string{}, r.free...), r.list...)
	opens := map[int]bool{len(r.free): true}
	at := len(r.free)
	for _, n := range r.units {
		at += n
		opens[at] = true
	}
	pos := 0
	for i, p := range pages {
		for pos < len(all) && all[pos] == "" {
			pos++
		}
		require.LessOrEqual(t, pos+len(p), len(all), "page %d runs past the reply", i+1)
		require.Equal(t, all[pos:pos+len(p)], p, "page %d is the reply's next lines", i+1)
		if pos > len(r.free) && !opens[pos] {
			require.Failf(t, "a list entry is split", "page %d opens inside a list unit, at %q", i+1, p[0])
		}
		pos += len(p)
	}
	require.Equal(t, len(all), pos, "every line is on a page")
}

// The fixtures are whole: each list's units add up to its lines.
func TestLiveFixtures_UnitsAddUp(t *testing.T) {
	for name, r := range map[string]liveReply{"toke upright": tokeUpright(), "delk": delkUpright(), "toke sideways": tokeSideways()} {
		n := 0
		for _, u := range r.units {
			n += u
		}
		require.Equal(t, len(r.list), n, name)
	}
}

// The S21 upright: 38 columns, 21 rows, so 19 rows a page. Live, page 1
// ended inside entry 1, between "Will you show me around the" and "town?"
// (run-up1.log:65-67). Option A: Toke's words and the hint fill page 1; the
// list (22 rows) does not fit the 4 rows left, so it starts its own page,
// page 2, and, taller than a page, breaks only between whole entries:
// Leave and the footer close it on page 3.
func TestPages_TokeUprightNeverSplitsAnEntry(t *testing.T) {
	r := tokeUpright()
	pages, list := pagesLive(r, 38, 21)
	requireListUnitsWhole(t, r, pages)
	require.Len(t, pages, 3)
	require.Equal(t, r.free, pages[0])
	require.Equal(t, r.list[:19], pages[1], "the heading and entries 1 to 9: 19 rows")
	require.Equal(t, []string{"  10.     Leave", "", "Type a number."}, pages[2])
	require.Equal(t, 1, list, "the list starts on page 2")
}

// Hunter Delk's 3-entry list (8 rows) fits a page but not the 7 rows left
// under his words. Live, it was split and its footer stood alone on page 2
// (run-up3.log:628-630). Option A: the list moves whole to page 2.
func TestPages_DelksListIsNeverSplit(t *testing.T) {
	r := delkUpright()
	pages, list := pagesLive(r, 38, 21)
	requireListUnitsWhole(t, r, pages)
	require.Equal(t, [][]string{r.free, r.list}, pages)
	require.Equal(t, 1, list)
}

// The S21 sideways (780x304) reports 9 rows. Live, a page was 10 rows
// (pager.MinSize), taller than the screen, so each page scrolled its top
// rows off (run-side.log:60-71: page 2 lost its heading). A page is now 7
// rows: 9 less the stop line and the prompt (C44). Toke's words take pages
// 1 and 2; the list (15 rows) does not fit the 4 rows left on page 2, so it
// starts page 3 and breaks between entries: the heading to entry 4, entries
// 5 to 9, then Leave and the footer.
func TestPages_TokeSidewaysFitsTheNineRowScreen(t *testing.T) {
	r := tokeSideways()
	pages, list := pagesLive(r, 59, 9)
	for i, p := range pages {
		require.LessOrEqual(t, pageRows(p, 59), 7, "page %d: 9 rows less the stop line and the prompt", i+1)
	}
	requireListUnitsWhole(t, r, pages)
	require.Equal(t, [][]string{r.free[:7], r.free[7:], r.list[:7], r.list[7:12], r.list[12:]}, pages)
	require.Equal(t, 2, list, "the list starts its own page, page 3")
}

// cutLines is Cut for free text only, as every reply was cut before plan 3f.
func cutLines(t *testing.T, lines []string, size, width int) [][]string {
	t.Helper()
	pages, list := Cut([]Part{{Lines: lines}}, size, width)
	require.Equal(t, -1, list, "free text holds no list")
	return pages
}

// A part is a list only when its units are each at least a line and add up
// to its lines; anything else is free text (C45).
func TestPart_IsList(t *testing.T) {
	lines := []string{"a", "b", "c"}
	require.False(t, Part{Lines: lines}.IsList(), "no units: free text")
	require.True(t, Part{Lines: lines, Units: []int{2, 1}}.IsList())
	require.False(t, Part{Lines: lines, Units: []int{2}}.IsList(), "units short of the lines")
	require.False(t, Part{Lines: lines, Units: []int{2, 2}}.IsList(), "units past the lines")
	require.False(t, Part{Lines: lines, Units: []int{3, 0}}.IsList(), "an empty unit")
	require.False(t, Part{Units: []int{}}.IsList(), "no lines")
}

// C71: what q skips to follows the reply's last list: none, a talk list's
// topics, or a card's choices (said "q Choose", C99, C101).
func TestSkipTo(t *testing.T) {
	talk := Part{Lines: []string{"Talking", "", "1. Bones", "Type a number."}, Units: []int{3, 1}}
	card := Part{Lines: []string{"Card", "", "1. Accept", "Type a number."}, Units: []int{3, 1}, Card: true}
	free := Part{Lines: []string{"words"}}
	require.Equal(t, "", SkipTo([]Part{free}))
	require.Equal(t, SkipTopics, SkipTo([]Part{free, talk}))
	require.Equal(t, SkipChoices, SkipTo([]Part{free, card}))
	require.Equal(t, SkipChoices, SkipTo([]Part{talk, card}), "the last list decides")
	require.Equal(t, SkipTopics, SkipTo([]Part{card, free, talk}))
	broken := Part{Lines: card.Lines, Units: []int{1}, Card: true}
	require.Equal(t, "", SkipTo([]Part{broken}), "a part that is no list (C45) gives no skip")
}

// Owner ruling 4: a list that does not fit the rows left on a page holding
// the answer starts its own page; there, taller than a page, it breaks only
// between its units. A list that fits the rows left sits under the answer.
func TestCut_AListThatDoesNotFitTheRowsLeftStartsItsOwnPage(t *testing.T) {
	list := Part{Lines: []string{"H", "", "1", "2", "", "F"}, Units: []int{3, 3}}
	pages, at := Cut([]Part{{Lines: []string{"f1", "f2"}}, list, {Lines: []string{"tip"}}}, 5, 80)
	require.Equal(t, [][]string{{"f1", "f2"}, {"H", "", "1"}, {"2", "", "F", "tip"}}, pages)
	require.Equal(t, 1, at)

	pages, at = Cut([]Part{{Lines: []string{"f1", "f2"}}, list, {Lines: []string{"tip"}}}, 10, 80)
	require.Equal(t, [][]string{{"f1", "f2", "H", "", "1", "2", "", "F", "tip"}}, pages, "all of it fits one page")
	require.Equal(t, 0, at)
}

// A unit taller than a page (an entry with a long detail on a short
// screen) starts a new page and is cut by rows there, as free lines are;
// the units around it keep their own pages.
func TestCut_AUnitTallerThanAPageIsCutByRows(t *testing.T) {
	list := Part{Lines: []string{"H", "1", "d1", "d2", "d3", "d4", "Leave"}, Units: []int{1, 5, 1}}
	pages, at := Cut([]Part{{Lines: []string{"free"}}, list}, 3, 80)
	require.Equal(t, [][]string{{"free"}, {"H"}, {"1", "d1", "d2"}, {"d3", "d4", "Leave"}}, pages)
	require.Equal(t, 1, at)
}

// C86: list is the page showing the first entry of the reply's last list.
// A talk list whose heading runs over a page before entry 1: q must land on
// entry 1, not on the heading's page. A card's first entry is in its last
// unit, the choices (C98): q lands on Accept and Leave together.
func TestCut_TheSkipLandsOnTheFirstEntry(t *testing.T) {
	talk := Part{Lines: []string{"Talking", "", "h1", "h2", "h3", "1. Bones", "2. Leave"}, Units: []int{6, 1}}
	pages, at := Cut([]Part{{Lines: []string{"words"}}, talk}, 4, 80)
	require.Equal(t, [][]string{{"words"}, {"Talking", "", "h1", "h2"}, {"h3", "1. Bones", "2. Leave"}}, pages)
	require.Equal(t, 2, at, "the page showing 1. Bones, not page 2 where the list starts")

	card := Part{Lines: []string{"Card", "", "b1", "b2", "", "1. Accept", "2. Leave", "", "Type a number."}, Units: []int{5, 4}, Card: true}
	pages, at = Cut([]Part{{Lines: []string{"words"}}, card}, 7, 80)
	require.Equal(t, [][]string{{"words"}, {"Card", "", "b1", "b2", ""}, {"1. Accept", "2. Leave", "", "Type a number."}}, pages)
	require.Equal(t, 2, at, "the page showing Accept and Leave together")

	// A screen too short for the choices unit (MinScreenRows allows a
	// 3-row page): it is cut by rows, and q lands where Accept is, never
	// on the footer alone (C86, C98; final review round 5).
	pages, at = Cut([]Part{{Lines: []string{"words"}}, card}, 3, 80)
	require.Equal(t, [][]string{{"words"}, {"Card", "", "b1"}, {"b2", ""}, {"1. Accept", "2. Leave", ""}, {"Type a number."}}, pages)
	require.Equal(t, 3, at, "the page showing Accept, not the footer's page")
}

// list is the page showing the first entry of the reply's last list: a
// card, its banner and the talk list it brings back.
func TestCut_ListIsWhereTheLastListStarts(t *testing.T) {
	card := Part{Lines: []string{"Card", "", "1. Accept", "2. Leave", "", "Type a number."}, Units: []int{2, 4}, Card: true}
	talk := Part{Lines: []string{"Talking", "", "1. Bones", "2. Leave", "", "Type a number."}, Units: []int{3, 3}}
	pages, at := Cut([]Part{card, {Lines: []string{"banner"}}, talk}, 6, 80)
	require.Equal(t, [][]string{card.Lines, {"banner"}, talk.Lines}, pages)
	require.Equal(t, 2, at)
}

// C45: a part whose units do not add up is cut as free text, every line
// kept, and is no list.
func TestCut_UnitsThatDoNotAddUpAreFreeText(t *testing.T) {
	pages, at := Cut([]Part{{Lines: []string{"1", "2", "3", "4", "5"}, Units: []int{4}}}, 2, 80)
	require.Equal(t, [][]string{{"1", "2"}, {"3", "4"}, {"5"}}, pages)
	require.Equal(t, -1, at)
}

// A reply with a list reserves the longer stop line: at 32 columns
// "q Topics" wraps to two rows where "q Stop" fits one.
func TestPages_ReservesTheSkipStopLineWhenTheReplyHasAList(t *testing.T) {
	require.Equal(t, 1, stopRows(StopLine(1, 1, ""), 32, 32))
	require.Equal(t, 2, stopRows(StopLine(1, 1, SkipTopics), 32, 32))
	free := make([]string, 30)
	for i := range free {
		free[i] = "x"
	}
	list := Part{Lines: []string{"H", "", "1. a", "", "Type a number."}, Units: []int{3, 2}}
	pages, _ := Pages([]Part{{Lines: free}, list}, 32, 32, 16, 0, false)
	require.Len(t, pages[0], 13, "16 rows less 2 for the topics stop line, less the prompt row")
	plain, _ := Pages([]Part{{Lines: free}}, 32, 32, 16, 0, false)
	require.Len(t, plain[0], 14, "without a list the stop line is one row")
}

// C99, C101: a reply ending on a card reserves the rows of its own stop
// line, "q Choose" (as long as "q Topics", both from the one table): at 33
// columns it takes two rows where "q Stop" fits one.
func TestPages_ACardReservesItsOwnStopLine(t *testing.T) {
	require.Equal(t, 2, stopRows(StopLine(1, 1, SkipChoices), 33, 33))
	require.Equal(t, 1, stopRows(StopLine(1, 1, ""), 33, 33))
	free := make([]string, 30)
	for i := range free {
		free[i] = "x"
	}
	card := Part{Lines: []string{"Card", "", "1. Accept", "2. Topics", "3. Leave", "", "Type a number."}, Units: []int{2, 5}, Card: true}
	pages, _ := Pages([]Part{{Lines: free}, card}, 33, 33, 16, 0, false)
	require.Len(t, pages[0], 13, "16 rows less 2 for the card's stop line, less the prompt row")
	plain, _ := Pages([]Part{{Lines: free}}, 33, 33, 16, 0, false)
	require.Len(t, plain[0], 14, "without a card the stop line is one row")
}

// C71, C99, C101: while a reply's list is still ahead the stop line names
// what q skips to, "q Topics" before a talk list and "q Choose" before a
// card; both fit one row on the S21 upright (38 columns), even at page 10
// of 12.
func TestStopLine_SkipWords(t *testing.T) {
	require.Equal(t, "Page 1 of 3: Enter Next, q Topics ", StopLine(1, 3, SkipTopics))
	require.Equal(t, "Page 1 of 3: Enter Next, q Choose ", StopLine(1, 3, SkipChoices))
	require.Equal(t, 1, stopRows(StopLine(10, 12, SkipTopics), 38, 38))
	require.Equal(t, 1, stopRows(StopLine(10, 12, SkipChoices), 38, 38))
}

// help pagination shows all three stop lines as the pager writes them.
func TestHelp_PaginationShowsEveryStopLine(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "world", "dogmud", "templates", "help", "pagination.template"))
	require.NoError(t, err)
	for _, skip := range []string{"", SkipTopics, SkipChoices} {
		require.Contains(t, string(data), strings.TrimSpace(StopLine(1, 3, skip)))
	}
}
