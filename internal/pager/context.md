# pager: Package Documentation

## Purpose

`internal/pager` cuts a long reply into pages that fit the reader's screen
(#842, spec `docs/superpowers/specs/completed/2026-11-18-general-pager-design.md`). It
is pure: no I/O, no locks, no state. `internal/users` keeps a player's
pages (`userrecord.pager.go`) and `internal/hooks` sends them.

## Surface

Pages are measured in screen rows at the reader's width (owner ruling 6):
a line the client wraps counts for each row it fills.

- `Rows(line, width) int`: the rows a line fills: visible width (ANSI
  escape sequences removed with the shared `term.EscapeSeqRe`, wide
  characters two columns, via `go-runewidth`) divided by `width`, rounded
  up, at least 1. A width below 1 counts one row.
- `Size(reported, width, wrapWidth, setting int, screenReader bool) (int, bool)`:
  the page size in rows and whether paging is on. `setting` is
  `UserRecord.PageSize`: `SettingOff` (-1) turns paging off, a positive
  number is the size (clamped to `MinSize` (10) .. `MaxSize` (200), the
  range `set pagesize` accepts), 0 follows the screen. With no setting a
  screen reader account gets `ScreenReaderSize` (20). Following the screen
  a page is the reported height (read as at least `MinScreenRows`, 4) less
  the rows the stop line fills as drawn, less 1 for the prompt, at least 1
  and at most `MaxSize`. There is no 10-row floor there (plan 3f C44): the
  sideways S21 reports 9 rows and gets 7-row pages, where a floor made each
  page taller than the screen. `MinScreenRows` is also the floor
  `users.StoreReportedRows` clamps a web client's reported height to (a
  telnet NAWS height is stored as sent and read here as at least
  `MinScreenRows`). `Size` measures the "q Stop" line (32 columns
  at page 1 of 1); a reply with a list reserves its own longer line
  (`Pages`; "q Topics" and "q Choose" are both 34 columns at page 1 of 1),
  a row more under 34 columns (C73, C99, C101;
  `TestPages_ACardReservesItsOwnStopLine`).
- The stop line's rows (unexported `stopRows`): `StopLine` word wrapped at
  `wrapWidth` by `messaging.WrapPrompt`, as `users.CommandPromptBody` wraps
  every prompt, each wrapped line counting its `Rows` at `width`. So a word
  wrap that needs a row more than the columns alone, a wrap narrower than
  the screen (`set linewidth`) and a wrap wider than it (the 30-column floor
  on a narrower telnet screen) are all counted as drawn.
- `Part{Lines []string; Units []int; Card bool}`: one stretch of a reply.
  `Units` is a game menu's keep-together units (`menu.RenderParts`, carried
  by `events.Message.Units`): the line counts, in order, of the stretches
  that must share a page. nil is free text. `Card` marks a card
  (`events.Message.Card`). `IsList()` is true when the units are each a
  line or more and add up to the lines; any other part is cut as free text
  (C45).
- `SkipTo(parts) string`: what q skips to in such a reply: "" with no list,
  `SkipChoices` ("choices") when the last list is a card, else `SkipTopics`
  ("topics") (C71). `StopLine` says `SkipChoices` as "q Choose" (C99, C101).
- `Pages(parts, width, wrapWidth, reported, setting, screenReader) ([][]string, int)`:
  `Size` then `Cut`, cut again with more rows reserved when the reply's own
  stop line ("page 10 of 12", with its skip word) fills more rows than
  "page 1 of 1". Returns `Cut`'s list index too. nil and -1 when paging is
  off. `internal/users` calls this.
- `Lines(text) []string`: sent text as screen lines; the final line break
  does not add an empty line.
- `Cut(parts, size, width) ([][]string, int)`: pages of at most `size` rows,
  each line counting its `Rows`, and the index of the page showing the
  first entry of the reply's last list, the page the unit holding that entry
  ends on (a talk list's first unit; a card's last, its choices), so q
  lands on the choices (C86, C98; -1 when none). One cutter for every reply
  (plan 3f C39).
  Free text fills pages line by line, a line taller than a page getting one
  of its own, exactly as before plan 3f. A list that does not fit the rows
  left on a page already holding lines starts its own page; one that fits
  sits under them. A list taller than a page breaks only between its units;
  a unit taller than a page starts a new page and is cut by rows there. No
  page starts with a blank line (leading blanks are dropped, page 1
  included). Pinned by `TestCut`,
  `TestCut_AListThatDoesNotFitTheRowsLeftStartsItsOwnPage`,
  `TestCut_AUnitTallerThanAPageIsCutByRows`,
  `TestCut_TheSkipLandsOnTheFirstEntry`,
  `TestCut_ListIsWhereTheLastListStarts`,
  `TestCut_UnitsThatDoNotAddUpAreFreeText`, and on the live talk fixtures
  (Toke upright and sideways, Delk) by `TestPages_TokeUprightNeverSplitsAnEntry`,
  `TestPages_DelksListIsNeverSplit` and
  `TestPages_TokeSidewaysFitsTheNineRowScreen`.
- `Join(page) string`: the text to send for a page, ending with a colour
  reset so a colour left open does not reach the stop line.
- `StopWords(skipTo string) (enter, q string)`: a page stop's two words
  from the one table (`stopWords`, plan 3f C101, owner 2026-12-01: "The
  buttons should match the text"): Next for Enter, and for q Stop (skipTo
  ""), Topics (`SkipTopics`) or Choose (`SkipChoices`); an unknown skipTo
  reads as "". `StopLine` builds the telnet line from it and
  `users.pageChoices` labels the deck's buttons from it, so nothing else
  spells those words (`TestStopLine_WordsComeFromTheOneTable`, and
  `TestPageChoices_WordsAreTheStopLinesWords` in `internal/users`).
- `StopLine(page, of int, skipTo string) string`: the prompt while pages
  wait, each key followed by its `StopWords` word: "Page 1 of 3: Enter
  Next, q Stop " with `skipTo` "", or, while the page showing a reply's
  list's first entry is still ahead, "Page 1 of 3: Enter Next, q Topics "
  before a talk list, or "... q Choose " before a card. Widths, trailing
  space included (`TestStopLine_Widths`): 32 with Stop and 34 with Topics
  or Choose at page 1 of 1, 34 and 36 at page 10 of 12, so every form is
  one row on the S21's 38 (C99, C101). q then skips to that page
  (`users.RoutePagerInput`, C71). `Pages` reserves the rows of whichever
  line the reply shows. One trailing space,
  where the cursor sits. No line break of its own, so clients treat it as a
  prompt; `users.CommandPromptBody` word wraps it like any prompt.

The caller supplies the widths: `width` is `UserRecord.PagerWidth` (a web
client's reported columns, a telnet client's NAWS width, else `WrapWidth`)
and `wrapWidth` is `UserRecord.WrapWidth`, the width the stop line is
wrapped at. The package imports `internal/messaging` (for `WrapPrompt`) and
`internal/term` (for `EscapeSeqRe`); neither imports it back.
