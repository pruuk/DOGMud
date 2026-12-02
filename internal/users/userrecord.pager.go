package users

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/pager"
)

// heldText is one message of the reply being built: what
// Message_SendMessage would have written, and for a game menu its
// keep-together units (events.Message.Units) and whether it is a card
// (events.Message.Card); nil and false for any other message.
type heldText struct {
	text  string
	units []int
	card  bool
}

// pagerState is one player's reply being built and the pages still to show
// (#842). held collects the messages marked as the reply
// (events.Message.Reply) until the line's InputDone; pages and next are the
// cut reply while the player reads it. Guarded by sessionMu.
type pagerState struct {
	held  []heldText
	pages [][]string
	next  int // index of the next page to show
	// list is the index in pages of the page showing the first entry of
	// the reply's last game menu (pager.Cut, C86), -1 when it holds none
	// (plan 3f option A).
	list int
	stop *PageStop // the stop line now showing; a new one per page shown (plan 3f, C6)
	// skip is what q skips to while page list is still ahead (pager.SkipTo:
	// pager.SkipTopics or pager.SkipChoices), "" when the reply holds no menu.
	skip string
	// listCut is set when q dropped the rest of a reply holding a menu (on
	// the menu's own pages, C42), so the next Enter shows the menu again
	// once (takeListCut, RouteMenuInput; C87). A new reply clears it.
	listCut bool
}

// pagerStopWord is the typed line that drops the waiting pages, or, while a
// talk's list or card lies on a later page, skips to it (Task 2A); the
// deck's Stop, Topics and Choose send it (plan 3f, C14, C71, C99).
const pagerStopWord = `q`

// restopLocked gives the page now showing a new stop (plan 3f, C6): one
// PageStop per page shown, so a touch press bound to an earlier page's stop
// is refused (world.processInput) and a double tap of Next pages once. Its
// SkipTo is skipToLocked as the page is shown: the deck offers Topics or
// Choose in place of Stop (ruling 4, C71, C99). nil when no pages wait. The
// caller holds sessionMu and has just changed the pages or the page
// showing; each caller defers it after its own "nothing waits" return, so a
// call that changes nothing keeps the stop.
func (u *UserRecord) restopLocked() {
	if len(u.pager.pages) == 0 {
		u.pager.stop = nil
		return
	}
	u.pager.stop = &PageStop{Page: u.pager.next, Of: len(u.pager.pages), SkipTo: u.skipToLocked()}
}

// HoldReply keeps one message of the reply being built. text is what
// Message_SendMessage would have written, without its line-erase prefix;
// units and card are a game menu's (events.Message.Units and .Card), nil
// and false for any other message.
func (u *UserRecord) HoldReply(text string, units []int, card bool) {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	u.pager.held = append(u.pager.held, heldText{text: text, units: units, card: card})
}

// EndReply ends the reply being built and returns the text to write now:
// the whole reply when it fits a page (counting after blank lines at page
// edges are dropped, so there is never a "page 1 of 1"), when paging is off,
// while the player is in combat (owner ruling 2026-11-18), while a prompt
// question is open (the question is the prompt and takes the typed line, so a
// stop line would hide it), or on a connection to the AI port (an agent's
// next command is rarely Enter, so a stop would drop the rest); otherwise the
// first page, with the rest kept for RoutePagerInput. "" when nothing was
// held, which leaves any waiting pages alone. A reply with text replaces
// waiting pages. A page is measured in screen rows at the reader's width
// (PagerWidth), so a line the client wraps counts for each row it fills, and
// the stop line's own rows are reserved (owner ruling 6), as it is drawn:
// word wrapped at WrapWidth like every prompt (CommandPromptBody). A game
// menu in the reply is never split inside an entry, sits under the lines
// above it when it fits the rows left, and else starts its own page
// (pager.Cut, plan 3f option A).
func (u *UserRecord) EndReply() string {
	height := u.ClientSettings().Display.GetScreenHeight()
	width := u.PagerWidth()
	wrapWidth := u.WrapWidth()
	off := u.PageSize == pager.SettingOff || u.onAIPort()
	fighting := u.Character != nil && u.Character.IsInCombat()
	asking := u.questionOpen()

	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	held := u.pager.held
	u.pager.held = nil
	text := joinHeld(held)
	if text == `` {
		return ``
	}
	u.clearPagesLocked()
	defer u.restopLocked()
	if off || fighting || asking {
		return text
	}
	parts := u.replyParts(held)
	pages, list := pager.Pages(parts, width, wrapWidth, height, u.PageSize, u.ScreenReader)
	if len(pages) <= 1 {
		return text
	}
	u.pager.pages, u.pager.next, u.pager.list, u.pager.skip = pages, 1, list, pager.SkipTo(parts)
	return pager.Join(pages[0])
}

// joinHeld is the held reply's text, every message in order.
func joinHeld(held []heldText) string {
	var b strings.Builder
	for _, h := range held {
		b.WriteString(h.text)
	}
	return b.String()
}

// replyParts turns the held messages into the pager's parts. Each run of
// free text is joined and split into lines as one part, exactly as the
// whole reply was before plan 3f; each game menu is a part of its own with
// its units and card flag. A menu whose units do not add up to its lines
// (pager.Part's IsList) is joined to the free text and logged once for the
// reply (C45): a renderer that drifted from its units is a bug, and the
// reply still reads in full.
func (u *UserRecord) replyParts(held []heldText) []pager.Part {
	var parts []pager.Part
	var free strings.Builder
	flush := func() {
		if free.Len() > 0 {
			parts = append(parts, pager.Part{Lines: pager.Lines(free.String())})
			free.Reset()
		}
	}
	broken := 0
	for _, h := range held {
		if h.units != nil {
			p := pager.Part{Lines: pager.Lines(h.text), Units: h.units, Card: h.card}
			if p.IsList() {
				flush()
				parts = append(parts, p)
				continue
			}
			broken++
		}
		free.WriteString(h.text)
	}
	flush()
	if broken > 0 {
		mudlog.Warn("Pager", "userId", u.UserId, "error", "a menu's units do not add up to its lines; paged as free text", "menus", broken)
	}
	return parts
}

// clearPagesLocked drops the waiting pages and forgets a cut menu. The
// caller holds sessionMu.
func (u *UserRecord) clearPagesLocked() {
	u.pager.pages, u.pager.next, u.pager.list, u.pager.skip = nil, 0, -1, ``
	u.pager.listCut = false
}

// takeListCut reports whether q cut the last reply's menu short (C87) and
// forgets it, so the menu is shown again only once.
func (u *UserRecord) takeListCut() bool {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	cut := u.pager.listCut
	u.pager.listCut = false
	return cut
}

// skipToLocked is what q skips to now: "" when the page showing the first
// entry of the reply's menu is not still ahead, else pager.SkipChoices when the reply's last
// menu is a card and pager.SkipTopics otherwise (C71). On the menu's own
// pages it is "", so q drops the rest as before (C42). The caller holds
// sessionMu.
func (u *UserRecord) skipToLocked() string {
	if len(u.pager.pages) == 0 || u.pager.list < u.pager.next {
		return ``
	}
	return u.pager.skip
}

// PagerWidth is the width in columns the reader's screen shows a line at,
// which the pager counts rows against (owner ruling 6): a web client's
// reported columns, a telnet client's reported width (NAWS, or the cursor
// position report, which sets Display.ScreenWidth without NAWSReported), and
// otherwise WrapWidth, the width the server wraps to. A connection starts at
// connections.DefaultScreenWidth, so a telnet width equal to it is taken as
// not reported.
func (u *UserRecord) PagerWidth() int {
	if cols, ok := u.reportedScreenWidth(); ok {
		return cols
	}
	return u.WrapWidth()
}

// reportedScreenWidth is the width in columns the reader's client reported
// and whether it reported one (connections.ReportedScreenWidth, the one rule
// the pager, the wrap width and the prompt record share).
func (u *UserRecord) reportedScreenWidth() (int, bool) {
	return connections.ReportedScreenWidth(u.connectionId)
}

// PageRows is the page size in screen rows the pager uses for this reader
// now, for `set pagesize` to report: the page of a reply without a menu
// (pager.Size). A reply with a menu reserves the longer "q Topics" or "q
// Choose" stop line (C101: 34 columns at page 1 of 1, two more than "q
// Stop"), which takes a second row only on a screen under 34 columns, so
// there its page is a row shorter (plan 3f C73). 0 when paging is off.
func (u *UserRecord) PageRows() int {
	n, _ := pager.Size(u.ClientSettings().Display.GetScreenHeight(), u.PagerWidth(), u.WrapWidth(), u.PageSize, u.ScreenReader)
	return n
}

// onAIPort reports whether the player's connection came in on the AI port
// (connections.ConnAI), as AI players and the playtest harness do. The
// connection decides, not the account's IsAI flag, which only warns at login
// when the two disagree.
func (u *UserRecord) onAIPort() bool {
	cd := connections.Get(u.ConnectionId())
	return cd != nil && cd.ConnType() == connections.ConnAI
}

// questionOpen reports whether a prompt has a question waiting for an answer.
func (u *UserRecord) questionOpen() bool {
	u.sessionMu.Lock()
	p := u.activePrompt
	u.sessionMu.Unlock()
	return p != nil && p.GetNextQuestion() != nil
}

// PagesWaiting reports whether a reply has pages still to show.
func (u *UserRecord) PagesWaiting() bool {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	return len(u.pager.pages) > 0
}

// pagerStopLine is the prompt while pages wait, or "". It names what q
// skips to while the page showing a reply's menu's first entry is still ahead
// (skipToLocked).
func (u *UserRecord) pagerStopLine() string {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	if len(u.pager.pages) == 0 {
		return ``
	}
	return pager.StopLine(u.pager.next, len(u.pager.pages), u.skipToLocked())
}

// RoutePagerInput reads a typed line while pages wait (owner ruling
// 2026-11-18): Enter shows the next page (out); q drops the rest, or, while
// the page showing a reply's menu's first entry is still ahead, shows that page and
// skips the rest of the answer (owner ruling 2026-11-30, option A); both
// are consumed. On the menu's own pages q drops the rest (C42) and marks
// the menu cut (listCut), so the next Enter shows it again once (C87);
// `leave`, a number or any command works throughout. Any other
// line drops the rest and is not consumed, so it reaches the open menu or
// runs as a command. With no pages waiting nothing is consumed. While a
// prompt question is open nothing is consumed and the pages are left as
// they are, so the line answers the question.
func (u *UserRecord) RoutePagerInput(line string) (out string, consumed bool) {
	if u.questionOpen() {
		return ``, false
	}
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	if len(u.pager.pages) == 0 {
		return ``, false
	}
	defer u.restopLocked()
	trimmed := strings.TrimSpace(line)
	if trimmed == `` {
		page := u.pager.pages[u.pager.next]
		u.pager.next++
		if u.pager.next >= len(u.pager.pages) {
			u.clearPagesLocked()
		}
		return pager.Join(page), true
	}
	if strings.EqualFold(trimmed, pagerStopWord) && u.skipToLocked() != `` {
		page := u.pager.pages[u.pager.list]
		u.pager.next = u.pager.list + 1
		if u.pager.next >= len(u.pager.pages) {
			u.clearPagesLocked()
		}
		return pager.Join(page), true
	}
	isQ := strings.EqualFold(trimmed, pagerStopWord)
	hadList := u.pager.list >= 0
	u.clearPagesLocked()
	// q on a menu's own pages cut the menu short: the next Enter shows it
	// again (C87). Any other line goes on to the menu or runs as a command.
	u.pager.listCut = isQ && hadList
	return ``, isQ
}

// FlushPagesInCombat returns every waiting page as one text and clears them
// when the player is in combat, so a fight never sits behind a stop (owner
// ruling 2026-11-18). "" otherwise.
func (u *UserRecord) FlushPagesInCombat() string {
	if u.Character == nil || !u.Character.IsInCombat() {
		return ``
	}
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	if len(u.pager.pages) == 0 {
		return ``
	}
	defer u.restopLocked()
	var rest []string
	for _, p := range u.pager.pages[u.pager.next:] {
		rest = append(rest, p...)
	}
	u.clearPagesLocked()
	return pager.Join(rest)
}
