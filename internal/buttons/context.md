# buttons: Package Documentation

## Overview

The server side of the touch controls' buttons (#781, touch arc spec 2, then
#779, spec 3). The client never builds a command: the server gives each
button an opaque id, the client sends back only the id, and the server turns
it into the line the player would have typed. Spec 2 built movement; plan
3a-1 grew the package to every kind of button, with no player-visible button
of its own: later plans register providers.

## Movement ids (`buttons.go`)

- `FixedIds()`: the six T directions' ids (`m1` north, `m2` south, `m3`
  east, `m4` west, `m5` up, `m6` down). The same in every room and for every
  player (owner ruling 8); the only ids the dark offers.
- `MovementIds(userId, room, known)`: each known exit's id by name; a T
  direction gets its fixed id, any other exit a per-room id (`x` and 8 hex
  digits from `util.RandomHex`) issued to that player for that room. A resend
  in the same room keeps the ids of exits still known.
- `Resolve(userId, roomId, id)`: a fixed id is its bare direction in any
  room; a per-room id is `go <exit>` only in the room it was issued for.
- `Forget(userId)`: drop everything (despawn): movement ids, dark marks and
  every id below.

## Dark marks (`darkmarks.go`)

`RecordDarkMark`, `DarkMarks`, `ClearDarkMarks`, `MarkWall`, `MarkLocked`:
the T directions tried in the dark (ruling 4); `Room.Info` sends them.

## Wire shapes (`protocol.go`)

`Button{id, cell, label, aria, icon, kind, home, dim, long, opens,
longOpens}`, `Top{state, top, reset}` (`Char.Buttons`) and `Level{seq,
parent, back, items, more, stay, state, room}` (`Char.Button.Level`). States
`StatePrompt`, `StateDialogue`, `StateCombat`, `StateAsleep`, `StateFree`;
kinds `KindMove`, `KindCommand`, `KindOtherExits`, `KindBack`, `KindMore`
(the client's paging); homes `HomeFixed`, `HomeShortcut`.

## Every other id (`ids.go`)

Every non-movement id is `b` and 8 random hex digits (`IsButtonId`), per
player, held in one record per player beside the movement ids under the
package's one mutex.

- `RoleId(userId, role)`: a fixed button's id for the session (the five
  `Roles` and `CellOtherExits`); its line is resolved at press time.
- `ShortcutId(userId, cell, key)`: a shortcut cell's content id; new content
  gets a new id and the old one is stale, so a late press never runs as the
  new content.
- Level ids: issued by `Open` (below) for the one open level, each bound to
  its item's object (`Item.Ref`) and the room and state.
- `IssueMenu(userId, owner, answers)` and `ResolveMenu(userId, id)`: ids for
  one menu or prompt question, bound to its object by identity (pass the
  pointer, such as `prompt.Question.Menu`, P29); issuing replaces the last
  menu's ids. Plan 3f wires them into `world.processInput`; until then a
  press on one is stale.
- `Site(userId, id)`: names the button an id stands for in a form that
  outlives the id (a role by slot, a shortcut by cell and content key, a
  level item by its level's descriptor key and its item key, Back by its
  level's descriptor key, a menu id as `menu`), "" for an id not held. Level
  ids are new on every build, so `modules/gmcp` keys its provider failure
  record by this, not by the id.

## Layouts and state (`layout.go`, `state.go`)

`GridOf(deck)` is `GridUpright` (2 by 6), `GridWide` (2 by more than 6),
`GridSideways` (5 by 3) or `GridNone` (no deck, a hidden deck, any other
shape). `CellIndex(deck, name)` places a named cell (`CellUp` .. `CellEast`,
`CellOtherExits`, the five roles, `CellShortcut1`, `CellShortcut2` sideways
only) row-major, 0-based, never on a reserved cell. `StateOf(u)` picks the
state in D25's order: prompt, dialogue (a game menu), combat, asleep, free.
`ShortcutKinds` is the closed list of shortcut providers. `cellShown` says
which states show a cell; the Interact role's cell is empty asleep, since
typed play shows a sleeper nothing of the room (owner ruling R22).

## Providers (`provider.go`, `context.go`)

The `Provider` interface (`Slot`, `Kind`, `Face`, `Line`, `Level`) fills one
slot: a role (no kind) or a shortcut cell (a kind from `ShortcutKinds`).
`Register` at init panics on a wiring mistake; `RegisterForTest` returns its
cleanup; `Providers` lists them; `FuncProvider` builds one from functions.
Both hold the provider as `plainLabels`, which strips colour tags from every
face's and level item's `Label` and `Aria` (`plainText`, through
`ansitags.Parse` with `StripTags`), so a game name with markup (an item's
quest star or adjectives, `Corpse.NameAt` at shapes) reaches the client,
`ShortLabel` and every Back title as plain text.
**`Line` owes the press-time object check (spec section 6).** A role's or a
shortcut's press runs its provider's `Line` and `Press` queues what it
returns: the framework checks a level item's object (`Item.Ref` at
`Item.Need`) but has no ref to check for a role or a shortcut. So a
provider's `Line` must itself confirm that the object its line names is
still here and seen at the sight the action needs (`ctx.Visible().Sees`),
and answer ok false otherwise, which `Press` turns into a stale press.
`Face` is what a cell shows (a shortcut's `Key` names its content; `Dim`
never reads per-round busy state, P19); `LevelFace{Items, Stay}` is a level;
`Item` is one level button bound to `Ref` at `Need` (`messaging.SightFull`
for a named-only action such as Talk). An item brought forward (`Home` is
`HomeShortcut`, P11) names its `Kind` from `ShortcutKinds` (D7's Hint item is
`hint`); any other item names none. A level breaking either rule panics as it
builds (`checkItem`), a provider bug that gmcp's `containButtons` contains;
`Kind` is never sent. `Descriptor{Slot, Key, Long, Path, Titles}` names a
level: `Key` is the content key of the shortcut cell that opened the chain
(empty for a role), `Titles` only names where Back goes. Its `key()` quotes
the slot, `Key` and each path step and joins them with ` > `, so two levels
share it only when slot, content, press and path are the same. `MaxDepth` is
3 (R10). `Context{User, Room, State, Deck, ScreenReader}` reads sight
(`Sight`) and `actions.VisibleHere` (`Visible`) once per build; `NewContext`
takes the deck and the screen reader flag from the player's connection (the
connection's report or the account setting); `Fresh` re-reads state with
nothing cached.

`Item.LongSub` (B2) makes a long press open the deeper level it names; the
button carries the corner mark, and an item never both opens on a tap and has
one (`checkItem`). `Item.Holds` (B31) is the press-time check for an object
`Visible` does not list (a carried item, a container's content, a recipe):
`Press` and `Open` refuse the item as stale when it reports false.

**The screen reader fold (`fold.go`, D30).** A screen reader client has no
long press, so `buildLevel` runs each item through `foldItem`: an item with a
`LongSub` opens that level on a tap, through a path step starting `foldStep`
(`fold:`). Providers never see it: `cleanPath` strips every folded step from
the descriptor before a provider reads it, and `checkItem` refuses a `Sub` or
`LongSub` that starts with it. `foldedTap` finds the item a folded step
stands for, read from the parent level as the provider built it.
`ownedCells(deck)` is how many cells a level's items may take: every cell but
the reserved ones and Back's, since every level has a Back in its first cell
(B6), so the client's paging and More agree.

## The top level (`top.go`)

`BuildTop(ctx)`: the T (fixed ids, dim with no known deck exit that way,
never in the dark) and the other-exits cell (a role id, dim with no other
exit) in the states that move, then each role and shortcut cell a provider
fills. With no provider only the movement cells show. `Room.Info` stays the
source of the T's states and of the other-exits list. `Signature(top)` is
what the watcher compares; it keeps the ids (an id changes only with its
content).

## Levels and presses (`level.go`, `walk.go`)

- `Open(ctx, id, seq, long)`: a tap on a button that opens, a long press on
  one that opens on a long press, an item that opens, or Back; it replaces
  the open level and answers a `Level` echoing `seq`, or `Reset`. Back exists
  from the second level and rebuilds its parent from the descriptor; a
  parent that no longer applies answers `Reset` (P4). Past `MaxDepth`:
  `Reset`.
- Items keep their cells per level while the player stays in the room and
  state, so one creature arriving or leaving moves no other item; `more` is
  set when the list runs past the cells the level owns.
- `Press(ctx, id, long)`: a role or shortcut resolves through its provider
  (a shortcut whose content changed is stale); a level item is checked
  against its level (still open, same room and state) and its object (here,
  seen at its `Need`). A long press on a button without `long` is a tap; a
  press on a button that opens is stale.
- `ExpireLevel`, `OpenLevelState`: a room, state or deck change drops the
  level and its cells; the caller sends `reset` (P2). `modules/gmcp` also
  expires the level whenever it answers `reset` (a stale press, an Open
  answered `Reset`), so the old level's ids go stale and a waiting stay
  refresh finds no level.
- `NoteStay`, `RefreshStay`: a press in a `stay` level is noted when queued
  and the level is rebuilt, with its first `seq` and `parent`, once that
  press's line has run (`events.ButtonLineDone`, P1). Only a stay press's
  line carries `events.CmdButtonStay`, and only such a line queues
  `ButtonLineDone`, so a movement or role press queued ahead of it cannot
  spend the refresh.
- `Walk(ctx, visit)`: every button with its root tree (`RootT` for
  movement), level and item, the `Path` of steps to its level, and a
  `Press` against a fresh context; for the guards.

## Labels (`label.go`)

`ShortLabel(label, cellChars)` fits a label to two lines of the client's
cell (P18, `Deck.CellChars`): the lines are laid out by
`messaging.PackUnitsHyphenated` (a word longer than a line breaks with a
hyphen), a cut is made by display columns (`runewidth.Truncate`) and ends in
an ellipsis, and a trailing ` #N` is kept whole so twins stay apart. The
package has no word loop of its own (guard `TestNoNewWordWrapper`). `cellChars` 0 sends the
label whole. Faces, items and Back send it; aria keeps the full text. In a
built level two items never show the same label: `distinctLabels` numbers a
clash by place in cell order (B5), and the aria takes the same number. A
screen reader change (the connection's report or the account setting)
resets the deck in `modules/gmcp`, since the fold (D30) changes every level.

## The coverage table (`coverage.yaml`)

Spec 7.5 and guard 2: every registered player verb, modules included, with
its home (and the pending touch plan), its step 4 panel, or why it is typed
only. Held by `internal/guards/touch_coverage_guard_test.go`.

## State

In memory, guarded by one mutex (the provider registry by its own), per
session: not living state (`dogmud-persistence`). A restart or a logout
forgets everything.

## Callers

`modules/gmcp`: `gmcp.Room.go` (movement ids and marks into `Room.Info`,
`Forget` on despawn), `gmcp.RoomExitsWatch.go`, `gmcp.Buttons.go`
(`Char.Buttons` watcher, resets, deck change, `stay` refresh),
`gmcp.ButtonPress.go` (presses and `Char.Button.Open`);
`internal/usercommands/go.go` (dark marks); Interact, the first production
provider, in `internal/usercommands/touch_interact*.go`. Guards: this package's
`level_test.go` (guard 4) and `sight_guard_test.go` (guard 5, including
`blindProbe`, which offers refs not read from `ctx.Visible()`, so the
level's own sight filter is what drops them),
`internal/usercommands/button_roundtrip_test.go` (guard 1),
`button_home_guard_test.go` (guard 6), `modules/gmcp/gmcp.ButtonsCost_test.go`
(guard 9).
