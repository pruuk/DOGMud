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
longOpens, pin, plain, health, flee, warn}`, `Top{state, top, side, reset, note}`
(`Char.Buttons`) and
`Level{seq, parent, back, items, more, stay, state, room}`
(`Char.Button.Level`). States `StatePrompt`, `StatePages`, `StateDialogue`,
`StateCombat`, `StateAsleep`, `StateFree`; kinds `KindMove`, `KindCommand`,
`KindOtherExits`, `KindBack`, `KindMore` (the client's paging); homes
`HomeFixed`, `HomeShortcut`. Plan 3f added `Button.Pin` (json `pin`: a
choice that keeps one cell while the client pages a choice list, a menu's
or a card's Leave) and `Top.Note` (json `note`, omitted when empty: "Type
your answer" over a greyed deck, "Page N of M" at a page stop); `Signature`
quotes both. On the top of a choice state a button's `cell` is its place in
the list (cell 0 the back slot), as in a level; in the other states it is
its place on the grid. Plan 3c added `Button.Health` (json `health`,
omitted when 0): the button's slot on the web client's Health tab grid
beside the bars (four rows of two, counted from 1 in reading order; 0 is
not shown there). `placedButton` sets it from the one table `healthSlots`
in `layout.go`, keyed by state (in a fight Flee, the special attacks and the
contextual slots; free and asleep Attack and the `Top.Side` special
attacks), and `Signature` quotes it. The client places Health's buttons by
this field alone and keeps no copy of the deck's places. `Button.Flee`
(json `flee`, omitted when false) marks the fight's Flee (`CellFlee`'s
button, set by `placedButton`, quoted by `Signature`): the client draws it
in the Map tab's T by this mark, never by its cell. `Button.Plain` (json
`plain`, omitted when false): a special attack is drawn without the dotted
shortcut edge (owner ruling O6); `placedButton` sets it for a cell whose
`cellKinds` entry is `combat-move`. `Button.Warn` (json `warn`, omitted
when empty; plan 3e E8, Q2) names why the client draws the hazard edge
(amber and near-black stripes, `.deck-warn`): `"position"` when the player's
position puts a cast at risk, on Cast and on the Stand brought forward. It
comes from `Face.Warn` (`placedButton`, so top, shortcut, Flee and side
buttons alike) or `Item.Warn` (`buildLevel`, and `foldedTap` keeps it on a
screen reader's folded tap); `Signature` quotes it. `Button.Item` (json
`item`, omitted when nil; plan 3b-0a) is an `*ItemFace` (Name, Type, Subtype,
Count, Mark) from `Item.Item`: the item a level button stands for, so the
client draws its item icon and a count badge (none at Count 1); Mark is
inventory's words for a split stack. `usercommands.itemFace` is the one
builder. `buildLevel` and `foldedTap` copy it; `Signature` does not read it,
because only top-level buttons (built from a `Face`, which has no item) are
signed. `Item.AriaNote` (#1007) holds trailing context (such as missing
materials) that `buildLevel` appends to `Button.Aria` after any `#N` clash
number; `foldedTap` preserves it on screen-reader folded taps. `Button.Icon` names
either a line icon the client draws (`stairs-up`, `lock`, ...) or a raster
icon as `art:<set>/<name>` (plan 3e M5, E2: `art:spells/conviction-spike`,
`art:schools/elemental`), which the client draws from
`/static/images/<set>/<name>.png` above a one-line label; a client that does
not know a name draws the label alone. `Top.Side` (json `side`, omitted when
empty): out of a fight, free and asleep, the four move cells' buttons for the
Health tab, built by `sideButtons` and never on the grid (`sideShown` keeps
`BuildTop` from asking for them, so their ids are not dropped every build);
`sideShown` also lets `currentFace` press and open them as the deck's (O3,
K29). `Signature` quotes both. The Health grid is four rows of two upright
and two rows of four sideways, in a fight or out of one (`healthShape`
ignores state). In a fight the Health card takes the Map's taller card (45%
upright, the Map's 156px floor), and out of a fight it keeps 30% and its
buttons may scroll (owner, O8: "1 is fine. We should only need it during combat when the buttons
are in play"); the client does this, not this package.

## The combat state (`layout.go`, `fight.go`, `top.go`, plan 3c)

- Cells: `CellFlee`, `CellMove1` to `CellMove4`, `CellContext1` to
  `CellContext3` and `CellActing`, shown by `cellShown` in a fight only
  (`CellActing`, free only). Places (`uprightPlaces`, `sidewaysPlaces`, K1):
  Flee on Up's place, the moves on North, Down, West and South, the first
  two contextual slots on other-exits' place then East's (upright), and
  sideways East's place, other-exits' place, then row 5's first cell. In a
  fight the T, the other-exits cell and `shortcut-1` are not shown;
  `shortcut-2` stays for a dropped condition.
- Kinds: `cellKinds` gives the move cells `combat-move`, the contextual
  cells `contextual`, `CellActing` `cancel`, `CellStand` `stand` and
  `CellHint` `hint`; `checkProvider` holds each
  cell to its kind and Flee to no kind, like a role.
- Flee's id (O15): the Flee cell is fixed (`HomeFixed`, no dotted edge), but
  `placedButton` keys its id by its face through `ShortcutId` (Key `flee`
  or `stand`), and drops it when the cell shows nothing, so a Stand pressed
  after the player got up some other way is stale rather than run as flee.
  The Flee mark and Health slot 1 stay on the cell whatever it shows.
- `CellActing` takes the other-exits place out of a fight only while Cancel
  has a face and the room has no other exits, read by `HasOtherExits` (one
  reading of the exits, with `deckWays`, shared with the other-exits cell).
- `CellStand` (plan 3e M9, Q1; plan 3b-0b): the getting-up move brought
  forward on the other-exits place: Stand out of a fight while the player
  sits or lies down (free state), Wake while asleep (asleep state); one
  provider, kind `stand` in `cellKinds` and `ShortcutKinds` (there is no
  `wake` kind). `forwardButton` (`top.go`) picks what takes that place:
  the stand cell while its provider shows a face, which outranks Cancel's
  `CellActing` (the acting cell is then asked as not shown, so its last id
  is dropped), else the acting cell; while either shows, `moveButtons` is
  told the other-exits button does not. The provider is
  `usercommands.standProvider` (`touch_stand.go`).
- `CellHint` (plan 3b-1a amendment M1): Hint brought forward on Interact's
  place while asleep, on every grid, by the same mechanism: a named cell on
  another cell's place, kind `hint` in `cellKinds`, shown asleep only
  (`cellShown`), where Interact is hidden (R22), so nothing has to yield.
  `topSlots` asks it after the roles. The provider is
  `usercommands.hintProvider` (`touch_hint.go`), whose `hintPlace` also
  decides `shortcut-1`.
- `Fight{Moves, Context, Swapped}` is the fight record (`fight.go`):
  `FightOf`, `SetFight` and `EndFight`. `BuildTop` and `gmcp.sendButtons`
  end it at the first build out of a fight (the latter even for a player
  with no deck), and `Forget` drops it. It is a read then a write, safe
  because builds and presses run on the main loop.
- `(*Context).Memo(key, build)` builds a value once per key for one context
  (`context.go`), so several providers share one scan.
- `providerButton` is now `placedButton(ctx, slot, shown)` with the grid
  rule given (`providerButton` calls it); `sideButtons` passes `shown` true.
- Health slots: `healthSlots` (by state) is the one table of each cell's
  `Button.Health` (in a fight Flee 1, `CellContext1` 2, the moves 3 to 6,
  `CellContext2` 7, `CellContext3` 8; free and asleep Attack 1 and the moves
  3 to 6). Tests: `fight_test.go`, `side_test.go`, `top_test.go`.

## Last-action records (`lastaction.go`, plan 3e D22)

- `LastCast{SpellId, Target}` with `LastCastOf` (a copy) and `SetLastCast`:
  the cast a player last started (owner E3, every start, even a broken one).
  Target is "" (area or self), "#<mobInstanceId>", "@<userId>" or
  "corpse!<serial>".
- `LastCraftOf(userId, station)` and `SetLastCraft`: the recipe last started
  at a station ("" for no station), never an enchant (M7).
- Both live in the `held` record under `mu`; `Forget` drops them on
  PlayerDespawn only, so a reconnect keeps them. The writers are in
  `usercommands` (skill.cast.go, craft.go).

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
  menu's ids. `choiceTop` (below) issues them when it builds a choice state
  for a new owner (`users.UserRecord.AnswerOwner`) and reuses them while the
  owner is the same (plan 3f C10, C26), keeping the built top in the
  `menuIssue` (`choiceBuilt`). A press on one is resolved by
  `modules/gmcp` (`ResolveMenu` before its prompt gate), which queues the
  line with its owner; `world.processInput` checks the owner again before
  routing the line (C8, C9). `Press` and `Walk` never press one (C30).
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
state in this order (D25, plan 3f C1): prompt (any open prompt, asked or
not), pages (`users.UserRecord.AnswerKind() == ChoicePages`: a long reply's
pages wait), dialogue (a game menu), combat, asleep, free. Pages come before
the menu because `world.processInput` gives a typed line to the pager first
(`TestStateOf_PagesOutrankATalk`). A fight closes an open talk, so the deck
goes from dialogue to combat (owner ruling 3).
`RoleItems` (`items`) holds the cell spec 3 kept blank as Target (upright
row 1, column 5; sideways row 3, column 2): the Target button was dropped
when every button took its own target (spec
`docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md`
section 4.4), and plan 3b-2c gave the cell to Items without a layout change
(spec 3b section 3.1; the provider is `internal/usercommands/touch_held.go`).
The role was renamed from `RoleTarget` (`target`); a role's name never
reaches the client, whose role buttons carry opaque ids (`RoleId`). Items
shows free, asleep and in a fight.
`ShortcutKinds` is the closed list of shortcut providers. `cellShown` says
which states show a cell; the Interact role's cell is empty asleep, since
typed play shows a sleeper nothing of the room (owner ruling R22).
R22 applies to More the same way (plan 3b-1a): More's level keys are
`GroupCharacter`, `GroupCompanions`, `GroupRecover`, `GroupParty`, `GroupPeople`,
`GroupStealth` (groups), `GroupHint` and `GroupHelp` (buttons of their own,
amendment M2), and `moreGroupShown(state, group)` shows asleep only
Character, Recover, Hint and Help, which read nothing of the room.
`levelNow` applies it to the More role, so the layout decides it and no
provider can let a sleeper read who is here. More, `shortcut-1` and
`CellHint` (Hint) now have providers, in `internal/usercommands`
(`touch_more.go`, `touch_hint.go`).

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
never reads per-round busy state, P19; `Warn` becomes the Button's warn);
`LevelFace{Items, Stay, Step, Title}` is a level (`Title` optionally sets
the canonical Back label when more than one button opens the same level,
`#1102`; an opening item with `Line` also returns `OpenResult.Line` so the
caller can queue that command alongside opening the level);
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
one (`checkItem`). Opening a `LongSub` (or its screen-reader `foldStep`
equivalent) from an item at `MaxDepth` (3) marks the child `leafOnly` so it
may sit at `MaxLongDepth` (4) while preserving full `Descriptor.Path` ancestry
for Back and `RefreshStay` (#1097); `levelNow` panics if any item in a
`leafOnly` level opens further. `Item.Holds` (B31) is the press-time check for an object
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

## Menus of one option and wide flattening (`rollup.go`, #1044, plan 3b-3)

`Item.Group` marks an item whose level only groups actions; it must open on a
tap (`checkItem`). Leave it unset on a menu that asks who or what: that is a
decision of its own, even with one choice (owner 2026-12-18).

- `levelItems` is a level as the player would see it: `levelNow` less the
  items not seen (`itemSeen`), then each item expanded via `expandItem`:
  groups of one non-Group option roll up on every grid (#1044), and on
  `GridWide` non-Stay, non-Step groups of two non-Group options flatten into
  two items in place (plan 3b-3). An option that would open a level past
  `MaxDepth` stays under its menu. When `d.Slot == RoleMore && len(d.Path) == 0`
  on `GridWide`, `levelItems` reads the memoized `widePartition(ctx)` remaining
  items (returning `ok == false` when none remain so stale opens and Back
  reset to Top) while `levelNow` stays unfiltered.
- `settle` is the level a button really opens: while a level's only item is a
  group, that group's level.
- A rolled-up or flattened item keeps its own key. `via` is its way down to
  the level it was made in (`cameFrom`, read by `Open`, `itemNow` and `Site`).
  A 1-item rolled-up item sets `cell` to its group's key (`cellKey`); a
  2-item flattened pair scopes `cell` with quoted parent and child keys so
  sibling 2-item groups never collide in `cellMemo`.
- `backOf` is where Back goes: the nearest level above `Descriptor.TopDepth`
  that was shown. `Descriptor.passed` records the levels that were rolled up,
  flattened or skipped; on `GridWide` a non-root 2-item level stays passed
  only while it still flattens (no Group children, no Stay/Step), while a
  visible 2-option settle-skipped parent stops Back. `TopDepth` is preserved
  by `Descriptor.child` and `Descriptor.parent`, and bounds both Back and
  `RefreshStay` so wide-deck promoted openers act as first-level menus.
- All of these ask providers, which take `mu` (`LastCastOf`, `LastCraftOf`),
  so none may run while `mu` is held: `buildLevel` calls them first.
- The five roles never roll up: that would read their levels every round.

Tests: `rollup_test.go`, `wide_test.go`. Which menus are marked:
`internal/usercommands/context.md`, "Menus of one option". The one other exit
that takes the Other exits button's place is the client's (`touchdeck.js`).

## Wide decks (`wide.go`, plan 3b-3)

On `GridWide` (`Rows == 2 && Cols > 6`), `BuildTop` promotes `RoleMore`'s
non-empty groups and `GroupHint` into the extra columns past column 5 in
row-major order (`extraCells`, skipping `Reserved`):

- `widePartition(ctx)` (memoized in `Context.Memo` under `widePartitionMemo`,
  gated on `GridWide` and `cellShown(ctx.State, RoleMore)`) reads unfiltered
  `levelNow(ctx, Descriptor{Slot: RoleMore})` (which already enforces R22
  `moreGroupShown` asleep filtering), orders non-`GroupHint` items by
  `wideGroupOrder` (`Character`, `Companions`, `Recover`, `Party`, `People`,
  `Stealth`, `Help`, with any unlisted items appended before `GroupHint`),
  expands each with `expandItem(ctx, root, it, cellsLeft >= 2)`, and applies
  `foldItem` to promoted items when `ctx.ScreenReader` is true (D30):
  1-item groups always roll up, 2-item groups split onto 2 top-deck cells
  when `cellsLeft >= 2` (falling back to 1 opening group button when
  `cellsLeft == 1`), and overflow stays in `remaining`.
- `GroupHint` is considered already placed when `cellHintShown(ctx)` is true
  (asleep `CellHint` active at `(0, 5)`); otherwise it promotes into the next
  free extra cell or stays in `remaining`. When `len(remaining) == 0`,
  `BuildTop` omits `RoleMore` at `(1, 5)`.
- `wideTopButtons(ctx)` issues stable session ids in `held.wideTop` via
  `syncWideTop` keyed by `wideItemKey` (full `via` + child key, never parent
  `cell`, avoiding aliasing), fits labels with `shortFaceLabel`, and places
  `CellContext3` in the first spare extra cell during combat via shared
  `placedButtonAt` (`wideContext3Cell`, exported as `HasContext3` for
  `usercommands.contextSlots`). Switching off `GridWide` clears `held.wideTop`
  (`clearWideTop`, O(1) zero-alloc on phones).
- `Open`, `Press` and `Walk` resolve `entryWide` ids via `wideResolve(ctx, key)`,
  which re-validates `GridWide` and live `widePartition(ctx)` on every tap or
  open (blocking pre-`BuildTop` R22/combat/resize stale presses), delegating
  to shared `openItem`/`pressItem` in `level.go` with `TopDepth = len(d.Path)`.
  `currentFace` also gates `CellContext3` on `GridWide` via `wideContext3Cell`.

Tests: `wide_test.go` and `internal/usercommands/touch_wide_test.go`.

## The top level (`top.go`)

`BuildTop(ctx)`: in a choice state (prompt, pages, dialogue) the player's
answers (`choiceTop`, below; the returned `Top` slice is the one cached for
the owner, so callers treat it as read-only). Otherwise the T (fixed ids,
dim with no known deck exit that way, never in the dark) and the
other-exits cell (a role id, dim with no other exit) in the states that
move, then each role and shortcut cell a provider fills; `cellShown` hides
every one of these cells in the choice states. With no provider only the
movement cells show. `Room.Info` stays the
source of the T's states and of the other-exits list. `Signature(top)` is
what the watcher compares; it keeps the ids (an id changes only with its
content).

## Choice states (`choices.go`, plan 3f)

`choiceTop(ctx)` is the top in the prompt, pages and dialogue states (touch
arc spec 3 sections 5, 6 and 8): the answers to what the player's next
typed line would answer (`users.UserRecord.ChoiceView`). Each button's line
is what typing would send (C7), and its id comes from `IssueMenu` for the
owner (`choiceIds`), so `menu.Resolve`, `prompt.Question.Answer` and the
pager answer a press as they answer typing. While the owner, the state and
`Deck.CellChars` are the same, the built top is returned from the
`menuIssue` (`heldChoice`) and nothing is rebuilt (C25, guard 9); a new
cell width re-fits the words and keeps the ids (C26). When the next line
would answer something of another state (a prompt with nothing asked and
pages behind it, C35, C85) the top is empty. `isChoiceState`,
`choiceStateOf`.

`buildChoice(v, state, cellChars)` lays it out:

- A menu (the talk list, a card, a prompt question's menu): a `Back` choice
  in cell 0 as `KindBack` (a card's Topics), the other choices from cell 1
  in their order, then the pinned ones (`isPinned`: a menu's Leave entry,
  the talk list's and a card's alike), each with `Pin` set (C2, C3).
- Labels (`choiceButton`, owner ruling 1): a button's words are always
  the text's (`users.Choice.Label`, plan 3f C100: there is no deck-only
  word). A card (a menu with a back-slot choice, C55) shows every choice
  as its words (Topics, Accept, Leave, each pressing its number); a pinned
  Leave keeps its word (C41); every other choice shows its number, then a
  space and its marker when it has one, as its text line reads ("1 [!]"
  for "1. [!] ..."; the marker is the `menu.Marker*` constant the text
  prints, plan 3f C104, which replaced C27's signs before the number). Every
  label goes through `ShortLabel`; at the deck's six characters a line
  "12 [!]" stays whole. The aria is always the words, numbered when the choice has
  a number, with the marker said (`markerArias`: "a quest offered", "a
  quest to hand in", "worth asking", "selected"; C29). A dim (heard) choice
  is drawn dim and still presses (C5).
- A free-text question: no buttons and the note "Type your answer"
  (`noteTypeYourAnswer`, D28, C13). The client draws that empty top as the
  deck the player had before the question, every button greyed and
  unpressable but Menu (`touchdeck.js` `greyedCells`, C103); the server's
  press gate refuses a T or role press under a prompt as before.
- A page stop: Next (line "", aria "Next page") in cell 1 and, by
  `PageStop.SkipTo`, Topics (aria "Skip to the topics") while a talk list
  lies ahead, Choose (id `choices`, aria "Skip to the choices") while a
  card lies ahead (C71, C99), else Stop (aria "Stop reading") in cell 2, the second always with
  line `q` (`pageArias`); the note is the stop line's "Page N of M" (C14).
  The words come from the pager's one table (`pager.StopWords`, through
  `users.pageChoices`), the stop line's own words (C101).

Tests: `choices_test.go` (`TestChoiceTop_*`; a card's buttons are its
text's entries, `TestChoiceTop_ACardsButtonsAreItsTextsEntries`),
`state_test.go`.

## Levels and presses (`level.go`, `walk.go`)

- `Open(ctx, id, seq, long)`: a tap on a button that opens, a long press on
  one that opens on a long press, an item that opens, or Back; it replaces
  the open level and answers a `Level` echoing `seq`, or `Reset`. Back exists
  from the second level shown and rebuilds the one above from the descriptor
  (`backOf`); one that no longer applies answers `Reset` (P4). Past `MaxDepth`:
  `Reset`.
- Items keep their cells per level while the player stays in the room and
  state, so one creature arriving or leaving moves no other item; `more` is
  set when the list runs past the cells the level owns.
- `Press(ctx, id, long)`: a role or shortcut resolves through its provider
  (a shortcut whose content changed is stale); a level item is checked
  against its level (still open, same room and state) and its object (here,
  seen at its `Need`). A long press on a button without `long` is a tap; a
  press on a button that opens is stale. A press on an item of a level that
  a state change left behind (still open in the old state, or the last one
  `ExpireLevel` dropped, `held.expired`) in the same room runs as the item
  with the same `itemKey` is in the level it was made in, rebuilt now
  (`itemNow`, `levelNow`, `cameFrom`); an item the rebuilt level lacks, a chain whose role is not
  on the deck in the new state (asleep, Interact), another room, a level
  expired in its own state (a reset, a new deck) and one replaced by another
  Open stay stale. Owner ruling 2026-12-05 ("After a kill: Do what it does
  now"). `ExpiredItem` names such an id, which `modules/gmcp` still reads as
  stale under a prompt (plan 3f C88).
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
  spend the refresh. A stay level the press left unbuilt goes back one step
  (owner ruling 2026-12-21, "Back one step"): `RefreshStay` builds the level
  `backOf` names, so a level rolled up or skipped is passed over as Back
  passes it, with the stay level's `seq` and `parent`, which the client
  takes as the refresh with no change of its own. When that level does not
  build either, or the stay level was the first, the answer is `Reset`. A
  room or state change still resets first, and the presses still waiting
  do not carry to the level above. Tested in `stay_back_test.go`.
- `Walk(ctx, visit)`: every button with its root tree (`RootT` for
  movement), level and item, the `Path` of steps to its level, the levels
  `Shown` so far (less than `Depth` below a menu rolled up or skipped), the
  path it `Opens`, and a `Press` against a fresh context; for the guards. `WalkFresh(ctx, visit)`
  is the same walk (one function, a `fresh` flag) with each level built on
  its own `ctx.Fresh()`, as production builds each Open. It exists so a
  level that leans on what the top build or another level left in the
  context's memo shows up: the touch deck's golden record
  (`internal/usercommands/touch_deck_golden_test.go`) requires the two walks
  to match.

## Labels (`label.go`)

`ShortLabel(label, cellChars)` fits a label to two lines of the client's
cell (P18, `Deck.CellChars`): the lines are laid out by
`messaging.PackUnitsHyphenated` (a word longer than a line breaks with a
hyphen), a cut is made by display columns (`runewidth.Truncate`) and ends in
an ellipsis, and a trailing ` #N` is kept whole so twins stay apart. The
package has no word loop of its own (guard `TestNoNewWordWrapper`). `cellChars` 0 sends the
label whole. Faces, items and Back send it; aria keeps the full text.
`FitsAsWritten(text, cellChars)` reports that `ShortLabel` cuts nothing and
breaks only at a space or straight after a written hyphen (3n: the noun
label guard and the label report hold room noun button text to it).
`TypedLabel(text, cellChars)` is such a text as a player types it: a
syllable break written at its line break ("Ban- ners") joined ("Banners");
the noun label guard checks that it reaches the label's own noun and is
whole words of its names (`rooms.WordsOfNames`), one name shortened with
its head noun kept (`rooms.ShortensName`). `NarrowestCellChars` (6,
the S21's) is the narrowest shipped deck cell: the label guards, the 3n
noun review report and tests meaning "fits every shipped deck" measure at
it, while a live label uses the client's reported width. In a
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
provider, in `internal/usercommands/touch_interact*.go`; the combat providers
(Flee, the special attacks, the contextual slots, Cancel and Attack) in
`internal/usercommands/touch_combat.go`, `touch_combat_context.go` and
`touch_attack.go`, held by the guard test `touch_combat_guard_test.go`. Guards: this package's
`level_test.go` (guard 4) and `sight_guard_test.go` (guard 5, including
`blindProbe`, which offers refs not read from `ctx.Visible()`, so the
level's own sight filter is what drops them),
`internal/usercommands/button_roundtrip_test.go` (guard 1),
`button_home_guard_test.go` (guard 6), `modules/gmcp/gmcp.ButtonsCost_test.go`
(guard 9, with the choice states' idle rounds),
`internal/usercommands/touch_choices_guard_test.go` (guard 1's choice
fixtures: a talk list of 14 topics, a card, a two-question prompt, a stale
Next; a talk's answer paging with Next and Topics or Choose; a fight
closing a talk on the deck).

## Renew-offer tracker (`renew_offers.go`, plan 3g-2 / 4d)

Per-player in-memory `renewOffers` (15-round deck window) and `recentRenewOffers`
(session-scoped cap `RecentRenewOfferCap = 8`, not subject to `RenewOfferRounds`)
maps on `held` (under `mu`, cleared on `Forget`). `QualifiesRenewOffer` accepts
known non-harmful spells (`"cast <SpellId>"`) and Rhetoric (`"rally"`,
`"warcry"`), rejecting secret or `Hidden`-flagged (`!spec.Listed()`) conditions,
harmful spells, and unlearned spells. `QualifiesActiveRenewOffer` adds a
`!permanent` guard for active conditions; `RenewTriggerSpec` builds the shared
server-owned `condition-ended` `UserTrigger` (`QueueMode: "back"`).
`RecordRenewOffer` writes to both maps (pruning timed deck entries and capping
recent entries); `RenewOffers` and `RecentRenewOffers` share outside-`mu`
filtering (active condition, same-family rival, and live `QualifiesRenewOffer`)
with synchronized cross-map pruning so `mu` stays a strict leaf lock.
`ClearRenewOffer` (exact ID + family) and `ClearRenewOffers` clear both maps on
renew, `NoRenew` prune, death, and login/reconnect.

## Trigger-creating presses & wide `CellShortcut2` (plan 3g-3)

- `Face.LongTrigger`, `LongTriggerProvider` (`LongTrigger(ctx)`), `Item.Trigger`,
  `Item.LongTrigger`, and `PressResult.Trigger` route server-owned trigger
  creation through `buttons.Press` with no fallthrough to `Line` on miss.
- Central D30 screen-reader guard: `itemHasLongTrigger` suppresses wire `Long`
  and `rollup.go` collapse blocking when `ctx.ScreenReader` is true, and
  `buttons.Press` rejects trigger long presses on screen readers.
- `wideShortcut2Cell` places `CellShortcut2` in `wp.spare[0]` (after `GroupHint`)
  on `GridWide` in `StateFree`.
