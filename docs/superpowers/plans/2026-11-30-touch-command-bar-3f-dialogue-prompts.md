# Touch command bar, plan 3f: dialogue, prompts and the pager's stop (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Revised again 2026-12-01 after Malia's S21 check (C103, C104; owner: "step 10, yes fix both"):** a question that wants typing greys the deck the player had before it instead of showing an empty grid, and a marked choice's button reads `1 [!]`, as its text line does.

**Revised 2026-12-01 after the owner's S21 test of PR #980 (C100 to C102):** a card's text and its deck are the same three entries (1 Accept, 2 Topics, 3 Leave; no hidden entry, no deck-only word), the stop line's words and the page buttons come from one table ("Page 1 of 3: Enter Next, q Topics"), and Leave prints "You end your talk with <name>.". The Goal and Architecture below, and Tasks 1, 2 and 2A, are kept as they were written and built; where they speak of a hidden farewell, `DeckLabel` or "q for topics", C100 to C102 rule.

**Goal:** On a phone, talking and answering work by touch. Talking to an NPC turns the deck into the conversation's choices (numbered topics with their marks, Leave after them); an offer or sale card shows ‹Topics, Accept and Leave, where the deck's Leave ends the talk; a question with choices (a lock to pick, a guild invite, the character menu, every builder menu) shows its answers as buttons; a question that wants typing greys the deck with "Type your answer"; and a reply long enough to page shows Next and Stop (Next and Topics while a talk's list lies ahead). On every client a talk's topic list is never split across pages, q skips to it, Enter never leaves a talk, and pages fit the real screen (owner rulings 4 and 5, 2026-11-30); apart from those, telnet, Mudlet and the desktop see exactly today's text. Malia tests it on her Samsung S21.

**Architecture:** The deck's choice states (prompt, pages, dialogue) are drawn from `Char.Buttons.top`, not from levels: the server sends every choice with its list position, an optional back-slot button (‹Topics) and pinned entries (Leave), and the client pages the list as it pages a level, keeping a pinned entry in one cell. Each choice id is issued by the existing `buttons.IssueMenu` for one owner object: the open game menu, the prompt question's menu (P29), or the page stop now showing; the owner travels with the press in a new `events.Input.Owner`, and `processInput` refuses a press whose owner is no longer open before any routing, so a late tap never answers a later question or pages a later reply. A press's line is what typing would send (the entry's number, or `""`/`q` at a page stop), so every existing rule (menu resolve, prompt answer, pager) runs unchanged. `internal/menu` gains hidden and back-slot entries so the cards can offer the deck's Leave without changing their text (D29). The deck is re-sent after every input and on `MenuChanged`, so a card replacing the list reaches the client at once.

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, guards in `internal/guards`; plain browser JS (no build), CSS, Node jstests (`tools/jstest`, `tools/webclient-tests`), headless Edge (`tools/webshot/live-shot.js`).

**Spec:** `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (revision 5, owner approved; issue #779, epic #783): section 8 (with the pager's stop, #976, owner 2026-11-30), section 5's prompt and dialogue states, section 6's dialogue and prompt ids, R3, R4, R5, D25, D27, D28, D29, D30, D31, P17 (its prompt half), P24, P29, and guards 1 (talk list of 14 topics, card, two-question prompt), 4 (paging keeps Leave's cell) and 8. Plans 3a-1 (#969) and 3a-2 (#975) built the protocol, `internal/buttons`, Interact and the client. **Approved mockup:** `.superpowers/brainstorm/60407-1795806027/content/final-review.html` section 4 and `dialogue-deck-v2.html` (R20; gitignored, so read them in the main checkout `C:/Users/Calabe Davis/workspace/DOGMud/.superpowers/...`, never in the worktree).

**Branch.** Worktree `C:/tmp/dogmud-touch-3f`, branch `feature/touch-command-bar-3f` from `master` at `c774d4c88` or later:

```bash
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add -b feature/touch-command-bar-3f C:/tmp/dogmud-touch-3f master
```

Every commit below builds and passes its tests. Record the worktree path in the session handoff (it keeps `C:/tmp/dogmud-touch-3f` alive through the sweep).

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3). Never run bare `python` without a script.
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs, commit messages or player text. Player text (labels, aria, notes, patch notes) follows the `dogmud-player-copy` skill: plain words, no raw numbers beyond a page count, no antithesis phrasing.
- Every task that changes production Go runs `go test . ./internal/guards/ -count=1` before its commit, plus its own packages.
- A new test is trusted only after it was seen red: every task has a sabotage step. Restore the exact line afterwards and re-run.
- Before every commit: `gofmt -l internal/ modules/ *.go` prints nothing, and `bash tools/lint.sh` reports `0 issues.` (godoclint wants a doc comment on unexported names too).
- JS tests run as `node tools/jstest/<file>` and `node tools/webclient-tests/<file>`; any task touching `.js` also runs `node --check` on each changed file.
- The guard `TestNoStringOrDataSaysBuff` refuses the word "buff" in Go strings and data.
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- New usercommands tests register `t.Cleanup(seedAllRegistries())`, never `defer cleanup()`.
- Code in this plan was written against the source read on 2026-11-30 but never compiled. Where a step says "check first", read the named lines before pasting; where the compiler disagrees with a snippet, the compiler wins and the step's intent stands.

---

## Facts verified against source (2026-11-30, read on master at c774d4c88)

Read by three read-only survey passes (dialogue, prompts and input, client) in chunks under 400 lines, and spot-checked by the controller from source the same day (marked ✓: `IssueMenu`/`ResolveMenu`, `Signature`, the `processInput` routing, `questionOpen`, `menu.Entry`/`Menu`, both card constructors). Negatives name the search that could have found the thing. Numbered E1 onwards so they never collide with the spec's F numbers or 3a-2's F numbers.

### The menu primitive and the talk (`internal/menu`, `internal/conversation`, `internal/dialogue`)

| # | Fact | Where |
|---|---|---|
| E1 ✓ | `Entry{Id, Marker, Label, Detail, Dim, Aliases}`; `Menu{Heading, Body, Entries, Leave, Default, Footer, Columns, Prefix, AcceptText, LeaveAliases}`; no id, hidden or deck field on either | `internal/menu/menu.go:35-63` |
| E2 ✓ | `all()` appends `Entry{Label: m.Leave}` (empty `Id`) when `Leave` is set; `Render` and `Resolve` both number from `all()` | `menu.go:66-73`; `resolve.go:35, 60-69` |
| E3 | Render: two spaces, `<ansi fg="command">%*d.</ansi>`, a space, the marker (`<ansi fg="yellow-bold">[!]</ansi>` padded to 4, or 4 spaces), `<ansi fg="menu-label">label</ansi>` (`fg="8"` when `Dim`), newline; `Detail` indented `2+numW+2+4`; heading wrapped, blank line, body paragraphs, entries, blank line, footer | `menu.go:25-33, 78-173` |
| E4 | Footer: a `Default` gives "Type a number, or press Enter for N." (N its index in `Entries`); else `Leave` gives "...press Enter to leave."; else "Type a number." | `menu.go:198-213` |
| E5 | `Resolve` order: empty input (Default, then Leave, then Empty), `LeaveAliases`, digits (the last number is Leave when `Leave` is set), exact label/Id/alias over `Entries`, the Leave label, `Prefix`, `AcceptText`, `NotAnAnswer`. A typed Id picks its entry | `internal/menu/resolve.go:33-115` |
| E6 | `Confirm(q, yes, no)`: `Entries {yes, yes, ["y"]}, {no, no, ["n"]}`, `Default "no"`, no `Leave` | `resolve.go:132-141` |
| E7 | Production `Confirm` callers: `talk.go:337` (offer card), `talk.go:364` (sale card), `prompt.go:164` (`AskConfirm`), six admin questions | grep `menu.Confirm(` |
| E8 ✓ | Offer card `Confirm(t.Label, "Accept", "Leave")`, body from `offerCardBody`; OnChoose: `yes` runs `accept`; a closing behaviour offer returns; a granted token `queueRedraw`s; otherwise `openMenu(user, inst)`. Sale card: body `"Price: N gold."`, OnChoose `yes` runs `acceptSale`, then always `openMenu`. So any entry but `yes` re-opens the talk list | `internal/conversation/talk.go:331-372` |
| E9 | Talk list: heading "Talking with <npc>", `Leave: "Leave"`, no Default; offers, hand-ins, sales, then info; `Entry.Id` the topic key; non-info entries get `Detail = PlayerLine`; heard info is `Dim` | `internal/dialogue/topics.go:200-222` |
| E10 | Markers: hand-in `[?]`, offer `[!]`, a ready sale `[*]`, info `[*]` when an objective or marked and unheard | `topics.go:121-143` |
| E11 | `OpenMenu` call sites: the talk list `talk.go:219`, the offer card `:341`, the sale card `:366`; `HandleTalkNextOffer` and `HandleTalkMenuAgain` re-open from queued events; `give` reaching `resolve` opens a card with no list before it | grep `\.OpenMenu(`; `internal/conversation/nextoffer.go:40-104`; `give.go:29-50` |
| E12 | The talk session sets no `OnClose`; a talk ends silently by closing with `CloseLeft` (`CloseLeft` has no interrupt line) | `talk.go:191-203`; `internal/menu/lines.go:165-204` |
| E13 | A card's render is already pinned byte for byte after tags are stripped (`1.     Accept` / `2.     Leave` / "press Enter for 2.") | `internal/menu/menu_test.go:31-47, 190-211` |
| E14 | No paging in `internal/menu`: `Columns == 2` is the only other layout | `menu.go:95-101` |

### Open menus, prompts and the input path (`internal/users`, `internal/prompt`, `world.go`, `internal/events`)

| # | Fact | Where |
|---|---|---|
| E15 | The open menu is an unexported `*openMenu{m, s}`, a new pointer on every `OpenMenu` (a re-shown talk list is a new object); public calls are `HasOpenMenu()` and `MenuOrPromptOpen()`, both bool | `internal/users/userrecord.menu.go:20-23, 42-53, 105-135, 193-197` |
| E16 | `OpenMenu` refuses under `menuGate` or an open prompt; otherwise replaces the menu, signals, runs the old menu's `OnClose(CloseReplaced)`, sends the text | `userrecord.menu.go:105-135` |
| E17 | `MenuChanged{UserId, Open}` is queued only when "menu or prompt open" flips (`signalMenuStateLocked`); `choose` holds the signal across `OnChoose`, so list to card to list sends nothing; prompt to prompt and a new question send nothing. Its only listener is gmcp's `Char.Menu` | `userrecord.menu.go:59-88, 327-345`; `modules/gmcp/gmcp.Menu.go:14, 73-91` |
| E18 | `RouteMenuInput(line, typed)`: untyped lines never answer; Chosen re-checks the gate and `StillValid`, then `choose`; Leave closes silently (`CloseLeft`); an unmatched line closes with `CloseOtherCommand` ("You break off your talk with X.") and returns false so it runs as a command. One production caller | `userrecord.menu.go:352-394`; `world.go:1105` |
| E19 | `Question{Question, Options, DefaultResponse, Response, Done, Flags, Menu *menu.Menu, LastResult}`; `Prompt{Command, Rest, Questions, State, NonModal, RoomBound, OpenedUnder, SetAsideLine}`; neither has an id | `internal/prompt/prompt.go:34-86` |
| E20 | `Ask` returns the existing `*Question` for the same text; `AskMenu` finds the question by heading and builds a **new** `*menu.Menu` every call (`mm := m; q.Menu = &mm`), P29; `AskConfirm` is `AskMenu(menu.Confirm(...))` with no leave response | `prompt.go:98-165` |
| E21 | `GetNextQuestion` returns the **last** question whenever any is not Done; `Answer` maps Chosen to `Entry.Id`, Leave to `DefaultResponse`, Text to the text; `RejectResponse` re-opens the same `*Question` | `prompt.go:177-282` |
| E22 | A handler re-runs from the top after every answer and re-calls `AskMenu` for earlier questions too (a new `Menu` pointer each time); each caller sends `menu.Render(*q.Menu ...)` itself (about 47 sites): there is no central "question asked" hook | `internal/usercommands/start.go:72-84`; `guild.go:157-163`; `mail.go:103-196`; grep `menu.Render(` |
| E23 | 40 `AskMenu`/`AskConfirm` sites (23 admin, 17 player); 39 free-text `Ask` sites (27 admin, 12 player), none with two or more options. A leave response exists on 8 sites, all admin (`0` or `quit`); no player menu has a `Leave`, a player cancels through Confirm's `no`. No free-text question has a leave response | grep `\.AskMenu(\|\.AskConfirm(`, `\.Ask(`; `admin.room.go:869-893`; `admin.zone.go:21-25`; `admin.server.go:424-431` |
| E24 | `StartPrompt` returns the existing prompt for the same Command and Rest, else a new one, replacing an open game menu (`CloseReplaced`); `GetPrompt`; `ClearPrompt`; prompts also close in `clearNonModalPromptLocked`, `takeRoomBoundPrompt`, `RoutePromptInput`, `ClearFinishedPrompt` (once per input at `world.go:1215`) | `userrecord.go:871-929`; `userrecord.menu.go:204-322`; `userrecord.promptroute.go:24-78` |
| E25 | `RoutePromptInput(line, typed)`: an untyped line passes; a non-modal menu question's NotAnAnswer clears the prompt and the line runs; otherwise `q.Answer`, a refusal for NoSuchNumber/Ambiguous/NotAnAnswer/Empty, then returns `Command+" "+Rest` so the handler re-runs | `userrecord.promptroute.go:24-69` |
| E26 ✓ | `processInput(userId, inputText, flags, seq)`; routing order: pager for typed lines (`RoutePagerInput`, consumed returns), `events.OpenReply`, `RouteMenuInput`, then "a touch press never answers a prompt question": `flags.Has(events.CmdButton) && user.GetPrompt() != nil` returns silently, then `RoutePromptInput` | `world.go:1051, 1081-1133` |
| E27 | `processInput` is called at `world.go:156` and `:200`; `events.Input{UserId, MobInstanceId, InputText, ReadyTurn, Flags, Seq}` has no object field; `CommandFlagged(line, flags, wait...)` builds it through `TryAddToQueue` | `world.go:156, 200`; `internal/events/eventtypes.go:172-182`; `internal/users/userrecord.go:479-494` |
| E28 | Flags `CmdTyped`, `CmdFromClient`, `CmdMacroPiece`, `CmdButton` (1<<9), `CmdButtonStay` (1<<10) live in `internal/events/const.go` | `internal/events/const.go:37-60` |
| E29 | A typed empty line reaches `processInput` (the pager's Enter is one); `inputText == ""` is handled inside the routing, not dropped by the queue | `world.go:1083-1093` |

### The pager

| # | Fact | Where |
|---|---|---|
| E30 | `pagerState{held, pages [][]string, next int}`, no id; a new reply overwrites `pages` | `internal/users/userrecord.pager.go:14-18, 41-67` |
| E31 | Pages start waiting only in `EndReply` (hook `Pager_ReplyEnd` on `InputDone`); not when paging is off, on the AI port, in combat, or while `questionOpen()` (✓ a prompt with a question waiting) | `userrecord.pager.go:41-67, 107-112`; `internal/hooks/Pager_ReplyEnd.go:14-29` |
| E32 | They stop in `RoutePagerInput` (after the last page, on `q`, on any other non-empty line, which is not consumed), `FlushPagesInCombat` (from `Message_SendMessages`), and `EndReply` replacing them. While a question is open nothing is consumed | `userrecord.pager.go:131-177`; `internal/hooks/Message_SendMessages.go:43-46` |
| E33 | `pager.StopLine(page, of)` is "Page %d of %d: Enter, q to stop "; `Char.Input.Done` sends `menu: MenuOrPromptOpen() \|\| PagesWaiting()` | `internal/pager/pager.go:162-164`; `modules/gmcp/gmcp.InputDone.go:48-52` |

### `internal/buttons` and `modules/gmcp` as built (PRs #969, #975)

| # | Fact | Where |
|---|---|---|
| E34 | `StateOf`: prompt (`GetPrompt() != nil`, even with nothing pending), `HasOpenMenu` (dialogue), combat, asleep (sleeping flag), free; no pages state (grep `pager\|PagesWaiting` over `internal/buttons` finds nothing; the same grep over `internal/users` finds `RoutePagerInput`) | `internal/buttons/state.go:10-24` |
| E35 | `cellShown` is false for every cell in prompt and dialogue ("plan 3f fills them"), so `BuildTop` sends `{state, top: []}` there; `TestBuildTop_APromptAndATalkShowNothingYet` and `layout_test.go:65-67` pin it | `internal/buttons/layout.go:124-147`; `top_test.go:93-102` |
| E36 ✓ | `IssueMenu(userId, owner any, answers []string) []string` issues one id per answer bound to `owner` (identity), replacing the previous menu's ids; `ResolveMenu(userId, id) (owner, answer, ok)`. Tests only call them; `Press` has no menu case, so a menu id is stale today; `Site` names it `"menu"` | `internal/buttons/ids.go:163-205, 253-254`; `level.go:260-305` |
| E37 ✓ | `Signature(top)` quotes the state and, per button, the **id**, cell, label, aria, icon, kind, home and four flags, so a re-issued id changes the signature | `internal/buttons/top.go:163-193` |
| E38 | `ShortLabel(label, cellChars)` returns the label unchanged when it fits one line of `cellChars`, and the label as it is when `cellChars` is 0 | `internal/buttons/label.go:38-44` |
| E39 | `pressButtonAs` returns false at once while `GetPrompt() != nil` (no refusal, no reset), then resolves movement and `buttons.Press`, and queues with `CmdTyped\|CmdFromClient\|CmdButton` (plus `CmdButtonStay`); `stalePress` sends `refusal.StaleButton` once and `answerReset` | `modules/gmcp/gmcp.ButtonPress.go:13-112` |
| E40 | `Char.Buttons` reaches the client from the `NewRound` watcher (signature compare; resets an open level whose state changed), `GMCPButtonsUpdate` (merged per player), room change, spawn, deck change, the screen reader setting and `ButtonLineDone`. Nothing listens to `MenuChanged` here, so a prompt or menu change reaches the deck at the next round (up to 4 s) | `modules/gmcp/gmcp.Buttons.go:44-52, 244-330` |
| E41 | Fixed T ids `m1` to `m6` resolve in any state | `internal/buttons/buttons.go:142-145` |

### The client

| # | Fact | Where |
|---|---|---|
| E42 | `deckCells` draws the T and other exits from `Room.Info`; of the server's top it draws only `kind === 'command'`; prompt: T cells `held` (disabled, opacity 0.22); dialogue: no case, the T live; every state but free: no other-exits cell | `static/js/touchdeck.js:778-797` |
| E43 | Server level paging (`levelCells`): items at their list `cell` on slots 1..n, Menu excluded; more than one page puts `{kind: 'page'}` (More›) in the last owned slot and cycles; no item keeps a fixed cell across pages. Back is always slot 0 (the server's Back, else the client's own) | `touchdeck.js:395-411, 739-771` |
| E44 | `srvCell` drops the server's `kind` and keeps `home` (dotted shortcut edge); Back's shape is `.deck-back::before` | `touchdeck.js:270-277, 500-509`; `dashboard.css:361-374` |
| E45 | `buttonsIn`: a reset, the first message or a state change goes to the top with a 500 ms hold; `tap` refuses presses while the input queue is full, but Open, Back, More, page and Menu go through; mode dead ignores every press but Menu | `touchdeck.js:347, 365-384, 688-698` |
| E46 | No greyed deck with a message exists (grep `-i "type your answer\|deck-note"` over `_datafiles/html`, `internal`, `modules`, `tools/jstest` finds nothing; the same grep finds the spec's D28 line) | grep |
| E47 | The Map tab draws `TD.cells(model, ...)` directly, ignoring the state, so its T is live under a prompt | `static/js/dashboard.js:844-847` |
| E48 | `Char.Menu` only sets `menuOpen` in the page (pauses ticks and triggers); it never reaches the deck | `webclient-pure.html:1194-1199` |
| E49 | Guard 8 (`tools/jstest/touchdeck-buttons.test.js`) pins "a prompt: the T held"; no test mentions dialogue (grep `dialogue` in `tools/jstest` finds nothing; the same grep finds `asleep`) | `tools/jstest/touchdeck-buttons.test.js:190-194` |

### The playtest harness

| # | Fact | Where |
|---|---|---|
| E50 | The harness code parses no menu text (grep `-i menu` over its `internal` and `framework` finds a personality doc only; the same grep finds `Accept` in `session.go:88`); goals are prose read by a model, several naming Accept and Leave; a Go smoke test answers menus through `RouteMenuInput(label, true)`. Telnet text is unchanged by this plan, so none of them moves | `gomud-playtest-harness/`; `tools/playtest/goals/scenarios/375-p7-tier3b/master.yaml:24-27`; `coulee_spine_smoke_test.go:166-175` |

### Revision facts (2026-12-01, read on master at 2c6bb45c3 by the controller and three drafters)

| # | Fact | Where |
|---|---|---|
| E51 | `Resolve`'s blank line picks Default, then Leave, then Empty; a talk list has `Leave: "Leave"` and no Default, so Enter after the last page leaves the talk; a card is `Confirm` with `Default: "no"` | `internal/menu/resolve.go:37-50`; `internal/dialogue/topics.go:201`; `resolve.go:132-141` |
| E52 | Game menus come only from `internal/conversation` (`OpenMenu` callers `talk.go:219, 341, 366`); `RouteMenuInput`'s `menu.Empty` re-renders the menu; the prompt is redrawn after every input by `sendPrompt` | grep `\.OpenMenu(`; `userrecord.menu.go:384-386`; `world.go:1112` |
| E53 | Player copy that says Enter leaves a talk: `help talk` lines 18-20 and 33-34; Dewey's hints only say "type the number, then press Enter" | `_datafiles/world/dogmud/templates/help/talk.template`; `dialogue/newcomer_antechamber/9491.yaml:9-44` |
| E54 | The talk reply is held as one text (`HoldReply` at the hook) and cut purely by rows; the menu is its last message (ShowLast, priority 50) | `internal/hooks/Message_SendMessages.go:31-39`; `internal/pager/pager.go:127-150`; `userrecord.menu.go:124-135` |
| E55 | A menu's lines survive to `HoldReply`: CategoryScreen is not in `shouldWrap`; `RenderForRecipient` only trims trailing breaks and adds a colour tag; `AnsiParse` and `StripCharsForScreenReaders` keep every `\n`; `Render` writes no trailing newline | `internal/messaging/pipeline.go:63, 139-183, 196-201`; `templates.go:538`; `util.go:1188`; `menu.go:75-107` |
| E56 | The screen height is clamped to `MinSize` (10) twice: when a web client's rows are stored and when a page follows the screen; NAWS heights are stored raw; the ANSI size report refuses under 10 rows; the 780x304 phone reports 9 rows | `internal/users/wrapwidth.go:49-60`; `pager.go:76-90`; `term_iac.go:206-210`; `term_ansi.go:181`; live run 2026-11-30 |
| E57 | The only other height reader is `map wide` (`max(21, h)` at wrap width 80 or more), so a height under 10 changes nothing there | `internal/usercommands/skill.map.go:157` |
| E58 | A fight closes the talk through `characters.BusyStateChanged` (set in `users` init) and `CheckMenuInterrupts`; `menuGate` gives `CloseCombat`, line suffix " as the fight begins"; `NewTestUser` never runs `Validate`, so a test must call `WireBusyObservers()` | `userrecord.menu.go:27-33, 310-322`; `menu_gate.go:23-24`; `internal/menu/lines.go:25`; `test_helpers.go:78-121`; `busy_observers.go:33-56` |
| E59 | The client fits no labels: a server label passes straight through `srvCell` and `render` | `_datafiles/html/public/static/js/touchdeck.js:584-587, 739-745` |
| E60 | Toke's upright list at 38x21 is 22 rows, taller than the 19-row page | `C:/tmp/dogmud-3f-context/paging-research/run-up1.log` |

### Corrections to the spec's facts

| Spec | Now |
|---|---|
| F4 | The gates are `gmcp.ButtonPress.go:53-56` (in `pressButtonAs`) and `world.go:1127-1129` |
| F5 | `processInput` is `world.go:1051-1133`; the order is pager, `OpenReply`, `RouteMenuInput`, the button drop, `RoutePromptInput` |
| F12 | The talk list re-opens at `talk.go:356` and `:370`; a granted offer redraws through `queueRedraw`; a behaviour offer closes the card |
| F14 | `AskMenu`/`AskConfirm` are at `prompt.go:138-165`; the 40 (23 admin, 17 player) still hold |
| Section 6 | `Char.Button.Level` also carries `state` and `room`; the client pages a level's More itself (no Open) |
| D31 | The Map tab's T is live under a prompt today (E47); this plan dims it |

---

## Owner rulings recorded (2026-11-30)

- **The pager's stop (#976):** while a long reply's pages wait, the deck shows Next page and Stop; a press binds to the stop it was issued for; any other press ends the paging as a typed line does; telnet unchanged (spec section 8, added 2026-11-30).
- **Plan review (owner, 2026-11-30), APPLIED in the 2026-12-01 revision** (ruling 1: Task 5, C4; ruling 2: C13 unchanged; ruling 3: Task 7's fight guard, C63; ruling 4: new Task 2A, Tasks 3, 5, 8, 11, C39 and C42 to C47; ruling 5: Tasks 1 and 2, C40):
  - **Labels:** drop C4's words-when-they-fit rule. A card shows Accept, Leave and Topics as words; every other choice shows its number (with its marker's sign; the sign's form is superseded 2026-12-01 by C104: the number, then the text's marker); the aria carries the words. Most confirm labels are long ("Yes, disband it"), so the rule would almost never fire.
  - **Typed-text questions stay greyed (C13; what greyed shows is C103's, 2026-12-01):** they come from commands (mail, password, an alt's name, deletecharacter, auction buyout, portal stake), never from NPC dialogue.
  - **Combat and dialogue:** `talk` already refuses in a fight and a fight closes an open talk ("You break off your talk with X as the fight begins", `menuGate` via `BusyStateChanged`); the deck then shows the combat state. A guard must hold this on the deck.
  - **Dialogue paging, option A** (chosen after a live run with Crier Toke 9106, Garve and Delk at 360x800 and 780x304; screenshots `shot-talkpage-*.png`, logs in the session scratchpad `paging-research/`): in a talk, pages break only inside the NPC's answer; the topic list (heading, entries, footer) is never split: it sits under the last answer page when it fits, else starts its own page; a list taller than a page pages between whole entries, never inside one. In a talk `q` skips to the list instead of hiding it; the deck shows Next and Topics while the answer pages, then the topic buttons. Pages fit the real screen (sideways reports 9 rows, but `pager.MinSize` 10 makes every page scroll its top rows off).
  - **Enter stops leaving the talk:** Enter only turns pages; once the list is fully shown it does nothing, and leaving takes Leave. The talk list's footer text changes to match (a telnet change the owner approved).
  - The general page stop (#976) stays in this plan as scheduled.

---

## Decisions taken without asking

Numbered C1 onwards so they never collide with the spec's D, 3a-1's A or 3a-2's B numbers.

| # | Decision | Why | If wrong |
|---|---|---|---|
| C1 | A new state, `pages` (`buttons.StatePages`), between prompt and dialogue: prompt, pages, dialogue, combat, asleep, free. Pages never wait in combat (flushed, E32) or with a question open (E31) | `processInput` reads the pager before the menu (E26), so the deck shows what a typed Enter would do; a long talk list can page while the talk is open | Pages after dialogue |
| C2 | The three choice states are drawn from `Char.Buttons.top`, never from a level: no Open, no level ids, no server Back. Each choice carries `cell` = its list position (1 onwards); a `kind: back` choice (‹Topics) takes cell 0; cell 0 is otherwise empty (the mockup's empty Back slot); entries marked `pin` (a menu's Leave entry, the deck's Leave on a card) keep one cell. The client pages the list as it pages a level (More› cycles) | The mockup (final-review section 4) puts the numbers after an empty first cell and ‹Topics in it; a talk list of 14 topics (guard 1) needs paging; levels need an Open the server cannot push (R18) | Send each state as a pushed level |
| C3 | A pinned entry sits right after the last choice on a list that fits one page, and in the cell before More› on every page of a list that pages (guard 4: "paging keeps Leave's cell") | The mockup draws Leave after the numbers; section 5 wants it fixed across pages | Pin it to the last owned cell and put More› before it |
| C4 | (Revised 2026-12-01, owner ruling 1; the words-when-they-fit rule is gone. Its signs before the number are superseded 2026-12-01 by C104.) A card (a menu with a back-slot choice, C55) shows Accept, Topics and the hidden Leave as words; a pinned Leave keeps its word (C41); every other choice shows its number led by its marker's sign (`!1`, `?2`, `*3`, `x4`, C27). Aria is always the words: "<n>. <label>", plus "a quest offered", "a quest to hand in", "worth asking" or "selected" for the four markers | Owner ruling 1 (2026-11-30): most confirm labels are long ("Yes, disband it"), so the fit rule would almost never fire; section 8 and the mockup (`!1 ?2 3 Leave`, `Accept Leave`); D30 | |
| C5 | A heard (`Dim`) topic is drawn dim and still presses (typing its number still works); `Dim` on a choice is visual only | P6: a dim button is refused only when typing it is refused | Hide heard topics |
| C6 | The owner object a choice is bound to: the open game menu's `*openMenu` (dialogue), the current question's `q.Menu` for a menu question or `q` itself for free text (prompt, P29), or a new `*users.PageStop{Page, Of, SkipTo}` per page shown (pages). `users.(*UserRecord).AnswerOwner() any` returns it, nil when none | P29; E15, E20; a page stop needs an identity (E30), and one per page so a double tap of Next pages once | Bind to a per-user counter |
| C7 | A choice's line is exactly what typing would send: a visible entry's number (`strconv.Itoa(n)`), a hidden entry's `Id`, `""` for Next page and `q` for Stop. Every existing rule (`menu.Resolve`, `prompt.Answer`, `RoutePagerInput`) then runs unchanged, and guard 1's round trip is "the line resolves to the entry the button showed" | One path for typing and touch; no second resolver | A new by-id answer path |
| C8 | `events.Input` gains `Owner any`; `users.(*UserRecord).CommandAnswer(line, flags, owner)` queues it; `processInput` gains the owner and, before the pager, refuses a press whose owner is not `AnswerOwner()` (it fires `events.ButtonStale{UserId}`, which gmcp answers with `refusal.StaleButton` and a reset, as `stalePress` does). A press whose owner matches passes the button drop at `world.go:1127` | Section 6: "processInput drops a press whose object is not the one now open, before RouteMenuInput"; the check must run where the line is routed, since a line queued ahead may have changed what is open | Check only at receipt |
| C9 | `pressButtonAs` resolves a menu id (`buttons.ResolveMenu`) before its prompt gate, refuses at once if its owner is not `AnswerOwner()` (stale), and queues the line with the owner. Every other press keeps the prompt gate | Fast refusal; the prompt gate stays for T and role presses (R5 narrows spec 2's D13, it does not drop it) | |
| C10 | Ids are re-issued only when the owner changes: `BuildTop` in a choice state calls `IssueMenu` when the held owner differs, else reuses the held ids. Because the signature quotes ids (E37), a new owner always sends, and an idle round in a choice state sends nothing | Guard 9: no sends across idle rounds; a handler re-run (E22) makes a new owner and must send new ids | Issue every build and drop ids from the signature |
| C11 | The deck is re-sent (a queued `GMCPButtonsUpdate`, signature-compared) after every `InputDone` and on every `MenuChanged`, for deck connections only | E17, E40: nothing signals list to card, prompt to prompt or a new question; every one of those happens inside an input or a queued talk event that flips `MenuChanged` | A round's delay (today) |
| C12 | **Superseded 2026-12-01 by C100.** As built first: `menu.Entry` gains `Hidden bool` (not rendered, not numbered, not in the footer's index, matched only by its exact `Id`), `Back bool` (drawn in the deck's back slot) and `DeckLabel string` (the deck's word when it differs from the text's). Both cards add `{Id: "farewell", Hidden: true, DeckLabel: "Leave"}` and mark entry `no` `Back` with `DeckLabel: "Topics"`; their OnChoose ends the talk silently on `farewell` (`CloseLeft`, no line). Telnet text is byte for byte today's (a test pins it), except a NoEnter menu's footer (C40, owner ruling 5) | D29; E3 to E6, E8. A typed `farewell` on telnet ends the talk silently, as Leave on the talk list does: an exact Id is already typeable for every entry (E5), and it reveals nothing | Rename the text's entry (needs the owner to waive the telnet rule) |
| C13 | (What the player sees is superseded 2026-12-01 by C103: the deck before the question, greyed; the wire below stands.) A free-text question (D28) greys the deck: `Char.Buttons.top` is empty and `Top.Note` is "Type your answer". No Cancel: no free-text question carries a leave response (E23), and `Question` has no field for one. A prompt with nothing pending (E34) sends an empty top and no note | D28's Cancel has no data to act on; YAGNI | Add a leave response to `Ask` and a Cancel button |
| C14 | Pages: Next (line `""`, aria "Next page") and, while a list lies on a later page (`PageStop.SkipTo`), Topics (line `q`, aria "Skip to the topics") before a talk list or Choose (aria "Skip to the choices") before a card (C71, C99), else Stop (line `q`, aria "Stop reading"); `Top.Note` "Page N of M" | Section 8 (#976); owner ruling 4 (2026-11-30) | |
| C15 | D31 on the Map tab: prompt, the T dimmed; pages and dialogue, the T live (a move ends the paging or breaks off the talk, as typing does, E18, E32). On the deck itself the choices replace the T in all three states | E47; D31 | |
| C16 | P17's prompt half waits for plan 3c's Flee: until then a prompt in a fight shows its choices and the Map tab's T dimmed; typed `flee` still closes a non-modal prompt and runs (E25). Handed to 3c | Flee is 3c's | Build Flee now |
| C17 | Admin builder prompts (D27) need nothing of their own: every builder menu is an `AskMenu`, so it gets buttons through the same path; a builder menu's `Leave` (`0`, `Quit`) is pinned like any other | E23; D27 | |
| C18 | `Top` gains `Note string` (json `note`, omitted when empty) and `Button` gains `Pin bool` (json `pin`); both are quoted by `Signature` | C2, C13, C14 | |
| C19 | After a choice press, every tap but Menu and Back waits for the next deck (`stayUntil`, at most `OPEN_TIMEOUT_MS`), as a stay-level press does (3a-2 review M2); the new deck's 500 ms hold then applies | A choice almost always changes the deck: the talk list re-opens as a new `*openMenu`, a handler re-run asks with a new menu object (E20, E22), and each page gets a new stop (C6). A second quick tap would reach the server as stale and print `refusal.StaleButton`. This also covers picklock, the one menu tapped repeatedly: every accepted pin re-asks (`picklock.go:201`), so its ids change after each tap | No wait: the server's stale refusal handles a double tap, with a line printed |
| C20 | In a choice state another set of choices is a deck replacement (`buttonsIn`): the 500 ms hold, the stay wait cleared, page one; the test is the ids plus the note (ids change only with the owner, C10). A list re-shown with as many choices keeps its page | The card lands on "1"'s cell under the finger (the mockup puts Accept in cell 1); a re-shown talk list (a heard topic now dim) should not jump back to page one | Page one always |
| C21 | ‹Topics is drawn as the server's word "Topics" inside Back's heavy edge with a corner ‹ (`deck-choice-back`), never `.deck-back`; the server sends "Topics" with no ‹ | "‹Topics" is seven characters and a cell line holds six (`touchdeck-buttons.test.js:27-28`); the queue-full grey-out exempts `.deck-back` (`dashboard.css:2150-2159`), but a choice is a press and must be refused on a full queue | Send "‹" on a second label line |
| C22 | The note fills the empty cells after the last button to the end of that row as one `<p class="deck-note">` ("Type your answer" across the first row, D28; "Page 2 of 3" after Next and Stop) | No single cell holds 16 characters | An overlay over the grid |
| C23 | Choices are laid in cell order by rank, so a gap (the back entry taken out of the list) closes up | Accept sits right after the back slot, as the mockup draws it | Lay by `cell` as a level does |
| C24 | `tap` refuses a held cell itself, not only through the disabled button | Under a prompt the Map tab's Dark tile types `look`, which would answer the question as text (E25) | Rely on `disabled` |
| C25 | `menuIssue` keeps its owner's built choice top (`choiceBuilt`: state, cell width, buttons, lines, ids, note); `BuildTop` returns it unchanged while `AnswerOwner()`, the state and `Deck.CellChars` match (the width still fits a card's word labels and a pinned Leave through `ShortLabel`, C59) | Guard 9's allocation bound applies to every round build; an idle talk would otherwise re-fit 15 labels per player per round | Rebuild each round and measure |
| C26 | Ids follow the owner only: a new cell width with the same owner re-fits the word labels (`ShortLabel`) and keeps the ids | C10 | |
| C27 | (Superseded 2026-12-01 by C104: no signs, the button carries the text's `[x]` after the number; the aria "selected" stands.) `[x]` (`MarkerChecked`, `menu.go:22`, a builder toggle) gets sign `x` and aria "selected"; so ruling 1's signs are `!`, `?`, `*`, `x` | Builder menus reach the deck (C17) | Drop the sign for it |
| C28 | WITHDRAWN 2026-12-01 (owner ruling 1): no words mode outside a card, so no sign leads a word | | |
| C29 | The back-slot choice's aria is its number and deck word ("2. Topics"); a hidden choice's aria is its deck word ("Leave"); a pinned Leave keeps its number ("15. Leave") | D30: the aria says what pressing does | Aria from the text label |
| C30 | A choice id is never `buttons.Press`'s: gmcp resolves it with `ResolveMenu` before the prompt gate (C9); `Press` and `Walk` see it as unpressable, so guard 6 skips it | One resolver for choices; a choice's line is an answer, not a command with a home | Teach `Press` the menu case and exclude it in `homeRoots` |
| C31 | The held menu ids are not dropped when the player leaves a choice state; an old id is refused by the owner check | Dropping them costs a lock per free round for nothing | Drop on leaving |
| C32 | Guard 1's choice fixtures mirror `processInput`'s routing order (pager, game menu, prompt) in a test helper; `processInput`'s own owner check is Task 4's test | `processInput` is in package main; usercommands cannot call it | Move the guard to the root package |
| C33 | Guard 9's two cost tests keep their names and run per fixture as subtests ("the free top", "a talk list of 14") | CI's timing step names one test by regexp (`.github/actions/codegen-and-test/action.yml:88`); a new timing test would run nowhere | Widen the CI `-run` pattern |
| C34 | Only the first `Back` entry takes cell 0; a second is drawn as an ordinary choice | No menu has two | |
| C35 | `StateOf` keeps `GetPrompt() != nil` first and reads `AnswerKind() == ChoicePages` for the pages state | A prompt with nothing asked is still the prompt state today (`TestStateOf_DialogueAndPrompt` opens `mail` with no question and expects prompt), and the press gate at `world.go:1127` reads `GetPrompt()`. Pages waiting behind such a prompt show only after it: the deck shows the prompt state with an empty top, which lasts at most one input, since `RoutePromptInput` clears a prompt with no question waiting (`userrecord.promptroute.go:29-32`) | Read every state from `AnswerKind` |
| C36 | The deck re-send after an input hangs off a new gmcp listener, `buttonsInputDoneHandler`, registered `events.Last`, for every seq; the watcher's expire-on-state-change moves into one `refreshButtons(u, reset)` that the watcher and the update handler both call, so a state change with a level open sends once, already reset | gmcp's `inputDoneHandler` returns at once for seq 0 (`gmcp.InputDone.go:33`), and a press's line has no seq (`userrecord.go:479-494`); without the shared refresh the update sends without reset and the next round sends again with reset (`gmcp.Buttons.go:289-293`). Queue order holds: a plain listener (`Pager_ReplyEnd`) runs before every `Last` one (`internal/events/listeners.go:111-140`), and one event's listeners finish before the next event pops (`events.go:402-404`) | |
| C37 | ‹Topics is sent as `kind: back` (`KindBack`, Task 5 `buildChoice`), where spec D29 says `kind: command` with the back shape. A departure from the spec | The client draws a server `back` in a choice state as a press in cell 0 with `deck-choice-back` (C21), so the kind already carries the shape; a `command` with the shape would need a new protocol field to say so | Send `KindCommand` plus a shape flag on `Button`, and draw `deck-choice-back` from the flag |
| C38 | A rotation in a choice state starts the choice list at page one: `applyDeck`'s shape-change reset, which ran only with a level open (`dashboard.js:816-818`), also runs while `TD.choiceState(top)` (Task 9) | The page split follows the grid (`pageSplit`), so page two upright is another slice sideways and Leave's cell moves; a rotation with a level open already goes back to the top (P7) | Keep the page across a rotation and clamp it to the new page count |

**Added in the 2026-12-01 revision** (owner rulings of 2026-11-30 applied; C39 to C46 from the controller's revision brief, the rest from the three drafters):

| # | Decision | Why | If wrong |
|---|---|---|---|
| C39 | One cutter: `pager.Cut` and `pager.Pages` take `[]pager.Part`; the lines-only forms go | The unify rule: no second pager | |
| C40 | `NoEnter` on the offer and sale cards too, not only the talk list | Enter on a card picks Leave today, so a stray Enter after the last page would decline an offer | Cards keep Enter for Leave |
| C41 | A pinned Leave keeps its word "Leave" (and a builder's "Quit") under ruling 1. **Owner approved 2026-12-01:** "Leave is more intuitive and doesn't change, than whatever number is last in a long dialogue" | The approved mockup draws `!1 ?2 3 Leave`; a number for Leave moves with the list's length | |
| C42 | `q` inside the list's own pages drops the rest as today; it jumps only while the list's first page is still ahead | A list already on screen is not hidden by the jump; a list that starts on page 1 is visible at the first stop | q pages to the list's end |
| C43 | REPLACED by C71 (blind review round 2): a card's skip says "choices" | | |
| C44 | `pager.MinScreenRows = 4`; a page following the screen has no 10-row floor; `MinSize` stays the floor of `set pagesize` | Ruling 4: pages fit the real screen (the sideways phone reports 9 rows, page 7) | A floor of 7 |
| C45 | A list part whose units do not add up to its lines is paged as free text and logged | A drift in the renderer degrades to today's paging, never a lost line | Panic in tests only |
| C46 | Units: heading and body travel with the first entry, the footer and the blank line before it with the last; a card is the exception (C98) | No page opens with a bare footer or ends on a bare heading | |
| C98 | A card's units are [heading + body] then [every visible entry + blank + footer]: its choices never split across pages | On a 7-row page a card is taller than a page, and C46 put Accept and Leave on different pages, so the Choices skip showed Accept without Leave (blind review round 4) | C46 for cards too |
| C47 | `sizeFor` reads any height under `MinScreenRows` as `MinScreenRows` | NAWS heights are stored unclamped (E56) | Clamp at `term_iac.go:206-210` |
| C48 | `pagerState.held` keeps the raw texts with their units (`[]heldText`); `EndReply` builds the parts, joining runs of free text as today | Free-text paging stays byte for byte today's | Build parts in `HoldReply` |
| C49 | The C45 warning is logged once per reply, with a count | A broken renderer stays visible | A process-wide once |
| C50 | `cardMenu` keeps Confirm's `Default: "no"`; `NoEnter` is read first, so it does nothing | Smallest change | Clear `Default` |
| C51 | Pager fixtures use the NoEnter footer ("Type a number.", one row) where the live log had two rows | It is what the game renders after Task 2 | Use the logged footer |
| C52 | Toke upright, Delk and Toke sideways live in the pager tests; Garve only in the users tests | No fixture copied across packages | |
| C53 | `help pagination` gains a "q for topics" paragraph pinned to `StopLine` by a test; `help talk` pinned by a test in `internal/dialogue` | Player copy otherwise drifts from code | Drop the pins |
| C54 | `pager.Part.IsList()` is exported | `users` logs C45 with the same rule | |
| C55 | A card is a menu whose choices include a back-slot choice; then all its choices show words | No prompt menu sets `Back` | Also require the dialogue state |
| C56 | `SkipTo` lives on `PageStop` (what `PageStopView()` returns); `ChoiceView` carries it only through the Topics or Choices choice | `PageStopView` is a method | A field on `ChoiceView` |
| C57 | A new stop per page shown comes from one helper, `restopLocked`, called wherever Task 2A shows or clears pages | One place sets the stop; an idle InputDone does not churn ids | |
| C58 | The Topics choice has id `topics` and the same line as Stop (`q`) | The line is what typing sends | |
| C59 | Card words and a pinned Leave still go through `ShortLabel` at the reported width; C25 and C26 stay for them | A cell reports 0 to 40 characters; "Leave" and "Quit" are pinned labels | Drop `cellChars` from the cache key |
| C60 | One `pagerStopWord` const (`q`), used by Task 2A's routing and Task 3's choices | One spelling | |
| C63 | Ruling 3 is guarded twice: a real talk in `internal/usercommands` (close, line, combat top, stale press) and the frame on the wire in `modules/gmcp` | "On the deck too" is the frame the client gets | The usercommands guard only |
| C64 | The ruling-4 guard fixtures run the real talk through a test `Message` listener that copies Task 2A's hook form | Same pattern as `runTalkQueue`; no new import | Register the hook itself |
| C65 | Tests wire the busy push with `WireBusyObservers()`; `NewTestUser` is left alone | Changing a shared helper is a game-wide change (E58) | Wire it in `NewTestUser`, with the owner's yes |
| C66 | Task 11's headless check uses the admin profile with `teleport` and `questtoken`, fresh boot per screen size | It repeats the 2026-11-30 run; it is Claude's own check, not an owner punchlist | Finish the tutorial first |
| C67 | The desktop comparison expects exactly one difference from master: the talk footer "Type a number." | Ruling 5 changes it on every client | |
| C68 | Task 10 also updates `internal/dialogue` and `internal/hooks` context, README row 81, gmcp context row 572 and users context line 720 | Each documents the `MinSize` clamp or the hold path | |
| C69 | Patch notes drop "the text you read is unchanged" and say "Typing a number to choose works as before" | No longer true | |
| C70 | Malia's punchlist has no fight step; guards cover ruling 3; Toke's long list is checked headless only | Nothing in the antechamber is safe to fight before Dewey | A step after the tutorial |
| C71 | (Its telnet wording is superseded 2026-12-01 by C101; the skip targets, ids and arias stand.) The skip word follows what lies ahead: "topics" before a talk list, "choices" before a card (Accept and Leave). Telnet stop line "q for topics" / "q to choose"; deck button Topics / Choose (aria "Skip to the topics" / "Skip to the choices"). The card's words were "q for choices" and Choices until the owner's C99 (2026-12-01). Names: `events.Message.Card`, `HoldReply(text, units, card)`, `pager.Part.Card`, `pager.SkipTo(parts)`, `pager.SkipTopics`/`SkipChoices`, `StopLine(page, of, skipTo)`, `skipToLocked() string`, `PageStop.SkipTo` | Blind review round 2: one word for both made two Topics buttons that do different things on a card | One word, "topics", everywhere |
| C99 | (Its telnet wording "q to choose" is superseded 2026-12-01 by C101's "q Choose"; the button word Choose stands.) OWNER RULED (2026-12-01, after Task 11's live check). The page-stop button that skips a card's pitch to Accept and Leave reads **Choose**, and the telnet stop line before a card reads "Page N of M: Enter, q to choose ". Before a talk list nothing changes (Topics, "q for topics"). The id stays `choices` and the aria stays "Skip to the choices". `pager.SkipTopics`/`SkipChoices` keep their names and values; `StopLine` says `SkipChoices` as "q to choose", and `Pages` reserves the rows of that line (`TestPages_ACardReservesItsOwnStopLine`). Three tests renamed with the word: `TestChoiceTop_PagesBeforeACardShowNextAndChoose`, `TestTouchGuard_AnOfferPitchPagesWithNextAndChoose`, `TestPageStop_BeforeACardOffersChoose`. Tasks 10 and 11 ran before this ruling and keep their text as run | "Choices" is 7 letters; the S21's deck cell holds 6 a line, so it showed hyphen-split as "Choic-" "es" (`C:/tmp/dogmud-3f-context/task11/shots/shot-3f-up-offer-p1.png`). "Choose" is 6 and stands whole; the stop line says what the button says | |
| C100 | OWNER APPROVED (2026-12-01, S21 test of PR #980; "yes, make all three changes"). A card is three real entries on every client: `1. Accept` (id `yes`), `2. Topics` (id `no`, `Back`, returns to the talk list), `3. Leave` (the menu's own `Leave`, which ends the talk, typed `3` or `leave` on telnet too). The deck draws the same entries with the same words. `menu.Entry.Hidden`, `menu.Entry.DeckLabel`, `Menu.HiddenEntries`, the hidden-entry lint, `Resolve`'s hidden branch, `users.Choice.DeckLabel`/`Hidden`, `buttons.choiceText` and `cardFarewell` are deleted. Supersedes D29's hidden farewell and back-slot relabel, and C12 | The owner's words: "Why are the menu choices inconsistent with the dialogue choices? The buttons should match the text... "stop" and "topics" matches nothing in the dialogue?" and "Are we creating a second set of dialogue to maintain instead of using a single data structure that holds both the dialogue AND the button options text?" | |
| C101 | OWNER APPROVED (2026-12-01, same message). One table in `internal/pager` (`stopWords`, read through `StopWords(skipTo)`) holds a page stop's words: Next for Enter; Stop, Topics or Choose for q. `StopLine` builds "Page 1 of 3: Enter Next, q Topics " (or "q Choose ", "q Stop ") from it, and `users.pageChoices` takes its labels from it; nothing else spells them. Ids, arias, `SkipTopics`/`SkipChoices`, `MinScreenRows` and the reserved-row sizing stand. Widths, trailing space included: 32 (Stop) and 34 (Topics, Choose) at page 1 of 1; 34 and 36 at page 10 of 12 (`TestStopLine_Widths`). Supersedes C71's and C99's wording only | The same owner message | |
| C102 | OWNER APPROVED (2026-12-01; the owner: "There is also no feedback when you press leave"). Leave on a menu with a topic prints one line on every client, "You end your talk with Dewey.", built in `menu.InterruptLine` for `CloseLeft` from `Session.Topic` ("talk with <name>"); `RouteMenuInput`'s `menu.Leave` case now announces. It fires for the talk list's Leave and a card's alike, typed or tapped; a menu with no topic stays silent. The one `Session.Topic` writer is `conversation.session` | A deck tap is not echoed, so a Leave tap showed nothing at all | |
| C103 | OWNER APPROVED (2026-12-01, "step 10, yes fix both", after Malia's S21 check of punchlist step 10; her words: "it just shows an empty grid of missing buttons rather than greyed out buttons"). A question that wants typing (and a prompt with nothing asked yet) keeps the deck the player had before it: the buttons stay in their cells, each one greyed and unpressable, Menu live, and "Type your answer" sits in the empty cells after the last button (`withNote`; no empty cell there, no note). Built client-side: the server still sends the empty top and the note (C13's protocol unchanged); `touchdeck.js` keeps the last `Char.Buttons` outside the choice states as the deck state's `before` (`buttonsIn`) and `greyedCells` draws it through `deckCells` with every cell but Menu `held`, the existing grey-and-refuse mechanism of the Map tab's T under a prompt (D31, C24: `deck-held`, `disabled`, `tap` refuses a held cell). With no deck before (a page loaded under the question), 2b's T and exits button grey. A rotation drops `before` (`touchdeck.js` `rotated`, which `applyDeck`'s shape-change branch now calls and which also does C38's reset): its cells are the old grid's and only the server can lay them out again, so the T and exits button grey until the question ends (review of 29d80845e). A greyed press sends nothing; the server's prompt gate (`pressButtonAs`, E39) refuses one anyway. Supersedes C13's "`Char.Buttons.top` is empty" as what the player sees, not as the wire | Client-side because the T is drawn from `Room.Info` on the client and the held mechanism lives there; a server-side greyed top would need a new protocol field and would rebuild the roles every round under a prompt (guard 9). Guard 9's numbers are unchanged (allocations identical to 9d527deb4) | Send the free top from the server with a held flag |
| C104 | OWNER APPROVED (2026-12-01, same message; Malia: "The numbers and ! are flipped in order from the text menu (text is 1. ! button is !1)"). A marked choice's button reads as its text line: the number, a space, then the menu's own marker string, the constant the text prints (`menu.MarkerQuest` and the rest): `1 [!]` for `1. [!] Will you show me...`. `markerSigns` is deleted; nothing else spells the signs. Every label goes through `ShortLabel`; at the deck's six characters a line (`cellCharsFor`, 48px and 44px alike, upright and sideways) `1 [!]` and `12 [!]` stay whole on one line, and a three digit number would wrap at the space. Arias unchanged (`markerArias`). Supersedes the sign wording of ruling 1, C4 and C27 | The unify rule: one spelling of a marker, the text's | |
| C72 | A list taller than a page offers Stop (not Topics) on its own pages; Stop drops the rest as today, and the deck shows the topic buttons once the list is fully shown or stopped; after q there, the next Enter shows the list again once (C87), and `leave`, a number or any command still works | The player is never stuck: Next shows the rest | Show the list's choices during its own pages |
| C73 | `set pagesize` (`PageRows`) keeps reporting the page measured with the "q to stop" line; a list reply reserves the longer line, a second row only under 35 columns | A stable number; the gap shows only on 30 to 34 column screens | Report the shorter page |
| C78 | Opening or closing the Map tab starts a paged talk list at page one, as it does a level and the exits list (`dashboard.js:787-793`); pinned by a test | Consistent with today's levels | Skip the reset while `TD.choiceState(top)` |
| C79 | Task 11's page checks read only the terminal and `Char.Menu`, so one script runs on master (to prove it can fail) and on the branch | The check must be shown capable of failing | |
| C80 | Task 11 boots four times: master and branch, upright and sideways, each reseeding the admin profile | Live cases per screen size | |
| C86 | The skip (q, Topics, Choices) lands on the page showing the list's first entry, not merely where the list starts: `Cut`'s second return is the page where the list's first unit ends | A card whose heading and body outgrow a page would otherwise land on a page with no Accept or Leave (blind review round 3) | Land where the list starts |
| C87 | After q cuts a list short on its own pages, Enter re-shows the list once (`pagerState.listCut`, `takeListCut()`, through `sendMenuText` so it pages per option A); otherwise Enter in a talk stays silent | Telnet had no way back to the unread topics; ruling 5 ("once the list is fully shown it does nothing") still holds | Only `talk` again |
| C88 | Under a prompt, a press whose id names nothing (`buttons.Resolve` fails, `buttons.Site` is "") is refused as stale (one line, deck reset); this includes an item of a level the prompt's opening expired; T, role and shortcut presses under a prompt stay silent (D13) | A stale talk choice already reads the same | Silent, as on master |
| C93 | One fixed exe path, `C:/tmp/dogmud-boot-check/boot-check.exe`, for every boot in Tasks 11 and 13 | The `dogmud-shipping` skill's path avoids a firewall dialog | A fixed path per tree |
| C94 | Malia's server uses web port 8097, never the owner's 8090 | The owner may start his own server meanwhile | Another free port |
| C95 | A page-turning tap is detected by the overwritten stop row (`__breaks`), a menu-answer tap by `__markTap`; typed q and Enter stay the main way pages turn | A deck tap is not echoed, so its reply writes over the stop line | Check a tapped Next by its note only |
| C96 | Task 11's Enter-keeps checks count only "Talking with" and "break off" lines plus the deck state | Hub Square prints emotes and tips on its own | |
| C97 | Every headless character name carries a time suffix | A rerun would collide on "name taken" | |
| C85 | A prompt with nothing asked and pages behind it builds no choice: `choiceTop` returns an empty prompt top from `AnswerKind` before `AnswerOwner` or `ChoiceView` | That state lasts at most one input; building and refusing cost allocations every round | Show the page stop's choices under such a prompt |

**Revised while drafting (2026-11-30).** C12's farewell does not close with `CloseLeft`: a hidden entry is chosen, so `users.choose` takes the card off (`CloseChosen`) before `OnChoose` runs (`userrecord.menu.go:327-345`), and the card's handler returns without re-opening the list. The player sees the same thing (no line, the talk over). `users.ChoiceView` carries `Choices []users.Choice` with `Line` (what typing sends) and `Leave`; a choice is pinned when `Leave || Hidden`, and the deck's word is `DeckLabel` when set. `CommandAnswer` returns whether it queued.

---

## File map

**New files**

| Path | Responsibility |
|---|---|
| `internal/buttons/choices.go` | `choiceTop(ctx)`: the prompt, pages and dialogue tops (C2 to C5, C10, C13, C14); `choiceButton`, `markerArias` (`markerSigns` was deleted by C104) |
| `internal/buttons/choices_test.go` | Each state's top, numbers versus card words, pins, the back slot, ids reused for one owner |
| `internal/users/userrecord.answers.go` | `AnswerOwner`, `ChoiceView` (an exported read of the open menu or the current question), `PageStop`, `PageStopView` |
| `internal/users/userrecord.answers_test.go` | Owners per state, a new owner per page, P29 |
| `internal/usercommands/touch_choices_guard_test.go` | Guard 1's choice fixtures (a talk list of 14 topics, a card, a two-question prompt, a page stop): every press resolves against what issued it; a question-1 press is refused at question 2; a stale Next |
| `tools/jstest/touchdeck-choices.test.js` | Guard 8's choice rows and guard 4's "paging keeps Leave's cell" |

**Modified files** (task in brackets; each task's own **Files:** list is the authority): `internal/menu/menu.go`, `resolve.go`, `lint.go`, `menu_test.go`, `resolve_test.go`, `render_bytes_test.go`, `lint_test.go` [1]; `internal/conversation/talk.go`, `card_test.go`, `internal/usercommands/conversation_talk_test.go`, `conversation_sale_test.go`, `internal/dialogue/topics.go`, `internal/users/userrecord.menu.go`, `help/talk.template` [2]; `internal/menu/menu.go`, `internal/events/eventtypes.go`, `internal/pager/pager.go`, `pager_test.go`, `context.md`, `internal/users/userrecord.go`, `userrecord.menu.go`, `userrecord.pager.go`, `wrapwidth.go`, `internal/hooks/Message_SendMessages.go`, `help/pagination.template` and the tests listed in its step 8 [2A]; `internal/users/userrecord.pager.go` [3]; `internal/events/eventtypes.go`, `internal/events/buttons.go`, `internal/users/userrecord.go`, `world.go`, `world_button_press_test.go`, `world_input_queue_test.go`, `world_macro_ailimit_test.go` [4]; `internal/buttons/protocol.go`, `state.go`, `top.go`, `layout.go`, `ids.go`, `top_test.go`, `layout_test.go` [5]; `modules/gmcp/gmcp.ButtonPress.go`, `gmcp.Buttons.go`, `gmcp.Buttons_test.go` [6]; `modules/gmcp/gmcp.ButtonsCost_test.go` [7]; `touchdeck.js`, `dashboard.css`, `tools/jstest/touchdeck-buttons.test.js`, `touch-targets.test.js`, `webclient-colours.test.js` [8]; `dashboard.js`, `tools/jstest/dashboard-deck.test.js`, `tools/webclient-tests/touch-frame.js` [9] (`webclient-pure.html` needs no change: `Char.Buttons` already hands the whole message to the deck, `webclient-pure.html:1217-1220`); `docs/README.md`, `docs/PATCH_NOTES.md`, the spec's section 8 and corrections, the `context.md` of `internal/menu`, `internal/conversation`, `internal/users`, `internal/buttons`, `internal/events`, `modules/gmcp` [10].

---

## Task list

1. `internal/menu`: hidden, back-slot and deck-label entries, and `NoEnter`; telnet text byte for byte but a `NoEnter` footer (C12, ruling 5)
2. The talk list and the cards: Enter answers nothing, the deck's Leave ends the talk, ‹Topics returns to the list (ruling 5, D29, C12, C40)
2A. Talk paging, option A: the list is never split, q skips to it, pages fit the screen (ruling 4, C39, C42 to C54) **(new 2026-12-01)**
3. `internal/users`: answer owners and the page stop, Topics while a list is ahead (C6, C14, C56 to C60)
4. The input path: `events.Input.Owner`, `CommandAnswer`, `processInput`'s owner check (C7, C8)
5. `internal/buttons`: the pages state and the choice tops, words only on cards (C1 to C5, C10, C13, C14, C18, C55, ruling 1)
6. `modules/gmcp`: menu presses, the stale owner, re-sending on every input (C9, C11)
7. Guards 1 and 9 for the choice states, a talk's answer paging, and a fight closing the talk (ruling 3, C63 to C65)
8. Client: drawing the choice states, pins and paging, the note (C2, C3, C13); guard 8 and guard 4
9. Client: wiring, the Map tab per state (C15)
10. Docs: `context.md` files, `docs/README.md`, the spec, patch notes
11. Full gate and the headless check
12. PR
13. Malia's check on the S21

---
### Task 1: `internal/menu`: hidden, back-slot and deck-label entries, and `NoEnter`; telnet text byte for byte but a `NoEnter` footer (C12, ruling 5)

**Files:**
- Modify: `internal/menu/menu.go` (`Entry` 35-43, `Menu` 45-63 gains `NoEnter`, `all` 65-73, `footer` 198-213; new `visible`, `Numbered`, `HiddenEntries`)
- Modify: `internal/menu/resolve.go` (`Empty`'s comment at 17; `Resolve` 33-115, its Enter branch 37-50)
- Modify: `internal/menu/lint.go` (`LintLabels` 18-86: the Leave entry's index, hidden ids (duplicates, all digits), a Default naming a hidden entry)
- Modify: `internal/menu/menu_test.go`, `internal/menu/resolve_test.go`, `internal/menu/render_bytes_test.go`, `internal/menu/lint_test.go`

Ruling 5 (owner, 2026-11-30): Enter never leaves a talk. `Menu.NoEnter` makes Enter answer nothing: `Resolve` returns `Empty` for a blank line before `Default` and `Leave` are read, and the computed footer is "Type a number." The talk list and both cards set it (Task 2); prompt menus (`AskMenu`, `AskConfirm`) do not, so their Enter still picks `Default` or `Leave` and every test pinning "press Enter for" or "press Enter to leave" on a prompt stays (`internal/usercommands/builder_menu_test.go:133, 229`; `internal/menu/menu_test.go:42, 174, 207, 251-252, 316`; `internal/menu/resolve_test.go:128`). A `NoEnter` menu's footer is the one change to telnet text this plan makes, approved by the owner 2026-11-30; the byte-for-byte pin below says exactly that.

- [ ] **Step 1: Write the failing tests**

Append to `internal/menu/menu_test.go` (add `"github.com/stretchr/testify/require"` to its imports):

```go
// deckCard is Confirm's sale card carrying the three deck fields plan 3f
// adds (conversation.cardMenu): the No entry marked for the deck's back slot
// with the deck's word Topics, and a hidden farewell entry, the deck's
// Leave. cardMenu also sets NoEnter (Task 2); deckCard leaves it off so the
// tests below measure the deck fields alone.
func deckCard() Menu {
	m := Confirm("Secret of X", "Accept", "Leave")
	m.Body = []string{"Price: 1,500 gold."}
	m.Entries[1].Back = true
	m.Entries[1].DeckLabel = "Topics"
	m.Entries = append(m.Entries, Entry{Id: "farewell", Hidden: true, DeckLabel: "Leave"})
	return m
}

// D29: the deck's fields change no byte of the text. The tagged string at 80
// is today's card (E13), and at every width the card with a hidden entry, a
// back-slot entry and a deck label renders exactly as Confirm's card.
func TestRender_HiddenBackAndDeckLabelLeaveTheTextAlone(t *testing.T) {
	today := Confirm("Secret of X", "Accept", "Leave")
	today.Body = []string{"Price: 1,500 gold."}
	want := "Secret of X\n\nPrice: 1,500 gold.\n\n" +
		"  <ansi fg=\"command\">1.</ansi>     <ansi fg=\"menu-label\">Accept</ansi>\n" +
		"  <ansi fg=\"command\">2.</ansi>     <ansi fg=\"menu-label\">Leave</ansi>\n\n" +
		"Type a number, or press Enter for 2."
	require.Equal(t, want, Render(today, 80), "premise: the card as it is today")
	for _, width := range []int{30, 36, 80} {
		require.Equal(t, Render(today, width), Render(deckCard(), width), "width %d", width)
	}
}

// A hidden entry between two others takes no number: the entry after it is
// 2, Leave is 3, and the footer's Enter names the default by its number.
func TestRender_AHiddenEntryInTheMiddleIsNotNumbered(t *testing.T) {
	m := Menu{
		Entries: []Entry{{Id: "a", Label: "Alpha"}, {Id: "h", Label: "Hush", Hidden: true}, {Id: "b", Label: "Beta"}},
		Default: "b",
		Leave:   "Leave",
	}
	require.Equal(t, strings.Join([]string{
		`  1.     Alpha`,
		`  2.     Beta`,
		`  3.     Leave`,
		``,
		`Type a number, or press Enter for 2.`,
	}, "\n"), plain(renderAt80(m)))
}

// Numbered is what the text numbers, Leave last with an empty Id (E2);
// HiddenEntries is the rest.
func TestNumbered_ListsWhatTheTextNumbersThenLeave(t *testing.T) {
	card := deckCard()
	ids := []string{}
	for _, e := range card.Numbered() {
		ids = append(ids, e.Id)
	}
	require.Equal(t, []string{"yes", "no"}, ids)
	require.True(t, card.Numbered()[1].Back)
	require.Equal(t, []Entry{{Id: "farewell", Hidden: true, DeckLabel: "Leave"}}, card.HiddenEntries())

	talk := talkMenu()
	n := talk.Numbered()
	require.Len(t, n, 4)
	require.Equal(t, Entry{Label: "Leave"}, n[3], "the Leave entry: its label and an empty Id")
	require.Empty(t, talk.HiddenEntries())
}

// Ruling 5 (owner 2026-11-30): on a NoEnter menu the footer says only
// "Type a number.", whatever Default and Leave would have said, and that
// footer is the one change to the text: every other line is today's, at
// every width. A Footer of the menu's own still wins.
func TestRender_NoEnterChangesOnlyTheFooter(t *testing.T) {
	for _, m := range []Menu{talkMenu(), Confirm("Secret of X", "Accept", "Leave"), deckCard()} {
		require.Contains(t, plain(renderAt80(m)), "press Enter", "premise: today's footer names Enter (%q)", m.Heading)
		for _, width := range []int{30, 38, 80} {
			want := m
			want.Footer = "Type a number."
			got := m
			got.NoEnter = true
			require.Equal(t, Render(want, width), Render(got, width), "%q at %d", m.Heading, width)
		}
	}
	custom := Menu{Entries: []Entry{{Id: "a", Label: "A"}}, Leave: "Leave", Footer: "Pick one.", NoEnter: true}
	require.True(t, strings.HasSuffix(plain(renderAt80(custom)), "\n\nPick one."), "a Footer of its own still wins")
}
```

Append to `internal/menu/resolve_test.go` (add `"github.com/stretchr/testify/require"` to its imports):

```go
// D29: a hidden entry is matched only by its exact Id, in any case; never by
// a number, its label, an alias or a prefix. The visible entries and Enter
// resolve as they do on Confirm's card.
func TestResolve_AHiddenEntryIsMatchedOnlyByItsId(t *testing.T) {
	m := deckCard()
	m.Entries[2].Label = "Say goodbye"
	m.Entries[2].Aliases = []string{"bye"}
	for in, want := range map[string]string{"1": "yes", "2": "no", "": "no", "leave": "no", "farewell": "farewell", " FAREWELL ": "farewell"} {
		r := Resolve(m, in)
		require.Equal(t, Chosen, r.Kind, "%q", in)
		require.Equal(t, want, r.Entry.Id, "%q", in)
	}
	require.Equal(t, NoSuchNumber, Resolve(m, "3").Kind, "a hidden entry has no number")
	require.Equal(t, NotAnAnswer, Resolve(m, "Say goodbye").Kind, "not by its label")
	require.Equal(t, NotAnAnswer, Resolve(m, "bye").Kind, "not by its alias")

	pm := Menu{Prefix: true, Entries: []Entry{{Id: "fold", Label: "fold"}, {Id: "farewell", Hidden: true}}}
	r := Resolve(pm, "f")
	require.Equal(t, Chosen, r.Kind, "a prefix never reaches a hidden entry")
	require.Equal(t, "fold", r.Entry.Id)
}

// Numbers count only what the text shows.
func TestResolve_NumbersSkipAHiddenEntry(t *testing.T) {
	m := Menu{Entries: []Entry{{Id: "a", Label: "Alpha"}, {Id: "h", Hidden: true}, {Id: "b", Label: "Beta"}}, Leave: "Leave"}
	r := Resolve(m, "2")
	require.Equal(t, Chosen, r.Kind)
	require.Equal(t, "b", r.Entry.Id)
	require.Equal(t, Leave, Resolve(m, "3").Kind)
	require.Equal(t, NoSuchNumber, Resolve(m, "4").Kind)
}

// Ruling 5 (owner 2026-11-30): on a NoEnter menu a blank line is Empty, read
// before Default and Leave, so Enter neither leaves a talk list nor picks a
// card's default. Every other answer resolves as before.
func TestResolve_NoEnterAnswersNothingOnEnter(t *testing.T) {
	require.Equal(t, Leave, Resolve(talkMenu(), "").Kind, "premise: today Enter leaves the talk list")
	require.Equal(t, "no", Resolve(Confirm("Secret of X", "Accept", "Leave"), "").Entry.Id, "premise: today Enter picks the card's default")

	talk := talkMenu()
	talk.NoEnter = true
	card := deckCard()
	card.NoEnter = true
	for _, m := range []Menu{talk, card} {
		for _, in := range []string{"", "   ", "\t"} {
			require.Equal(t, Empty, Resolve(m, in).Kind, "%q on %q", in, m.Heading)
		}
	}
	require.Equal(t, Leave, Resolve(talk, "4").Kind, "Leave by its number")
	require.Equal(t, Leave, Resolve(talk, "leave").Kind, "Leave by its word")
	for in, want := range map[string]string{"1": "yes", "y": "yes", "2": "no", "n": "no", "farewell": "farewell"} {
		r := Resolve(card, in)
		require.Equal(t, Chosen, r.Kind, "%q", in)
		require.Equal(t, want, r.Entry.Id, "%q", in)
	}
}
```

In `internal/menu/render_bytes_test.go`, move the alias load into a helper and add the telnet-bytes tests. Replace the first lines of `TestRender_DimLineIsDimmerOnTheTelnetPort` (from `_, here, _, ok := runtime.Caller(0)` through the `LoadAliases` error check, lines 38-45) with `loadDogmudAliases(t)`, and append:

```go
// loadDogmudAliases loads DOGMud's colour aliases, so tagged text turns into
// the bytes a telnet player receives.
func loadDogmudAliases(t *testing.T) {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	aliases := filepath.Join(filepath.Dir(here), "..", "..", "_datafiles", "world", "dogmud", "ansi-aliases.yaml")
	if err := ansitags.LoadAliases(aliases); err != nil {
		t.Fatalf("load aliases: %v", err)
	}
}

// telnetBytes is m as a telnet player at 80 columns receives it on the
// screen category, the category every card rides (users.OpenMenu).
func telnetBytes(m menu.Menu) string {
	return ansitags.Parse(messaging.RenderForRecipient(messaging.RenderInput{
		Category: messaging.CategoryScreen, Text: menu.Render(m, 80), Channel: messaging.ChannelAudio, LineWidth: 80,
	}))
}

// D29, plan 3f: a card carrying the deck's fields (a back-slot entry, a deck
// label, a hidden farewell entry) reaches a telnet player byte for byte as
// Confirm's card does today, and never names the hidden entry.
func TestRender_DeckFieldsLeaveTheTelnetBytesAlone(t *testing.T) {
	loadDogmudAliases(t)
	today := menu.Confirm("Secret of X", "Accept", "Leave")
	today.Body = []string{"Price: 1,500 gold."}
	deck := today
	deck.Entries = append([]menu.Entry{}, today.Entries...)
	deck.Entries[1].Back = true
	deck.Entries[1].DeckLabel = "Topics"
	deck.Entries = append(deck.Entries, menu.Entry{Id: "farewell", Hidden: true, DeckLabel: "Leave"})

	require.Equal(t, telnetBytes(today), telnetBytes(deck))
	require.NotContains(t, telnetBytes(deck), "farewell")
	require.NotContains(t, telnetBytes(deck), "Topics")
}

// Ruling 5, plan 3f: NoEnter changes one thing a telnet player reads, the
// footer, which becomes "Type a number." (the telnet change the owner
// approved 2026-11-30). Every other byte of the card and of the talk list
// is today's.
func TestRender_NoEnterChangesOnlyTheFooterOnTheTelnetPort(t *testing.T) {
	loadDogmudAliases(t)
	card := menu.Confirm("Secret of X", "Accept", "Leave")
	card.Body = []string{"Price: 1,500 gold."}
	talk := menu.Menu{
		Heading: "Talking with Kael",
		Entries: []menu.Entry{
			{Id: "feud", Marker: menu.MarkerQuest, Label: "The Feud at the Well", Detail: "Do you want help settling the feud?"},
			{Id: "pass", Label: "How do I reach the high pass?"},
		},
		Leave: "Leave",
	}
	for _, tc := range []struct {
		name   string
		m      menu.Menu
		footer string
	}{
		{"card", card, "Type a number, or press Enter for 2."},
		{"talk list", talk, "Type a number, or press Enter to leave."},
	} {
		before := telnetBytes(tc.m)
		require.Contains(t, before, tc.footer, "%s: premise, today's footer", tc.name)
		noEnter := tc.m
		noEnter.NoEnter = true
		require.Equal(t, strings.Replace(before, tc.footer, "Type a number.", 1), telnetBytes(noEnter), tc.name)
	}
}
```

(Add `"github.com/stretchr/testify/require"` to `render_bytes_test.go`'s imports; `runtime`, `path/filepath`, `strings`, `ansitags` and `messaging` are already there, `render_bytes_test.go:3-13`.)

Append to `internal/menu/lint_test.go` (it uses `hasProblem` and plain `t.Errorf`, as the file does; `deckCard` is `menu_test.go`'s, same package):

```go
// Plan 3f: LintLabels with hidden entries. The Leave entry is still named
// "leave" when a hidden entry stands before it (it is the last numbered
// entry, no longer at index len(Entries)); a hidden entry's id is typed like
// any other, so it must not repeat one; and a Default must name an entry the
// text shows, since the footer names the default by its number. The card
// plan 3f builds is clean.
func TestLintLabels_HiddenEntries(t *testing.T) {
	if probs := LintLabels(deckCard()); len(probs) != 0 {
		t.Errorf("the deck's card flagged: %v", probs)
	}
	leave := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "h", Hidden: true}}, Leave: strings.Repeat("x", 51)}
	if probs := LintLabels(leave); !hasProblem(probs, "entry 2 (leave): label over") {
		t.Errorf("the Leave entry after a hidden entry: %v", probs)
	}
	dupID := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "a", Hidden: true}}}
	if probs := LintLabels(dupID); !hasProblem(probs, "hidden entry (a): duplicate id") {
		t.Errorf("a hidden id repeating a visible one: %v", probs)
	}
	hiddenDefault := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "h", Hidden: true}}, Default: "h"}
	if probs := LintLabels(hiddenDefault); !hasProblem(probs, `default "h" names a hidden entry`) {
		t.Errorf("a default naming a hidden entry: %v", probs)
	}
	// Resolve reads an all-digit line as a number first, so a hidden entry
	// with such an id could never be typed (Entry.Hidden's doc forbids it).
	digits := Menu{Entries: []Entry{{Id: "a", Label: "One"}, {Id: "7", Hidden: true}}}
	if probs := LintLabels(digits); !hasProblem(probs, "hidden entry (7): id is all digits") {
		t.Errorf("a hidden entry with an all-digit id: %v", probs)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/menu/ -count=1`
Expected: FAIL to compile: `unknown field Hidden in struct literal of type Entry` (and `Back`, `DeckLabel`, `NoEnter`, `Numbered`, `HiddenEntries`).

- [ ] **Step 3: Add the fields and accessors in `internal/menu/menu.go`**

Replace `Entry` (35-43):

```go
// Entry is one numbered choice.
type Entry struct {
	Id      string   // returned on choice; also matched when typed exactly
	Marker  string   // "", or one of the Marker constants
	Label   string   // natural language, one line
	Detail  string   // optional second line, indented under the label
	Dim     bool     // rendered grey: heard info, small talk
	Aliases []string // extra exact words that pick this entry ("y", "n")

	// Hidden leaves the entry out of the text: it is not rendered, not
	// numbered, not counted by the footer, and it is matched only by its
	// exact Id (never its label, an alias or a prefix). Its Id must not be
	// all digits, which Resolve reads as a number first. The touch deck
	// shows it as a button, so a card can offer the deck's Leave while every
	// client reads the card's text unchanged (touch arc spec 3, D29). A
	// menu's Default must not name a hidden entry, since the footer names
	// the default by its number (LintLabels refuses it).
	Hidden bool
	// Back draws the entry in the touch deck's back slot (a card's
	// ‹Topics). The text is unchanged.
	Back bool
	// DeckLabel is the deck's word for the entry when it differs from Label
	// ("" uses Label). The text never shows it.
	DeckLabel string
}
```

In `Menu` (45-63), insert after the `AcceptText` line (58):

```go
	// NoEnter makes Enter answer nothing: Resolve returns Empty for a blank
	// line before Default and Leave are read, and the computed footer is
	// "Type a number." (a Footer of the menu's own still wins). The talk
	// list and its cards set it, so a stray Enter after the last page never
	// ends a talk or declines an offer (owner ruling 2026-11-30). Prompt
	// menus leave it off: there Enter still picks Default or Leave.
	NoEnter bool
```

Replace `all` (65-73):

```go
// visible returns the entries the text shows, in order: every entry that
// is not Hidden. With no hidden entry it returns Entries itself, so such a
// menu renders and resolves exactly as before.
func (m Menu) visible() []Entry {
	hidden := 0
	for _, e := range m.Entries {
		if e.Hidden {
			hidden++
		}
	}
	if hidden == 0 {
		return m.Entries
	}
	out := make([]Entry, 0, len(m.Entries)-hidden)
	for _, e := range m.Entries {
		if !e.Hidden {
			out = append(out, e)
		}
	}
	return out
}

// all returns the entries as numbered: the visible ones, then Leave.
func (m Menu) all() []Entry {
	vis := m.visible()
	if m.Leave == "" {
		return vis
	}
	out := make([]Entry, 0, len(vis)+1)
	out = append(out, vis...)
	return append(out, Entry{Label: m.Leave})
}

// Numbered is the menu's entries as Render numbers them: entry i is number
// i+1, and when Leave is set the last is the Leave entry, with an empty Id
// and Leave as its label. Hidden entries are left out. The touch deck draws
// a menu's choices from it (plan 3f). The slice may be Entries itself, so
// the caller must not change it.
func (m Menu) Numbered() []Entry { return m.all() }

// HiddenEntries is the menu's Hidden entries in their order, nil when there
// are none.
func (m Menu) HiddenEntries() []Entry {
	var out []Entry
	for _, e := range m.Entries {
		if e.Hidden {
			out = append(out, e)
		}
	}
	return out
}
```

Replace `footer` (198-213) whole:

```go
func footer(m Menu) string {
	if m.Footer != "" {
		return m.Footer
	}
	if m.NoEnter {
		// Enter answers nothing here (Resolve), so the footer names only the
		// number (owner ruling 2026-11-30).
		return "Type a number."
	}
	if m.Default != "" {
		// The default's number counts only the entries the text shows.
		for i, e := range m.visible() {
			if e.Id == m.Default {
				return fmt.Sprintf("Type a number, or press Enter for %d.", i+1)
			}
		}
	}
	if m.Leave != "" {
		return "Type a number, or press Enter to leave."
	}
	return "Type a number."
}
```

- [ ] **Step 4: Make `Resolve` number and match by what the text shows, and honour `NoEnter`**

In `internal/menu/resolve.go`:

Replace `Empty`'s comment (17):

```go
	Empty                          // Enter on a NoEnter menu, or on a menu with no Default and no Leave
```

In `Resolve`, replace

```go
	in := strings.TrimSpace(input)
	all := m.all()

	if in == "" {
		if m.Default != "" {
```

with

```go
	in := strings.TrimSpace(input)
	vis := m.visible()
	all := m.all()

	if in == "" {
		if m.NoEnter {
			// Enter answers nothing on this menu, read before Default and
			// Leave (owner ruling 2026-11-30: Enter never leaves a talk).
			return Result{Kind: Empty}
		}
		if m.Default != "" {
```

Replace the digit branch's `e := m.Entries[n-1]` with `e := vis[n-1]`.

Replace the exact-match loop

```go
	for i := range m.Entries {
		e := m.Entries[i]
		if strings.EqualFold(e.Label, in) || strings.EqualFold(e.Id, in) {
```

with

```go
	for i := range m.Entries {
		e := m.Entries[i]
		if e.Hidden {
			// A hidden entry answers only its exact Id (D29).
			if strings.EqualFold(e.Id, in) {
				return Result{Kind: Chosen, Entry: &e}
			}
			continue
		}
		if strings.EqualFold(e.Label, in) || strings.EqualFold(e.Id, in) {
```

and in the `m.Prefix` branch replace `for _, e := range m.Entries {` with `for _, e := range vis {`.

(The Enter branch keeps reading `m.Entries` for `Default`: it matches by Id, not position.)

- [ ] **Step 4b: Make `LintLabels` see hidden entries (`internal/menu/lint.go`)**

`LintLabels` walks `m.all()`, which now leaves hidden entries out, so `i == len(m.Entries)` no longer finds the Leave entry when a hidden one exists, and a hidden id escapes the duplicate-id check. In the doc comment, replace

```go
// labels or ids, and a Default that names a real entry. The Leave label is
// linted like any other. Phase 1 wires it into the dialogue validator.
```

with

```go
// labels or ids, and a Default that names a real entry the text shows (not
// a Hidden one). The Leave label is linted like any other; a Hidden entry
// has no label to lint, but its id must not repeat another's. Phase 1 wires
// it into the dialogue validator.
```

Replace

```go
	for i, e := range m.all() {
		id := e.Id
		if m.Leave != "" && i == len(m.Entries) {
			id = "leave"
		}
```

with

```go
	numbered := m.all()
	for i, e := range numbered {
		id := e.Id
		if m.Leave != "" && i == len(numbered)-1 {
			id = "leave"
		}
```

After the loop's closing brace (before the `// A leave alias is checked first` comment), insert:

```go
	// A hidden entry is never rendered, but its exact id is typed like any
	// other (Resolve), so it must not repeat an id (plan 3f, D29).
	for _, e := range m.HiddenEntries() {
		if e.Id == "" {
			continue
		}
		if allDigits(e.Id) {
			// Resolve reads an all-digit line as a number first, so this
			// entry could never be chosen (Entry.Hidden).
			probs = append(probs, fmt.Sprintf("hidden entry (%s): id is all digits, which Resolve reads as a number", e.Id))
		}
		if seenID[e.Id] {
			probs = append(probs, fmt.Sprintf("hidden entry (%s): duplicate id", e.Id))
		}
		seenID[e.Id] = true
	}
```

Replace the Default check

```go
	if m.Default != "" {
		found := false
		for _, e := range m.Entries {
			if e.Id == m.Default {
				found = true
				break
			}
		}
		if !found {
			probs = append(probs, fmt.Sprintf("default %q names no entry", m.Default))
		}
	}
```

with

```go
	if m.Default != "" {
		found, hidden := false, false
		for _, e := range m.Entries {
			if e.Id == m.Default {
				found, hidden = true, e.Hidden
				break
			}
		}
		switch {
		case !found:
			probs = append(probs, fmt.Sprintf("default %q names no entry", m.Default))
		case hidden:
			// The footer names the default by its number, and a hidden entry
			// has none (plan 3f).
			probs = append(probs, fmt.Sprintf("default %q names a hidden entry", m.Default))
		}
	}
```

- [ ] **Step 5: Run the package**

Run: `go test ./internal/menu/ -count=1`
Expected: `ok`. Every existing render and resolve test passes unchanged: a menu with no hidden entry takes the `hidden == 0` path, and no existing menu sets `NoEnter` (the footer pins at `menu_test.go:42, 174, 207, 251-252, 316` and `resolve_test.go:128` are prompt or plain menus).

- [ ] **Step 6: Run the packages that build menus**

Run: `go test ./internal/prompt/ ./internal/dialogue/ ./internal/users/ ./internal/conversation/ ./internal/usercommands/ -count=1`
Expected: `ok` five times. Nothing sets `NoEnter` yet (Task 2 does), so no player text moves in this commit.

- [ ] **Step 7: Sabotage**

(a) In `visible`, change `if hidden == 0 {` to `if true {`. Run step 5: `TestRender_HiddenBackAndDeckLabelLeaveTheTextAlone` FAILS (a third numbered line), `TestRender_DeckFieldsLeaveTheTelnetBytesAlone` FAILS, and `TestNumbered_ListsWhatTheTextNumbersThenLeave` FAILS (`[yes no farewell]`). Restore.
(b) In `footer`, change `range m.visible()` back to `range m.Entries`. Run step 5: `TestRender_AHiddenEntryInTheMiddleIsNotNumbered` FAILS (`press Enter for 3`). Restore.
(c) In `Resolve`'s hidden branch delete the `continue`. Run step 5: `TestResolve_AHiddenEntryIsMatchedOnlyByItsId` FAILS (`not by its label`). Restore.
(d) In the digit branch change `vis[n-1]` back to `m.Entries[n-1]`. Run step 5: `TestResolve_NumbersSkipAHiddenEntry` FAILS (`h`, not `b`). Restore.
(e) In `LintLabels` change `i == len(numbered)-1` back to `i == len(m.Entries)`. Run step 5: `TestLintLabels_HiddenEntries` FAILS (`the Leave entry after a hidden entry`: the problem names `entry 2 ()`). Restore.
(f) Delete the hidden-entry loop in `LintLabels`. Run step 5: `TestLintLabels_HiddenEntries` FAILS (`a hidden id repeating a visible one`). Restore.
(g) Delete the `case hidden:` branch. Run step 5: `TestLintLabels_HiddenEntries` FAILS (`a default naming a hidden entry`). Restore.
(g2) Delete the `if allDigits(e.Id) { ... }` block in `LintLabels`' hidden-entry loop. Run step 5: `TestLintLabels_HiddenEntries` FAILS (`a hidden entry with an all-digit id`). Restore.
(h) In `Resolve` delete the `if m.NoEnter { ... }` block. Run step 5: `TestResolve_NoEnterAnswersNothingOnEnter` FAILS (`"" on "Kael sets down..."`: `Leave`, not `Empty`). Restore.
(i) In `footer` delete the `if m.NoEnter { ... }` block. Run step 5: `TestRender_NoEnterChangesOnlyTheFooter` and `TestRender_NoEnterChangesOnlyTheFooterOnTheTelnetPort` FAIL (the footer still names Enter). Restore.
(j) In `footer` move the `if m.NoEnter` block below the `if m.Default != ""` block. Run step 5: `TestRender_NoEnterChangesOnlyTheFooter` FAILS for "Secret of X" (`press Enter for 2`) while the talk list passes, so the order is pinned. Restore and re-run: `ok`.

- [ ] **Step 8: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (prints nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/menu/ -count=1` (`ok` three times).

```bash
git add internal/menu/menu.go internal/menu/resolve.go internal/menu/lint.go internal/menu/menu_test.go internal/menu/resolve_test.go internal/menu/render_bytes_test.go internal/menu/lint_test.go
git commit -F - <<'EOF'
feat(menu): hidden, back-slot and deck-label entries, and NoEnter (#779 D29)

A menu entry can now be hidden from the text (not rendered, not
numbered, matched only by its exact Id), marked for the touch deck's
back slot, and given the deck's own word. None of them changes a byte
of what a telnet or Mudlet player reads: a test pins the card's text
through the telnet colour pipeline, with and without them. LintLabels
still names the Leave entry after a hidden one, checks hidden ids for
duplicates and for being all digits, and refuses a Default that names
a hidden entry.

Menu.NoEnter makes Enter answer nothing (owner ruling 2026-11-30:
Enter never leaves a talk): Resolve returns Empty for a blank line
before Default and Leave, and the footer reads "Type a number.". That
footer is the one telnet change, pinned byte for byte. Nothing sets
NoEnter yet; the talk list and its cards do in the next commit.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 2: The talk list and the cards: Enter answers nothing, the deck's Leave ends the talk, ‹Topics returns to the list (ruling 5, D29, C12, C40)

**Files:**
- Modify: `internal/dialogue/topics.go` (`Menu` 198-221: the literal at 201 sets `NoEnter`)
- Modify: `internal/dialogue/topics_test.go`, `internal/dialogue/help_handin_copy_test.go`
- Modify: `internal/conversation/talk.go` (`offerCard` 331-358, `saleCard` 360-372; new `cardFarewell`, `cardMenu`)
- Modify: `internal/conversation/card_test.go`
- Modify: `internal/users/userrecord.menu.go` (`RouteMenuInput` 347-394: its doc 347-351 and the `menu.Empty` case 384-386)
- Modify: `internal/users/userrecord_menu_test.go`
- Modify: `internal/usercommands/conversation_talk_test.go` (`TestOffer_PitchThenCardLeaveGrantsNothing` 189-208), `internal/usercommands/conversation_sale_test.go`, `internal/usercommands/conversation_pager_mark_test.go`
- Modify: `_datafiles/world/dogmud/templates/help/talk.template` (18-22, 32-35)
- Modify: `internal/dialogue/context.md` (the `Menu` sentence at 48-49)

Ruling 5 (owner, 2026-11-30): Enter never leaves a talk. The talk list (`dialogue.(*DialogueFile).Menu`) and both cards (built by one constructor, `cardMenu`) set `menu.Menu.NoEnter` (Task 1), so a blank line resolves to `menu.Empty` on every game menu this game opens: `OpenMenu`'s only production callers are `talk.go:219` (the list), `:341` (the offer card) and `:366` (the sale card) (grep `\.OpenMenu(` over non-test Go finds those three). `RouteMenuInput`'s `menu.Empty` case today re-sends the menu (`userrecord.menu.go:384-386`); it becomes consumed and silent. The prompt is still redrawn: `processInput` calls `sendPrompt(user)` after `RouteMenuInput` consumes a line (`world.go:1105-1113`, the call at 1112). Decision C40: the cards set `NoEnter` too, since Enter there today picks Leave and re-opens the list, so a stray Enter after the last page would decline an offer. The pager still reads Enter first while pages wait (`world.go:1083-1093`), so Enter keeps turning pages; only once the reply is fully shown does it reach the menu, and there it does nothing.

- [ ] **Step 1: Write the failing tests**

Append to `internal/dialogue/topics_test.go` (add `"strings"` to its imports; `menu` and `require` are there, `topics_test.go:3-9`):

```go
// Owner ruling 2026-11-30: Enter never leaves a talk. The talk list sets
// NoEnter, so Enter answers nothing and the footer says only "Type a
// number.", also for an NPC with no dialogue file.
func TestMenu_EnterNeverLeavesTheTalk(t *testing.T) {
	df, f := loadFixture(t, menuFixtureYAML), newFake()
	f.gold = 5
	m := df.Menu("Hunter Bram", f.ps())
	require.True(t, m.NoEnter)
	require.Equal(t, menu.Empty, menu.Resolve(m, "").Kind, "Enter answers nothing")
	require.Equal(t, menu.Leave, menu.Resolve(m, "leave").Kind, "Leave still leaves")
	require.True(t, strings.HasSuffix(menu.Render(m, 80), "\n\nType a number."), "%q", menu.Render(m, 80))
	var none *DialogueFile
	require.True(t, none.Menu("Hunter Bram", f.ps()).NoEnter)
}
```

Append to `internal/dialogue/help_handin_copy_test.go`:

```go
// Ruling 5 (owner 2026-11-30): `help talk` must not tell a player that Enter
// ends a conversation or declines an offer, and must say that Enter alone
// does nothing there.
func TestHelp_TalkSaysEnterDoesNotLeave(t *testing.T) {
	talk := strings.Join(helpParagraphs(t, "talk"), "\n")
	require.Contains(t, talk, "Leave", "premise: the paragraphs were read")
	require.NotContains(t, talk, "Enter without typing anything, or choose")
	require.NotContains(t, talk, "Pressing Enter also means Leave")
	require.Contains(t, talk, "Pressing Enter without typing a number does nothing.")
}
```

Append to `internal/conversation/card_test.go` (add `"github.com/GoMudEngine/GoMud/internal/menu"` to its imports):

```go
// D29, ruling 5: both cards' text is menu.Confirm's for every client with
// one change, the NoEnter footer "Type a number." (C40: Enter answers
// nothing on a card). The deck reads entry 2 as ‹Topics in its back slot
// and a hidden farewell entry as its Leave.
func TestCardMenu_ConfirmsTextWithTheNoEnterFooterAndTheDeckFields(t *testing.T) {
	card := cardMenu("The Wolf Hunt")
	for _, width := range []int{36, 80} {
		want := menu.Confirm("The Wolf Hunt", "Accept", "Leave")
		want.Footer = "Type a number."
		require.Equal(t, menu.Render(want, width), menu.Render(card, width), "width %d", width)
	}
	require.True(t, card.NoEnter, "Enter answers nothing on a card (C40)")
	require.Equal(t, menu.Empty, menu.Resolve(card, "").Kind)
	n := card.Numbered()
	require.Len(t, n, 2)
	require.Equal(t, "yes", n[0].Id)
	require.False(t, n[0].Back)
	require.Equal(t, "no", n[1].Id)
	require.True(t, n[1].Back, "the text's Leave returns to the topics: the deck's back slot")
	require.Equal(t, "Topics", n[1].DeckLabel)
	require.Equal(t, []menu.Entry{{Id: cardFarewell, Hidden: true, DeckLabel: "Leave"}}, card.HiddenEntries())
}
```

Append to `internal/users/userrecord_menu_test.go` (the file uses plain `t.Fatalf`; `events` and `menu` are imported, `userrecord_menu_test.go:3-13`):

```go
// Ruling 5: Enter on a NoEnter game menu answers nothing. The line is
// consumed, the menu stays open, no callback runs and nothing is sent (the
// prompt redraw is processInput's, world.go sendPrompt).
func TestRouteMenuInput_EnterOnANoEnterMenuDoesNothing(t *testing.T) {
	u, r := menuUser(), &rec{}
	m := testMenu()
	m.NoEnter = true
	u.OpenMenu(m, r.session())
	events.DrainQueuedMessagesForTest(u.UserId)
	for _, in := range []string{"", "   "} {
		if !u.RouteMenuInput(in, true) {
			t.Fatalf("Enter %q was not consumed", in)
		}
	}
	if !u.HasOpenMenu() || len(r.closed) != 0 || len(r.chosen) != 0 {
		t.Fatalf("Enter changed the menu: open %v closed %v chosen %v", u.HasOpenMenu(), r.closed, r.chosen)
	}
	if out := events.DrainQueuedMessagesForTest(u.UserId); len(out) != 0 {
		t.Fatalf("Enter sent %q", out)
	}
}
```

In `internal/usercommands/conversation_talk_test.go`, `TestOffer_PitchThenCardLeaveGrantsNothing` (189-208) pins today's "Enter answers the card". Replace its last four lines

```go
	require.True(t, user.RouteMenuInput("", true), "Enter answers the card")
	require.NotContains(t, questTokensFor(1), "7-start")
	require.True(t, user.HasOpenMenu(), "the talk menu came back")
	require.Contains(t, drained(1), "Talking with Skeleton")
```

with

```go
	require.True(t, user.RouteMenuInput("", true), "Enter is consumed")
	require.Empty(t, drained(1), "and answers nothing: no line, no list (ruling 5, C40)")
	require.True(t, user.HasOpenMenu(), "the card stays open")
	require.True(t, user.RouteMenuInput("2", true), "2 is the text's Leave")
	require.NotContains(t, questTokensFor(1), "7-start")
	require.True(t, user.HasOpenMenu(), "the talk menu came back")
	require.Contains(t, drained(1), "Talking with Skeleton")
```

Append to the same file (its imports already cover these tests):

```go
// D29, R3: the card's hidden farewell entry, the deck's Leave, ends the talk
// silently: no menu, no line, nothing granted. The card's text is Confirm's
// with the NoEnter footer: two numbered entries, "Type a number.", and no
// word of the hidden entry.
func TestOffer_CardFarewellEndsTheTalkSilently(t *testing.T) {
	user, mob, done := offerFixture(t)
	t.Cleanup(done)
	conversation.Talk(user, mustRoom(t, user), mob)
	drained(1)
	drained(2)

	require.True(t, user.RouteMenuInput("1", true), "1 is the offer")
	card := stripAnsiTags(drained(1))
	require.Contains(t, card, "  1.     Accept\n  2.     Leave\n\nType a number.")
	require.NotContains(t, card, "press Enter")
	require.NotContains(t, card, "farewell")
	require.NotContains(t, card, "  3.")
	drained(2)

	require.True(t, user.RouteMenuInput("farewell", true))
	require.False(t, user.HasOpenMenu(), "the talk ended")
	require.Empty(t, drained(1), "silently")
	require.Empty(t, drained(2))
	require.NotContains(t, questTokensFor(1), "7-start")
}

// R3: the card's entry 2, the deck's ‹Topics, returns to the topic list.
func TestOffer_CardTopicsEntryReturnsToTheList(t *testing.T) {
	user, mob, done := offerFixture(t)
	t.Cleanup(done)
	conversation.Talk(user, mustRoom(t, user), mob)
	require.True(t, user.RouteMenuInput("1", true), "1 is the offer")
	drained(1)
	require.True(t, user.RouteMenuInput("2", true), "2 is the text's Leave")
	require.True(t, user.HasOpenMenu())
	require.Contains(t, drained(1), "Talking with Skeleton")
	require.NotContains(t, questTokensFor(1), "7-start")
}

// Ruling 5: Enter on the talk list answers nothing: the talk stays open,
// nothing is said and no menu is sent again. Its footer says so.
func TestTalk_EnterOnTheListDoesNothing(t *testing.T) {
	user, mob, done := talkFixture(t)
	t.Cleanup(done)
	conversation.Talk(user, mustRoom(t, user), mob)
	list := stripAnsiTags(drained(1))
	require.Contains(t, list, "  3.     Leave\n\nType a number.", "the NoEnter footer")
	require.NotContains(t, list, "press Enter")
	drained(2)

	require.True(t, user.RouteMenuInput("", true), "Enter is consumed")
	require.True(t, user.HasOpenMenu(), "the talk stays open")
	require.Empty(t, drained(1), "nothing is sent")
	require.Empty(t, drained(2), "and nobody in the room hears a thing")
	require.True(t, user.RouteMenuInput("leave", true), "Leave still ends it")
	require.False(t, user.HasOpenMenu())
}
```

(`talkFixtureYAML` (`conversation_talk_test.go:29-48`) has three topics, the third (`deeper`) gated on `heardRequired: [secret]`, which `TestTalk_OpenerThenPrivateMenu` (144-159) pins as hidden; so a fresh talk lists `bones` and `secret`, and Leave is `3.`.)

Append to `internal/usercommands/conversation_sale_test.go`:

```go
// D29, R3: the sale card's farewell ends the talk and charges nothing.
func TestSale_CardFarewellEndsTheTalkAndChargesNothing(t *testing.T) {
	seedSaleRecipes(t)
	user, mob, done := fixtureWith(t, saleTalkYAML)
	t.Cleanup(done)
	user.Character.Gold = 5000
	user.Character.Skills = map[string]int{"zzcraft": 10, "zzcraft2": 20}
	conversation.Talk(user, mustRoom(t, user), mob)
	require.True(t, user.RouteMenuInput("1", true), "the sale's card")
	require.Contains(t, drained(1), "Price: 1,500 gold.")
	drained(2)

	require.True(t, user.RouteMenuInput("farewell", true))
	require.False(t, user.HasOpenMenu(), "the talk ended")
	require.Empty(t, drained(1), "silently")
	require.Equal(t, 5000, user.Character.Gold, "nothing charged")
	require.False(t, user.Character.HasRecipe("zz-sale-a"))
}

// Ruling 5, C40: Enter on the sale card neither buys nor declines.
func TestSale_EnterOnTheCardDoesNothing(t *testing.T) {
	seedSaleRecipes(t)
	user, mob, done := fixtureWith(t, saleTalkYAML)
	t.Cleanup(done)
	user.Character.Gold = 5000
	user.Character.Skills = map[string]int{"zzcraft": 10, "zzcraft2": 20}
	conversation.Talk(user, mustRoom(t, user), mob)
	require.True(t, user.RouteMenuInput("1", true), "the sale's card")
	drained(1)
	drained(2)

	require.True(t, user.RouteMenuInput("", true))
	require.Empty(t, drained(1), "no line and no list")
	require.True(t, user.HasOpenMenu(), "the card stays open")
	require.Equal(t, 5000, user.Character.Gold)
}
```

In `internal/usercommands/conversation_pager_mark_test.go`, move the 20-topic dialogue into a helper and add the paged-talk test. In `TestTalk_EveryLineToThePlayerIsTheReply`, delete lines 17-21 (`var b strings.Builder` through the `for` loop's closing brace) and replace line 22 (`user, mob, cleanup := fixtureWith(t, b.String())`) with `user, mob, cleanup := fixtureWith(t, crierYAML())`, then append:

```go
// crierYAML is a dialogue with an opener, a hint and 20 info topics: a talk
// list long enough to page at 10 rows.
func crierYAML() string {
	var b strings.Builder
	b.WriteString("mobid: 1\nzone: TestZone\nopener:\n  text: \"Crier's news, fresh as the morning.\"\n  hints: \"Choose a line below.\"\ntopics:\n")
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&b, "  - key: t%d\n    kind: info\n    label: \"Topic number %d\"\n    text: \"Answer %d.\"\n", i, i, i)
	}
	return b.String()
}

// pageTalk runs talk as one typed line's reply and hands the reply to the
// pager as Message_SendMessage does (hooks), returning the text to write
// now: the whole reply, or page one with the rest waiting. The drain walks
// the queue's heap, not its delivery order, so a caller may read whether
// pages wait and what the menu does, never which line lands on which page.
func pageTalk(t *testing.T, user *users.UserRecord, mob *mobs.Mob) string {
	t.Helper()
	events.DrainAllQueuedEventsForTest()
	events.OpenReply(user.UserId)
	conversation.Talk(user, mustRoom(t, user), mob)
	events.CloseReply(user.UserId)
	for _, m := range events.DrainQueuedMessageEventsForTest(user.UserId) {
		user.HoldReply(m.Text)
	}
	return user.EndReply()
}

// Ruling 5: once a long talk reply has been read to its last page, Enter
// does nothing: the talk stays open and nothing is sent. Enter still turns
// every page first, since the pager reads a typed line before the menu
// (world.go processInput).
func TestTalk_AFullyShownTalkStaysOpen(t *testing.T) {
	user, mob, cleanup := fixtureWith(t, crierYAML())
	t.Cleanup(cleanup)
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })
	user.PageSize = 10
	t.Cleanup(func() { user.PageSize = 0 })

	pageTalk(t, user, mob)
	require.True(t, user.PagesWaiting(), "premise: the reply pages at 10 rows")
	for range 10 {
		if _, consumed := user.RoutePagerInput(""); !consumed {
			break
		}
	}
	require.False(t, user.PagesWaiting(), "every page shown")

	_, consumed := user.RoutePagerInput("")
	require.False(t, consumed, "with no pages left Enter reaches the menu")
	require.True(t, user.RouteMenuInput("", true), "and the menu consumes it")
	require.True(t, user.HasOpenMenu(), "the talk stays open")
	require.Empty(t, events.DrainQueuedMessagesForTest(user.UserId), "nothing is sent")
}
```

(Add `"github.com/GoMudEngine/GoMud/internal/mobs"` and `"github.com/GoMudEngine/GoMud/internal/users"` to `conversation_pager_mark_test.go`'s imports; it has `fmt`, `strings`, `testing`, `conversation`, `events`, `require`, `conversation_pager_mark_test.go:3-11`. `fixtureWith` is `conversation_talk_test.go:94-106`. Task 2A changes `pageTalk`'s `user.HoldReply(m.Text)` to pass `m.Units` and `m.Card`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/dialogue/ -run 'TestMenu_EnterNeverLeavesTheTalk|TestHelp_TalkSaysEnterDoesNotLeave' -count=1`
Expected: FAIL: `TestMenu_EnterNeverLeavesTheTalk` (`NoEnter` false), `TestHelp_TalkSaysEnterDoesNotLeave` (the help still says "Enter without typing anything, or choose").
Run: `go test ./internal/conversation/ -run TestCardMenu_ -count=1`
Expected: FAIL to compile: `undefined: cardMenu`.
Run: `go test ./internal/users/ -run TestRouteMenuInput_EnterOnANoEnterMenuDoesNothing -count=1`
Expected: FAIL: `Enter sent ["...Pick..."]` (today's `menu.Empty` case re-sends the menu).
Run: `go test ./internal/usercommands/ -run 'TestOffer_|TestSale_|TestTalk_EnterOnTheList|TestTalk_AFullyShown|TestTalk_EveryLine' -count=1`
Expected: FAIL: `TestOffer_PitchThenCardLeaveGrantsNothing` (Enter picked Leave: a list was sent), `TestOffer_CardFarewellEndsTheTalkSilently` (the card's footer is "press Enter for 2", and `farewell` is not an answer today), `TestSale_CardFarewell...` and `TestSale_EnterOnTheCardDoesNothing`, `TestTalk_EnterOnTheListDoesNothing` (the footer, then Enter left the talk), `TestTalk_AFullyShownTalkStaysOpen` (`the talk stays open`: Enter after the last page left it, the live run's finding 3). `TestOffer_CardTopicsEntryReturnsToTheList` and `TestTalk_EveryLineToThePlayerIsTheReply` pass (they pin behaviour that stays).

- [ ] **Step 3: The talk list sets `NoEnter` (`internal/dialogue/topics.go`)**

In `Menu` (198-221), replace the doc comment and the literal (198-201)

```go
// Menu builds the talk menu: eligible offers and hand-ins first, then
// eligible info topics, each group in authored order. Heard info is Dim.
func (df *DialogueFile) Menu(npcName string, ps *PlayerState) menu.Menu {
	m := menu.Menu{Heading: "Talking with " + npcName, Leave: "Leave"}
```

with

```go
// Menu builds the talk menu: eligible offers and hand-ins first, then
// eligible info topics, each group in authored order. Heard info is Dim.
// Enter answers nothing (NoEnter): only Leave ends a talk (owner ruling
// 2026-11-30).
func (df *DialogueFile) Menu(npcName string, ps *PlayerState) menu.Menu {
	m := menu.Menu{Heading: "Talking with " + npcName, Leave: "Leave", NoEnter: true}
```

- [ ] **Step 4: Build both cards from one constructor in `internal/conversation/talk.go`**

Add above `offerCard`:

```go
// cardFarewell is the Id of a card's hidden entry: the touch deck's Leave,
// which ends the talk (touch arc spec 3 R3, D29).
const cardFarewell = "farewell"

// cardMenu is the Accept / Leave card an offer or a sale shows under its
// label. Its text is menu.Confirm's for every client (1 Accept, 2 Leave,
// and Leave returns to the topics, D29) with one change: Enter answers
// nothing (NoEnter, owner ruling 2026-11-30), so a stray Enter never
// declines an offer, and the footer says "Type a number.". Confirm's
// Default stays as it is; NoEnter is read first, so it is never used. The
// touch deck reads two more things from it: entry 2 is drawn in the back
// slot as ‹Topics, since returning to the topics is what it does, and a
// hidden farewell entry is the deck's Leave, which ends the talk (R3). A
// typed "farewell" picks it too, as any entry's exact Id does
// (menu.Resolve).
func cardMenu(label string) menu.Menu {
	card := menu.Confirm(label, "Accept", "Leave")
	card.NoEnter = true
	for i := range card.Entries {
		if card.Entries[i].Id == "no" {
			card.Entries[i].Back = true
			card.Entries[i].DeckLabel = "Topics"
		}
	}
	card.Entries = append(card.Entries, menu.Entry{Id: cardFarewell, Hidden: true, DeckLabel: "Leave"})
	return card
}
```

In `offerCard`, replace `card := menu.Confirm(t.Label, "Accept", "Leave")` (337) with `card := cardMenu(t.Label)`, and make the choose handler's first lines:

```go
	user.OpenMenu(card, session(user, mob, func(e menu.Entry) {
		if e.Id == cardFarewell {
			// The deck's Leave: choosing it has already closed the card, so
			// the talk ends here, silently (R3).
			return
		}
		granted, closes := "", false
```

In `saleCard`, replace `card := menu.Confirm(t.Label, "Accept", "Leave")` (364) with `card := cardMenu(t.Label)`, and the handler with:

```go
	user.OpenMenu(card, session(user, mob, func(e menu.Entry) {
		if e.Id == cardFarewell {
			return // the deck's Leave ends the talk (R3)
		}
		if e.Id == "yes" {
			acceptSale(user, inst, key)
		}
		openMenu(user, inst)
	}))
```

Update both doc comments (each card's own text, `talk.go:331-334` and `:360-361`). In `offerCard`'s, replace

```go
// Enter is Leave. Accept re-checks eligibility before granting; either way
// the talk menu comes back. prefer is the item instance a give named, which
// Accept takes in place of the first match (zero from the menu).
```

with

```go
// Enter answers nothing (cardMenu). Accept re-checks eligibility before
// granting; Accept or Leave brings the talk menu back, and the deck's
// farewell ends the talk. prefer is the item instance a give named, which
// Accept takes in place of the first match (zero from the menu).
```

In `saleCard`'s, replace

```go
// saleCard is the private Accept / Leave after a sale's pitch, with its price.
// Either way the talk menu comes back.
```

with

```go
// saleCard is the private Accept / Leave after a sale's pitch, with its price.
// Accept or Leave brings the talk menu back; the deck's farewell ends the
// talk; Enter answers nothing (cardMenu).
```

- [ ] **Step 5: Enter on a game menu is consumed and silent (`internal/users/userrecord.menu.go`)**

In `RouteMenuInput`'s doc comment (347-351), replace

```go
// has a topic, and returns false so the caller runs it as a command. Only
// typed lines may answer.
```

with

```go
// has a topic, and returns false so the caller runs it as a command. Only
// typed lines may answer. Enter on a menu where it answers nothing
// (menu.Menu.NoEnter: the talk list and its cards) is consumed and sends
// nothing; the caller redraws the prompt (world.go processInput).
```

Replace the `menu.Empty` case (384-386)

```go
	case menu.Empty:
		u.SendText(messaging.CategoryScreen, menu.Render(om.m, u.WrapWidth()))
		return true
```

with

```go
	case menu.Empty:
		// Enter answers nothing (owner ruling 2026-11-30: Enter never leaves
		// a talk). Every game menu sets NoEnter (internal/conversation), so
		// this is a stray Enter after the last page: consume it, send nothing.
		return true
```

(`messaging` and `menu` stay imported: `noSuchChoiceLine` and the other cases use them.)

- [ ] **Step 6: `help talk` says what Enter does now (`_datafiles/world/dogmud/templates/help/talk.template`)**

Replace lines 18-22

```
  Type the number of a line and press Enter to say it. They answer, and
  the list comes back so you can say more. To end the conversation, press
  Enter without typing anything, or choose <ansi fg="yellow">Leave</ansi>, the last line. Typing
  any other command also ends the conversation, and the game carries out
  that command.
```

with

```
  Type the number of a line and press Enter to say it. They answer, and
  the list comes back so you can say more. To end the conversation,
  choose <ansi fg="yellow">Leave</ansi>, the last line. Pressing Enter without typing a number
  does nothing. Typing any other command also ends the conversation, and
  the game carries out that command.
```

Replace lines 32-35

```
  When you choose a quest from the list, they tell you what they want.
  Then two lines appear: <ansi fg="yellow">1. Accept</ansi> takes the quest, and <ansi fg="yellow">2. Leave</ansi>
  says no for now. Pressing Enter also means Leave. Either way, the list
  comes back, and you can ask about the quest again later.
```

with

```
  When you choose a quest from the list, they tell you what they want.
  Then two lines appear: <ansi fg="yellow">1. Accept</ansi> takes the quest, and <ansi fg="yellow">2. Leave</ansi>
  says no for now. Either way, the list comes back, and you can ask about
  the quest again later.
```

Plain words, no dash, each line under 80 visible columns (the longest, "  choose Leave, the last line. Pressing Enter without typing a number", is 70), one paragraph each with the same two-space indent, so `TestHelpFilesStateTheirLayout` and `TestEveryHelpPageFitsEveryWidth` (`internal/guards`) hold. Grep `_datafiles` for any other line that says Enter leaves a talk: `grep -rn -i "enter" _datafiles/world/dogmud --include=*.yaml --include=*.template | grep -i "leave\|talk\|conversation"` finds only these two lines of `talk.template`; Dewey's hints (`dialogue/newcomer_antechamber/9491.yaml:10, 22, 32, 44`) say "type the number, then press Enter", which stays true.

- [ ] **Step 7: `internal/dialogue/context.md`**

Task 10 does not cover this file. In the paragraph at 44-52, replace

```
  hand-ins, label with the `playerLine` under it, and never dimmed. `Apply`
```

with

```
  hand-ins, label with the `playerLine` under it, and never dimmed. `Menu`
  sets `menu.Menu.NoEnter` (plan 3f, owner ruling 2026-11-30): Enter answers
  nothing in a talk and the footer reads "Type a number."; only Leave ends
  it. `Apply`
```

- [ ] **Step 8: Run the tests**

Run: `go test ./internal/dialogue/ ./internal/conversation/ ./internal/users/ -count=1`
Expected: `ok` three times.
Run: `go test ./internal/usercommands/ -run 'TestCardMenu_|TestOffer_|TestSale_|TestTalk_|TestHandIn_' -count=1`
Expected: `ok`.
Run: `go test ./internal/guards/ -run 'TestHelp' -count=1`
Expected: `ok` (the help layout and width guards).

- [ ] **Step 9: Check the harness and the smoke test read no text they would now miss**

E50: the harness code parses no menu text. This task changes one line a telnet player reads in a talk, the footer ("Type a number." for "Type a number, or press Enter to leave." on the list and "... press Enter for 2." on a card), approved by the owner 2026-11-30. Grep the goals for the old footer or for Enter used to leave: `grep -rn -i "press enter\|enter to leave" tools/playtest/goals` (expect nothing; `tools/playtest/.run/` holds old run logs, not goals). Re-check that the smoke test still answers cards by label: `go test . -run TestSmoke_ -count=1`. Expected: `ok`.

- [ ] **Step 10: Sabotage**

(a) In `offerCard` delete the `if e.Id == cardFarewell { ... return }` block. Run step 8: `TestOffer_CardFarewellEndsTheTalkSilently` FAILS (`the talk ended`: the list re-opened). Restore.
(b) The same in `saleCard`: `TestSale_CardFarewellEndsTheTalkAndChargesNothing` FAILS. Restore.
(b2) In `offerCard`'s handler, after the `cardFarewell` block, add `if e.Id == "no" { return }`. Run step 8: `TestOffer_CardTopicsEntryReturnsToTheList` FAILS (the talk ended instead of the list coming back), and so does `TestOffer_PitchThenCardLeaveGrantsNothing`. Restore.
(c) In `cardMenu` delete `card.Entries[i].Back = true`. Run step 8: `TestCardMenu_ConfirmsTextWithTheNoEnterFooterAndTheDeckFields` FAILS. Restore.
(d) In `cardMenu` delete `card.NoEnter = true`. Run step 8: `TestCardMenu_...` (the footer), `TestOffer_PitchThenCardLeaveGrantsNothing` (`no line, no list`) and `TestSale_EnterOnTheCardDoesNothing` FAIL. Restore.
(e) In `dialogue.Menu` remove `NoEnter: true`. Run step 8: `TestMenu_EnterNeverLeavesTheTalk`, `TestTalk_EnterOnTheListDoesNothing` and `TestTalk_AFullyShownTalkStaysOpen` FAIL. Restore.
(f) In `RouteMenuInput`'s `menu.Empty` case put back `u.SendText(messaging.CategoryScreen, menu.Render(om.m, u.WrapWidth()))` before `return true`. Run step 8: `TestRouteMenuInput_EnterOnANoEnterMenuDoesNothing` (`Enter sent`), `TestTalk_EnterOnTheListDoesNothing` and `TestTalk_AFullyShownTalkStaysOpen` (`nothing is sent`) FAIL. Restore.
(g) In `talk.template` put back "Pressing Enter also means Leave." Run step 8: `TestHelp_TalkSaysEnterDoesNotLeave` FAILS. Restore and re-run: `ok`.

- [ ] **Step 11: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/dialogue/ ./internal/conversation/ ./internal/users/ ./internal/usercommands/ -count=1` (`ok` six times).

```bash
git add internal/dialogue/topics.go internal/dialogue/topics_test.go internal/dialogue/help_handin_copy_test.go internal/dialogue/context.md internal/conversation/talk.go internal/conversation/card_test.go internal/users/userrecord.menu.go internal/users/userrecord_menu_test.go internal/usercommands/conversation_talk_test.go internal/usercommands/conversation_sale_test.go internal/usercommands/conversation_pager_mark_test.go _datafiles/world/dogmud/templates/help/talk.template
git commit -F - <<'EOF'
feat(conversation): Enter never leaves a talk; a card's deck Leave ends it (#779 R3, D29)

The talk list and both cards set NoEnter (owner ruling 2026-11-30).
Enter still turns a long reply's pages, since the pager reads it
first; once the reply is fully shown Enter does nothing: the talk
stays open, nothing is sent, and the prompt is redrawn. Leave ends a
talk. A card no longer takes Enter as Leave, so a stray Enter never
declines an offer. The footer of both now reads "Type a number.",
the one telnet change, approved; help talk says the same.

Offer and sale cards are built by one constructor. The deck reads
entry 2 as Topics in its back slot, and a hidden farewell entry as
its Leave, which ends the talk without a word and grants or charges
nothing.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 2A: Talk paging, option A: the list is never split, q skips to it, pages fit the screen (C39, C42, C44 to C46, C71, C86, C87)

**Files:**
- Modify: `internal/menu/menu.go` (imports; `Render` 75-107 becomes `RenderParts`'s text; new `RenderParts`, `menuUnits`, `Menu.IsCard`), `internal/menu/menu_test.go`
- Modify: `internal/events/eventtypes.go` (`Message` 218-237 gains `Units` and `Card`)
- Modify: `internal/pager/pager.go` (whole file: `MinScreenRows`, `SkipTopics`, `SkipChoices`, `Part`, `IsList`, `SkipTo`, `Cut` and its `cutter`, `Pages`, `StopLine`, `sizeFor`), `internal/pager/pager_test.go`, `internal/pager/context.md`
- Modify: `internal/users/userrecord.go` (`sendTextAt` 563-580; new `sendMenuText`, `queueText`)
- Modify: `internal/users/userrecord.menu.go` (imports 3-9; `OpenMenu` 124-128; `RouteMenuInput`'s `menu.Empty` case as Task 2 left it; new `isCard`)
- Modify: `internal/users/userrecord.pager.go` (whole file: `heldText`, `pagerState.list`, `.skip` and `.listCut`, `HoldReply`, `EndReply`, `replyParts`, `skipToLocked`, `takeListCut`, `PageRows`'s doc, `pagerStopLine`, `RoutePagerInput`, `FlushPagesInCombat`)
- Modify: `internal/users/wrapwidth.go` (`StoreReportedRows` 49-60)
- Modify: `internal/hooks/Message_SendMessages.go` (39)
- Modify (tests): `internal/users/userrecord_pager_test.go`, `internal/users/prompt_wrap_test.go`, `internal/hooks/pager_reply_test.go`, `internal/usercommands/conversation_pager_mark_test.go`, `modules/gmcp/gmcp_input_done_test.go`, `modules/gmcp/gmcp_client_display_rows_test.go`
- Modify: `_datafiles/world/dogmud/templates/help/pagination.template` (after the `::rows` block, 9-13; the `set pagesize 30` row, 22-23), `_datafiles/world/dogmud/templates/help/set.template` (69-70), `_datafiles/world/dogmud/templates/help/talk.template` (a paragraph after the "Choosing from the list" paragraph Task 2 rewrote)
- Modify: `internal/dialogue/help_handin_copy_test.go`

**What changes and why.** Today a talk's reply is held as one block and cut purely by rows (`pager.Cut`, `pager.go:123-150`; `users.EndReply`, `userrecord.pager.go:41-67`), so the pager cannot tell where the menu starts. The live run on the S21 (C:/tmp/dogmud-3f-context/README.md, "What the live run found") showed the cost: upright, Crier Toke's first page ended inside entry 1 (`run-up1.log:65-67`); Hunter Delk's 3-entry list left its footer alone on page 2 (`run-up3.log:576-583, 628-630`); q in Garve's 3-page answer dropped the topic list with the rest (`run-up4.log`, README finding 2); and sideways the 9-row screen got 10-row pages (`pager.MinSize`, `pager.go:25, 89`; `users.StoreReportedRows`, `wrapwidth.go:53`), so every page scrolled its top rows off (`run-side.log:60-71`, the heading lost; the offer card's Accept and Leave alone on page 3, `run-side.log:347-351`). Owner ruling (option A, 2026-11-30): pages break only inside the NPC's answer; the topic list is never split: it sits under the last answer page when it fits, else starts its own page, and a list taller than a page breaks only between whole entries; in a talk q skips to the list; pages fit the real screen.

**The mechanism.** `menu.RenderParts` renders a menu exactly as `Render` and counts its keep-together units (C46: heading and body travel with the first entry, the footer with the last; a card's units are its heading and body, then all its choices with the footer, C98, so Accept and Leave never split). `users.OpenMenu` sends the menu through one sender, `sendMenuText`, which sets `events.Message.Units`, and `events.Message.Card` when the menu has an entry with `Back` set (a card: Task 2's `cardMenu` marks entry `no`). The screen category is not word wrapped by the pipeline (`messaging/pipeline.go:99-101` calls `wrap` only when `shouldWrap`, and `shouldWrap`'s allowlist, `pipeline.go:139-183`, names no `CategoryScreen`); `RenderForRecipient` only trims trailing line breaks and wraps the text in a colour tag (`pipeline.go:63, 196-201`); `templates.AnsiParse` (`templates.go:538-559`) and `util.StripCharsForScreenReaders` (`util.go:1188-1230`, which replaces characters one for one and keeps `\n`) keep every line break. So the line counts reach `HoldReply` intact. `Message_SendMessage` hands units and card to `HoldReply(text, units, card)`; `EndReply` turns the held messages into `[]pager.Part` (runs of free text joined exactly as today, each menu a part of its own), and `pager.Cut` (one cutter, C39) lays them out: a list that does not fit the rows left on a page that already holds lines starts its own page; a list taller than a page breaks only between its units; a unit taller than a page starts a page and is cut by rows there. `Cut` reports `list`, the page showing the first entry of the reply's last list (decision C86: the page holding the last line of the unit with the first entry, so q always lands where the choices begin, even when a card's heading and body run over a page before its Accept). While that page is still ahead, `RoutePagerInput`'s q shows it and the stop line names what q skips to: "q for topics" for a talk list, "q for choices" for a card (C71, `pager.SkipTo`). A part whose units do not add up to its lines is paged as free text and logged (C45). Pages fit the screen: `StoreReportedRows` clamps to `pager.MinScreenRows` (4), and a page that follows the screen is the height less the stop line and the prompt, at least 1 (C44); `MinSize` (10) stays the floor of `set pagesize` (`usercommands/set.go:599`) and of a set size, and the screen reader size stays 20.

**C42, C87 and what they mean on telnet.** q skips only while the page with the list's first entry is still ahead. On the list's own pages (a list taller than a page, read past its first entry, or a list that opens page 1 because nothing came before it) q drops the rest as before, so the rest of the list is not shown. Decision C87 gives it back: when q drops the rest of a reply that holds a list (`pagerState.listCut`), the next Enter, which reaches the open menu as `menu.Empty` (the list is `NoEnter`), re-sends the menu once through `sendMenuText`, so it pages by option A like any reply; a second Enter is silent again. Enter after a list that was fully shown stays silent (ruling 5). Typing `leave`, a topic's number or any command works throughout, since the menu stays open and resolves against all its entries. One more telnet habit: `q` is also the alias of `quests` (`_datafiles/world/dogmud/keywords.yaml:347`), so a q typed when no page is waiting breaks off the talk and opens the quest log; `help talk` says so (step 9).

**Checked readers of the height.** The only other reader of `GetScreenHeight` is the map (`internal/usercommands/skill.map.go:157`): it reaches `mapSizeFor` only at a wrap width of 80 or more, and there the height is read only by `map wide`, as `max(standardMapHeight, h)` with `standardMapHeight` 21 (`skill.map.go:73, 82-95, 101-107`), so a height under 10 draws the 21-row map as it does today. Telnet heights are not clamped where they arrive: NAWS stores the raw height (`internal/inputhandlers/term_iac.go:206-210`), and the cursor report refuses a height under `minAnsiScreenRows` 10 (`term_ansi.go:181, 193`); `sizeFor` reads a height under `MinScreenRows` as `MinScreenRows`, so a 1-row NAWS report pages at 2 rows, never at 0 (decision C47). `set pagesize` with no argument reports `PageRows()`, the page for a reply without a list (`Size` reserves the "q to stop" line); a reply with a list reserves the longer "q for topics" or "q for choices" line, which wraps to a second row only on a screen under 35 columns, so there a talk's page is one row shorter than the number `set pagesize` reports (decision C73).

- [ ] **Step 1: The live run's five cases as tests on today's code**

These pin the ruling with the run's own text. They are written against today's API (a lines-only `Cut` and `Pages`, a one-argument `HoldReply`) through one adapter per file, so they compile and run on master and are seen failing for the reason the run found; step 8 switches the adapters to the new API. Every fixture is lifted from the logs as the phone drew it (38 columns upright, 59 sideways); each list ends with the `NoEnter` footer Task 2 gives ("Type a number.", one row), where the run showed the old two-row "press Enter to leave" or "press Enter for 2".

Append to `internal/pager/pager_test.go`:

```go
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

// pagesLive is Pages for r on a reader width columns wide (prompts wrapped
// at the same width) whose screen reports reported rows, following the
// screen, and the index of the page r's list starts on.
//
// Today's Pages takes lines only, so this first form flattens r and cannot
// tell where the list starts (-1). Step 8 passes r's parts.
func pagesLive(r liveReply, width, reported int) ([][]string, int) {
	return Pages(append(append([]string{}, r.free...), r.list...), width, width, reported, 0, false), -1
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
```

Append to `internal/users/userrecord_pager_test.go`:

```go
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
// then the card (11 lines) with the NoEnter footer and a card's two units
// (C98): heading and body (7), then Accept, Leave, blank and footer (4).
// Live it was 3 pages of 10 rows, Accept and Leave alone on page 3.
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
	`  2.     Leave`,
	``,
	`Type a number.`,
}

var offerUnits = []int{7, 4}

// holdLive holds a reply of free lines then a menu, as Message_SendMessage
// holds a talk's messages; card marks the menu as a card.
//
// Today HoldReply takes text only, so this first form drops units and
// card; step 8 passes them.
func holdLive(u *UserRecord, free, list []string, units []int, card bool) {
	u.HoldReply(strings.Join(free, "\n") + "\n")
	u.HoldReply(strings.Join(list, "\n") + "\n")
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
	require.Equal(t, "Page 1 of 3: Enter, q for topics ", u.pagerStopLine(), "the stop line names the topics")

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
	require.Equal(t, "Page 2 of 3: Enter, q for topics ", u.pagerStopLine())
	out, consumed = u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "do you more good than it does a dead\n"), "%q", out)
	require.False(t, u.PagesWaiting())
}

// C71, C86: on a card q skips to Accept and Leave, so the stop line says
// "q for choices", and q lands on the page that shows them. Toke's pitch
// sideways: 7-row pages; his words fill pages 1 and 2; the card (11 rows)
// starts page 3 with its heading and body (7 rows), and its choices (4
// rows) do not fit after them, so page 4 is Accept, Leave and the footer.
// q on page 1 shows page 4. Read with Enter, page 3 still offers "q for
// choices", since the choices are still ahead.
func TestPager_TokesOfferSidewaysQSkipsToTheChoices(t *testing.T) {
	u := screenUser(t, 18864, 59, 9)
	holdLive(u, offerFree, offerCard, offerUnits, true)
	first := u.EndReply()
	require.Contains(t, first, "Lantern, the inn with the best taps in the coulee. Do it in\n")
	require.NotContains(t, first, "that order", "page 1 is 7 rows")
	require.Equal(t, "Page 1 of 4: Enter, q for choices ", u.pagerStopLine(), "a card's skip names the choices")

	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "  1.     Accept\n  2.     Leave\n\nType a number.\n"), "q shows Accept and Leave: %q", out)
	require.False(t, u.PagesWaiting(), "page 4 was the last")

	holdLive(u, offerFree, offerCard, offerUnits, true)
	u.EndReply()
	u.RoutePagerInput("")
	out, _ = u.RoutePagerInput("")
	require.True(t, strings.HasPrefix(out, "Find Your Footing\n\nCrier Toke wants you"), "page 3 is the card's heading and body: %q", out)
	require.Equal(t, "Page 3 of 4: Enter, q for choices ", u.pagerStopLine(), "the choices are still ahead")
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
```

In `modules/gmcp/gmcp_client_display_rows_test.go`, replace lines 24-27

```go
	reportCols(id, `{"cols": 60, "rows": 4}`)
	require.Equal(t, 10, connections.GetClientSettings(id).Display.GetScreenHeight(), "clamped to the pager's floor")
	reportCols(id, `{"screenreader": true}`)
	require.Equal(t, 10, connections.GetClientSettings(id).Display.GetScreenHeight(), "a report without rows keeps the height")
```

with

```go
	reportCols(id, `{"cols": 59, "rows": 9}`)
	require.Equal(t, 9, connections.GetClientSettings(id).Display.GetScreenHeight(), "the sideways S21: stored as reported, no 10-row floor (C44)")
	reportCols(id, `{"cols": 60, "rows": 2}`)
	require.Equal(t, 4, connections.GetClientSettings(id).Display.GetScreenHeight(), "clamped to pager.MinScreenRows")
	reportCols(id, `{"screenreader": true}`)
	require.Equal(t, 4, connections.GetClientSettings(id).Display.GetScreenHeight(), "a report without rows keeps the height")
```

- [ ] **Step 2: Run them on today's code to see each fail for the reason the run found**

Run: `go test ./internal/pager/ -run 'TestLiveFixtures_|TestPages_Toke|TestPages_Delk' -count=1`
Expected: `TestLiveFixtures_UnitsAddUp` passes (the fixtures are whole). FAIL:
- `TestPages_TokeUprightNeverSplitsAnEntry`: `page 2 opens inside a list unit, at "          town?"` (the run's split inside entry 1).
- `TestPages_DelksListIsNeverSplit`: `page 2 opens inside a list unit, at "Type a number."` (the footer alone).
- `TestPages_TokeSidewaysFitsTheNineRowScreen`: `page 1: 9 rows less the stop line and the prompt` (10 rows, not at most 7).

Run: `go test ./internal/users/ -run 'TestPager_Garve|TestPager_TokesOffer|TestStoreReportedRows_' -count=1`
Expected: FAIL:
- `TestPager_GarvesAnswerQSkipsToTheTopics` and `TestPager_GarvesAnswerQFromPageTwo`: the stop line is `"Page 1 of 3: Enter, q to stop "` (and q would return `""`, dropping the list).
- `TestPager_TokesOfferSidewaysQSkipsToTheChoices`: page 1 holds "that order" (10 rows today), the run's 3 pages with Accept and Leave alone on the last.
- `TestStoreReportedRows_TheSidewaysPhonePagesAtItsOwnHeight`: 10 stored, not 9.

Run: `go test ./modules/gmcp/ -run TestClientDisplay_StoresRowsClamped -count=1`
Expected: FAIL: 10, not 9.

Record these messages: each fixture has now been seen failing on today's code. (The `units` and `card` parameters of `holdLive` are unused until step 8; Go compiles that.)

- [ ] **Step 3: Write the tests of the new surface**

These name new symbols, so they fail to compile until steps 5 to 8.

Append to `internal/menu/menu_test.go` (`require` is imported by Task 1):

```go
// Plan 3f option A: RenderParts's text is Render's, and its units cover
// every line, for every menu shape this file draws, at every width.
func TestRenderParts_UnitsCoverEveryLine(t *testing.T) {
	body := Confirm("Cull the Wash", "Accept", "Leave")
	body.Body = []string{
		"Garve has asked you to thin out the bandits in the wash again: a bandit scout first, then a bandit squatter.",
		"Reward: 6 gold, and training in weapon combat.",
	}
	noEnter := talkMenu()
	noEnter.NoEnter = true
	cols := Menu{Columns: 2, Entries: []Entry{{Id: "a", Label: "alpha"}, {Id: "b", Label: "beta"}, {Id: "c", Label: "gamma"}}}
	long := Menu{Entries: []Entry{
		{Id: "a", Label: "Who are you?"},
		{Id: "c", Label: "How do I get to the Drill Yard?", Detail: strings.Repeat("word ", 30)},
	}}
	twelve := Menu{Heading: "Talking with Toke", Leave: "Leave", NoEnter: true}
	for i := range 12 {
		twelve.Entries = append(twelve.Entries, Entry{Id: string(rune('a' + i)), Label: "How do I get to the far side of the coulee?"})
	}
	custom := Menu{Entries: []Entry{{Id: "a", Label: "Accept"}}, Footer: "Choose carefully, because the choice you make here is final."}
	for _, m := range []Menu{talkMenu(), noEnter, body, deckCard(), cols, {Heading: "Nothing here."}, long, twelve, custom} {
		for _, width := range []int{30, 36, 38, 59, 80} {
			text, units := RenderParts(m, width)
			require.Equal(t, Render(m, width), text, "%q at %d", m.Heading, width)
			sum := 0
			for _, n := range units {
				require.Positive(t, n, "%q at %d: an empty unit", m.Heading, width)
				sum += n
			}
			require.Equal(t, len(strings.Split(text, "\n")), sum, "%q at %d", m.Heading, width)
		}
	}
}

// C98: a card (a menu with a back-slot entry) has two units, its heading
// and body, then all its choices with the footer, so Accept and Leave never
// split across pages. A card with no heading or body is one unit.
func TestRenderParts_ACardKeepsItsChoicesTogether(t *testing.T) {
	body := []string{"Thin out the bandits in the wash: a scout, then a squatter.", "Reward: 6 gold, and training in weapon combat."}
	plainConfirm := Confirm("Cull the Wash", "Accept", "Leave")
	plainConfirm.Body = body
	_, units := RenderParts(plainConfirm, 59)
	require.Equal(t, []int{6, 3}, units, "premise: a Confirm with no Back entry is no card and keeps C46")

	card := Confirm("Cull the Wash", "Accept", "Leave")
	card.Body = body
	card.Entries[1].Back = true
	card.NoEnter = true
	require.True(t, card.IsCard())
	require.False(t, talkMenu().IsCard())
	text, units := RenderParts(card, 59)
	require.Equal(t, Render(card, 59), text)
	require.Equal(t, []int{5, 4}, units, "heading, blank, two body lines, blank; Accept, Leave, blank, footer")

	bare := Menu{Entries: []Entry{{Id: "yes", Label: "Accept"}, {Id: "no", Label: "Leave", Back: true}}}
	_, units = RenderParts(bare, 80)
	require.Equal(t, []int{4}, units, "a card with no heading or body is one unit")
}

// C46: the heading and body travel with the first entry, each further entry
// is a unit of its own, and the footer travels with the last entry. A
// two-column menu, or one with no entries, is one unit. (A card: C98,
// above.)
func TestRenderParts_HeadingWithTheFirstEntryFooterWithTheLast(t *testing.T) {
	_, units := RenderParts(talkMenu(), 80)
	require.Equal(t, []int{4, 1, 1, 3}, units, "heading, blank, feud and its detail; pass; carve; Leave, blank, footer")

	body := Confirm("Cull the Wash", "Accept", "Leave")
	body.Body = []string{
		"Garve has asked you to thin out the bandits in the wash again: a bandit scout first, then a bandit squatter.",
		"Reward: 6 gold, and training in weapon combat.",
	}
	_, units = RenderParts(body, 80)
	require.Equal(t, []int{7, 3}, units, "heading, blank, three body lines, blank, Accept; Leave, blank, footer")

	_, units = RenderParts(Menu{Heading: "Nothing here."}, 80)
	require.Equal(t, []int{3}, units, "no entries: heading, blank, footer")

	_, units = RenderParts(Menu{Columns: 2, Entries: []Entry{{Id: "a", Label: "alpha"}, {Id: "b", Label: "beta"}, {Id: "c", Label: "gamma"}}}, 80)
	require.Equal(t, []int{4}, units, "two columns: two rows, blank, footer")

	_, units = RenderParts(Menu{Entries: []Entry{{Id: "c", Label: "How do I get to the Drill Yard?"}}}, 36)
	require.Equal(t, []int{4}, units, "one entry: its two label lines, blank, footer")
}
```

Append to `internal/pager/pager_test.go` (add `"os"` and `"path/filepath"` to its imports):

```go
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

// C71: the stop line's word for q follows the reply's last list: none, a
// talk list's topics, or a card's choices.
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

// A reply with a list reserves the longer stop line: at 30 columns
// "q for topics" wraps to two rows where "q to stop" fits one.
func TestPages_ReservesTheSkipStopLineWhenTheReplyHasAList(t *testing.T) {
	require.Equal(t, 1, stopRows(StopLine(1, 1, ""), 30, 30))
	require.Equal(t, 2, stopRows(StopLine(1, 1, SkipTopics), 30, 30))
	free := make([]string, 30)
	for i := range free {
		free[i] = "x"
	}
	list := Part{Lines: []string{"H", "", "1. a", "", "Type a number."}, Units: []int{3, 2}}
	pages, _ := Pages([]Part{{Lines: free}, list}, 30, 30, 16, 0, false)
	require.Len(t, pages[0], 13, "16 rows less 2 for the topics stop line, less the prompt row")
	plain, _ := Pages([]Part{{Lines: free}}, 30, 30, 16, 0, false)
	require.Len(t, plain[0], 14, "without a list the stop line is one row")
}

// C71: while a reply's list is still ahead the stop line names what q skips
// to; both forms fit one row on the S21 upright (38 columns), even at page
// 10 of 12.
func TestStopLine_SkipWords(t *testing.T) {
	require.Equal(t, "Page 1 of 3: Enter, q for topics ", StopLine(1, 3, SkipTopics))
	require.Equal(t, "Page 1 of 3: Enter, q for choices ", StopLine(1, 3, SkipChoices))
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
```

Append to `internal/users/userrecord_pager_test.go` (add `"os"`, `"path/filepath"`, `"github.com/GoMudEngine/GoMud/internal/events"`, `"github.com/GoMudEngine/GoMud/internal/menu"` and `"github.com/GoMudEngine/GoMud/internal/messaging"` to its imports, `userrecord_pager_test.go:3-13`):

```go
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
	card := menu.Confirm("The Wolf Hunt", "Accept", "Leave")
	card.Entries[1].Back = true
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
		u.HoldReply(msg.Text, msg.Units, msg.Card)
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

// C98: a card's choices never split. A card with a 2-line body on the S21
// sideways (59 columns, 7-row pages) is 9 rows: its heading and body make
// one page, and Accept, Leave and the footer the next, together. With C46's
// units (heading, body and Accept; then Leave and the footer) q would show
// Leave without Accept.
func TestPager_ACardsChoicesStayTogetherSideways(t *testing.T) {
	u := screenUser(t, 18865, 59, 9)
	card := menu.Confirm("Cull the Wash", "Accept", "Leave")
	card.Body = []string{"Thin out the bandits in the wash: a scout, then a squatter.", "Reward: 6 gold, and training in weapon combat."}
	card.Entries[1].Back = true
	card.NoEnter = true
	text, units := menu.RenderParts(card, u.WrapWidth())
	require.Equal(t, []int{5, 4}, units)
	u.HoldReply("You say, \"Do you need a hand with the wash?\"\nCaravan Guard Garve says, \"I do.\"\n", nil, false)
	u.HoldReply(promptSlotsTagRE.ReplaceAllString(text, "")+"\n", units, true)

	u.EndReply()
	require.Equal(t, "Page 1 of 3: Enter, q for choices ", u.pagerStopLine())
	out, consumed := u.RoutePagerInput("q")
	require.True(t, consumed)
	require.True(t, strings.HasPrefix(out, "  1.     Accept\n  2.     Leave\n\nType a number.\n"), "Accept and Leave on one page: %q", out)
	require.False(t, u.PagesWaiting())
}
```

Append to `internal/hooks/pager_reply_test.go`:

```go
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
		return strings.Contains(s, "reply 8\n") && strings.Contains(visibleLastLine(s), "Page 1 of 2: Enter, q for topics")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
	require.NotContains(t, lf(screen), "Talking with Hunter Delk", "the list waits, whole, on page 2")
}

// C71: a card's Card flag reaches the pager too: the stop line names the
// choices.
func TestPager_ACardsFlagReachesThePager(t *testing.T) {
	_, screen := pagerFixture(t)
	replyOf(8)
	Message_SendMessage(events.Message{UserId: 1, Reply: true, Units: []int{2, 4}, Card: true,
		Text: "Find Your Footing\n\n  1.     Accept\n  2.     Leave\n\nType a number.\n"})
	Pager_ReplyEnd(events.InputDone{UserId: 1})
	RedrawPrompt_SendRedraw(events.RedrawPrompt{UserId: 1})
	require.Eventually(t, func() bool {
		return strings.Contains(visibleLastLine(lf(screen)), "Page 1 of 2: Enter, q for choices")
	}, time.Second, 10*time.Millisecond, "screen %q", screen.bytes())
}
```

Append to `internal/usercommands/conversation_pager_mark_test.go` (add `"github.com/GoMudEngine/GoMud/internal/pager"` to its imports):

```go
// Plan 3f option A: talk's list reaches the pager with its keep-together
// units (users.OpenMenu, menu.RenderParts): a unit per entry, Leave
// included, adding up to the list's lines, and it is no card. Every other
// line of the reply is free text.
func TestTalk_TheListCarriesItsUnits(t *testing.T) {
	user, mob, cleanup := fixtureWith(t, crierYAML())
	t.Cleanup(cleanup)
	events.DrainAllQueuedEventsForTest()
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })

	events.OpenReply(user.UserId)
	conversation.Talk(user, mustRoom(t, user), mob)
	events.CloseReply(user.UserId)

	lists := 0
	for _, m := range events.DrainQueuedMessageEventsForTest(user.UserId) {
		if m.Units == nil {
			require.NotContains(t, m.Text, "Talking with", "only the menu carries units")
			continue
		}
		lists++
		require.Contains(t, m.Text, "Topic number 20")
		require.Len(t, m.Units, 21, "20 topics and Leave")
		require.False(t, m.Card, "a talk list is no card")
		sum := 0
		for _, n := range m.Units {
			sum += n
		}
		require.Len(t, pager.Lines(m.Text), sum)
	}
	require.Equal(t, 1, lists)
}
```

- [ ] **Step 4: Run them to see them fail**

Run: `go test ./internal/menu/ ./internal/pager/ ./internal/users/ ./internal/hooks/ ./internal/usercommands/ -count=1`
Expected: FAIL to compile: `undefined: RenderParts`, `undefined: Part`, `undefined: SkipTo`, `undefined: SkipTopics`, `too many arguments in call to u.HoldReply`, `unknown field Units in struct literal of type events.Message` (and `Card`).

- [ ] **Step 5: `menu.RenderParts` and `Menu.IsCard` (`internal/menu/menu.go`)**

Add `"slices"` to the imports (7-14). Replace `Render` (75-107) with:

```go
// Render draws the menu for a reader width columns wide (their
// UserRecord.WrapWidth). Callers send it on messaging.CategoryScreen (player
// menus) or CategoryAdmin (builders). It is RenderParts's text.
func Render(m Menu, width int) string {
	text, _ := RenderParts(m, width)
	return text
}

// RenderParts draws the menu as Render does and returns its keep-together
// units with it: the line counts, in order, of the stretches a pager must
// not split (touch arc plan 3f, option A; decision C46). The first unit is
// the heading, the body and the first entry, with every line between them;
// each further entry is a unit of its own (its label lines and its Detail
// lines); the last entry's unit also takes the blank line and the footer. A
// card (IsCard) has two units instead: its heading and body, then every
// entry with the blank line and the footer, so its choices (Accept and
// Leave) never split across pages (C98). A two-column menu, or one with no
// entries, is one unit, and so is a card with no heading or body. The units
// add up to the text's line count. users.OpenMenu sends the units with the
// text (events.Message.Units).
func RenderParts(m Menu, width int) (string, []int) {
	var b strings.Builder
	if m.Heading != "" {
		b.WriteString(strings.Join(wrapLines(m.Heading, width), "\n"))
		b.WriteString("\n\n")
	}
	if len(m.Body) > 0 {
		for _, para := range m.Body {
			for _, line := range wrapLines(para, width) {
				b.WriteString(line)
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}
	entries := m.all()
	before := strings.Count(b.String(), "\n") // the heading's and body's lines
	var ends []int                             // the line breaks written once each entry is drawn
	if len(entries) > 0 {
		if m.Columns == 2 {
			renderColumns(&b, entries)
		} else {
			numW := len(strconv.Itoa(len(entries)))
			for i, e := range entries {
				renderEntry(&b, i+1, numW, e, width)
				ends = append(ends, strings.Count(b.String(), "\n"))
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(strings.Join(wrapLines(footer(m), width), "\n"))
	text := b.String()
	total := strings.Count(text, "\n") + 1
	if m.IsCard() && len(ends) > 0 {
		// A card's choices travel together (C98).
		if before == 0 {
			return text, []int{total}
		}
		return text, []int{before, total - before}
	}
	return text, menuUnits(ends, total)
}

// IsCard reports whether m is a card: it has an entry for the touch deck's
// back slot (an offer's or a sale's Accept and Leave,
// conversation.cardMenu). RenderParts keeps a card's choices on one page,
// and the pager's q skips to them (plan 3f C71, C98).
func (m Menu) IsCard() bool {
	return slices.ContainsFunc(m.Entries, func(e Entry) bool { return e.Back })
}

// menuUnits is RenderParts's units for a text of total lines, given the
// line breaks written once each entry was drawn (ends, empty for a
// two-column menu or one with no entries): entry 1's unit runs from the
// top, each further entry's from the entry before it, and the last takes
// the rest (the blank line and the footer).
func menuUnits(ends []int, total int) []int {
	if len(ends) == 0 {
		return []int{total}
	}
	units := make([]int, len(ends))
	prev := 0
	for i, end := range ends {
		units[i] = end - prev
		prev = end
	}
	units[len(units)-1] += total - prev
	return units
}
```

- [ ] **Step 6: `events.Message.Units` and `Card` (`internal/events/eventtypes.go`)**

In `Message` (218-237), after the `Reply bool` field (236), add:

```go
	// Units is set only on a game menu's text (users.OpenMenu, plan 3f
	// option A): the line counts, in order, of the stretches the pager keeps
	// on one page (menu.RenderParts), adding up to the text's lines. nil for
	// every other message.
	Units []int
	// Card is set with Units when the menu is a card: it has an entry for
	// the touch deck's back slot (menu.Entry.Back; an offer's or a sale's
	// Accept and Leave, C55). The pager's stop line then says q skips to
	// the choices, not the topics (C71).
	Card bool
```

- [ ] **Step 7: The pager, the users wiring and the hook**

Replace `internal/pager/pager.go` whole:

```go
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
	// SkipTopics and SkipChoices are the words StopLine gives q while the
	// page showing a reply's list's first entry is still ahead (C86): a talk's topic list, or
	// a card's Accept and Leave (plan 3f C71; SkipTo picks one).
	SkipTopics  = "topics"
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

// StopLine is the prompt shown while pages wait: page is the page just
// shown (from 1), of the number of pages. Plain words ("1 of 3", never
// "1/3"), so a screen reader reads it as it is. skipTo is "" for "q to
// stop", or the word for what q skips to while the page showing a reply's
// list's first entry is still ahead (SkipTopics, SkipChoices; plan 3f C71,
// C86). "q to
// stop" is 32 columns at page 10 of 12, one row down to a 33-column phone;
// "q for topics" is 35 and "q for choices" 36, one row on the S21's 38. The
// single trailing space is where the cursor sits.
func StopLine(page, of int, skipTo string) string {
	if skipTo == "" {
		return fmt.Sprintf("Page %d of %d: Enter, q to stop ", page, of)
	}
	return fmt.Sprintf("Page %d of %d: Enter, q for %s ", page, of, skipTo)
}
```

In `internal/users/userrecord.go`, replace `sendTextAt` (563-580) with:

```go
// sendTextAt is SendText queued at an event priority: a higher number is
// delivered after every lower-numbered line in flight, including lines
// queued later in the same event pass.
func (u *UserRecord) sendTextAt(cat messaging.Category, txt string, priority int) {
	u.queueText(cat, txt, nil, false, priority)
}

// sendMenuText sends a game menu's text (menu.RenderParts) on the screen
// category at an event priority, carrying its keep-together units in
// events.Message.Units, so the pager never splits an entry, nor a menu that
// fits the rows left, and whether the menu is a card (events.Message.Card,
// C71). Every game menu render in users goes through it: OpenMenu and
// RouteMenuInput's re-show of a list q cut short (C87).
func (u *UserRecord) sendMenuText(text string, units []int, card bool, priority int) {
	u.queueText(messaging.CategoryScreen, text, units, card, priority)
}

// queueText renders txt for this user on cat and queues it at priority with
// units and card on the message (nil and false for anything but a game
// menu). The pipeline does not word wrap the screen category (messaging
// shouldWrap), so a menu's lines, and with them its units, reach the pager
// as RenderParts counted them.
func (u *UserRecord) queueText(cat messaging.Category, txt string, units []int, card bool, priority int) {
	rendered := messaging.RenderForRecipient(messaging.RenderInput{
		Category:  cat,
		Text:      txt,
		Channel:   messaging.ChannelAudio,
		LineWidth: u.WrapWidth(),
	})
	if rendered == "" {
		return
	}
	events.AddToQueue(events.Message{
		UserId: u.UserId,
		Text:   rendered + "\n",
		Units:  units,
		Card:   card,
	}, priority)
}
```

In `internal/users/userrecord.menu.go`, `OpenMenu`, replace (124-128)

```go
	if s.ShowLast {
		u.sendTextAt(messaging.CategoryScreen, menu.Render(m, u.WrapWidth()), menuShowLastPriority)
	} else {
		u.SendText(messaging.CategoryScreen, menu.Render(m, u.WrapWidth()))
	}
```

with

```go
	text, units := menu.RenderParts(m, u.WrapWidth())
	priority := 0 // SendText's
	if s.ShowLast {
		priority = menuShowLastPriority
	}
	u.sendMenuText(text, units, isCard(m), priority)
```

In the same function's locked section (116), after `u.activeMenu = &openMenu{m: m, s: s}`, add:

```go
	// A new menu was never cut short: forget a cut one (C87), which a
	// typed leave would otherwise leave behind.
	u.pager.listCut = false
```

Add after `OpenMenu`:

```go
// isCard reports whether m is a card (menu.Menu.IsCard, the one rule: an
// entry for the touch deck's back slot, an offer's or a sale's Accept and
// Leave, C55), so the pager's q skips to its choices (C71).
func isCard(m menu.Menu) bool {
	return m.IsCard()
}
```

In `RouteMenuInput`, replace the `menu.Empty` case as Task 2 left it

```go
	case menu.Empty:
		// Enter answers nothing (owner ruling 2026-11-30: Enter never leaves
		// a talk). Every game menu sets NoEnter (internal/conversation), so
		// this is a stray Enter after the last page: consume it, send nothing.
		return true
```

with

```go
	case menu.Empty:
		// Enter answers nothing (owner ruling 2026-11-30: Enter never leaves
		// a talk). Every game menu sets NoEnter (internal/conversation). One
		// exception: when q cut this menu's own pages short (C42), the next
		// Enter shows it again, once, through the one menu sender, so it
		// pages by option A (C87). Otherwise consume it and send nothing.
		if u.takeListCut() {
			text, units := menu.RenderParts(om.m, u.WrapWidth())
			u.sendMenuText(text, units, isCard(om.m), 0)
		}
		return true
```

In `RouteMenuInput`'s doc comment (as Task 2 wrote it), replace

```go
// (menu.Menu.NoEnter: the talk list and its cards) is consumed and sends
// nothing; the caller redraws the prompt (world.go processInput).
```

with

```go
// (menu.Menu.NoEnter: the talk list and its cards) is consumed and sends
// nothing, unless q cut the menu's pages short, when the menu is shown
// again once (C87); the caller redraws the prompt (world.go processInput).
```

(These are the package's only two menu renders, both through `sendMenuText`; `TestGameMenusAreSentWithTheirUnits` keeps it so. `messaging` stays imported for the refusal lines.)

Replace `internal/users/userrecord.pager.go` whole:

```go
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
	// skip is what q skips to while page list is still ahead (pager.SkipTo:
	// pager.SkipTopics or pager.SkipChoices), "" when the reply holds no menu.
	skip string
	// listCut is set when q dropped the rest of a reply holding a menu (on
	// the menu's own pages, C42), so the next Enter shows the menu again
	// once (takeListCut, RouteMenuInput; C87). A new reply clears it.
	listCut bool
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
// (pager.Size). A reply with a menu reserves the longer "q for topics" or
// "q for choices" stop line, which takes a second row only on a screen
// under 35 columns, so there its page is a row shorter (plan 3f C73). 0
// when paging is off.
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
	trimmed := strings.TrimSpace(line)
	if trimmed == `` {
		page := u.pager.pages[u.pager.next]
		u.pager.next++
		if u.pager.next >= len(u.pager.pages) {
			u.clearPagesLocked()
		}
		return pager.Join(page), true
	}
	if strings.EqualFold(trimmed, `q`) && u.skipToLocked() != `` {
		page := u.pager.pages[u.pager.list]
		u.pager.next = u.pager.list + 1
		if u.pager.next >= len(u.pager.pages) {
			u.clearPagesLocked()
		}
		return pager.Join(page), true
	}
	isQ := strings.EqualFold(trimmed, `q`)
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
	var rest []string
	for _, p := range u.pager.pages[u.pager.next:] {
		rest = append(rest, p...)
	}
	u.clearPagesLocked()
	return pager.Join(rest)
}
```

In `internal/users/wrapwidth.go`, replace `StoreReportedRows` (49-60) with:

```go
// StoreReportedRows stores a web client's reported row count as the
// connection's screen height, clamped to pager.MinScreenRows..pager.MaxSize,
// and written only when it differs (#842). The height is stored as reported:
// a page that follows the screen is this height less the stop line and the
// prompt, so the sideways phone's 9 rows give 7-row pages, where a floor of
// pager.MinSize made every page taller than the screen (plan 3f C44).
// Telnet heights come from NAWS instead; pager.Size reads one under
// pager.MinScreenRows as pager.MinScreenRows.
func StoreReportedRows(id connections.ConnectionId, rows int) int {
	height := min(max(rows, pager.MinScreenRows), pager.MaxSize)
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		if cs.Display.GetScreenHeight() != height {
			cs.Display.ScreenHeight = uint32(height)
		}
	})
	return height
}
```

In `internal/hooks/Message_SendMessages.go`, replace line 39

```go
				user.HoldReply(textOut)
```

with

```go
				// A game menu's units and card flag travel with it
				// (events.Message), so the pager never splits an entry and
				// its stop line names what q skips to (plan 3f option A).
				user.HoldReply(textOut, message.Units, message.Card)
```

- [ ] **Step 8: Switch the live adapters and update every caller of the old signatures**

Switch the step 1 adapters to the new API:

In `internal/pager/pager_test.go`, replace `pagesLive` and its comment with:

```go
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
```

In `internal/users/userrecord_pager_test.go`, replace `holdLive`'s comment and body with:

```go
// holdLive holds a reply of free lines then a menu with its units, as
// Message_SendMessage holds a talk's messages; card marks the menu as a
// card.
func holdLive(u *UserRecord, free, list []string, units []int, card bool) {
	u.HoldReply(strings.Join(free, "\n")+"\n", nil, false)
	u.HoldReply(strings.Join(list, "\n")+"\n", units, card)
}
```

In `internal/usercommands/conversation_pager_mark_test.go` (Task 2's `pageTalk`), replace `user.HoldReply(m.Text)` with `user.HoldReply(m.Text, m.Units, m.Card)`.

Every other caller of the old `Cut`, `Pages`, `StopLine` and `HoldReply` (grep `HoldReply(`, `StopLine(`, `Cut(`, `Pages(` over Go on master `2c6bb45c3`; inside `internal/pager` they have no `pager.` prefix). Each row is one Edit (no `replace_all`, which would also hit the new tests and `cutLines`), except where the row says the string occurs only on the lines named:

| File:line (master) | Today | Now |
|---|---|---|
| `internal/pager/pager_test.go:29` | `{"never below the floor", 6, 80, 80, 0, false, MinSize, true},` | `{"a short screen pages at its own height: no 10-row floor (C44)", 6, 80, 80, 0, false, 4, true},` and add after it `{"the sideways S21: 9 rows less the stop line and the prompt", 9, 59, 59, 0, false, 7, true},`, `{"a height under MinScreenRows counts as MinScreenRows", 2, 80, 80, 0, false, MinScreenRows - 2, true},`, `{"a 4-row, 12-column screen: a 3-row stop line leaves 0 rows, read as 1", 4, 12, 12, 0, false, 1, true},` (the stop line fills 3 rows at 12 columns, as the existing 12-column case pins, so 4 less 3 less the prompt is 0 and `max(n, 1)` decides) |
| `internal/pager/pager_test.go:68` | `pages := Cut(lines, 13, 36)` | `pages := cutLines(t, lines, 13, 36)` |
| `internal/pager/pager_test.go:77` | `pages := Cut([]string{"a", tall, "b"}, 3, 36)` | `pages := cutLines(t, []string{"a", tall, "b"}, 3, 36)` |
| `internal/pager/pager_test.go:85` | `Rows(StopLine(1, 1), 30)` | `Rows(StopLine(1, 1, ""), 30)` |
| `internal/pager/pager_test.go:86` | `Rows(StopLine(10, 10), 30)` | `Rows(StopLine(10, 10, ""), 30)` |
| `internal/pager/pager_test.go:91` | `pages := Pages(lines, 30, 30, 20, 0, false)` | `pages, list := Pages([]Part{{Lines: lines}}, 30, 30, 20, 0, false)` and add the line `require.Equal(t, -1, list)` after it |
| `internal/pager/pager_test.go:96` | `require.Nil(t, Pages(lines, 70, 70, 20, SettingOff, false), "paging off cuts nothing")` | `off, _ := Pages([]Part{{Lines: lines}}, 70, 70, 20, SettingOff, false)` then `require.Nil(t, off, "paging off cuts nothing")` |
| `internal/pager/pager_test.go:122` | `stopRows(StopLine(1, 1), tt.width, tt.wrapWidth)` | `stopRows(StopLine(1, 1, ""), tt.width, tt.wrapWidth)` |
| `internal/pager/pager_test.go:125` | `Rows(StopLine(1, 1), 16)` | `Rows(StopLine(1, 1, ""), 16)` |
| `internal/pager/pager_test.go:135` | `pages := Pages(lines, 80, 20, 16, 0, false)` | `pages, _ := Pages([]Part{{Lines: lines}}, 80, 20, 16, 0, false)` |
| `internal/pager/pager_test.go:147` | `Cut(lines, 2, 80))` | `cutLines(t, lines, 2, 80))` |
| `internal/pager/pager_test.go:148` | `Cut(lines, 5, 80), "an exact fit is one page")` | `cutLines(t, lines, 5, 80), "an exact fit is one page")` |
| `internal/pager/pager_test.go:149` | `Cut(lines, 0, 80), "a size below 1 counts as 1")` | `cutLines(t, lines, 0, 80), "a size below 1 counts as 1")` |
| `internal/pager/pager_test.go:150` | `Cut([]string{"1", "2", "", "3"}, 2, 80),` | `cutLines(t, []string{"1", "2", "", "3"}, 2, 80),` |
| `internal/pager/pager_test.go:152` | `Cut([]string{"", "", "x"}, 2, 80)` | `cutLines(t, []string{"", "", "x"}, 2, 80)` |
| `internal/pager/pager_test.go:153` | `require.Empty(t, Cut([]string{"", ""}, 2, 80), ` | `require.Empty(t, cutLines(t, []string{"", ""}, 2, 80), ` |
| `internal/pager/pager_test.go:154` | `require.Empty(t, Cut(nil, 3, 80))` | `require.Empty(t, cutLines(t, nil, 3, 80))` |
| `internal/pager/pager_test.go:162` | `s := StopLine(1, 3)` | `s := StopLine(1, 3, "")` |
| `internal/pager/pager_test.go:169` | `messaging.WrapPrompt(StopLine(10, 12), 33)` | `messaging.WrapPrompt(StopLine(10, 12, ""), 33)` |
| `internal/pager/pager_test.go:171` | `stopRows(StopLine(10, 12), 33, 33)` | `stopRows(StopLine(10, 12, ""), 33, 33)` |
| `internal/users/userrecord_pager_test.go:27, 35, 71, 84, 90, 114, 134, 182, 192, 204, 242, 258, 267, 283, 294, 304, 325, 348, 357` | `u.HoldReply(l)` | `u.HoldReply(l, nil, false)` (the string `u.HoldReply(l)` occurs only on these 19 lines, so one Edit with `replace_all`) |
| `internal/users/userrecord_pager_test.go:155` | `u.HoldReply(fmt.Sprintf("%-79s\n", fmt.Sprintf("row %d", i)))` | `u.HoldReply(fmt.Sprintf("%-79s\n", fmt.Sprintf("row %d", i)), nil, false)` |
| `internal/users/userrecord_pager_test.go:286` | `u.HoldReply("short\n")` | `u.HoldReply("short\n", nil, false)` |
| `internal/users/userrecord_pager_test.go:306` | `u.HoldReply("\n\n\n")` | `u.HoldReply("\n\n\n", nil, false)` |
| `internal/users/userrecord_pager_test.go:197, 341, 360` | `pager.StopLine(1, 3)` | `pager.StopLine(1, 3, "")` (only on these three lines: one Edit with `replace_all`) |
| `internal/users/userrecord_pager_test.go:215` | `pager.StopLine(2, 3)` | `pager.StopLine(2, 3, "")` |
| `internal/users/prompt_wrap_test.go:80` | `u.HoldReply(l)` | `u.HoldReply(l, nil, false)` |
| `internal/users/prompt_wrap_test.go:87` | `pager.StopLine(1, 3)` | `pager.StopLine(1, 3, "")` |
| `modules/gmcp/gmcp_input_done_test.go:103, 128` | `u.HoldReply(fmt.Sprintf("line %d\n", i))` | `u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)` (only on these two lines: one Edit with `replace_all`) |
| `internal/pager/pager.go:58, 98, 104, 105, 127, 162` | old `Size`, `Pages`, `Cut`, `StopLine` | replaced whole in step 7 |
| `internal/users/userrecord.pager.go:22, 60, 128` | old `HoldReply`, `pager.Pages`, `pager.StopLine` | replaced whole in step 7 |
| `internal/hooks/Message_SendMessages.go:39` | `user.HoldReply(textOut)` | step 7 |

Then let the compiler confirm nothing old is left: `go vet . ./internal/... ./modules/...` builds every test file and reports any call with the old argument count (the old forms no longer exist, so a missed caller cannot compile).

See the help pin fail before the template is changed. Run: `go test ./internal/pager/ -run TestHelp_PaginationShowsEveryStopLine -count=1`
Expected: FAIL: the template does not contain `"Page 1 of 3: Enter, q for topics"`. Record it.

The plan's later tasks call the new signatures too: Task 3 (`userrecord.answers_test.go` `longReply`, its `pager.StopLine(s2.Page, s2.Of)` and its `EndReply`/`RoutePagerInput` edits), Task 4, Task 5 (`pager.StopLine(v.Page, v.Of)` in `choiceTop`), Task 6 and Task 7 write `HoldReply(l)` and two-argument `StopLine`: their drafts use `HoldReply(l, nil, false)` and `StopLine(page, of, skipTo)`, and Task 3 builds on this task's `pagerState` (with `list` and `skip`), `clearPagesLocked` and `skipToLocked`.

- [ ] **Step 9: Player copy and `internal/pager/context.md`**

In `_datafiles/world/dogmud/templates/help/pagination.template`, after the `::rows` block's closing `::` (line 13), insert a blank line and this paragraph (each quoted stop line stays on one source line, since `TestHelp_PaginationShowsEveryStopLine` reads the file as written):

```

In a conversation, the last line can say "Page 1 of 3: Enter, q for topics".
There, q skips the rest of the answer and shows the list of things you can
say. After a quest or a sale is offered, the last line can say
"Page 1 of 3: Enter, q for choices", and q skips ahead to Accept and Leave.
```

(Plain words, no dash, every line under 80 columns; one paragraph at column 0 like the file's first, so `TestHelpFilesStateTheirLayout` holds.)

In `_datafiles/world/dogmud/templates/help/set.template`, the `set pagesize` row still says only "q stops". Replace lines 69-70

```
                                  shows more, <ansi fg="command">q</ansi> stops, any other command runs.
                                  See <ansi fg="command">help pagination</ansi>.
```

with

```
                                  shows more, <ansi fg="command">q</ansi> stops (in a talk, <ansi fg="command">q</ansi> skips ahead
                                  to your choices), any other command runs.
                                  See <ansi fg="command">help pagination</ansi>.
```

(Each continuation starts at the row's text column, 34, and stays under 80 visible columns: "shows more, q stops (in a talk, q skips ahead" is 44.)

`set pagesize` with no argument reports `PageRows()`, which following the screen can now be under 10 (7 sideways on the S21, as low as 1), while a number typed after `set pagesize` must be 10 to 200 (`usercommands/set.go:599`). In `pagination.template`, replace lines 22-23

```
  <ansi fg="command">set pagesize 30</ansi>    Stop every 30 lines. Any number from
                     10 to 200 works.
```

with

```
  <ansi fg="command">set pagesize 30</ansi>    Stop every 30 lines. Any number from
                     10 to 200 works. On a short screen,
                     auto can make pages under 10 lines.
```

(The continuation starts at the row's text column, 21, as line 23 does today.)

In `_datafiles/world/dogmud/templates/help/talk.template`, after the "Choosing from the list" paragraph Task 2 rewrote (the one ending "the game carries out that command."), insert a blank line and:

```
  When an answer is long, it stops at the end of each screen. Press Enter
  to see more, or type q to skip ahead to the list. Once the list is on
  your screen, q skips the rest of the list instead. When nothing is
  waiting, q opens your quest log and ends the conversation. If q cut a
  long list short, press Enter once to see the whole list again.
```

(Two-space indent like the paragraphs around it, no run of two spaces, every line under 80 columns. `q` is the alias of `quests`, `keywords.yaml:347`.)

Append to `internal/dialogue/help_handin_copy_test.go`:

```go
// Plan 3f option A: `help talk` says what q does at each point (skip ahead
// to the list, then skip the rest of it, and with nothing waiting the
// quests alias) and that Enter brings back a list q cut short (C87).
func TestHelp_TalkSaysWhenQSkips(t *testing.T) {
	talk := strings.Join(helpParagraphs(t, "talk"), "\n")
	require.Contains(t, talk, "Once the list is on your screen, q skips the rest of the list instead.")
	require.Contains(t, talk, "When nothing is waiting, q opens your quest log")
	require.Contains(t, talk, "press Enter once to see the whole list again")
}
```

Run it before inserting the paragraph: `go test ./internal/dialogue/ -run TestHelp_TalkSaysWhenQSkips -count=1`. Expected: FAIL (`does not contain "Once the list is on your screen, q skips the rest of the list instead."`). Then insert the paragraph.

`internal/pager/context.md` is not in Task 10's list, so it is updated here. Replace lines 19-49 (from the `Size` bullet through the `StopLine` bullet) with:

```markdown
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
  page taller than the screen. `Size` measures the "q to stop" line; a
  reply with a list reserves its longer line (`Pages`), a row more under 35
  columns (C73).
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
  ("topics") (C71).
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
  included).
- `Join(page) string`: the text to send for a page, ending with a colour
  reset so a colour left open does not reach the stop line.
- `StopLine(page, of int, skipTo string) string`: the prompt while pages
  wait, "Page 1 of 3: Enter, q to stop " with `skipTo` "" (32 columns at
  page 10 of 12, one row down to a 33-column phone), or, while the page
  showing a reply's list's first entry is still ahead, "Page 1 of 3: Enter, q for topics "
  or "... q for choices " (35 and 36, one row on the S21's 38): q then
  skips to that page (`users.RoutePagerInput`, C71). One trailing space,
  where the cursor sits. No line break of its own, so clients treat it as a
  prompt; `users.CommandPromptBody` word wraps it like any prompt.
```

Hand these to Task 10 (it already edits each file; add to its Step 1 list): `internal/menu/context.md` "Data model": `Menu.NoEnter` (Task 1); "Render": `RenderParts(m, width) (string, []int)` and its units (C46; a card's two units, C98), `Render` is its text; `Menu.IsCard()` (an entry with `Back`); the footer paragraph (76-79): "Type a number." on a `NoEnter` menu; "Resolve" (94-96): `Empty` also for Enter on a `NoEnter` menu. `internal/users/context.md` "### Pager (#842, `userrecord.pager.go`)" (605-609): `HoldReply(text, units, card)`, the reply's parts (`replyParts`: free text joined as before, each menu its own part, a broken one logged and paged as free text), `pagerState.list`, `.skip` and `.listCut`, `skipToLocked`, `takeListCut`, q's skip to the page showing the list's first entry (C86) with its "q for topics" or "q for choices" stop line, C42 and C87 (Enter after a cut shows the list again once, through `RouteMenuInput`'s `menu.Empty` case and `isCard`), and `PageRows` measuring the plain stop line (C73); the `RouteMenuInput` bullet (778-784): Enter on a `NoEnter` menu is consumed and silent; `StoreReportedRows` (719-720): clamped to `pager.MinScreenRows`..`pager.MaxSize`; `sendMenuText`, the one sender for every game menu render in users (OpenMenu and the C87 re-show), and how it sets `Card`. `internal/events/context.md`: `Message.Units` and `Message.Card` beside `Reply` (299-305). `internal/conversation/context.md`: both cards set `NoEnter` (C40).

- [ ] **Step 10: Run everything this touches**

Run: `go test ./internal/menu/ ./internal/pager/ ./internal/events/ ./internal/users/ ./internal/hooks/ ./internal/usercommands/ ./internal/conversation/ ./modules/gmcp/ -count=1`
Expected: `ok` eight times. Every free-text pager test passes unchanged in meaning (`cutLines` is the old `Cut`); the live-run tests of step 1 and the help pin of step 8 now pass.
Run: `go test ./internal/guards/ -run TestHelp -count=1` and `go test ./internal/dialogue/ -run TestHelp -count=1`
Expected: `ok` twice (the help layout and width guards for the three templates; the talk copy pins, Task 2's included).

- [ ] **Step 11: Sabotage**

(a) In `Cut` change `if !p.IsList() {` to `if true {`. Run step 10: `TestPages_TokeUprightNeverSplitsAnEntry` and `TestPages_DelksListIsNeverSplit` FAIL at `a list entry is split`; `TestPages_TokeSidewaysFitsTheNineRowScreen` FAILS (the pages differ); the list tests that check `list` (`TestCut_ListIsWhereTheLastListStarts`, the live tests' `list`) get -1; `TestPager_AMenusUnitsReachThePager` and the Garve and offer tests FAIL. Restore.
(b) In `Cut` delete the `if c.rows > 0 && c.rows+rowsOf(p.Lines, width) > c.size { c.flush() }` block (a list then starts on the answer's last page). Run step 10: `TestPages_TokeSidewaysFitsTheNineRowScreen` (the list's first lines land on page 2), `TestPages_DelksListIsNeverSplit` and `TestCut_AListThatDoesNotFitTheRowsLeftStartsItsOwnPage` FAIL. Restore.
(c) In `Cut` delete the `c.flush()` before a unit taller than a page. Run step 10: `TestCut_AUnitTallerThanAPageIsCutByRows` FAILS (`{"H", "1", "d1"}`, not `{"H"}`). Restore.
(d) In `sizeFor`'s default case change `max(n, 1)` to `max(n, MinSize)`. Run step 10: `TestPages_TokeSidewaysFitsTheNineRowScreen`, `TestSize` and `TestStoreReportedRows_TheSidewaysPhonePagesAtItsOwnHeight` FAIL. Restore.
(e) In `StoreReportedRows` change `pager.MinScreenRows` to `pager.MinSize`. Run step 10: `TestStoreReportedRows_...` and `TestClientDisplay_StoresRowsClamped` FAIL. Restore.
(f) In `RoutePagerInput` delete the `if strings.EqualFold(trimmed, `q`) && u.skipToLocked() != `` { ... }` block. Run step 10: both Garve tests and the offer test FAIL (`q shows page 3`). Restore.
(g) In `skipToLocked` change `u.pager.list < u.pager.next` to `u.pager.list < 0` (a list page counts as ahead even once shown). Run step 10: `TestRoutePagerInput_QOnTheListsOwnPagesDropsTheRest` FAILS (the stop line says "q for topics" on the list's own page), and so does `TestRoutePagerInput_QSkipsThenQOnTheListCutsIt` (`on the list's own page q stops`). Restore.
(h) In `skipToLocked` change `<` to `<=`. Run step 10: `TestPager_GarvesAnswerQFromPageTwo` FAILS (the stop line on page 2 says "q to stop"). Restore.
(i) In `SkipTo` delete the `if p.Card { skip = SkipChoices }` block. Run step 10: `TestSkipTo`, `TestPager_ACardsFlagReachesThePager` and `TestPager_TokesOfferSidewaysQSkipsToTheChoices` FAIL. Restore.
(j) In `Message_SendMessage` pass `nil, false` for units and card. Run step 10: `TestPager_AMenusUnitsReachThePager` and `TestPager_ACardsFlagReachesThePager` FAIL. Restore.
(k) In `OpenMenu`'s `u.sendMenuText(text, units, isCard(m), priority)`, first pass `nil` for the units, then (restored) pass `false` for the card flag. Run step 10 each time: the first fails `TestOpenMenu_SendsTheMenusUnits` and `TestTalk_TheListCarriesItsUnits`; the second fails `TestOpenMenu_SendsTheMenusUnits` (`The Wolf Hunt`). Restore.
(l) In `Part.IsList` replace the body with `return p.Units != nil`. Run step 10: `TestPart_IsList`, `TestCut_UnitsThatDoNotAddUpAreFreeText` (a line is lost) and `TestEndReply_AMenuWhoseUnitsDoNotAddUpPagesAsFreeText` FAIL. Restore.
(m) In `menuUnits` delete `units[len(units)-1] += total - prev`. Run step 10: `TestRenderParts_UnitsCoverEveryLine` and `TestRenderParts_HeadingWithTheFirstEntryFooterWithTheLast` FAIL. Restore.
(n) In `Pages` pass `""` in place of `skip` to both `StopLine` calls. Run step 10: `TestPages_ReservesTheSkipStopLineWhenTheReplyHasAList` FAILS (14 lines, not 13). Restore.
(o) The old rule, C86's predecessor: in `Cut` delete both `c.list = len(c.pages)` lines inside the `if k == first` checks and set `c.list = len(c.pages)` once just before the `for k, n := range p.Units` loop, after the flush (the page the list starts on). Run step 10: `TestCut_TheSkipLandsOnTheFirstEntry` FAILS (1, not 2) and `TestPager_TokesOfferSidewaysQSkipsToTheChoices` FAILS (q shows the card's heading, not Accept). Restore.
(p) In `RoutePagerInput` change `u.pager.listCut = isQ && hadList` to `u.pager.listCut = false`. Run step 10: `TestRouteMenuInput_EnterAfterQCutTheListShowsItOnce` FAILS (`the list again`: nothing sent). Restore.
(q) In `takeListCut` delete `u.pager.listCut = false`. Run step 10: `TestRouteMenuInput_EnterAfterQCutTheListShowsItOnce` FAILS (`only once`). Restore.
(r) In `RouteMenuInput`'s `menu.Empty` case replace `if u.takeListCut() {` with `if u.takeListCut() || true {`. Run step 10: `TestRouteMenuInput_EnterAfterAFullyShownListIsSilent` FAILS, and Task 2's `TestTalk_EnterOnTheListDoesNothing` and `TestTalk_AFullyShownTalkStaysOpen` FAIL. Restore.
(s) In `StopLine` change `"Page %d of %d: Enter, q for %s "` to `"Page %d of %d: Enter, q %s "`. Run step 10: `TestStopLine_SkipWords` FAILS, and so do the Garve, offer and hook tests. Restore.
(t) In `OpenMenu` add the line `_ = menu.Render(m, u.WrapWidth())` before `text, units := menu.RenderParts(...)`. Run step 10: `TestGameMenusAreSentWithTheirUnits` FAILS (`userrecord.menu.go`). Restore.
(u) In `sizeFor`'s default case change `return min(max(n, 1), MaxSize), true` to `return min(n, MaxSize), true`. Run step 10: `TestSize` FAILS (`a 4-row, 12-column screen ... read as 1`: 0). Restore.
(v) C98's predecessor: in `RenderParts` delete the `if m.IsCard() && len(ends) > 0 { ... }` block, so a card takes C46's units. Run step 10: `TestRenderParts_ACardKeepsItsChoicesTogether` FAILS (`[6 3]`), and `TestPager_ACardsChoicesStayTogetherSideways` FAILS (q shows Leave without Accept). Restore.
(w) In `Cut` delete the `if p.Card { first = len(p.Units) - 1 }` block. Run step 10: `TestCut_TheSkipLandsOnTheFirstEntry` (the card case: 1, not 2) and `TestPager_TokesOfferSidewaysQSkipsToTheChoices` (q shows the card's heading) FAIL. Restore.
(x) In `OpenMenu` delete `u.pager.listCut = false`. Run step 10: `TestOpenMenu_ForgetsACutList` FAILS (the new list was sent again). Restore and re-run: `ok`.
(y) In `Cut`'s row-by-row loop change `(p.Card && i == 0)` to `(p.Card && i == len(u)-1)` (the unit's last row, the old rule). Run step 10: `TestCut_TheSkipLandsOnTheFirstEntry`'s short-screen case FAILS (4, not 3: q would land on the footer alone). Restore and re-run: `ok`.

- [ ] **Step 12: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/menu/ ./internal/pager/ ./internal/events/ ./internal/users/ ./internal/hooks/ ./internal/usercommands/ ./internal/conversation/ ./modules/gmcp/ -count=1` (`ok` ten times).

```bash
git add internal/menu/menu.go internal/menu/menu_test.go internal/events/eventtypes.go internal/pager/pager.go internal/pager/pager_test.go internal/pager/context.md internal/users/userrecord.go internal/users/userrecord.menu.go internal/users/userrecord.pager.go internal/users/wrapwidth.go internal/users/userrecord_pager_test.go internal/users/prompt_wrap_test.go internal/hooks/Message_SendMessages.go internal/hooks/pager_reply_test.go internal/usercommands/conversation_pager_mark_test.go modules/gmcp/gmcp_input_done_test.go modules/gmcp/gmcp_client_display_rows_test.go _datafiles/world/dogmud/templates/help/pagination.template _datafiles/world/dogmud/templates/help/set.template _datafiles/world/dogmud/templates/help/talk.template internal/dialogue/help_handin_copy_test.go
git commit -F - <<'EOF'
feat(pager): a talk's list is never split, q skips to it, pages fit the screen (#779 option A)

The live run on the S21 found a talk's reply cut purely by rows:
Toke's first page ended inside entry 1, Delk's footer stood alone on
page 2, q in Garve's long answer dropped the topics with the rest, and
the sideways 9-row screen got 10-row pages that scrolled their tops off.

menu.RenderParts counts a menu's keep-together units (heading and body
with the first entry, the footer with the last; a card's Accept and
Leave always together). OpenMenu sends them
with the text (events.Message.Units, and Card for an offer or sale
card) through one sender, and the hook hands them to HoldReply. The
pager has one cutter over parts: a list sits under the answer when it
fits the rows left, else starts its own page; a list taller than a page
breaks only between entries; free text is cut as before. While the
list's page is still ahead the stop line reads "q for topics", or "q
for choices" on a card, and q shows the page with the first entry. On
a list's own pages q drops the rest as before, and the next Enter
shows the list again once. A menu whose units do not add up is paged
as free text and logged.

A page that follows the screen is the height less the stop line and
the prompt, with no 10-row floor; reported rows are clamped to 4. set
pagesize keeps its 10 to 200 range. help pagination, help set and
help talk name the new stops and when q skips.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 3: `internal/users`: answer owners and the page stop (C6, C14, ruling 4)

**Files:**
- Create: `internal/users/userrecord.answers.go`, `internal/users/userrecord.answers_test.go`
- Modify: `internal/users/userrecord.pager.go` as Task 2A rewrote it: `pagerState`, `EndReply`, `RoutePagerInput`, `FlushPagesInCombat` (find each by name; every anchor below is a line of Task 2A's code)

This task builds on Task 2A's code and never redefines it: `HoldReply(text string, units []int, card bool)`, `pagerState{held []heldText; pages; next; list; skip; listCut}`, `(*UserRecord).clearPagesLocked()` (pages, next, list and skip to `nil, 0, -1, ""`, and `listCut` to false), `takeListCut()` (C87), `(*UserRecord).skipToLocked() string` (`pager.SkipTopics` or `pager.SkipChoices` while the page the reply's list starts on is still ahead, `""` otherwise; the caller holds `sessionMu`; decision C71), `pager.StopLine(page, of int, skipTo string)`, `pagerStopLine` passing `skipToLocked()`, and `RoutePagerInput`'s `q` branch that shows page `list` while `skipToLocked() != ""`.

- [ ] **Step 1: Write the failing tests**

Create `internal/users/userrecord.answers_test.go`:

```go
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

// deckCardMenu is the card plan 3f's conversation.cardMenu builds (Task 2):
// NoEnter, Leave marked as the back slot with the deck word Topics, and the
// hidden farewell.
func deckCardMenu() menu.Menu {
	card := menu.Confirm("The Wolf Hunt", "Accept", "Leave")
	card.NoEnter = true
	card.Entries[1].Back, card.Entries[1].DeckLabel = true, "Topics"
	return withFarewell(card)
}

// withFarewell adds the card's hidden farewell entry to m.
func withFarewell(m menu.Menu) menu.Menu {
	m.Entries = append(append([]menu.Entry{}, m.Entries...), menu.Entry{Id: "farewell", Hidden: true, DeckLabel: "Leave"})
	return m
}

// Nothing open: no owner, no choices.
func TestAnswerOwner_NoneWhenNothingWaits(t *testing.T) {
	u := answersUser(t)
	require.Nil(t, u.AnswerOwner())
	require.Equal(t, ChoiceNone, u.AnswerKind())
	require.Equal(t, ChoiceView{}, u.ChoiceView())
}

// C6: the open game menu owns; its choices are its numbered entries in
// number order (Leave last, empty Id), then its hidden entries; a re-shown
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
		{Number: 2, Line: "2", Id: "no", Label: "Leave", DeckLabel: "Topics", Back: true},
		{Line: "farewell", Id: "farewell", DeckLabel: "Leave", Hidden: true},
	}, u.ChoiceView().Choices)
}

// C7: each choice's Line is what typing would send, so through menu.Resolve
// it picks the entry the choice shows, and the Leave choice leaves; for a
// talk list, a card with its hidden entry, and a builder menu whose Leave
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

// C71: before a card the stop offers Choices, the same q, and the text's
// stop line names the choices.
func TestPageStop_BeforeACardOffersChoices(t *testing.T) {
	u := answersUser(t)
	cardReply(u)
	require.Equal(t, &PageStop{Page: 1, Of: 3, SkipTo: pager.SkipChoices}, u.PageStopView())
	require.Equal(t, pager.StopLine(1, 3, pager.SkipChoices), u.pagerStopLine())
	require.Equal(t, []Choice{{Id: "next", Label: "Next"}, {Id: "choices", Line: "q", Label: "Choices"}}, u.ChoiceView().Choices)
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
```

(`menuUser`, `testMenu`: `userrecord_menu_test.go:15-38`; `numbered`, `inCombat`, `openQuestion`: `userrecord_pager_test.go:164-170, 248-252, 316-320` on master. `menuUser` is on connection 0, as `pagerUser` (`userrecord_pager_test.go:172-177`), so `PageSize = 10` gives 10-row pages. `inCombat` sets no cleanup; each test here makes its own user, so nothing leaks. `topicsReply`'s list is four lines in units adding to four and `cardReply`'s eight lines in units adding to eight, so Task 2A's `EndReply` pages each as a list, not as free text (C45). `ownPagesReply` holds the list alone, as Task 2A's own C42 test `TestRoutePagerInput_QOnTheListsOwnPagesDropsTheRest` does: with an answer above it, a list taller than a page starts its own page (Task 2A's `Cut` flushes when `c.rows > 0 && c.rows+rowsOf(p.Lines, width) > c.size`), and the first stop would be `{Page: 1, Of: 3, SkipTo: pager.SkipTopics}`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/users/ -run 'TestAnswerOwner_|TestChoiceView_|TestPageStop_' -count=1`
Expected: FAIL to compile: `undefined: ChoiceNone` (and `ChoiceView`, `PageStop`, `AnswerOwner`).

- [ ] **Step 3: Give the pager a stop per page in `internal/users/userrecord.pager.go`**

Add the field to `pagerState` (Task 2A's struct, after `list`):

```go
	stop *PageStop // the stop line now showing; a new one per page shown (plan 3f, C6)
```

Add after `pagerState`:

```go
// pagerStopWord is the typed line that drops the waiting pages, or, while a
// talk's list or card lies on a later page, skips to it (Task 2A); the
// deck's Stop, Topics and Choices send it (plan 3f, C14, C71).
const pagerStopWord = `q`

// restopLocked gives the page now showing a new stop (plan 3f, C6): one
// PageStop per page shown, so a touch press bound to an earlier page's stop
// is refused (world.processInput) and a double tap of Next pages once. Its
// SkipTo is skipToLocked as the page is shown: the deck offers Topics or
// Choices in place of Stop (ruling 4, C71). nil when no pages wait. The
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
```

Then three one-line insertions, each anchored on a line of Task 2A's code and placed so it runs only when the call changes the pages. Go runs deferred calls last in first out, so each runs before the `defer u.sessionMu.Unlock()` registered above it, with the lock still held:

1. `EndReply`: directly after `u.clearPagesLocked()` (the call that follows the `if text == `` { return `` }` early return), insert `defer u.restopLocked()`. Every return after it (paging off, in a fight, a question open, one page, or page 1 of many) then leaves the stop matching the pages; a reply that held nothing returns before it and keeps the stop.
2. `RoutePagerInput`: directly after `if len(u.pager.pages) == 0 { return ``, false }`, insert `defer u.restopLocked()`. All three paths after it change the pages: Enter (`u.pager.next++`, then `clearPagesLocked` on the last page), the `q` jump (`u.pager.next = u.pager.list + 1`, then `clearPagesLocked` when that page was the last) and the drop (`clearPagesLocked`, then `listCut` set when q cut a menu, C87), so each gets its new stop or none. In the same function replace the two `` `q` `` literals, in the jump's condition `strings.EqualFold(trimmed, `q`) && u.skipToLocked() != ``` and in `isQ := strings.EqualFold(trimmed, `q`)`, with `pagerStopWord`, so the pager and the deck's Stop, Topics and Choices name the word in one place.
3. `FlushPagesInCombat`: directly after its `if len(u.pager.pages) == 0 { return `` }`, insert `defer u.restopLocked()`.

Why defers, not calls inside `clearPagesLocked` and each advance: a clear alone would miss the two page advances (Enter and the `q` jump), so the stop would need four call sites inside Task 2A's branches, and a branch added later could skip one. One defer per function covers every path after its "nothing waits" return.

Check (expected output stated in full):
- `grep -n "restopLocked()" internal/users/userrecord.pager.go` prints exactly four lines: `func (u *UserRecord) restopLocked() {` and the three `defer u.restopLocked()` lines. (Its doc comment's lines name it without the parentheses, so this pattern leaves them out; a bare `grep -n restopLocked` would print those doc lines too.)
- `grep -n "\`q\`" internal/users/userrecord.pager.go` prints exactly one line, the const `pagerStopWord = `q``.
- `grep -n "u\.pager\.stop =" internal/users/*.go` prints exactly two lines, both in `restopLocked` (`= nil` and `= &PageStop{...}`): the stop has no other writer. (A grep for `u.pager.(pages|next|list).*=` is not a writer check: it also matches the `len(u.pager.pages) == 0` reads and the `u.pager.next >= len(...)` comparisons.)
- On master, grep `pager\.\(pages\|next\|held\)` over `internal/`, `modules/` and the root finds the pager state only in `userrecord.pager.go`, so no other file needs a stop.

- [ ] **Step 4: Create `internal/users/userrecord.answers.go`**

```go
package users

import (
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/prompt"
)

// What the player's next typed line would answer, for the touch deck's
// choice states (touch arc spec 3 sections 5, 6 and 8; plan 3f decisions C1
// and C6): a prompt question, a page stop, or the open game menu. Every
// choice a press can send is bound to one owner object, and
// world.processInput refuses a press whose owner is no longer AnswerOwner,
// so a late tap never answers a later question or pages a later reply.

// ChoiceKind says what the player's next typed line would answer.
type ChoiceKind int

const (
	// ChoiceNone: nothing waits for an answer.
	ChoiceNone ChoiceKind = iota
	// ChoicePromptMenu: a prompt question with a menu (AskMenu, AskConfirm).
	ChoicePromptMenu
	// ChoicePromptText: a free-text prompt question (Ask).
	ChoicePromptText
	// ChoicePages: a long reply's pages wait at a stop line.
	ChoicePages
	// ChoiceDialogue: a game menu is open (the talk list or a card).
	ChoiceDialogue
)

// PageStop is one stop line the pager shows: Page is the page just shown
// (from 1) of Of. SkipTo is what the pager's q skips to while the page a
// talk's list starts on is still ahead: pager.SkipTopics for a topic list,
// pager.SkipChoices for a card, "" when nothing lies ahead (q drops the
// rest); the deck offers Topics, Choices or Stop to match (owner ruling 4,
// decision C71; the pager's skipToLocked as the page was shown). A new
// PageStop is made for every page shown, so a touch press bound to one stop
// never pages a later page or a later reply (section 8; decision C6).
type PageStop struct {
	Page   int
	Of     int
	SkipTo string
}

// Choice is one answer the deck can offer. Line is exactly what typing
// would send for it (plan 3f decision C7): a visible entry's number, a
// hidden entry's Id, "" for the next page, the pager's stop word for Stop,
// Topics and Choices. The existing routers (menu.Resolve,
// prompt.Question.Answer, RoutePagerInput) then decide a press as they
// decide typing.
type Choice struct {
	Number    int    // the number the text shows; 0 for a hidden entry or a page choice
	Line      string // what typing would send
	Id        string // the entry's Id; "" for a menu's Leave entry
	Label     string // the entry's words in the text
	DeckLabel string // the deck's word when it differs from Label (menu.Entry.DeckLabel)
	Marker    string // one of the menu.Marker constants, or ""
	Dim       bool   // drawn dim (heard info); still answers
	Back      bool   // drawn in the deck's back slot (a card's Topics)
	Leave     bool   // the menu's Leave entry, numbered last (menu.Menu.Leave)
	Hidden    bool   // not in the text (a card's farewell: the deck's Leave)
}

// ChoiceView is what the player's next typed line would answer, for the
// deck to draw: the kind, the owner a press is bound to (AnswerOwner), the
// choices in the deck's order, and for pages which page of how many. It is
// a copy: changing it changes nothing.
type ChoiceView struct {
	Kind ChoiceKind
	// Owner is AnswerOwner: the question's *menu.Menu, the free-text
	// *prompt.Question, the *PageStop, or the open game menu. nil when Kind
	// is ChoiceNone.
	Owner any
	// Choices are a menu's numbered entries in number order (its Leave
	// entry last), then its hidden entries; a page stop's Next, then Topics
	// or Choices while a talk's list or card lies ahead (PageStop.SkipTo),
	// else Stop; none for a free-text question.
	Choices []Choice
	Page    int // the page just shown (from 1), for ChoicePages
	Of      int // the pages in the reply, for ChoicePages
}

// answerSource reads what the next typed line would answer, in
// world.processInput's routing order: a prompt question first (while one is
// open the pager consumes nothing, RoutePagerInput), then a page stop, then
// the open game menu. The question is GetNextQuestion's, the one
// RoutePromptInput answers (E21: the last question whenever any is
// pending), so a press answers exactly what typing the same line would.
func (u *UserRecord) answerSource() (kind ChoiceKind, q *prompt.Question, stop *PageStop, om *openMenu) {
	u.sessionMu.Lock()
	p, open, waiting := u.activePrompt, u.activeMenu, u.pager.stop
	u.sessionMu.Unlock()
	if p != nil {
		if next := p.GetNextQuestion(); next != nil {
			if next.Menu != nil {
				return ChoicePromptMenu, next, nil, nil
			}
			return ChoicePromptText, next, nil, nil
		}
	}
	if waiting != nil {
		return ChoicePages, nil, waiting, nil
	}
	if open != nil {
		return ChoiceDialogue, nil, nil, open
	}
	return ChoiceNone, nil, nil, nil
}

// AnswerOwner is the object a touch choice press must be bound to now (plan
// 3f decision C6): the current question's menu for a menu question (P29:
// AskMenu makes a new one on every handler run), the question itself for
// free text, the page stop showing, or the open game menu (a new object on
// every OpenMenu, so a re-shown talk list is a new owner). nil when nothing
// waits for an answer. Compare owners by identity (==).
func (u *UserRecord) AnswerOwner() any {
	kind, q, stop, om := u.answerSource()
	switch kind {
	case ChoicePromptMenu:
		return q.Menu
	case ChoicePromptText:
		return q
	case ChoicePages:
		return stop
	case ChoiceDialogue:
		return om
	}
	return nil
}

// AnswerKind is the kind of answer the next typed line would give, without
// building the choices: cheap enough for the per-round deck build.
func (u *UserRecord) AnswerKind() ChoiceKind {
	kind, _, _, _ := u.answerSource()
	return kind
}

// PageStopView is the page stop now waiting for the player, or nil: none
// waits, or a prompt question is open, which takes the typed line instead
// (RoutePagerInput). Its SkipTo says whether the deck offers Topics,
// Choices or Stop.
func (u *UserRecord) PageStopView() *PageStop {
	if u.questionOpen() {
		return nil
	}
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	return u.pager.stop
}

// ChoiceView is what the player's next typed line would answer, with its
// owner and choices (see ChoiceView the type).
func (u *UserRecord) ChoiceView() ChoiceView {
	kind, q, stop, om := u.answerSource()
	switch kind {
	case ChoicePromptMenu:
		return ChoiceView{Kind: kind, Owner: q.Menu, Choices: menuChoices(*q.Menu)}
	case ChoicePromptText:
		return ChoiceView{Kind: kind, Owner: q}
	case ChoicePages:
		return ChoiceView{Kind: kind, Owner: stop, Choices: pageChoices(stop.SkipTo), Page: stop.Page, Of: stop.Of}
	case ChoiceDialogue:
		return ChoiceView{Kind: kind, Owner: om, Choices: menuChoices(om.m)}
	}
	return ChoiceView{}
}

// menuChoices is m's choices: its numbered entries in number order (the
// Leave entry last, menu.Menu.Numbered), each answered by its number, then
// its hidden entries, each answered by its Id.
func menuChoices(m menu.Menu) []Choice {
	numbered := m.Numbered()
	hidden := m.HiddenEntries()
	out := make([]Choice, 0, len(numbered)+len(hidden))
	for i, e := range numbered {
		n := i + 1
		out = append(out, Choice{
			Number: n, Line: strconv.Itoa(n), Id: e.Id, Label: e.Label, DeckLabel: e.DeckLabel,
			Marker: e.Marker, Dim: e.Dim, Back: e.Back, Leave: m.Leave != `` && n == len(numbered),
		})
	}
	for _, e := range hidden {
		out = append(out, Choice{
			Line: e.Id, Id: e.Id, Label: e.Label, DeckLabel: e.DeckLabel,
			Marker: e.Marker, Dim: e.Dim, Back: e.Back, Hidden: true,
		})
	}
	return out
}

// pageChoices is a page stop's two choices, RoutePagerInput's two consumed
// lines (plan 3f decisions C14, C71): Next (Enter shows the next page),
// then the pager's stop word, which is Topics while a topic list lies ahead
// and Choices while a card does (it skips there, owner ruling 4), and Stop
// otherwise (it drops the rest).
func pageChoices(skipTo string) []Choice {
	second := Choice{Id: `stop`, Line: pagerStopWord, Label: `Stop`}
	switch skipTo {
	case pager.SkipTopics:
		second = Choice{Id: `topics`, Line: pagerStopWord, Label: `Topics`}
	case pager.SkipChoices:
		second = Choice{Id: `choices`, Line: pagerStopWord, Label: `Choices`}
	}
	return []Choice{{Id: `next`, Line: ``, Label: `Next`}, second}
}
```

- [ ] **Step 5: Run the package**

Run: `go test ./internal/users/ -count=1`
Expected: `ok` (the pager's existing tests, as Task 2A left them, pass unchanged: the stop is extra state, the routing is the same).

- [ ] **Step 6: Sabotage**

(a) In `EndReply` delete `defer u.restopLocked()`. Run step 5: `TestPageStop_ANewOwnerForEveryPageShown` FAILS (`ChoiceNone`, not `ChoicePages`). Restore.
(b) In `EndReply` move `defer u.restopLocked()` above the `if text == `` {` early return. Run step 5: `TestPageStop_ANewOwnerForEveryPageShown` FAILS (`a reply that held nothing keeps the stop`). Restore.
(b2) In `RoutePagerInput` delete `defer u.restopLocked()`. Run step 5: `TestPageStop_ANewOwnerForEveryPageShown` FAILS (page 1's stop is still there after Next) and `TestPageStop_BeforeTheTopicsOffersTopics` FAILS. Restore.
(b3) In `FlushPagesInCombat` delete `defer u.restopLocked()`. Run step 5: `TestPageStop_GoneAfterTheLastPageAndAFlush` FAILS at its last assertion. Restore.
(c) In `restopLocked` insert, before the last line, `if u.pager.stop != nil { u.pager.stop.Page = u.pager.next; return }`. Run step 5: `TestPageStop_ANewOwnerForEveryPageShown` FAILS (`a new stop for page 2`). Restore.
(d) In `restopLocked` replace `SkipTo: u.skipToLocked()` with `SkipTo: ""`. Run step 5: `TestPageStop_BeforeTheTopicsOffersTopics` and `TestPageStop_BeforeACardOffersChoices` FAIL at their first assertions, and `TestPageStop_InsideTheListsOwnPagesOffersStop` at "the answer's page; the list starts page 2". Restore.
(e) In `pageChoices` delete the `case pager.SkipChoices:` arm (two lines). Run step 5: `TestPageStop_BeforeACardOffersChoices` FAILS (Stop, not Choices). Restore.
(f) In `answerSource` move the `if open != nil` block above `if waiting != nil`. Run step 5: `TestAnswerOwner_FollowsProcessInputsOrder` FAILS (`the pager reads a typed line before the menu`). Restore.
(g) In `menuChoices` change the hidden entry's `Line: e.Id` to `Line: ```. Run step 5: `TestChoiceView_EachLineResolvesToItsEntry/card` FAILS (a blank line on the NoEnter card resolves to `Empty`, not `farewell`). Restore and re-run: `ok`.

- [ ] **Step 7: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/users/ -count=1` (`ok` three times).

```bash
git add internal/users/userrecord.answers.go internal/users/userrecord.answers_test.go internal/users/userrecord.pager.go
git commit -F - <<'EOF'
feat(users): answer owners and the page stop (#779 section 8, #976)

ChoiceView reads what the player's next typed line would answer (a
prompt question, a page stop, or the open game menu, in processInput's
order) with the object a touch press must be bound to and the lines
typing would send. The pager makes a new stop for every page shown, so
a second tap of the same Next never pages twice. While a talk's list or
card lies on a later page the stop offers Topics or Choices, the pager's
q that skips to it; otherwise Stop.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 4: The input path: `events.Input.Owner`, `CommandAnswer`, `processInput`'s owner check (C7, C8)

**Files:**
- Modify: `internal/events/eventtypes.go` (`Input` 172-182), `internal/events/buttons.go` (new `ButtonStale`)
- Modify: `internal/users/userrecord.go` (`CommandFlagged` 476-494; new `CommandAnswer`, `queueFlagged`)
- Modify: `world.go` (`processInput` 1051, the stay defer 1076-1078, the button drop 1116-1129; callers 156, 200)
- Modify: `world_button_press_test.go`, `world_input_queue_test.go` (211, 234, 244, 256), `world_macro_ailimit_test.go` (44)
- Modify: `internal/users/userrecord.answers_test.go`

- [ ] **Step 1: Write the failing tests**

Append to `internal/users/userrecord.answers_test.go`:

```go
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
```

Append to `world_button_press_test.go` (add `"fmt"` to its imports):

```go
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
```

(`pressUser` gives the user connection id `id+90000`, which no connection holds: `ClientSettings` then reads the default screen height, as `pagerUser`'s connection 0 does in `internal/users/userrecord_pager_test.go:172-177`. Check first that `u.EndReply()` pages here: if `s1` is nil, give the user connection id 0 for this test. `HoldReply` takes Task 2A's units and card arguments; `nil, false` is free text.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test . ./internal/users/ -run 'TestCommandAnswer_|TestProcessInput_' -count=1`
Expected: FAIL to compile: `u.CommandAnswer undefined`, `too many arguments in call to (&World{}).processInput`.

- [ ] **Step 3: The event field and the stale event**

In `internal/events/eventtypes.go`, add to `Input` after `Seq`:

```go
	// Owner is what a touch choice press answers (plan 3f, C8): the open
	// game menu, a prompt question's menu or the question, or a page stop,
	// as users.UserRecord.AnswerOwner returned it when the press's id was
	// issued. world.processInput refuses the press when that is no longer
	// what the player's next line would answer. nil for every other line.
	Owner any
```

Append to `internal/events/buttons.go`:

```go
// ButtonStale is queued when a touch choice press reaches
// world.processInput after what it answered has gone (plan 3f, C8): a line
// queued ahead of it answered, replaced or closed the menu, the question or
// the page stop it was issued for. modules/gmcp answers it as a stale press:
// the stale-button line and the deck back at its top.
type ButtonStale struct {
	UserId int
}

// Type names the event for the listener registry.
func (b ButtonStale) Type() string { return `ButtonStale` }
```

- [ ] **Step 4: `CommandAnswer` in `internal/users/userrecord.go`**

Replace `CommandFlagged` (476-494) with:

```go
// CommandFlagged queues inputTxt as Command does, with flagData, and reports
// whether it was queued: a command carrying events.CmdFromClient is refused
// while the player's pending inputs are at the cap (events.TryAddToQueue).
func (u *UserRecord) CommandFlagged(inputTxt string, flagData events.EventFlag, waitSeconds ...float64) bool {
	return u.queueFlagged(inputTxt, flagData, nil, waitSeconds)
}

// CommandAnswer queues line, a touch choice press's answer, as
// CommandFlagged does with no wait, bound to owner (events.Input.Owner): the
// AnswerOwner the press's id was issued for, so world.processInput can
// refuse it once that is no longer open (plan 3f, C8). It reports whether it
// was queued.
func (u *UserRecord) CommandAnswer(line string, flags events.EventFlag, owner any) bool {
	return u.queueFlagged(line, flags, owner, nil)
}

// queueFlagged is CommandFlagged and CommandAnswer: it blocks input when the
// flags ask, and queues the line with its flags and owner through the
// pending-input cap.
func (u *UserRecord) queueFlagged(inputTxt string, flagData events.EventFlag, owner any, waitSeconds []float64) bool {
	readyTurn := commandReadyTurn(waitSeconds)

	if flagData&events.CmdBlockInput == events.CmdBlockInput {
		u.BlockInput()
	}

	return events.TryAddToQueue(events.Input{
		UserId:    u.UserId,
		InputText: inputTxt,
		ReadyTurn: readyTurn,
		Flags:     flagData,
		Owner:     owner,
	})
}
```

- [ ] **Step 5: The owner check in `world.go`**

Change the signature (1051) to:

```go
func (w *World) processInput(userId int, inputText string, flags events.EventFlag, seq uint64, owner any) {
```

and both callers (156, 200) to `w.processInput(input.UserId, input.InputText, input.Flags, input.Seq, input.Owner)`.

After the `CmdButtonStay` defer (1076-1078), before the pager block, insert:

```go
	// A touch choice press (plan 3f, C8) answers only what it was issued
	// for: the open game menu, the prompt question's menu or question, or
	// the page stop it showed (users.AnswerOwner). A line queued ahead of it
	// may have answered, replaced or closed that, so it is checked here,
	// where the line is routed, before the pager: a late Next never pages a
	// later page, and a question-1 press never answers question 2. A refused
	// press is answered as stale (events.ButtonStale, modules/gmcp); its
	// InputDone above still fires.
	if owner != nil && owner != user.AnswerOwner() {
		events.AddToQueue(events.ButtonStale{UserId: userId})
		return
	}
```

Replace the button drop (1116-1129, from `// A touch press's line reaches RouteMenuInput above` through its closing brace) with:

```go
	// Any other touch press's line reaches RouteMenuInput above as typing
	// does: if a line queued ahead of the press opened a game menu, the
	// line goes to that menu (a line the menu does not recognise closes it
	// and runs below as a command). Such a press never answers a prompt
	// question (#781, D13, narrowed by R5 to presses with no owner): pressButton
	// refuses one while a prompt is open, but a line queued ahead of it may
	// have opened one since, so it is dropped without a word. A choice press
	// whose owner matched above is the question's own answer and goes on.
	// The deferred InputDone above still fires, and the press's place in the
	// player's pending inputs was freed when the queue popped it
	// (events.CmdFromClient), so a dropped press holds no slot.
	if flags.Has(events.CmdButton) && owner == nil && user.GetPrompt() != nil {
		return
	}
```

- [ ] **Step 6: The other callers**

Add `, nil` as the last argument at `world_button_press_test.go:37` (`runInputNoWorld`), `world_input_queue_test.go:211, 234, 244, 256` and `world_macro_ailimit_test.go:44`. Then confirm none is left: `grep -rn "processInput(" --include=*.go . | grep -v "func (w \*World) processInput\|processMobInput"` lists nine calls (two in `world.go`, the six existing test calls, plus the new `runPressNoWorld`), each with five arguments.

- [ ] **Step 7: Run the packages**

Run: `go test . ./internal/users/ ./internal/events/ -count=1`
Expected: `ok` three times. The existing `TestProcessInput_AButtonPressNeverAnswersAPrompt` and `TestInputQueue_ADroppedPressFreesItsSlot` still pass: a press with no owner is still dropped under a prompt.

- [ ] **Step 8: Sabotage**

(a) Change `if owner != nil && owner != user.AnswerOwner() {` to `if false {`. Run step 7: three of the new `TestProcessInput_` tests FAIL (`never answers the list now open`, `a question-1 press never answers question 2`, `the same Next pages once`: the stale Next shows page 3, the last, so the pages clear and the `NotNil` before `.Page` fails without a panic). Restore.
(b) Change the drop back to `if flags.Has(events.CmdButton) && user.GetPrompt() != nil {`. Run step 7: `TestProcessInput_APressBoundToItsQuestionAnswersIt` and `TestProcessInput_AQuestionOnePressIsRefusedAtQuestionTwo` FAIL (the bound press is dropped, so the question stays unanswered). Restore.
(c) In `queueFlagged` delete `Owner:     owner,`. Run step 7: `TestCommandAnswer_QueuesTheLineWithItsOwner` FAILS. Restore and re-run: `ok`.

- [ ] **Step 9: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/users/ ./internal/events/ ./modules/gmcp/ -count=1` (`ok` five times; gmcp builds against the unchanged `CommandFlagged`).

```bash
git add internal/events/eventtypes.go internal/events/buttons.go internal/users/userrecord.go internal/users/userrecord.answers_test.go world.go world_button_press_test.go world_input_queue_test.go world_macro_ailimit_test.go
git commit -F - <<'EOF'
feat(world): a touch choice press answers only what it was issued for (#779 section 6)

A press's input now carries the object it answers (the open menu, the
prompt question's menu or question, or the page stop). processInput
checks it before any routing and refuses a press whose owner is no
longer what the next line would answer, queuing ButtonStale; a press
whose owner matches is the question's answer and passes the button
drop. Every other line is routed as before.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 5: `internal/buttons`: the pages state and the choice tops (C1 to C5, C10, C13, C14, C18; owner rulings 1 and 4)

**Files:**
- Create: `internal/buttons/choices.go`, `internal/buttons/choices_test.go`
- Modify: `internal/buttons/protocol.go` (states 3-10, `Button` doc 29-33 and struct 34-46, `Top` 48-55), `internal/buttons/state.go` (`StateOf` 8-24), `internal/buttons/top.go` (`BuildTop`: doc 29-34, func 35-48; `Signature` 158-193), `internal/buttons/ids.go` (`menuIssue` 34-38, `IssueMenu` doc 163-168), `internal/buttons/layout.go` (`cellShown` doc 124-130), `internal/buttons/level.go` (`Press` doc 260-267)
- Modify tests: `internal/buttons/top_test.go` (`TestBuildTop_APromptAndATalkShowNothingYet` 93-102, `TestSignature_ChangesWithWhatTheClientDraws` 163-195), `internal/buttons/layout_test.go` (`TestCellShown_WhatEachStateShows` 59-73), `internal/buttons/state_test.go` (new test)

**Labels (owner ruling 1, replacing C4 and C28).** A card (a menu whose choices hold a back-slot choice, C12) shows every choice as its words: Accept, Topics in the back slot, the hidden Leave. A pinned Leave (the talk list's Leave, a prompt menu's Leave such as a builder's Quit) keeps its word (C41). Every other choice shows its number, led by its marker's sign (`!1`, `?2`, `*3`, `x4`; C27). No marker sign leads a word (C28 withdrawn; no card entry carries a marker). Aria is unchanged (C29): always the words, numbered when the choice has a number, with the marker said. Words are fitted to the reported cell width by `ShortLabel`, the levels' own fitter, so a narrower cell still re-fits a word (C25, C26 stand for words only). The page stop shows Next and then, by `PageStop.SkipTo` (Task 3, C71): Topics (id `topics`, line `q`, aria "Skip to the topics") while a topic list lies on a later page, Choices (id `choices`, line `q`, aria "Skip to the choices") while a card does, else Stop (line `q`, aria "Stop reading"); the note stays "Page N of M" (C14). A prompt with nothing asked and pages waiting behind it (C35) is the prompt state with an empty top, read from `AnswerKind` before any choice is built, so it costs nothing per round.

- [ ] **Step 1: Write the failing tests**

Create `internal/buttons/choices_test.go`:

```go
package buttons

import (
	"fmt"
	"testing"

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

// deckCard is the offer card plan 3f's conversation.cardMenu builds (Task
// 2): Accept, then Leave marked as the back slot with the deck word
// Topics, then the hidden farewell whose deck word is Leave.
func deckCard() menu.Menu {
	card := menu.Confirm("The Wolf Hunt", "Accept", "Leave")
	card.NoEnter = true
	card.Entries[1].Back, card.Entries[1].DeckLabel = true, "Topics"
	card.Entries = append(card.Entries, menu.Entry{Id: "farewell", Hidden: true, DeckLabel: "Leave"})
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
// its number led by its marker's sign, with the words and the marker in the
// aria; a heard topic is dim; Leave is pinned and keeps its word (C41);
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
		1: {"!1", "1. The Wolf Hunt, a quest offered"},
		2: {"?2", "2. The Lost Purse, a quest to hand in"},
		3: {"3", "3. Why do your bones rattle?"},
		4: {"*4", "4. Tell me a secret, worth asking"},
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
// "Rumours" and "!Work" at eight characters a line.)
func TestChoiceTop_ShortTopicsStillShowTheirNumbers(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, menu.Menu{Heading: "Talking with the Gate Guard", Leave: "Leave", Entries: []menu.Entry{
		{Id: "rumours", Label: "Rumours"},
		{Id: "work", Marker: menu.MarkerQuest, Label: "Work"},
	}})
	wide := upright
	wide.CellChars = 8
	cells := cellsOf(BuildTop(ctxFor(viewer, room, wide)))
	require.Equal(t, []string{"1", "!2", "Leave"}, []string{cells[1].Label, cells[2].Label, cells[3].Label})
	require.Equal(t, []string{"1. Rumours", "2. Work, a quest offered", "3. Leave"}, []string{cells[1].Aria, cells[2].Aria, cells[3].Aria})
}

// D29, C12, ruling 1: a card draws Topics in the back slot (entry 2),
// Accept as a word, and the hidden farewell entry as a pinned Leave whose
// line is its id.
func TestChoiceTop_ACardHasTopicsInTheBackSlotAndAPinnedLeave(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, deckCard())
	top := BuildTop(ctxFor(viewer, room, upright))
	cells := cellsOf(top)
	require.Len(t, cells, 3)
	require.Equal(t, Button{Id: cells[0].Id, Cell: 0, Label: "Topics", Aria: "2. Topics", Kind: KindBack, Home: HomeFixed}, cells[0])
	require.Equal(t, Button{Id: cells[1].Id, Cell: 1, Label: "Accept", Aria: "1. Accept", Kind: KindCommand, Home: HomeFixed}, cells[1])
	require.Equal(t, Button{Id: cells[2].Id, Cell: 2, Label: "Leave", Aria: "Leave", Kind: KindCommand, Home: HomeFixed, Pin: true}, cells[2])
	require.Equal(t, map[int]string{0: "2", 1: "1", 2: "farewell"}, answers(t, viewer, top))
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

// C71: while a card lies on a later page, the deck shows Next and Choices,
// the same q, said as "Skip to the choices".
func TestChoiceTop_PagesBeforeACardShowNextAndChoices(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	openFor(t, viewer, deckCard())
	viewer.PageSize = 10
	for i := 1; i <= 20; i++ {
		viewer.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	viewer.HoldReply("The Wolf Hunt\n\nWolves take the north road.\n\n  1. Accept\n  2. Leave\n\nType a number.\n", []int{4, 4}, true)
	viewer.EndReply()
	require.True(t, viewer.PagesWaiting(), "premise: the reply pages")
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StatePages, top.State)
	cells := cellsOf(top)
	require.Len(t, cells, 2)
	require.Equal(t, [2]string{"Choices", "Skip to the choices"}, [2]string{cells[2].Label, cells[2].Aria})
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
```

(The list text in `TestChoiceTop_PagesBeforeTheTopicsShowNextAndTopics` is four lines and its units add to four, so Task 2A's `EndReply` pages it as a list (C45): at 10 rows the 20 answer lines fill pages 1 and 2 and the list, which fits a page whole, starts page 3, so `PageStop.SkipTo` is `pager.SkipTopics` at page 1; the card in `TestChoiceTop_PagesBeforeACardShowNextAndChoices` is eight lines in units adding to eight, held with `card` true, so its `SkipTo` is `pager.SkipChoices`. In `TestChoiceTop_APromptWithPagesBehindItBuildsNothing`, check first that the build allocates nothing with the early return in place: `AnswerKind` copies three pointers under a lock and `Top{Top: []Button{}}` is a zero-length literal; if the run reports an allocation the early return does not explain, print `testing.AllocsPerRun` for the free top's skeleton beside it and bound the test at that, which the sabotage must still exceed. `deckFixture`'s `upright` reports no `CellChars` (`fixture_test.go:29`), so words go whole there.)

In `internal/buttons/top_test.go` delete `TestBuildTop_APromptAndATalkShowNothingYet` (lines 93-102; its successor is `TestChoiceTop_OnlyTheChoicesShow`), and remove the `menu` import if nothing else in the file uses it (`grep -n "menu\." internal/buttons/top_test.go`; on master only lines 96-97, inside the deleted test). In `TestSignature_ChangesWithWhatTheClientDraws`, add to `flips`:

```go
		"Pin":       func(b *Button) { b.Pin = !b.Pin },
```

and after the `state` check:

```go
	noted := base
	noted.Note = "Type your answer"
	require.NotEqual(t, before, Signature(noted), "the note is drawn")
```

In `internal/buttons/layout_test.go`, `TestCellShown_WhatEachStateShows`, add to the table:

```go
		{StatePages, CellNorth, false}, {StatePages, RoleInteract, false}, {StatePages, CellShortcut1, false},
```

Append to `internal/buttons/state_test.go`:

```go
// C1: pages waiting outrank an open talk, as processInput reads the pager
// before the menu (E26).
func TestStateOf_PagesOutrankATalk(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	openFor(t, viewer, talkList())
	require.Equal(t, StateDialogue, StateOf(viewer), "premise")
	viewer.PageSize = 10
	longReply(t, viewer, 25)
	require.Equal(t, StatePages, StateOf(viewer))
}
```

(Check first: `deckFixture`'s viewer is on connection 97762 (`fixture_test.go:66`), which no test registers. `EndReply` reads `ClientSettings()` and `onAIPort()` for it (master `internal/users/userrecord.pager.go:41-67, 101-104`). If `longReply`'s premise fails here, the connection is the difference: `userrecord_pager_test.go:172-177` pages on connection 0, so give `longReply`'s callers `users.NewTestUser(<id>, "pager", "Pager", 0)` seeded with `users.SeedUsersForTest` and placed in the fixture room.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ -count=1`
Expected: FAIL to compile: `undefined: StatePages`, `unknown field Pin in struct literal of type Button`, `top.Note undefined`.

- [ ] **Step 3: The protocol fields and the pages state**

In `internal/buttons/protocol.go`, replace the states block (3-10, its doc line included):

```go
// The deck states (touch arc spec 3, D25; plan 3f decision C1), in the order
// StateOf tests them. Prompt, pages and dialogue are the choice states: their
// top is the player's answers (choices.go), not the T and the roles.
const (
	StatePrompt   = `prompt`
	StatePages    = `pages`
	StateDialogue = `dialogue`
	StateCombat   = `combat`
	StateAsleep   = `asleep`
	StateFree     = `free`
)
```

Replace `Button`'s doc (29-33), whose "On the top level Cell is its place on the client's grid" no longer holds for a choice state's top:

```go
// Button is one deck button as Char.Buttons and Char.Button.Level send it.
// The client draws it and sends back only Id. On the top level Cell is its
// place on the client's grid (row-major, 0-based); in a level it is its
// place in the level's list, which the client pages (decision A4 of plan
// 3a-1).
```

with

```go
// Button is one deck button as Char.Buttons and Char.Button.Level send it.
// The client draws it and sends back only Id. On the top level of the free,
// combat and asleep states Cell is its place on the client's grid
// (row-major, 0-based); in a level, and on the top level of a choice state
// (prompt, pages, dialogue), it is its place in the list, which can run
// past the grid and which the client pages (decision A4 of plan 3a-1; plan
// 3f decision C2). A choice state's cell 0 is the back slot.
```

Add to `Button`, after `LongOpens`:

```go
	// Pin keeps a choice in one cell on every page while the client pages a
	// choice list: a menu's Leave, a card's Leave (plan 3f decisions C2, C3).
	Pin bool `json:"pin"`
```

Replace `Top`:

```go
// Top is the Char.Buttons payload: the state, the top level's buttons,
// whether the client must go back to the top level (a stale press, an
// expired level), and a note the client shows over a choice deck ("Type your
// answer" over a greyed deck, "Page 1 of 3" at a page stop; plan 3f
// decisions C13, C14), omitted when there is none.
type Top struct {
	State string   `json:"state"`
	Top   []Button `json:"top"`
	Reset bool     `json:"reset"`
	Note  string   `json:"note,omitempty"`
}
```

Replace `StateOf` in `internal/buttons/state.go`:

```go
// StateOf picks u's one deck state (D25; plan 3f decision C1), in order: a
// prompt, a long reply's pages waiting, a game menu (dialogue), a fight,
// sleep, else free. Pages come before the menu because world.processInput
// gives a typed line to the pager first, so the deck offers what Enter would
// do. Pages are read through AnswerKind, which allocates nothing (guard 9);
// a prompt is still any open prompt, asked or not (E34). A nil player is
// free.
func StateOf(u *users.UserRecord) string {
	switch {
	case u == nil || u.Character == nil:
		return StateFree
	case u.GetPrompt() != nil:
		return StatePrompt
	case u.AnswerKind() == users.ChoicePages:
		return StatePages
	case u.HasOpenMenu():
		return StateDialogue
	case u.Character.IsInCombat():
		return StateCombat
	case u.Character.HasConditionFlag(conditions.Sleeping):
		return StateAsleep
	}
	return StateFree
}
```

- [ ] **Step 4: The choice tops**

In `internal/buttons/ids.go`, replace `menuIssue`:

```go
// menuIssue is the ids of one menu or prompt question, bound to its object,
// and the choice top they were drawn into (choices.go), kept so an idle
// round in a choice state rebuilds nothing (plan 3f decision C10). choice is
// nil for ids IssueMenu gave out alone.
type menuIssue struct {
	owner  any
	byId   map[string]string
	choice *choiceBuilt
}
```

and in `IssueMenu`'s doc replace its last two lines (167-168)

```go
// when its answer's text is the same (section 6; decision A9). Plan 3f
// issues them and checks the owner in processInput.
```

with

```go
// when its answer's text is the same (section 6; decision A9). choiceTop
// issues them (choiceIds), and world.processInput checks the owner of a
// pressed one before routing its line (plan 3f decisions C8, C10).
```

Create `internal/buttons/choices.go`:

```go
package buttons

import (
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The choice states (touch arc spec 3 sections 5, 6 and 8; plan 3f decisions
// C1 to C3, C5, C10, C13, C14; owner rulings 1 and 4): a prompt question, a
// long reply's page stop and a game menu (a talk). Their buttons are the
// top's, never a level's: each is one answer, at its place in the list
// (cell 1 onwards; a back-slot choice takes cell 0; pinned choices come
// after the rest), and its id is bound to the one object the player is
// answering (users.(*UserRecord).AnswerOwner), so a late press never
// answers a later question. A press's line is what typing would send: a
// choice's number, a hidden choice's id, "" for the next page and "q" to
// stop or to skip to the topics, so menu.Resolve, prompt.Answer and the
// pager answer it as they answer typing.

// noteTypeYourAnswer is the note over the greyed deck while a question wants
// typing (D28, C13).
const noteTypeYourAnswer = `Type your answer`

// markerSigns is the sign each menu marker puts before a choice's number
// (ruling 1, C27).
var markerSigns = map[string]string{
	menu.MarkerQuest:   `!`,
	menu.MarkerHandIn:  `?`,
	menu.MarkerInfo:    `*`,
	menu.MarkerChecked: `x`,
}

// markerArias is what a screen reader hears for each marker, after the
// choice's words (C29, D30).
var markerArias = map[string]string{
	menu.MarkerQuest:   `a quest offered`,
	menu.MarkerHandIn:  `a quest to hand in`,
	menu.MarkerInfo:    `worth asking`,
	menu.MarkerChecked: `selected`,
}

// pageArias is what a screen reader hears for the page stop's choices, by
// their ids in users.ChoiceView (C14, ruling 4, C71).
var pageArias = map[string]string{
	`next`:    `Next page`,
	`stop`:    `Stop reading`,
	`topics`:  `Skip to the topics`,
	`choices`: `Skip to the choices`,
}

// choiceBuilt is one owner's choice top: the state and the reported cell
// width it was built for (a word is fitted to the cell, C25), its buttons in
// cell order with each one's line and id, and its note. It is immutable once
// stored in a menuIssue, as an openLevel is (see lookup): a rebuild stores a
// new one.
type choiceBuilt struct {
	state     string
	cellChars int
	buttons   []Button
	lines     []string
	ids       []string
	note      string
}

// add appends b, which answers line.
func (c *choiceBuilt) add(b Button, line string) {
	c.buttons = append(c.buttons, b)
	c.lines = append(c.lines, line)
}

// isChoiceState reports whether state draws its top from choiceTop.
func isChoiceState(state string) bool {
	return state == StatePrompt || state == StatePages || state == StateDialogue
}

// choiceTop is the top in a choice state: the answers to what the player is
// answering now. When what the next line answers belongs to another state
// (a prompt with nothing asked and pages waiting behind it, C35), it is an
// empty top, read without building any choice, so such a round costs no
// more than an idle one. While the object answered is the same, the state
// and the cell width unchanged, it is the top built before, read under mu
// and nothing else (guard 9). An owner the view does not match, or a view
// of another state (each is read under its own lock), gives an empty top,
// and the next build tries again.
func choiceTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if choiceStateOf(ctx.User.AnswerKind()) != ctx.State {
		return top
	}
	uid := ctx.User.UserId
	owner := ctx.User.AnswerOwner()
	if owner == nil {
		return top
	}
	if c, ok := heldChoice(uid, owner, ctx.State, ctx.Deck.CellChars); ok {
		top.Top, top.Note = c.buttons, c.note
		return top
	}
	v := ctx.User.ChoiceView()
	if v.Kind == users.ChoiceNone || v.Owner != owner || choiceStateOf(v.Kind) != ctx.State {
		return top
	}
	c := buildChoice(v, ctx.State, ctx.Deck.CellChars)
	c.ids = choiceIds(uid, owner, c.lines)
	for i := range c.buttons {
		c.buttons[i].Id = c.ids[i]
	}
	keepChoice(uid, owner, c)
	top.Top, top.Note = c.buttons, c.note
	return top
}

// choiceStateOf is the deck state an answer of kind belongs to, "" for
// none.
func choiceStateOf(kind users.ChoiceKind) string {
	switch kind {
	case users.ChoicePromptMenu, users.ChoicePromptText:
		return StatePrompt
	case users.ChoicePages:
		return StatePages
	case users.ChoiceDialogue:
		return StateDialogue
	}
	return ``
}

// buildChoice lays v out for a deck reporting cellChars characters a cell
// line, without ids; each button's line is its choice's Line, exactly what
// typing would send (C7). A question that wants typing has no buttons and
// the note (C13); a page stop has Next and then Topics or Stop in cells 1
// and 2 and the page as its note (C14, ruling 4); a menu has its back-slot
// choice at cell 0, its other choices from cell 1 in their order, then its
// pinned ones (C2, C3). A menu with a back-slot choice is a card, and a
// card shows every choice as its words (ruling 1).
func buildChoice(v users.ChoiceView, state string, cellChars int) *choiceBuilt {
	c := &choiceBuilt{state: state, cellChars: cellChars, buttons: []Button{}}
	switch v.Kind {
	case users.ChoicePromptText:
		c.note = noteTypeYourAnswer
		return c
	case users.ChoicePages:
		// The words the stop line starts with, so telnet's prompt and the
		// deck's note say the page alike; both forms of the stop line start
		// "Page N of M:".
		c.note, _, _ = strings.Cut(pager.StopLine(v.Page, v.Of, ``), `:`)
		for i, ch := range v.Choices {
			c.add(Button{Cell: i + 1, Label: ShortLabel(ch.Label, cellChars), Aria: pageArias[ch.Id],
				Kind: KindCommand, Home: HomeFixed}, ch.Line)
		}
		return c
	}
	backAt := slices.IndexFunc(v.Choices, func(ch users.Choice) bool { return ch.Back })
	card := backAt >= 0
	if backAt >= 0 {
		b := choiceButton(v.Choices[backAt], 0, true, cellChars)
		b.Kind = KindBack
		c.add(b, v.Choices[backAt].Line)
	}
	cell := 1
	for _, pinned := range []bool{false, true} {
		for i, ch := range v.Choices {
			if i == backAt || isPinned(ch) != pinned {
				continue
			}
			c.add(choiceButton(ch, cell, card || pinned, cellChars), ch.Line)
			cell++
		}
	}
	return c
}

// isPinned reports whether ch keeps one cell while the list pages: a menu's
// Leave entry, or a hidden entry such as a card's farewell (C2, D29).
func isPinned(ch users.Choice) bool { return ch.Leave || ch.Hidden }

// choiceText is the words a choice shows on the deck and says to a screen
// reader: its deck word when it has one (a card's Topics and Leave, D29),
// else its label.
func choiceText(ch users.Choice) string {
	if ch.DeckLabel != `` {
		return ch.DeckLabel
	}
	return ch.Label
}

// choiceButton is ch's button at cell (owner ruling 1): its words, fitted to
// the cell by ShortLabel, when word is true (a card's choice, a pinned
// Leave, C41) or it has no number; else its marker's sign and its number.
// Its aria is always the deck's words, numbered when it has a number, with
// its marker said (C29, D30). A dim choice is drawn dim and still presses
// (C5).
func choiceButton(ch users.Choice, cell int, word bool, cellChars int) Button {
	text := choiceText(ch)
	label, aria := markerSigns[ch.Marker]+strconv.Itoa(ch.Number), text
	if ch.Number > 0 {
		aria = strconv.Itoa(ch.Number) + `. ` + text
	}
	if word || ch.Number == 0 {
		label = ShortLabel(text, cellChars)
	}
	if said := markerArias[ch.Marker]; said != `` {
		aria += `, ` + said
	}
	return Button{Cell: cell, Label: label, Aria: aria, Kind: KindCommand, Home: HomeFixed, Dim: ch.Dim, Pin: isPinned(ch)}
}

// heldChoice is the choice top held for owner when it was built for state
// at cellChars.
func heldChoice(userId int, owner any, state string, cellChars int) (*choiceBuilt, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.menu == nil || h.menu.owner != owner {
		return nil, false
	}
	c := h.menu.choice
	if c == nil || c.state != state || c.cellChars != cellChars {
		return nil, false
	}
	return c, true
}

// choiceIds is the ids of lines (each choice's Line) for owner: the ones
// held for the same owner and the same lines (a new cell width re-fits the
// words and keeps them, decisions C10, C26), else new ones from
// IssueMenu(userId, owner, lines), which makes every id held before stale.
func choiceIds(userId int, owner any, lines []string) []string {
	mu.Lock()
	if h := heldBy[userId]; h != nil && h.menu != nil && h.menu.owner == owner &&
		h.menu.choice != nil && slices.Equal(h.menu.choice.lines, lines) {
		ids := slices.Clone(h.menu.choice.ids)
		mu.Unlock()
		return ids
	}
	mu.Unlock()
	return IssueMenu(userId, owner, lines)
}

// keepChoice stores c with the ids held for owner, unless another owner's
// ids replaced them since.
func keepChoice(userId int, owner any, c *choiceBuilt) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil && h.menu != nil && h.menu.owner == owner {
		h.menu.choice = c
	}
}
```

In `internal/buttons/top.go`, `BuildTop`: replace its doc and add the choice branch after the room and grid check:

```go
// BuildTop builds ctx's top level, the Char.Buttons payload (spec sections 5
// and 6), on the client's grid. In a choice state (prompt, pages, dialogue)
// it is the player's answers (choiceTop, plan 3f). Otherwise it is the T and
// the other-exits button in the states that move, then each role and
// shortcut cell a provider fills; with no provider registered only the
// movement cells show (decision A1 of plan 3a-1). No room, no deck or a grid
// the layouts do not know gives an empty top.
func BuildTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	if isChoiceState(ctx.State) {
		return choiceTop(ctx)
	}
	top.Top = moveButtons(ctx, make([]Button, 0, topCap))
```

(the rest of the body unchanged). In `Signature`, after `b = strconv.AppendQuote(b, top.State)`:

```go
	b = append(b, '|')
	b = strconv.AppendQuote(b, top.Note)
```

and after `flag(btn.LongOpens)`:

```go
		flag(btn.Pin)
```

Replace the `Signature` doc's first line (158)

```go
// Signature is top's content as one comparable string, reset left out: the
```

with

```go
// Signature is top's content as one comparable string (the note and each
// button's pin included), reset left out: the
```

In `internal/buttons/layout.go`, `cellShown`'s doc, replace its last three lines (128-130)

```go
// the shortcut cells show in every state but a prompt and a
// talk, because a dropped buff's shortcut stays in combat (spec section 5);
// a prompt and a talk show none of these (plan 3f fills them).
```

with

```go
// the shortcut cells show in every state but the choice states, because a
// dropped condition's shortcut stays in combat (spec section 5); the choice
// states (prompt, pages, dialogue) show none of these cells, their top is
// choiceTop's.
```

(The old wording carries the word the guard refuses only in a comment, which `TestNoStringOrDataSaysBuff` does not read; the new wording avoids it anyway.)

In `internal/buttons/level.go`, `Press`'s doc, replace its last two lines (266-267)

```go
// that opens a level is stale (decision A20). A menu id is stale until plan
// 3f wires it (A9).
```

with

```go
// that opens a level is stale (decision A20). A choice's id (an answer
// IssueMenu gave out) is never Press's: modules/gmcp resolves it with
// ResolveMenu and queues its line with the object it answers (plan 3f
// decision C9), so to Press, and to Walk, it presses nothing.
```

- [ ] **Step 5: Run the tests**

Run: `go test ./internal/buttons/ -count=1`
Expected: PASS.

- [ ] **Step 6: Sabotage**

(a) In `choices.go`, `choiceIds`, change `slices.Equal(h.menu.choice.lines, lines)` to `false`. Run `go test ./internal/buttons/ -run 'TestChoiceTop_ANewCellWidthRefitsTheWordsAndKeepsTheIds' -count=1`: expect FAIL at "a new cell width keeps the ids (C26)". Keep it, and in `choiceTop` change `if c, ok := heldChoice(uid, owner, ctx.State, ctx.Deck.CellChars); ok {` to `if c, ok := heldChoice(uid, owner, ctx.State, ctx.Deck.CellChars); ok && false {`. Run `go test ./internal/buttons/ -run 'TestChoiceTop_IdsStayForOneOwnerAndChangeWithIt' -count=1`: expect FAIL at "idle: nothing to send". Restore both lines.
(b) In `buildChoice` change `card := backAt >= 0` to `card := true` (the back-slot block reads `backAt >= 0` itself, so nothing indexes `v.Choices[-1]` and no test panics). Run `go test ./internal/buttons/ -run 'TestChoiceTop_' -count=1`: expect `TestChoiceTop_ATalkListNumbersItsTopicsAndPinsLeave` (cell 1 shows the words), `TestChoiceTop_ShortTopicsStillShowTheirNumbers` and `TestChoiceTop_AConfirmShowsNumbersAndSaysItsWords` to FAIL. Then change it to `card := false`: expect `TestChoiceTop_ACardHasTopicsInTheBackSlotAndAPinnedLeave` to FAIL (cell 1 shows `1`, not `Accept`). Restore.
(c) In `pageArias` delete the `topics` entry. Run `go test ./internal/buttons/ -run 'TestChoiceTop_PagesBeforeTheTopicsShowNextAndTopics' -count=1`: expect FAIL at the Topics aria. Restore. Delete the `choices` entry: `TestChoiceTop_PagesBeforeACardShowNextAndChoices` FAILS at the Choices aria. Restore.
(d) In `choiceTop` delete the three lines of the early return (`if choiceStateOf(ctx.User.AnswerKind()) != ctx.State {` to its brace). Run `go test ./internal/buttons/ -run 'TestChoiceTop_APromptWithPagesBehindItBuildsNothing' -count=1`: expect FAIL at "no choice is built for the pages" (the build then calls `ChoiceView`, which makes the page stop's choices, and is refused only after). Restore and re-run the package: PASS.

- [ ] **Step 7: Gate**

```bash
cd C:/tmp/dogmud-touch-3f
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ ./internal/buttons/ ./internal/usercommands/ ./modules/gmcp/ -count=1
```

Expected: `gofmt` prints nothing; `0 issues.`; every package `ok`. (`usercommands` and `gmcp` build tops through `BuildTop`; their walks and watch tests run in free and combat states and do not move.)

- [ ] **Step 8: Commit**

```bash
git -C C:/tmp/dogmud-touch-3f add internal/buttons/choices.go internal/buttons/choices_test.go internal/buttons/protocol.go internal/buttons/state.go internal/buttons/top.go internal/buttons/ids.go internal/buttons/layout.go internal/buttons/level.go internal/buttons/top_test.go internal/buttons/layout_test.go internal/buttons/state_test.go
git -C C:/tmp/dogmud-touch-3f commit -F - <<'EOF'
feat(touch): the deck's choice states (prompt, pages, dialogue)

A talk, a prompt question and a long reply's page stop now draw their
answers as the deck's top: topics at their list positions as numbers
led by their marks, Leave pinned with its word, a card's Accept, Topics
and Leave as words with Topics in the back slot, Next with Topics or
Choices while a talk's list or card lies on a later page and Stop
otherwise, the page as a
note, and "Type your answer" over a greyed deck. Each id is bound to
what the player is answering and kept while that stays the same, so an
idle round sends nothing (plan 3f C1 to C3, C5, C10, C13, C14, C18;
owner rulings 1 and 4).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 6: `modules/gmcp`: choice presses, the stale owner, the deck after every input (C9, C11)

**Files:**
- Modify: `modules/gmcp/gmcp.ButtonPress.go` (`pressButtonAs` doc 17-52 and body 53-83)
- Modify: `modules/gmcp/gmcp.Buttons.go` (`init` 44-52, `buttonsWatchHandler` 277-298, `buttonsUpdateHandler` 300-316; new handlers)
- Modify tests: `modules/gmcp/gmcp.Buttons_test.go` (helpers, new tests, `TestWireFreeze_ButtonsFieldNames` 351-369), `modules/gmcp/gmcp.ButtonPress_test.go` (comment of `TestPressButton_DoesNothingWhileAPromptIsOpen`, 125)

- [ ] **Step 1: Write the failing tests**

Add to `modules/gmcp/gmcp.Buttons_test.go` (imports: add `"github.com/GoMudEngine/GoMud/internal/hooks"`, `"github.com/GoMudEngine/GoMud/internal/menu"`, `"github.com/GoMudEngine/GoMud/internal/refusal"`; check first that `hooks` imports nothing from `modules/gmcp`: `gmcp_input_done_test.go` already imports it):

```go
// openTestTalk opens a talk list of n topics ("Topic number 1" on, ids t1
// on) with Leave on u, as dialogue builds one, and drains what opening it
// queued.
func openTestTalk(t *testing.T, u *users.UserRecord, n int) {
	t.Helper()
	m := menu.Menu{Heading: "Talking with the Grave Wight", Leave: "Leave"}
	for i := 1; i <= n; i++ {
		m.Entries = append(m.Entries, menu.Entry{Id: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Topic number %d", i)})
	}
	_, opened := u.OpenMenu(m, menu.Session{})
	require.True(t, opened, "premise: the talk opened")
	t.Cleanup(func() { u.CloseMenu(menu.CloseLeft) })
	events.DrainQueuedMenuChangedForTest(u.UserId)
	events.DrainQueuedMessagesForTest(u.UserId)
}

// deckTop is u's top built as the watcher builds it, so its ids are held.
func deckTop(t *testing.T, u *users.UserRecord) buttons.Top {
	t.Helper()
	room := rooms.LoadRoom(u.Character.RoomId)
	require.NotNil(t, room)
	return buttons.BuildTop(buttons.NewContext(u, room))
}

// choiceAt is the button top shows in cell.
func choiceAt(t *testing.T, top buttons.Top, cell int) buttons.Button {
	t.Helper()
	for _, b := range top.Top {
		if b.Cell == cell {
			return b
		}
	}
	t.Fatalf("nothing in cell %d of %+v", cell, top)
	return buttons.Button{}
}

// C9: a choice resolves before the prompt gate and queues the line typing
// would send, bound to the object it answers.
func TestPressButton_AChoiceQueuesItsLineWithItsOwner(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	top := deckTop(t, viewer)
	require.Equal(t, buttons.StateDialogue, top.State)
	require.True(t, pressButton(viewer, choiceAt(t, top, 2).Id))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "2", got[0].InputText)
	require.True(t, got[0].Owner == viewer.AnswerOwner(), "bound to the open talk")
	for _, f := range []events.EventFlag{events.CmdTyped, events.CmdFromClient, events.CmdButton} {
		require.True(t, got[0].Flags.Has(f), "flag %d", f)
	}
}

// R5: a question's choice answers it; a T press still never does (D13).
// The choice shows its number and says its words (owner ruling 1, C29).
func TestPressButton_APromptChoicePassesThePromptGate(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	q := p.AskConfirm("Leave the guild?", "Yes", "No")
	top := deckTop(t, viewer)
	require.Equal(t, buttons.StatePrompt, top.State)
	require.Equal(t, [2]string{"1", "1. Yes"}, [2]string{choiceAt(t, top, 1).Label, choiceAt(t, top, 1).Aria})
	require.True(t, pressButton(viewer, choiceAt(t, top, 1).Id))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "1", got[0].InputText)
	require.True(t, got[0].Owner == q.Menu, "P29: bound to the question's menu")
	require.False(t, pressButton(viewer, "m1"), "the T never answers a question")
	require.Empty(t, queuedInputs(viewer.UserId))
}

// C9: a choice of a talk shown again since (a new object, E15) is refused
// at once as stale, and the deck is reset with the new talk's ids.
func TestPressButton_AChoiceForAnOwnerNoLongerOpenIsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	old := choiceAt(t, deckTop(t, viewer), 1).Id
	openTestTalk(t, viewer, 3)
	require.False(t, pressButton(viewer, old))
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "the deck is reset")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.NotEqual(t, old, choiceAt(t, tops[0].(buttons.Top), 1).Id, "the reset carries the talk shown now")
	_, _, held := buttons.ResolveMenu(viewer.UserId, old)
	require.False(t, held)
}

// C88: under a prompt, an answer of an earlier question, whose ids the
// question asked since replaced (P29, the deck rebuilt), is refused as
// stale like a stale talk choice: one line, the deck reset, nothing queued.
// A T press under the prompt stays silent (D13): its id still moves. (A
// level item's id does not survive a prompt opening, which expires the
// open level, so under a prompt it reads as stale like the old answer.)
func TestPressButton_AStalePromptChoiceIsRefusedAsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "")
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	p.AskConfirm("Leave the guild?", "Yes", "No")
	old := choiceAt(t, deckTop(t, viewer), 1).Id
	p.AskConfirm("Leave the guild?", "Yes", "No") // the handler ran again (E22)
	deckTop(t, viewer)                            // the new question's ids replace the old
	_, _, held := buttons.ResolveMenu(viewer.UserId, old)
	require.False(t, held, "premise: the old answer's id is no longer held")
	events.DrainQueuedMessagesForTest(viewer.UserId)
	drainButtonEvents()

	require.False(t, pressButton(viewer, old))
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1, "the stale line")
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "the deck is reset")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)

	// stalePress prints its line only while no RoomExitsChanged is queued
	// (gmcp.ButtonPress.go:91-98, events.IsQueued), and the stale press above
	// queued one, so drain it: otherwise a T press refused as stale would be
	// silent too and the check below could not fail.
	events.DrainQueuedRoomExitsChangedForTest(viewer.UserId)
	require.False(t, pressButton(viewer, "m1"))
	require.Empty(t, events.DrainQueuedMessagesForTest(viewer.UserId), "a T press under a prompt stays silent")
	require.Zero(t, runQueuedButtonUpdates(), "and resets nothing")
}

// C8: processInput's refusal of a press whose object closed while it waited
// (events.ButtonStale) reads as any stale press: one line, the deck reset.
// The event goes through the registered listeners, as the queue delivers
// it, so the registration in init is what answers it.
func TestButtonStale_RefusesAndResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	events.DoListeners(events.ButtonStale{UserId: viewer.UserId})
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
}

// C11: a deck player's deck is checked after each line, a press's line
// included (no seq), so a talk that opened reaches the client at once; an
// unchanged deck sends nothing; telnet gets nothing. The first InputDone
// goes through the registered listeners (gmcp's inputDoneHandler returns at
// once for seq 0, gmcp.InputDone.go:33), so init's registration is what
// checks the deck.
func TestButtonsInputDone_ChecksTheDeckAfterEveryLine(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	openTestTalk(t, viewer, 3)
	events.DoListeners(events.InputDone{UserId: viewer.UserId})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
	require.False(t, tops[0].(buttons.Top).Reset)
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId, Seq: 4})
	require.Equal(t, 1, runQueuedButtonUpdates())
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "unchanged: nothing sent")
	gmcpModule.cache.Add(viewer.ConnectionId(), GMCPSettings{GMCPAccepted: true, HelloReceived: true})
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId})
	require.Zero(t, runQueuedButtonUpdates(), "a telnet GMCP client is not a deck")
}

// C11: a menu or prompt opening or closing outside a line (a follow, a
// queued talk event) checks the deck too. The event goes through the
// registered listeners (gmcp.Menu.go's Char.Menu listener runs too and
// queues its own frame, under another module), so init's registration is
// what checks the deck.
func TestButtonsMenuChanged_ChecksTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	openTestTalk(t, viewer, 3)
	events.DoListeners(events.MenuChanged{UserId: viewer.UserId, Open: true})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
}

// C11 and the pager (#976): the deck checked after a line sees the pages
// hooks.Pager_ReplyEnd cut in the same InputDone, whatever order the two
// listeners were registered in (gmcp at init, hooks later from main.go).
// The reply is free text, so the stop offers Stop.
func TestButtonsInputDone_SeesThePagesCutInTheSamePass(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	viewer.PageSize = 10
	restore := events.SwapListenersForTest()
	defer restore()
	registerButtonsInputDoneListener()
	events.RegisterListener(events.InputDone{}, hooks.Pager_ReplyEnd)
	for i := 1; i <= 25; i++ {
		viewer.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
	}
	events.DoListeners(events.InputDone{UserId: viewer.UserId})
	require.True(t, viewer.PagesWaiting(), "premise: the pager cut the reply")
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	top := tops[0].(buttons.Top)
	require.Equal(t, buttons.StatePages, top.State)
	require.Equal(t, "Page 1 of 3", top.Note)
	require.Len(t, top.Top, 2)
	require.Equal(t, "Stop", choiceAt(t, top, 2).Label)
	events.DrainQueuedByTypeForTest(`RedrawPrompt`)
}

// P2 with C11: a talk opened while a level was open reaches the client once,
// with reset, and the level expires then, not a round later.
func TestButtonsUpdate_AStateChangeExpiresTheLevelAtOnce(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	res := buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	require.False(t, res.Reset, "premise: a level is open")
	openTestTalk(t, viewer, 3)
	buttonsInputDoneHandler(events.InputDone{UserId: viewer.UserId})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.Equal(t, buttons.StateDialogue, tops[0].(buttons.Top).State)
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
	watchRounds(1)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "the next round sends nothing more")
}
```

In `TestWireFreeze_ButtonsFieldNames` add `"pin"` to the Button key list, and after the Top loop:

```go
	require.Contains(t, keysOf(buttons.Top{Note: "Type your answer"}), "note")
	require.NotContains(t, keysOf(buttons.Top{}), "note", "no note, no key")
```

In `modules/gmcp/gmcp.ButtonPress_test.go`, replace the comment `// A press never answers a prompt.` with `// A T press never answers a prompt (D13); a choice does (TestPressButton_APromptChoicePassesThePromptGate).`

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./modules/gmcp/ -run 'TestPressButton_|TestButtonStale_|TestButtonsInputDone_|TestButtonsMenuChanged_|TestButtonsUpdate_|TestWireFreeze_' -count=1`
Expected: FAIL to compile: `undefined: buttonStaleHandler`, `undefined: buttonsInputDoneHandler`, `undefined: buttonsMenuChangedHandler`, `undefined: registerButtonsInputDoneListener`.

- [ ] **Step 3: Choice presses**

In `modules/gmcp/gmcp.ButtonPress.go`, `pressButtonAs`'s doc says every press with `CmdButton` is dropped under a prompt, which Task 4 narrowed to presses with no owner. Replace its lines 25-29

```go
// typing: the same parser, and a menu or a page stop treats it as typing. It
// also carries events.CmdButton, so world.processInput drops it if a prompt
// has opened by the time it runs, TryCommand skips the player's aliases for
// it. A press in a level that stays open also carries events.CmdButtonStay
// and is noted (buttons.NoteStay); processInput queues
```

with

```go
// typing: the same parser, and a menu or a page stop treats it as typing. It
// also carries events.CmdButton, so world.processInput drops it if a prompt
// has opened by the time it runs, and TryCommand skips the player's aliases
// for it. A choice press (pressChoice) also carries the object it answers
// (events.Input.Owner): processInput refuses it as stale when that object
// is no longer what the player is answering, and otherwise lets it answer
// an open prompt's question, as the typed line would (plan 3f decision C8).
// A press in a level that stays open also carries events.CmdButtonStay
// and is noted (buttons.NoteStay); processInput queues
```

Then replace the doc paragraph

```go
// While a prompt is open a press does nothing: a prompt takes the next typed
// line as its answer, and a button is never an answer (D13; prompt buttons
// come in plan 3f).
```

with

```go
// A choice (an answer of a talk, a prompt question or a page stop, which
// buttons.ResolveMenu knows) is resolved first and queued with the object it
// answers (pressChoice, plan 3f decision C9). While a prompt is open any
// other press does nothing: a prompt takes a typed line or its own choice as
// its answer, never a T, role or shortcut press (D13, R5), which does
// nothing. An id the player holds as nothing at all under a prompt (no
// movement, role, shortcut, level item or answer) is refused as stale, as a
// stale talk choice is, so the player sees the line and the deck comes back
// (plan 3f decision C88): an answer of an earlier question, whose ids the
// next question's replaced, or an item of a level the prompt's opening
// expired.
```

and the start of `pressButtonAs`:

```go
func pressButtonAs(u *users.UserRecord, id string, long bool) bool {
	if owner, line, ok := buttons.ResolveMenu(u.UserId, id); ok {
		return pressChoice(u, owner, line)
	}
	if u.GetPrompt() != nil {
		if _, moves := buttons.Resolve(u.UserId, u.Character.RoomId, id); !moves && buttons.Site(u.UserId, id) == `` {
			stalePress(u)
		}
		return false
	}
```

(`buttons.Resolve` answers the fixed T ids and the room's movement ids, `internal/buttons/buttons.go:142-150`; `buttons.Site` is `""` for an id the player holds as nothing, `internal/buttons/ids.go:234-257`. A T, role or shortcut press under a prompt stays silent, as today, `gmcp.ButtonPress.go:53-56`: those ids are still held. A level item's id is not: a prompt opening changes the state, which expires the open level, so a level press queued behind it finds `Site` `""` and reads as stale, the line and the reset, which is what an expired level's press gets in any state.)

(the rest unchanged). Add after `pressButtonAs`:

```go
// pressChoice queues line, the answer a choice the deck showed was issued
// with, bound to owner, the object it answers (plan 3f decisions C7 to C9).
// A choice whose owner is no longer what the player is answering is refused
// at once as any stale press is; world.processInput checks the owner again
// when the line runs, since a line queued ahead of it may change what is
// open. A long press on a choice is a tap (A20). The line passes the prompt
// gates because a choice answers the question it was issued for (R5).
func pressChoice(u *users.UserRecord, owner any, line string) bool {
	if owner != u.AnswerOwner() {
		stalePress(u)
		return false
	}
	return u.CommandAnswer(line, events.CmdTyped|events.CmdFromClient|events.CmdButton, owner)
}
```

- [ ] **Step 4: The deck after every input, on a menu change, and on a stale owner**

In `modules/gmcp/gmcp.Buttons.go`, `init`, add:

```go
	events.RegisterListener(events.MenuChanged{}, buttonsMenuChangedHandler)
	events.RegisterListener(events.ButtonStale{}, buttonStaleHandler)
	registerButtonsInputDoneListener()
```

Add to the header comment, after "...each of its presses once that press's line has run (events.ButtonLineDone, P1).":

```go
// The top is also checked after every line a deck player sends and whenever
// a menu or prompt opens or closes (plan 3f decision C11), so a talk list
// giving way to a card, a new question or a page stop reaches the client at
// once, not at the next round.
```

Replace the watcher's body inside `containButtons`:

```go
		containButtons(u.UserId, buttonsSiteTop, func() { refreshButtons(u, false) })
```

and `buttonsUpdateHandler`'s:

```go
	containButtons(evt.UserId, buttonsSiteTop, func() {
		if u := users.GetByUserId(evt.UserId); u != nil {
			refreshButtons(u, evt.Reset)
		}
	})
```

Update `buttonsWatchHandler`'s doc to "buttonsWatchHandler runs each round: for each deck connection, refreshButtons." Add after `buttonsUpdateHandler`:

```go
// refreshButtons sends u's top when it changed, or with reset when reset is
// asked or when u's open level was built in a state u has left (P2): that
// level expires now. The round watcher and every queued update share it, so
// a state change seen by an update after a line (plan 3f decision C11) goes
// out once, with reset, and the next round has nothing more to send.
func refreshButtons(u *users.UserRecord, reset bool) {
	if st, open := buttons.OpenLevelState(u.UserId); open && st != buttons.StateOf(u) {
		buttons.ExpireLevel(u.UserId)
		reset = true
	}
	sendButtons(u, reset)
}

// queueButtonsUpdate asks for userId's top when they are on a deck
// connection; the update merges per player while queued.
func queueButtonsUpdate(userId int) {
	u := users.GetByUserId(userId)
	if u == nil || !deckConnection(u.ConnectionId()) {
		return
	}
	events.AddToQueue(GMCPButtonsUpdate{UserId: userId})
}

// registerButtonsInputDoneListener registers buttonsInputDoneHandler as a
// Last listener, after hooks.Pager_ReplyEnd (a plain listener, registered
// later from main.go, goes before every Last one). The update it queues runs
// after every InputDone listener has returned in any case, so the top it
// builds sees the pages that line's reply was cut into.
func registerButtonsInputDoneListener() {
	events.RegisterListener(events.InputDone{}, buttonsInputDoneHandler, events.Last)
}

// buttonsInputDoneHandler checks a deck player's top once each of their
// lines has been handled (plan 3f decision C11): typed, a macro's piece or a
// button's press. inputDoneHandler skips lines with no seq, and a press's
// line has none, so this is its own listener.
func buttonsInputDoneHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.InputDone); ok && evt.UserId > 0 {
		queueButtonsUpdate(evt.UserId)
	}
	return events.Continue
}

// buttonsMenuChangedHandler checks a deck player's top when their first menu
// or prompt opens or their last one closes (C11), which a follow, a room
// change or a queued talk event can do outside any line of theirs.
func buttonsMenuChangedHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.MenuChanged); ok && evt.UserId > 0 {
		queueButtonsUpdate(evt.UserId)
	}
	return events.Continue
}

// buttonStaleHandler answers world.processInput's refusal of a choice whose
// object closed while its line waited (events.ButtonStale, plan 3f decision
// C8) as a stale press is answered at receipt: one line, and the deck reset.
func buttonStaleHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ButtonStale)
	if !ok || evt.UserId == 0 {
		return events.Continue
	}
	if u := users.GetByUserId(evt.UserId); u != nil {
		stalePress(u)
	}
	return events.Continue
}
```

(Check first: `events.ButtonStale` is Task 4's; if it carries more than `UserId`, nothing here reads it. `stalePress` queues `RoomExitsChanged` too, harmless after a choice; it keeps one refusal path for every stale press.)

- [ ] **Step 5: Run the tests**

Run: `go test ./modules/gmcp/ -count=1`
Expected: PASS (the whole package: the watcher tests now go through `refreshButtons`).

- [ ] **Step 6: Sabotage**

In `pressChoice`, change `if owner != u.AnswerOwner() {` to `if false {`. Run `go test ./modules/gmcp/ -run 'TestPressButton_AChoiceForAnOwnerNoLongerOpenIsStale' -count=1`: expect FAIL ("never queued": the input was queued). Restore. Then in `refreshButtons` delete the `if st, open := ...` block (three lines and its brace). Run `go test ./modules/gmcp/ -run 'TestButtonsUpdate_AStateChangeExpiresTheLevelAtOnce' -count=1`: expect FAIL at `Reset`. Restore both.

Then each of the three registrations added to `init`, one at a time (each test drives its event through `events.DoListeners`, so only the registration can answer it):
- Delete `events.RegisterListener(events.ButtonStale{}, buttonStaleHandler)`. Run `go test ./modules/gmcp/ -run 'TestButtonStale_RefusesAndResetsTheDeck' -count=1`: expect FAIL at `require.Len(t, msgs, 1)` (no refusal line). Restore.
- Delete `events.RegisterListener(events.MenuChanged{}, buttonsMenuChangedHandler)`. Run `go test ./modules/gmcp/ -run 'TestButtonsMenuChanged_ChecksTheDeck' -count=1`: expect FAIL at `runQueuedButtonUpdates` (0, not 1). Restore.
- In `pressButtonAs`'s prompt gate delete `stalePress(u)` (keep its `if` empty, or delete the `if` with it). Run `go test ./modules/gmcp/ -run 'TestPressButton_AStalePromptChoiceIsRefusedAsStale' -count=1`: expect FAIL at "the stale line". Restore. Then change the gate's inner condition `!moves && buttons.Site(u.UserId, id) == ``` to `true` (every press under a prompt refused as stale): expect the same test to FAIL at "a T press under a prompt stays silent" (the drained `RoomExitsChanged` lets the T press's stale line print; without that drain this sabotage would stay green). Restore.
- Delete `registerButtonsInputDoneListener()` from `init`. Run `go test ./modules/gmcp/ -run 'TestButtonsInputDone_ChecksTheDeckAfterEveryLine' -count=1`: expect FAIL at the first `runQueuedButtonUpdates` (0, not 1). Restore the exact line and re-run the package: PASS.

- [ ] **Step 7: Gate**

```bash
cd C:/tmp/dogmud-touch-3f
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ ./internal/buttons/ ./modules/gmcp/ -count=1
```

Expected: nothing from `gofmt`; `0 issues.`; every package `ok`.

- [ ] **Step 8: Commit**

```bash
git -C C:/tmp/dogmud-touch-3f add modules/gmcp/gmcp.ButtonPress.go modules/gmcp/gmcp.Buttons.go modules/gmcp/gmcp.Buttons_test.go modules/gmcp/gmcp.ButtonPress_test.go
git -C C:/tmp/dogmud-touch-3f commit -F - <<'EOF'
feat(touch): choice presses and the deck after every line

A choice on the deck resolves before the prompt gate and is queued with
the object it answers; one whose talk, question or page has gone is
refused as stale at once, and processInput's later refusal reads the
same; under a prompt, an answer of an earlier question is refused as
stale too (as is an item of a level the prompt expired), while a T
press stays silent. The deck is checked after every line a deck player sends and on
every menu change, so a card, a new question or a page stop reaches the
phone at once; a state change with a level open goes out once, with
reset (plan 3f C8, C9, C11).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 7: Guards 1 and 9 for the choice states, a talk's answer paging, and a fight closing the talk

Revised 2026-12-01 for the owner's rulings of 2026-11-30: ruling 1 (a choice shows its number unless it sits on a card; a pinned Leave keeps its word, C41), ruling 3 (a fight closes the talk on the deck too: a new guard, shown red by a named sabotage), ruling 4 (option A: a talk reply holding a list pages with Next and Topics; Topics is the pager's `q` and shows the list whole) and ruling 5 (Enter never leaves a talk). This task reads, never redefines, the names of Tasks 1, 2A, 3 and 5: `menu.Menu.NoEnter`, `menu.RenderParts`, `events.Message.Units`, `events.Message.Card`, `(*UserRecord).HoldReply(text string, units []int, card bool)`, `(*UserRecord).skipToLocked() string`, `PageStop.SkipTo` (read through `PageStopView()`), the deck words "Next", "Topics", "Choices", "Stop" and their arias "Next page", "Skip to the topics", "Skip to the choices", "Stop reading" (C71). Decision C72 (a list taller than a page offers Stop on its own pages, and its topic buttons once it is fully shown or stopped) gets its own guard here.

**Files:**
- Create: `internal/usercommands/touch_choices_guard_test.go`
- Modify: `modules/gmcp/gmcp.ButtonsCost_test.go` (imports; `costSides` 48-70; the two cost tests 82-120; new tests after `TestButtonsWatch_TheSendBoundCanFail`, 43-46)
- Modify: `modules/gmcp/gmcp.Buttons_test.go` (one new test after Task 6's `TestButtonsMenuChanged_ChecksTheDeck`)

- [ ] **Step 1: Write the guard 1 tests**

Create `internal/usercommands/touch_choices_guard_test.go`:

```go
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
// (EndReply). It returns page one, what the player reads first.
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
	require.NotContains(t, drained(user.UserId), "break off", "Leave ends the talk without a word")
}

// Guard 1: a card. Accept, Topics and Leave each resolve against the card
// and show as words (ruling 1); Accept takes the quest, Topics shows the
// list again, Leave ends the talk without a word and grants nothing; the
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
			require.Equal(t, "!1", choiceIn(t, choiceDeck(t, user, room), 1).Label, "the list's offer, as before")
			require.NotContains(t, questTokensFor(user.UserId), "7-start")
		}},
		{"Leave", "farewell", func(t *testing.T, user *users.UserRecord, _ *rooms.Room, out string) {
			require.False(t, user.HasOpenMenu(), "the deck's Leave ends the talk (D29)")
			require.NotContains(t, out, "break off", "without a word")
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
			require.Equal(t, "!1", offer.Label, "premise: the offer is first, marked")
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

// Guard 1, C71 with owner ruling 4: an offer whose pitch pages shows Next
// and Choices, the pager's q said as "Skip to the choices". Choices lands
// on the page showing the card's Accept (C86), and the card's own choices
// follow: Accept and Leave both reachable, Topics in the back slot.
func TestTouchGuard_AnOfferPitchPagesWithNextAndChoices(t *testing.T) {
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
	require.Equal(t, [2]string{"Choices", "Skip to the choices"}, [2]string{choices.Label, choices.Aria})

	line, ok := pressChoice(user, choices.Id)
	require.True(t, ok)
	require.Equal(t, `q`, line, "Choices is the pager's q")
	who, out := routeChoiceLine(user, line)
	require.Equal(t, `pager`, who)
	require.Contains(t, out, "Accept", "Choices lands on the page showing Accept (C86)")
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
// Choices skips to the page showing Accept, which shows Leave too; that page
// is the last, and the deck then shows the card's own choices (Topics,
// Accept, Leave), not Next and Stop.
func TestTouchGuard_ASidewaysCardKeepsAcceptAndLeaveOnOnePage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sidewaysPhone(t, user)

	// The card conversation.cardMenu builds (Task 2), with a two-line body.
	card := menu.Confirm("The Wolf Hunt", "Accept", "Leave")
	card.NoEnter = true
	card.Body = []string{"Wolves take a lamb each night.", "Bring three pelts to the gate."}
	card.Entries[1].Back, card.Entries[1].DeckLabel = true, "Topics"
	card.Entries = append(card.Entries, menu.Entry{Id: "farewell", Hidden: true, DeckLabel: "Leave"})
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
	require.Equal(t, "Choices", choices.Label, "a card lies ahead")
	line, ok := pressChoice(user, choices.Id)
	require.True(t, ok)
	who, out := routeChoiceLine(user, line)
	require.Equal(t, `pager`, who)
	require.Contains(t, out, "Accept", "Choices lands on the page showing Accept (C86)")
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
```

(Check first: `fixtureWith`, `offerFixture`, `drained`, `mustRoom` and `questTokensFor` are `conversation_talk_test.go:94-133`; `fixtureWith` seeds the registries itself and returns the undo, so these tests register it with `t.Cleanup(done)`. `uprightDeck` is `button_roundtrip_test.go:131`, `homeRoots` is `button_home_guard_test.go:44`. `TestOffer_PitchThenCardLeaveGrantsNothing` (`:189-208`) reads `questTokensFor` right after the card's answer; if Accept's token is not queued yet at that point, run `runTalkQueue(t, nil)` first and assert `user.Character.HasQuest("7-start")`, as `TestOffer_AcceptGrantsOnce` (`:223-241`) does. `talkReply` swaps the listeners for one `events.ProcessEvents` pass, as `runTalkQueue` does (`conversation_reshow_order_test.go:59-86`); `events.OpenReply` and `CloseReply` are `events.go:233, 242` and the hook it mirrors is `internal/hooks/Message_SendMessages.go:31-39` as Task 2A leaves it. Test user 1 is on an unregistered connection (1001, `usercommands_test.go:193`), so `PageSize = 10` sets the page size and `PagerWidth` falls back to `WrapWidth`; if a premise "the answer pages" fails, print `user.PageRows()` and the held text's line count before changing the fixture. `users.NewTestUser` sets the character's user id (`internal/users/test_helpers.go:111`) but builds no busy wiring, hence `WireBusyObservers` (`internal/characters/busy_observers.go:33-56`); `SetAggro` moves the combat phase machine (`internal/characters/engagement_storage.go:163-187`), whose observer calls `CheckMenuInterrupts`, which closes the talk with `menu.CloseCombat` and its line (`internal/menu/lines.go:25`).)

- [ ] **Step 2: Write the guard 9 tests and the fight on the wire**

In `modules/gmcp/gmcp.ButtonsCost_test.go` (imports: add `"fmt"`, `"github.com/GoMudEngine/GoMud/internal/menu"`, `"github.com/GoMudEngine/GoMud/internal/users"`), add after `TestButtonsWatch_TheSendBoundCanFail`:

```go
// choiceStates opens each choice state on a deck viewer (plan 3f): a talk
// list, a yes or no question, a question that wants typing, a page stop,
// and a talk's answer paging before its list (Next and Topics, ruling 4).
var choiceStates = map[string]func(t *testing.T, u *users.UserRecord){
	"a talk list of 14": func(t *testing.T, u *users.UserRecord) { openTestTalk(t, u, 14) },
	"a yes or no question": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("guild", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.AskConfirm("Leave the guild?", "Yes", "No")
	},
	"a question to type": func(t *testing.T, u *users.UserRecord) {
		p, ok := u.StartPrompt("rename", "")
		require.True(t, ok)
		t.Cleanup(u.ClearPrompt)
		p.Ask("What will you call it?", nil)
	},
	"a page stop": func(t *testing.T, u *users.UserRecord) {
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the reply pages")
	},
	"a talk's answer paging": func(t *testing.T, u *users.UserRecord) {
		openTestTalk(t, u, 3)
		u.PageSize = 10
		for i := 1; i <= 25; i++ {
			u.HoldReply(fmt.Sprintf("line %d\n", i), nil, false)
		}
		list := menu.Menu{Heading: "Talking with the Grave Wight", Leave: "Leave", NoEnter: true,
			Entries: []menu.Entry{{Id: "t1", Label: "Topic number 1"}}}
		text, units := menu.RenderParts(list, u.WrapWidth())
		u.HoldReply(text, units, false)
		u.EndReply()
		require.True(t, u.PagesWaiting(), "premise: the answer pages")
	},
}

// Guard 9 in the choice states (C10): the first round sends the choices,
// then idle rounds send nothing.
func TestButtonsWatch_AChoiceStateSendsOnceThenNothingWhileIdle(t *testing.T) {
	for name, open := range choiceStates {
		t.Run(name, func(t *testing.T) {
			viewer, _ := deckViewer(t, 60)
			open(t, viewer)
			watchRounds(1)
			require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "the choices go out")
			watchRounds(10)
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
		})
	}
}

// Guard 9 can fail in a choice state: a talk shown again every round is a
// new object with new ids (C10), so each round sends.
func TestButtonsWatch_TheChoiceIdleBoundCanFail(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 14)
	watchRounds(1)
	drainFrames(viewer.UserId)
	sends := 0
	for range 10 {
		openTestTalk(t, viewer, 14)
		watchRounds(1)
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	require.Equal(t, 10, sends)
}

// talkCostSides is guard 9's fixture in a choice state (plan 3f): a talk
// list of 14 topics on a deck reporting six characters a cell line; each
// topic shows its number (ruling 1). The check is costSides's; the build is
// the round's build in that state, which reuses the top held for the talk
// (C25).
func talkCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateDialogue, top.State, "premise")
	require.Len(t, top.Top, 15, "premise: 14 topics and Leave")
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}

// talkHeldTopAllocs is the most an idle round's build in a talk may
// allocate (guard 9, deterministic; C10, C25): the top held for the talk is
// returned as it is, so the build reads state under two locks and makes
// nothing. A rebuild (ChoiceView, 15 choices laid out, labels, ids) makes
// tens of allocations, so the bound fails at once if the held top is not
// reused.
const talkHeldTopAllocs = 4

// Guard 9 in a talk, deterministic: an idle round's build reuses the top
// held for the talk. The ratio subtests below measure the same build
// against the Room.Info check for timing; this bound is the one that fails
// when the held top is lost.
func TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	openTestTalk(t, viewer, 14)
	ctx := buttons.NewContext(viewer, room)
	require.Equal(t, buttons.StateDialogue, ctx.State, "premise")
	require.Len(t, buttons.BuildTop(ctx).Top, 15, "premise: the talk's top is built and held")
	allocs := testing.AllocsPerRun(100, func() { buttons.BuildTop(ctx) })
	t.Logf("a talk list's idle build: %.0f allocs/op (bound %d)", allocs, talkHeldTopAllocs)
	require.LessOrEqual(t, allocs, float64(talkHeldTopAllocs))
}

// costCases are guard 9's round builds measured against the Room.Info
// check: the free top with the real Interact, and a talk list (plan 3f).
// The two cost tests keep their names, so CI's "Buttons cost timing" step
// (its -run pattern names the timing test) runs both.
var costCases = map[string]func(t *testing.T) (check, build func()){
	"the free top":      costSides,
	"a talk list of 14": talkCostSides,
}
```

Replace the bodies of the two cost tests (names and docs kept; add to each doc: "Run for each of costCases."):

```go
func TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
			checkAllocs := testing.AllocsPerRun(100, check)
			buildAllocs := testing.AllocsPerRun(100, build)
			checkBytes := benchOp(check).AllocedBytesPerOp()
			buildBytes := benchOp(build).AllocedBytesPerOp()
			t.Logf("allocs/op: check %.0f, build %.0f, ratio %.2f", checkAllocs, buildAllocs,
				buildAllocs/math.Max(checkAllocs, 1))
			t.Logf("bytes/op: check %d, build %d, ratio %.2f", checkBytes, buildBytes,
				float64(buildBytes)/float64(max(checkBytes, 1)))
			require.LessOrEqual(t, buildAllocs, 2*math.Max(checkAllocs, 1), "allocations per op")
			require.LessOrEqual(t, buildBytes, 2*max(checkBytes, 1), "bytes per op")
		})
	}
}
```

```go
func TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck(t *testing.T) {
	skipTimingUnderRace(t)
	for name, sides := range costCases {
		t.Run(name, func(t *testing.T) {
			check, build := sides(t)
			best := math.Inf(1)
			for range 3 {
				c, b := benchOp(check), benchOp(build)
				ratio := float64(b.NsPerOp()) / float64(max(c.NsPerOp(), 1))
				t.Logf("check %d ns/op, build %d ns/op, ratio %.2f", c.NsPerOp(), b.NsPerOp(), ratio)
				best = math.Min(best, ratio)
			}
			t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
			require.LessOrEqual(t, best, 4.0)
		})
	}
}
```

In `modules/gmcp/gmcp.Buttons_test.go`, after Task 6's `TestButtonsMenuChanged_ChecksTheDeck` (its imports already carry `events`, `buttons` and Task 6's `refusal`), add:

```go
// Owner ruling 3 (2026-11-30) on the wire: a fight that begins during a talk
// closes it (the busy push, internal/users init), the close checks the deck
// at once (C11), and the deck sent is the fight's, with no choice in it; a
// talk button still on the phone is refused as stale and never queued.
func TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openTestTalk(t, viewer, 3)
	watchRounds(1)
	talk := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, talk, 1)
	require.Equal(t, buttons.StateDialogue, talk[0].(buttons.Top).State, "premise: the deck is the talk's")
	held := choiceAt(t, talk[0].(buttons.Top), 1).Id

	viewer.Character.WireBusyObservers() // NewTestUser builds no busy wiring
	startDeckFight(t, viewer)
	require.False(t, viewer.HasOpenMenu(), "the fight closes the talk")
	for _, mc := range events.DrainQueuedMenuChangedForTest(viewer.UserId) {
		events.DoListeners(mc) // as the queue delivers it: init's registration checks the deck
	}
	require.Equal(t, 1, runQueuedButtonUpdates(), "the close checks the deck at once")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	fight := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateCombat, fight.State)
	for _, b := range fight.Top {
		_, _, isChoice := buttons.ResolveMenu(viewer.UserId, b.Id)
		require.False(t, isChoice, "cell %d carries a choice id in a fight", b.Cell)
	}

	events.DrainQueuedMessagesForTest(viewer.UserId) // the break-off line
	require.False(t, pressButton(viewer, held), "a talk button pressed after the fight began")
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
}
```

(Check first: `deckViewer` seeds its viewer through `users.SeedUsersForTest` (`gmcp.RoomSight_test.go:55-59`), so the busy push's `users.GetByUserId` finds it; `startDeckFight` is `gmcp.Buttons_test.go:85-89` and moves the combat phase machine; `queuedInputs` is `gmcp.ButtonPress_test.go:17`; `refusal.StaleButtonLine` is `internal/refusal/button.go:7`; `openTestTalk` and `choiceAt` are Task 6's, and the MenuChanged listener the test reaches through `events.DoListeners` (`internal/events/listeners.go:277`) is the one Task 6 registers in `init`. For `TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop`, check first: run it with `-v` and read the logged count; it is expected at or near 0 (the held top's path reads `AnswerKind`, `AnswerOwner` and `heldChoice` under locks). If it logs above `talkHeldTopAllocs`, set the constant to the measured count and confirm item 5 of Step 4 still fails it by a wide margin (the rebuild adds about 30 allocations, measured on master by the blind review).)

- [ ] **Step 3: Run them**

Run:
```bash
cd C:/tmp/dogmud-touch-3f
go test ./internal/usercommands/ -run 'TestTouchGuard_' -count=1
go test ./modules/gmcp/ -run 'TestButtonsWatch_|TestButtons_AFightClosesTheTalk' -count=1 -v
go test -run "^TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck$" -count=1 -timeout 300s ./modules/gmcp/
```
Expected: PASS (the fight guards hold behaviour master already has plus Task 5's combat top; Step 4 item 6 shows each can fail); the `-v` log shows the talk list's idle build count against `talkHeldTopAllocs` and both cost subtests with their ratios (record the talk list's in the commit message); the third command (CI's timing step, verbatim from `.github/actions/codegen-and-test/action.yml:86-88`) runs both subtests.

- [ ] **Step 4: Sabotage**

1. Guard 1, a press lands on its topic: in `internal/buttons/choices.go`, `buildChoice`, change the line `c.add(choiceButton(ch, cell, card || pinned, cellChars), ch.Line)` to `c.add(choiceButton(ch, cell, card || pinned, cellChars), ch.Line+"0")` (topic 1's button then answers "10"). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ATalkListOf14' -count=1`: expect FAIL at "topic 1: the press landed on its topic". Restore.
2. Guard 1, the stale question: the guard's own `pressChoice` mirrors the owner check, so break production instead: in `internal/buttons/choices.go`, `choiceIds`, replace the whole function body with `return IssueMenu(userId, nil, lines)` (every id bound to no object). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ATwoQuestionPrompt' -count=1`: expect FAIL at the first `pressChoice` ("require.True ok"). Restore.
3. Guard 6 no-trip: in `internal/buttons/level.go`, `Press`, add inside the switch before the final `return PressResult{}`: `case entryMenu: return PressResult{Line: "1", OK: true}`. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ChoicesHaveNoCommandHome' -count=1`: expect FAIL (`homeRoots` not empty). Restore.
4. Guard 9, idle sends: in `choiceIds`, change `slices.Equal(h.menu.choice.lines, lines)` to `false` and in `choiceTop` change `ok {` after `heldChoice(...)` to `ok && false {`. Run `go test ./modules/gmcp/ -run 'TestButtonsWatch_AChoiceStateSendsOnceThenNothingWhileIdle' -count=1`: expect FAIL in every subtest but "a question to type" (it has no ids, so its signature does not move; that subtest's can-fail is the note: change `c.note = noteTypeYourAnswer` in `buildChoice` to `c.note = noteTypeYourAnswer + strconv.Itoa(util.Rand(1000))`, and add `"github.com/GoMudEngine/GoMud/internal/util"` to `choices.go`'s imports for it (`choices.go` imports `strconv` but never `util`; `util.Rand` is `internal/util/util.go:210`); expect FAIL there). Restore everything, the import included.
5. Guard 9, allocations: with only the `heldChoice` sabotage of item 4 applied (`ok && false`), run `go test ./modules/gmcp/ -run 'TestButtonsWatch_ATalkListsIdleBuildReusesItsHeldTop' -count=1 -v`. Expected: FAIL (the log shows tens of allocations against the bound of `talkHeldTopAllocs`: each round then calls `ChoiceView` and lays out 15 choices). This deterministic bound is the guard's can-fail proof for the held top. The ratio subtest `TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck/a_talk_list_of_14` stays for the timing comparison but cannot be shown red by this sabotage (the blind review measured its bound on master at about 74 allocations and 11.9 KB, which the extra 30 stay under), so it is not a can-fail proof. Restore.
6. Ruling 3, a fight closes the talk: in `internal/users/userrecord.menu.go`, `init` (27-33), replace `u.CheckMenuInterrupts()` with `_ = u` (the push reaches no one). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AFightClosesTheTalkOnTheDeckToo' -count=1` and `go test ./modules/gmcp/ -run 'TestButtons_AFightClosesTheTalk' -count=1`: expect each to FAIL at "the fight closes the talk". Restore the exact line. Then in `modules/gmcp/gmcp.Buttons.go`, `init`, delete `events.RegisterListener(events.MenuChanged{}, buttonsMenuChangedHandler)` (Task 6). Run `go test ./modules/gmcp/ -run 'TestButtons_AFightClosesTheTalk' -count=1`: expect FAIL at "the close checks the deck at once". Restore the exact line.
7. Ruling 4, Topics while the list lies ahead: in `internal/users/userrecord.pager.go`, make `skipToLocked` return `""` at once (Task 2A). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ATalkAnswerPages|TestTouchGuard_NextPagesTheAnswer' -count=1`: expect FAIL at the Topics label (the deck shows Stop) in both. Restore.
7b. C72, Stop on a list's own pages: in `skipToLocked` (Task 2A), change `u.pager.list < u.pager.next` to `u.pager.list < 0` (Task 2A's own sabotage (g) form: a list page counts as ahead even once shown). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AListTallerThanAPageOffersStopOnItsOwnPages' -count=1`: expect both subtests to FAIL at "the list's own page ... offers Stop" (the deck offers Topics there). Restore the exact comparison.
7c. C71, Choices before a card on a real talk: in `internal/pager/pager.go`'s `SkipTo` (Task 2A) delete the `if p.Card { skip = SkipChoices }` block (Task 2A's sabotage (i)). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AnOfferPitchPagesWithNextAndChoices' -count=1`: expect FAIL at the Choices label (the deck says Topics). Restore. Then in `internal/users/userrecord.menu.go`, `OpenMenu` (Task 2A), pass `false` in place of `card` to `sendMenuText` (the card's flag never reaches the pager): expect the same FAIL. Restore.
7d. C98, a card's entries never split: in `internal/menu`'s `RenderParts` (Task 2A), make a card's units what a talk list's are (one unit per entry, the footer with the last) in place of C98's two. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ASidewaysCardKeepsAcceptAndLeaveOnOnePage' -count=1`: expect FAIL at "Choices lands on the page showing Accept (C86)" (a two-entry card under C46 is also two units, `[6, 3]`, so the premises pass; Accept ends the 7-row page that unit fills, and Leave with the footer goes to the next page, where the skip lands). Restore.
8. Ruling 4, the list never splits: in `internal/pager/pager.go`, `Cut` (Task 2A), delete the flush check `if c.rows > 0 && c.rows+rowsOf(p.Lines, width) > c.size { c.flush() }` (three lines with its comment; Task 2A's sabotage (b)). A list that does not fit the rows left under the answer then starts there and breaks between its units onto the next page. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_NextPagesTheAnswer' -count=1`: expect FAIL at "page N" of the `NotContains` loop (the list's heading, "Talking with", on a page before the last) or at a part missing from the last page. If it passes, the answer's last page had room for the whole list: lengthen `longAnswerYAML`'s repeat until the last answer page has fewer free rows than the list's lines, re-run, and record the count. Restore.

Re-run Step 3's commands: PASS.

- [ ] **Step 5: Gate**

```bash
cd C:/tmp/dogmud-touch-3f
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ ./internal/buttons/ ./internal/usercommands/ ./modules/gmcp/ -count=1
```

Expected: nothing from `gofmt`; `0 issues.`; every package `ok`.

- [ ] **Step 6: Commit**

```bash
git -C C:/tmp/dogmud-touch-3f add internal/usercommands/touch_choices_guard_test.go modules/gmcp/gmcp.ButtonsCost_test.go modules/gmcp/gmcp.Buttons_test.go
git -C C:/tmp/dogmud-touch-3f commit -F - <<'EOF'
test(touch): guards 1 and 9 for the choice states, paging and a fight

Guard 1 now covers a talk list of 14 topics (every press lands on its
topic, each shows its number, Leave ends the talk without a word), a card
(Accept, Topics and Leave each resolve; the list's 1 never accepts it), a
two-question prompt (a question-1 press is refused at question 2), a page
stop (a stale Next never pages a later reply) and a talk's answer paging
(Next and Topics; Topics shows the list whole; Enter keeps the talk), an
offer whose pitch pages (Next and Choices; Choices lands on the card,
whose Accept and Leave answer it; C71), a sideways card taller than a
page (Accept and Leave on one page, then the card's own choices; C98); a
list taller than a page offers Stop on its own pages and its topics once
shown or stopped (C72). A
fight closes the talk and the deck shows the fight, its talk buttons
stale (owner ruling 3). Guard 6 is shown not to trip on choices. Guard 9
sends once and then nothing across idle rounds in each choice state,
bounds a talk list's idle build at a fixed allocation count (the held top
reused), and measures a talk list's round build against the Room.Info check beside the
free top (the measured ratios go in the PR body, Task 12).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 8: Client: drawing the choice states, pins and paging, the note (C2, C3, C13, C14, C15, C19 to C24); guard 8 and guard 4

Revised 2026-12-01 for the owner's rulings of 2026-11-30. Ruling 1 (numbers everywhere but a card) needs no client code: the client has no fit logic of its own and never had any; it draws the server's `label` as it comes (`srvCell`, `touchdeck.js:739-745`; `render`, `:584-587`), so only the test fixtures change, to send what Task 5 now sends (a yes or no question's answers as `1` and `2`). Ruling 4 adds the pages state in a talk: Next and a skip button, an ordinary choice (`kind: command`, line `q`), never the card's back-slot Topics. Its word follows what the skip shows (decision C71, which replaces C43): "Topics" (aria "Skip to the topics") when the reply holds a talk list, "Choices" (aria "Skip to the choices") when it holds a card's Accept and Leave. The client draws both with no new code, and the rows below pin that.

**Files:**
- Create: `tools/jstest/touchdeck-choices.test.js`
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (header 11-21; `tap` 339-347 and 372-382; `classOf` 500-509; `render` 553-559; `focusAfter` 609; `buttonsIn` 692-698; `levelCells` 747-771; `deckCells` 773-796; `patch` 809; exports 821-835)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (the Back/More ring rules 356-376; after `.deck-held` 422)
- Modify: `tools/jstest/touchdeck-buttons.test.js` (191-192, 266-267; skeleton problem 1)
- Modify: `tools/jstest/touch-targets.test.js` (208; skeleton problem 7)
- Modify: `tools/jstest/webclient-colours.test.js` (before the final `console.log`, 150)

- [ ] **Step 1: Write the failing tests**

Create `tools/jstest/touchdeck-choices.test.js`:

```js
// touchdeck-choices.test.js: the deck's choice states (touch arc spec 3
// section 8, plan 3f, #779, #976): a prompt question's answers, a long
// reply's Next and Stop, a talk's answer paging (Next and Topics, owner
// ruling 4), a talk's topics and a card, drawn from Char.Buttons alone;
// guard 8's rows for them, guard 4's "paging keeps Leave's cell", and the
// Map tab per state (D31, C15). Pure functions of touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-choices.test.js
'use strict';

var path = require('path');
var TD = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    // A value that never arrived (undefined) never passes.
    if (g !== undefined && g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

var PHONE = TD.shape(344, 600, true, false);   // 2 by 6 at 48px
var SIDE = TD.shape(0, 300, true, true);       // 5 by 3, Menu in cell 14
var T0 = 10000;
var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function ex(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
var tower = TD.moves({ num: 5243, dark: false, exitsv2: { west: ex('compass', 'm4'), shrine: ex('named', 'x1') }, moves: MOVES, darkmarks: {} }, '');

// A choice as Char.Buttons sends it in a choice state (plan 3f Task 5):
// cell is its place in the list from 1; a kind back choice takes cell 0.
// Every fixture below is what Task 5's choiceTop sends under owner ruling 1
// (a card's choices as words, a pinned Leave as its word, every other choice
// as its number with its marker's sign, the words in the aria): the card is
// TestChoiceTop_ACardHasTopicsInTheBackSlotAndAPinnedLeave's top (Topics 0,
// Accept 1, Leave 2: the gap closed, C23; arias per C29); the page stop is
// TestChoiceTop_PagesShowNextAndStop's (Stop is not pinned); the talk's
// page stop is TestChoiceTop_PagesBeforeTheTopicsShowNextAndTopics's (Topics
// a plain command in cell 2, its line the pager's q); a card's page stop
// carries Choices in that cell instead (C71). Check the two Task 5 test
// names against the revised Task 5 before pasting.
function choice(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, kind: 'command', home: 'fixed', dim: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
// A talk list of n numbered topics and its Leave, pinned (C3); ids from base.
function talk(n, base) {
    var top = [], i;
    for (i = 1; i <= n; i++) top.push(choice('b' + (base + i), i, String(i), { aria: i + '. Topic ' + i }));
    top.push(choice('b' + (base + 99), n + 1, 'Leave', { pin: true, aria: (n + 1) + '. Leave' }));
    return { state: 'dialogue', top: top, reset: false };
}
var CARD = { state: 'dialogue', reset: false, top: [
    choice('b2001', 0, 'Topics', { kind: 'back', aria: '2. Topics' }),
    choice('b2002', 1, 'Accept', { aria: '1. Accept' }),
    choice('b2003', 2, 'Leave', { pin: true, aria: 'Leave' })] };
var YESNO = { state: 'prompt', reset: false, top: [choice('b3001', 1, '1', { aria: '1. Yes' }), choice('b3002', 2, '2', { aria: '2. No' })] };
var TYPE = { state: 'prompt', reset: false, top: [], note: 'Type your answer' };
var PAGES = { state: 'pages', reset: false, note: 'Page 1 of 3', top: [
    choice('b4001', 1, 'Next', { aria: 'Next page' }), choice('b4002', 2, 'Stop', { aria: 'Stop reading' })] };
var PAGES_TALK = { state: 'pages', reset: false, note: 'Page 1 of 3', top: [
    choice('b4101', 1, 'Next', { aria: 'Next page' }), choice('b4102', 2, 'Topics', { aria: 'Skip to the topics' })] };
var PAGES_CARD = { state: 'pages', reset: false, note: 'Page 1 of 2', top: [
    choice('b4201', 1, 'Next', { aria: 'Next page' }), choice('b4202', 2, 'Choices', { aria: 'Skip to the choices' })] };

// The deck holding msg at page, as dashboard.js applyDeck draws it.
function at(msg, page) { return TD.stateWith(TD.buttonsIn(TD.deckStart(), msg, 0), { page: page || 0 }); }
function draw(msg, s, page) { return TD.deckCells(tower, s, at(msg, page)); }
function labels(list) { return list.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
function isLeave(c) { return c.kind === 'srv' && c.label === 'Leave'; }
function E(n) { return Array(n).fill('empty'); }
function nums(a, b) { var r = [], i; for (i = a; i <= b; i++) r.push(String(i)); return r; }

// --- the talk list (section 5; the approved mockup's option A) ---------------

check('a talk of three: Back\'s cell empty, the numbers, Leave right after them',
    labels(draw(talk(3, 1000), PHONE)), ['empty', '1', '2', '3', 'Leave'].concat(E(7)));
var marked = { state: 'dialogue', reset: false, top: [
    choice('b1', 1, '!1', { aria: '1. The wolf totem, a quest offered' }), choice('b2', 2, '?2', { aria: '2. The lost purse, a quest to hand in' }),
    choice('b3', 3, '3', { dim: true, aria: '3. Why do your bones rattle?' }), choice('b4', 4, 'Leave', { pin: true, aria: '4. Leave' })] };
var mc = draw(marked, PHONE);
check('ruling 1: the marked number as the server sends it, the words in aria',
    [mc[1].label, mc[1].aria, mc[2].label], ['!1', '1. The wolf totem, a quest offered', '?2']);
check('C5: a heard topic is drawn dim and still presses', [mc[3].dim, TD.tap(at(marked), mc[3], T0, false, {}).send], [true, 'b3']);
check('the T and the exits button are gone: the choices replace them (C15)',
    draw(talk(3, 1000), PHONE).some(function (c) { return c.kind === 'move' || c.kind === 'other'; }), false);

// --- guard 4: paging keeps Leave's cell (C3) ---------------------------------

check('the guard can fail: ten topics and Leave fill the eleven cells, no More, Leave last',
    labels(draw(talk(10, 1000), PHONE)), ['empty'].concat(nums(1, 10), ['Leave']));
var long0 = draw(talk(14, 1000), PHONE, 0), long1 = draw(talk(14, 1000), PHONE, 1);
check('fourteen topics upright, page one: nine numbers, Leave, More',
    labels(long0), ['empty'].concat(nums(1, 9), ['Leave', 'page']));
check('page two: the last five, empty cells, Leave, More',
    labels(long1), ['empty'].concat(nums(10, 14), E(4), ['Leave', 'page']));
check('guard 4: Leave keeps its cell on every page', [long0.findIndex(isLeave), long1.findIndex(isLeave)], [10, 10]);
check('More cycles back to page one', labels(draw(talk(14, 1000), PHONE, 2))[1], '1');
var side0 = draw(talk(14, 1000), SIDE, 0), side1 = draw(talk(14, 1000), SIDE, 1);
check('sideways: Leave beside More, More beside Menu (section 5)',
    [side0[12].label, side0[13].kind, side0[14].kind, side1[12].label], ['Leave', 'page', 'menu', 'Leave']);
check('sideways page two: the last three', labels(side1).slice(1, 4), ['12', '13', '14']);
check('twelve topics and Leave fill the side column up to Menu, never over it',
    labels(draw(talk(12, 1000), SIDE)).slice(12), ['12', 'Leave', 'menu']);

// --- the card (D29) and a prompt with choices --------------------------------

var card = draw(CARD, PHONE);
check('a card: Topics in Back\'s cell, Accept, Leave (the mockup)', labels(card), ['Topics', 'Accept', 'Leave'].concat(E(9)));
check('Topics wears Back\'s shape but is a press, never the client\'s Back',
    [card[0].kind, card[0].backShape, card[0].id, card[0].aria], ['srv', true, 'b2001', '2. Topics']);
var yn = draw(YESNO, PHONE);
check('ruling 1: a yes or no question shows its numbers after the empty first cell, no Back (section 5)',
    labels(yn), ['empty', '1', '2'].concat(E(9)));
check('ruling 1: the answers\' words are in the aria', [yn[1].aria, yn[2].aria], ['1. Yes', '2. No']);

// --- free text (D28, C13) and the pager's stop (#976, C14) -------------------

var typing = draw(TYPE, PHONE);
check('a free-text question: the note across the first row, every other cell greyed',
    [typing.length, typing[0], typing.slice(1).every(function (c) { return c.kind === 'empty' && c.held === true; })],
    [7, { kind: 'note', text: 'Type your answer', span: 6 }, true]);
var typingSide = draw(TYPE, SIDE);
check('sideways: the note across row one, Menu still last and live (D28)',
    [typingSide.length, typingSide[0].span, typingSide[typingSide.length - 1].kind], [13, 3, 'menu']);
var waitingQ = draw({ state: 'prompt', reset: false, top: [] }, PHONE);
check('a prompt with nothing pending: greyed, no note', [waitingQ.length, waitingQ.every(function (c) { return c.kind === 'empty' && c.held; })], [12, true]);
var pg = draw(PAGES, PHONE);
check('pages: Next, Stop, then the page count to the end of the row',
    [labels(pg).slice(0, 3), pg[3], pg.length], [['empty', 'Next', 'Stop'], { kind: 'note', text: 'Page 1 of 3', span: 3 }, 10]);
check('pages: the cells after the note are plain empty cells, not greyed', pg.slice(4).every(function (c) { return c.kind === 'empty' && !c.held; }), true);
check('pages sideways: the count takes row two', [draw(PAGES, SIDE)[3].kind, draw(PAGES, SIDE)[3].span], ['note', 3]);

// --- a talk's answer paging (owner ruling 4, option A) -----------------------

var pt = draw(PAGES_TALK, PHONE);
check('ruling 4: a talk\'s answer pages with Next, Topics, then the page count',
    [labels(pt).slice(0, 3), pt[3], pt.length], [['empty', 'Next', 'Topics'], { kind: 'note', text: 'Page 1 of 3', span: 3 }, 10]);
check('ruling 4: Topics here is an ordinary choice in cell 2: no Back ring, its words in the aria',
    [pt[2].kind, pt[2].backShape, pt[2].choice, pt[2].aria, pt[0].kind], ['srv', false, true, 'Skip to the topics', 'empty']);
var ptSt = TD.buttonsIn(TD.deckStart(), PAGES_TALK, T0);
var toList = TD.tap(ptSt, TD.deckCells(tower, PHONE, ptSt)[2], T0 + 600, false, {});
check('ruling 4: Topics sends its id and waits for the next deck (C19)',
    [toList.send, toList.stayUntil], ['b4102', T0 + 600 + TD.OPEN_TIMEOUT_MS]);
var listIn = TD.buttonsIn(TD.afterTap(ptSt, toList), talk(3, 1000), T0 + 900);
check('ruling 4: the list arriving (a state change) holds every cell and ends the wait',
    [listIn.level, listIn.page, listIn.stayUntil, listIn.guardUntil], ['top', 0, 0, T0 + 900 + TD.DOUBLE_TAP_MS]);
check('ruling 4: so a quick second tap never lands on topic 2',
    TD.tap(listIn, TD.deckCells(tower, PHONE, listIn)[2], T0 + 1000, false, {}).send, '');
var pc = draw(PAGES_CARD, PHONE);
check('C71: a card\'s pitch pages with Next, Choices, then the page count',
    [labels(pc).slice(0, 3), pc[3]], [['empty', 'Next', 'Choices'], { kind: 'note', text: 'Page 1 of 2', span: 3 }]);
check('C71: Choices is an ordinary choice too: no Back ring, its words in the aria',
    [pc[2].kind, pc[2].backShape, pc[2].choice, pc[2].aria], ['srv', false, true, 'Skip to the choices']);
var pcSt = TD.buttonsIn(TD.deckStart(), PAGES_CARD, T0);
var toCard = TD.tap(pcSt, TD.deckCells(tower, PHONE, pcSt)[2], T0 + 600, false, {});
var cardAfterSkip = TD.buttonsIn(TD.afterTap(pcSt, toCard), CARD, T0 + 900);
check('C71: Choices sends its id; the card arriving holds every cell, so a quick tap never accepts',
    [toCard.send, TD.tap(cardAfterSkip, TD.deckCells(tower, PHONE, cardAfterSkip)[1], T0 + 1000, false, {}).send], ['b4202', '']);

// --- guard 8: the protocol in a choice state (section 6, C19, C20) -----------

var st = TD.buttonsIn(TD.deckStart(), talk(3, 1000), T0);
var one = TD.deckCells(tower, PHONE, st)[1];
check('the talk arrives: the top, the hold', [st.level, st.guardUntil], ['top', T0 + TD.DOUBLE_TAP_MS]);
check('a tap inside the hold does nothing', TD.tap(st, one, T0 + 100, false, {}).send, '');
var press = TD.tap(st, one, T0 + 600, false, {});
check('C19: a choice sends its id, opens nothing, and waits for the next deck',
    [press.send, press.level, press.open, press.stayUntil], ['b1001', 'top', null, T0 + 600 + TD.OPEN_TIMEOUT_MS]);
var waiting = TD.afterTap(st, press);
check('C19: a second tap before the next deck sends nothing (one tap, one answer)', TD.tap(waiting, one, T0 + 700, false, {}).send, '');
check('C19: Menu still works during the wait', TD.tap(waiting, { kind: 'menu' }, T0 + 700, false, {}).menu, true);
var cardIn = TD.buttonsIn(waiting, CARD, T0 + 800);
check('C20: the card replacing the list is a deck replacement: the hold, page one, the wait over',
    [cardIn.guardUntil, cardIn.page, cardIn.stayUntil], [T0 + 800 + TD.DOUBLE_TAP_MS, 0, 0]);
var accept = TD.deckCells(tower, PHONE, cardIn)[1];
check('C20: so a quick second tap on 1 never accepts the card', TD.tap(cardIn, accept, T0 + 900, false, {}).send, '');
check('after the hold Accept presses', TD.tap(cardIn, accept, T0 + 1400, false, {}).send, 'b2002');
// C20's hold alone: cardIn above came over a press's wait (C19), which
// refuses a quick tap by itself. A card arriving over a list nobody pressed
// (st, no stay wait) leaves only the hold to refuse it.
var cardOverSt = TD.buttonsIn(st, CARD, T0 + 800);
check('C20 alone: the card holds every cell with no choice wait in play',
    [cardOverSt.guardUntil, cardOverSt.stayUntil], [T0 + 800 + TD.DOUBLE_TAP_MS, 0]);
check('C20 alone: a tap on 1 inside that hold accepts nothing',
    TD.tap(cardOverSt, TD.deckCells(tower, PHONE, cardOverSt)[1], T0 + 900, false, {}).send, '');
var paged = TD.stateWith(TD.buttonsIn(TD.deckStart(), talk(14, 1000), T0), { page: 1 });
var resent = TD.buttonsIn(paged, talk(14, 1000), T0 + 3000);
check('C20: the same choices again (an idle re-send) keep the page and set no hold', [resent.page, resent.guardUntil], [1, T0 + TD.DOUBLE_TAP_MS]);
var reshown = TD.buttonsIn(paged, talk(14, 6000), T0 + 3000);
check('C20: a list re-shown with as many choices (new ids) holds and keeps its page', [reshown.page, reshown.guardUntil], [1, T0 + 3000 + TD.DOUBLE_TAP_MS]);
check('C20: a list of another length starts at page one', TD.buttonsIn(paged, talk(13, 6000), T0 + 3000).page, 0);
check('C20: the next page of a reply (a new note) is a new deck too',
    TD.buttonsIn(TD.buttonsIn(TD.deckStart(), PAGES, T0), TD.stateWith(PAGES, { note: 'Page 2 of 3' }), T0 + 3000).guardUntil, T0 + 3000 + TD.DOUBLE_TAP_MS);
check('C20: a talk\'s next page, Topics still offered, is a new deck too',
    TD.buttonsIn(TD.buttonsIn(TD.deckStart(), PAGES_TALK, T0), TD.stateWith(PAGES_TALK, { note: 'Page 2 of 3' }), T0 + 3000).guardUntil, T0 + 3000 + TD.DOUBLE_TAP_MS);
var freed = TD.buttonsIn(waiting, { state: 'free', top: [], reset: false }, T0 + 900);
check('leaving the talk (a state change) goes to the top and ends the wait', [freed.level, freed.stayUntil, freed.guardUntil], ['top', 0, T0 + 900 + TD.DOUBLE_TAP_MS]);

var many = at(talk(14, 1000));
check('More turns the page with a hold', [TD.tap(many, { kind: 'page' }, T0, false, {}).page, TD.tap(many, { kind: 'page' }, T0, false, {}).guardUntil], [1, T0 + TD.DOUBLE_TAP_MS]);
check('queue full: More still turns the page (it sends nothing)', TD.tap(many, { kind: 'page' }, T0, false, { queueFull: true }).page, 1);
check('queue full: a choice is a press, refused', TD.tap(st, one, T0 + 600, false, { queueFull: true }).send, '');
check('queue full: Topics is a press too, refused', TD.tap(cardIn, TD.deckCells(tower, PHONE, cardIn)[0], T0 + 1400, false, { queueFull: true }).send, '');
check('queue full: a talk\'s Topics at a page stop is refused as well', TD.tap(ptSt, TD.deckCells(tower, PHONE, ptSt)[2], T0 + 600, false, { queueFull: true }).send, '');
check('mode dead: no choice presses (P6)', TD.tap(st, one, T0 + 600, false, { dead: true }).send, '');
check('mode dead: Menu still works', TD.tap(st, { kind: 'menu' }, T0 + 600, false, { dead: true }).menu, true);
var held = TD.tap(st, one, T0 + 600, true, {});
check('a long press on a choice is a tap', [held.send, held.long], ['b1001', false]);

// --- drawing -----------------------------------------------------------------

function El(tag) {
    var props = {};
    this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false;
    this.style = { setProperty: function (k, v) { props[k] = v; }, getPropertyValue: function (k) { return props[k] || ''; } };
}
El.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
El.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };

var cardEl = new El('div');
TD.render(cardEl, card, fakeDoc);
var topicsCls = cardEl.children[0].className.split(' ');
check('Topics: Back\'s ring as a press (deck-choice-back, never deck-back, so a full queue greys it)',
    [topicsCls.indexOf('deck-choice-back') >= 0, topicsCls.indexOf('deck-back'), cardEl.children[0].getAttribute('aria-label'), cardEl.children[0].disabled],
    [true, -1, '2. Topics', false]);
check('its label is the server\'s word (the corner mark is CSS)', cardEl.children[0].children[0].textContent, 'Topics');
var ptEl = new El('div');
TD.render(ptEl, pt, fakeDoc);
check('ruling 4: a page stop\'s Topics is drawn as a plain choice, no Back ring',
    [ptEl.children[2].className.split(' ').indexOf('deck-choice-back'), ptEl.children[2].getAttribute('aria-label'), ptEl.children[2].children[0].textContent],
    [-1, 'Skip to the topics', 'Topics']);
var noteEl = new El('div');
TD.render(noteEl, typing, fakeDoc);
var noteP = noteEl.children[0];
check('the note is words across its span, not a button',
    [noteEl.children.length, noteP.tagName, noteP.className, noteP.textContent, noteP.style.getPropertyValue('grid-column'), noteP.getAttribute('data-cell')],
    [7, 'P', 'deck-note', 'Type your answer', 'span 6', null]);
check('a greyed cell is a held slot', noteEl.children[1].className, 'deck-slot deck-held');
check('focus never lands on the note: the first live button takes it', TD.focusAfter(pg, 3, 'top', 'top'), 1);
var pgEl = new El('div');
TD.render(pgEl, pg, fakeDoc);
var nextEl = pgEl.children[1], note1 = pgEl.children[3];
TD.patch(pgEl, draw(TD.stateWith(PAGES, { note: 'Page 2 of 3' }), PHONE), fakeDoc);
check('D12: a patch keeps Next\'s element and swaps the note whole, span and all',
    [pgEl.children[1] === nextEl, pgEl.children[3] === note1, pgEl.children[3].textContent, pgEl.children[3].style.getPropertyValue('grid-column')],
    [true, false, 'Page 2 of 3', 'span 3']);

// --- the Map tab per state (D31, C15) -----------------------------------------

var mapS = TD.mapShape(PHONE, false);
function mapAt(msg) { return TD.mapCells(tower, mapS, at(msg)); }
function ways(list) { return list.filter(function (c) { return c.kind === 'move' || c.kind === 'other' || c.kind === 'dark'; }); }
function heldAll(list) { return ways(list).length > 0 && ways(list).every(function (c) { return c.held === true; }); }
function heldAny(list) { return ways(list).some(function (c) { return !!c.held; }); }
check('C15: under a free-text question the Map tab\'s T and exits button hold', heldAll(mapAt(TYPE)), true);
check('C15: under a question with choices too', heldAll(mapAt(YESNO)), true);
check('C15: while pages wait the T is live (a move ends the paging, as typing does)', heldAny(mapAt(PAGES)), false);
check('C15: while a talk\'s answer pages the T is live too', heldAny(mapAt(PAGES_TALK)), false);
check('C15: in a talk the T is live (a move breaks off the talk, as typing does)', heldAny(mapAt(talk(3, 1000))), false);
check('C15: free, as before', heldAny(mapAt({ state: 'free', top: [], reset: false })), false);
check('the Map tab never draws the choices', mapAt(talk(3, 1000)).some(function (c) { return c.kind === 'srv' || c.kind === 'note'; }), false);
var heldWest = mapAt(TYPE).filter(function (c) { return c.dir === 'west'; })[0];
check('C24: a held arrow takes no tap', TD.tap(at(TYPE), heldWest, T0, false, {}).send, '');
check('C24: nor does a held Dark tile (its look would answer the question)', TD.tap(at(TYPE), { kind: 'dark', held: true }, T0, false, {}).typed, '');
check('the hold check can fail: the same arrow in a talk walks',
    TD.tap(at(talk(3, 1000)), mapAt(talk(3, 1000)).filter(function (c) { return c.dir === 'west'; })[0], T0, false, {}).send, 'm4');

process.exit(failures ? 1 : 0);
```

Edit `tools/jstest/touchdeck-buttons.test.js` (skeleton problem 1). Old (191-192):

```js
var prompt = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'prompt', top: [], reset: false }, 0));
check('a prompt: the T held (D31)', prompt[6].held, true);
```

New:

```js
var promptSt = TD.buttonsIn(TD.deckStart(), { state: 'prompt', top: [], reset: false }, 0);
check('a prompt: its choices replace the T on the deck (plan 3f C15)', kinds(TD.deckCells(tower, PHONE, promptSt)).indexOf('west'), -1);
var prompt = TD.mapCells(tower, TD.mapShape(PHONE, false), promptSt);
check('a prompt: the Map tab\'s T held (D31)', prompt.filter(function (c) { return c.kind === 'move'; }).every(function (c) { return c.held; }), true);
```

Old (266-267):

```js
var heldEl = new El('div');
TD.render(heldEl, [prompt[6]], fakeDoc);
```

New (west is the lit arrow, so only the hold can disable it):

```js
var heldEl = new El('div');
TD.render(heldEl, [prompt.filter(function (c) { return c.dir === 'west'; })[0]], fakeDoc);
```

(`kinds` is the file's own helper, `touchdeck-buttons.test.js:182`: a move cell reads as its direction.)

Edit `tools/jstest/touch-targets.test.js`. Its `LABELLED` list (196) stays as it is: `.deck-choice-back` is only ever added to a `.deck-srv` button (`classOf`), which `LABELLED` already covers, so a row for it could not fail.

Old (208):

```js
[['.deck-back::before', 'solid'], ['.deck-more::before', 'solid'], ['.deck-page::before', 'solid'], ['.deck-shortcut::before', 'dotted']]
```

New:

```js
[['.deck-back::before', 'solid'], ['.deck-more::before', 'solid'], ['.deck-page::before', 'solid'], ['.deck-choice-back::before', 'solid'], ['.deck-shortcut::before', 'dotted']]
```

Edit `tools/jstest/webclient-colours.test.js`: insert before `console.log(failures ? failures + ' checks FAILED' : 'all checks passed');` (150):

```js
// The deck's note (plan 3f): its colour, read from the .deck-note rule, on
// the deck and on a pitch-dark deck.
var noteTok = (/\.deck-note \{[^}]*color: var\(--([\w-]+)\);/.exec(dash) || [])[1];
check('touch deck: the note\'s colour is read', !!noteTok, 'no .deck-note colour in dashboard.css');
if (noteTok) {
    [['the deck', deckBg], ['a pitch-dark deck', token(dash, 'deck-blind-bg')]].forEach(function (b) {
        var r = contrast(token(css, noteTok), b[1]);
        check('touch deck: the note on ' + b[0] + ' passes 4.5:1', r >= 4.5, token(css, noteTok) + ' = ' + r.toFixed(2));
    });
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-choices.test.js`
Expected: `FAIL a talk of three: ...` (the deck still draws the T) and more FAIL lines, then `TypeError: TD.mapCells is not a function`; exit code not 0.

Run: `node tools/jstest/touchdeck-buttons.test.js`
Expected: `TypeError: TD.mapCells is not a function`.

Run: `node tools/jstest/touch-targets.test.js` and `node tools/jstest/webclient-colours.test.js`
Expected: each prints FAIL lines for `.deck-choice-back` and for the note's colour.

- [ ] **Step 3: `touchdeck.js`**

Header, old (line 20-21):

```js
//   mapShape / barsState / barsStayAfterPick  the Map tab's buttons and the sideways bars (plan 2c)
// Tested by tools/jstest/touchdeck.test.js, touchdeck-moves.test.js, touchdeck-menu-map.test.js and touch-targets.test.js.
```

New:

```js
//   mapShape / barsState / barsStayAfterPick  the Map tab's buttons and the sideways bars (plan 2c)
//   choiceCells / mapCells  the prompt, pages and dialogue states, and the Map tab per state (plan 3f)
// Tested by tools/jstest/touchdeck.test.js, touchdeck-moves.test.js, touchdeck-menu-map.test.js,
// touchdeck-buttons.test.js, touchdeck-choices.test.js and touch-targets.test.js.
```

In `tap`, old (347):

```js
        if (!c || now < r.guardUntil || waits || (o.dead && c.kind !== 'menu')) return r;
```

New:

```js
        // A held cell (the Map tab's T under a prompt, D31) takes no tap even
        // if a click reaches it: the Dark tile's look would answer the
        // question as text (plan 3f C24).
        if (!c || c.held || now < r.guardUntil || waits || (o.dead && c.kind !== 'menu')) return r;
```

In `tap`, old (380-383):

```js
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            }
            break;
        case 'move':
```

New:

```js
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            } else if (c.choice) {
                // Plan 3f C19: a choice changes what the deck shows (the
                // card, the next question, the next page, a talk's list), so
                // every tap but Menu and Back waits for that deck, as a stay
                // press does; the new deck's hold (buttonsIn) ends the wait,
                // at most OPEN_TIMEOUT_MS when nothing new comes. One tap,
                // one answer.
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            }
            break;
        case 'move':
```

In `classOf`, old (508):

```js
            if (c.pending) k.push('deck-pending');
```

New:

```js
            if (c.pending) k.push('deck-pending');
            // A card's Topics (plan 3f, D29): Back's ring on a press, never
            // .deck-back, which a full queue leaves live (C21). A page stop's
            // Topics (owner ruling 4) is a plain choice and has no ring.
            if (c.backShape) k.push('deck-choice-back');
```

In `render`, old (556-559):

```js
            if (c.kind === 'empty') {
                deck.appendChild(textEl(doc, 'deck-slot', ''));
                return;
            }
```

New:

```js
            if (c.kind === 'empty') {
                // A held slot greys with the deck under a free-text question (D28).
                deck.appendChild(textEl(doc, c.held ? 'deck-slot deck-held' : 'deck-slot', ''));
                return;
            }
            if (c.kind === 'note') {
                // The deck's note (plan 3f C13, C14, C22): words across span
                // cells, never a button, so it carries no data-cell.
                var note = doc.createElement('p');
                note.className = 'deck-note';
                note.textContent = c.text;
                note.style.setProperty('grid-column', 'span ' + c.span);
                deck.appendChild(note);
                return;
            }
```

In `focusAfter`, old (609):

```js
        function live(i) { var c = list[i]; return !!c && c.kind !== 'empty' && !disabledOf(c); }
```

New:

```js
        function live(i) { var c = list[i]; return !!c && c.kind !== 'empty' && c.kind !== 'note' && !disabledOf(c); }
```

`buttonsIn`, old (692-698):

```js
    // Char.Buttons arrived (null: the connection closed). A reset or a new
    // state goes to the top; otherwise an open level stays (section 6).
    function buttonsIn(st, msg, now) {
        if (!msg) return stateWith(toTop(st, now), { top: null });
        if (msg.reset || !st.top || st.top.state !== msg.state) return stateWith(toTop(st, now), { top: msg });
        return stateWith(st, { top: msg });
    }
```

New:

```js
    // Char.Buttons arrived (null: the connection closed). A reset or a new
    // state goes to the top; otherwise an open level stays (section 6). In
    // a choice state another set of choices is a deck replacement too (plan
    // 3f C20): the card over the talk list, the next question and the next
    // page each hold every cell and end a choice's wait, so a quick second
    // tap on "1" never accepts the card it opened. A list re-shown with as
    // many choices (a heard topic now dim) keeps its page; any other starts
    // at page one.
    function buttonsIn(st, msg, now) {
        if (!msg) return stateWith(toTop(st, now), { top: null });
        if (msg.reset || !st.top || st.top.state !== msg.state) return stateWith(toTop(st, now), { top: msg });
        if (choiceState(msg) && choiceKey(st.top) !== choiceKey(msg)) {
            var page = splitChoices(st.top).list.length === splitChoices(msg).list.length ? st.page : 0;
            return stateWith(toTop(st, now), { top: msg, page: page });
        }
        return stateWith(st, { top: msg });
    }
```

`levelCells`, old (747-771, the comment stays):

```js
    function levelCells(lv, s, page, pending) {
        var n = s.rows * s.cols, out = [], slots = [], i;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        for (i = 1; i < n; i++) if (!(s.menu && i === n - 1)) slots.push(i);
        if (s.menu) out[n - 1] = { kind: 'menu' };
        out[0] = lv.back ? { kind: 'back', id: lv.back.id, aria: lv.back.aria || 'Back' }
                         : { kind: 'back', id: '', aria: 'Back to the main buttons' };
        var list = lv.items || [], last = -1;
        list.forEach(function (b) { if (b.cell > last) last = b.cell; });
        var more = last + 1 > slots.length;
        var per = more ? slots.length - 1 : slots.length;
        var pages = Math.max(1, Math.ceil((last + 1) / per));
        var p = (((page || 0) % pages) + pages) % pages;
        list.forEach(function (b) {
            if (b.cell >= p * per && b.cell < (p + 1) * per) out[slots[b.cell - p * per]] = srvCell(b, pending);
        });
        if (more) out[slots[slots.length - 1]] = { kind: 'page' };
        return out;
    }
```

New:

```js
    // The cells a level or a choice list owns on grid s: every cell empty
    // but Menu, kept in the sideways column's last cell, and slots, every
    // cell but the first (Back's) and Menu's, in order.
    function levelFrame(s) {
        var n = s.rows * s.cols, out = [], slots = [], i;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        for (i = 1; i < n; i++) if (!(s.menu && i === n - 1)) slots.push(i);
        if (s.menu) out[n - 1] = { kind: 'menu' };
        return { out: out, slots: slots };
    }

    // How count items page over owned slots with pins of them kept in place
    // on every page (plan 3f C3): one page when the items and pins fit;
    // otherwise More takes the last slot, the pins the slots before it and
    // per items the rest. p is page wrapped into the pages, so More cycles.
    // The one page split: levelCells and choiceCells both page through it.
    function pageSplit(count, owned, pins, page) {
        var more = count + pins > owned;
        var per = Math.max(1, owned - pins - (more ? 1 : 0));
        var pages = Math.max(1, Math.ceil(count / per));
        return { more: more, per: per, pages: pages, p: (((page || 0) % pages) + pages) % pages };
    }

    function levelCells(lv, s, page, pending) {
        var f = levelFrame(s), out = f.out, slots = f.slots;
        out[0] = lv.back ? { kind: 'back', id: lv.back.id, aria: lv.back.aria || 'Back' }
                         : { kind: 'back', id: '', aria: 'Back to the main buttons' };
        var list = lv.items || [], last = -1;
        list.forEach(function (b) { if (b.cell > last) last = b.cell; });
        var g = pageSplit(last + 1, slots.length, 0, page);
        list.forEach(function (b) {
            if (b.cell >= g.p * g.per && b.cell < (g.p + 1) * g.per) out[slots[b.cell - g.p * g.per]] = srvCell(b, pending);
        });
        if (g.more) out[slots[slots.length - 1]] = { kind: 'page' };
        return out;
    }

    // ---- The choice states (plan 3f, touch arc spec 3 section 8) ---------
    // A prompt question's answers, a long reply's Next and Stop (or Next and
    // Topics, or Choices for a card, while a talk's reply pages: owner ruling
    // 4, C71), a talk's topics
    // or a card come in Char.Buttons' top, never as a level: no Open and no
    // level ids (C2). The server sends every choice with its place in the
    // list (cell from 1), its label as the deck shows it (the server picks
    // number or words, owner ruling 1; the client never re-fits it), a kind
    // back choice for the first cell (the card's Topics) and pinned entries
    // (a menu's or a card's Leave); the client lays them out and pages them
    // as it pages a level.
    var CHOICE_STATES = { prompt: true, pages: true, dialogue: true };

    // Whether a Char.Buttons message is in a choice state.
    function choiceState(top) { return !!top && own(CHOICE_STATES, top.state); }

    // A choice message's buttons by role: back (the first kind back
    // choice, or null), list (the commands that page, in cell order; a gap
    // closes up, C23) and pins (the commands kept in one cell, C3).
    function splitChoices(top) {
        var r = { back: null, list: [], pins: [] };
        (top.top || []).forEach(function (b) {
            if (b.kind === 'back') { if (!r.back) r.back = b; return; }
            if (b.kind !== 'command') return;
            (b.pin ? r.pins : r.list).push(b);
        });
        r.list.sort(function (a, b) { return a.cell - b.cell; });
        return r;
    }

    // What makes one choice deck another (C20): its ids, which the server
    // issues anew for each menu, question or page (C10), and its note.
    function choiceKey(top) {
        return (top.top || []).map(function (b) { return b.id; }).join(' ') + '|' + (top.note || '');
    }

    // A choice as a deck cell: a server cell (so a full queue and mode
    // dead refuse it as a press) marked as a choice; back draws Back's ring.
    function choiceCell(b, back) {
        return stateWith(srvCell(b, null), { choice: true, backShape: !!back });
    }

    // The note (C13, C14, C22) in the empty cells after the last button,
    // to the end of that row, as one cell spanning them; the list is then
    // shorter than the grid by span - 1, and render, the taps and
    // focusAfter all index the list. No empty cell after the last button:
    // no note (the game text says the same).
    function withNote(out, cols, text) {
        var last = -1, i, span = 0;
        for (i = 0; i < out.length; i++) if (out[i].kind !== 'empty' && out[i].kind !== 'menu') last = i;
        var start = last + 1;
        while (start + span < out.length && out[start + span].kind === 'empty' && (span === 0 || (start + span) % cols !== 0)) span++;
        if (!span) return out;
        var r = out.slice();
        r.splice(start, span, { kind: 'note', text: text, span: span });
        return r;
    }

    // A choice state on grid s at page: the back choice in the first cell
    // (else that cell stays empty, the mockup's empty Back slot), the list
    // from the second cell, each pinned entry right after the last choice
    // when the list fits one page and in the cell before More on every page
    // when it does not (guard 4), More in the last cell the list owns, Menu
    // kept. With no buttons at all (a free-text question, D28) every empty
    // cell is held, greying the deck; the note goes after the buttons.
    function choiceCells(top, s, page) {
        var f = levelFrame(s), out = f.out, slots = f.slots, c = splitChoices(top);
        if (c.back) out[0] = choiceCell(c.back, true);
        var g = pageSplit(c.list.length, slots.length, c.pins.length, page);
        c.list.slice(g.p * g.per, (g.p + 1) * g.per).forEach(function (b, k) { out[slots[k]] = choiceCell(b, false); });
        var at = g.more ? slots.length - 1 - c.pins.length : c.list.length;
        c.pins.forEach(function (b, k) { out[slots[at + k]] = choiceCell(b, false); });
        if (g.more) out[slots[slots.length - 1]] = { kind: 'page' };
        if (!c.back && !c.list.length && !c.pins.length) {
            out = out.map(function (x) { return x.kind === 'empty' ? { kind: 'empty', held: true } : x; });
        }
        return top.note ? withNote(out, s.cols, top.note) : out;
    }

    // The Map tab's cells (plan 2c; D31, plan 3f C15): 2b's T and exits
    // from Room.Info, never a server level or the choices (plan 3a-2
    // decision B23). Under a prompt the arrows, the exits button and the
    // Dark tile hold (the server refuses a press until the question is
    // answered); while pages wait or a talk is open they stay live (a move
    // ends the paging or breaks off the talk, as typing does). The page of
    // 2b's exits list is the deck's only while the level is shared.
    function mapCells(model, ms, st) {
        var level = st.level === 'srv' ? 'top' : st.level;
        var out = cells(model, ms, level, level === st.level ? st.page : 0);
        if (!st.top || st.top.state !== 'prompt') return out;
        return out.map(function (c) {
            return c.kind === 'move' || c.kind === 'other' || c.kind === 'dark' ? stateWith(c, { held: true }) : c;
        });
    }
```

`deckCells`, old (773-786):

```js
    // The deck's cells with the server's buttons: an open server level is
    // drawn whole; at the top, 2b's T and exits cells from Room.Info (plan
    // 3a-1 decision A2) as the state shows them, then Char.Buttons' role and
    // shortcut buttons in their cells (plan 3a-2 decisions B23, B27). Before
    // any Char.Buttons it is 2b's deck.
    function deckCells(model, s, st) {
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (c.kind === 'move') {
                if (top.state === 'prompt') out[i] = stateWith(c, { held: true });     // D31
                if (top.state === 'combat') out[i] = stateWith(c, { combat: true });   // 2b's dim until plan 3c
```

New:

```js
    // The deck's cells with the server's buttons: a choice state (prompt,
    // pages, dialogue) is drawn from its choices alone, which replace the T
    // (plan 3f C2, C15); an open server level is drawn whole; at the top,
    // 2b's T and exits cells from Room.Info (plan 3a-1 decision A2) as the
    // state shows them, then Char.Buttons' role and shortcut buttons in
    // their cells (plan 3a-2 decisions B23, B27). Before any Char.Buttons it
    // is 2b's deck.
    function deckCells(model, s, st) {
        if (choiceState(st.top)) return choiceCells(st.top, s, st.page);
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (c.kind === 'move') {
                if (top.state === 'combat') out[i] = stateWith(c, { combat: true });   // 2b's dim until plan 3c
```

`patch`, old (809):

```js
            if (old.tagName !== nu.tagName) { deck.replaceChild(nu, old); return; }
```

New:

```js
            // A note is words, never under a finger: it is swapped whole, so
            // its span (a style this patch does not copy) is always its own.
            if (old.tagName !== nu.tagName || /^p$/i.test(nu.tagName)) { deck.replaceChild(nu, old); return; }
```

Exports, old (833):

```js
        levelCells: levelCells, deckCells: deckCells, patch: patch,
```

New:

```js
        levelCells: levelCells, deckCells: deckCells, patch: patch,
        choiceCells: choiceCells, mapCells: mapCells, choiceState: choiceState,
```

(`choiceState` is exported for Task 9's rotation reset, C38.)

- [ ] **Step 4: `dashboard.css`**

Old (360-367):

```css
.deck-back,
.deck-more,
.deck-page { border-radius: 2px; }
.deck-back::before,
.deck-more::before,
.deck-page::before,
.deck-shortcut::before {
```

New:

```css
.deck-back,
.deck-more,
.deck-page,
.deck-choice-back { border-radius: 2px; }
.deck-back::before,
.deck-more::before,
.deck-page::before,
.deck-choice-back::before,
.deck-shortcut::before {
```

After `.deck-held { opacity: 0.22; }` (422), add:

```css
/* A choice in Back's cell (plan 3f, D29: a card's Topics) wears Back's
   heavy edge and a corner ‹, but it is a press, so it is not .deck-back
   and a full queue greys it. The label stays the server's word: "‹Topics"
   is seven characters, one more than a cell line holds (cellCharsFor). */
.deck-choice-back::after {
  content: "\2039";
  position: absolute;
  top: 1px;
  left: 3px;
  font-size: var(--deck-label);
  line-height: 1;
}
/* The deck's note (plan 3f): a free-text question's "Type your answer"
   and a long reply's "Page 2 of 3", across the empty cells after the
   choices to the end of that row (touchdeck.js withNote sets the span).
   Words, not a button. --vellum on the deck: webclient-colours.test.js. */
.deck-note {
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  font-family: var(--font-mono);
  font-size: var(--deck-label);
  line-height: 1.1;
  text-align: center;
  color: var(--vellum);
}
```

- [ ] **Step 5: Run the tests to see them pass**

```bash
node --check _datafiles/html/public/static/js/touchdeck.js
for t in touchdeck-choices touchdeck-buttons touchdeck-moves touchdeck touchdeck-menu-map touch-targets dashboard-deck webclient-colours; do node tools/jstest/$t.test.js > /dev/null || echo "FAIL $t"; done
node tools/webclient-tests/touch-frame.js > /dev/null || echo "FAIL touch-frame"
```

Expected: no output from `node --check` and no `FAIL` line. `node tools/jstest/touchdeck-choices.test.js` alone prints only `ok` lines and exits 0. The `levelCells` refactor is held by `touchdeck-buttons.test.js`'s paging rows (203-219), which must still pass unchanged.

- [ ] **Step 6: Sabotage**

(a) In `choiceCells`, replace `var at = g.more ? slots.length - 1 - c.pins.length : c.list.length;` with `var at = Math.min(c.list.length - g.p * g.per, g.per);` (Leave right after each page's last number).
Run: `node tools/jstest/touchdeck-choices.test.js`
Expected: `FAIL guard 4: Leave keeps its cell on every page` with `got [10,6], want [10,10]`, `FAIL page two: ...` and `FAIL sideways: Leave beside More, More beside Menu (section 5)`. Restore the line exactly; re-run: all `ok`.

(b) In `buttonsIn`, delete the three lines of the `if (choiceState(msg) && choiceKey(st.top) !== choiceKey(msg)) { ... }` block.
Run the same file. Expected FAIL lines: `C20: the card replacing the list is a deck replacement ...` (got `[10500,0,12600]`), `C20 alone: the card holds every cell with no choice wait in play` (got `[10500,0]`), `C20 alone: a tap on 1 inside that hold accepts nothing` (got `"b2002"`), `after the hold Accept presses` (got `""`: the press's wait never ended), `C20: a list re-shown with as many choices (new ids) holds and keeps its page` (got `[1,10500]`), `C20: a list of another length starts at page one` (got `1`), `C20: the next page of a reply (a new note) is a new deck too` (got `10500`) and `C20: a talk's next page, Topics still offered, is a new deck too` (got `10500`). `C20: so a quick second tap on 1 never accepts the card` still passes: over a press, C19's wait refuses that tap by itself, which is why the `C20 alone` rows exist. The ruling 4 rows still pass: the list arriving after Topics is a state change (pages to dialogue), which goes to the top before this block. Restore; re-run: all `ok`.

(c) In `tap`, delete `c.held || `. Expected: `FAIL C24: a held arrow takes no tap` (got `"m4"`). Restore; re-run.

(d) Ruling 4 and C71, a page stop's skip is never the card's back slot: in `choiceCell`, change `backShape: !!back` to `backShape: !!back || /^(Topics|Choices)$/.test(b.label)`. Run the same file. Expected: `FAIL ruling 4: Topics here is an ordinary choice in cell 2: no Back ring, its words in the aria` (got `["srv",true,true,"Skip to the topics","empty"]`), `FAIL C71: Choices is an ordinary choice too: no Back ring, its words in the aria` and `FAIL ruling 4: a page stop's Topics is drawn as a plain choice, no Back ring` (got a first element other than `-1`). Restore the exact line; re-run: all `ok`.

- [ ] **Step 7: The gate**

```bash
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ -count=1
```

Expected: `gofmt` prints nothing; `0 issues.`; both packages `ok` (`internal/guards` reads `touchdeck.js`'s `NAME_LETTERS`).

- [ ] **Step 8: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/css/dashboard.css tools/jstest/touchdeck-choices.test.js tools/jstest/touchdeck-buttons.test.js tools/jstest/touch-targets.test.js tools/jstest/webclient-colours.test.js
git commit -F - <<'EOF'
feat(touch): the deck draws prompt, pages and dialogue choices (#779, #976)

A choice state is drawn from Char.Buttons' choices alone, each label as
the server sends it: the card's Topics in Back's cell with Back's ring
as a press, the list from the second cell, Leave pinned after the last
number or before More on every page (guard 4), the note greying the deck
for free text and counting pages, and Next with Topics while a talk's
answer pages (Choices while a card's pitch pages). Levels and choices share one page split. A new set of
choices is a deck replacement, and a choice press waits for it, so a
quick second tap never answers the next question. The Map tab holds its
T under a prompt (D31).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 9: Client: wiring, the Map tab per state (C15), the keyboard rule

Revised 2026-12-01 (second pass, blind review): one new row, C78. Opening or closing the Map tab resets the deck's page to 0 (`dashboard.js:787-793`), so a talk paged to its second deck page starts again at page one; the plan keeps that, as it is for a level and the exits list, and pins it. Otherwise no change for the owner's rulings of 2026-11-30. This task's fixtures were already what Task 5 sends under ruling 1 (a talk's topics as numbers, the card's Accept, Topics and Leave as words, a free-text question's note); ruling 4's pages state in a talk (Next and Topics) is drawn by Task 8's `choiceCells` with no wiring of its own, and the Map tab treats it as it treats any page stop (`mapCells` holds the T only under a prompt; Task 8 pins "while a talk's answer pages the T is live too"). Rulings 3 and 5 are server rules (Task 7 guards ruling 3 on the wire; Enter is Tasks 1 and 2). Every line below was re-read against master `2c6bb45c3` on 2026-12-01: `dashboard.js:813-818` and `844-847`, `dashboard-deck.test.js:535-537`, `touch-frame.js:128-129` and `139` stand as cited.

**Files:**
- Modify: `_datafiles/html/public/static/js/dashboard.js` (`applyDeck`: the rotation reset 813-818, C38; the Map tab's draw, 844-847)
- Modify: `tools/jstest/dashboard-deck.test.js` (a new section after the server's buttons section, before `delete win.ViewportFit;` at 537)
- Modify: `tools/webclient-tests/touch-frame.js` (139 only; skeleton problems 2 and 3)
- Not modified: `webclient-pure.html` (skeleton problem 3)

- [ ] **Step 1: Write the failing tests**

In `tools/jstest/dashboard-deck.test.js`, insert after the line `D.setButtons(null);` that ends the finger-down cases (535) and before `delete win.ViewportFit;` (537). At that point the phone is upright, `D.mode` is `'phone'`, `clock` drives `D._now`, and `presses` records `[id, long]`:

```js
// --- the choice states, wired (plan 3f) ----------------------------------------

function choice(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, kind: 'command', home: 'fixed', dim: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
function talkTop(n, base) {
    var top = [], i;
    for (i = 1; i <= n; i++) top.push(choice('b' + (base + i), i, String(i), { aria: i + '. Topic ' + i }));
    top.push(choice('b' + (base + 99), n + 1, 'Leave', { pin: true, aria: (n + 1) + '. Leave' }));
    return { state: 'dialogue', top: top, reset: false };
}
function labelsNow() { return D._deckMemo.cells.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
D.setMoves(tower);
clock += 600;
D.setButtons(talkTop(3, 5000));
check('3f: a talk draws its choices on the deck, the T gone',
    labelsNow(), ['empty', '1', '2', '3', 'Leave', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty']);
clock += 600;
var before3f = presses.length;
D._deckTap(1, 'deck');
check('3f: a choice sends its id as a press', presses.slice(before3f), [['b5001', false]]);
clock += 100;
D._deckTap(2, 'deck');
check('3f: a second tap before the next deck sends nothing', presses.length, before3f + 1);
clock += 100;
D.setButtons({ state: 'dialogue', reset: false, top: [
    choice('b5101', 0, 'Topics', { kind: 'back', aria: '2. Topics' }),
    choice('b5102', 1, 'Accept', { aria: '1. Accept' }),
    choice('b5103', 2, 'Leave', { pin: true, aria: 'Leave' })] });
check('3f: the card replaces the list', labelsNow().slice(0, 3), ['Topics', 'Accept', 'Leave']);
check('3f: Topics is drawn with Back\'s ring as a press', deck.children[0].className.split(' ').indexOf('deck-choice-back') >= 0, true);
clock += 100;
D._deckTap(1, 'deck');
check('3f: a tap inside the card\'s hold accepts nothing', presses.length, before3f + 1);
clock += TD.DOUBLE_TAP_MS;
D._deckTap(1, 'deck');
check('3f: after the hold Accept presses', presses[presses.length - 1], ['b5102', false]);

// The keyboard rule (B25) with a talk open: the keyboard hides the deck,
// and when it folds the talk is back on the page the player left.
clock += 600;
D.setButtons(talkTop(14, 6000));
clock += 600;
D._deckTap(11, 'deck');
check('3f: More turns the talk\'s page', [D._deckState.page, D._deckMemo.cells[1].label], [1, '10']);
doc.documentElement.classList.add('keyboard-open');
D.applyDeck();
check('3f: the keyboard up hides the deck', slot.dataset.shows, 'empty');
doc.documentElement.classList.remove('keyboard-open');
D.applyDeck();
check('3f, the keyboard rule: the talk and its page come back as they were',
    [slot.dataset.shows, D._deckState.page, D._deckMemo.cells[1].label, D._deckMemo.cells[10].label], ['deck', 1, '10', 'Leave']);

// C38: a rotation in a choice state starts the choice list at page one, as a
// rotation with a level open goes back to the top (P7): the page split
// follows the grid, so page two upright is another slice sideways. The
// shape flips as the I8 rows above flip it, then back.
var wasSideways3f = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return !wasSideways3f(); };
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
check('3f, C38: a rotation in a talk starts its list at page one', [D._deckState.level, D._deckState.page], ['top', 0]);
win.ViewportFit.isSidewaysPhone = wasSideways3f;
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();

// C78: opening the Map tab and closing it again starts a paged talk list at
// page one, as it does for a level and the exits list (dashboard.js:787-793:
// the two grids page differently, so a page number means nothing across
// them). Kept on purpose; this row pins it.
clock += 600;
D._deckTap(11, 'deck');
check('3f, C78: premise, More turns the talk to page two', D._deckState.page, 1);
D._drawerActive = 'map';
D.applyDeck();
D._drawerActive = null;
D.applyDeck();
check('3f, C78: the Map tab and back start the talk list at page one', [D._deckState.page, D._deckMemo.cells[1].label], [0, '1']);

// The Map tab per state (D31, plan 3f C15), drawn by touchdeck.js mapCells.
D._drawerActive = 'map';
clock += 600;
D.setButtons({ state: 'prompt', reset: false, top: [], note: 'Type your answer' });
function mapWays() { return D._mapMemo.cells.filter(function (c) { return c.kind === 'move' || c.kind === 'other'; }); }
function mapWest() { return D._mapMemo.cells.findIndex(function (c) { return c.dir === 'west'; }); }
check('3f: a free-text question draws the note on the deck', [deck.children[0].className, deck.children[0].textContent], ['deck-note', 'Type your answer']);
check('3f, C15: a prompt holds the Map tab\'s T and exits button',
    [mapWays().length > 0, mapWays().every(function (c) { return c.held === true; })], [true, true]);
var beforeMap = presses.length;
clock += 600;
D._deckTap(mapWest(), 'map');
check('3f: a held arrow on the Map tab sends nothing', presses.length, beforeMap);
clock += 600;
D.setButtons(talkTop(3, 7000));
check('3f, C15: in a talk the Map tab\'s T is live', mapWays().some(function (c) { return !!c.held; }), false);
clock += 600;
D._deckTap(mapWest(), 'map');
check('3f: and its arrow walks (breaking off the talk, as typing does)', presses[presses.length - 1], ['m4', false]);
D._drawerActive = null;
D.applyDeck();
D.setButtons(null);
```

In `tools/webclient-tests/touch-frame.js`, old (139):

```js
check(/TD\.deckCells\(model, s, st\)/.test(dash) && /TD\.cells\(model, ms, mapLevel, /.test(dash) && /TD\.render\(el, cells, document\)/.test(dash), 'applyDeck draws the cells touchdeck.js lays out, in both grids: the deck with the server\'s buttons and levels (deckCells), the Map tab with the T only (plan 3a-2, B23)');
```

New:

```js
check(/TD\.deckCells\(model, s, st\)/.test(dash) && /TD\.mapCells\(model, ms, st\)/.test(dash) && /TD\.render\(el, cells, document\)/.test(dash), 'applyDeck draws the cells touchdeck.js lays out, in both grids: the deck with the server\'s buttons, levels and choices (deckCells), the Map tab with the T only, held under a prompt (mapCells; plan 3a-2 B23, plan 3f C15)');
```

That is the only change to this file. `Char.Buttons` reaching `Dashboard.setButtons` whole (its note and pins included) is already pinned by the existing check at 128-129 (`const buttonsBody = ...`); declaring `buttonsBody` a second time would be a `SyntaxError` that stops the whole file.

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/dashboard-deck.test.js`
Expected: `FAIL 3f, C38: a rotation in a talk starts its list at page one` (got `["top",1]`), `FAIL 3f, C78: premise, More turns the talk to page two` (the rotation left the page at 1, so More turns it to 2), `FAIL 3f, C15: a prompt holds the Map tab's T and exits button` (got `[true,false]`) and `FAIL 3f: a held arrow on the Map tab sends nothing`; the Task 8 rows above them pass already.

Run: `node tools/webclient-tests/touch-frame.js`
Expected: one `FAIL`, the `applyDeck draws the cells ...` check (`dashboard.js` does not call `TD.mapCells` yet); every other check, `Char.Buttons reaches Dashboard.setButtons (plan 3a-2)` included, passes.

- [ ] **Step 3: `dashboard.js`**

The rotation reset (C38), old (813-816):

```js
      // A rotation (P7): back to the top; the server resets for the new
      // grid too, on the new report.
      var shapeKey = s.rows + "x" + s.cols + (s.menu ? "m" : "");
      if (this._deckShapeKey && shapeKey !== this._deckShapeKey && this._deckState.level !== "top") {
```

New:

```js
      // A rotation (P7): back to the top; the server resets for the new
      // grid too, on the new report. In a choice state the list starts at
      // page one as well (plan 3f C38): the page split follows the grid.
      var shapeKey = s.rows + "x" + s.cols + (s.menu ? "m" : "");
      if (this._deckShapeKey && shapeKey !== this._deckShapeKey &&
          (this._deckState.level !== "top" || TD.choiceState(this._deckState.top))) {
```

The Map tab's draw, old (844-847):

```js
      // The Map tab shows the T while a server level is open: it has no
      // role cells (plan 3a-2 decision B23; P11: the same move ids).
      var mapLevel = st.level === "srv" ? "top" : st.level;
      this._drawDeck(mapDeck, this._mapMemo, TD.cells(model, ms, mapLevel, mapLevel === st.level ? st.page : 0), active);
```

New:

```js
      // The Map tab shows the T while a server level or a choice state is
      // open: it has no role cells and no choices (plan 3a-2 decision B23;
      // P11: the same move ids), and under a prompt its T holds (D31, plan
      // 3f C15). touchdeck.js mapCells decides both.
      this._drawDeck(mapDeck, this._mapMemo, TD.mapCells(model, ms, st), active);
```

- [ ] **Step 4: Run them to see them pass**

```bash
node --check _datafiles/html/public/static/js/dashboard.js
node tools/jstest/dashboard-deck.test.js > /dev/null || echo "FAIL dashboard-deck"
node tools/webclient-tests/touch-frame.js > /dev/null || echo "FAIL touch-frame"
for t in tools/jstest/touchdeck*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no output.

- [ ] **Step 5: Sabotage**

(a) In `dashboard.js`, put back the two old lines (`var mapLevel = ...` and the `TD.cells(model, ms, mapLevel, ...)` draw) in place of the `TD.mapCells` line. Run `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL 3f, C15: a prompt holds the Map tab's T and exits button`. Restore the new line exactly; re-run: no `FAIL`.

(b) In the rotation reset, delete ` || TD.choiceState(this._deckState.top)` (leaving `(this._deckState.level !== "top")`). Run `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL 3f, C38: a rotation in a talk starts its list at page one` (got `["top",1]`) and `FAIL 3f, C78: premise, More turns the talk to page two`. Restore exactly; re-run: no `FAIL`.

(c) C78 pins behaviour master already has, so its row passes before this task's code: show it can fail. In `dashboard.js`, `applyDeck`, delete the three lines `if (this._deckState.page !== 0) { ... }` inside `if (inView !== this._gridInView)` (787-793). Run `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL 3f, C78: the Map tab and back start the talk list at page one` (got `[1,"10"]`). Restore exactly; re-run: no `FAIL`.

- [ ] **Step 6: The gate**

```bash
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ -count=1
```

Expected: nothing; `0 issues.`; `ok` twice.

- [ ] **Step 7: Commit**

```bash
git add _datafiles/html/public/static/js/dashboard.js tools/jstest/dashboard-deck.test.js tools/webclient-tests/touch-frame.js
git commit -F - <<'EOF'
feat(touch): the Map tab holds its T under a prompt (D31, #779)

The page draws the Map tab through touchdeck.js mapCells: under a
prompt the arrows and the exits button hold, while pages wait or a talk
is open they stay live, as typing does. A rotation in a choice state
starts the list at page one (C38). dashboard-deck.test.js covers a
talk, a card, the hold, the keyboard rule, the rotation and the Map tab
per state;
touch-frame.js pins that applyDeck draws the Map tab through mapCells.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 10: Docs: `context.md` files, `docs/README.md`, the spec, patch notes

Revised 2026-12-01 for the owner's rulings of 2026-11-30: every package context now also documents what the revision adds (Task 1's `NoEnter`, Task 2A's `RenderParts`, `Message.Units`, `pager.Part`, the parts-taking `Cut` and `Pages`, `StopLine`'s `skipTo`, `HoldReply`'s `card`, `MinScreenRows`, `skipToLocked`, C86's first-entry skip target, C87's cut list shown again once, Task 3's `PageStop.SkipTo`; decision C71 replaces C43: the skip says "topics" in a talk list's reply and "choices" in a card's), the spec's section 8 states the five rulings, and the patch notes tell players a topic is never cut between pages, `q` skips to the topics or the choices, Enter no longer leaves, and pages fit a sideways phone. Second pass (blind review, 2026-12-01): the `Cut` rule matches Task 2A's fixed cutter, the users bullet names Task 2 and `world.go:1112`, the patch notes are corrected. Third pass (2026-12-01): Task 2A's real names (`skipToLocked() string`, `sendMenuText(text, units, card, priority)`, `Part{Lines, Units, Card}`, `HoldReply(textOut, message.Units, message.Card)`), C86 and C87, the README row beside the active spec, and `talk.template` left to Task 2.

**Files:**
- Modify: `internal/pager/context.md`, `internal/menu/context.md`, `internal/dialogue/context.md`, `internal/conversation/context.md`, `internal/users/context.md`, `internal/events/context.md`, `internal/hooks/context.md`, `internal/buttons/context.md`, `modules/gmcp/context.md`
- Modify: `docs/README.md` (rows 80, 81, 82, 110, 223, 440, and a new plan row after 415, the active spec 3's row)
- Modify: `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (section 2's end, after F43 at 66; section 8, 249-253)
- Modify: `docs/PATCH_NOTES.md` (a new entry at the top; the 2026-11-28 entry's interim line, 16)

- [ ] **Step 1: Each `context.md`**

For each file, read the named section first (in chunks of at most 400 lines; `internal/users/context.md` is 1,173 lines, `internal/events/context.md` 873, `modules/gmcp/context.md` 965), then add exactly these facts. Every symbol here comes from Tasks 1 to 7 as the plan names them; before writing each one, confirm it exists with `grep -n` (or `codegraph_search`) in the worktree, and write the name the code has if a task's review renamed it. Every line count and column count below is checked by counting the string in the code, not copied from here.

- `internal/pager/context.md`, "Surface" (lines 10-55). Task 2A's Files list already names this file: read what 2A wrote, check it against these bullets, and add only what is missing (one edit of the file per fact):
  - New bullet before `Cut`: `Part{Lines []string; Units []int; Card bool}`: one stretch of a reply as screen lines. `Units` nil is free text, each line its own unit; non-nil is a list (a game menu's text, Task 2A), its keep-together units in lines, summing to `len(Lines)`; `Card` marks a card's text (Accept and Leave). `SkipTo(parts)` names what q skips to, from the reply's last list: `SkipTopics` ("topics") for a talk list, `SkipChoices` ("choices") for a card, "" for none (C71).
  - Replace the `Cut(lines, size, width)` bullet with `Cut(parts, size, width) (pages [][]string, list int)`: the one cutter (C39). Free text fills pages line by line. A list that fits the room left on the page sits under the text before it; a list that does not fit the room left starts a page of its own; a list taller than a page breaks only between its entries (its units), so a page never ends inside an entry. A single line taller than a page gets a page of its own. Blank lines opening a page are dropped, page 1 included. `list` is the page showing the first entry of the reply's last list, -1 when there is none; q skips to that page (C86). A card's units are its heading and body, then its entries and footer together, so Accept and Leave never split (C98). Describe the rule as Task 2A's merged `Cut` implements it, reading its code, and name its tests.
  - Replace the `Pages(lines, ...)` bullet with `Pages(parts, width, wrapWidth, reported, setting, screenReader) ([][]string, int)`: `Size` then `Cut`, reserving the rows of the stop line the reply will show (its skip form when the reply holds a list or a card).
  - Replace the `Size` bullet's last two sentences: following the screen, the page is the reported height less the stop line's rows less the prompt's row, at least 1, at most `MaxSize`; it is not raised to `MinSize` (C44), so a sideways phone reporting 9 rows gets a page of 7 and keeps each page's first row on screen. `MinSize` (10) is the floor of a set size and of `set pagesize`; the screen reader size stays `ScreenReaderSize` (20). New: `MinScreenRows` (4), the floor `users.StoreReportedRows` clamps a reported height to.
  - Replace the `StopLine(page, of)` bullet with `StopLine(page, of, skipTo string) string`: "Page 1 of 3: Enter, q to stop " when `skipTo` is empty, "Page 1 of 3: Enter, q for topics " for `SkipTopics` (a talk list lies ahead) and "Page 1 of 3: Enter, q for choices " for `SkipChoices` (a card's Accept and Leave lie ahead; owner ruling 4, C71). Count the three strings at page 10 of 12 in the code and write their column counts and the narrowest phone each fits on one row. `Size` (and so `set pagesize`'s report) reserves the plain "q to stop" line; a reply with a list reserves the longer line, one row more only under 35 columns (C72).
- `internal/menu/context.md`:
  - "Data model" (21-52): `Menu.NoEnter` (Enter answers nothing: owner ruling 5), `Entry.Hidden` (not rendered, not numbered, not in the footer's index; `Resolve` matches it only by its exact `Id`), `Entry.Back` (the deck draws it in the back slot, the card's Topics) and `Entry.DeckLabel` (the deck's word when it differs from the text's).
  - "Render" (53-80): `RenderParts(m, width) (text string, units []int)`, the one renderer; `Render` returns its text. Units (C46): the heading, the body and the first entry with every line between them are unit 1; each further entry, its wrapped label and `Detail` lines, is one unit; the last entry's unit also takes the blank line and the footer; a card (a menu with a `Back` entry) has two units instead, its heading and body, then its entries and footer, so Accept and Leave never split (C98); a `Columns: 2` menu or a menu with no entries is one unit; the units add up to the text's lines (the test that pins it over every menu shape, by name). A hidden entry changes neither the text nor the numbers, so a card's telnet text is byte for byte what it was except its footer (the test that pins it, by name). The footer of a `NoEnter` menu with no `Footer` of its own is "Type a number." (a telnet change the owner approved, 2026-11-30).
  - "Resolve" (81-97): with `NoEnter` set, a blank line is `Empty` before `Default` and `Leave` are read. Prompt menus never set it, so `AskMenu` and `AskConfirm` keep "press Enter for N" and Enter picks their `Default` or `Leave`.
- `internal/dialogue/context.md`, "Public API" (the `Menu` row near line 185): the talk list sets `NoEnter`, so Enter never leaves a talk; leaving takes the Leave entry (owner ruling 5).
- `internal/conversation/context.md`, the `talk.go` row and "Rules" (38 on): both cards (`offerCard`, `saleCard`) set `NoEnter` (C40: a stray Enter after the last page never declines an offer), add the hidden `farewell` entry (`DeckLabel: "Leave"`) and mark entry `no` as `Back` with `DeckLabel: "Topics"`; their choose handlers end the talk silently on `farewell`, as Leave on the talk list does. Typed `farewell` on telnet does the same. The text still reads `1. Accept` / `2. Leave` (D29). A fight closes an open talk at once ("You break off your talk with X as the fight begins", the busy push through `menuGate`), and the deck then shows the fight (owner ruling 3; `TestTouchGuard_AFightClosesTheTalkOnTheDeckToo`).
- `internal/users/context.md`:
  - "### Pager (#842, `userrecord.pager.go`)" (605-609): `HoldReply(text, units, card)` keeps a `pager.Part` (units from `events.Message.Units`, nil for every message that is not a game menu; `card` true for a card's text, which makes the skip say "choices", C71); `EndReply` turns the held messages into parts (`replyParts`: free text joined as before, each menu a part of its own), cuts them with `pager.Pages` and keeps `pagerState.list` (the page showing the first entry of the reply's last list, -1 none, C86) and `.skip` (what q skips to); a list part whose units do not add up to its lines is paged as free text and logged once (C45). `skipToLocked() string` is `pager.SkipTopics` or `pager.SkipChoices` while the list's page is still ahead, "" otherwise (the caller holds `sessionMu`); the stop line (its skip form) and the deck's skip button read it. `RoutePagerInput`: `q` while `skipToLocked()` is not "" shows page `list` (C86; a card's Accept and Leave arrive there together, C98) and is consumed (clearing the pages when it was the last); `q` inside the list's own pages drops the rest (C42) and marks the list as cut (`pagerState.listCut`); the next Enter at the open menu shows the cut list again, once (C87, `takeListCut()`); Enter and every other line otherwise as before. `PageRows` measures the plain stop line (C72). Each page shown gets a new `*PageStop` (`Page`, `Of`, `SkipTo`: "", "topics" or "choices"), read through `PageStopView()`, so a stale Next never pages a later reply (#976). Confirm every name against Tasks 2A and 3 as merged.
  - The screen height paragraph near line 720 and the wrap width section (652-668): `StoreReportedRows` clamps a web client's reported rows to `pager.MinScreenRows`..`pager.MaxSize` (it was `pager.MinSize`), so a sideways phone's 9 rows are stored as 9 (C44).
  - "### Game menu session (#375 phase 0)" (753 on): `OpenMenu` sends a menu's text with its units through the unexported `sendMenuText(text string, units []int, card bool, priority int)` (priority 0, or `menuShowLastPriority` for `ShowLast`; `card` true when the menu has an entry with `Back` set), so the pager can keep a list whole and name the skip. `RouteMenuInput`'s `menu.Empty` is consumed and sends nothing (Task 2: every game menu is `NoEnter`, ruling 5), except the one re-show of a cut list (C87, `takeListCut()`; name where Task 2A put that call); the prompt is still redrawn after the consumed line by `world.processInput`'s `sendPrompt(user)` (`world.go:1112`, after `RouteMenuInput` returns true).
  - A new section "### Answer owners (`userrecord.answers.go`, plan 3f)": `AnswerOwner()` (the open game menu's record, the current question's menu object or the question itself for free text (P29), or the page stop now showing; nil when none), `AnswerKind()`, `ChoiceView()` (a page stop's choices are Next and then, by `SkipTo`, Topics (id `topics`), Choices (id `choices`) or Stop (id `stop`), the second always with line `q`), `PageStop` and `PageStopView()`, `CommandAnswer(line, flags, owner)`.
- `internal/events/context.md`:
  - "### Reply window (#842)" (296-313), the one section that describes `Message`'s fields: `Message.Units`: the keep-together units of a game menu's text in lines (`menu.RenderParts`), nil for every other message; `Message.Card`: the menu is a card (Accept and Leave), so the stop line says "q for choices"; both set only by `users.sendMenuText`.
  - "Input numbering and InputDone (plan 6)" (231-249): `Input.Owner` (the object a deck press answers; set only by `CommandAnswer`; `processInput` refuses the press when it is no longer `AnswerOwner()`, before the pager).
  - A new section "### Button Stale Event (plan 3f)" after "Button Line Done Event (#779)" (364-372): `ButtonStale{UserId}`, fired by that refusal, answered by `modules/gmcp` with `refusal.StaleButton` and a reset.
- `internal/hooks/context.md`, the `Message_SendMessage` bullet (2664-2666): a reply message is held with its units and whether it is a card, `HoldReply(textOut, message.Units, message.Card)`; `AnsiParse` and `StripCharsForScreenReaders` keep line breaks, so the units still count the lines held.
- `internal/buttons/context.md`:
  - "Wire shapes" (31-39): `Button.Pin` (json `pin`), `Top.Note` (json `note`, omitted when empty), `StatePages`, and that `Signature` quotes both.
  - "Every other id" (40-64): replace "Plan 3f wires them into `world.processInput`; until then a press on one is stale." with how a menu id is issued (`BuildTop` in a choice state, re-issued only when the owner changes, C10) and resolved (`modules/gmcp`'s press, `world.processInput`'s owner check).
  - "Layouts and state" (65-76): `StateOf`'s order is now prompt, pages, dialogue, combat, asleep, free (C1). A fight closes a talk, so the deck goes from dialogue to combat (ruling 3).
  - A new section "## Choice states (`choices.go`, plan 3f)": `choiceTop`, `buildChoice`, `choiceButton`, `markerSigns`, `markerArias`, `pageArias` (confirm each name in `choices.go`). Labels per owner ruling 1: a card (a menu with a back-slot choice) shows its choices as words (Accept, Topics, the hidden farewell's Leave); a pinned Leave keeps its word (C41); every other choice shows its number led by its marker's sign (`!`, `?`, `*`, `x`, C27); aria always the words, numbered when the choice has one, with the marker said (C29). The back choice sits in cell 0, choices from cell 1, pins after them (C3). The free-text note "Type your answer" (C13). The page stop: Next (line `""`) and, by `PageStop.SkipTo`, Topics (line `q`, aria "Skip to the topics") while a talk list lies ahead, Choices (line `q`, aria "Skip to the choices") while a card lies ahead (C71), else Stop (line `q`, aria "Stop reading"); the note "Page N of M" (C14).
  - "Callers" (197 on): `internal/usercommands/touch_choices_guard_test.go` (guard 1's choice fixtures, a talk's answer paging, a fight closing a talk).
- `modules/gmcp/context.md`:
  - "Char.Button.Press" (657-704): replace the sentence that says a press never answers a prompt (D13) and `pressButton` does nothing while one is open (684-687, wrapped over lines) with: a menu id (`buttons.ResolveMenu`) is resolved before the prompt gate, refused at once as stale when its owner is not `AnswerOwner()`, and queued with its owner through `CommandAnswer`; every other press keeps the prompt gate (C9). Under a prompt, a press whose id names nothing (an expired level's item included) is refused as stale with one line, never dropped silently (C88).
  - "Char.Buttons and Char.Button.Level" (705-773): the deck is re-sent (the merged `GMCPButtonsUpdate`, signature-compared) after every `InputDone` and on every `MenuChanged`, deck connections only (C11), so a fight closing a talk reaches the deck at once; the `ButtonStale` handler; and replace the last bullet ("No production provider is registered yet ...", stale since 3a-2 registered Interact) with what each state carries now: free and asleep the T and the roles, combat the roles, and prompt, pages and dialogue their choices.
  - The module index row for `gmcp.ClientDisplay.go` (572): `rows` is clamped to `pager.MinScreenRows`..`pager.MaxSize` (it was `pager.MinSize`).

- [ ] **Step 2: `docs/README.md`**

Add after row 415, the row of the active spec 3 (`superpowers/specs/2026-11-27-touch-command-bar-design.md`), so the live spec and its live plan sit together and the completed 3a-1 and 3a-2 rows (416-417) follow; the EOD archive moves the row when the plan ships:

```markdown
| [`superpowers/plans/2026-11-30-touch-command-bar-3f-dialogue-prompts.md`](superpowers/plans/2026-11-30-touch-command-bar-3f-dialogue-prompts.md) | Touch arc plan 3f (#779, #976), talking and answering by touch, with the owner's five rulings of 2026-11-30 applied: hidden, back-slot and deck-label menu entries and `NoEnter` (Enter never leaves a talk), so a card offers the deck's Leave with its telnet text unchanged but its footer (`internal/menu`, the cards in `internal/conversation`); option A paging, so a topic is never cut between pages, `q` skips to the topics or a card's choices and pages fit a sideways phone (`menu.RenderParts`, `events.Message.Units`, `pager.Part`, `pager.Cut`, `MinScreenRows`); answer owners and the page stop (`internal/users/userrecord.answers.go`); `events.Input.Owner` and `processInput`'s owner check; the prompt, pages and dialogue tops, numbers everywhere but a card (`internal/buttons/choices.go`); menu presses and re-sending the deck on every input (`modules/gmcp`); guards 1 and 9 for the choice states, a talk's answer paging and a fight closing a talk (`internal/usercommands/touch_choices_guard_test.go`); the client's choice states, pinned Leave, paging, the note and the Map tab per state (`touchdeck.js` `choiceCells`, `mapCells`; `tools/jstest/touchdeck-choices.test.js`); Malia's S21 check |
```

Append to row 110 (`tools/jstest/`): " Added 2026-12-01 (touch arc plan 3f): `touchdeck-choices.test.js` (guard 8's choice-state rows, a talk's answer paging with Next and Topics or Choices, guard 4's paging keeps Leave's cell, the note, the Map tab per state); `dashboard-deck.test.js` also covers a talk, a card, the keyboard rule and the Map tab's page reset (C78) wired; `touch-targets.test.js` and `webclient-colours.test.js` cover Topics' edge and the note's colour."

Append to row 223 (`internal/buttons/context.md`): " Plan 3f adds `choices.go` (the prompt, pages and dialogue tops; numbers everywhere but a card) and `StatePages`."

Append to row 440 (`touchdeck.js`): " Plan 3f: the choice states (`choiceCells`, with `levelCells` paging through the same `pageSplit`), the note, and the Map tab per state (`mapCells`). Tested also by `touchdeck-choices.test.js`."

Append to row 80 (`internal/menu/context.md`): " Plan 3f adds hidden, back-slot and deck-label entries (D29), `NoEnter` and `RenderParts` (a menu's keep-together units for the pager)."

Replace in row 81 (`internal/pager/context.md`) the words "`Size` (screen height less 2, `set pagesize`, 20 for screen readers, off), `Lines`, `Cut`, `Join`, `StopLine`" with "`Size` (screen height less the stop line and the prompt, no 10-row floor when it follows the screen, `set pagesize`, 20 for screen readers, off), `Part`, `Lines`, `Cut` (a list kept whole, started on a page of its own when it does not fit the room left, or paged between whole entries), `Join`, `StopLine` (\"q for topics\" before a talk list, \"q for choices\" before a card)". Check first that `Lines` still exists after Task 2A; drop it from the row if 2A removed it.

Append to row 82 (`internal/conversation/context.md`): " Plan 3f: each card's hidden `farewell` entry, the deck's Leave; the cards and the talk list are `NoEnter`."

- [ ] **Step 3: The spec**

After F43's row (`docs/superpowers/specs/2026-11-27-touch-command-bar-design.md:66`), before `## 3. Owner rulings`, insert:

```markdown

**Corrections from plan 3f (2026-11-30, read on master `c774d4c88`; re-read 2026-12-01 on `2c6bb45c3`).** The rows above stand as written; where plan 3f read the code differently:

| Fact | Now |
|---|---|
| F4 | The gates are `gmcp.ButtonPress.go:53-56` (in `pressButtonAs`) and `world.go:1127-1129` |
| F5 | `processInput` is `world.go:1051-1133`; the order is pager, `OpenReply`, `RouteMenuInput`, the button drop, `RoutePromptInput` |
| F12 | The talk list re-opens at `talk.go:356` and `:370`; a granted offer redraws through `queueRedraw`; a behaviour offer closes the card |
| F14 | `AskMenu`/`AskConfirm` are at `prompt.go:138-165`; the 40 (23 admin, 17 player) still hold |
| Section 6 | `Char.Button.Level` also carries `state` and `room`; the client pages a level's More itself (no Open) |
| D31 | The Map tab's T was live under a prompt (`dashboard.js:844-847`); plan 3f holds it |
```

(Copy the table from the plan's "Corrections to the spec's facts" as it stands at merge time, if review changed it.)

Replace section 8's body (249-253, the heading stays) with:

```markdown
Built by plan 3f (`docs/superpowers/plans/2026-11-30-touch-command-bar-3f-dialogue-prompts.md`, its decisions C1 to C46 and later, and the owner's five rulings of 2026-11-30).

- **Three choice states**, drawn from `Char.Buttons.top` and never from a level (no Open): prompt, pages (a state between prompt and dialogue, C1) and dialogue. The choices replace the T on the deck in all three. Each choice's `cell` is its place in the list from 1; a `kind: back` choice (the card's Topics) takes the first cell, which is otherwise empty, so the numbers never move when a card opens. Entries marked `pin` (a menu's Leave, the card's Leave) sit right after the last choice when the list fits, and in the cell before More on every page when it does not (guard 4). The client pages the list with the same page split as a level, and More cycles.
- **Labels** (owner ruling 1, 2026-11-30): a card shows Accept, Topics and Leave as words; a pinned Leave keeps its word (C41); every other choice shows its number with its marker's sign (`!1`, `?2`, `*3`, `x4`); aria always carries the words (D30). A heard topic is dim and still presses (C5).
- **Cards** (R3, D29, C12): Topics, Accept and Leave. `menu.Entry` gains `Hidden`, `Back` and `DeckLabel`; each card adds a hidden `farewell` entry (the deck's Leave, which ends the talk silently) and marks its `no` entry as the back choice, drawn "Topics" in Back's heavy edge with a corner ‹ ("‹Topics" is one character more than a cell line holds). The card's text is unchanged byte for byte except its footer (below).
- **Enter** (owner ruling 5): Enter only turns pages. A talk list and both cards are `NoEnter`: Enter answers nothing there, and leaving takes Leave. Their footer reads "Type a number." (a telnet change the owner approved). Prompt menus keep Enter for their default.
- **Free text** (D28, C13; owner ruling 2): the deck greys with "Type your answer" (`Top.note`). No Cancel: no free-text question carries a leave response.
- **The pager's stop** (#976, owner 2026-11-30; C14): Next (an empty line) and Stop (`q`), with "Page N of M" as the note. Any other press ends the paging as a typed line does.
- **A talk's answer paging** (owner ruling 4, option A): pages break only inside the NPC's answer; the topic list (heading, entries, footer) is never split: it sits under the last answer page when it fits the room left, else starts a page of its own; a list taller than a page pages between whole entries. A game menu's text travels with its keep-together units (`menu.RenderParts`, `events.Message.Units`) and the one cutter (`pager.Cut`) keeps them. While a list page is still ahead the stop line reads "q for topics" and `q` shows the list's page; the deck shows Next and Topics. Before a card (Accept and Leave) the stop line reads "q for choices" and the deck's button reads Choices (C71). Pages follow the real screen with no 10-row floor (`pager.MinScreenRows`), so a sideways phone (9 rows) gets pages of 7 whose first row stays on screen.
- **A fight** (owner ruling 3): a fight closes an open talk ("You break off your talk with X as the fight begins") and the deck shows the combat state at once; a talk button still on screen is refused as stale.
- **Binding** (P29; C6 to C10): every choice id is issued by `buttons.IssueMenu` for one owner (the open game menu, the question's menu object or the free-text question itself, or the page stop now showing), and re-issued only when the owner changes. A press carries its owner in `events.Input.Owner`; `processInput` refuses a press whose owner is no longer open before any routing, so a late tap never answers a later question or pages a later reply. A press sends what typing would (C7), so every existing rule runs unchanged.
- **Re-sending** (C11): the deck goes again after every input and on `MenuChanged`; a new set of choices holds the deck 500 ms and a choice press waits for it (C19, C20).
- **The Map tab** (D31, C15): under a prompt its T holds; while pages wait or a talk is open it stays live.
- **Interim (P24, C16):** P17's prompt half waits for plan 3c's Flee: a prompt opened in a fight shows its choices and the Map tab's T held until then; typed `flee` still closes a non-modal prompt and runs.
- The playtest harness reads no card text (plan 3f E50); its goals are prose, and the one text change (the `NoEnter` footer) is read by no harness code.
```

- [ ] **Step 4: Patch notes**

Check first that #975 (plan 3a-2) has not been deployed: the 2026-11-28 entry's interim line has then never reached players. Read the latest session handoff memory's deploy line (the last deploy recorded is `41a002523` on 2026-11-25, before #975). If it has been deployed, keep the line and let the new entry stand above it.

Remove from the "2026-11-28: Interact by touch" entry the line:

```markdown
- Conversations and lock picking still need a typed answer for now.
```

Add at the top of `docs/PATCH_NOTES.md`, under the title (the date is the merge day):

```markdown
## 2026-12-01: Talking and answering by touch

- On a phone or tablet, talking to someone turns the buttons above the command box into the conversation's choices. Each topic shows its number. A ! marks a quest on offer, a ? marks a quest to hand in, and a * marks a topic worth asking about. Topics you have already heard look dimmer.
- Leave ends the conversation from any page of topics. When there are more topics than fit, More shows the rest.
- When someone offers a quest or a sale, the buttons read Topics, Accept and Leave. Topics takes you back to the list, and Leave ends the talk.
- A question with choices, such as picking a lock or the question about how much of Gaius you already know, shows its answers as numbered buttons. A question that wants words greys the buttons and asks you to type your answer.
- When a long reply waits for you to read on, Next shows the next page and Stop ends it.
- In a conversation, a topic is never cut between two pages. A long answer comes first, page by page. When the list of topics does not fit under the end of the answer, it starts on a page of its own. Type q, or tap Topics, to go straight to the list.
- When an offer runs past one page, type q, or tap Choices, to go straight to Accept and Leave.
- If you stop a long list of topics part way with q, press Enter to see the whole list again.
- Pressing Enter in a conversation shows the next page, and never ends the conversation. To end it, choose Leave.
- Pages fit your screen, also with your phone on its side, so the top of each page stays in view.
- Typing a number to choose works as before.
```

(Check it with the `dogmud-player-copy` skill: no raw numbers beyond a page count, no dashes, no antithesis, plain words an ESL reader can parse.)

`_datafiles/world/dogmud/templates/help/talk.template` belongs to Tasks 2 and 2A: Task 2's Step 6 rewrites the Enter lines and Task 2A edits it too (read its step for what), each committing its own edit. This task does not edit it, so it is never edited a third time: read it as Tasks 2 and 2A left it, and if it tells the player about long replies or `q` in words that disagree with these notes (q for the topics in a conversation, q for the choices before an offer's Accept and Leave), fix it as a follow-up commit on Task 2A's step, not here.

- [ ] **Step 5: The context audit**

Run: `python tools/context_md_audit.py 2>&1 | head -4`
Expected: phantom counts no higher than master's (run the same command in the main checkout on master first and compare).

- [ ] **Step 6: Commit**

```bash
git add internal/pager/context.md internal/menu/context.md internal/dialogue/context.md internal/conversation/context.md internal/users/context.md internal/events/context.md internal/hooks/context.md internal/buttons/context.md modules/gmcp/context.md docs/README.md docs/superpowers/specs/2026-11-27-touch-command-bar-design.md docs/PATCH_NOTES.md
git commit -F - <<'EOF'
docs: plan 3f's packages, files, spec section 8 and patch notes (#779, #976)

The package contexts carry the revision's names (NoEnter, RenderParts,
Message.Units, pager.Part and the one cutter, StopLine's skip forms,
MinScreenRows, skipToLocked, PageStop.SkipTo), the spec's section 8
states the owner's five rulings of 2026-11-30, and the patch notes tell
players a topic is never cut between pages, q skips to the topics or the
choices, Enter no longer ends a conversation and pages fit a sideways
phone.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---


### Task 11: Full gate and the headless check

Revised 2026-12-01 for the owner's rulings of 2026-11-30: Step 7 keeps the new-character check (Dewey, the route question, a card, a typed answer, a page stop), and the new Step 8 re-runs the live cases that led to ruling 4 (Crier Toke, Garve and Delk at 360x800 and 780x304, as run on 2026-11-30 from `C:/tmp/dogmud-3f-context/paging-research/`) and checks option A's outcomes: no page ends inside an entry, a list sits whole under the answer or starts a page of its own, a sideways page keeps its first row on screen, `q` and the deck's skip button go to the list or the card, Enter after the last page keeps the talk open, and the deck shows Next and Topics (Choices before a card, C71) while an answer pages. Step 8 runs first against a master build, where the same checks must fail, so they are shown able to fail. The desktop comparison and the audit move to Steps 9 and 10.

Second pass (blind review, 2026-12-01): a deck tap sends no echo, so the server writes the next page over the stop line's row (`world.go:1089-1091`, `connections.SendReplacingPrompt` at `internal/connections/prompt.go:154-165`) and the page break leaves no trace in the terminal; the 2026-11-30 run typed `''` and kept every stop line. Step 8 therefore turns pages with a typed Enter, taps Next once only (checking the note instead), and gates every typed line on the terminal's own stop line, which works on master too.

Third pass (2026-12-01): a deck tap that turns a page records the overwritten row (`__breaks`) so `__pg` still breaks there, and the Topics skip is typed (`q`), its button read from `__deck()` only; a deck answer's reply is read from the prompt row it overwrites (`__markTap`); `topOnScreen` and `shown` read the page on screen while a stop waits; `__pg` prints the buffer's length against its cap; Enter-keeps checks count only list and break-off lines (`__talkLines`), since Hub Square prints emotes and tips; a new case shows C87 (a list cut by q comes back once on Enter); every boot runs the fixed `C:/tmp/dogmud-boot-check/boot-check.exe` (the `dogmud-shipping` skill's firewall rule); new characters carry a per-run suffix.

- [ ] **Step 1: gofmt**

Run: `gofmt -l internal/ modules/ *.go`
Expected: no output.

- [ ] **Step 2: Build and the whole suite**

Run: `go build ./... && go test ./... -count=1 2>&1 | tail -40`
Expected: every package `ok` or `no test files`.

- [ ] **Step 3: Guard 9's time step as CI runs it**

Run: `go test -run "^TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck$" -count=1 -timeout 300s ./modules/gmcp/` (`.github/actions/codegen-and-test/action.yml:86-88`). If Task 7 added a timing test that calls `skipTimingUnderRace`, it must be in that step's pattern too; run the pattern as the step has it.
Expected: `ok`.

- [ ] **Step 4: Lint at CI's pin**

Run: `bash tools/lint.sh`
Expected: `0 issues.`

- [ ] **Step 5: The JavaScript job** (CI's three loops, as 3a-2 Task 18 Step 6 runs them)

```bash
git ls-files '*.js' | while IFS= read -r f; do case "$f" in *.min.js) continue;; esac; if [ -f .jshintignore ] && grep -Fxq "$f" .jshintignore; then continue; fi; node --check "$f" || echo "SYNTAX $f"; done
for t in tools/jstest/*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
for t in tools/webclient-tests/*.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no `SYNTAX` and no `FAIL` lines.

- [ ] **Step 6: Boot smoke**

Run: `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
Expected: `ok`.

- [ ] **Step 7: The headless check: new characters**

Boot the worktree on private ports with the `dogmud-shipping` skill's boot recipe (its override moves every port off the owner's), but run the server in the background through PowerShell so its Windows PID is known: never the owner's ports, kill only that PID. The same boot also seeds the admin profile Step 8 logs in with (the playtest materializer, `internal/playtestprofiles/materialize.go:92-110`, as the 2026-11-30 live run did: `paging-research/override.yaml` and `manifest.yaml`). Build and write the override and the manifest (Git Bash; both are scratch, in the session scratchpad, in a folder of their own because the materializer writes `creds.json` beside the manifest):

Every boot in this task runs one fixed executable path, `C:/tmp/dogmud-boot-check/boot-check.exe`, as the `dogmud-shipping` skill does (its "Build to `boot-check.exe`" note: Windows Firewall keys its rule on the exe's path, so a fixed path never pops a "Windows Security Alert" console dialog). That folder is the detached master worktree Step 8 and Step 9 also boot (decision C93); a branch build is written into it, and the server runs with the branch worktree as its working directory, so it reads the branch's `_datafiles`. Kill the running server before every rebuild (Windows holds a running exe).

```bash
S="<scratchpad, full path>"
mkdir -p "$S/live3f"
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add --detach C:/tmp/dogmud-boot-check master
cd C:/tmp/dogmud-touch-3f && go build -o C:/tmp/dogmud-boot-check/boot-check.exe .
printf 'Network:\n  TelnetPort: [43333]\n  LocalPort: 19999\n  HttpPort: 18090\n  AIPort: 45555\nPlaytest:\n  ProfilesManifest: %s/live3f/manifest.yaml\n' "$S" > "$S/boot-override.yaml"
printf 'entries:\n  - profile: admin\n    start_room: 5203\n    overlays:\n      set_quest_flags:\n        30-newcomer: new\n      set_quest_tokens: ["30-start", "30-rite", "30-woken", "30-end", "88-start", "88-end"]\n' > "$S/live3f/manifest.yaml"
```

(The manifest is the 2026-11-30 run's, word for word: Hub Square 5203, where Crier Toke stands, with quests 30 and 88 done, so Toke offers Find Your Footing and Garve and Delk speak as they did then. `tools/playtest/profiles/admin.yaml` is the profile; `Playtest.ProfilesDir` defaults to `tools/playtest/profiles`, `internal/configs/config.playtest.go:10-14`. The server may write `Server:` keys into the override as it boots, as it did on 2026-11-30; leave them.)

Start it (PowerShell, one call, so `CONFIG_PATH` reaches the child):

```powershell
$S = "<scratchpad, full path>"
$env:CONFIG_PATH = "$S/boot-override.yaml"
$srv = Start-Process -FilePath "C:/tmp/dogmud-boot-check/boot-check.exe" -WorkingDirectory "C:/tmp/dogmud-touch-3f" -NoNewWindow -PassThru -RedirectStandardOutput "$S/boot.log" -RedirectStandardError "$S/boot-err.log"
"server pid $($srv.Id)"
```

Record the printed PID as `<pid>`. Wait for `Select-String -Path "$S/boot.log","$S/boot-err.log" -Pattern 'Server Ready' -Quiet` to print `True` (a Monitor until-loop, never a sleep loop), and check `Select-String -Path "$S/boot.log","$S/boot-err.log" -Pattern '^panic:|goroutine [0-9]+ \[running\]|runtime error'` prints nothing (never grep the bare word `panic`: `GamePlay.MapConsistencyEnforce` has that value). Check `$S/live3f/creds.json` exists (one player, profile `admin`, room 5203). If the server is gone once the call returns, the harness ended it with its shell: run the same call with `run_in_background`.

**The tutorial trap.** No telnet pre-check and no `quit` for a new character: the antechamber is a tutorial room (`TutorialRooms` in `_datafiles/config.yaml:2727`), so a player who logs out there is put in The Void on the next login (`internal/hooks/PlayerDespawn_HandleLeave.go:160-166`), and the characters below would never reach Dewey again. Never log out between creating a character and testing a tutorial NPC. Each character is made through the web client itself, in the live-shot session that takes its shots, and every shot is taken in that one login. `live-shot.js` types a session's `username` and then its `password` as the first two lines (`tools/webshot/live-shot.js:197-200`), so `"username": "new"` starts creation and `"password"` answers the name question; the steps then answer the rest of creation (`internal/inputhandlers/login.go:331-404`: password, the password again, the optional email (an empty line; `EmailOnJoin: optional` in `config.yaml:2751`), and the confirm; the screen reader question is never asked on a web client). The route question is answered by tapping the deck's 1, which also gives the route question's shot.

Guard 4 (paging keeps Leave's cell) is covered by the jstests only (Task 8, `touchdeck-choices.test.js`). Dewey's list for a new character is short (most of `_datafiles/world/dogmud/dialogue/newcomer_antechamber/9491.yaml`'s topics are gated on quest 28's steps), so no headless step reaches a second deck page, and none is written for it.

Every deck tap below goes through `__press`, defined in the page by the step after creation; it returns `"no <label>"` when no such button shows, so a missing button is printed, never hidden. `__press(label, back)`: label `"!"` matches the first button whose text starts with `!`; `back` true or false narrows to the card's back-slot Topics or anything else.

Write `"$S/shots.json"` for `tools/webshot/live-shot.js` with `"url": "http://127.0.0.1:18090/webclient-pure.html"`, the Edge path, `"profileDir": "<S>/edge-profile"`, and two sessions, each a new character whose name carries this run's suffix `<r>` (`date +%H%M%S` when the file is written; names allow letters, digits and `_`, 2 to 28 long, `config.yaml:2741-2757`), so a rerun never meets a name the last run took (decision C97): `"username": "new", "password": "touchup<r>"` with `emulate {width: 360, height: 800, dpr: 3, mobile: true, touch: true}` (name tag `360`), then `"username": "new", "password": "touchside<r>"` with `{width: 780, height: 304, dpr: 3, mobile: true, touch: true}` (tag `780`). (Navigating to the second session drops the first one's socket; that character is never used again, and is never logged out by a command.) Each session's steps, with `<tag>` filled in:

```json
[
  { "send": "pass3f", "after": 1500 },
  { "send": "pass3f", "after": 1500 },
  { "send": "", "after": 1500 },
  { "send": "y", "after": 4000 },
  { "tail": 14 },
  { "eval": "window.__press = function (label, back) { var b = [].slice.call(document.querySelectorAll('#touch-deck button.deck-srv')).filter(function (x) { var hit = label === '!' ? x.textContent.charAt(0) === '!' : x.textContent === label; return hit && (back === undefined || (x.className.indexOf('deck-choice-back') >= 0) === back); })[0]; if (!b) return 'no ' + label; b.click(); return 'tapped ' + b.textContent; }, true" },
  { "eval": "matchMedia('(pointer: coarse)').matches" },
  { "eval": "[(Dashboard._deckState.top || {}).state, [...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return b.textContent; })]" },
  { "shot": "C:/tmp/dogmud-touch-3f/shot-<tag>-route.png" },
  { "eval": "__press('1')" },
  { "wait": 4000 },
  { "tail": 8 },
  { "eval": "((GMCPStructs.Room || {}).Info || {}).name" },
  { "send": "talk dewey", "after": 2500 },
  { "eval": "[Dashboard._deckState.top.state, Dashboard._deckState.top.note || '', [...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return b.textContent; })]" },
  { "eval": "__press('Topics', false)" },
  { "wait": 2500 },
  { "eval": "[Dashboard._deckState.top.state, [...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return b.textContent; })]" },
  { "shot": "C:/tmp/dogmud-touch-3f/shot-<tag>-talk.png" },
  { "eval": "__press('!')" },
  { "wait": 2500 },
  { "eval": "[Dashboard._deckState.top.state, [...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return [b.textContent, b.className.indexOf('deck-choice-back') >= 0]; })]" },
  { "eval": "__press('Choices')" },
  { "wait": 2500 },
  { "eval": "[...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return [b.textContent, b.className.indexOf('deck-choice-back') >= 0]; })" },
  { "shot": "C:/tmp/dogmud-touch-3f/shot-<tag>-card.png" },
  { "send": "", "after": 2000 },
  { "eval": "[Dashboard._deckState.top.state, menuOpen]" },
  { "eval": "__press('Leave')" },
  { "wait": 2000 },
  { "eval": "Dashboard._deckState.top.state" },
  { "send": "password", "after": 2000 },
  { "eval": "[Dashboard._deckState.top.state, (document.querySelector('#touch-deck .deck-note') || {}).textContent, document.querySelectorAll('#touch-deck .deck-held').length]" },
  { "shot": "C:/tmp/dogmud-touch-3f/shot-<tag>-typing.png" },
  { "send": "nope", "after": 2000 },
  { "send": "set pagesize 10", "after": 1500 },
  { "send": "help", "after": 2500 },
  { "eval": "[Dashboard._deckState.top.state, (document.querySelector('#touch-deck .deck-note') || {}).textContent, [...document.querySelectorAll('#touch-deck button.deck-srv')].map(function (b) { return b.textContent; })]" },
  { "shot": "C:/tmp/dogmud-touch-3f/shot-<tag>-pages.png" },
  { "eval": "__press('Stop')" },
  { "wait": 2000 },
  { "eval": "Dashboard._deckState.top.state" },
  { "send": "set pagesize auto", "after": 1500 }
]
```

Run `node tools/webshot/live-shot.js "$S/shots.json"`. The first `tail` must show "How much of Gaius do you already know?", its three numbered answers and the footer "Type a number." (`internal/usercommands/start.go:72-80`: the route menu has no `Default` and no `Leave`, so its footer is the plain one), with the prompt row `.: ` as its last line; if creation asked something else first, add a `send` for it before that `tail` and run again. Expected evals, in order: `true` (`__press` defined); `true` (coarse pointer); `["prompt", ["1", "2", "3"]]` (the route question's answers as numbers, owner ruling 1); `"tapped 1"`; `"The Threshold"` (room 6258, where Dewey stands: the character is in the antechamber, never The Void; stop here if not); after `talk dewey`, either `["dialogue", "", [...numbers, "!" before the offer's..., "Leave"]]` or, when Dewey's opener and list run past a page (sideways pages are 7 rows, C44, so expect it there), `["pages", "Page 1 of <N>", ["Next", "Topics"]]`; then `"tapped Topics"` when it paged, else `"no Topics"`; then `["dialogue", [...numbers..., "Leave"]]` in both cases (Topics went to the list, C42 drops no list page: if the list itself still pages, the state is `"pages"` with `["Next", "Stop"]`; then add a `send` of `""` and an eval, and read the list); `"tapped !..."`; after it, either the card already (`["dialogue", [["Topics", true], ["Accept", false], ["Leave", false]]]`) or the pitch paging (`["pages", [["Next", false], ["Choices", false]]]`, C71); then `"tapped Choices"` or `"no Choices"`; the card showing: `[["Topics", true], ["Accept", false], ["Leave", false]]`; after the Enter on the card, `["dialogue", true]` (owner ruling 5 and C40: Enter answers nothing on a card, the card stays); `"tapped Leave"`; `"free"` (the deck's Leave ended the talk); `["prompt", "Type your answer", <held cells: 6 upright, 11 sideways>]`; `["pages", "Page 1 of <N>", ["Next", "Stop"]]` (the help reply holds no list or card, so Stop); `"tapped Stop"`; `"free"`. The second `tail` shows the tutorial's arrival text. Then read each screenshot:
- **route**: the route question's text above the deck, the first cell empty, then 1, 2 and 3, no arrows.
- **talk**: upright, the first cell empty, the numbers from the second cell, Leave right after the last one, no arrows; sideways, the same in the 5 by 3 column with Menu last.
- **card**: Topics top left with Back's heavy edge and a small ‹ in its corner, then Accept and Leave.
- **typing**: "Type your answer" across the first row, the other cells greyed, Menu live sideways.
- **pages**: Next and Stop, then "Page 1 of N" to the row's end.

Every label sits on one or two lines inside its button. Then kill this server by its PID (`Stop-Process -Id <pid>`, PowerShell), and only that one. The two new characters are left logged in until the socket closes; they are never logged out by a command, and they are not used again.

- [ ] **Step 8: The headless check: the 2026-11-30 live cases under option A, master first**

The live run that led to owner ruling 4 (`C:/tmp/dogmud-3f-context/README.md`, "What the live run found") is re-run with the admin profile the boot seeds: Crier Toke at Hub Square 5203, Garve at Squatter's Hollow 5234, Delk at Hunter's Hollow 5290, at 360x800 (a 21 by 38 terminal on 2026-11-30) and 780x304 (9 by 59). It runs four times, each on a fresh boot (the materializer reseeds the admin profile with new credentials at every boot, `internal/playtestprofiles/materialize.go:41-73`, so every run meets the three NPCs in the same state): master upright, master sideways, then the branch upright and sideways. Master must fail the option A checks; that is the proof they can fail. This is Claude's own check, not an owner punchlist, so the admin commands the 2026-11-30 run used (`teleport`, `questtoken 33-start`, from `paging-research/run-up3.log`) are fine here. The admin profile starts in Hub Square, which is not a tutorial room; even so, no step types `quit`, and every typed line after the first of a case goes through `__typeIf`, which types only when the terminal's own last row says it should (a stray `q` with nothing waiting would run as a command).

**How pages are turned.** A typed Enter at a stop is echoed, so the stop line's row stays in the terminal and `__pg` can find every page break, as on 2026-11-30 (`run-up3.log:191-213`). A deck tap is not echoed: the next page is written over the stop line's row (`world.go:1089-1091`; `internal/connections/prompt.go:154-165`), so two pages read as one. So every case turns its pages by typed Enter (`typeIf('pages', '')`); one case taps Next once and checks the deck's note instead, and that case's first page break is not checked by `inside`.

Write `"$S/live3f/pg.js"` with the Write tool (it is evaluated in the page once per session; it defines helpers that read the xterm buffer, as `live-shot.js`'s own `screenTail` does at `tools/webshot/live-shot.js:129-139`):

```js
// pg.js: the plan 3f live check's helpers, defined in the web client page.
// __markNow marks the row the next typed line is echoed on; __pg cuts the
// rows printed since into the pages the stop lines separate and reports
// what option A forbids: a page whose first row continues an entry (a
// wrapped label or a Detail line, indented 8 or more) or is the footer
// alone; a list that neither sits whole on one page nor opens its page;
// and whether the newest page's first row is still on screen. It reads the
// terminal only, so it runs on master as well as on the branch.
window.__STOP = /^Page (\d+) of (\d+): Enter, q (to stop|for topics|for choices)/;
window.__PROMPT = /^\[.*\]:/;
// Rows that are not a reply's but can land between its pages: the two tip
// forms (hooks/Looking_HandleLookTips.go:43 "TIP:", hooks/
// NewRound_BroadcastTips.go:32 "[Tip]") and a room emote or arrival. Add any
// other ambient line the log shows before calling a list check a fault.
window.__FOREIGN = /^(TIP:|\[Tip\])|^[A-Z][\w' ]* (arrives|leaves|glances|nods|waves|smiles|shrugs|looks|stretches|yawns)\b/;
window.__markNow = function () { var b = term.buffer.active; window.__mark = b.baseY + b.cursorY; return window.__mark; };
// The rows from row from to the cursor, leaving out xterm's soft-wrapped
// continuation rows (a long echo of the typed line); the game wraps its own
// text, so its rows are never soft-wrapped.
window.__rowsFrom = function (from) {
  var b = term.buffer.active, end = b.baseY + b.cursorY, out = [], y, l;
  for (y = from; y <= end; y++) {
    l = b.getLine(y);
    if (l && l.isWrapped) continue;
    out.push({ y: y, text: l ? l.translateToString(true) : '' });
  }
  return out;
};
// Whether the terminal's last row is a page stop: pages are waiting.
window.__waiting = function () {
  var b = term.buffer.active, l = b.getLine(b.baseY + b.cursorY);
  return !!l && window.__STOP.test(l.translateToString(true));
};
// Rows where a deck tap turned a page: a tap is not echoed, so the next
// page is written over the stop line's row (world.go:1089-1091,
// connections.SendReplacingPrompt); __tap records that row here so __pg
// still breaks the page there.
window.__breaks = [];
// For a deck press that answers a menu (not a page turn): its reply is
// written over the prompt row too, so the reply starts at the cursor row,
// not the row after it.
window.__markTap = function () { var b = term.buffer.active; window.__mark = b.baseY + b.cursorY - 1; return window.__mark; };
window.__pg = function () {
  var b = term.buffer.active, rows = window.__rowsFrom(window.__mark + 1);
  var pages = [[]], stops = [], starts = [window.__mark + 1], inside = [], heading = -1, footer = -1, opens = false, k;
  rows.forEach(function (r) {
    var m = window.__STOP.exec(r.text);
    if (m) { stops.push(m[0]); pages.push([]); starts.push(r.y + 1); return; }
    if (window.__breaks.indexOf(r.y) >= 0) { stops.push('(tapped Next)'); pages.push([]); starts.push(r.y); }
    if (window.__PROMPT.test(r.text)) return;
    pages[pages.length - 1].push(r.text);
  });
  // While a stop waits, the last "page" is the empty one after it: the
  // page on screen is the one before.
  var waiting = window.__waiting();
  var cur = waiting && pages.length > 1 ? pages.length - 2 : pages.length - 1;
  for (k = 1; k < pages.length; k++) {
    var first = pages[k].filter(function (t) { return t.trim() !== ''; })[0] || '';
    if (/^ {8,}\S/.test(first) || /^Type a number/.test(first)) inside.push({ page: k + 1, opensWith: first });
  }
  pages.forEach(function (p, i) {
    var firstText = p.filter(function (t) { return t.trim() !== '' && !window.__FOREIGN.test(t); })[0] || '';
    p.forEach(function (t) {
      if (/^Talking with /.test(t)) { heading = i + 1; opens = /^Talking with /.test(firstText); }
      if (/^Type a number/.test(t)) footer = i + 1;
    });
  });
  return { rows: term.rows, cols: term.cols, stops: stops, inside: inside,
           list: heading < 0 ? null : { heading: heading, footer: footer, opensPage: opens, ok: opens || heading === footer },
           topOnScreen: starts[cur] >= b.viewportY,
           shown: pages[cur].filter(function (t) { return t.trim() !== ''; }),
           // xterm keeps rows plus its scrollback; once length reaches that
           // cap old rows are trimmed and every row index (the mark, the
           // breaks) shifts, so a run that reaches it must be split.
           length: b.length, cap: term.rows + term.options.scrollback, mark: window.__mark };
};
window.__deck = function () {
  var t = (Dashboard._deckState || {}).top || {};
  return [t.state, t.note || '', [].slice.call(document.querySelectorAll('#touch-deck button.deck-srv')).map(function (x) { return x.textContent; }),
          typeof menuOpen !== 'undefined' ? menuOpen : null];
};
window.__tap = function (label) {
  var b = [].slice.call(document.querySelectorAll('#touch-deck button.deck-srv')).filter(function (x) { return x.textContent === label; })[0];
  if (!b) return 'no ' + label;
  if (window.__waiting()) { var t = term.buffer.active; window.__breaks.push(t.baseY + t.cursorY); }
  b.click();
  return 'tapped ' + label;
};
// Types text only when the terminal says it is wanted: 'pages' while a page
// stop is the last row, 'dialogue' while a game menu is open and no page
// waits. Read from the terminal and Char.Menu, never the deck, so master,
// whose deck has no pages state, is driven the same way.
window.__typeIf = function (state, text) {
  var ok = state === 'pages' ? window.__waiting()
         : state === 'dialogue' ? (typeof menuOpen !== 'undefined' && menuOpen === true && !window.__waiting())
         : false;
  if (!ok) return 'skipped: not at ' + state;
  var i = document.getElementById('command-input');
  i.value = text;
  i.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  return 'typed ' + JSON.stringify(text);
};
window.__quiet = function () {
  return window.__rowsFrom(window.__mark + 1).map(function (r) { return r.text; })
    .filter(function (t) { return t.trim() !== '' && !window.__PROMPT.test(t); });
};
// The rows since the mark that show the talk list again or a break-off
// line. Room emotes, tips and ambient lines may arrive at any time (Hub
// Square has them), so only these two are counted.
window.__talkLines = function () {
  return window.__quiet().filter(function (t) { return /^Talking with |break off/.test(t); });
};
```

Write `"$S/live3f/mk3f.js"` with the Write tool (a generator like the 2026-11-30 run's `paging-research/mk.js`; it reads the credentials the boot wrote, so nothing secret is copied into the plan or a log):

```js
// mk3f.js <S> <tag> <width> <height>: writes <S>/live3f/shots-<tag>.json for
// tools/webshot/live-shot.js: the 2026-11-30 live cases re-run on plan 3f
// (or on master, for the baseline).
'use strict';
const fs = require('fs');
const [S, tag, w, h] = process.argv.slice(2);
const dir = S + '/live3f';
const who = JSON.parse(fs.readFileSync(dir + '/creds.json', 'utf8')).players[0];
const helpers = fs.readFileSync(dir + '/pg.js', 'utf8');
const R = 'C:/tmp/dogmud-touch-3f';
const steps = [{ eval: helpers + '\ntrue' }];
const say = (s) => steps.push({ eval: JSON.stringify('>>> ' + s) });
const mark = () => steps.push({ eval: '__markNow()' });
const send = (cmd) => { say('SEND ' + JSON.stringify(cmd)); mark(); steps.push({ send: cmd, after: 2500 }); };
const look = (name) => { steps.push({ eval: '__pg()' }); steps.push({ eval: '__deck()' }); steps.push({ shot: `${R}/shot-3f-${tag}-${name}.png` }); };
const tap = (label) => { say('TAP ' + label); steps.push({ eval: '__tap(' + JSON.stringify(label) + ')' }); steps.push({ wait: 2500 }); };
const typeIf = (state, text) => { say('TYPE ' + JSON.stringify(text) + ' at ' + state); steps.push({ eval: '__typeIf(' + JSON.stringify(state) + ',' + JSON.stringify(text) + ')' }); steps.push({ wait: 2500 }); };
// Pages on by typed Enter until no page waits: up to max Enters, each one
// skipped once the last row is no longer a stop (a loop live-shot cannot
// write, unrolled).
const pageOut = (name, max) => { for (let i = 1; i <= max; i++) { typeIf('pages', ''); look(name + '-enter' + i); } };
const enterKeeps = (name) => {
  say('ENTER after the last page');
  mark();
  typeIf('dialogue', '');
  steps.push({ eval: '__talkLines()' });
  steps.push({ eval: '__deck()' });
  steps.push({ shot: `${R}/shot-3f-${tag}-${name}.png` });
};
// A deck press that answers a menu (not a page turn): its reply starts on
// the prompt row it overwrites.
const tapAnswer = (label) => { say('TAP ' + label + ' (an answer)'); steps.push({ eval: '__markTap()' }); steps.push({ eval: '__tap(' + JSON.stringify(label) + ')' }); steps.push({ wait: 2500 }); };

send('set pagesize auto');
send('set pagesize');
steps.push({ tail: 3 });
// Case 0: talk toke, fresh, paged by Enter alone (no q), so every page
// break of the 2026-11-30 run is shown: on master page 2 opens inside
// entry 1 ("town?", run-up1.log:65-78); on the branch it never does.
send('talk toke'); look('toke0-p1');
pageOut('toke0', 4);
enterKeeps('toke0-enter');
// Case 1: talk toke again. The deck's Topics is read from __deck() at p1;
// the skip itself is a typed q, so its page break stays in the terminal.
send('talk toke'); look('toke-p1');
typeIf('pages', 'q'); look('toke-topics');
pageOut('toke', 4);
enterKeeps('toke-enter');
// Case 1b (C42, C87): q on the list's own pages cuts it; the next Enter
// shows the list again, once; after paging it out, Enter shows nothing.
send('talk toke'); look('toke2-p1');
typeIf('pages', 'q'); look('toke2-list');
typeIf('pages', 'q'); look('toke2-cut');
say('ENTER after the cut'); mark();
typeIf('dialogue', '');
steps.push({ eval: '__talkLines()' });
look('toke2-again');
pageOut('toke2-again', 4);
enterKeeps('toke2-enter');
// Case 2: the seven mouths, Toke's topic 3; Next tapped once (its note
// checked), then typed Enters.
send('3'); look('mouths-p1');
tap('Next'); steps.push({ eval: '__deck()' });
pageOut('mouths', 5);
enterKeeps('mouths-enter');
// Case 4: the offer card, Find Your Footing: a typed q at its first page,
// then the card's Topics back to the list, paged out, then Leave.
send('1'); look('offer-p1');
typeIf('pages', 'q'); look('offer-q');
pageOut('offer', 3);
tapAnswer('Topics'); look('offer-topics');
pageOut('offer-list', 6);
steps.push({ eval: '__deck()' });
tap('Leave'); steps.push({ eval: '__deck()' });
// Case 3: Garve's answer of 859 characters, after quest 33's start.
send('questtoken 33-start'); steps.push({ tail: 6 });
send('teleport 5234'); typeIf('pages', 'q');
send('talk garve'); look('garve-p1');
pageOut('garve', 4);
send('1'); look('garve-arrive-p1');
pageOut('garve-arrive', 6);
enterKeeps('garve-enter');
// Case 5: Delk's three entries.
send('teleport 5290'); typeIf('pages', 'q');
send('talk delk'); look('delk-p1');
pageOut('delk', 4);
enterKeeps('delk-enter');

const cfg = { url: 'http://127.0.0.1:18090/webclient-pure.html', edge: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  profileDir: S + '/edge-profile', width: +w, height: +h,
  sessions: [{ username: who.username, password: who.password,
    emulate: { width: +w, height: +h, dpr: 3, mobile: true, touch: true }, steps: steps }] };
fs.writeFileSync(`${dir}/shots-${tag}.json`, JSON.stringify(cfg, null, 1));
```

(`teleport`'s room text has no list, so a typed `q` at its stop drops the rest, as on 2026-11-30; `__typeIf` types it only when the room text paged.)

**8a. Master, the baseline.** Build master into the fixed path from the detached master worktree Step 7 made (Step 7's server is already killed, so the exe is free):

```bash
cd C:/tmp/dogmud-boot-check && go build -o boot-check.exe .
```

Boot it with Step 7's PowerShell call, `C:/tmp/dogmud-boot-check` in place of the 3f worktree in `-WorkingDirectory` (the `-FilePath` is the same fixed exe); record its PID; wait for `Server Ready` and a rewritten `creds.json`. Then:

```bash
node "$S/live3f/mk3f.js" "$S" master-up 360 800
node tools/webshot/live-shot.js "$S/live3f/shots-master-up.json" > "$S/live3f/run-master-up.log" 2>&1
```

(Run `live-shot.js` from the 3f worktree; it only drives the browser.) Kill master's server by its PID, boot master again the same way (new PID), and run `master-side` at `780 304` the same way. Kill it by its PID. Expected on master, each read from the log (in chunks of at most 400 lines): upright, case 0's `__pg()` after its Enters has `inside` non-empty (page 2 opens with entry 1's wrapped rest, "town?", as on 2026-11-30; case 1's typed `q` drops the rest on master, so case 0 is the one that shows it) and Delk's has `inside` naming the footer alone ("Type a number, or press Enter to"); sideways, `set pagesize` says 10 lines and `topOnScreen` is `false` at `toke0-p1` (the 10-row page on a 9-row screen); `enterKeeps` ends with `menuOpen` `false` (Enter left the talk). If master passes any of these, the check cannot see that fault: fix `pg.js` before going on.

**8b. The branch.** With master's server killed, rebuild the branch into the fixed path (`cd C:/tmp/dogmud-touch-3f && go build -o C:/tmp/dogmud-boot-check/boot-check.exe .`), boot it with Step 7's PowerShell call as written (working directory the 3f worktree; record the PID, wait for `Server Ready` and a rewritten `creds.json`), then:

```bash
node "$S/live3f/mk3f.js" "$S" up 360 800
node tools/webshot/live-shot.js "$S/live3f/shots-up.json" > "$S/live3f/run-up.log" 2>&1
```

Kill it by its PID, boot it again (new PID), and run `side` at `780 304` the same way. Kill it by its PID.

Read both branch logs in chunks of at most 400 lines. Each `__pg()` prints `{rows, cols, stops, inside, list, topOnScreen, shown, length, cap, mark}`, each `__deck()` prints `[state, note, labels, menuOpen]`. First, in every `__pg()` of every run (master's too), `length` must stay below `cap`: once the terminal holds `cap` rows it trims the oldest and every recorded row shifts, so the marks and breaks point at the wrong rows. If a run reaches `cap`, split `mk3f.js`'s cases over two sessions (one boot each) and run again. Expected, in both runs unless a line says which:

1. **Pages fit the real screen.** The `set pagesize` tail reads "Pages follow your screen (N lines)." with N the reported `rows` less 2: 19 at 21 rows upright, 7 at 9 rows sideways (master said 10 sideways).
2. **No page ends inside an entry.** `inside` is `[]` in every `__pg()`: no page opens with a wrapped label's rest, a `Detail` line, or the footer alone. (The mouths case's first break, after the tapped Next, is found through `__breaks`: its `stops` entry reads `(tapped Next)`.)
3. **A list sits whole under the answer, or opens a page of its own.** Every `__pg()` whose `list` is not null has `list.ok: true`: either the heading and the footer are on the same page, or the page holding "Talking with" starts with it (`opensPage: true`). `opensPage` skips leading rows that are not the reply's (a room emote, an ambient line or a tip that arrived between pages and was printed before the page): it takes the first row that is not one of those as the page's first. A row of that kind it cannot tell from the reply can still make `opensPage` false on a correct branch: a known flake, like C96's; read that page's rows in the log before calling it a fault. A list that did not fit the room left under the answer therefore starts its page at its heading (Toke's list, ten entries, most of two rows, is taller than a page at both sizes: `opensPage: true`, `heading` before `footer`).
4. **Sideways pages keep their first row on screen.** In `run-side.log` every `__pg()` has `topOnScreen: true`. While a stop waits it measures the page on screen (the one before the stop), so on master it reads `false` at Toke's pages.
5. **The deck while an answer pages.** At `toke0-p1`, `toke-p1`, `mouths-p1`, `garve-p1` (when it pages) and `garve-arrive-p1`: `__deck()` is `["pages", "Page 1 of <M>", ["Next", "Topics"], true]` and the last entry of `stops` ends in "q for topics". At `offer-p1` (a card's pitch): `["pages", "Page 1 of <M>", ["Next", "Choices"], true]` and "q for choices" (C71). On a page that already shows the list's first line, or a later one, the second button is Stop and the stop line says "q to stop" (C42).
6. **A tapped Next turns one page.** The `__deck()` right after `TAP Next` in the mouths case shows `"Page 2 of <M>"`.
7. **Topics, Choices and `q` skip ahead.** The deck's Topics is checked at `toke-p1` through `__deck()` (item 5); the skip itself is a typed `q`, so its page break stays in the terminal: at `toke-topics`, `shown` starts with "Talking with Crier Toke" (Toke's list opens its page, the page holding its first entry, C86). After `TYPE "q" at pages` at `offer-q`, `shown` holds the card (its Accept and Leave rows and "Type a number.") and, once no page waits, `__deck()` is `["dialogue", "", ["Topics", "Accept", "Leave"], true]`. `offer-topics` (the card's Topics, line 2, a deck answer whose reply starts on the prompt row: `__markTap`) has `list.heading` 1 and `shown` or its first page holding "Talking with Crier Toke".
8. **Enter after the last page keeps the talk open.** Every `enterKeeps` prints `typed ""`, then `__talkLines()` as `[]` (no list shown again and no "break off" line; room emotes, tips and ambient lines may appear and are not counted), then `__deck()` as `["dialogue", "", [...the list's numbers with their marks..., "Leave"], true]`. A `skipped:` there means pages still waited: raise that case's `pageOut` count and run again. (Master ended these with `menuOpen` `false`.)
9. **Ruling 1 on the deck.** The talk lists show numbers led by their marks (`!1` on Toke's offer, `*` on the marked topics) and Leave as its word; the card shows Topics, Accept and Leave as words.
10. Case 4 ends with `__deck()` in `dialogue` before `TAP Leave` (the `pageOut` reached the list) and `["free", "", [...], false]` after it: the deck's Leave ended the talk.
11. **A cut list comes back once (C42, C87).** In case 1b: `toke2-list` shows the list's first page with the stop "q to stop" (C42: the list is on its own pages now); `toke2-cut` has no stop waiting and `__deck()` in `dialogue`; the `__talkLines()` after `ENTER after the cut` holds "Talking with Crier Toke" (the list shown again, paged if it is taller than a page), and `toke2-enter`'s `__talkLines()` is `[]` (only once). Master instead ends the talk at that Enter (`menuOpen` `false`).

Read the screenshots named `shot-3f-<tag>-*.png` for each case: the stop line under each page, Next and Topics (Choices before a card) on the deck while the answer pages, the list's heading at the top of its page when the list starts one, and sideways the page's first row under the room's top edge. Kill every server by the PID recorded at its boot, and only those. The admin save the materializer wrote lives in the worktree's user data: `git -C C:/tmp/dogmud-touch-3f status --short` must show no new tracked or untracked file outside the screenshots before anything is committed. Delete the screenshots before committing anything: they are evidence for the PR body only (the worktree is the working folder for screenshots). Keep `C:/tmp/dogmud-boot-check` for Step 9; its exe now holds the branch build.

- [ ] **Step 9: The desktop web client is unchanged**

Nothing in this plan may change the desktop page beyond the talk list's and the cards' footer ("Type a number.", owner ruling 5) and where a long talk reply's pages break (owner ruling 4). With the branch server up (boot it again the same way, Step 7's PowerShell call, and record its PID), write `"$S/desk.json"` with one session, a new character made the same way: `"username": "new", "password": "deskbranch<r>"` (`<r>` a fresh `date +%H%M%S`), `emulate {width: 1366, height: 768, dpr: 1, mobile: false, touch: false}`; steps: Step 7's four creation `send`s and its first `tail`, then `{"send": "1", "after": 4000}` (the desktop has no deck: the route question is typed), `{"eval": "((GMCPStructs.Room || {}).Info || {}).name"}` (expect `"The Threshold"`), `{"send": "talk dewey", "after": 2500}`, `{"eval": "[...document.querySelectorAll('#touch-deck button')].filter(function (b) { return b.offsetParent !== null; }).length"}` (expect `0`), `{"eval": "document.body.className"}`, `{"tail": 20}`, `{"shot": "C:/tmp/dogmud-touch-3f/shot-desktop-branch.png"}`. Run it, then kill the branch server by its PID (`Stop-Process -Id <pid>`). Rebuild master into the fixed path (`cd C:/tmp/dogmud-boot-check && go build -o boot-check.exe .`) and boot it the same way (Step 7's PowerShell call with `C:/tmp/dogmud-boot-check` as `-WorkingDirectory`, the same exe, override and ports; record its PID), and run the same session with `"password": "deskmaster<r>"` and the shot named `shot-desktop-master.png`. Expected: the same eval answers, and the two screenshots read the same side by side (layout, panels, the command box, the talk's text, no deck), except the talk list's last line: "Type a number." on the branch where master reads "Type a number, or press Enter to leave." (compare the two `tail`s). Any other difference is this plan's flaw to fix before the PR. Kill master's server by its PID and remove the worktree (`git worktree remove --force C:/tmp/dogmud-boot-check`; if Windows still holds the exe, PowerShell `Remove-Item -Recurse -Force C:/tmp/dogmud-boot-check` then `git worktree prune`, as the `dogmud-shipping` skill says).

- [ ] **Step 10: The context audit against master**

Run Task 10 Step 5 again. Expected: counts no higher than master's.

---


### Task 12: PR

Revised 2026-12-01 (second pass: C71's Choices, Task 11 Step 8's master baseline): the PR body now names the owner's five rulings of 2026-11-30 and where each landed, the task list includes Task 2A, and the #976 comment points at Malia's renumbered steps (Task 13).

- [ ] **Step 1: Re-run the gate if anything changed since Task 11.**

- [ ] **Step 2: Review**

Run the `superpowers:requesting-code-review` skill on the branch against `master`: a fresh reviewer given the spec, this plan and the diff, not this plan's conclusions. Fix what is real; record what you decline and why in the PR body.

- [ ] **Step 3: Push and open the PR**

Write `"$S/pr-body.md"` with the Write tool, containing:
- a summary of Tasks 1, 2, 2A and 3 to 9;
- the owner's five rulings of 2026-11-30 and where each landed: labels as numbers everywhere but a card (Task 5; a pinned Leave keeps its word, C41); typed-text questions greyed (Task 5, C13); a fight closes the talk on the deck too (guarded in Task 7); option A paging, no topic cut between pages, a list that does not fit under the answer starting a page of its own, `q` with Topics to the page holding the list's first entry (C86) and with Choose to a card's Accept and Leave (C71, C99), a list cut by `q` shown again once on Enter (C87), pages that fit a sideways phone (Tasks 2A, 3, 5, 8; checked live in Task 11 Step 8); Enter never leaves a talk, the talk list's and the cards' footer now "Type a number." on every client (Tasks 1 and 2; the owner approved the telnet change);
- guard 9's numbers from Task 7 (sends per idle round, the allocation and time ratios);
- the headless findings in words: Step 7's screenshots, Step 8's live cases (master's baseline failing as expected, then each of the branch's ten expectations met, with the page counts Toke, Garve and Delk now take at each size beside master's), and the desktop comparison (Step 9);
- the spec corrections table (Task 10 Step 3);
- the interim list (P24, C16): a prompt opened in a fight shows its choices and no Flee until plan 3c;
- the line `Part of #779`, and a line that names #976 without a closing keyword ("This also builds the pager's stop asked for in #976."), never "closes", "fixes" or "resolves" before an issue number anywhere in the body;
- the attribution line `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.

```bash
git push -u origin feature/touch-command-bar-3f
gh pr create --repo pruuk/DOGMud --base master --head feature/touch-command-bar-3f --title "Touch arc 3f: talking and answering by touch (#779)" --body-file "$S/pr-body.md"
```

Confirm that the URL `gh` prints says `pruuk/DOGMud`. Then check the body for closing keywords: `gh pr view <n> --repo pruuk/DOGMud --json closingIssuesReferences` must show an empty list.

- [ ] **Step 4: Watch the checks**

Run: `gh pr checks <n> --repo pruuk/DOGMud --watch`. On red: `gh run view <id> --repo pruuk/DOGMud --log-failed`, fix, push, watch again.

- [ ] **Step 5: Hold the merge for Malia's check**

This slice is player-visible: Task 13 runs before the merge. Once Malia's check passes and the checks are green, merge with `gh pr merge <n> --repo pruuk/DOGMud --merge` (Claude merges its own green PRs, owner 2026-11-27). Comment on #779 with what landed and what later plans pick up (3c: Flee in a prompt, P17); do not close #779. Comment on #976 (the pager's stop) with the PR link and what Malia saw at her steps 5 (an offer's Next and Choose), 11 and 12 (a talk's Next and Topics, a reply's Next and Stop) and 13 (pages sideways), then close it (`gh issue close 976 --repo pruuk/DOGMud`). The owner deploys.

---


### Task 13: Malia's check on the S21

Revised 2026-12-01 for the owner's rulings of 2026-11-30 (second pass: Step 1 boots on private ports with an override; an offer's pitch skips with Choices, C71; step 11 reworded. Third pass: port 8097, never the owner's 8090; the fixed `boot-check.exe` path; a per-run name; keep the page open; step 11's "if a page number still shows". Fourth pass, 2026-12-01: the card's skip button reads Choose, owner ruling C99): the punchlist gains a card that ignores Enter (ruling 5, C40), a talk that stays open after Enter (ruling 5), a talk's answer paging with Next and Topics and a list never split (ruling 4), and pages that keep their first line in view on a phone on its side (ruling 4). Every step is an ordinary player step. A fight closing a talk (ruling 3) has no step: the antechamber has nothing safe to fight before Dewey, so it is held by Task 7's guards only.

The owner's rules: a test a player can see, ordinary player steps only (no teleport, spawn or admin), logins from real creation (`new`), easy names.

- [ ] **Step 1: Serve the branch on the LAN**

The worktree has no `_datafiles/world/dogmud/config-overrides.yaml` (it is gitignored), so a bare boot takes `config.yaml`'s ports: `HttpPort: 80`, which Docker Desktop holds on this machine (`config.yaml:2547-2552`), and the owner's telnet 33333 and 44444, LocalPort 9999 and AIPort 55555. Boot with an override instead, as Task 11 Step 7 does. The web port is 8097 (the 2026-11-30 live run's, `paging-research/override.yaml`), never 8090, the owner's own local web port (decision C94). Check it is free first: `netstat -ano | findstr :8097` (PowerShell) prints nothing; if something holds it, ask the owner which port to use, and never stop what holds it.

Build to the fixed path the `dogmud-shipping` skill uses, `C:/tmp/dogmud-boot-check/boot-check.exe` (its "Build to `boot-check.exe`" note: Windows Firewall keys its rule on the exe's path, so a fixed path never pops a security dialog). Task 11 Step 9 removed that worktree; the folder alone is enough for the exe (decision C93). Write the override (Git Bash; scratch, in the session scratchpad):

```bash
S="<scratchpad, full path>"
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree list | grep -q dogmud-boot-check || mkdir -p C:/tmp/dogmud-boot-check
cd C:/tmp/dogmud-touch-3f && go build -o C:/tmp/dogmud-boot-check/boot-check.exe .
printf 'Network:\n  TelnetPort: [43334]\n  LocalPort: 19998\n  HttpPort: 8097\n  AIPort: 45556\n' > "$S/malia-override.yaml"
```

Start it (PowerShell, one call, so `CONFIG_PATH` reaches the child; no new console window):

```powershell
$S = "<scratchpad, full path>"
$env:CONFIG_PATH = "$S/malia-override.yaml"
$srv = Start-Process -FilePath "C:/tmp/dogmud-boot-check/boot-check.exe" -WorkingDirectory "C:/tmp/dogmud-touch-3f" -NoNewWindow -PassThru -RedirectStandardOutput "$S/malia.log" -RedirectStandardError "$S/malia-err.log"
"server pid $($srv.Id)"
```

Record the PID; wait for `Server Ready` in the two logs (a Monitor until-loop), and check `netstat -ano | findstr :8097` shows that PID listening. If the server is gone once the call returns, run the same call with `run_in_background`. Look up the LAN IP each time: `Get-NetIPAddress -AddressFamily IPv4` (the Wi-Fi row). Give Malia `http://<that IP>:8097/webclient`. Only if her phone cannot reach it, ask the owner to allow the fixed exe through the firewall once (an inbound rule on its path, which needs his admin prompt), and do not add one otherwise. Name `C:/tmp/dogmud-boot-check` in the session handoff while it holds the exe, so the EOD sweep keeps it. When her check is done, stop the server by that PID only (`Stop-Process -Id <pid>`), never by name or port, then remove the folder if it is not a registered worktree.

- [ ] **Step 2: Hand Malia this punchlist** (in a message to the owner to pass on; keep it as plain steps)

Before you start: keep the game page open and the phone's screen on for the whole list. If the page reconnects at any point, make a new character and start again from step 1: a character whose connection drops in the first rooms is moved out of them a minute later (`ZombieSeconds: 60`, `config.yaml:2673`), and cannot reach Dewey again.

1. On the S21, open the address and choose Play in Browser. Type `new` and make a character named `talker` plus today's day and a letter (for example `talker1a`; if the game says the name is taken, change the letter), with password `test`. Do not log out until the last step: the first rooms are a tutorial, and logging out there loses the character's place.
2. Upright. The game asks "How much of Gaius do you already know?". Fold the keyboard (Back), then look at the buttons. Do buttons 1, 2 and 3 show above the command box, with the first cell empty and no arrow buttons? Tap 1.
3. You arrive with Dewey. Tap Interact, then Talk. Do the buttons turn into the conversation's choices: an empty first cell, numbered buttons, the quest's reading like its line in the text (`1 [!]` for `1. [!] ...`), and Leave right after the numbers? Are the arrows gone?
4. Tap a number without the [!]. Does Dewey answer, and do the buttons stay the conversation's? Is that topic dimmer now?
5. Tap the [!] button. If Dewey's words stop part way with "Page 1 of" under them, do the buttons read Next and Choose, with Choose on one line? Tap Choose. Does the card show Topics at the top left (with a heavy edge and a small ‹ in its corner), then Accept and Leave? Tap the command box and press Enter on the keyboard without typing anything, then fold the keyboard. Is the card still there, unchanged? Tap Topics. Are you back at the list?
6. Tap the [!] again (tap Choose first if it shows), then Leave. Does the talk end with no message about breaking off, and do the arrows come back?
7. Talk to Dewey again. Tap the [!] button twice very quickly. Does only the card open (or the page with Choose), with nothing accepted by the second tap? (The quest has not started yet.)
8. Tap Choose first if it shows. On the card, tap Accept. Does the quest start, and do the conversation's buttons come back?
9. With the conversation's buttons showing, tap the command box and press Enter without typing anything, then fold the keyboard. Is the conversation still open, with its buttons? (Enter used to end it.) Tap Leave.
10. Type `password` and press Enter. Fold the keyboard (Back), then look at the buttons. Are the buttons you had (the arrows, Interact) still there but greyed, with "Type your answer" beside them? Tap an arrow and Interact: does nothing happen? Type `nope` and press Enter, fold the keyboard again, then look. Does the game say the password was wrong, and do the arrows come back? (Your password does not change.)
11. Type `set pagesize 10`, then talk to Dewey again. Fold the keyboard. Does the text stop part way, with a line under it that says "q for topics", and Next and Topics on the buttons? Look at the bottom of the text: does the page end after a whole topic, never with a topic's second line waiting on the next page? Tap Next. Does the next page start with a whole line, and does the page number go up? If a page number still shows, tap Topics if it is there. (If the text never stops part way, write that down and go on to step 12.) When the list shows, does it start with "Talking with Dewey" at the top of a page, with no topic split between two pages? Tap Next until the topic buttons come back, then tap Leave.
12. Still at that page size, type `help`. Fold the keyboard (Back), then look at the buttons. Does the reply stop part way, with Next and Stop on the buttons and "Page 1 of" beside them? Tap Next. Does the next page show and the page number go up? Tap Stop. Do the arrows come back? Type `set pagesize auto` afterwards.
13. Turn the phone on its side and talk to Dewey again. Are the choices in the column beside the game, with Menu still at the bottom right? If the text stops part way, look at the top of the game text: can you see the first line of the page (the words just under the line you typed, or the first line after the last page), with nothing cut off above it? Tap Next until the topic buttons come back. Is the line "Talking with Dewey" on screen when its page shows? Tap Leave.
14. On its side, type `password` again. Fold the keyboard (Back), then look at the buttons. Are the arrows and Interact still there, greyed, and does Menu still work while they are? Type `nope`.
15. Anything that looked wrong, cut off, too small, or slow: take a screenshot and say which step.

Paging a long list (guard 4: Leave keeps its cell while More turns the pages) has no step here: Dewey's list for a new character is short, so it is covered by the jstests only (Task 8, `touchdeck-choices.test.js`). A list taller than a page of text, and a list cut by q and shown again on Enter (C87), are checked live in Task 11 Step 8 (Crier Toke), which a new character cannot reach without leaving the tutorial.

- [ ] **Step 3: Record and act**

File each finding as a GitHub issue on `pruuk/DOGMud` (search first; `gh issue create --repo pruuk/DOGMud`), or fix it on the branch when it is this plan's flaw (project rule: a flaw found mid-task widens scope). Then Task 12 Step 5.

---


## Handed to later plans

- **3c (P17's prompt half, C16):** a prompt opened mid-fight keeps Flee in its cell and pressing Flee cancels the prompt first. Until 3c a prompt in a fight shows its choices and the Map tab's T dimmed; typed `flee` closes a non-modal prompt and runs.
- **D28's Cancel (C13):** if a free-text question ever gains a leave response, `prompt.Question` needs a field for it and the free-text top a Cancel choice. None exists today (E23).
- **3a-2's pointer-only note stands:** a desktop with Touch controls set to Always has no long press. Choices have no long press, so this plan adds nothing to it.
- **Tips and ambient room lines inside a page** (the 2026-11-30 live run's finding 6): a tip or a room line that arrives while a reply is being held is not part of it and can land between pages. Option A does not change that, and no ruling asked for it; it stays as it is until someone files it.

## Self-review (controller, 2026-11-30; revised 2026-12-01 for the owner's rulings)

**Owner rulings of 2026-11-30, all five applied.** (1) Labels: words only on a card; every other choice shows its number with its marker's sign, a pinned Leave keeps its word (C41); C4 is replaced and C28 withdrawn (Task 5; fixtures in Tasks 7 and 8; the client needed no change, it never fitted labels). (2) Typed-text questions stay greyed: C13 unchanged (Task 5). (3) A fight closes the talk on the deck too: guarded in Task 7 in `internal/usercommands` (the close, its line, the combat top with no choice id, the stale press) and on the wire in `modules/gmcp`, each shown red by skipping the busy push. (4) Option A paging: Task 2A (keep-together units, one cutter that starts a list on a page of its own when it does not fit the room left, `q` to the list or the card, pages that fit the real screen), Task 3 (`PageStop.SkipTo`), Task 5 (Next with Topics, or Choose before a card, C71, C99), Task 7 (guard fixtures through the real talk), Task 8 (the client rows), Task 11 Step 8 (the 2026-11-30 live cases re-run at both sizes, on master first so every check is seen failing there), Task 13 steps 5, 11 and 13. (5) Enter never leaves a talk: Tasks 1 and 2 (`NoEnter` on the talk list and both cards, C40), guarded in Task 7 and checked in Task 11 Steps 7 and 8 and Task 13 steps 5 and 9. #976 stays in this plan.

**Spec coverage.** Section 8: talk list and cards (Tasks 2, 5, 8), D29's text kept byte for byte but the `NoEnter` footer (Task 1; the owner approved that telnet change), the harness grep (E50, no change needed), prompt buttons (Tasks 3 to 6, 8), a long prompt list paging with its leave entry fixed (C2, C3, Task 8), the pager's stop (C1, C6, C14, Tasks 3, 5, 8) and a talk's answer paging (ruling 4, above). Section 5's prompt and dialogue states (C2), section 6's ids bound to the menu or question and checked in `processInput` before `RouteMenuInput` (C6 to C9, Task 4), the re-send hook points section 6 left to this plan (C11, C36). R3, R4, R5 (Tasks 2, 5). D25 with the pages state (C1). D27 (C17). D28 (C13, a named departure: no Cancel, no data for it). D29 (C12). D30 (C29). D31 (C15, Task 9). P17 (C16, handed to 3c). P24 (the interim line comes out of the patch notes, Task 10). P29 (C6). Guards 1 and 9 (Task 7), 4 and 8 (Task 8). Task 10 rewrites section 8 to state the five rulings.

**Named departures from the spec.** D28's Cancel is not built (C13). ‹Topics is drawn with the ‹ as a corner mark (C21). ‹Topics is sent as `kind: back`, where D29 says `kind: command` with the back shape (C37). D29's "text unchanged" now holds for everything but the talk list's and the cards' footer, which reads "Type a number." (ruling 5, the owner's approved telnet change). Section 8's "Accept on a card is a word; numbers elsewhere" is met as written: the earlier draft's words-when-they-fit departure (C4) is gone, and a pinned Leave keeping its word (C41) follows the approved mockup (`!1 ?2 3 Leave`).

**Kept on purpose.** Opening or closing the Map tab starts a paged talk list at page one, as it does a level and the exits list (C78, `dashboard.js:787-793`; pinned in Task 9).

**Placeholders.** None: the measured guard 9 ratios and the live page counts are recorded at run time in the PR body (Task 12).

**Names across tasks.** Tasks 1, 2 and 2A define the menu, pager, events and users names (`NoEnter`, `RenderParts`, `Message.Units`, `sendMenuText`, `sendMenuText(text, units, card, priority)`, `Message.Card`, `HoldReply(text, units, card)`, `pager.Part{Lines, Units, Card}`, `SkipTo`, `SkipTopics`, `SkipChoices`, `Cut`, `Pages`, `StopLine(page, of, skipTo)`, `MinScreenRows`, `pagerState.list`, `.skip` and `.listCut`, `skipToLocked() string`, `takeListCut()`; C86: q lands on the page holding the list's first entry; C87: after q cuts a list, Enter shows it again once); Task 3 adds `PageStop.SkipTo` ("", "topics" or "choices"), read through `PageStopView()`; Task 5 was revised to them (`ChoiceView`, `Choice.Line`, `Leave || Hidden` pins, `AnswerKind`, `CommandAnswer` returning bool, the deck words Next, Stop, Topics and Choose (Choices until C99) with arias "Next page", "Stop reading", "Skip to the topics" and "Skip to the choices", C71); Task 7's fixtures hold a reply through Task 2A's hook form (`HoldReply(textOut, message.Units, message.Card)`, three arguments, `textOut` the `AnsiParse`d text); Tasks 8 and 9 read the json the server sends (`state`, `top[].kind` `back`, `top[].pin`, `note`) and draw the server's "Topics" with no ‹ (C21) and every label as sent.

## Open questions for the owner

None. C41 was settled by the owner on 2026-12-01: a pinned Leave keeps its word, because "Leave" is more intuitive and does not change, where the last number in a long dialogue does. (The "words only on a card" wording in ruling 1 was Claude's summary of the 2026-11-30 review, not the owner's words.)

Everything else: the owner's five rulings of 2026-11-30 are applied (see the self-review above); every other call is in "Decisions taken without asking"; the named departures are listed above. Reviewed blind in five rounds on 2026-12-01 (rounds 2 to 5 of this plan); the last round found no criticals.

