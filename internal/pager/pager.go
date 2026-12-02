// Package pager cuts a long reply into pages that fit a reader's screen
// (#842). It is pure: no I/O and no state. internal/users keeps the pages
// and internal/hooks sends them.
package pager

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/mattn/go-runewidth"
)

const (
	// SettingOff is the saved page size that turns paging off
	// (UserRecord.PageSize; 0 follows the screen).
	SettingOff = -1
	// ScreenReaderSize is the page size, in rows, of a screen reader account
	// with no setting of its own: long enough for a menu and its NPC's
	// words, short enough to reach the choices without a long wait.
	ScreenReaderSize = 20
	// MinSize is the smallest page a setting may ask for: `set pagesize`
	// and a saved UserRecord.PageSize. A page that follows the screen has no
	// such floor; it is the screen less the stop line and the prompt (plan
	// 3f C44).
	MinSize = 10
	// MinScreenRows is the fewest rows a screen counts as. A smaller report
	// (a web client's rows, users.StoreReportedRows; a telnet NAWS height,
	// stored unclamped) is read as this many, so a page that follows the
	// screen always holds a row or more.
	MinScreenRows = 4
	// MaxSize is the largest page a setting or a report may ask for.
	MaxSize = 200
	// SkipTopics is what q skips to while the page showing the first entry
	// of a reply's talk list is still ahead (plan 3f C71, C86; SkipTo picks
	// it). StopLine says it as "q Topics" (stopWords, C101).
	SkipTopics = "topics"
	// SkipChoices is what q skips to while the page showing a card's
	// choices is still ahead (plan 3f C71, C86; SkipTo picks it). StopLine
	// says it as "q Choose" (owner ruling C99; stopWords, C101).
	SkipChoices = "choices"
	// promptRows is the row a page leaves under the stop line for the
	// cursor the player types at.
	promptRows = 1
	// resetColour ends a page, so a colour opened on its last line does not
	// run into the stop line.
	resetColour = "\x1b[0m"
)

// Part is one stretch of a reply for Cut: its screen lines and, for a game
// menu, its keep-together units (menu.RenderParts, events.Message.Units):
// the line counts, in order, of the stretches that must share a page. Units
// nil is free text: every line is its own unit, so a page may end after any
// line. Card marks a menu that is a card (events.Message.Card).
type Part struct {
	Lines []string
	Units []int
	Card  bool
}

// IsList reports whether p is a menu Cut keeps together: it has units, each
// a line or more, adding up to its lines. A part whose units do not add up
// is cut as free text (plan 3f C45).
func (p Part) IsList() bool {
	if len(p.Units) == 0 {
		return false
	}
	n := 0
	for _, u := range p.Units {
		if u < 1 {
			return false
		}
		n += u
	}
	return n == len(p.Lines)
}

// SkipTo is the word StopLine gives q in a reply of parts while its list's
// first page is still ahead: "" when the reply holds no list, SkipChoices
// when its last list is a card, SkipTopics otherwise (C71).
func SkipTo(parts []Part) string {
	skip := ""
	for _, p := range parts {
		if !p.IsList() {
			continue
		}
		skip = SkipTopics
		if p.Card {
			skip = SkipChoices
		}
	}
	return skip
}

// Rows is the number of screen rows line fills on a reader width columns
// wide (owner ruling 6): its visible width (escape sequences removed with
// term.EscapeSeqRe, a wide character counted as two columns) divided by the
// width, rounded up, and at least 1, so a blank line is a row. A width below
// 1 counts every line as one row.
func Rows(line string, width int) int {
	if width < 1 {
		return 1
	}
	cols := runewidth.StringWidth(term.EscapeSeqRe.ReplaceAllString(line, ``))
	return max(1, (cols+width-1)/width)
}

// rowsOf is the screen rows lines fill at width (Rows, added up).
func rowsOf(lines []string, width int) int {
	n := 0
	for _, l := range lines {
		n += Rows(l, width)
	}
	return n
}

// Size is the page size in screen rows for a reader and whether paging is
// on. setting is UserRecord.PageSize: SettingOff, 0 to follow the screen, or
// a size. reported is the screen's height in rows, width its width in
// columns, and wrapWidth the width prompts are word wrapped at
// (UserRecord.WrapWidth). A setting is clamped to MinSize..MaxSize; a screen
// reader with no setting gets ScreenReaderSize. Following the screen, a page
// is the height (at least MinScreenRows) less the rows the wrapped stop
// line fills (stopRows, as "page 1 of 1" with no skip word; Pages reserves a
// longer one) and less the prompt's row, at least 1 and at most MaxSize
// (plan 3f C44).
func Size(reported, width, wrapWidth, setting int, screenReader bool) (int, bool) {
	return sizeFor(reported, stopRows(StopLine(1, 1, ""), width, wrapWidth), setting, screenReader)
}

// stopRows is the screen rows the stop line stop fills as the player sees it:
// word wrapped at wrapWidth by messaging.WrapPrompt, as
// users.CommandPromptBody wraps every prompt, on a reader width columns wide.
// Each wrapped line counts its own Rows, so a word wrap that needs a row more
// than the columns alone would, a wrap narrower than the screen (set
// linewidth) and a wrap wider than it (the 30-column floor on a narrower
// telnet screen) are all counted as drawn.
func stopRows(stop string, width, wrapWidth int) int {
	rows := 0
	for line := range strings.SplitSeq(messaging.WrapPrompt(stop, wrapWidth), "\n") {
		rows += Rows(line, width)
	}
	return rows
}

// sizeFor is Size with the stop line's rows given.
func sizeFor(reported, stopRows, setting int, screenReader bool) (int, bool) {
	switch {
	case setting == SettingOff:
		return 0, false
	case setting > 0:
		return min(max(setting, MinSize), MaxSize), true
	case screenReader:
		return ScreenReaderSize, true
	default:
		n := max(reported, MinScreenRows) - stopRows - promptRows
		return min(max(n, 1), MaxSize), true
	}
}

// Pages cuts a reply's parts into pages for a reader width columns wide,
// whose prompts wrap at wrapWidth, and whose screen is reported rows high
// (Size and Cut), and returns with them the index of the page showing the
// first entry of the reply's last list (Cut, C86; -1 when it holds none).
// The stop line names the page
// count and, in a reply with a list, what q skips to (StopLine, SkipTo), so
// the rows reserved are those of the line the reply shows; when the page
// count makes it fill more rows than "page 1 of 1", the parts are cut again
// with those rows reserved. nil and -1 when paging is off.
func Pages(parts []Part, width, wrapWidth, reported, setting int, screenReader bool) ([][]string, int) {
	skip := SkipTo(parts)
	reserved := stopRows(StopLine(1, 1, skip), width, wrapWidth)
	for {
		n, on := sizeFor(reported, reserved, setting, screenReader)
		if !on {
			return nil, -1
		}
		pages, list := Cut(parts, n, width)
		need := stopRows(StopLine(len(pages), len(pages), skip), width, wrapWidth)
		if need <= reserved {
			return pages, list
		}
		reserved = need
	}
}

// Lines splits sent text into its screen lines. The text's own final line
// break does not make an extra empty line.
func Lines(text string) []string {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// cutter lays a reply out page by page for Cut.
type cutter struct {
	size, width int
	pages       [][]string
	page        []string // the page being filled
	rows        int      // the rows page fills
	list        int      // the page showing the last list's first entry, -1 none
}

// add lays lines on the page being filled, starting a new page when they
// do not fit the rows left. A blank line that would open a page is dropped.
func (c *cutter) add(lines []string) {
	r := rowsOf(lines, c.width)
	if c.rows > 0 && c.rows+r > c.size {
		c.flush()
	}
	if c.rows == 0 {
		if lines = dropLeadingBlanks(lines); len(lines) == 0 {
			return
		}
		r = rowsOf(lines, c.width)
	}
	c.page = append(c.page, lines...)
	c.rows += r
}

// flush closes the page being filled, if it holds anything.
func (c *cutter) flush() {
	if len(c.page) > 0 {
		c.pages = append(c.pages, c.page)
		c.page, c.rows = nil, 0
	}
}

// dropLeadingBlanks is lines without the blank lines it opens with.
func dropLeadingBlanks(lines []string) []string {
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	return lines
}

// Cut cuts a reply's parts into pages of at most size screen rows on a
// reader width columns wide, each line counting the rows it fills (Rows),
// and returns the index of the page showing the first entry of the reply's
// last list: the page holding the last line of the unit with the first
// entry (a talk list's first unit, C46; a card's last, its choices, C98),
// so q lands where the choices begin even when a heading and body run over
// a page first (C86); -1 when the reply holds no list. One cutter for every reply
// (plan 3f C39):
//   - free text fills pages line by line, a line taller than a page getting
//     a page of its own; a reply of free text alone is cut exactly as before
//     plan 3f;
//   - a list (Part.IsList) that does not fit the rows left on a page that
//     already holds lines starts its own page; one that fits sits under the
//     lines above it (owner ruling 2026-11-30, option A);
//   - a list taller than a page breaks only between its units, each unit
//     starting a new page when it does not fit the rows left;
//   - a unit taller than a page starts a new page and is cut by rows there.
//
// A blank line that would open a page, the first included, is dropped, so
// no page starts with a blank line.
func Cut(parts []Part, size, width int) ([][]string, int) {
	c := &cutter{size: max(size, 1), width: width, list: -1}
	for _, p := range parts {
		if !p.IsList() {
			for i := range p.Lines {
				c.add(p.Lines[i : i+1])
			}
			continue
		}
		if c.rows > 0 && c.rows+rowsOf(p.Lines, width) > c.size {
			c.flush() // the list does not fit under the answer: its own page
		}
		// The unit holding the first entry: a talk list's first (C46), a
		// card's last, its choices (C98).
		first := 0
		if p.Card {
			first = len(p.Units) - 1
		}
		at := 0
		for k, n := range p.Units {
			u := p.Lines[at : at+n]
			at += n
			if rowsOf(u, width) <= c.size {
				c.add(u)
				if k == first {
					// The whole unit sits on this page, so it shows the
					// first entry: q skips to it (C86).
					c.list = len(c.pages)
				}
				continue
			}
			c.flush() // a unit taller than a page: a new page, cut by rows
			for i := range u {
				c.add(u[i : i+1])
				// A talk list's first entry ends its unit; a card's
				// choices unit opens with Accept, so on a screen too
				// short for the whole unit q lands where Accept is,
				// never on the footer alone (C86, C98).
				if k == first && ((p.Card && i == 0) || (!p.Card && i == len(u)-1)) {
					c.list = len(c.pages)
				}
			}
		}
	}
	c.flush()
	return c.pages, c.list
}

// Join is the text to send for a page.
func Join(page []string) string {
	return strings.Join(page, "\n") + "\n" + resetColour
}

// stopWords is the one table of a page stop's words (plan 3f C101, owner
// 2026-12-01: "The buttons should match the text"): the word for Enter,
// keyed by stopEnter, and for q, keyed by what q skips to (SkipTopics,
// SkipChoices, or "" when q drops the rest). StopLine builds the telnet
// line from it and users.pageChoices labels the deck's buttons from it
// (StopWords), so nothing else spells these words.
var stopWords = map[string]string{
	stopEnter:   "Next",
	"":          "Stop",
	SkipTopics:  "Topics",
	SkipChoices: "Choose",
}

// stopEnter is stopWords' key for Enter's word. It is no skip target.
const stopEnter = "enter"

// StopWords is a page stop's two words from the one table (stopWords):
// Enter's (Next) and q's for skipTo (Topics, Choose, or Stop when q drops
// the rest; an unknown skipTo reads as "").
func StopWords(skipTo string) (enter, q string) {
	q, ok := stopWords[skipTo]
	if !ok || skipTo == stopEnter {
		q = stopWords[""]
	}
	return stopWords[stopEnter], q
}

// StopLine is the prompt shown while pages wait: page is the page just
// shown (from 1), of the number of pages. Plain words ("1 of 3", never
// "1/3"), so a screen reader reads it as it is. skipTo is "" when q drops
// the rest, or what q skips to while the page showing a reply's list's
// first entry is still ahead (plan 3f C71, C86). Each key is followed by
// its word from StopWords, the deck's button words (C101): "Page 1 of 3:
// Enter Next, q Topics " (or "q Choose ", "q Stop "). At page 1 of 1 the
// line is 32 columns with Stop and 34 with Topics or Choose; at page 10 of
// 12 it is 34 and 36, so it is one row on the S21's 38 columns
// (TestStopLine_Widths). The single trailing space is where the cursor
// sits.
func StopLine(page, of int, skipTo string) string {
	enter, q := StopWords(skipTo)
	return fmt.Sprintf("Page %d of %d: Enter %s, q %s ", page, of, enter, q)
}
