# Touch 3b-0a: item buttons and one stacking rule (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** every deck button that stands for an item shows the inventory panel's icon, its name
in small type and a stack count; the panel, `inventory` and the deck stack items by one rule;
Storage gains Put in and Take out.

**Status:** approved by the owner 2026-12-09 ("A is good. lock that in, mark the plan as
approved"). Build next session, subagent-driven.

**Spec:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`, sections 1.1,
1.1a, 3.1 (stacking) and 6a (the sanity check), approved 2026-12-09. Plan 3b-0b (Wake, Stand,
The Void) is separate. Issue #779; #984 is covered here (shop items show icons).

**Architecture:** `items.Stacks` (beside `items.SameStack`) groups a list into stacks; one
`Character` method says when a potion reads spoiled. `inventory`, the GMCP inventory payload
and the deck's item lists all call them. Buttons gain an optional `item` face (name, type,
subtype, count) that the client draws through the panel's own `itemIconURL` / `itemIconSVG`.

**Tech stack:** Go (internal/items, characters, usercommands, buttons, modules/gmcp), plain JS
(touchdeck.js, webclient-pure.html), Node jstest, Go tests.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-3b0a`, branch
`feat/touch-3b0a-item-buttons`, `CARGO_TARGET_DIR` not used (Go). Remove it after merge.

---

## Facts verified against source (master `72a13bc39`, 2026-12-09)

| # | Fact | Source |
|---|---|---|
| P1 | `items.SameStack(a, b)` compares ItemId, Bauble, Uses, Preserved, QuestGiven, EnchantType, EnchantTier, BottleMultiplier and the Spec override pointer | `internal/items/stacking.go:23-63` |
| P2 | `SameStack` callers: `inventory` three times, storage slots twice | `usercommands/inventory.go:231, 304, 361`; `users/storage.go:93, 116` |
| P3 | `inventory` stacks the pack (line 231) and bandolier (361) with a spoiled check, and the component bag (304) without one. Spoiled is `GetSkillLevel(skills.Alchemy) >= 6 && PotionAging(itm, round).Spoiled()` | `inventory.go:196-240, 290-345, 346-370`; `characters/bandolier.go:110` |
| P4 | The panel stacks pack, bandolier and bag tiles by `name + "\x00" + uses`, and a tile's menu acts on the first item's `handle` | `_datafiles/html/public/webclient-pure.html:1632-1646, 1664` |
| P5 | `GMCPCharModule_Payload_Inventory_Item` has id, handle, name, type, subtype, uses, usesMax, details; built by `newInventory_Item` for the pack (`:651`), bandolier (`:1129`) and bag (`:1153`) | `modules/gmcp/gmcp.Char.go:1015-1052` |
| P6 | `buttons.Item` has Key, Label, Aria, Icon, Dim, Warn, Home, Kind, Ref, Need, Line, Opens, Sub, Holds; `level.go` copies an Item into a wire `Button` | `internal/buttons/provider.go:36-75`; `level.go:150-165`; `protocol.go:36-60` |
| P7 | The client draws a server button's icon with `artIcon` or `svgIcon`, then its label; with art the label keeps to one line (`deck-has-art`, plan 3e E2) | `_datafiles/html/public/static/js/touchdeck.js:620-645` |
| P8 | `item-icons.js` and `item-icon-map.js` load after `touchdeck.js` on the same page, and export `window.itemIconSVG(type, subtype)` and `window.itemIconURL(item)` | `webclient-pure.html:238-242`; `item-icons.js:311`; `item-icon-map.js:277` |
| P9 | Interact > Storage offers List and Stow only; Shop's Sell, Appraise and Offer list `selectFor(ruleBackpack)` one button per item; Buy lists `actions.BuyChoices`, whose `BuyChoice` is Label and Request only | `usercommands/touch_interact_trade.go:102-176`; `actions/buy.go:785-850` |
| P10 | The carried candidates (`tkCarried`) walk `Character.Items` one per item, checked at press by `carries` | `usercommands/touch_targets.go:875-890, 150-160` |
| P11 | `storage remove N` takes one from slot N of `GetSlots()` at that moment; `StorageSlot` is Item and Count; `storage add` finds in the pack, then the bag (`storageFindAddable`) | `usercommands/storage.go:277-286, 352-367`; `users/storage.go:9-12, 51` |
| P12 | The coverage guard keys a plan's completion on a file name holding `touch-command-bar-<plan without dash>`; `touchPlans` lists `3b` | `internal/guards/touch_coverage_guard_test.go:36, 88-100` |
| P13 | Real data: character 10 holds 97 Veilbloom Petals and 82 Ironbark Shavings (pack), 40 Bitter Thistle (bag), 24 Flashbangs (bandolier); the panel's resolver gives Conviction Draught and Stamina Tonic the same icon | local save `users/10.yaml`; `item-icon-map.js` run under Node |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| `items.Stacks` lives in `internal/items` beside `SameStack`, not in usercommands | `modules/gmcp` needs it too and must not import usercommands | Move it; callers unchanged |
| The spoiled test becomes `Character.ShowsSpoiled(itm, round)` | It is inventory's private closure today; the panel and deck need the same answer | Keep a copy per caller (refused by the unify rule) |
| The panel gets a server `stack` key per item rather than computing `SameStack` in JS | One rule, one place (Go); JS would need every SameStack field | Send the fields and port the rule to JS |
| `BuyChoice` gains `Item *items.Item` (nil for a condition or a non-item row) | The Buy list must name the item for its icon; the catalogue already builds it | Look the item up again by name in the deck |
| Take out sends `storage remove @<uuid>` of the slot's stored item: `storage remove` learns the `@` handle form, resolved against storage by UUID when the line runs (spec 1.1: "bound to the stored item, never to its slot number"); `Holds` checks that UUID is still stored | The slot number is resolved when the line runs, so two quick presses can take the wrong slot (review A-006); `SameStack` ignores UUID, curse and blob. The handle form is what the panel's menus already send | Slot number plus a check (refused by the review) |
| Put in never lists a quest-given copy | `storage add` fades a quest copy on the way in (`storage.go:383-386`; `stacking.go:38-42`), so its button could only destroy it (review A-001). Typed `storage add` already prefers the bought copy | List it with a warning (owner's call, spec section 7 defers quest-item actions to the owner) |
| Stacked carried levels stay open after a tap (`Stay`), keyed by a stable stack key, each press bound to the stack's current first copy | One button per stack must work tap after tap: today each copy has its own button (review A-004, A-014) | One tap per open |
| Spoiled is one closure owner: `Character.SpoiledNow() func(items.Item) bool` | Three callers (inventory, GMCP, deck) would each write it out (review A-017) | Inline closures |
| A deck item's face name is the panel's (`NameFor(viewer)`), built by one helper the GMCP payload also calls | The panel shows a finder-only bauble by its finder name; the deck must match (review A-009) | `Item.Name()` |
| Sell's list widening to the bandolier and bag stays in 3b-2 with "one reach per verb" | It is a reach change, not a look change; this plan only stacks and dresses the lists | Do it here |

## File map

- `internal/items/stacking.go`, `stacking_test.go`: `Stack`, `Stacks`.
- `internal/characters/bandolier.go`: `ShowsSpoiled`.
- `internal/usercommands/inventory.go`, new `inventory_golden_test.go`, `testdata/inventory.golden`.
- `modules/gmcp/gmcp.Char.go` and its test: `stack` key.
- `_datafiles/html/public/webclient-pure.html`; `tools/jstest/inv-stack.test.js` (new).
- `internal/buttons/provider.go`, `protocol.go`, `level.go`, `fold.go`, tests: `ItemFace`.
- `_datafiles/html/public/static/js/touchdeck.js`, `static/css/dashboard.css`;
  `tools/jstest/touchdeck-items.test.js` (new).
- `internal/usercommands/touch_items.go` (new: the one place a deck item face is built),
  `touch_targets.go`, `touch_interact_trade.go`, `actions/buy.go`, tests.
- `internal/buttons/coverage.yaml`, `internal/guards/touch_coverage_guard_test.go`.
- `context.md` of items, characters, buttons, usercommands, modules/gmcp; `docs/PATCH_NOTES.md`;
  `tools/playtest/goals/2026-12-09-item-sanity.yaml` (new); `docs/README.md`.

---

### Task 1: Golden test of `inventory` before anything moves

**Files:** Create `internal/usercommands/inventory_golden_test.go`,
`internal/usercommands/testdata/inventory.golden`.

- [ ] **Step 1:** Write a test that builds one character through the real helpers the
  existing inventory tests use (`inventory_2h_block_render_test.go` shows the setup) holding:
  three plain Trail Rations; a bought and a quest-given copy of one item (`QuestGiven: true`);
  an enchanted and a plain copy of one weapon (`EnchantType`/`EnchantTier`); two fresh and
  one spoiled potion of one kind in the **pack** and the same in a worn **non-preserving**
  bandolier (Alchemy 6, `crafted_round` far in the past so `PotionAging` reads spoiled; a
  preserving belt reads at peak, `characters/context.md`); a worn component bag with 5 of
  one component; a charged item (`Uses` 3). Assert in code, beside the golden, that
  "(turned)" and "(quest gear)" appear (so the fixture really holds those cases). Run `Inventory("", user, room, 0)`, drain the user's messages
  (`events.DrainQueuedMessagesForTest`), strip nothing, and compare with
  `testdata/inventory.golden`; `UPDATE_INVENTORY_GOLDEN=1` rewrites it.
- [ ] **Step 2:** Run it with the env var on master's code to write the golden; read the file
  and check by eye that each case shows (stack counts, spoiled apart, quest copy apart,
  enchanted apart, the bag's stack).
- [ ] **Step 3:** Run without the env var: PASS. Prove it can fail by breaking the code, not
  the golden: in Task 2, once on the helper, drop the `Spoiled ==` comparison and pass `nil`
  for the pack's spoiled test in turn; each must FAIL the golden; restore.
- [ ] **Step 4:** Commit: `test(inventory): golden output before the stacking helper`.

### Task 2: `items.Stacks` and `Character.ShowsSpoiled`; `inventory` on them

**Files:** `internal/items/stacking.go`, `stacking_test.go`; `internal/characters/bandolier.go`
and its test; `internal/usercommands/inventory.go`.

- [ ] **Step 1: failing tests.** In `stacking_test.go`:

```go
func TestStacks_GroupsBySameStackInFirstSeenOrder(t *testing.T) {
	a, b := Item{ItemId: 10001}, Item{ItemId: 10002}
	q := Item{ItemId: 10001, QuestGiven: true}
	got := Stacks([]Item{a, b, a, q, a}, nil)
	require.Len(t, got, 3)
	require.Equal(t, 3, got[0].Count)
	require.Equal(t, 10002, got[1].Item.ItemId)
	require.True(t, got[2].Item.QuestGiven, "a quest copy is its own stack (#940)")
}

func TestStacks_SpoiledSplits(t *testing.T) {
	// Two potions SameStack calls identical (only their UUIDs differ), so
	// only the spoiled check can split them: the test fails without it.
	fresh, old := Item{ItemId: 20001, UUID: uuid.New()}, Item{ItemId: 20001, UUID: uuid.New()}
	require.True(t, SameStack(fresh, old), "premise: identical but for the instance")
	spoiled := func(i Item) bool { return i.UUID == old.UUID }
	got := Stacks([]Item{fresh, old, fresh}, spoiled)
	require.Len(t, got, 2)
	require.Equal(t, 2, got[0].Count)
	require.True(t, got[1].Spoiled)
}
```

  (Check the UUID field's type in `items.Item` and use its constructor.)

  Also a test that `nil` for spoiled never marks a stack spoiled.
- [ ] **Step 2:** Run `go test ./internal/items/ -run Stacks`: FAIL (undefined).
- [ ] **Step 3: implement** in `stacking.go`:

```go
// Stack is one row of identical items: the first one seen stands for the
// rest, and Count says how many.
type Stack struct {
	Item    Item
	Count   int
	Spoiled bool
}

// Stacks groups list by SameStack in first-seen order, keeping spoiled and
// fresh apart when spoiled is given (nil: nothing reads spoiled). It is the
// one stacking rule: inventory, the web panel (Char.Inventory's stack key)
// and the touch deck's item lists all call it.
func Stacks(list []Item, spoiled func(Item) bool) []Stack {
	out := []Stack{}
	for _, it := range list {
		sp := spoiled != nil && spoiled(it)
		merged := false
		for i := range out {
			if out[i].Spoiled == sp && SameStack(out[i].Item, it) {
				out[i].Count++
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, Stack{Item: it, Count: 1, Spoiled: sp})
		}
	}
	return out
}
```

  In `bandolier.go`:

```go
// ShowsSpoiled is whether c sees itm as spoiled at round now: only an
// alchemist of rank 6 or more tells (inventory's rule since #794), and only
// a potion PotionAging reads spoiled is.
func (c *Character) ShowsSpoiled(itm items.Item, now uint64) bool {
	return c.GetSkillLevel(skills.Alchemy) >= 6 && c.PotionAging(itm, now).Spoiled()
}

// SpoiledNow is ShowsSpoiled at the current round, the spoiled test every
// stacked list passes to items.Stacks (inventory, Char.Inventory, the deck).
func (c *Character) SpoiledNow() func(items.Item) bool {
	now := util.GetRoundCount()
	return func(itm items.Item) bool { return c.ShowsSpoiled(itm, now) }
}
```

  `Stacks` also records each stack's members (`Members []int`, the indices into the list),
  so the GMCP key in Task 3 is read from the same pass, not rebuilt.

  (`characters/character.go` already imports `internal/skills`, so there is no cycle.)
- [ ] **Step 4:** Replace inventory's three loops with `items.Stacks`: pack and bandolier pass
  `user.Character.SpoiledNow()`, the bag passes `nil`. Keep the name formatting code exactly (it reads `stack.Item`,
  `stack.Count`, `stack.Spoiled` where it read `entry`).
- [ ] **Step 5:** `go test ./internal/items/ ./internal/characters/ ./internal/usercommands/`
  PASS, the golden of Task 1 unchanged.
- [ ] **Step 6:** Commit: `refactor(items): one stacking rule, items.Stacks, for inventory`.

### Task 3: The panel stacks by the server's rule

**Files:** `modules/gmcp/gmcp.Char.go` and test; `webclient-pure.html`;
`tools/jstest/inv-stack.test.js`.

- [ ] **Step 1: failing Go test.** Build the payload for a character with, in the pack, a
  bought and a quest copy of one item (same name) plus two plain copies of another; in a
  non-preserving bandolier, two fresh and one spoiled potion (Alchemy 6); in the bag, two
  copies of a component. Assert every item in all three containers has a non-empty `stack`,
  equal within each true stack and different for bought and quest, fresh and spoiled.
- [ ] **Step 2:** Add `Stack string \`json:"stack"\`` to the payload item. For each of the
  three containers, run `items.Stacks` over the list the container already walks (pack and
  bandolier with `ShowsSpoiled`, bag with nil) and give every item the representative's UUID
  as its `stack` (a map from UUID to key built in the same pass). One helper,
  `stackKeys(list []items.Item, spoiled func(items.Item) bool) map[string]string`, beside
  `newInventory_Item`.
- [ ] **Step 3:** In `webclient-pure.html:1639`, key by `ri.stack || ((ri.name || "") + "\x00"
  + (ri.uses || 0))` (the fallback keeps an older server's payload working). Leave the badge and
  the menu code; the menu still acts on the stack's first item, which is now the right copy.
- [ ] **Step 4: jstest** `inv-stack.test.js`: extract the stacking loop into a small named
  function in the page (`invStackItems(rawItems)`) so a test can load it the way
  `questmerge.test.js` loads its helper, or test it through the page source as
  `webclient-colours.test.js` does; assert two same-name items with different `stack` make two
  tiles and the first tile's handle is the first of its own stack. Then, through the tile
  menu's own code path, Drop on the bought-copy tile builds a line naming that tile's
  `@uuid`, not the quest copy's (spec 6a line 3; review A-011).
- [ ] **Step 4a: the marks (owner ruling 2026-12-09, option A).** Split tiles must be told
  apart: a quest copy and a turned potion carry
  inventory's own words ("quest gear", "turned") in a new payload field `mark`, from one
  helper `inventory.go` and the payload both call (move inventory's suffix code,
  `inventory.go:258-260, 377-378, 438-445`, into it). The panel shows the mark under the
  tile and in its title; the deck face carries the same `mark` and the label reads
  "Firebomb (quest gear)". `name` stays the plain name, because `itemIconURL` picks the icon
  by name (`item-icon-map.js`).
- [ ] **Step 5:** `go test ./modules/gmcp/`, `node tools/jstest/inv-stack.test.js`, PASS.
- [ ] **Step 6:** Commit: `fix(webclient): the inventory panel stacks by the server's rule`.

### Task 4: Buttons carry an item face

**Files:** `internal/buttons/provider.go`, `protocol.go`, `level.go`, `fold.go`, tests;
`internal/buttons/context.md`.

- [ ] **Step 1: failing test** in `level_test.go`: a level whose item has
  `Item: &ItemFace{Name: "Veilbloom Petal", Type: "object", Subtype: "", Count: 97}` sends a
  Button whose `Item` equals it; an item without one sends `item` omitted (JSON check).
- [ ] **Step 2:** Add to `provider.go`:

```go
// ItemFace names the item a button stands for, for the client's item icon
// (the inventory panel's itemIconURL / itemIconSVG) and its count badge.
// Count 1 draws no badge.
type ItemFace struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Count   int    `json:"count"`
}
```

  `Item.Item *ItemFace` and `Button.Item *ItemFace \`json:"item,omitempty"\``; copy it in
  `level.go` beside `Icon` and in `fold.go:58` beside `cand.Icon`. Add `Item` to the string
  fields `top.go:283` checks only if that check reads every Button text (read it first).
- [ ] **Step 3:** Tests PASS; commit: `feat(buttons): an item face on a button`.

### Task 5: The client draws item buttons

**Files:** `touchdeck.js`, `dashboard.css`, `tools/jstest/touchdeck-items.test.js`,
`tools/webclient-tests` if a page test covers deck drawing.

- [ ] **Step 1: failing jstest:** load `touchdeck.js` with `item-icon-map.js` and
  `item-icons.js` as `touchdeck-buttons.test.js` loads its deck; draw a server button with
  `item: {name: "Veilbloom Petal", type: "object", subtype: "", count: 97}`. Assert: an `img`
  whose `src` is `itemIconURL(item)` with `alt=""`; a `deck-badge` reading `×97`; the label;
  the class `deck-has-art`. A second button whose `itemIconURL` is null draws the
  `itemIconSVG` glyph; with `count: 1` there is no badge; a button with no `item` draws as
  before. An image that fails to load is replaced by the glyph (call its `onerror`).
- [ ] **Step 2:** In `touchdeck.js` beside `artIcon`:

```js
    // An item's picture, as the inventory panel draws it (webclient-pure
    // renderTileIcon): the painted icon from itemIconURL, else the outline
    // glyph by type. Hidden from screen readers; the button carries the words.
    function itemIcon(doc, item) {
        var url = (typeof window.itemIconURL === 'function') ? window.itemIconURL(item) : null;
        var glyph = function () {
            var svg = (typeof window.itemIconSVG === 'function') ? window.itemIconSVG(item.type, item.subtype) : '';
            if (!svg) return null;
            var s = doc.createElement('span');
            s.className = 'deck-art deck-art-glyph';
            s.setAttribute('aria-hidden', 'true');
            s.innerHTML = svg; // our own static SVG table, no item text in it
            return s;
        };
        if (!url) return glyph();
        var img = doc.createElement('img');
        img.className = 'deck-art';
        img.setAttribute('alt', '');
        img.onerror = function () {
            var g = glyph();
            if (img.parentNode) { if (g) img.parentNode.replaceChild(g, img); else img.parentNode.removeChild(img); }
        };
        img.setAttribute('src', url);
        return img;
    }
```

  In the draw at `:621`, `var icon = c.item ? itemIcon(doc, c.item) : (c.icon ? ... : null);`,
  and for a count above 1 append `textEl(doc, 'deck-badge', '×' + c.item.count)`. The
  `deck-has-art` test becomes `icon.className.indexOf('deck-art') === 0`. Pass `item` through
  where the client copies a server button into its cell (`touchdeck.js:828`, `kind: 'srv'`:
  add `item: b.item || null`).
- [ ] **Step 3:** CSS: `.deck-badge` top-right, brass on dark, 9px bold, the panel's badge
  colours (`.inv-qty` in `dashboard.css`); `.deck-art-glyph svg` sized as `.deck-art`; the
  label of an item button in small type (`.deck-has-item .deck-label`, smaller than
  `.deck-label` at `dashboard.css:442`), one line, ellipsized (spec 1.1a). Check
  `webclient-colours.test.js` and `touch-targets.test.js` still pass (colours measured; no
  size set on a deck button).
- [ ] **Step 4:** Run every `tools/jstest/*.test.js` and `node --check` on changed JS: PASS.
- [ ] **Step 5:** Commit: `feat(touchdeck): item buttons draw the panel's icon and a count`.

### Task 6: The deck's carried lists stack and wear the face

**Files:** create `internal/usercommands/touch_items.go`; `touch_targets.go`;
`touch_interact_trade.go`; tests beside them.

- [ ] **Step 1: failing tests** (in the style of `touch_interact_guard_test.go`): a character
  with 3 Trail Rations, a quest copy and a bought copy of one item. Shop > Sell lists 3 buttons
  (Rations ×3, the bought copy, the quest copy), the rations button's face has `Count: 3`.
  **Tap twice in a row** on Rations ×3: two rations sold, the level still open, the button
  now ×1 (Stay; review A-004). **Two quick taps** before the level rebuilds: both run (the
  stable key finds the button in the rebuilt level; A-014). **The right copy:** pressing the
  quest-copy button sells nothing of the bought copy, checked by UUID, and the other way
  round (review A-012). A press after the rations are gone is refused (B31). Interact > Give
  lists the same stacks. A face's name, type and subtype equal the final `Char.Inventory`
  payload's for that item (after its `NameFor` override; A-009), a finder-only bauble
  included. The top-build guards (`topBuildCosts`, `TestTouchGuard_TheTopBuildMakesNoLabels`)
  pass unchanged (A-013).
- [ ] **Step 2:** In `touch_items.go`:

```go
// itemFace is the deck face of a stack: what the inventory panel's icon
// reads (Char.Inventory's name, type, subtype) and its count. The one place
// a deck item face is built (spec 3b section 1.1a). The name is the panel's:
// the shared item-name helper of Task 3 (NameFor the viewer, plus
// inventory's "(quest gear)" / "(turned)" words).
func itemFace(viewer *characters.Character, viewerId int, st items.Stack) *buttons.ItemFace {
	spec := st.Item.GetSpec()
	return &buttons.ItemFace{Name: shownItemName(viewer, viewerId, st), Type: string(spec.Type),
		Subtype: string(spec.Subtype), Count: st.Count}
}
```

  `shownItemName` lives where both the GMCP payload and usercommands can call it (in
  `characters`, beside `SpoiledNow`), and the GMCP payload's name is set by it too.

```go
```

- [ ] **Step 3:** `tkCarried` stays a per-item walk, so counting it builds nothing (the
  cost rule, `usercommands/context.md`). Stacking happens only where a level's items are
  made: one function `carriedStacks(s) []items.Stack` (in `touch_items.go`, over `c.Items`
  with `c.SpoiledNow()`) that the Sell, Appraise, Offer, Give and Plant builders read
  (`touch_interact_trade.go:130-136`, and Give's and Plant's, found by `ruleBackpack`). Each
  stack's button: `Key` = the stack key (the stack's first copy's ItemId plus its split
  fields, the same key Task 3 sends the panel, one function), `Line` and `Holds` bound to the
  stack's current first copy's `ShorthandId()`, `Item: itemFace(...)`. These levels become
  `Stay`. The label stays `s.targetLabel(c)`; the aria adds the count and the place: "Sell
  Trail Rations, 3 of them, in your pack".
- [ ] **Step 4:** Tests PASS, then the whole `usercommands` package and `internal/guards`.
- [ ] **Step 5:** Commit: `feat(touch): carried item lists stack and show the item's icon`.

### Task 7: Shop's Buy rows wear the face

**Files:** `internal/actions/buy.go` and test; `touch_interact_trade.go`.

- [ ] **Step 1: failing test:** `BuyChoices` for a shop with two item stock lines of
  different ids and a buff row returns, row by row, an `Item` whose name equals the row's
  label (the twin "#2" aside), and `Item == nil` for the buff. A `shopLevel` Buy test reads
  each built button's face and checks the same per row (review A-010).
- [ ] **Step 2:** `BuyChoice` gains `Item *items.Item`. `choicesNamed` takes the items
  parallel to the names; `shelfChoiceNames` and `buildLegacyCatalog`'s names come with the
  item each name was built from (the catalogues build `items.New(ItemId)` or hold the shelf
  item already: `buy.go:88-93, 720-730`). Nothing about what Buy buys changes.
- [ ] **Step 3:** The Buy level sets `Item: itemFace(items.Stack{Item: *c.Item, Count: 1})`
  when `c.Item != nil` (no count badge: a shop row is not a stack the player holds).
- [ ] **Step 4:** `go test ./internal/actions/ -run Buy` and the shop deck tests PASS.
- [ ] **Step 5:** Commit: `feat(touch): shop rows show the item's icon`.

### Task 8: Storage, Put in and Take out

**Files:** `touch_interact_trade.go` (`storageLevel`), `storage.go`, `touch_targets.go`
(two new candidate kinds, `tkStorable` and `tkStored`, and their registered holds checks),
the touch guard tests, `users/storage.go` (find by UUID), tests; `coverage.yaml`.

- [ ] **Step 1: failing tests:** at a storage room, Storage's level is List, Stow, Put in,
  Take out (Put in only with something `storage add` takes; Take out only with a slot).
  - Put in lists stacks of the pack, then the bag; a **bag-only** stack's press stores one
    from the bag; a hot stolen bauble is not listed; a **quest copy is not listed** beside its
    bought copy, and the bought copy's button stores the bought copy (by UUID). The message
    names the item, not the ref ("You placed the Trail Rations into storage"; review A-016).
  - Take out lists one button per slot, face count = slot count, line
    `storage remove @<uuid>` of the slot's stored item. **Queued presses:** slots A, B, C;
    press A's button then B's before either line runs: A and B leave, C stays. **Stale:**
    after A's slot empties, the old A button is refused. **Alike names:** two stored items
    whose names match one typed word: each button takes its own.
  - Typed `storage remove @<uuid>` works and refuses a UUID not stored; every older typed form
    (`storage remove N`, `storage remove <name>`, quantities) behaves as before.
- [ ] **Step 2:** Implement. `users.Storage` gains `FindByUUID`; `storage remove` reads an
  `@` handle first (the sigil `characters.ItemHandleSigil`) and takes one of that slot.
  Put in's reach and the press share one predicate, `storageTakes(itm, zone, now) bool`
  (cool, not quest-given), which `storageFindAddable` also calls, over the pack then the bag;
  the candidates come from a `tkStorable` kind in `eachCandidate` and a registered holds check,
  Take out from `tkStored` (so `TestTouchTargets_OneHome` and the holds registry see them;
  review A-015). The success line of `storage add` names the stored item's `DisplayName()`.
  Labels: the item name, cut by `buttons.ShortLabel`; the full name, count and place
  ("in storage", "in your component bag") in the aria. This settles spec section 7's "Take
  out's label when a slot's name is long".
- [ ] **Step 3:** `coverage.yaml`: rows `storage add` (home "Interact > Storage > Put in")
  and `storage remove` (home "Interact > Storage > Take out"), as the guard keys subforms (check
  how `touch_coverage_guard_test.go:106-150` reads a subform row before writing them).
- [ ] **Step 4:** Tests and `internal/guards` PASS.
- [ ] **Step 5:** Commit: `feat(touch): storage Put in and Take out, one item a tap`.

### Task 9: The guard's plan ids

**Files:** `internal/guards/touch_coverage_guard_test.go`, `coverage.yaml`.

- [ ] **Step 1:** `touchPlans` gains `3b-0a`, `3b-0b`, `3b-1`, `3b-2`, `3b-3` and drops `3b`,
  and every `plan: "3b"` row is re-tagged to its plan (storage rows `3b-0a`; wake `3b-0b`;
  companion rows `3b-1`; Character and Items rows `3b-2`). Only the re-tag: spec 1.4's other
  row rulings (knee, gearup, ask, alias, quit, start, pet) belong to plan 3b-0b, so the two
  PRs never edit the same rows (review A-019). 3b-0a merges first.
- [ ] **Step 2:** `touchPlansBuilt` gains `3b-0a`.
- [ ] **Step 3:** `go test ./internal/guards/` PASS. Commit: `test(guards): touch plan ids 3b-0a to 3b-3`.

### Task 10: Docs, the sanity check, and the hands-on test

- [ ] **Step 1:** `context.md` of `internal/items` (Stack, Stacks), `internal/characters`
  (ShowsSpoiled), `internal/buttons` (ItemFace), `internal/usercommands` (touch_items.go, the
  storage levels), `modules/gmcp` (the `stack` key). Run `tools/context_md_audit.py`.
- [ ] **Step 2:** `docs/PATCH_NOTES.md`: "On a touch screen, items on the buttons now show
  their pictures, with a count for a pile. You can put things into storage and take them out
  from the buttons. The inventory panel now keeps a quest's copy of an item apart from one you
  bought." `docs/README.md`: the plan, the two new test files, the goals file.
- [ ] **Step 3: sanity goals file** `tools/playtest/goals/2026-12-09-item-sanity.yaml`
  (profile `mid`, a `grant_items` set with a quest copy and a bought copy, a component, a
  potion): walk spec 6a line 2 typed (get, drop, stash, give, buy, sell, storage add and
  remove by name, slot and handle, equip, remove, quaff, eat, throw in a fight), checking
  where each item ends up and which copy moved; and line 3 in the panel is covered by Task
  3's jstest (the harness has no browser), with the hands-on step below walking it by eye. Run `/playtest local` on the worktree; file anything
  found; fix this plan's regressions in the branch.
- [ ] **Step 4:** Pre-push gates (`dogmud-shipping`): gofmt, build, tests of every touched
  package, every jstest and `node --check`, `bash tools/lint.sh`, boot check.
- [ ] **Step 5:** Skeptics CAR on the branch diff; field-feedback entry; fix what holds up.
- [ ] **Step 6: hands-on (owner or Malia, S21 and the panel on a desktop), ordinary player
  steps only:** create a character with `new`; buy two of a potion and one of a food at a shop
  and see the Buy rows' pictures; open the inventory panel and see one tile ×2; on the phone,
  Interact > Shop > Sell shows the potion with ×2 and sells one; at a storage room put the food
  in and take it out from the buttons; type `inventory` and see the same counts as the panel.
  With a quest's starter item and a bought copy of the same item (a quest that hands one
  out, then the shop), see two tiles in the panel told apart, and Drop the bought one from its
  tile: the quest copy stays.

## Questions for the owner (before building)

1. ~~Telling split stacks apart~~: answered 2026-12-09, option A ("A is good. lock that in"):
   inventory's own words, as Task 3 Step 4a describes. Original question:
   **Telling split stacks apart.** One stacking rule splits a quest's copy from a bought copy,
   and (for an alchemist of rank 6) a turned potion from fresh ones. Today the panel merges
   them into one tile; after this plan they are two tiles that look the same. `inventory`
   already writes "Firebomb (quest gear)" and "Healing Potion (turned)". The plan's default
   (Task 3 Step 4a) shows those same words in the panel's tile name and on the deck button.
   The other choice is a small mark on the tile instead of words.
- [ ] **Step 7:** PR (`--repo pruuk/DOGMud`, "Part of #779", "Part of #984"), checks, merge,
  settle issues, remove the worktree.
