# Touch: a menu with one option rolls up (#1044, implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** A deck button whose menu only groups actions, and holds one, becomes that action. A
middle menu that is the only choice is skipped. A menu that asks which person or item stays.

**Status:** revised after one skeptics round; waiting for the owner. Issue #1044, part of #779. It
comes before the People menu (owner, 2026-12-18: "A is good").

**Architecture:** One new mark, `buttons.Item.Group`: "the level this opens only groups
actions". Providers set it; `internal/buttons` does the rest where a level is built, in two
steps. `rollUp` replaces a Group item by the one item its level holds. `settle` opens the next
level when the level asked for holds one Group item and nothing else. Both read levels with
`levelItems`. A press after a state change (`itemNow`) looks for the item in the level it came
from, so it still runs whether or not that level rolls up now. The other-exits
button is drawn by the web client from `Room.Info`, so that half is in `touchdeck.js`.

**Tech stack:** Go (`internal/buttons`, `internal/usercommands`), JavaScript (`touchdeck.js`),
Go tests, the touch golden record, `tools/jstest`.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-rollup`, branch
`feature/touch-roll-up`, off master after this plan merges.

## Owner rulings (quoted)

- 2026-12-14: "When we only have one exit and it would be in More (ex. "start"), we should just
  show that exit as the option instead of making the user click through "More". As a matter of
  fact, we should just detect when the following menu only has a single option (and it isn't a
  menu button with more suboptions) and roll the single option up to replace the button."
- 2026-12-18: "It also needs to roll up and continue to roll up if it is the only option."
- 2026-12-18, on Steal with one Skeleton here: "that shouldn't be rolling up, should it? That is
  a real chain with a decision, Steal, from the Skeleton. Each is a real decision".
- 2026-12-18, on risky actions running on one tap: "Probably not, but related to my answer on
  #1".
- 2026-12-18, on skipping a middle menu (Cast to Rhetoric's moves, Companions to the one
  companion's choices): "A works great here". This replaces the bracket in the first ruling.
- 2026-12-18, on Pick lock on one tap: "I don't think this is actually true, is it? Picking a
  lock is done through a mini-game." Checked and right (R17): Pick lock may roll up.

## What a player sees

| Where | Today | After |
|---|---|---|
| One other exit (The Void's `start`, a northeast path) | Other exits, then the exit | The button is the exit |
| Cast, one spell known in a school (a new character: Elemental holds only Conviction Spike) | Cast, Elemental, Spike | Cast, Spike |
| Cast, no spell to cast (rare: every character starts with three) | Cast, Rhetoric, then Taunt, Rally, Warcry | Cast, then Taunt, Rally, Warcry |
| Companions, one companion | Companions, Gravelfist, then Look, Assist, Dismiss | Companions, then Look, Assist, Dismiss |
| Corpse, one corpse you can only assess (a player's, or a creature's while you fight) | Corpse, Assess | Assess |
| Open, one lock with one thing to do | Open, then Lock or Pick lock; a lone Unlock ran under the name Open | Lock, Pick lock or Unlock |
| Open, one lock where that one thing is Defuse | Open, Defuse | no change |
| Craft at an enchanting circle, no recipes | Craft, Disenchant, the items | Disenchant, the items |
| Look held, nothing in sight | Scout, then Scan, Track | Scan, Track |
| Attack for a screen reader, one special move (row added while building Task 2, whose steps 1 and 3 already had it) | Special attacks, then Fire | Fire |
| Recover or Stealth holding one action | the group, the action | the action, in More |
| Steal, Shadow, Give, Plant, Sell, Buy, Eat, Quaff, Storage, containers, Craft's recipes | a list | no change |

## Facts verified against source (master `d21f78845`, 2026-12-18)

| # | Fact | Source |
|---|---|---|
| R1 | A level is built by `buildLevel` (from `Open`, `RefreshStay` and the guards' `walkLevel`) and re-read by `itemNow`; both call `levelNow` | `internal/buttons/level.go:26, 116, 185, 238`; `walk.go:67` |
| R2 | `levelNow` checks every item (`checkItem`), hides More's room groups asleep by item key, and puts a screen reader's folded tap first; `buildLevel` then drops unseen items and folds | `level.go:185-230, 116-128`; `fold.go` |
| R3 | `Open` makes the next `Descriptor` with `child(step, title)`; Back opens `parent()` and shows from depth 2; a path deeper than `MaxDepth` (3) is refused | `level.go:26-67, 143-147`; `provider.go:14, 113-125` |
| R4 | `itemKey` (Key, Ref, Label) keeps an item's cell and finds it again after a state change; `Press` runs the stored item's `Line` after `itemSeen` | `level.go:255-300, 345-385` |
| R5 | A role's face is built for every deck player every round and must stay cheap (guard 9); levels are built only when opened | `internal/buttons/top.go`; `TestTouchGuard_TheTopBuildScansNoMore` |
| R6 | More and Interact always hold two or more items: Hint and Help; Look and Search | `touch_more.go:moreTop`; `touch_interact.go:interactActions`, `lookItem`, `searchItem` |
| R7 | Rally and Warcry always show, so Rhetoric always holds two or more; Cast's level is the schools that hold a castable spell, then Rhetoric | `touch_cast.go:rhetoricShows`, `schoolsLevel` |
| R8 | Every one-item level in the golden record was listed (`testdata/touch_deck_golden.txt`). Group ones: `cast []` (Rhetoric), a school with one spell, `corpse` with one corpse, `open` with one lock, `craft` holding Disenchant alone, `look` holding Scout alone, a screen reader's `moves`, Companions with one companion. The rest ask which person, item or recipe | a script over the record, 2026-12-18 |
| R9 | Attack's tap in a fight with one foe opens the moves. In three scenes that level holds only Fire | the same script; `touch_attack.go:tapLevel` |
| R10 | `openItem` has its own one-option rule: a single Unlock acts at once under the label "Open" | `touch_interact_locks.go:openItem` |
| R11 | Storage always holds List and Stow, Shop always List and Buy, a companion always Look and Assist | `touch_interact_trade.go:shopLevel, storageLevel`; `touch_companions.go:companionActions` |
| R12 | With several corpses or locks, each is a button named for the object, opening its actions | `touch_interact_floor.go:corpseLevel`; `touch_interact_locks.go:openLevel` |
| R13 | The client draws other exits itself: `cells` puts one `other` cell at the slot beside the T, and the `exits` list from `model.others`. An `exit` cell sends its id and leaves the level at `top` | `touchdeck.js:285-321, 403-411` |
| R14 | `deckCells` blanks `other` and `dark` outside the free state, and `mapCells` holds `other` in a fight and under a prompt. Both test `kind === 'other'` | `touchdeck.js:1034-1057, 1070-1084` |
| R15 | The server's `KindOtherExits` button is ignored by the client, which draws only `command` buttons from `Char.Buttons` | `touchdeck.js:1085-1088` |
| R16 | Of 1,308 rooms, 27 have a visible exit off the six directions and 22 of those have exactly one: 18 diagonals, then `out`, `in`, `start` and the like | a script over `_datafiles/world/dogmud/rooms`, 2026-12-18 |
| R17 | `picklock` opens a mini-game: it draws the lock and asks "Move your lockpick?" (Up, Down, Stop picking). A trap fires only after a wrong move breaks the picks. A lock already solved opens at once | `internal/usercommands/picklock.go`, `picklockMenu` |
| R18 | `defuse` has no mini-game: it uses up a disarm kit, rolls once, and a failed roll sets off the trap. It is a lock's only action with the rank and a kit but no key and no lockpicks | `internal/actions/defuse.go:158-195`; `touch_interact_locks.go:lockActions` |
| R19 | `buildLevel` holds `mu` (a plain mutex) from its ids on, and providers take `mu` too (`LastCastOf`, `LastCraftOf`), so no level may be read inside that part | `level.go:130`; `lastaction.go`; `touch_cast.go:tapLevel`; `touch_interact_trade.go:lastCraftHere` |
| R20 | An open, empty container's level holds Look in alone, and the level stays open after a press | `touch_interact_floor.go:containerContents` |
| R21 | `focusAfter` looks for kind `other` whenever a level closes to the top | `touchdeck.js:708-718`; `dashboard.js:916` |
| R22 | Two guards require Back at depth 2 and deeper | `touch_interact_guard_test.go:510`; `internal/buttons/level_test.go:117` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Cast, Interact, Attack and More keep their own names; they can skip a middle menu but never turn into another button | They are the fixed buttons (R16 of spec 3), and reading their levels every round would break the cost guard (R5). Only Attack can ever hold one action (R9) | Attack would read "Fire" in those fights |
| A school with one spell shows the spell | The school only sorts spells; casting is the action. It still takes two taps from the top, and the spell's own target list is unchanged | Leave `schoolItem` unmarked except for Rhetoric |
| A lone Defuse stays behind Open | It is the one lock action that can hurt on a single tap (R18), and the owner said "Probably not" to those | Let it roll up like Pick lock |
| A container keeps its name, even holding only Look in | Its menu is the pick of what to take, and it stays open between takes (R20) | Mark it when empty |
| A provider marks a menu with `Group`. With no mark, nothing rolls | Forgetting the mark leaves today's behaviour; a mark on the wrong menu would run something unasked | Mark the options instead |
| A corpse or lock picked from a list keeps its name, even with one action | "Iron chest" becoming "Unlock" beside another lock would not say which (R12) | Add the mark in those two lists |
| Open on one lock says what it does (Unlock, Lock, Pick lock); R10's own rule is deleted | One rule instead of two | Keep the "Open" label for a single Unlock |
| Disenchant rolls up into Craft's place, then opens its items | It is the action; which item is the decision | Keep Craft in front of it |
| Back passes over a menu that was skipped or rolled up, unless it holds two options by then | Otherwise Back would open the same level again | Back goes to the top |
| A rolled-up button keeps its group's place in the menu | Cells must not move under a finger (guard 4) | It takes the next free cell |
| A late press on a rolled-up button runs its own action while that is still offered, even when the menu has since gained a second option; another action never runs in its place | Owner ruling 2026-12-05 ("Do what it does now"): `itemNow` looks in the level the item came from, by the item's own key | The press is refused |
| An exits list already open stays open when only one exit is left | Redrawing under a finger is worse than one more tap | Close it |
| No extra hold when a portal closing turns the exits button into the last exit just before a tap | It needs the change to land in that instant; a tap on an exit already holds the deck for half a second | Hold that slot when its exit changes |
| Added in code review: Stand, Cancel and a choice share the exits button's place. When one gives way to the one other exit, that exit ignores taps for half a second and does not take the keyboard focus (`slotHold`, `focusAfter`) | A second tap on Stand or Cancel would walk the player out; before this plan it only opened the list | No hold |
| Added in code review: a late press on a rolled-up Assess is refused once a second corpse makes Corpse a menu that asks which | The action is no longer offered in that menu, and which corpse is the player's decision | Run it on the first corpse |
| Closing a menu in a one-exit room puts keyboard focus on the first role button | Focus on a live exit would walk the player out on the next Enter (R21) | Focus the exit |
| Help's topic lists do not roll up | A topic is which page, a choice of thing | Mark the categories |

## Question for the owner

None. Two things to know:

- With a single lock you can open, the button will say **Unlock** where it now says **Open**.
- In a fight with one foe, Attack keeps its menu even if you have a single special move.

## File map

| File | Change |
|---|---|
| `internal/buttons/provider.go` | `Item.Group`; unexported `via`, `cell`; `Descriptor.passed`; `checkItem` |
| `internal/buttons/rollup.go` (new) | `levelItems`, `rollUp`, `settle`, `cameFrom`, `opened`, `backOf`, `cellKey` |
| `internal/buttons/level.go`, `walk.go` | use them |
| `internal/buttons/rollup_test.go` (new) | the rule's unit tests |
| `internal/usercommands/touch_more.go`, `touch_cast.go`, `touch_companions.go`, `touch_attack.go`, `touch_interact.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_interact_trade.go` | `Group` marks; R10's rule deleted |
| `internal/usercommands/touch_rollup_test.go` (new) | real menus, both ways |
| `_datafiles/html/public/static/js/touchdeck.js` | one other exit takes the slot |
| `tools/jstest/touchdeck-moves.test.js`, `touchdeck-menu-map.test.js` | its tests |
| `internal/usercommands/touch_interact_guard_test.go`, `internal/buttons/level_test.go` | guard 4's Back rule (R22) |
| `context.md` of both packages, the two touch specs, `docs/README.md`, `docs/PATCH_NOTES.md` | docs |

---

### Task 1: The rule in `internal/buttons`

**Files:** Create `internal/buttons/rollup.go`, `internal/buttons/rollup_test.go`; modify
`provider.go`, `level.go`, `walk.go`.

- [ ] **Step 1: Write the failing tests** in `rollup_test.go`, over `deckFixture` and
  `RegisterForTest(FuncProvider{...})` as `fold_test.go` does. One provider on `RoleInteract`
  whose `LevelFunc` reads a `map[string][]Item` keyed by `strings.Join(d.Path, "/")`:

```go
// menus registers Interact with the levels of m, keyed by their path.
func menus(t *testing.T, m map[string][]Item) {
	t.Helper()
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: `Interact`, Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			items, ok := m[strings.Join(d.Path, `/`)]
			return LevelFace{Items: items}, ok
		}}))
}

func group(key string) Item { return Item{Key: key, Label: key, Opens: true, Sub: key, Group: true} }
func pick(key string) Item  { return Item{Key: key, Label: key, Opens: true, Sub: key} }
func act(key string) Item   { return Item{Key: key, Label: key, Line: key} }
```

  Tests, each opening Interact through `BuildTop` and `Open` and reading `Level.Items`:

  - `TestRollUp_AGroupOfOneBecomesItsAction`: `""` = `look`, `group(corpse)`; `corpse` =
    `act(assess)`. The second button reads `assess`, `Opens` false, and `Press` gives `assess`.
  - `TestRollUp_RepeatsAllTheWayUp`: `group(a)` > `group(b)` > `act(c)`: the button is `c`.
  - `TestRollUp_AnActionThatAsksWhichOpensItsList`: `group(craft)` > `pick(disenchant)` >
    two items: the button is `disenchant`; its `Open` shows both items; Back opens Interact.
  - `TestRollUp_APickNeverRolls`: `pick(steal)` > `act(skeleton)`: the button stays `steal`
    and opens one item.
  - `TestRollUp_AMiddleMenuIsSkipped`: `""` = `group(rhetoric)` alone > two actions: opening
    Interact shows both, with `Back` nil.
  - `TestRollUp_SkipsBelowTheTop`: `pick(companions)` > `group(rex)` > two actions: opening
    `companions` shows both, and Back opens Interact's level.
  - `TestRollUp_BackStopsWhereASecondOptionAppeared`: as above, then a second companion is
    added to the map before Back: Back opens the companions list.
  - `TestRollUp_OnlyWhatThePlayerSeesCounts`: a group of two where one item's `Holds` is
    false rolls up.
  - `TestRollUp_ALatePressRunsOnlyItsOwnAction`: the group holds `assess` and the level is open;
    then `startFight`, `ExpireLevel`, and a press with a fresh context. Group now `assess`: it
    runs. Now `assess` and `salvage`: it still runs `assess`. Now `salvage` alone: refused.
  - `TestRollUp_KeepsItsPlace`: `[group(a) group(b) look]`, where `b` holds one action. Reopen
    with `[group(a) new group(b) look]` and two actions under `b`: `b` keeps its cell and
    `new` takes the last one.
  - `TestRollUp_AScreenReaderStillReachesTheLongLevel`: the one option has a `Line` and a
    `LongSub`; with `ScreenReader` its tap opens a level whose first item is its own line, and
    Back from there opens the level the button was in.
  - `TestRollUp_AtTheDeepestLevel`: a group at depth 2 whose one option opens a list at depth 3:
    the rolled-up button opens it, and no `Open` answers `Reset`.
  - `TestRollUp_AStayLevelReachedPastAMenuRefreshes`: a skipped menu leads to a `Stay` level;
    press, `NoteStay`, `RefreshStay`: the same level comes back with its seq.
  - `TestRollUp_ProvidersMayReadTheirRecords`: every `LevelFunc` call reads `LastCastOf` and
    `LastCraftOf`; opening, Back and a refresh all finish (R19). Run the body in a goroutine
    with a 5 second limit, so a deadlock fails by name.
  - `TestRollUp_WalkReachesWhatItOpens`: `Walk` visits the rolled action and the items under
    a rolled `pick`, and every visited press that is not an opener is `OK`.

- [ ] **Step 2: Run them.** `go test ./internal/buttons/ -run RollUp`. Expected: build error,
  `unknown field Group`.

- [ ] **Step 3: Add the fields** in `provider.go`:

```go
	// Group marks an item whose level only groups actions: it asks for no
	// person, item or other thing. A group holding one option is replaced by
	// it, and a level whose only item is a group opens that group instead
	// (#1044, rollup.go). Leave it unset on a menu that asks which one: that
	// is a decision of its own, even with one choice (owner, 2026-12-18).
	Group bool
	// via is the steps from the level this item is drawn in down to the
	// level it came from, when rollUp brought it up; nil otherwise.
	via []step
	// cell is the key of the group whose place a rolled-up item took, so it
	// keeps the group's cell; empty otherwise (cellKey).
	cell string
```

  `Descriptor` gains `passed []bool`, one entry per `Path` step: true when the level holding
  that step was rolled up and never shown. `child` takes it and `parent` trims it:

```go
func (d Descriptor) child(step, title string, passed bool) Descriptor {
	return Descriptor{Slot: d.Slot, Key: d.Key, Long: d.Long,
		Path: append(slices.Clone(d.Path), step), Titles: append(slices.Clone(d.Titles), title),
		passed: append(slices.Clone(d.passed), passed)}
}
```

  Descriptors written as literals (tests) have a nil `passed`, so `parent` trims it only when
  its length equals the old `Path`'s. `checkItem` refuses a Group item that does not open:
  `buttons: %s level item %q is a group and opens nothing`.

- [ ] **Step 4: Write `rollup.go`.**

```go
package buttons

import "slices"

// step is one opening button passed on the way to a level: the path step it
// opens and its label, which Back names.
type step struct{ sub, title string }

// levelItems is d's level as the player would see it: levelNow's items less
// the ones not here or not seen well enough (itemSeen, spec section 11),
// each group of one replaced by what it holds (rollUp). Folding for a
// screen reader comes after it.
func levelItems(ctx *Context, d Descriptor) (LevelFace, bool) {
	lf, ok := levelNow(ctx, d)
	if !ok {
		return LevelFace{}, false
	}
	lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !itemSeen(ctx, it) })
	for i, it := range lf.Items {
		lf.Items[i] = rollUp(ctx, d, it)
	}
	return lf, true
}

// rollUp is it, an item of d's level, or the one option its level holds when
// it is a group of one (#1044). levelItems has rolled up that level first,
// so a chain of groups comes all the way up. An option that is a group
// itself (then of two or more) is not brought up: the group keeps its own
// name, and settle skips the menu between them.
func rollUp(ctx *Context, d Descriptor, it Item) Item {
	if !it.Group || d.depth() >= MaxDepth {
		return it
	}
	lf, ok := levelItems(ctx, d.child(it.Sub, it.Label, false))
	if !ok || len(lf.Items) != 1 || lf.Items[0].Group {
		return it
	}
	one := lf.Items[0]
	one.via = append([]step{{it.Sub, it.Label}}, one.via...)
	one.cell = cellKey(it)
	return one
}

// settle is the level a button opening d really opens, with its items: d,
// or while a level's only item is a group, that group's level (Cast with
// only Rhetoric opens the Rhetoric moves).
func settle(ctx *Context, d Descriptor) (Descriptor, LevelFace, bool) {
	for {
		lf, ok := levelItems(ctx, d)
		if !ok || len(lf.Items) != 1 || !lf.Items[0].Group || d.depth() >= MaxDepth {
			return d, lf, ok
		}
		d = opened(d, lf.Items[0], false)
	}
}
// cameFrom is the descriptor of the level it was made in: d, the level it is
// drawn in, or for a rolled-up item the level at the end of via.
func cameFrom(d Descriptor, it Item) Descriptor {
	for i, s := range it.via {
		d = d.child(s.sub, s.title, i > 0)
	}
	return d
}

// opened is the descriptor of the level it, an item of d's level, opens on
// a tap, or on a long press when long.
func opened(d Descriptor, it Item, long bool) Descriptor {
	sub := it.Sub
	if long {
		sub = it.LongSub
	}
	return cameFrom(d, it).child(sub, it.Label, len(it.via) > 0)
}

// backOf is the level Back opens from d: the nearest one above that was
// shown. A level is passed over while it holds one option and was rolled up
// (Descriptor.passed) or would be skipped again (settle). ok false when
// none is left, so Back is the client's own, to the top.
func backOf(ctx *Context, d Descriptor) (Descriptor, bool) {
	for len(d.Path) > 0 {
		passed := len(d.passed) == len(d.Path) && d.passed[len(d.passed)-1]
		d = d.parent()
		lf, ok := levelItems(ctx, d)
		if !ok || len(lf.Items) != 1 || (!passed && !lf.Items[0].Group) {
			return d, true
		}
	}
	return Descriptor{}, false
}

// cellKey is what keeps an item's cell: a rolled-up item has its group's.
func cellKey(it Item) string {
	if it.cell != `` {
		return it.cell
	}
	return itemKey(it)
}
```

- [ ] **Step 5: Use it.** In `level.go`:
  - `buildLevel`: start with `d, lf, ok := settle(ctx, d)`, then `up, hasBack := backOf(ctx, d)`,
    **both before `mu.Lock()`** (R19); delete the sight filter there (`levelItems` has it).
    Inside the lock, `hasBack` replaces the `d.depth() >= 2` test and the title is
    `up.Titles[len(up.Titles)-1]`. The `memo` and `assignCells` use `cellKey`.
  - `Open`: `d = opened(e.level.desc, e.item, long)` in both item cases; `entryBack` uses
    `backOf(ctx, e.level.desc)`, resetting when it is not ok.
  - `itemNow`: read `levelNow(ctx, cameFrom(lv.desc, it))` in place of `levelNow(ctx, lv.desc)`.
    Nothing else in it changes: the item's own key finds it there, rolled up now or not.
  - In `walk.go`, `walkLevel` keeps the items to open and follows
    `opened(lv.desc, it, long)`, where `lv.desc` is the open level's own descriptor (read it
    from `heldBy` under `mu`, since `settle` may have moved it). `Visit.Path` and `Depth` come
    from that descriptor too. `Visit` gains `Shown int`, the levels shown so far counting this
    one: 1 for a level a top button opened, one more for each level below it.
  - Guard 4 (R22): in `level_test.go` and `touch_interact_guard_test.go`, the Back checks read
    `Shown` in place of `Depth`: Back from the second level shown, none on the first. The limit
    of three stays on `Depth`.

- [ ] **Step 6: Run** `go test ./internal/buttons/ -count=1`. Expected: ok. Only the two Back
  checks above changed in existing tests: nothing sets `Group` yet.

- [ ] **Step 7: Bite.** Undo each alone and see its test fail: `rollUp` returning `it`;
  `itemNow` reading `lv.desc` (the late press test); `cellKey` ignoring `cell`; `backOf`
  without the `passed` test; `backOf` called inside the lock; `settle` without its loop.

- [ ] **Step 8: Commit** `feat(touch): a menu of one option rolls up (buttons)`.

### Task 2: Mark the menus that only group actions

**Files:** Modify the eight `touch_*.go` files in the file map; create
`internal/usercommands/touch_rollup_test.go`; re-record `testdata/touch_deck_golden.txt`.

- [ ] **Step 1: Write the failing tests.** Use the scenes and helpers the existing tests use
  (`startScene`, `touchScenes`, `interactCtx`, `moreLevel`). Find each scene by name in
  `touchScenes`, and fail when it is missing.
  - `TestRollUp_RealMenus`, a table of scene, opened button and the button keys or labels that
    must show: "an NPC room", Cast: Taunt, Rally, Warcry; "a player corpse", Interact:
    contains Assess and no Corpse; "a companion and a meal", More > Companions: Look,
    Assist: ..., Dismiss; "a caster", Cast: Iron Will in Enhancement's place; "a pitch-dark
    room", Look held: Scan, Track; "an enchanting circle", Interact: Disenchant and no Craft;
    a screen reader in a fight whose only move is Fire: Fire in place of Special attacks.
  - `TestRollUp_OneLock`, a room with one locked chest (the lock scenes hold two locks): key
    only: Unlock; unlocked with the key: Lock; rank 1 and lockpicks: Pick lock; rank 3 and a
    kit: Open, which opens Defuse; key and lockpicks: Open with both.
  - `TestRollUp_MoreGroups`: a player whose Stealth holds one action sees it in More; one whose
    Recover holds two or more still sees Recover.
  - `TestRollUp_AMenuThatAsksWhichStays`, the same table the other way: Steal, Shadow and
    Plant ("a thief"), Give and Sell ("a shop"), Eat and Quaff ("a companion and a meal"),
    Storage's Put in, Craft ("a forge"), one empty open container. Each button keeps its word,
    opens, and its level holds one item.
  - `TestRollUp_OnlyTheseMenusAreGroups`, the guard. It reads each provider's own levels
    (`Level` with a `Descriptor`, following `Sub` and `LongSub`), since a wrong mark on a list
    of one is gone once `rollUp` ran. Over every `touchScenes` scene, each item with `Group`
    must be in one table of root, path and key with its reason: More's Recover and Stealth, a
    companion, Cast's schools and Rhetoric, Scout, Special attacks, and under a condition the
    test checks: Corpse (one corpse), Open (one lock, and more than a lone Defuse), Craft (its
    level is Disenchant alone). No marked level of one item may be `Stay`, since a rolled-up
    action closes the menu. Probe: a marked `stealItem` with one mark must fail it.

- [ ] **Step 2: Run them.** Expected: `TestRollUp_RealMenus` fails in every row, `TestRollUp_OneLock`
  in the Unlock, Lock and Pick lock rows.

- [ ] **Step 3: Set the marks.** `Group: true` on:
  - `touch_more.go`, `entryItem`: the item of an entry with `group` set.
  - `touch_cast.go`, `schoolItem`.
  - `touch_companions.go`, `companionsLevel`: each companion's item.
  - `touch_attack.go`, `tapLevel`: the screen reader's Special attacks.
  - `touch_interact.go`, `lookLevel`: Scout.
  - `touch_interact_floor.go`, `corpseItem`: `Group: s.selectFor(ruleCorpse).def != nil` (one
    corpse, so the level is its actions).
  - `touch_interact_locks.go`, `openItem`: delete the single-Unlock block, and set

    ```go
    	// One lock: the menu only groups what can be done to it. A lone Defuse
    	// keeps Open in front of it: it rolls once and can spring the trap,
    	// where Pick lock opens its own mini-game first (#1044).
    	group := false
    	if len(sel.list) == 1 {
    		acts := s.lockActions(s.locks[sel.list[0].idx])
    		group = len(acts) != 1 || acts[0].Key != `defuse`
    	}
    	return buttons.Item{Label: `Open`, Opens: true, Sub: `open`, Group: group}, true
    ```

    Its comment says that too, in place of "because a pick can spring a trap".
  - `touch_interact_trade.go`, `craftItem`: `Group: len(recipes) == 0` (only Disenchant).

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run "RollUp|Touch|Button|Interact|More|Cast|Companion" -count=1`.
  Update a test only where it pins a button this plan's table changes, and list each in the
  report. Anything else that fails is a bug.

- [ ] **Step 5: Re-record the golden** with
  `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden` and read
  the diff. Every changed line must belong to a row of "What a player sees". Report the count
  of changed lines per row and anything left over. The record's `child=` count takes an opening
  item's path as its level's path plus one step; give `recordDeck` the real opened path (a new
  `Visit.Opens []string`, set by `walkLevel`), so rolled-up and skipped levels still match.

- [ ] **Step 6: Run** the cost pins, unchanged:
  `go test ./internal/usercommands/ -run "TestTouchGuard_TheTopBuild" -count=1`.

- [ ] **Step 7: Bite.** Mark `stealItem` as a Group: the guard and the "stays" table must fail.
  Remove each mark in turn: its own row must fail. Undo each.

- [ ] **Step 8: Commit** `feat(touch): menus that only group actions roll up`.

### Task 3: One other exit takes the button's place (web client)

**Files:** Modify `_datafiles/html/public/static/js/touchdeck.js`,
`tools/jstest/touchdeck-moves.test.js`, `tools/jstest/touchdeck-menu-map.test.js`.

- [ ] **Step 1: Write the failing tests,** with the files' own `room(...)` and `kinds(...)`
  helpers: a room whose only other exit is `start` draws an `exit` cell named `start` in the
  exits slot, on the phone, tablet, side and Map shapes; a tap sends that exit's id and leaves
  the level at `top`; a locked one shows the lock and its aria says "(locked)"; two exits draw
  `other` as now; none draws the dim `other`; the dark draws `dark`. In a fight the deck blanks
  the slot and the Map holds it; under a prompt the Map holds it; asleep the deck blanks it.
  Focus: closing a server level, or the exits list, in a room with one other exit lands on the
  first role button, never on an exit; with two other exits it lands on the exits button as now.
  The list open with two exits and then one stays open.

- [ ] **Step 2: Run** `node tools/jstest/touchdeck-moves.test.js`. Expected: FAIL.

- [ ] **Step 3: Write it.** One builder for an exit's cell, used by the list and the slot:

```js
    // One other exit as a deck cell: in the exits list, or (slot) in the
    // other-exits button's own place when it is the only one (#1044).
    function exitCell(o, combat, slot) {
        return {
            kind: 'exit', id: o.id, name: o.name, label: o.label, arrow: o.arrow,
            locked: o.locked, own: o.own, combat: combat, slot: !!slot
        };
    }

    // The cell in the other-exits place: the button, or the one exit it
    // would list. It shows, holds and blanks as the button does.
    function inExitsSlot(c) { return c.kind === 'other' || (c.kind === 'exit' && !!c.slot); }
```

  In `cells`: the list maps `exitCell(o, model.combat)`; the slot is `dark`, else
  `exitCell(model.others[0], model.combat, true)` when `model.others.length === 1`, else
  `other`. In `deckCells` and `mapCells`, each `c.kind === 'other'` becomes `inExitsSlot(c)`.
  `focusAfter`: when a level closes to the top and the deck has no `other` cell, `want` is the
  first live `srv` cell, so the focus never lands on an exit or an arrow.

- [ ] **Step 4: Run** `node --check` on the file, every `tools/jstest/*.test.js` and every
  `tools/webclient-tests/*.js`. A fixture with exactly one other exit that a test opens as a
  list gets a second exit; list each.

- [ ] **Step 5: Bite.** Put `c.kind === 'other'` back in `mapCells`: the prompt test must fail.
  Take the new line out of `focusAfter`: the focus test must fail.

- [ ] **Step 6: Commit** `feat(touch): a lone other exit is its own button`.

### Task 4: Docs, checks, review, hands-on, PR

- [ ] **Step 1: Docs.** `internal/buttons/context.md`: a "Roll-up" section (`Group`,
  `rollup.go`, what skips and what rolls, Back). `internal/usercommands/context.md`: where the
  marks are, Open's actions and the lone Defuse, and its target table's lock row. The 3b spec
  (`2026-12-09-touch-3b-more-items-design.md`), after "Two-item menus fold up": a dated note
  with the rule and the quotes. Spec 3 (`2026-11-27-touch-command-bar-design.md`) section 7.1:
  one dated line. `docs/README.md`: rows for `rollup.go`, both new tests and this plan.
  `docs/PATCH_NOTES.md`, dated the build day, under "(touch)":

  > - On the touch controls, if a room has just one other exit, its button now shows that exit.
  >   One tap takes you through.
  > - Menus with a single action now show that action straight away. If you know one spell of a
  >   school, Cast shows the spell where the school was.
  > - Menus that ask who or what, such as Steal, Give and Sell, still always ask.

- [ ] **Step 2: Gates** per `dogmud-shipping`: gofmt, build, vet, `bash tools/lint.sh`, the full
  test run, every JavaScript test, the boot check.
- [ ] **Step 3: Skeptics CAR** on `origin/master..HEAD`; check every finding against source;
  log field feedback.
- [ ] **Step 4: Push and open the PR** ("Part of #1044, part of #779"), watch CI.
- [ ] **Step 5: Owner hands-on before merge,** on a local server with a character made through
  `new` (no admin, no companions):
  1. In The Void, the button beside the arrows says **start**. Tap it once: the game begins.
  2. In your first room, before casting anything, tap **Cast**. Right: **Spike**, **Mental** and
     **Rhetor**. Wrong: **Elem** in Spike's place. Tap **Mental**: **Glow** and **Ident**. Back
     goes to Cast.
  Steps 3 to 6 were rewritten after a dry run in the real page (the tutorial start holds you at
  the pool until Hadwen's rite is done). Start as Veteran, in Thornwall's temple:
  3. The button beside the arrows says **portal**. Tap More, Recover, Rest: it says **Stand**.
     Double tap Stand: you stand up and stay in the temple.
  4. South, south, west, to the City Beggar. Interact, **Steal**: it opens a list with the
     beggar's name and steals nothing yet.
  5. South, to the Thornwall Thug. Kill the thug, then Interact: **Corpse** opens Assess and
     Salvage.
  6. Back to the temple (north, east, north, north) and through the **portal**. Optional: north,
     north, east, north, east three times, north, east three times, south, east, to the Cracked
     Cistern. The button shows a northeast arrow; one tap goes, and the next room shows
     southwest, which brings you back.

  The one-companion menu and the Cast menu with no spells are covered by tests only.
- [ ] **Step 6: Merge on green** after the owner's yes, close #1044, comment on #779.

## Self-review

- Every owner ruling has a test: one exit (Task 3), repeat (Task 1), picks stay (Tasks 1, 2),
  risky actions ask (Task 2's table and the lone Defuse), skipped middle menu (Tasks 1, 2).
- Headless only: the companion row, since the owner does not test companions.
- Skeptics plan review, 2026-12-18: 10 findings and 4 concerns, all checked against source. One
  part was wrong: Pick lock is a mini-game (R17), so it does roll up. The rest are in the plan.
