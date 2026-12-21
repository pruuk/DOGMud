# Touch 3b-2c: the Items button (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The empty cell on the touch deck becomes Items. A tap lists everything the player wears and carries; an item opens the actions that work for it, and each action sends the ordinary typed command.

**Architecture:** One new provider, `heldProvider` (`internal/usercommands/touch_held.go`), fills the role `buttons.RoleItems` (the old `RoleTarget`, same cell). Its list is the worn items, one each, then the carried stacks, stacked across the bandolier, the bag and the pack by the existing `pilesOf`. Its actions are a table, `heldActions`: each row reads where its command looks from `itemReach` and asks the command's own rule whether it takes the item, so seven small predicates move out of the commands into functions both sides call. Each press check is the command's own finder. The one-home guard learns the spec's exception for Items' item levels.

**Tech Stack:** Go, testify. No client change: a role's name never reaches the client (F3).

Issue: #779 (touch arc). Spec: `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md` sections 3.1 to 3.3, amended by this plan's Task 6. Before it: the back-one-step plan (`docs/superpowers/plans/2026-12-21-touch-stay-back-one-step.md`), which this branch is cut from once merged. After it: 3b-3 (wide decks). Status: waiting for the owner's approval. Branch: `feature/touch-items-button`.

## Owner rulings behind this plan

| Date | Ruling |
|---|---|
| 2026-12-09 | The empty Target cell becomes Items (asked as A, B or C: "A") |
| 2026-12-09 | An item's level offers every action that works for it: "A is fine" |
| 2026-12-09 | Identical items stack as `inventory` stacks them ("A"); the component bag is included: "Listing the items all in one list is fine" |
| 2026-12-09 | Throw "only needs to be lit if you have a valid grenade-style potion available AND the cooldown is available AND you have a valid target to chuck it at" |
| 2026-12-10 | A button press acts as typing its line; a stack's button names the pile, and the copy is chosen when the line runs |
| 2026-12-19 | Quest gear in Items, option A: no Drop, Stash or Salvage on the deck; typed commands unchanged |
| 2026-12-21 | "When you are in a bank, stowing the item is an option we should have." Built as Store, in a storage room |
| 2026-12-21 | An item with one action still opens its actions (asked as "Always open" or "Act at once": "Always open") |
| 2026-12-21 | The same item in two places is one button whose menu holds every action that works on any copy (asked as "One button" or "Two numbered buttons": "One button") |
| 2026-12-21 | Component bag items get Look at too (asked as "Add it" or "Leave it out": "Add it") |
| 2026-12-21 | When the last copy goes, the deck goes back one step ("Back one step"): shipped in PR #1087 |
| 2026-12-21 | When wearing and carrying nothing, the cell shows "Inv" (does not open) and runs `inventory` (like typing it), relaxing the no-read face rule for this zero-alloc check |

## Facts verified against source (master `ead2ad6fa`, 2026-12-21)

| # | Fact | Where |
|---|---|---|
| F1 | The cell exists with no provider: `RoleTarget = "target"`, upright row 1 column 5, sideways row 3 column 2, shown free, asleep and in a fight | `internal/buttons/layout.go:79, 180, 197, 257` |
| F2 | Outside `internal/buttons` (layout, two tests) only one gmcp test names `RoleTarget`. The recorded deck has no `root="target"` line | grep over `internal`, `modules`; `internal/usercommands/testdata/touch_deck_golden.txt` |
| F3 | A role button's id is issued per user and opaque (`RoleId`); the Button sent to the client has `id`, `kind`, `home` and no role name. `touchdeck.js` holds no quoted `target` | `internal/buttons/ids.go:139`; `protocol.go:40-75`; `_datafiles/html/public/static/js/touchdeck.js` |
| F4 | `itemReach` states where each item list looks; the four places are `inPack`, `inBandolier`, `inBag`, `onBody`; one loop in `eachCandidate` reads it | `internal/usercommands/touch_targets.go:98-129, 978-999` |
| F5 | `pilesOf` stacks a rule's whole list across places by `items.Stacks` with `SpoiledNow`, marks a stack in more than one place `split`, and names it by its first copy's place; `pileItem` builds the button (label, face, aria "N of them, the first in your bandolier") | `touch_items.go:77-124` |
| F6 | A group of one is replaced by its one option only when the item is marked `Group`; an unmarked item always opens | `internal/buttons/rollup.go:37-52` |
| F7 | In a fight the registry refuses `drop`, `equip`, `remove`, `salvage`, `stash` and `storage`; it allows `eat`, `drink`, `get`, `look`, `quaff`, `read`, `throw`, `use`. More hides a refused command with `fightAllows` | `usercommands.go:119-260`; `touch_more.go` `fightAllows`, `entryItem` |
| F8 | `equip` takes a weapon or the Wearable subtype, tested inline in three places; its line says "wear" for the Wearable subtype and "wield" otherwise | `equip.go:94-97, 107, 169`; `internal/actions/remove_equip.go:62-65` |
| F9 | `use` takes the Usable subtype, tested inline | `use.go:79` |
| F10 | `read` shows a Readable item's blob, else any item's description, and fires a quest trigger only for a room feature, when nothing carried matches. 31 of the world's items are the Readable type; 233 are `object` | `read.go:29-62`; `_datafiles/world/dogmud/items` |
| F11 | `salvage` refuses an item with no recipe, no salvage returns and no spoiled potion, tested inline; `salvageableSource` takes the pack and the bandolier | `salvage.go:77-95, 246` |
| F12 | Eat or drink is chosen by the Drink type, inline in `ConsumeFood` and again in Recover's level | `internal/actions/food.go:100-103`; `touch_recover.go:61-64` |
| F13 | Attack's Throw is dim by `dim || !s.throwCanLand()`. Every caller of `moveItem` passes `dim` as `!actions.SpecialMoveReady`, or `false` where the timer is already known ready (`anyMoveLit`) or Dim is unread (`moveProvider.Line`) | `touch_attack.go:121-126, 306-310, 341`; `touch_combat.go:128-131, 147` |
| F14 | The one-home guard maps each command a fixed button runs to its top-level tree and fails on two trees | `button_home_guard_test.go` `homeRoots`, `oneHomeViolations` |
| F15 | Interact > Storage > Put in sends `storage add @pile:<key>` over `ruleStorable` (pack, then bag); `storageTakes` leaves out quest gear and a hot stolen item; its press check is `storesPile` | `touch_interact_trade.go:189-207`; `storage.go:387`; `touch_targets.go:126, 1375` |
| F16 | `get <ref> from bandolier` and `from bag` read a handle or a pile ref since plan 3b-2b | `get.go:321-383` |
| F17 | Coverage rows `drop`, `equip`, `inventory`, `read`, `remove`, `stash`, `use` are `panel: "4b"`; `touchPlansBuilt` ends at `3b-2a` | `internal/buttons/coverage.yaml`; `internal/guards/touch_coverage_guard_test.go:202` |
| F18 | `reachScene` makes its room a storage room | `touch_reach_test.go` `reachScene` |
| F19 | Strongbox House (room 5208, Pothole Coulee) is a storage room. Birna hands over a Firebomb when Wade the Marsh (quest 39) is taken; its reward is a Leather Bandolier (item 20059) | `_datafiles/world/dogmud/rooms/pothole_coulee/5208.yaml`; `quests/39-wade_the_marsh.yaml` |
| F20 | `Uses` is part of a stack's key (`stackIgnored` does not list it), so one use of a multi-use item gives its stack a new key. Six item files have `uses:` of 2 or more | `internal/items/stack_identity.go:17-26`; `_datafiles/world/dogmud/items` |
| F21 | Every worn item gets a UUID when a character is validated, which happens on load and on wearing | `internal/items/items.go:221-228`; `internal/characters/validate.go`; `internal/users/users.go` |
| F22 | A new rule is added to `declaredRules`; a press check must be a named function the stale guard knows (`knownHoldsBuilders`) | `touch_targets_test.go:307-310`; `touch_targets_guard_test.go` |
| F23 | The recorded deck's scenes hold no worn item, bag item or throwable | `touch_deck_golden_test.go` |

**Dry run.** Every diff below is the code that ran in `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-items` on 2026-12-21, on top of the back-one-step dry run. `go build ./...` and `gofmt -l internal modules` were clean; `go test ./...` passed (150 packages, exit 0) and I re-ran `internal/buttons`, `internal/usercommands`, `internal/guards` and `internal/items` myself. Ten deliberate breaks each failed a test (Task 5). A skeptics review of this plan's first draft found 6 points and 8 concerns; each was checked against the source, 12 acted on, and the owner ruled on the three a player sees. Not yet run: lint, the tasks applied one at a time to a clean checkout, the isolated boot check, a phone page, skeptics on this revision and on the finished work, the hands-on.

## What the player sees

| Where | Today | After |
|---|---|---|
| The cell between other exits and Interact | Empty | **Items** |
| Tap Items | Nothing | One list: worn gear, one button each, then everything carried. Twins are one button with a count, also when they sit in two places (thread in the pouch and the backpack); the button sits where the first copies are, in the order bandolier, component bag, backpack |
| Tap an item | | Its actions, always, even when there is one. The menu stays open, so a second tap acts on the next copy |
| A worn item | | Remove, Look at |
| A carried item | | Each of these that works on any copy of it: Wear or Wield, Use, Read, Quaff or Eat or Drink, Throw, Salvage, Look at, Take out (a copy in the bandolier or the bag), Drop, Stash (a copy in the backpack); in a storage room, Store (a copy in the backpack or the bag) |
| Quest gear | | No Drop, Stash, Salvage or Store |
| In a fight | | No Remove, Wear, Wield, Salvage, Drop, Stash or Store: typed, each is refused in a fight |
| Throw | | Grey exactly when Attack's Throw is grey. Asleep it is not shown |
| The last copy goes (Remove, Drop your only one) | | You land on the Items list (the back-one-step plan) |
| A use spent on a two-use item | | Its menu stays |
| Nothing worn or carried | | Cell reads **Inv**; tapping it runs `inventory` (no menu opens) |

Typed commands do not change. Recover's Eat or drink and Attack's Throw look and act as before.

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| An action's line names the pile, and the command picks the copy: with tonics in both places Quaff drinks the bandolier's first, Eat eats the pack's first | The 2026-12-10 ruling: a press acts as typing its line | Name one copy; two quick taps then act once |
| With copies in both the bandolier and the bag, Take out takes from the bandolier | One button an action; the first place in list order | One Take out per place |
| The guard's exception gains Take out by its form (`get ... from bandolier` or `from bag`) | The spec's actions table has Take out and its closed list has no `get`; Interact's Get is the floor's and a container's. No player sees a difference | Drop Take out from Items, or add `get` whole |
| Store's label is "Store"; it sends Put in's line, and is the guard's by its form (`storage add`) | "Put in" on an item's own menu does not say where; `stow` is another command (all crafting materials) | Any other word |
| Read shows on the Readable type only | Typed `read` shows any description, and every item has one. Look at shows the same text, and no quest waits on `read` of a carried item (F10). `read.go` itself notes that notices are often authored as plain objects; those get Look at, not Read | Show Read on every pack item, or tag the notices |
| No Hold label | The command's own words are wear and wield (F8) | Add it for a kind the owner names |
| Throw is dim, never hidden, when it cannot land | As Attack's Throw | Hide it |
| When wearing and carrying nothing, the face reads "Inv" (`Opens: false`) and `Line` runs `inventory` via a zero-allocation `holdsAnyItem` check | Owner ruling 2026-12-21: a silent no-op confuses new players; `holdsAnyItem` checks slice lengths + worn slots with zero allocations (preserving Guard 9's zero-alloc budget) | Always read "Items" |
| Asleep, the list and every action but Throw show | The spec hides only Throw: a sleeper's own gear tells nothing of the room, and a command wakes them as typed | Hide Items asleep |
| Remove, Salvage, Stash and Store leave in a fight with Drop and Equip | One rule, `fightAllows`, the registry's own flag (F7) | None: the tap would be refused |
| A worn item with no UUID would not be listed | No handle names it. It cannot arise in play (F21) | Name it by slot |
| An item's menu is found again by its first copy when its stack key changed | A use changes the key (F20); without this the menu would close after each use of a two-use item | Let it close |

## Files

| File | Change |
|---|---|
| `internal/items/itemspec.go`, `internal/actions/food.go`, `internal/actions/remove_equip.go`, `internal/usercommands/equip.go`, `use.go`, `read.go`, `salvage.go` | Seven predicates out of the commands, no behaviour change |
| `internal/usercommands/touch_recover.go`, `touch_attack.go` | Read `EatWord`; `throwLit` |
| `internal/buttons/layout.go`, two tests there, `modules/gmcp/gmcp.Buttons_test.go` | `RoleTarget` becomes `RoleItems` |
| `internal/usercommands/touch_targets.go`, `touch_items.go` | `tkHeld`, `tkWorn`, `tkTakeOut`, the places' new fields, `heldPiles`, `heldAt`, the press checks |
| `internal/usercommands/touch_held.go` (new) | The provider and its actions |
| `internal/usercommands/touch_held_test.go` (new), `touch_reach_test.go`, `touch_targets_test.go` | Tests |
| `button_home_guard_test.go`, `touch_targets_guard_test.go`, the recorded deck | Guards |
| `internal/buttons/coverage.yaml`, `internal/guards/touch_coverage_guard_test.go` | Seven rows homed, three annotated; the plan marked built |
| Docs | `PATCH_NOTES.md`, `README.md`, four `context.md` files, the 3b spec |

Rules for every task: edit with the Edit and Write tools only; `git add` by path; no stash; run `go build ./...` and the task's tests before each commit; commit messages end with the co-author line.

## Task 1: the commands' own rules, as functions

No behaviour changes. Each command keeps its tests; the deck calls the same functions in Task 4.

- `ItemSpec.IsEquippable`, `ItemSpec.IsUsable` (`internal/items/itemspec.go`)
- `actions.EatWord` (`internal/actions/food.go`), read by `ConsumeFood` and Recover's level
- `equipWears` (`equip.go`), `readText` (`read.go`), `salvageSpoiledPotion` and `salvageYields` (`salvage.go`)
- `throwLit` (`touch_attack.go`): the timer and `throwCanLand` together. Attack's Throw reads it; by F13 the result is the same at every caller

- [ ] **Step 1: Apply**

```diff
diff --git a/internal/actions/food.go b/internal/actions/food.go
--- a/internal/actions/food.go
+++ b/internal/actions/food.go
@@ -97,10 +97,8 @@ func ConsumeFood(actor Actor, verb string, rest string) {
 		roomExclude = []int{actor.GetUserId()}
 	}
 
-	you, they := `eat`, `eats`
-	if itemSpec.Type == items.Drink {
-		you, they = `drink`, `drinks`
-	}
+	you := EatWord(matchItem)
+	they := you + `s`
 	// The last use (UseItem removes an item at one use or none) finishes it:
 	// "You drink the Herbal Tea.", not "some of" a one-use cup (#755).
 	yourPart, theirPart := `some of the`, `some`
@@ -170,3 +168,13 @@ func FindFood(char *characters.Character, name string) (matchItem items.Item, fr
 func EatTakes(it items.Item, now uint64) bool {
 	return it.GetSpec().Subtype == items.Edible && !it.IsSpoiledFood(now)
 }
+
+// EatWord is the verb eat and drink say for it: "drink" for the Drink type,
+// "eat" for anything else (they are one command, #375 phase 7). ConsumeFood's
+// lines and the touch deck's Eat and Drink buttons read it (plan 3b-2c).
+func EatWord(it items.Item) string {
+	if it.GetSpec().Type == items.Drink {
+		return `drink`
+	}
+	return `eat`
+}
diff --git a/internal/actions/remove_equip.go b/internal/actions/remove_equip.go
--- a/internal/actions/remove_equip.go
+++ b/internal/actions/remove_equip.go
@@ -60,8 +60,7 @@ func equipItem(actor Actor, itemName string, wear func(*characters.Character, it
 	// Equippable-first, unfiltered fallback: mirrors usercommands/equip.go
 	// so mob equips and gearup get the same preference.
 	matchItem, found := char.FindInBackpackWhere(itemName, func(it items.Item) bool {
-		spec := it.GetSpec()
-		return spec.Type == items.Weapon || spec.Subtype == items.Wearable
+		return it.GetSpec().IsEquippable()
 	})
 	if !found {
 		matchItem, found = char.FindInBackpack(itemName)
diff --git a/internal/items/itemspec.go b/internal/items/itemspec.go
--- a/internal/items/itemspec.go
+++ b/internal/items/itemspec.go
@@ -493,6 +493,20 @@ func (is ItemSpec) IsThrowable() bool {
 	return is.Subtype == Throwable
 }
 
+// IsEquippable reports whether equip takes this item: a weapon, or anything
+// of the Wearable subtype. The one statement of the test (plan 3b-2c);
+// equip, the actions' equip body and the touch deck's Items read it.
+func (is ItemSpec) IsEquippable() bool {
+	return is.Type == Weapon || is.Subtype == Wearable
+}
+
+// IsUsable reports whether use takes this item: its subtype is Usable. The
+// one statement of the test (plan 3b-2c); use and the touch deck's Items
+// read it.
+func (is ItemSpec) IsUsable() bool {
+	return is.Subtype == Usable
+}
+
 func FindItem(nameOrId string) int {
 	if itemId, err := strconv.Atoi(nameOrId); err == nil {
 		if itm := New(itemId); itm.ItemId != 0 {
diff --git a/internal/usercommands/equip.go b/internal/usercommands/equip.go
--- a/internal/usercommands/equip.go
+++ b/internal/usercommands/equip.go
@@ -92,8 +92,7 @@ func Equip(rest string, user *users.UserRecord, room *rooms.Room, flags events.E
 	// the unfiltered match so the fashionable-flavor rejection still fires
 	// when the only match truly isn't equipment.
 	matchItem, found := user.Character.FindInBackpackWhere(rest, func(it items.Item) bool {
-		spec := it.GetSpec()
-		return spec.Type == items.Weapon || spec.Subtype == items.Wearable
+		return it.GetSpec().IsEquippable()
 	})
 	if !found {
 		matchItem, found = user.Character.FindInBackpack(rest)
@@ -104,7 +103,7 @@ func Equip(rest string, user *users.UserRecord, room *rooms.Room, flags events.E
 	} else {
 
 		iSpec := matchItem.GetSpec()
-		if iSpec.Type != items.Weapon && iSpec.Subtype != items.Wearable {
+		if !iSpec.IsEquippable() {
 			user.SendText(messaging.CategoryRefusal,
 				fmt.Sprintf(`Your <ansi fg="item">%s</ansi> doesn't look very fashionable.`, matchItem.DisplayName()),
 			)
@@ -166,7 +165,7 @@ func Equip(rest string, user *users.UserRecord, room *rooms.Room, flags events.E
 					fmt.Sprintf(`<ansi fg="username">%s</ansi> equips their <ansi fg="item">%s</ansi>.`, user.Character.Name, result.Item.DisplayName()),
 					nil, user.UserId,
 				)
-			} else if result.Item.GetSpec().Subtype == items.Wearable {
+			} else if equipWears(result.Item.GetSpec()) {
 				// A light says it is lit as it goes on (#260); the light
 				// notice that may follow speaks of the room, not the item.
 				lightNote := ``
@@ -239,3 +238,11 @@ func Equip(rest string, user *users.UserRecord, room *rooms.Room, flags events.E
 
 	return true, nil
 }
+
+// equipWears reports whether equip says "wear" for an item it takes with no
+// arm named: the Wearable subtype; anything else it takes is wielded. The
+// one statement of the word: equip's own line and the touch deck's Items
+// label (Wear or Wield, plan 3b-2c) read it.
+func equipWears(spec items.ItemSpec) bool {
+	return spec.Subtype == items.Wearable
+}
diff --git a/internal/usercommands/read.go b/internal/usercommands/read.go
--- a/internal/usercommands/read.go
+++ b/internal/usercommands/read.go
@@ -28,19 +28,7 @@ func Read(rest string, user *users.UserRecord, room *rooms.Room, flags events.Ev
 	// Search for an exact match first
 	if readItem, found := user.Character.FindInBackpack(rest); found {
 		iSpec := readItem.GetSpec()
-		// Readable items (books/scrolls) carry their text in the blob.
-		desc := ""
-		if iSpec.Type == items.Readable {
-			desc = string(readItem.GetBlob())
-		}
-		// Fall back to the item's description for anything else. Quest
-		// notices/letters/signs are frequently authored as `object`/`holdable`
-		// yet the game explicitly tells players to "read the notice on the
-		// post" — restricting `read` to the Readable type dead-ends that beat.
-		// Any held item that carries text can be read.
-		if len(desc) == 0 {
-			desc = iSpec.Description
-		}
+		desc := readText(readItem)
 		if len(desc) > 0 {
 			// What items_read achievements count. Only true readables: a
 			// notice authored as an object is read too, but is not a page.
@@ -90,3 +78,19 @@ func Read(rest string, user *users.UserRecord, room *rooms.Room, flags events.Ev
 
 	return true, nil
 }
+
+// readText is what read shows of it, a carried item: a Readable item's
+// (books, scrolls) blob, else its description. Quest notices, letters and
+// signs are often authored as `object`/`holdable` yet the game tells players
+// to "read the notice on the post"; restricting read to the Readable type
+// dead-ends that beat, so any held item that carries text can be read. ""
+// is "There is nothing written on it." Read and the touch deck's Items
+// (plan 3b-2c) read it.
+func readText(it items.Item) string {
+	if it.GetSpec().Type == items.Readable {
+		if blob := string(it.GetBlob()); blob != `` {
+			return blob
+		}
+	}
+	return it.GetSpec().Description
+}
diff --git a/internal/usercommands/salvage.go b/internal/usercommands/salvage.go
--- a/internal/usercommands/salvage.go
+++ b/internal/usercommands/salvage.go
@@ -73,23 +73,10 @@ func Salvage(rest string, user *users.UserRecord, room *rooms.Room, flags events
 	itm = boughtCopyFirst(rest, itm, user.Character.FindInBackpackToLetGo, user.Character.FindInPotionsToLetGo)
 
 	spec := itm.GetSpec()
-
-	// Spoiled/declining potions can be salvaged for binding paste
-	isSpoiledPotion := false
-	// AgingAt, not PotionAging: salvaging takes the potion out of any
-	// bandolier, and a preserved one rots as it leaves (#794).
-	if spec.Type == items.Potion {
-		aging := itm.AgingAt(util.GetRoundCount())
-		if aging.Ages && (aging.Phase == items.PhaseSpoiled || aging.Phase == items.PhaseDeclining) {
-			isSpoiledPotion = true
-		}
-	}
-
-	// Determine salvage source: recipe reverse-lookup or tagged returns
+	isSpoiledPotion := salvageSpoiledPotion(itm)
 	recipe := crafting.GetRecipeByOutputItemId(spec.ItemId)
-	hasSalvageReturns := len(spec.SalvageReturns) > 0
 
-	if recipe == nil && !hasSalvageReturns && !isSpoiledPotion {
+	if !salvageYields(itm) {
 		user.SendText(messaging.CategoryRefusal, `<ansi fg="red">You can't find anything useful to salvage from that.</ansi>`)
 		return true, nil
 	}
@@ -239,6 +226,27 @@ func boughtCopyFirst(name string, found items.Item, finders ...func(string) (ite
 	return found
 }
 
+// salvageSpoiledPotion reports whether itm is a potion salvage scrapes for
+// binding paste: spoiled or declining. AgingAt, not PotionAging: salvaging
+// takes the potion out of any bandolier, and a preserved one rots as it
+// leaves (#794).
+func salvageSpoiledPotion(itm items.Item) bool {
+	if itm.GetSpec().Type != items.Potion {
+		return false
+	}
+	aging := itm.AgingAt(util.GetRoundCount())
+	return aging.Ages && (aging.Phase == items.PhaseSpoiled || aging.Phase == items.PhaseDeclining)
+}
+
+// salvageYields reports whether salvage finds anything useful in itm: a
+// recipe makes it (reverse lookup), it carries salvage returns, or it is a
+// potion gone bad (salvageSpoiledPotion). Salvage refuses anything else; the
+// touch deck's Items offers Salvage only where it would not (plan 3b-2c).
+func salvageYields(itm items.Item) bool {
+	spec := itm.GetSpec()
+	return crafting.GetRecipeByOutputItemId(spec.ItemId) != nil || len(spec.SalvageReturns) > 0 || salvageSpoiledPotion(itm)
+}
+
 // salvageableSource reports whether where, the place Character.FindItem says
 // an item is in, is one salvage takes from: the backpack or the bandolier. A
 // worn or wielded item must be removed first. The component bag is left out:
diff --git a/internal/usercommands/touch_attack.go b/internal/usercommands/touch_attack.go
--- a/internal/usercommands/touch_attack.go
+++ b/internal/usercommands/touch_attack.go
@@ -338,7 +338,7 @@ func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
 	case r == nil:
 	case r.kind == tkThrowable:
 		it.Line, it.Opens, it.Sub = ``, true, m.Verb
-		it.Dim = dim || !s.throwCanLand()
+		it.Dim = !s.throwLit()
 	case s.combat:
 		// Only a named move's default names anyone (dfCombatTargetNamed); a
 		// melee move's (dfGameAims) is bare, so it builds no list.
@@ -356,6 +356,15 @@ func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
 	return it
 }
 
+// throwLit reports whether a Throw button is lit (owner ruling 2026-12-09):
+// the shared special-move timer is ready (actions.SpecialMoveReady, throw's
+// own cooldown check) and a throw can land here (throwCanLand). That a
+// throwable is carried is the caller's: Attack's Throw lists them, Items'
+// Throw stands on one. The one statement both Throws read (plan 3b-2c).
+func (s *interactScan) throwLit() bool {
+	return actions.SpecialMoveReady(s.user.Character) && s.throwCanLand()
+}
+
 // throwCanLand reports whether the player knows of someone here a throw would
 // hit (owner ruling 2026-12-09: lit only with "a valid target to chuck it
 // at"), so a lit Throw never gives away a creature the player does not
diff --git a/internal/usercommands/touch_recover.go b/internal/usercommands/touch_recover.go
--- a/internal/usercommands/touch_recover.go
+++ b/internal/usercommands/touch_recover.go
@@ -3,8 +3,9 @@ package usercommands
 import (
 	"slices"
 
+	"github.com/GoMudEngine/GoMud/internal/actions"
 	"github.com/GoMudEngine/GoMud/internal/buttons"
-	"github.com/GoMudEngine/GoMud/internal/items"
+	"github.com/GoMudEngine/GoMud/internal/messaging"
 )
 
 // More > Recover (spec 3b section 2, plan 3b-1b): the posture row for the
@@ -58,10 +59,8 @@ func eatLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
 	}
 	lf := buttons.LevelFace{Stay: true}
 	for _, p := range pilesOf(s, ruleFood) {
-		verb, action := `eat`, `Eat `
-		if p.st.Item.GetSpec().Type == items.Drink {
-			verb, action = `drink`, `Drink `
-		}
+		verb := actions.EatWord(p.st.Item)
+		action := messaging.CapitalizeStart(verb) + ` `
 		it := s.pileItem(p, func(label string) string { return action + label })
 		it.Line = verb + ` ` + p.ref()
 		lf.Items = append(lf.Items, it)
diff --git a/internal/usercommands/use.go b/internal/usercommands/use.go
--- a/internal/usercommands/use.go
+++ b/internal/usercommands/use.go
@@ -76,7 +76,7 @@ func Use(rest string, user *users.UserRecord, room *rooms.Room, flags events.Eve
 
 		itemSpec := matchItem.GetSpec()
 
-		if itemSpec.Subtype != items.Usable {
+		if !itemSpec.IsUsable() {
 			user.SendText(messaging.CategoryRefusal,
 				fmt.Sprintf(`You can't use <ansi fg="itemname">%s</ansi>.`, matchItem.DisplayName()))
 			return true, nil
```

- [ ] **Step 2: Run** `go build ./... && go test ./internal/items/... ./internal/actions/... ./internal/usercommands/... -count=1`. Expected: all pass, and the recorded deck (`TestTouchDeck_Golden`) is unchanged.
- [ ] **Step 3: Commit** `refactor(items): the commands' item rules as functions the deck can call (#779)`

## Task 2: the role is renamed

`RoleTarget` (`target`) becomes `RoleItems` (`items`), in the same cells. The name never reaches the client (F3).

- [ ] **Step 1: Apply**

```diff
diff --git a/internal/buttons/layout.go b/internal/buttons/layout.go
--- a/internal/buttons/layout.go
+++ b/internal/buttons/layout.go
@@ -74,9 +74,12 @@ var cellKinds = map[string]string{
 	CellHint:   `hint`,
 }
 
-// The five fixed buttons (roadmap open question 1; R16).
+// The five fixed buttons (roadmap open question 1; R16). RoleItems is the
+// cell spec 3 kept blank as Target; plan 3b-2c gives it to Items in the same
+// cell (spec 3b section 3.1). A role's name never reaches the client: its
+// button's id is opaque (RoleId).
 const (
-	RoleTarget   = `target`
+	RoleItems    = `items`
 	RoleInteract = `interact`
 	RoleAttack   = `attack`
 	RoleCast     = `cast`
@@ -84,7 +87,7 @@ const (
 )
 
 // Roles are the five fixed buttons in deck order.
-var Roles = []string{RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore}
+var Roles = []string{RoleItems, RoleInteract, RoleAttack, RoleCast, RoleMore}
 
 // More's top-level items (spec 3 section 7.5, spec 3b section 2, plan 3b-1a
 // amendment M2), each the Key (and for one that opens, the Sub) of its item
@@ -170,14 +173,14 @@ func GridOf(d connections.DeckReport) Grid {
 type place struct{ row, col int }
 
 // uprightPlaces is section 5's upright phone, also the first six columns of
-// a wide deck: row 1 Up, North, Down, other exits, Target, Interact; row 2
+// a wide deck: row 1 Up, North, Down, other exits, Items, Interact; row 2
 // West, South, East, Attack, Cast, More. In a fight (plan 3c K1, the
 // approved mockup) Flee takes Up's place, the moves North, Down, West and
 // South, the contextual slots other exits then East; the acting and stand
 // cells are other exits' place (K11, plan 3e M9); the asleep Hint cell is
 // Interact's (plan 3b-1a M1).
 var uprightPlaces = map[string]place{
-	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleTarget: {0, 4}, RoleInteract: {0, 5},
+	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleItems: {0, 4}, RoleInteract: {0, 5},
 	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2}, RoleAttack: {1, 3}, RoleCast: {1, 4}, RoleMore: {1, 5},
 	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
 	CellContext1: {0, 3}, CellContext2: {1, 2},
@@ -185,7 +188,7 @@ var uprightPlaces = map[string]place{
 }
 
 // sidewaysPlaces is section 5's sideways phone (R19): rows 1 and 2 the T,
-// row 3 other exits, Target, Interact; row 4 Attack, Cast, More; row 5 two
+// row 3 other exits, Items, Interact; row 4 Attack, Cast, More; row 5 two
 // shortcut cells and the client's Menu. In a fight (K1) Flee takes Up's
 // place, the moves North, Down, West and South, the contextual slots East,
 // then other exits, then row 5's first cell; the acting and stand cells are
@@ -194,7 +197,7 @@ var uprightPlaces = map[string]place{
 var sidewaysPlaces = map[string]place{
 	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2},
 	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2},
-	CellOtherExits: {2, 0}, RoleTarget: {2, 1}, RoleInteract: {2, 2},
+	CellOtherExits: {2, 0}, RoleItems: {2, 1}, RoleInteract: {2, 2},
 	RoleAttack: {3, 0}, RoleCast: {3, 1}, RoleMore: {3, 2},
 	CellShortcut1: {4, 0}, CellShortcut2: {4, 1},
 	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
@@ -254,7 +257,7 @@ func cellShown(state, cell string) bool {
 		// Asleep, Interact's cell is empty: typed play shows a sleeper
 		// nothing of the room, so neither does the deck (owner ruling R22).
 		return state == StateFree || state == StateCombat
-	case RoleTarget, RoleAttack, RoleCast, RoleMore:
+	case RoleItems, RoleAttack, RoleCast, RoleMore:
 		return state == StateFree || state == StateAsleep || state == StateCombat
 	case CellShortcut1:
 		return state == StateFree || state == StateAsleep
diff --git a/internal/buttons/layout_test.go b/internal/buttons/layout_test.go
--- a/internal/buttons/layout_test.go
+++ b/internal/buttons/layout_test.go
@@ -31,10 +31,10 @@ func TestCellIndex_PlacesTheNamedCells(t *testing.T) {
 		deck connections.DeckReport
 		want map[string]int
 	}{
-		{upright, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellOtherExits: 3, RoleTarget: 4, RoleInteract: 5,
+		{upright, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellOtherExits: 3, RoleItems: 4, RoleInteract: 5,
 			CellWest: 6, CellSouth: 7, CellEast: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11}},
 		{sideways, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellWest: 3, CellSouth: 4, CellEast: 5,
-			CellOtherExits: 6, RoleTarget: 7, RoleInteract: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11,
+			CellOtherExits: 6, RoleItems: 7, RoleInteract: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11,
 			CellShortcut1: 12, CellShortcut2: 13}},
 		{connections.DeckReport{Reported: true, Rows: 2, Cols: 10, Reserved: []int{}, Touch: true},
 			map[string]int{CellUp: 0, RoleInteract: 5, CellWest: 10, RoleMore: 15}},
diff --git a/internal/buttons/provider_test.go b/internal/buttons/provider_test.go
--- a/internal/buttons/provider_test.go
+++ b/internal/buttons/provider_test.go
@@ -35,7 +35,7 @@ func TestRegisterForTest_RestoresWhatWasThere(t *testing.T) {
 }
 
 func TestFuncProvider_NilFunctionsDoNothing(t *testing.T) {
-	var p Provider = FuncProvider{SlotName: RoleTarget}
+	var p Provider = FuncProvider{SlotName: RoleItems}
 	_, ok := p.Face(nil)
 	require.False(t, ok)
 	_, ok = p.Line(nil, false)
diff --git a/modules/gmcp/gmcp.Buttons_test.go b/modules/gmcp/gmcp.Buttons_test.go
--- a/modules/gmcp/gmcp.Buttons_test.go
+++ b/modules/gmcp/gmcp.Buttons_test.go
@@ -132,12 +132,12 @@ func TestButtonsWatch_SendsOnceThenOnlyOnChange(t *testing.T) {
 	require.NotEmpty(t, top.Top, "the movement cells (decision A1)")
 	watchRounds(10)
 	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
-	// Interact is registered at init (plan 3a-2), so a new face is shown
-	// with Target, which no provider fills yet.
-	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleTarget,
-		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Target", Opens: true}, true }}))
+	// A new face in the Items cell (plan 3b-2c) is a change: a test
+	// provider takes the cell over with a label of its own.
+	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleItems,
+		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Things", Opens: true}, true }}))
 	watchRounds(1)
-	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "Target appearing is a change")
+	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "a new face in the Items cell is a change")
 }
 
 // Section 6: only a web client connection that reported a showing deck of a
```

- [ ] **Step 2: Run** `go build ./... && go test ./internal/buttons/... ./modules/gmcp/... -count=1`. Expected: pass.
- [ ] **Step 3: Commit** `refactor(touch): the Target role is Items (#779)`

## Task 3: the list and where each action looks

Three rows join `itemReach`, so the one loop in `eachCandidate` lists them: `tkWorn` (the worn slots; Remove's reach), `tkHeld` (bandolier, bag, pack; the carried list, and with `tkWorn` Look at's reach) and `tkTakeOut` (bandolier, bag). An `itemPlace` learns the `source` word `FindItem` gives, the `from` word `get` takes out by, and `find`, the character's own finder for the place.

`heldPiles` is the list: worn items one each, then `pilesOf(ruleHeld)`, each pile with the places and UUIDs of its copies. `heldAt` finds a pile again from a path step (its key, else the pile now holding its first copy, F20). The press checks are named functions (F22): `heldIn`, `looksAt`, `salvagesPile`, `throwsPile`.

The reach test gains the three rows, a line that may depend on its place (Take out), and `reachFound`. `declaredRules` gains `ruleWorn` and `ruleHeld`.

- [ ] **Step 1: Apply**

```diff
diff --git a/internal/usercommands/touch_items.go b/internal/usercommands/touch_items.go
--- a/internal/usercommands/touch_items.go
+++ b/internal/usercommands/touch_items.go
@@ -72,8 +72,10 @@ func (p carriedPile) holds() func(*buttons.Context) bool {
 // items.Stacks with the player's spoiled test, the one stacking rule
 // inventory and the panel use, or for storage's slots (tkStored) one pile a
 // slot with the slot's count. Only a level's items call it (Sell and Appraise
-// on ruleDealable; Offer, Give, Plant on ruleBackpack; Put in, Take out): the top build
-// counts its rules through the iterator and stacks nothing (the cost rule).
+// on ruleDealable; Offer, Give, Plant on ruleBackpack; Put in, Take out;
+// Items' carried list on ruleHeld, heldPiles): the top build counts its
+// rules through the iterator and stacks nothing (the cost rule). A stack's
+// Members index s.selectFor(r).list.
 func pilesOf(s *interactScan, r *targetRule) []carriedPile {
 	cands := s.selectFor(r).list
 	var out []carriedPile
diff --git a/internal/usercommands/touch_reach_test.go b/internal/usercommands/touch_reach_test.go
--- a/internal/usercommands/touch_reach_test.go
+++ b/internal/usercommands/touch_reach_test.go
@@ -7,6 +7,7 @@ import (
 
 	"github.com/GoMudEngine/GoMud/internal/characters"
 	"github.com/GoMudEngine/GoMud/internal/items"
+	"github.com/GoMudEngine/GoMud/internal/refusal"
 	"github.com/GoMudEngine/GoMud/internal/rooms"
 	"github.com/GoMudEngine/GoMud/internal/skills"
 	"github.com/GoMudEngine/GoMud/internal/state/activity"
@@ -67,27 +68,53 @@ func reachScene(t *testing.T) (user *users.UserRecord, room *rooms.Room, hold fu
 }
 
 // reachCommands are the commands behind each kind's list, as its buttons
-// send them, and what they act on. more names a place the command also
-// reaches that its list leaves out on purpose.
+// send them, and what they act on. line is the command's line for an item
+// in place p, "" when no line of the command names that place (Take out's
+// get names its place); more names a place the command also reaches that
+// its list leaves out on purpose.
 var reachCommands = map[targetKind][]struct {
-	line func(ref string) string
+	line func(ref string, p itemPlace) string
 	item int
 	more string
 }{
 	tkCarried: {
-		{line: func(ref string) string { return `give ` + ref + ` #100` }, item: testRationId},
-		{line: func(ref string) string { return `plant ` + ref + ` #100` }, item: testRationId},
-		{line: func(ref string) string { return `offer ` + ref }, item: testRationId},
+		{line: func(ref string, _ itemPlace) string { return `give ` + ref + ` #100` }, item: testRationId},
+		{line: func(ref string, _ itemPlace) string { return `plant ` + ref + ` #100` }, item: testRationId},
+		{line: func(ref string, _ itemPlace) string { return `offer ` + ref }, item: testRationId},
 	},
 	tkDealable: {
-		{line: func(ref string) string { return `sell ` + ref }, item: testRationId},
+		{line: func(ref string, _ itemPlace) string { return `sell ` + ref }, item: testRationId},
 		// A worn thing can be appraised by typing. The list keeps to what
 		// Sell shows beside it.
-		{line: func(ref string) string { return `appraise ` + ref }, item: testRationId, more: placeWorn},
+		{line: func(ref string, _ itemPlace) string { return `appraise ` + ref }, item: testRationId, more: placeWorn},
 	},
-	tkStorable: {{line: func(ref string) string { return `storage add ` + ref }, item: testRationId}},
-	tkFood:     {{line: func(ref string) string { return `eat ` + ref }, item: testRationId}},
-	tkPotion:   {{line: func(ref string) string { return `quaff ` + ref }, item: testTonicId}},
+	tkStorable: {{line: func(ref string, _ itemPlace) string { return `storage add ` + ref }, item: testRationId}},
+	tkFood:     {{line: func(ref string, _ itemPlace) string { return `eat ` + ref }, item: testRationId}},
+	tkPotion:   {{line: func(ref string, _ itemPlace) string { return `quaff ` + ref }, item: testTonicId}},
+	// Items (plan 3b-2c), whose actions read these rows (touch_held.go's
+	// heldActions): Look at reads the carried row and the worn row together
+	// (look reaches the worn slots too, the worn row's own list), Remove the
+	// worn row, Take out its own. What each item offers is
+	// TestItems_ActionsByPlace's.
+	tkHeld: {{line: func(ref string, _ itemPlace) string { return `look ` + ref }, item: testRationId, more: placeWorn}},
+	tkWorn: {{line: func(ref string, _ itemPlace) string { return `remove ` + ref }, item: testRationId}},
+	tkTakeOut: {{line: func(ref string, p itemPlace) string {
+		if p.from == `` {
+			return ``
+		}
+		return `get ` + ref + ` from ` + p.from
+	}, item: testRationId}},
+}
+
+// reachFound reports whether told, a command's answer, found its item:
+// none of the not-found refusals (carrying, wearing, having, here).
+func reachFound(told string) bool {
+	for _, miss := range []string{"You aren't carrying", "You don't have", "You aren't wearing", refusal.NotHereThingLine} {
+		if strings.Contains(told, miss) {
+			return false
+		}
+	}
+	return true
 }
 
 // TestItemReach_IsWhatEachCommandReaches: each list's statement (itemReach)
@@ -106,8 +133,12 @@ func TestItemReach_IsWhatEachCommandReaches(t *testing.T) {
 				it := items.New(cmd.item)
 				hold(p.place.name, it)
 				_, ref := pileOf(user, it)
-				line := cmd.line(ref)
+				line := cmd.line(ref, p.place)
 				stated := slices.ContainsFunc(itemReach[kind], func(r itemPlace) bool { return r.name == p.place.name })
+				if line == `` {
+					require.False(t, stated, "kind %d states %s, which no line of its command names", kind, p.place.name)
+					continue
+				}
 
 				list := newInteractScan(interactCtx(user, room)).selectFor(&targetRule{name: `t-reach`, kind: kind}).list
 				if stated {
@@ -119,7 +150,7 @@ func TestItemReach_IsWhatEachCommandReaches(t *testing.T) {
 
 				told := strings.Join(runLine(t, user, line), "\n")
 				require.NotEmpty(t, told, "premise: %s answers", line)
-				found := !strings.Contains(told, "You aren't carrying") && !strings.Contains(told, "You don't have")
+				found := reachFound(told)
 				require.Equal(t, stated || cmd.more == p.place.name, found, "%s with the item %s answered %q", line, p.place.name, told)
 			}
 		}
diff --git a/internal/usercommands/touch_targets.go b/internal/usercommands/touch_targets.go
--- a/internal/usercommands/touch_targets.go
+++ b/internal/usercommands/touch_targets.go
@@ -82,6 +82,9 @@ const (
 	tkStored                             // storage's slots, each named by its stored item's handle "@<uuid>", key that UUID, count the slot's (touch 3b-0a Task 8)
 	tkFood                               // what eat and drink take (actions.FindFood, actions.EatTakes): the backpack, then the bandolier, each with its place (plan 3b-1b)
 	tkPotion                             // what quaff takes (actions.FindPotion, actions.QuaffTakes): the bandolier, then the backpack, each with its place (plan 3b-1b)
+	tkHeld                               // Items' carried list (plan 3b-2c): the bandolier, the component bag, the backpack (itemReach), stacked across them as pilesOf stacks; also where look reaches a carried thing
+	tkWorn                               // Items' worn list and Remove's reach (plan 3b-2c): every worn item, one button each
+	tkTakeOut                            // Take out's reach (plan 3b-2c): the places get takes an item out of by name ("get <ref> from bandolier"), each place's itemPlace.from
 )
 
 // The places an item list's aria names (pileItem).
@@ -94,18 +97,30 @@ const (
 )
 
 // itemPlace is one place a character holds items: its name, as an aria says
-// it, and what is there.
+// it, and what is there. Items (plan 3b-2c) reads the rest: source is what
+// Character.FindItem says of an item there (salvageableSource reads it), ""
+// for the worn slots, which it names slot by slot; from is the word get
+// takes the item out of it by (get.go), "" where get takes nothing out;
+// find is the character's own finder for the place, which reads an item
+// handle or a pile ref as the commands that act there do.
 type itemPlace struct {
-	name string
-	held func(c *characters.Character) []items.Item
+	name   string
+	held   func(c *characters.Character) []items.Item
+	source string
+	from   string
+	find   func(c *characters.Character, ref string) (items.Item, bool)
 }
 
 // The places a character holds items (spec 3b section 3.2).
 var (
-	inPack      = itemPlace{placePack, func(c *characters.Character) []items.Item { return c.Items }}
-	inBandolier = itemPlace{placeBandolier, func(c *characters.Character) []items.Item { return c.PotionItems }}
-	inBag       = itemPlace{placeBag, func(c *characters.Character) []items.Item { return c.GetComponentBagContents() }}
-	onBody      = itemPlace{placeWorn, func(c *characters.Character) []items.Item { return c.GetAllWornItems() }}
+	inPack = itemPlace{name: placePack, held: func(c *characters.Character) []items.Item { return c.Items },
+		source: characters.InBackpack, find: (*characters.Character).FindInBackpack}
+	inBandolier = itemPlace{name: placeBandolier, held: func(c *characters.Character) []items.Item { return c.PotionItems },
+		source: characters.InBandolier, from: `bandolier`, find: (*characters.Character).FindInPotions}
+	inBag = itemPlace{name: placeBag, held: func(c *characters.Character) []items.Item { return c.GetComponentBagContents() },
+		source: characters.InComponentBag, from: `bag`, find: (*characters.Character).FindInComponents}
+	onBody = itemPlace{name: placeWorn, held: func(c *characters.Character) []items.Item { return c.GetAllWornItems() },
+		find: (*characters.Character).FindOnBody}
 )
 
 // itemReach is the one statement of where each item list looks (spec 3b
@@ -126,6 +141,15 @@ var itemReach = map[targetKind][]itemPlace{
 	tkStorable:     {inPack, inBag},
 	tkFood:         {inPack, inBandolier},
 	tkPotion:       {inBandolier, inPack},
+	// Items (plan 3b-2c), in the order spec 3b section 3.1 shows the places:
+	// the worn items, then the carried ones, a stack in several of them one
+	// button where its first copies are (owner 2026-12-21, "One button").
+	// Each of Items' actions reads its reach from a row here
+	// (touch_held.go's heldActions): Remove the worn row, Take out its own,
+	// Look at the worn and the carried rows together.
+	tkWorn:    {onBody},
+	tkHeld:    {inBandolier, inBag, inPack},
+	tkTakeOut: {inBandolier, inBag},
 }
 
 // candKey is one candidate scan: a build scans each once.
@@ -278,6 +302,14 @@ var (
 	ruleStored   = &targetRule{name: `stored`, kind: tkStored}
 )
 
+// ruleWorn and ruleHeld are Items' list (plan 3b-2c): what is worn
+// (tkWorn), then what is carried (tkHeld). Its buttons are built by
+// touch_held.go through heldPiles.
+var (
+	ruleWorn = &targetRule{name: `worn`, kind: tkWorn}
+	ruleHeld = &targetRule{name: `held`, kind: tkHeld}
+)
+
 // ruleFood and rulePotion are Recover's Eat or drink and Quaff (plan 3b-1b).
 var (
 	ruleFood   = &targetRule{name: `food`, kind: tkFood}
@@ -975,7 +1007,7 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 				return
 			}
 		}
-	case tkCarried, tkDealable, tkIdentifiable, tkStorable, tkFood, tkPotion:
+	case tkCarried, tkDealable, tkIdentifiable, tkStorable, tkFood, tkPotion, tkHeld, tkWorn, tkTakeOut:
 		// What the player holds, in the places the kind's commands look
 		// (itemReach), of what they take (takesHeld). An item with no spec is
 		// skipped: it has no name to show. The commands' own finders cannot
@@ -1074,6 +1106,10 @@ func heldCheck(kind targetKind) holdsCheck {
 		return holdsFood
 	case tkPotion:
 		return holdsPotion
+	case tkHeld, tkWorn, tkTakeOut:
+		// Items binds each button to the finders of the places its action
+		// reaches (heldIn and the commands' own checks, touch_held.go).
+		return holdsNone
 	}
 	return holdsCarries
 }
@@ -1457,6 +1493,149 @@ func findsItem(ref string) func(*buttons.Context) bool {
 	}
 }
 
+// heldIn is an Items action's press check (B31, plan 3b-2c) for an action
+// whose command looks in places (its reach, itemReach): one place's own
+// finder (itemPlace.find, the one the command reads there) still finds ref,
+// a worn item's handle or a pile ref. A copy in a place the action does not
+// reach does not keep it lit.
+func heldIn(places []itemPlace, ref string) func(*buttons.Context) bool {
+	return func(ctx *buttons.Context) bool {
+		for _, p := range places {
+			if _, ok := p.find(ctx.User.Character, ref); ok {
+				return true
+			}
+		}
+		return false
+	}
+}
+
+// looksAt is Items' Look at press check: look's own finder
+// (Character.FindItem, which reads a handle in the component bag too) still
+// finds ref.
+func looksAt(ref string) func(*buttons.Context) bool {
+	return func(ctx *buttons.Context) bool {
+		_, _, ok := ctx.User.Character.FindItem(ref)
+		return ok
+	}
+}
+
+// salvagesPile is Items' Salvage press check: salvage's own finder
+// (Character.FindItem) still finds ref in a place salvage takes from
+// (salvageableSource).
+func salvagesPile(ref string) func(*buttons.Context) bool {
+	return func(ctx *buttons.Context) bool {
+		_, source, ok := ctx.User.Character.FindItem(ref)
+		return ok && salvageableSource(source)
+	}
+}
+
+// throwsPile is Items' Throw press check: throw's own finder
+// (findThrowItem: the backpack, then the bandolier) still finds a throwable
+// copy of ref.
+func throwsPile(ref string) func(*buttons.Context) bool {
+	return func(ctx *buttons.Context) bool {
+		it, _, ok := findThrowItem(ctx.User.Character, ref)
+		return ok && it.GetSpec().IsThrowable()
+	}
+}
+
+// heldPile is one button of Items' list (plan 3b-2c): a worn item, one
+// button each, or a stack of carried items, the copies in every carried
+// place together (pilesOf; owner 2026-12-21, "One button"). in is the
+// places holding its copies, in itemReach's order; ids its copies' UUIDs.
+type heldPile struct {
+	carriedPile
+	in  []itemPlace
+	ids []string
+}
+
+// worn reports whether h is a worn item.
+func (h heldPile) worn() bool { return h.first.place == placeWorn }
+
+// sitsIn reports whether a copy of h is in one of places.
+func (h heldPile) sitsIn(places []itemPlace) bool {
+	return slices.ContainsFunc(h.in, func(p itemPlace) bool {
+		return slices.ContainsFunc(places, func(q itemPlace) bool { return q.name == p.name })
+	})
+}
+
+// ref is what the pile's lines name: a worn item's handle (remove and look
+// read it, FindOnBody and FindItem), else the pile ref (carriedPile.ref).
+func (h heldPile) ref() string {
+	if h.worn() {
+		return items.ItemHandleSigil + h.carriedPile.key
+	}
+	return h.carriedPile.ref()
+}
+
+// step is the path step of h's actions level: a worn item's UUID, else the
+// stack key and its first copy's UUID, so the level still finds the copy a
+// press acted on once its stack key changed (a use spent, heldAt).
+func (h heldPile) step() string {
+	if h.worn() {
+		return h.carriedPile.key
+	}
+	return h.carriedPile.key + `,` + h.ids[0]
+}
+
+// heldAt is the pile step names in piles: the one with its key, else the
+// one now holding the copy it named (a two-use potion quaffed once has a
+// new stack key, and the level stays on it).
+func heldAt(piles []heldPile, step string) (heldPile, bool) {
+	key, id, _ := strings.Cut(step, `,`)
+	if i := slices.IndexFunc(piles, func(h heldPile) bool { return h.carriedPile.key == key }); i >= 0 {
+		return piles[i], true
+	}
+	if id == `` {
+		return heldPile{}, false
+	}
+	i := slices.IndexFunc(piles, func(h heldPile) bool { return slices.Contains(h.ids, id) })
+	if i < 0 {
+		return heldPile{}, false
+	}
+	return piles[i], true
+}
+
+// heldPiles is Items' list: the worn items, one each (spec 3b decisions:
+// worn twins never stack; the level numbers them), then the carried stacks
+// as pilesOf stacks ruleHeld, each where its first copies are, in
+// itemReach[tkHeld]'s order. A worn item with no UUID is left out (no
+// handle names it). Only Items' level calls it, never a face (guard 9).
+func heldPiles(s *interactScan) []heldPile {
+	var out []heldPile
+	for _, c := range s.selectFor(ruleWorn).list {
+		if c.item.UUID.IsNil() {
+			continue
+		}
+		id := c.item.UUID.String()
+		out = append(out, heldPile{carriedPile: carriedPile{st: items.Stack{Item: *c.item, Count: 1, Members: []int{0}},
+			key: id, first: c}, in: []itemPlace{onBody}, ids: []string{id}})
+	}
+	cands := s.selectFor(ruleHeld).list
+	for _, p := range pilesOf(s, ruleHeld) {
+		h := heldPile{carriedPile: p}
+		for _, m := range p.st.Members {
+			h.ids = append(h.ids, cands[m].item.UUID.String())
+		}
+		for _, place := range itemReach[tkHeld] {
+			if slices.ContainsFunc(p.st.Members, func(m int) bool { return cands[m].place == place.name }) {
+				h.in = append(h.in, place)
+			}
+		}
+		out = append(out, h)
+	}
+	return out
+}
+
+// throwsHeld reports whether throw reaches a copy of h: one of its copies is
+// one of actions.CarriedThrowables, the one statement of what throw can
+// throw and where it looks (Items' Throw, plan 3b-2c).
+func (s *interactScan) throwsHeld(h heldPile) bool {
+	return slices.ContainsFunc(actions.CarriedThrowables(s.user.Character), func(t items.Item) bool {
+		return slices.Contains(h.ids, t.UUID.String())
+	})
+}
+
 // inContainer is the press-time check for a container's content (B31): the
 // container is still here, unlocked, and still holds the item ref names.
 func inContainer(name, ref string) func(*buttons.Context) bool {
diff --git a/internal/usercommands/touch_targets_test.go b/internal/usercommands/touch_targets_test.go
--- a/internal/usercommands/touch_targets_test.go
+++ b/internal/usercommands/touch_targets_test.go
@@ -316,6 +316,8 @@ func declaredRules() []*targetRule {
 		ruleRecipient, ruleMark, ruleShadow, ruleDisenchant,
 		// More > People (plan 3b-1c-2).
 		ruleFollow, ruleInvite,
+		// Items' list (plan 3b-2c).
+		ruleWorn, ruleHeld,
 		// Attack, Taunt's level and the moves (Task 5).
 		ruleAttack, ruleSwitch, ruleTaunt,
 		// The enchant slot pick (Task 9), for two recipes.
```

- [ ] **Step 2: Run** `go test ./internal/usercommands/ -run 'TestItemReach|TestInteract_|TestTargets' -count=1` and `go vet ./internal/usercommands/`. Expected: pass. Nothing calls `heldPiles` until Task 4; if vet or lint names it unused, do Tasks 3 and 4 as one commit.
- [ ] **Step 3: Commit** `feat(touch): one list of everything worn and carried (#779)`

## Task 4: the provider, its guards and the recorded deck

One commit at the end of this task: the provider turns the one-home guard, the stale-press guard, the coverage guard and the recorded deck red until all of its steps are in.

`heldActions` is the actions in menu order. A row shows when a copy sits where its command looks (`reach`, read from `itemReach`) and the command takes the item (`takes`, Task 1's functions). `letGo` rows leave quest gear; `awake` rows (Throw) leave a sleeper; a fight drops what `fightAllows` refuses. A line is `<verb> <ref>` unless the row writes its own (Take out, Store). The press check is the command's own finder: `heldIn` over the row's reach, or the named check the row gives. No list button is marked `Group`.

- [ ] **Step 1: Write the tests** (`internal/usercommands/touch_held_test.go`, new)

```go
package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3b-2c: the Items button (spec 3b sections 3.1 to 3.3).

// The test items Items' actions need besides the ration (food), the tonic
// (a potion) and the Iron Sword (testSellItemId, a weapon), each registered
// so Item.IsValid lists it.
const (
	heldFlaskId    = 90060 // a throwable
	heldBracerId   = 90061 // wearable
	heldLetterId   = 90062 // the Readable type
	heldWhetId     = 90063 // usable
	heldScrapId    = 90064 // salvage returns
	heldAleId      = 90065 // the Drink type, eaten as a drink
	heldDraughtId  = 90066 // a potion of two uses
	heldSalvageTag = `scrap`
	heldLetterText = `Meet me at the mill.`
)

// registerHeldItems registers heldFlaskId to heldDraughtId.
func registerHeldItems() {
	for _, s := range []*items.ItemSpec{
		{ItemId: heldFlaskId, Name: "Fire Flask", NameSimple: "flask", Type: items.Object, Subtype: items.Throwable, Value: 10},
		{ItemId: heldBracerId, Name: "Storm Bracer", NameSimple: "bracer", Type: items.Wrist, Subtype: items.Wearable, Value: 10},
		{ItemId: heldLetterId, Name: "Old Letter", NameSimple: "letter", Type: items.Readable, Subtype: items.Mundane, Value: 1,
			Description: heldLetterText},
		{ItemId: heldWhetId, Name: "Whetstone", NameSimple: "whetstone", Type: items.Object, Subtype: items.Usable, Uses: 3, Value: 5},
		{ItemId: heldScrapId, Name: "Scrap Bundle", NameSimple: "scrap", Type: items.Object, Subtype: items.Mundane, Value: 5,
			SalvageReturns: []items.SalvageReturn{{ItemTag: heldSalvageTag, Quantity: 1}}},
		{ItemId: heldAleId, Name: "Brown Ale", NameSimple: "ale", Type: items.Drink, Subtype: items.Edible, Value: 2},
		{ItemId: heldDraughtId, Name: "Twin Draught", NameSimple: "draught", Type: items.Potion, Subtype: items.Drinkable,
			Uses: 2, Value: 10},
	} {
		items.RegisterTestItemSpec(s)
	}
}

// heldScene is reachScene with the held test items registered. put empties
// every place, then fills the four: worn items go on the wrists, then the
// light.
func heldScene(t *testing.T) (user *users.UserRecord, room *rooms.Room, put func(worn, bandolier, bag, pack []items.Item)) {
	t.Helper()
	user, room, hold := reachScene(t)
	registerHeldItems()
	room.IsStorage = false // reachScene puts it back; Store's test sets it
	c := user.Character
	return user, room, func(worn, bandolier, bag, pack []items.Item) {
		hold(``)
		c.Equipment = characters.Worn{} // reachScene puts it back
		slots := []*items.Item{&c.Equipment.Wrist1, &c.Equipment.Wrist2, &c.Equipment.Light}
		for i, it := range worn {
			*slots[i] = it
		}
		c.PotionItems, c.ComponentItems, c.Items = bandolier, bag, pack
	}
}

// heldCtx is user's deck context in state.
func heldCtx(user *users.UserRecord, room *rooms.Room, state string) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: state, Deck: uprightDeck}
}

// heldLevel is Items' level at path in ctx, as its provider builds it.
func heldLevel(t *testing.T, ctx *buttons.Context, path ...string) []buttons.Item {
	t.Helper()
	// A new context each build: a build's scan is memoised on its context
	// (interactScanOf).
	ctx = heldCtx(ctx.User, ctx.Room, ctx.State)
	lf, ok := heldProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleItems, Path: path})
	require.True(t, ok, "Items' level at %v builds", path)
	return lf.Items
}

// heldKeys is a level's keys in order.
func heldKeys(its []buttons.Item) []string {
	var out []string
	for _, it := range its {
		out = append(out, it.Key)
	}
	return out
}

// onlyActions is the actions of the one item Items lists.
func onlyActions(t *testing.T, ctx *buttons.Context) []buttons.Item {
	t.Helper()
	list := heldLevel(t, ctx)
	require.Len(t, list, 1, "premise: one item held")
	return heldLevel(t, ctx, list[0].Sub)
}

// arias is a level's spoken labels in cell order.
func arias(lv buttons.Level) []string {
	var out []string
	for _, b := range lv.Items {
		out = append(out, b.Aria)
	}
	return out
}

// One list (spec 3b section 3.1): the worn items, one each, then the
// carried stacks; the same item in several places is one button where its
// first copies are, in list order (owner 2026-12-21, "One button"); its
// spoken label names that place. Worn twins never stack and take " #N"
// (B5); a stack split across places takes none.
func TestItems_OneListInPlaceOrder(t *testing.T) {
	user, room, put := heldScene(t)
	b1, b2 := items.New(heldBracerId), items.New(heldBracerId)
	put([]items.Item{b1, b2},
		[]items.Item{items.New(testTonicId), items.New(testTonicId)},
		[]items.Item{items.New(testRationId)},
		[]items.Item{items.New(testRationId), items.New(testRationId), items.New(testTonicId), items.New(testSellItemId)})
	ctx := heldCtx(user, room, buttons.StateFree)
	rationKey, _ := pileOf(user, items.New(testRationId))
	tonicKey, _ := pileOf(user, items.New(testTonicId))
	swordKey, _ := pileOf(user, items.New(testSellItemId))
	require.Equal(t, []string{b1.UUID.String(), b2.UUID.String(), tonicKey, rationKey, swordKey}, heldKeys(heldLevel(t, ctx)))

	// The " #1" and " #2" this list once carried came from one item in two
	// places, two buttons with one label; "Trail Tonic" and "Trail Ration"
	// never clashed (the upright test deck sends labels whole, CellChars 0).
	require.Equal(t, []string{"Storm Bracer, worn #1", "Storm Bracer, worn #2",
		"Trail Tonic, 3 of them, the first in your bandolier", "Trail Ration, 3 of them, the first in your component bag",
		"Iron Sword, in your pack"}, arias(openPathOn(t, ctx, buttons.RoleItems)))
}

// heldCase is one item in one place and the actions Items offers for it
// (spec 3b section 3.2's table), with the line each sends.
type heldCase struct {
	name  string
	place string
	item  int
	quest bool
	want  []string // "key=line", the ref written REF
}

// heldCases are spec 3b section 3.2's actions by place, one kind of item at
// a time.
var heldCases = []heldCase{
	{name: `a worn bracer`, place: placeWorn, item: heldBracerId, want: []string{`remove=remove REF`, `look=look REF`}},
	{name: `a bandolier tonic`, place: placeBandolier, item: testTonicId,
		want: []string{`quaff=quaff REF`, `look=look REF`, `get=get REF from bandolier`}},
	{name: `a bandolier ration`, place: placeBandolier, item: testRationId,
		want: []string{`eat=eat REF`, `look=look REF`, `get=get REF from bandolier`}},
	{name: `a bandolier flask`, place: placeBandolier, item: heldFlaskId,
		want: []string{`throw=throw REF`, `look=look REF`, `get=get REF from bandolier`}},
	{name: `a bandolier scrap`, place: placeBandolier, item: heldScrapId,
		want: []string{`salvage=salvage REF`, `look=look REF`, `get=get REF from bandolier`}},
	// Owner 2026-12-21 ("Add it"): Look at in the component bag too.
	{name: `a bag ration`, place: placeBag, item: testRationId, want: []string{`look=look REF`, `get=get REF from bag`}},
	{name: `a pack ration`, place: placePack, item: testRationId,
		want: []string{`eat=eat REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack ale`, place: placePack, item: heldAleId,
		want: []string{`eat=drink REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack tonic`, place: placePack, item: testTonicId,
		want: []string{`quaff=quaff REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack sword`, place: placePack, item: testSellItemId,
		want: []string{`equip=equip REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack bracer`, place: placePack, item: heldBracerId,
		want: []string{`equip=equip REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack letter`, place: placePack, item: heldLetterId,
		want: []string{`read=read REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack whetstone`, place: placePack, item: heldWhetId,
		want: []string{`use=use REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack flask`, place: placePack, item: heldFlaskId,
		want: []string{`throw=throw REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	{name: `a pack scrap`, place: placePack, item: heldScrapId,
		want: []string{`salvage=salvage REF`, `look=look REF`, `drop=drop REF`, `stash=stash REF`}},
	// Throw reaches the pack and the bandolier (actions.CarriedThrowables).
	{name: `a bag flask`, place: placeBag, item: heldFlaskId, want: []string{`look=look REF`, `get=get REF from bag`}},
	// Quest gear (owner 2026-12-19, option A): no Drop, Stash or Salvage.
	{name: `a quest sword`, place: placePack, item: testSellItemId, quest: true,
		want: []string{`equip=equip REF`, `look=look REF`}},
	{name: `a quest scrap in the bandolier`, place: placeBandolier, item: heldScrapId, quest: true,
		want: []string{`look=look REF`, `get=get REF from bandolier`}},
}

// putCase holds c's one item in its place, and returns it and the ref its
// lines name: a worn item's handle, else its pile ref.
func putCase(user *users.UserRecord, put func(worn, bandolier, bag, pack []items.Item), c heldCase) (items.Item, string) {
	it := items.New(c.item)
	it.QuestGiven = c.quest
	one := []items.Item{it}
	switch c.place {
	case placeWorn:
		put(one, nil, nil, nil)
		return it, items.ItemHandleSigil + it.UUID.String()
	case placeBandolier:
		put(nil, one, nil, nil)
	case placeBag:
		put(nil, nil, one, nil)
	default:
		put(nil, nil, nil, one)
	}
	_, ref := pileOf(user, it)
	return it, ref
}

// actionsAsCase is a level's items as heldCase.want writes them.
func actionsAsCase(its []buttons.Item, ref string) []string {
	var out []string
	for _, it := range its {
		out = append(out, it.Key+`=`+strings.ReplaceAll(it.Line, ref, `REF`))
	}
	return out
}

// Each item offers what works for it where it sits (spec 3b section 3.2),
// each line the form its command takes there, and each label in the
// game's own word (Wear or Wield by equip's; Eat or Drink by eat's).
func TestItems_ActionsByPlace(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	for _, c := range heldCases {
		_, ref := putCase(user, put, c)
		require.Equal(t, c.want, actionsAsCase(onlyActions(t, ctx), ref), c.name)
	}
	labels := func(id int) []string {
		put(nil, nil, nil, []items.Item{items.New(id)})
		var out []string
		for _, it := range onlyActions(t, ctx) {
			out = append(out, it.Label)
		}
		return out
	}
	require.Equal(t, []string{`Wield`, `Look at`, `Drop`, `Stash`}, labels(testSellItemId))
	require.Equal(t, []string{`Wear`, `Look at`, `Drop`, `Stash`}, labels(heldBracerId))
	require.Equal(t, []string{`Eat`, `Look at`, `Drop`, `Stash`}, labels(testRationId))
	require.Equal(t, []string{`Drink`, `Look at`, `Drop`, `Stash`}, labels(heldAleId))
}

// Owner 2026-12-21 ("One button"): a stack in several places offers every
// action that works on any copy, each where its command looks; Take out
// names the first place, in list order, that holds a copy.
func TestItems_OneButtonOffersWhatWorksOnAnyCopy(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	_, ref := pileOf(user, items.New(testRationId))
	put(nil, []items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId)})
	require.Equal(t, []string{`eat=eat REF`, `look=look REF`, `get=get REF from bandolier`, `drop=drop REF`, `stash=stash REF`},
		actionsAsCase(onlyActions(t, ctx), ref), "the bandolier, the bag and the pack")
	put(nil, nil, []items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId)})
	require.Equal(t, []string{`eat=eat REF`, `look=look REF`, `get=get REF from bag`, `drop=drop REF`, `stash=stash REF`},
		actionsAsCase(onlyActions(t, ctx), ref), "the bag and the pack")
}

// Each action's press check is its own command's finder (owner 2026-12-21):
// Take out goes stale once the bandolier and the bag hold no copy, though
// the pack does; Drop once the pack holds none, though the bandolier does;
// Look at only once no copy is left anywhere.
func TestItems_EachActionGoesStaleByItsOwnReach(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	c := user.Character
	put(nil, []items.Item{items.New(testRationId)}, nil, []items.Item{items.New(testRationId)})
	acts := byKey(onlyActions(t, ctx))
	list := heldLevel(t, ctx)[0]
	for _, k := range []string{`eat`, `look`, `get`, `drop`, `stash`} {
		require.True(t, acts[k].Holds(ctx), "premise: %s presses", k)
	}

	c.PotionItems = nil
	require.False(t, acts[`get`].Holds(ctx), "Take out: no copy in the bandolier or the bag")
	for _, k := range []string{`eat`, `look`, `drop`, `stash`} {
		require.True(t, acts[k].Holds(ctx), "%s: a copy it reaches is in the pack", k)
	}
	require.True(t, list.Holds(ctx), "the list button: a copy is carried")

	put(nil, []items.Item{items.New(testRationId)}, nil, nil)
	for _, k := range []string{`drop`, `stash`} {
		require.False(t, acts[k].Holds(ctx), "%s: no copy in the pack", k)
	}
	for _, k := range []string{`eat`, `look`, `get`} {
		require.True(t, acts[k].Holds(ctx), "%s: a copy it reaches is in the bandolier", k)
	}

	put(nil, nil, nil, nil)
	for k, a := range acts {
		require.False(t, a.Holds(ctx), "%s: nothing left", k)
	}
	require.False(t, list.Holds(ctx), "the list button: nothing left")

	// Take out's line names one place, the first holding a copy, so its
	// press is bound to that place alone: with the bandolier emptied it is
	// stale though the bag still holds one, as "get ... from bandolier"
	// would be refused.
	put(nil, []items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId)}, nil)
	acts = byKey(onlyActions(t, ctx))
	require.True(t, strings.HasSuffix(acts[`get`].Line, ` from bandolier`),
		"premise: Take out names the bandolier, the first place in list order: %q", acts[`get`].Line)
	c.PotionItems = nil
	require.Len(t, c.ComponentItems, 1, "premise: the bag still holds one")
	require.False(t, acts[`get`].Holds(ctx), "Take out from the bandolier: the bandolier holds none")
}

// heldCounts is how many copies of id each place holds, and their uses
// together.
func heldCounts(c *characters.Character, id int) (map[string]int, int) {
	n, uses := map[string]int{}, 0
	for _, p := range []itemPlace{onBody, inBandolier, inBag, inPack} {
		for _, it := range p.held(c) {
			if it.ItemId == id {
				n[p.name]++
				uses += it.Uses
			}
		}
	}
	return n, uses
}

// total is the copies counts holds.
func total(counts map[string]int) int {
	n := 0
	for _, v := range counts {
		n += v
	}
	return n
}

// Every line Items offers does what its button says to its item where it
// sits: the item leaves its place (Take out, Remove, Wear or Wield, Drop,
// Stash, Salvage, Store, Throw), a use or a copy is spent (Eat, Drink,
// Quaff, Use), or the answer names it or reads it (Look at, Read). The
// real command found it (reachFound) besides.
func TestItems_EachActionIsWhatItsCommandReaches(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	addSkeleton(t, room, 100)
	room.IsStorage = true
	c := user.Character
	seen := map[string]bool{}
	for _, hc := range heldCases {
		_, ref := putCase(user, put, hc)
		for _, it := range onlyActions(t, ctx) {
			now := mustRef(t, user, put, hc)
			c.Cooldowns = nil
			c.Stamina = 1_000_000                    // a throw's cost, paid in full
			c.CombatPhase = combatphase.NewMachine() // a throw before started a fight
			user.ItemStorage = users.Storage{}
			before, usesBefore := heldCounts(c, hc.item)
			told := strings.Join(runLine(t, user, strings.ReplaceAll(it.Line, ref, now)), "\n")
			after, usesAfter := heldCounts(c, hc.item)
			t.Logf("%s: %s -> %q", hc.name, it.Key, told)
			require.True(t, reachFound(told), "%s: %q with the item %s answered %q", hc.name, it.Line, hc.place, told)
			why := hc.name + ": " + it.Line + " answered " + told
			switch it.Key {
			case `look`:
				require.Contains(t, told, items.GetItemSpec(hc.item).Name, why)
			case `read`:
				require.Contains(t, told, heldLetterText, why)
			case `get`:
				require.Equal(t, before[hc.place]-1, after[hc.place], why)
				require.Equal(t, before[placePack]+1, after[placePack], why)
			case `remove`:
				require.Equal(t, 0, after[placeWorn], why)
				require.Equal(t, 1, after[placePack], why)
			case `equip`:
				require.Equal(t, 0, after[placePack], why)
				require.Equal(t, 1, after[placeWorn], why)
			case `store`:
				require.Equal(t, before[hc.place]-1, after[hc.place], why)
				require.Len(t, user.ItemStorage.GetSlots(), 1, why)
			case `salvage`:
				// Salvage takes rounds: the item goes when they end. Begun on
				// this item is its effect now.
				data, ok := c.Activity.SalvagingData()
				require.True(t, ok, why)
				for _, p := range []itemPlace{inBandolier, inPack} {
					if p.name == hc.place {
						require.Equal(t, p.held(c)[0].UUID.String(), data.ItemUuid, why)
					}
				}
			case `drop`, `stash`, `throw`:
				require.Equal(t, before[hc.place]-1, after[hc.place], why)
			case `eat`, `quaff`, `use`:
				require.True(t, total(after) < total(before) || usesAfter < usesBefore, why)
			default:
				t.Fatalf("%s: no effect stated for %s", hc.name, it.Key)
			}
			seen[it.Key] = true
		}
	}
	for _, a := range heldActions {
		require.True(t, seen[a.key], "%s was run", a.key)
	}
}

// mustRef holds c's item afresh and returns its new ref (a worn item's
// handle changes with each new copy; a pile ref does not).
func mustRef(t *testing.T, user *users.UserRecord, put func(worn, bandolier, bag, pack []items.Item), c heldCase) string {
	t.Helper()
	_, ref := putCase(user, put, c)
	return ref
}

// In a fight the level offers only what a fight allows (fightAllows, the
// registry's flag typed play reads): no Remove, Wear or Wield, Drop, Stash,
// Salvage, or Store in a storage room.
func TestItems_InAFightOffersOnlyWhatAFightAllows(t *testing.T) {
	user, room, put := heldScene(t)
	addSkeleton(t, room, 100)
	fight(t, user)
	require.Equal(t, buttons.StateCombat, buttons.StateOf(user), "premise: a real fight")
	ctx := heldCtx(user, room, buttons.StateCombat)
	for _, c := range heldCases {
		_, ref := putCase(user, put, c)
		var want []string
		for _, w := range c.want {
			verb, _, _ := strings.Cut(strings.SplitN(w, `=`, 2)[1], ` `)
			if fightAllows(verb) {
				want = append(want, w)
			}
		}
		require.Equal(t, want, actionsAsCase(onlyActions(t, ctx), ref), c.name)
	}
	for _, verb := range []string{`remove`, `equip`, `drop`, `stash`, `salvage`, `storage`} {
		require.False(t, fightAllows(verb), "premise: a fight refuses %s", verb)
	}

	room.IsStorage = true
	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	require.NotContains(t, heldKeys(onlyActions(t, ctx)), `store`, "no Store in a fight")
	require.Contains(t, heldKeys(onlyActions(t, heldCtx(user, room, buttons.StateFree))), `store`,
		"premise: Store shows here out of a fight")
}

// Every button is bound to its item (B31): once it has gone, the press is
// refused, list button and actions alike.
func TestItems_AStalePressIsRefused(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	for _, hc := range heldCases {
		putCase(user, put, hc)
		list := heldLevel(t, ctx)
		actionsNow := heldLevel(t, ctx, list[0].Sub)
		for _, a := range append(actionsNow, list[0]) {
			require.True(t, a.Holds(ctx), "%s: %s presses while held", hc.name, a.Key)
		}
		put(nil, nil, nil, nil)
		for _, a := range append(actionsNow, list[0]) {
			require.False(t, a.Holds(ctx), "%s: %s is stale once the item has gone", hc.name, a.Key)
		}
	}
}

// registerHeldFlask carries a registered throwable in the pack.
func registerHeldFlask(t *testing.T, user *users.UserRecord) {
	t.Helper()
	registerHeldItems()
	carry(t, user, items.New(heldFlaskId))
}

// heldThrow is Items' Throw on the carried flask, and whether it shows.
func heldThrow(t *testing.T, user *users.UserRecord, room *rooms.Room, state string) (buttons.Item, bool) {
	t.Helper()
	ctx := heldCtx(user, room, state)
	key, _ := pileOf(user, items.New(heldFlaskId))
	i := slices.IndexFunc(heldLevel(t, ctx), func(it buttons.Item) bool { return it.Key == key })
	require.GreaterOrEqual(t, i, 0, "premise: the flask is listed")
	it, ok := byKey(heldLevel(t, ctx, heldLevel(t, ctx)[i].Sub))[`throw`]
	return it, ok
}

// Throw is lit only when it can land (owner 2026-12-09): a throwable
// carried, the special-move timer ready and someone here to hit. Items'
// Throw and Attack's agree in each case, through the one helper (throwLit).
func TestItems_ThrowIsLitAsAttacksIs(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	registerHeldFlask(t, user)
	agree := func(dim bool, why string) {
		t.Helper()
		it, ok := heldThrow(t, user, room, buttons.StateOf(user))
		require.True(t, ok, "premise: Items shows Throw (%s)", why)
		require.Equal(t, dim, it.Dim, "Items' Throw: %s", why)
		require.Equal(t, dim, throwButton(t, user, room).Dim, "Attack's Throw: %s", why)
	}
	agree(false, "a creature in sight, the timer ready")

	was := user.Character.Cooldowns
	t.Cleanup(func() { user.Character.Cooldowns = was })
	user.Character.Cooldowns = nil
	require.True(t, actions.ClaimSpecialMove(user.Character), "premise: the timer was free")
	agree(true, "the special-move timer runs")
	user.Character.Cooldowns = nil
	agree(false, "the timer ready again")

	hideForAmbushTest(t, &mobs.GetInstance(100).Character)
	agree(true, "the only creature is hidden")
}

// Throw needs a throwable where throw looks (the pack and the bandolier):
// an item throw does not take, or a flask in the component bag, has none.
func TestItems_ThrowOnlyOnAThrowableThrowReaches(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)
	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	require.NotContains(t, heldKeys(onlyActions(t, ctx)), `throw`, "a ration")
	put(nil, nil, []items.Item{items.New(heldFlaskId)}, nil)
	require.NotContains(t, heldKeys(onlyActions(t, ctx)), `throw`, "a flask in the bag")
	put(nil, nil, []items.Item{items.New(heldFlaskId)}, []items.Item{items.New(heldFlaskId)})
	require.Contains(t, heldKeys(onlyActions(t, ctx)), `throw`, "a flask in the bag and one in the pack")
}

// Asleep the Items cell stays and its level still lists what is held, but
// Throw is hidden: its lit state would tell a sleeper who is here (spec 3b
// decisions).
func TestItems_AsleepThrowIsHidden(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	registerHeldFlask(t, user)
	_, ok := heldThrow(t, user, room, buttons.StateFree)
	require.True(t, ok, "premise: awake, Throw shows")
	putAsleep(t, user)
	_, ok = heldThrow(t, user, room, buttons.StateOf(user))
	require.False(t, ok, "asleep, no Throw")
	require.Contains(t, topByCell(t, user, room, uprightDeck, buttons.RoleItems), buttons.RoleItems, "the Items cell stays asleep")
}

// The face reads nothing (guard 9): it builds with no context at all.
func TestItems_TheFaceReadsNothing(t *testing.T) {
	face, ok := heldProvider{}.Face(nil)
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: `Items`, Aria: `Your items`, Opens: true}, face)
}

// Store (owner 2026-12-21) shows in a storage room only, on what storage
// add stores from where it looks: the pack and the component bag, never
// quest gear, a bandolier item or a worn one. Its line is Put in's, a press
// stores one, and it is stale once the pile has gone.
func TestItems_StoreInAStorageRoom(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := func() *buttons.Context { return heldCtx(user, room, buttons.StateFree) }
	store := func(c heldCase) (buttons.Item, bool) {
		putCase(user, put, c)
		for _, it := range onlyActions(t, ctx()) {
			if it.Key == `store` {
				return it, true
			}
		}
		return buttons.Item{}, false
	}
	bag := heldCase{place: placeBag, item: testRationId}
	_, ok := store(bag)
	require.False(t, ok, "no Store outside a storage room")

	room.IsStorage = true
	for _, c := range []heldCase{
		{name: `worn`, place: placeWorn, item: heldBracerId},
		{name: `bandolier`, place: placeBandolier, item: testTonicId},
		{name: `quest gear`, place: placePack, item: testRationId, quest: true},
	} {
		_, ok := store(c)
		require.False(t, ok, c.name)
	}
	for _, c := range []heldCase{bag, {place: placePack, item: testRationId}} {
		it, ok := store(c)
		require.True(t, ok, c.place)
		require.Equal(t, `Store`, it.Label)
		require.True(t, strings.HasPrefix(it.Line, `storage add `+items.PileRef(``)), it.Line)
		require.True(t, it.Holds(ctx()))
		before := len(user.ItemStorage.GetSlots())
		told := strings.Join(runLine(t, user, it.Line), "\n")
		require.Len(t, user.ItemStorage.GetSlots(), before+1, "%s: stored, answered %q", c.place, told)
		require.False(t, it.Holds(ctx()), "%s: stale with the pile gone", c.place)
		user.ItemStorage = users.Storage{}
	}
}

// openHeld taps Items, then the list button whose aria starts with aria,
// through the deck; it returns the list and the item's level.
func openHeld(t *testing.T, ctx *buttons.Context, aria string) (buttons.Level, buttons.Level) {
	t.Helper()
	list := openPathOn(t, ctx, buttons.RoleItems)
	res := buttons.Open(ctx.Fresh(), buttonByAria(t, list, aria).Id, 2, false)
	require.False(t, res.Reset, "%s opens", aria)
	return list, res.Level
}

// pressStay presses the button of lv whose aria starts with aria as the
// deck does (noted as a stay press), runs its line and returns the stay
// refresh.
func pressStay(t *testing.T, ctx *buttons.Context, lv buttons.Level, aria string) buttons.OpenResult {
	t.Helper()
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, lv, aria).Id, false)
	require.True(t, res.OK, "%s presses", aria)
	require.True(t, res.Stay, "premise: an item's actions stay open")
	buttons.NoteStay(ctx.User.UserId)
	runLine(t, ctx.User, res.Line)
	refreshed, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, ok)
	return refreshed
}

// Owner 2026-12-21 ("Always open"): an item opens its actions, never runs
// one from the list, so no list button is a Group. With a component bag
// ration the only thing held, a Group would make Items' tap skip the list.
func TestItems_AnItemAlwaysOpensItsActions(t *testing.T) {
	user, room, put := heldScene(t)
	put(nil, nil, []items.Item{items.New(testRationId)}, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	list, actionsLv := openHeld(t, ctx, "Trail Ration, in your component bag")
	require.Len(t, list.Items, 1, "the list, with the one ration")
	require.True(t, list.Items[0].Opens)
	require.Equal(t, []string{"Look at Trail Ration", "Take out Trail Ration"}, arias(actionsLv))
	require.NotNil(t, actionsLv.Back, "the actions sit under the list")
}

// A use spent changes a two-use potion's stack key (Uses is part of the
// stack's identity, items.stackIgnored): the level stays on the copy that
// was quaffed (heldAt), with its Quaff.
func TestItems_TheLevelOutlivesAUseSpent(t *testing.T) {
	user, room, put := heldScene(t)
	draught := items.New(heldDraughtId)
	put(nil, []items.Item{draught}, nil, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	keyBefore, _ := pileOf(user, draught)
	_, lv := openHeld(t, ctx, "Twin Draught, in your bandolier")
	res := pressStay(t, ctx, lv, "Quaff Twin Draught")
	require.Len(t, user.Character.PotionItems, 1, "premise: one use left")
	keyAfter, _ := pileOf(user, user.Character.PotionItems[0])
	require.NotEqual(t, keyBefore, keyAfter, "premise: the stack key changed")
	require.False(t, res.Reset)
	require.Equal(t, lv.Seq, res.Level.Seq)
	require.Equal(t, arias(lv), arias(res.Level), "the same item's actions")
	require.True(t, strings.HasSuffix(buttonByAria(t, res.Level, "Quaff Twin Draught").Aria, "Twin Draught"))
}

// Take out one of a stack of forty in the bandolier: the stack is the same
// stack (thirty-nine there, one in the pack), so its level stays.
func TestItems_TakeOutOneOfFortyStays(t *testing.T) {
	user, room, put := heldScene(t)
	var forty []items.Item
	for range 40 {
		forty = append(forty, items.New(testRationId))
	}
	put(nil, forty, nil, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	_, lv := openHeld(t, ctx, "Trail Ration, 40 of them, in your bandolier")
	res := pressStay(t, ctx, lv, "Take out Trail Ration")
	require.Len(t, user.Character.PotionItems, 39, "premise: one taken out")
	require.Len(t, user.Character.Items, 1)
	require.False(t, res.Reset)
	require.Contains(t, arias(res.Level), "Take out Trail Ration", "the level stays, Take out with it")
	require.Contains(t, arias(res.Level), "Drop Trail Ration", "and now Drop, for the copy in the pack")
}

// Back one step (owner 2026-12-21): an action that takes the item away
// lands on the Items list.
func TestItems_AnItemGoneLandsOnTheList(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)

	put([]items.Item{items.New(heldBracerId)}, nil, nil, []items.Item{items.New(testSellItemId)})
	_, lv := openHeld(t, ctx, "Storm Bracer, worn")
	res := pressStay(t, ctx, lv, "Remove Storm Bracer")
	require.Empty(t, user.Character.GetAllWornItems(), "premise: removed")
	require.False(t, res.Reset)
	require.Equal(t, lv.Seq, res.Level.Seq)
	require.Equal(t, []string{"Storm Bracer, in your pack", "Iron Sword, in your pack"}, arias(res.Level), "the Items list")
	require.Nil(t, res.Level.Back, "the list is Items' first level")

	put(nil, nil, nil, []items.Item{items.New(testRationId), items.New(testSellItemId)})
	_, lv = openHeld(t, ctx, "Trail Ration, in your pack")
	res = pressStay(t, ctx, lv, "Drop Trail Ration")
	require.False(t, res.Reset)
	require.Equal(t, []string{"Iron Sword, in your pack"}, arias(res.Level), "the Items list")

	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	_, lv = openHeld(t, ctx, "Trail Ration, in your pack")
	res = pressStay(t, ctx, lv, "Drop Trail Ration")
	require.True(t, res.Reset, "nothing left to list: the top")
}

// With nothing worn or carried the Items cell still shows (its face reads
// nothing), and a tap answers Reset: the deck stays at the top.
func TestItems_ATapWithNothingHeld(t *testing.T) {
	user, room, put := heldScene(t)
	put(nil, nil, nil, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	require.Contains(t, topByCell(t, user, room, uprightDeck, buttons.RoleItems), buttons.RoleItems, "the cell shows")
	require.True(t, buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleItems), 1, false).Reset)
}

// A real tap, end to end: Items, the pack's ration, Drop. The ration is on
// the floor and the level is gone with it.
func TestItems_DropFromTheDeck(t *testing.T) {
	user, room, put := heldScene(t)
	ration := items.New(testRationId)
	put(nil, nil, nil, []items.Item{ration})
	ctx := heldCtx(user, room, buttons.StateFree)
	_, lv := openHeld(t, ctx, "Trail Ration, in your pack")
	drop := buttonByAria(t, lv, "Drop Trail Ration")
	res := buttons.Press(ctx.Fresh(), drop.Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.False(t, holding(user, ration), "dropped")
	require.True(t, slices.ContainsFunc(room.Items, func(it items.Item) bool { return it.UUID == ration.UUID }), "on the floor")
	require.False(t, buttons.Press(ctx.Fresh(), drop.Id, false).OK, "a second press of the dropped ration is stale")
}
```

- [ ] **Step 2: Run** `go test ./internal/usercommands/ -run TestItems_ -count=1`. Expected: build failure, `heldProvider` undefined.
- [ ] **Step 3: Write the provider** (`internal/usercommands/touch_held.go`, new)

```go
package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The touch deck's Items button (#779, spec 3b sections 3.1 to 3.3, plan
// 3b-2c): the cell spec 3 kept blank as Target. A tap opens one list of
// everything worn and carried: the worn items, one each, then the carried
// stacks, a stack in several places one button where its first copies are
// (heldPiles; owner 2026-12-21, "One button"). An item opens its actions,
// each sending the typed command as it is, even when it has only one
// (owner 2026-12-21, "Always open"). An item shows each action whose command
// reaches a place one of its copies sits in (heldActions). The face reads
// nothing (guard 9): the four places are read only while Items' level is
// open.

// init registers Items' provider.
func init() { buttons.Register(heldProvider{}) }

// heldProvider fills the Items role.
type heldProvider struct{}

// Slot is the Items role.
func (heldProvider) Slot() string { return buttons.RoleItems }

// Kind is empty: Items is a role.
func (heldProvider) Kind() string { return `` }

// Face opens Items' level in every state the layout shows the cell (free,
// asleep, in a fight) when the player wears or carries at least one item
// (holdsAnyItem, zero allocations). When empty-handed, Face reads "Inv"
// (Opens: false) and Line runs "inventory" (owner ruling 2026-12-21).
func (heldProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx != nil && ctx.User != nil && !holdsAnyItem(ctx.User.Character) {
		return buttons.Face{Label: `Inv`, Aria: `Inventory`, Opens: false}, true
	}
	return buttons.Face{Label: `Items`, Aria: `Your items`, Opens: true}, true
}

// Line runs "inventory" when empty-handed; otherwise Items opens its level.
func (heldProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if !long && ctx != nil && ctx.User != nil && !holdsAnyItem(ctx.User.Character) {
		return `inventory`, true
	}
	return ``, false
}

// Level is Items' list (empty path) or one item's actions (its step,
// heldPile.step). A list button is pileItem's: the item's label, its
// spoken label adding the count and the place ("Healing Salve, 3 of them,
// the first in your bandolier"; "Storm Bracer, worn"); worn twins take
// " #N" from the level (B5). No list button is a Group, so an item with one
// action still opens it (owner 2026-12-21, "Always open").
func (heldProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := interactScanOf(ctx)
	switch len(d.Path) {
	case 0:
		lf := buttons.LevelFace{}
		// Every item offers at least Look at, in every state.
		for _, h := range heldPiles(s) {
			it := s.pileItem(h.carriedPile, func(label string) string { return label })
			it.Opens, it.Sub = true, h.step()
			it.Holds = heldIn(heldListed(h), h.ref())
			lf.Items = append(lf.Items, it)
		}
		return lf, len(lf.Items) > 0
	case 1:
		if h, ok := heldAt(heldPiles(s), d.Path[0]); ok {
			its := heldActionItems(s, h)
			return buttons.LevelFace{Stay: true, Items: its}, len(its) > 0
		}
	}
	return buttons.LevelFace{}, false
}

// heldListed is the places h's list button is bound to: the worn slots for
// a worn item, else every carried place (a copy moved from one to another
// is still the same button).
func heldListed(h heldPile) []itemPlace {
	if h.worn() {
		return itemReach[tkWorn]
	}
	return itemReach[tkHeld]
}

// heldAction is one action an Items item may offer (spec 3b section 3.2's
// actions by place), in the order a level lists them. reach is the
// itemReach rows naming where its command looks; it shows when one of h's
// copies sits there and takes, when set, says the command takes the item.
// An action whose command states its places itself (Throw's
// actions.CarriedThrowables, Salvage's salvageableSource) has no reach and
// says it in takes. verb is the command its line runs, read by fightAllows
// and the one-home guard; label is its button text; line its typed line
// when it is more than "<verb> <ref>".
//
// The press check is the command's own finder (owner 2026-12-21): heldIn
// over the places it looks (its reach, or at when its line names one), or
// the command's own check by the pile's key (byKey) or ref (byRef). Each is
// a named builder, called through the field, so the golden record and the
// stale guard name it (holdsName).
type heldAction struct {
	key   string
	reach []targetKind
	verb  func(h heldPile) string
	takes func(s *interactScan, h heldPile) bool
	label func(h heldPile) string
	line  func(h heldPile) string
	at    func(h heldPile) []itemPlace
	byKey func(key string) func(*buttons.Context) bool
	byRef func(ref string) func(*buttons.Context) bool
	// letGo is an action that lets the item go: left off quest gear, which
	// fades when it leaves you (owner 2026-12-19, option A).
	letGo bool
	// awake is an action hidden asleep: Throw, whose lit state would tell a
	// sleeper whether anyone is here (spec 3b decisions).
	awake bool
}

// fixed is a verb or label that does not depend on the item.
func fixed(word string) func(heldPile) string { return func(heldPile) string { return word } }

// reachOf is the places a's command looks, its reach rows together.
func (a heldAction) reachOf() []itemPlace {
	var out []itemPlace
	for _, k := range a.reach {
		out = append(out, itemReach[k]...)
	}
	return out
}

// takeOutFrom is the place Take out names for h: the first, in itemReach's
// order, of get's take-out places that holds a copy. With copies in the
// bandolier and the bag, the bandolier.
func takeOutFrom(h heldPile) (itemPlace, bool) {
	i := slices.IndexFunc(h.in, func(p itemPlace) bool {
		return slices.ContainsFunc(itemReach[tkTakeOut], func(q itemPlace) bool { return q.name == p.name })
	})
	if i < 0 {
		return itemPlace{}, false
	}
	return h.in[i], true
}

// heldActions are the actions in the order a level lists them, spec 3b
// section 3.2's order: Remove, Wear or Wield, Use, Read, Quaff or Eat or
// Drink, Throw, Salvage, Look at, Take out, Drop, Stash, then Store.
var heldActions = []heldAction{
	{key: `remove`, reach: []targetKind{tkWorn}, verb: fixed(`remove`), label: fixed(`Remove`)},
	{key: `equip`, reach: []targetKind{tkCarried}, verb: fixed(`equip`), label: func(h heldPile) string {
		if equipWears(h.st.Item.GetSpec()) {
			return `Wear`
		}
		return `Wield`
	}, takes: func(_ *interactScan, h heldPile) bool { return h.st.Item.GetSpec().IsEquippable() }},
	{key: `use`, reach: []targetKind{tkCarried}, verb: fixed(`use`), label: fixed(`Use`),
		takes: func(_ *interactScan, h heldPile) bool { return h.st.Item.GetSpec().IsUsable() }},
	// Read shows on the Readable type only, with text read would show
	// (readText); any other item with a description reads it too, typed,
	// as Look at shows.
	{key: `read`, reach: []targetKind{tkCarried}, verb: fixed(`read`), label: fixed(`Read`),
		takes: func(_ *interactScan, h heldPile) bool {
			return h.st.Item.GetSpec().Type == items.Readable && readText(h.st.Item) != ``
		}},
	{key: `quaff`, reach: []targetKind{tkPotion}, verb: fixed(`quaff`), label: fixed(`Quaff`),
		takes: func(s *interactScan, h heldPile) bool { return recoverTakes(s.user.Character, h.st.Item, tkPotion, 0) },
		byKey: quaffsPile},
	{key: `eat`, reach: []targetKind{tkFood}, verb: func(h heldPile) string { return actions.EatWord(h.st.Item) },
		label: func(h heldPile) string { return messaging.CapitalizeStart(actions.EatWord(h.st.Item)) },
		takes: func(s *interactScan, h heldPile) bool {
			return recoverTakes(s.user.Character, h.st.Item, tkFood, util.GetRoundCount())
		},
		byKey: eatsPile},
	{key: `throw`, verb: fixed(`throw`), label: fixed(`Throw`), awake: true,
		takes: func(s *interactScan, h heldPile) bool { return s.throwsHeld(h) },
		byRef: throwsPile},
	{key: `salvage`, verb: fixed(`salvage`), label: fixed(`Salvage`), letGo: true,
		takes: func(_ *interactScan, h heldPile) bool {
			return slices.ContainsFunc(h.in, func(p itemPlace) bool { return salvageableSource(p.source) }) && salvageYields(h.st.Item)
		},
		byRef: salvagesPile},
	// Every listed item has Look at (owner 2026-12-21, "Add it"): look
	// reaches the worn slots and every carried place, the component bag by
	// a handle (Character.FindItem).
	{key: `look`, reach: []targetKind{tkWorn, tkHeld}, verb: fixed(`look`), label: fixed(`Look at`), byRef: looksAt},
	// Take out names one place, the first holding a copy (takeOutFrom), and
	// is bound to that place.
	{key: `get`, reach: []targetKind{tkTakeOut}, verb: fixed(`get`), label: fixed(`Take out`),
		line: func(h heldPile) string {
			from, _ := takeOutFrom(h)
			return `get ` + h.ref() + ` from ` + from.from
		},
		at: func(h heldPile) []itemPlace {
			from, _ := takeOutFrom(h)
			return []itemPlace{from}
		}},
	{key: `drop`, reach: []targetKind{tkCarried}, verb: fixed(`drop`), label: fixed(`Drop`), letGo: true},
	{key: `stash`, reach: []targetKind{tkCarried}, verb: fixed(`stash`), label: fixed(`Stash`), letGo: true},
	// Store (owner 2026-12-21: "When you are in a bank, stowing the item is
	// an option we should have"): in a storage room, on what storage add
	// stores, where it looks (tkStorable: the pack and the component bag;
	// storageTakes leaves out quest gear and a hot stolen bauble). The line
	// is Interact > Storage > Put in's, one a tap.
	{key: `store`, reach: []targetKind{tkStorable}, verb: fixed(`storage`), label: fixed(`Store`),
		line: func(h heldPile) string { return `storage add ` + h.ref() },
		takes: func(s *interactScan, h heldPile) bool {
			return s.room.IsStorage && storageTakes(h.st.Item, s.room.Zone, storageNow())
		},
		byKey: storesPile},
}

// shows reports whether a works for h: one of h's copies sits where a's
// command looks, and the command takes the item.
func (a heldAction) shows(s *interactScan, h heldPile) bool {
	if a.reach != nil && !h.sitsIn(a.reachOf()) {
		return false
	}
	return a.takes == nil || a.takes(s, h)
}

// heldActionItems is h's level: each action that works for h, none a
// fight refuses (fightAllows, as More's entries), no Throw asleep, and
// nothing that lets quest gear go. Each line names h (heldPile.ref); each
// press is bound to the action's own finder still finding a copy it
// reaches (heldAction's press check).
func heldActionItems(s *interactScan, h heldPile) []buttons.Item {
	asleep := s.ctx.State == buttons.StateAsleep
	quest := h.st.Item.IsQuestGiven()
	name := s.pileLabel(h.carriedPile)
	var out []buttons.Item
	for _, a := range heldActions {
		verb := a.verb(h)
		if (a.letGo && quest) || (a.awake && asleep) || (s.combat && !fightAllows(verb)) || !a.shows(s, h) {
			continue
		}
		label := a.label(h)
		line := verb + ` ` + h.ref()
		if a.line != nil {
			line = a.line(h)
		}
		var holds func(*buttons.Context) bool
		switch {
		case a.byKey != nil:
			holds = a.byKey(h.carriedPile.key)
		case a.byRef != nil:
			holds = a.byRef(h.ref())
		case a.at != nil:
			holds = heldIn(a.at(h), h.ref())
		default:
			holds = heldIn(a.reachOf(), h.ref())
		}
		it := buttons.Item{Key: a.key, Label: label, Aria: label + ` ` + name, Line: line, Holds: holds}
		if a.key == `throw` {
			it.Dim = !s.throwLit()
		}
		out = append(out, it)
	}
	return out
}
```

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run 'TestItems_|TestItemReach' -count=1`. Expected: pass.
- [ ] **Step 5: The guards.** The one-home guard leaves out a press on an Items item level whose command is on the spec's closed list (quaff, eat, drink, throw, look, salvage), Take out by its form, and Store by its form; five can-fail probes (Give, a second home elsewhere, the cell's own tap, a floor `get`, `storage remove`). The stale-press guard learns the new checks and clears the bag. Apply:

```diff
diff --git a/internal/usercommands/button_home_guard_test.go b/internal/usercommands/button_home_guard_test.go
--- a/internal/usercommands/button_home_guard_test.go
+++ b/internal/usercommands/button_home_guard_test.go
@@ -39,21 +39,62 @@ func commandOfLine(user *users.UserRecord, room *rooms.Room, line string) string
 	return cmd
 }
 
+// itemsPanelVerbs is R16's one exception (spec 3b section 3.2, amended
+// 2026-12-09, option A): on Items' item levels these commands count as a
+// panel's own item actions, so they may show there as well as at their
+// homes (More > Recover, Attack's moves, Interact > Look, Interact > Corpse
+// > Salvage). A closed list: any other command homed elsewhere that an Items
+// level runs still counts against its one home.
+var itemsPanelVerbs = map[string]bool{`quaff`: true, `eat`: true, `drink`: true, `throw`: true, `look`: true, `salvage`: true}
+
+// itemsPanelAction reports whether v is a press R16's exception leaves out
+// of homeRoots: an item on one of Items' item levels (a path of one step or
+// more under the Items role) whose line runs a command itemsPanelVerbs
+// names.
+//
+// Take out is the list's seventh entry, by its form: get from one of the
+// places Take out reaches (itemReach[tkTakeOut], each itemPlace.from: "get
+// <ref> from bandolier", "from bag").
+// Interact's Get takes from the floor and from a room's containers, so the
+// two never run the same thing; a bare get on an Items level still counts.
+func itemsPanelAction(v buttons.Visit, cmd, line string) bool {
+	if v.Root != buttons.RoleItems || len(v.Path) < 1 {
+		return false
+	}
+	switch cmd {
+	case `get`:
+		for _, p := range itemReach[tkTakeOut] {
+			if strings.HasSuffix(line, ` from `+p.from) {
+				return true
+			}
+		}
+		return false
+	case `storage`:
+		// Store (owner 2026-12-21) is Put in's line; storage's list and
+		// Take out stay Interact's alone.
+		return strings.HasPrefix(line, `storage add `)
+	}
+	return itemsPanelVerbs[cmd]
+}
+
 // homeRoots walks the deck and maps each command a fixed button runs to the
 // top-level trees it is reached from. Shortcut cells, and shortcut items
 // wherever they sit (P11), are skipped; a shortcut item only when it names a
 // kind from the closed list (buildLevel already panics on one that does not;
 // this keeps the guard from trusting that alone). A button that opens a
 // level is still pressed: Press refuses its tap, and its long press may run
-// a line.
+// a line. Items' item levels' panel actions are left out (itemsPanelAction).
 func homeRoots(ctx *buttons.Context) map[string]map[string]bool {
 	roots := map[string]map[string]bool{}
-	add := func(line, root string) {
+	add := func(v buttons.Visit, line string) {
 		cmd := commandOfLine(ctx.User, ctx.Room, line)
+		if itemsPanelAction(v, cmd, line) {
+			return
+		}
 		if roots[cmd] == nil {
 			roots[cmd] = map[string]bool{}
 		}
-		roots[cmd][root] = true
+		roots[cmd][v.Root] = true
 	}
 	buttons.Walk(ctx, func(v buttons.Visit) {
 		if v.RootHome == buttons.HomeShortcut {
@@ -63,11 +104,11 @@ func homeRoots(ctx *buttons.Context) map[string]map[string]bool {
 			return
 		}
 		if res := v.Press(false); res.OK {
-			add(res.Line, v.Root)
+			add(v, res.Line)
 		}
 		if v.Level == nil && v.Button.Long && !v.Button.LongOpens {
 			if res := v.Press(true); res.OK {
-				add(res.Line, v.Root)
+				add(v, res.Line)
 			}
 		}
 	})
@@ -192,6 +233,120 @@ func TestButtons_OneHomeGuardCanFail(t *testing.T) {
 	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
 }
 
+// itemsProbe stands in for Items in the exception's can-fail tests: one
+// item opening a level whose items run lines, so they sit on an Items item
+// level as an item's actions do.
+func itemsProbe(lines ...string) buttons.FuncProvider {
+	return buttons.FuncProvider{SlotName: buttons.RoleItems,
+		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Items", Opens: true}, true },
+		LevelFunc: func(_ *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
+			if len(d.Path) == 0 {
+				return buttons.LevelFace{Items: []buttons.Item{{Key: `thing`, Label: `Thing`, Opens: true, Sub: `thing`}}}, true
+			}
+			lf := buttons.LevelFace{}
+			for i, line := range lines {
+				lf.Items = append(lf.Items, buttons.Item{Key: fmt.Sprintf(`a%d`, i), Label: fmt.Sprintf(`Act %d`, i), Line: line})
+			}
+			return lf, true
+		}}
+}
+
+// R16's exception (spec 3b section 3.2) can fail: Give is not on its closed
+// list, so Give on an Items item level counts against Give's one home; a
+// listed verb there does not.
+func TestButtons_ItemsExceptionLeavesGiveCounted(t *testing.T) {
+	cleanup := seedAllRegistries()
+	defer cleanup()
+	user, room := getTestUserAndRoom(t)
+	t.Cleanup(func() { buttons.Forget(user.UserId) })
+	t.Cleanup(buttons.RegisterForTest(attackProbe("give ration #100")))
+	t.Cleanup(buttons.RegisterForTest(itemsProbe("give ration #100", "look #100")))
+	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
+	require.Equal(t, []string{"give is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
+}
+
+// The exception is only for Items' item levels: a listed verb with a second
+// home elsewhere (Attack and Interact both looking) still fails.
+func TestButtons_ItemsExceptionLeavesASecondHomeElsewhere(t *testing.T) {
+	cleanup := seedAllRegistries()
+	defer cleanup()
+	user, room := getTestUserAndRoom(t)
+	t.Cleanup(func() { buttons.Forget(user.UserId) })
+	t.Cleanup(buttons.RegisterForTest(attackProbe("look #100")))
+	t.Cleanup(buttons.RegisterForTest(itemsProbe("look #100")))
+	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
+	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
+}
+
+// The exception is only for Items' item levels: the Items cell's own tap
+// running a listed verb counts.
+func TestButtons_ItemsExceptionLeavesTheCellItself(t *testing.T) {
+	cleanup := seedAllRegistries()
+	defer cleanup()
+	user, room := getTestUserAndRoom(t)
+	t.Cleanup(func() { buttons.Forget(user.UserId) })
+	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleItems,
+		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Items"}, true },
+		LineFunc: func(*buttons.Context, bool) (string, bool) { return "look #100", true }}))
+	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
+	require.Equal(t, []string{"look is reachable under interact and items"}, oneHomeViolations(homeRoots(ctx)))
+}
+
+// Plan 3b-2c, guard 6 on the real Items: walked with something in every
+// place, a floor item to take, in a storage room, free and then in a fight,
+// each command Items runs has one home but for the exception's verbs.
+// Take out's get from the bandolier or the bag is the exception's by its
+// form, so get keeps its one home, Interact, with a floor item here; Store's
+// storage add likewise leaves storage with Interact.
+func TestButtons_ItemsCommandsHaveOneHome(t *testing.T) {
+	user, room, put := heldScene(t)
+	addSkeleton(t, room, 100)
+	room.IsStorage = true
+	put([]items.Item{items.New(heldBracerId)}, []items.Item{items.New(testTonicId), items.New(heldFlaskId)},
+		[]items.Item{items.New(testRationId)}, []items.Item{items.New(testRationId), items.New(testSellItemId)})
+	floor := items.New(testRationId)
+	room.AddItem(floor, false)
+	t.Cleanup(func() { room.RemoveItem(floor, false) })
+	roots := homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
+	for _, cmd := range []string{`drop`, `equip`, `remove`, `stash`} {
+		require.Equal(t, map[string]bool{buttons.RoleItems: true}, roots[cmd], cmd)
+	}
+	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`get`], "premise: the floor item's Get was walked")
+	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`storage`], "premise: Interact's Storage was walked")
+	require.Empty(t, oneHomeViolations(roots), "free")
+
+	fight(t, user)
+	roots = homeRoots(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck})
+	require.Contains(t, roots, `quaff`, "premise: the fight walk reached Items' Quaff or Recover's")
+	require.Empty(t, oneHomeViolations(roots), "in a fight")
+}
+
+// Store's exception is its form alone: storage remove (Interact > Storage >
+// Take out's) on an Items item level counts against storage's one home.
+func TestButtons_ItemsExceptionLeavesAStorageRemoveCounted(t *testing.T) {
+	cleanup := seedAllRegistries()
+	defer cleanup()
+	user, room := getTestUserAndRoom(t)
+	t.Cleanup(func() { buttons.Forget(user.UserId) })
+	t.Cleanup(buttons.RegisterForTest(attackProbe("storage remove x")))
+	t.Cleanup(buttons.RegisterForTest(itemsProbe("storage remove x", "storage add x")))
+	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
+	require.Equal(t, []string{"storage is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
+}
+
+// Take out's exception is its form alone: a get from the floor on an Items
+// item level counts against Get's one home.
+func TestButtons_ItemsExceptionLeavesAFloorGetCounted(t *testing.T) {
+	cleanup := seedAllRegistries()
+	defer cleanup()
+	user, room := getTestUserAndRoom(t)
+	t.Cleanup(func() { buttons.Forget(user.UserId) })
+	t.Cleanup(buttons.RegisterForTest(attackProbe("get ration")))
+	t.Cleanup(buttons.RegisterForTest(itemsProbe("get ration", "get ration from bag")))
+	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
+	require.Equal(t, []string{"get is reachable under attack and items"}, oneHomeViolations(homeRoots(ctx)))
+}
+
 // Guard 6 can fail through a long press: a top-level button that opens a
 // level on a tap and runs a line on a long press is counted.
 func TestButtons_OneHomeGuardCountsALongPressOnAnOpeningButton(t *testing.T) {
diff --git a/internal/usercommands/touch_targets_guard_test.go b/internal/usercommands/touch_targets_guard_test.go
--- a/internal/usercommands/touch_targets_guard_test.go
+++ b/internal/usercommands/touch_targets_guard_test.go
@@ -62,6 +62,11 @@ var knownHoldsBuilders = map[string]string{
 	`assistIs`:       `the companion list is as built, and auto-assist is unchanged`,
 	// Plan 3b-1c-2: More > People.
 	`stillOffers`: `what showed the button still holds: the same party, the same member and foe (Assist), or still some follow or switch to turn`,
+	// Plan 3b-2c: Items.
+	`heldIn`:       `a place the action reaches still holds a copy, found by that place's own finder (the worn handle or the pile ref)`,
+	`looksAt`:      `look still finds the item, the component bag too by a handle (Character.FindItem)`,
+	`salvagesPile`: `salvage still finds a copy where it takes from (Character.FindItem, the pack or the bandolier)`,
+	`throwsPile`:   `throw still finds a throwable copy, pack then bandolier (findThrowItem)`,
 }
 
 // unboundItems are the pressable level items that name no object a test
@@ -365,17 +370,20 @@ func removeBinding(t *testing.T, user *users.UserRecord, room *rooms.Room, b ite
 	case `pool`:
 		removePooled(t, user, room, b.id, rawId(t, names, b.id))
 	case `pile`:
-		// Every copy of the stack goes, from the pack and the bandolier (its
-		// stack key, items.StackKey with the holder's spoiled test, as the
-		// pile ref reads it; Quaff's piles live in the bandolier, 3b-1b).
+		// Every copy of the stack goes, from the pack, the bandolier and the
+		// component bag (its stack key, items.StackKey with the holder's
+		// spoiled test, as the pile ref reads it; Quaff's piles live in the
+		// bandolier, 3b-1b; an Items pile is one button across all three,
+		// 3b-2c, and its Look at finds a copy in the bag).
 		key, spoiled := rawId(t, names, b.id), c.SpoiledNow()
-		was := c.Items
-		t.Cleanup(func() { c.Items = was })
-		c.Items = slices.DeleteFunc(slices.Clone(was), func(it items.Item) bool { return items.StackKey(it, spoiled(it)) == key })
-		wasB := c.PotionItems
-		t.Cleanup(func() { c.PotionItems = wasB })
-		c.PotionItems = slices.DeleteFunc(slices.Clone(wasB), func(it items.Item) bool { return items.StackKey(it, spoiled(it)) == key })
-		require.Less(t, len(c.Items)+len(c.PotionItems), len(was)+len(wasB), "premise: the pack or the bandolier holds the pile %s", b.id)
+		gone := func(it items.Item) bool { return items.StackKey(it, spoiled(it)) == key }
+		was, wasB, wasG := c.Items, c.PotionItems, c.ComponentItems
+		t.Cleanup(func() { c.Items, c.PotionItems, c.ComponentItems = was, wasB, wasG })
+		c.Items = slices.DeleteFunc(slices.Clone(was), gone)
+		c.PotionItems = slices.DeleteFunc(slices.Clone(wasB), gone)
+		c.ComponentItems = slices.DeleteFunc(slices.Clone(wasG), gone)
+		require.Less(t, len(c.Items)+len(c.PotionItems)+len(c.ComponentItems), len(was)+len(wasB)+len(wasG),
+			"premise: the pack, the bandolier or the bag holds the pile %s", b.id)
 	case `companion`:
 		// The record the ref finds goes (plan 3b-1b). Removing any record
 		// changes the list, which holdsCompanion and assistIs refuse.
```

- [ ] **Step 6: Coverage.** Seven rows leave `panel: "4b"` for Items (spec 3.3); `put` stays; `get`, `read` and `storage add` say their Items place. `touchPlansBuilt` gains `3b-2c`. Apply:

```diff
diff --git a/internal/buttons/coverage.yaml b/internal/buttons/coverage.yaml
--- a/internal/buttons/coverage.yaml
+++ b/internal/buttons/coverage.yaml
@@ -100,13 +100,13 @@ commands:
   - verb: drink
     home: "More > Recover > Eat or drink"
   - verb: drop
-    panel: "4b"
+    home: "Items > a pack item > Drop"
   - verb: eat
     home: "More > Recover > Eat or drink"
   - verb: emote
     typed: "free text (spec 7.5)"
   - verb: equip
-    panel: "4b"
+    home: "Items > a pack item > Wear or Wield"
   - verb: fine
     typed: "jail only; the jail text names it"
   - verb: fire
@@ -124,7 +124,7 @@ commands:
   - verb: gearup
     typed: "owner 2026-12-09: \"Thos can all stay out.\""
   - verb: get
-    home: "Interact > Get (and a container's contents)"
+    home: "Interact > Get (and a container's contents; get from your bandolier or bag is Items > an item > Take out, plan 3b-2c)"
   - verb: give
     home: "Interact > Give"
   - verb: go
@@ -146,7 +146,7 @@ commands:
   - verb: inbox
     typed: "mail and inbox (spec 7.5)"
   - verb: inventory
-    panel: "4b"
+    home: "Items"
   - verb: keyring
     typed: "owner 2026-12-09: \"Thos can all stay out.\""
   - verb: kick
@@ -254,11 +254,11 @@ commands:
   - verb: rally
     home: "Cast > Rhetoric"
   - verb: read
-    panel: "4b"
+    home: "Items > a pack item > Read (Readable items; other text is Look at)"
   - verb: reload
     typed: "an admin data reload; a player who types it is pointed at fire"
   - verb: remove
-    panel: "4b"
+    home: "Items > a worn item > Remove"
   - verb: rename
     typed: "a new name is typed, then confirmed"
   - verb: rep
@@ -314,7 +314,7 @@ commands:
   - verb: start
     home: "The Void's start exit (Other exits > start)"
   - verb: stash
-    panel: "4b"
+    home: "Items > a pack item > Stash"
   - verb: status
     home: "More > Character > Status"
   - verb: steal
@@ -324,7 +324,7 @@ commands:
   - verb: storage
     home: "Interact > Storage > List"
   - verb: storage add
-    home: "Interact > Storage > Put in"
+    home: "Interact > Storage > Put in (and Items > an item > Store in a storage room, owner 2026-12-21)"
   - verb: storage remove
     home: "Interact > Storage > Take out"
   - verb: stow
@@ -362,7 +362,7 @@ commands:
   - verb: unlock
     home: "Interact > Open > Unlock (your key)"
   - verb: use
-    panel: "4b"
+    home: "Items > a pack item > Use"
   - verb: venom-coat
     home: "Attack > special moves"
   - verb: wake
diff --git a/internal/guards/touch_coverage_guard_test.go b/internal/guards/touch_coverage_guard_test.go
--- a/internal/guards/touch_coverage_guard_test.go
+++ b/internal/guards/touch_coverage_guard_test.go
@@ -199,7 +199,7 @@ func TestTouchCoverage_CanFail(t *testing.T) {
 // day does after the merge; this list fails in the plan's own branch, so a
 // row left pending never reaches master. Each touch plan's guard task adds
 // its plan here (3c: plan 3c Task 10).
-var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`, `3b-1c-3`, `3b-2a`}
+var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`, `3b-1c-3`, `3b-2a`, `3b-2c`}
 
 // builtPlanRows names each row still waiting on a plan in built.
 func builtPlanRows(rows []touchCoverageRow, built []string) []string {
```

- [ ] **Step 7: Record the deck** with `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then read `git diff --numstat internal/usercommands/testdata/touch_deck_golden.txt`. Expected: 240 lines added, none removed, every added line with `root="items"`: the Items face in every scene, its menus where a scene carries things, the quest Iron Sword with Wield and Look at only, Store in the storage room's scenes. Any removed or changed line is a regression: stop and report it. The scenes hold no worn item, bag item or throwable (F23); `touch_held_test.go` covers those.
- [ ] **Step 8: Run** `go test ./internal/buttons/... ./internal/usercommands/... ./internal/guards/... -count=1`. Expected: pass.
- [ ] **Step 9: Commit** `feat(touch): the Items button (#779)`

Traps met in the dry run:

- `ctx.Fresh()` reads the state from the user again, so a test that sets `StateCombat` or `StateAsleep` on a context loses it. Use a real fight and real sleep.
- The scan is kept per context. Build twice on one context and the second reads the first's pools.
- An item with no registered spec is skipped by every list. Register test items (`items.RegisterTestItemSpec`).
- A press check written inline is named "1" by the stale guard, which rejects it. Each is a named function.
- A throw fails as "too spent" without stamina, starts a fight that then blocks salvage, and salvage starts an activity where other commands finish at once. The effects test sets each up.

## Task 5: prove the tests can fail

Break one line, run the package tests, see red, undo that line. Each failed in the dry run:

| Break | Fails |
|---|---|
| A list button marked `Group` | `TestItems_AnItemAlwaysOpensItsActions`, `TheLevelOutlivesAUseSpent`, `TakeOutOneOfFortyStays`, `AnItemGoneLandsOnTheList`, `DropFromTheDeck` |
| No first-copy fallback in `heldAt` | `TestItems_TheLevelOutlivesAUseSpent` |
| Take out checked over both of its places | `TestItems_EachActionGoesStaleByItsOwnReach` |
| One place a pile | `TestItems_OneButtonOffersWhatWorksOnAnyCopy`, `EachActionGoesStaleByItsOwnReach` |
| Throw allowed from the bag | `TestItems_ActionsByPlace`, `ThrowOnlyOnAThrowableThrowReaches` and three more |
| Store not filtered in a fight | `TestItems_InAFightOffersOnlyWhatAFightAllows` |
| Any `storage` line excepted from the one-home guard | The `storage remove` probe |
| Drink labelled Eat | `TestItems_ActionsByPlace` |
| Drop's line sending `look` | `TestItems_EachActionIsWhatItsCommandReaches` (the count did not fall) |
| The bag left out of the carried row | `TestItemReach_IsWhatEachCommandReaches` and six Items tests |

From the first dry run, to repeat on the final code: the quest filter off; the asleep filter off; Items' Throw without the timer, and without the target; the guard's exception ignoring its verb list and depth; the face reading the pools (`TestTouchGuard_TheTopBuildScansNoMore`); Store without the storage-room test; Take out's exception taking any `get`.

- [ ] Every row seen red, then green again; `git diff` shows no break left behind.

## Task 6: docs

- [ ] **Step 1: Apply**

```diff
diff --git a/docs/PATCH_NOTES.md b/docs/PATCH_NOTES.md
--- a/docs/PATCH_NOTES.md
+++ b/docs/PATCH_NOTES.md
@@ -1,5 +1,18 @@
 # DOGMud Patch Notes
 
+## 2026-12-21 (touch and items)
+
+- The touch controls have an Items button. It lists everything you wear and
+  carry: worn gear first, then your bandolier, your component bag and your
+  backpack. Tap an item to see what you can do with it: wear or wield it,
+  remove it, use, read, eat, drink, quaff or throw it, salvage it, look at
+  it, drop it, stash it, or take it out of a bandolier or bag.
+- Something you carry in two places, such as tonics in your bandolier and
+  your pack, is one button. Its menu holds what you can do with any of them.
+- In a storage room each item you could put in storage also has Store.
+- Quest gear has no Drop, Stash, Salvage or Store button, since it fades
+  when it leaves you. The typed commands still work as before.
+
 ## 2026-12-21 (touch)
 
 - On the touch controls, when a button uses up the thing its menu was for,
diff --git a/docs/README.md b/docs/README.md
--- a/docs/README.md
+++ b/docs/README.md
@@ -107,6 +107,8 @@ than reading an old result:
 | [`../internal/actions/sell_find_handle_test.go`](../internal/actions/sell_find_handle_test.go) | Touch 3b-0a review: typed `sell @<uuid>` reaches the pack by handle and never the component bag, as before the pile ref; a name and the bag's pile ref still reach the bag |
 | [`../tools/playtest/goals/2026-12-09-item-sanity.yaml`](../tools/playtest/goals/2026-12-09-item-sanity.yaml) | Touch 3b-0a: the item sanity check of spec 6a line 2 as a playtest goals file (profile `mid`; a quest's Hooded Lantern from quest 98 beside a bought one): get, drop, stash, buy, sell, give to a shopkeeper, storage add and remove by name and slot, the component bag, equip, remove, quaff, eat and throw, checking where each item ends up and which copy moved. Handles and pile refs are covered by the Go tests, not typed |
 | [`../internal/usercommands/touch_recover.go`](../internal/usercommands/touch_recover.go) | Touch 3b-1b: More > Recover. The posture row from `postureRow` (`postureOffered`, `postureItem`, `holdsPosture`: none in a fight, where Stand is the Flee cell's), Eat or drink (`eatItem`, `eatLevel`: food and drink `eat` takes, pack first, line `eat` or `drink @pile:<key>`) and Quaff (`quaffItem`, `quaffLevel`: bandolier first). Tested by `touch_recover_test.go` (the row by position, stale and spoiled presses, every listed button taking one copy of its own stack through the real command and every carried stack the command takes being listed, asleep, in a fight). Described in `internal/usercommands/context.md` |
+| [`../internal/usercommands/touch_held.go`](../internal/usercommands/touch_held.go) | Touch 3b-2c: the Items button in the cell spec 3 kept blank as Target (`buttons.RoleItems`). One list of everything worn and carried in place order (worn, bandolier, component bag, pack; `heldPiles` in `touch_targets.go`), the same item in two places one button where its first copies are, each item always opening the actions that work on any copy (`heldActions`, each reading its places from `itemReach`), each sending the typed command; quest gear has no Drop, Stash, Salvage or Store; a storage room adds Store; a fight hides what the registry refuses there; Throw lights by `throwLit` and hides asleep; every press checked by its command's own finder. Described in `internal/usercommands/context.md` |
+| [`../internal/usercommands/touch_held_test.go`](../internal/usercommands/touch_held_test.go) | Touch 3b-2c: the Items button. Place order and spoken labels with no "#N" twins, one button for an item in two places, actions by place, each action going grey by its own reach, every action run through its real command with its effect checked, a fight (Store hidden in a storage room), stale presses, Throw lit and dim beside Attack's and only on what throw reaches, asleep, Store in a storage room, a one-action item still opening its menu, a two-use item and Take out of one from forty keeping the menu, the last copy landing on the list, a tap with nothing held, an end-to-end Drop |
 | [`../internal/usercommands/touch_companions.go`](../internal/usercommands/touch_companions.go) | Touch 3b-1b: More > Companions. One button per companion named as `GetCompanion` finds it (`companionRef`, twins "<Name> #N"), each opening Look, Assist keyed by what its press does (`assist on` / `assist off`) and Dismiss unless `dismissRefused` or a fight; every path and press bound to `companionKey`. Tested by `touch_companions_test.go` (twins, stale presses, a stale Assist after a state change, relabel in place, no Dismiss in a fight or for a driven bonded companion, a twin's ref through the real command). Described in `internal/usercommands/context.md` |
 | [`../internal/buttons/rollup.go`](../internal/buttons/rollup.go) | #1044: a menu that only groups actions (`Item.Group`) and holds one is replaced by it (`rollUp`), one that is the only choice is skipped (`settle`), and where Back goes past them (`backOf`). Tested by `rollup_test.go`. Described in `internal/buttons/context.md` |
 | [`../internal/buttons/stay_back_test.go`](../internal/buttons/stay_back_test.go) | Owner ruling 2026-12-21 ("Back one step"): a stay level a press left unbuilt comes back as the level above it with its own `seq` and `parent` (`RefreshStay`), a rolled-up level is passed over as Back passes it, nothing above or a level above that does not build is the top, and the presses still waiting do not carry up |
diff --git a/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md b/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
--- a/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
+++ b/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
@@ -331,8 +331,41 @@ commands do. Sell and Appraise did too (F16) until plan 3b-2b.
 |---|---|
 | Worn | Remove, Look at |
 | Bandolier | Quaff or Eat or Drink (by kind), Throw (a throwable), Salvage (a salvageable item), Look at, Take out (`get <ref> from bandolier`) |
-| Component bag | Take out (`get <ref> from bag`) |
-| Pack | Wear, Wield or Hold (by kind, all `equip`), Use, Read, Quaff or Eat or Drink, Throw, Salvage, Look at, Drop, Stash |
+| Component bag | Look at, Take out (`get <ref> from bag`); in a storage room, Store |
+| Pack | Wear or Wield (by kind, both `equip`), Use, Read, Quaff or Eat or Drink, Throw, Salvage, Look at, Drop, Stash; in a storage room, Store |
+
+**Amended 2026-12-21 (plan 3b-2c):**
+
+- **Store** (owner 2026-12-21: "When you are in a bank, stowing the item is an option we
+  should have"): in a storage room, a pack or component bag item that `storage add` takes
+  also offers Store, which sends Put in's line (`storage add <ref>`), one a tap. Quest gear
+  and a hot stolen item get none, as Put in lists none (`storageTakes`).
+- **An item always opens its actions**, even when it has only one (owner 2026-12-21, asked
+  as "Always open" or "Act at once": "Always open"). The roll-up rule of section 4 (#1044)
+  does not reach Items' list: every item button behaves alike, and a mis-tap moves nothing.
+- **The same item in two places is one button** (owner 2026-12-21, "One button"), stacked
+  across places as Give's and Sell's lists stack it: "Trail Tonic, 3 of them, the first in
+  your bandolier". It sits where its first copies are, in list order (bandolier, bag,
+  pack); worn items stay one button each. Its actions are every action that works on any
+  copy: an action shows when its own reach includes a place the stack sits in, and each
+  press is checked by the command's own finder (Take out goes grey when the bandolier and
+  the bag hold none, even if the pack does; Drop when the pack holds none). With copies in
+  both the bandolier and the bag, Take out names the bandolier, the first in list order
+  (a plan decision).
+- **Look at reaches the component bag too** (owner 2026-12-21, "Add it"): `look` finds a
+  bag item by its handle or pile ref (`Character.FindItem`), so every listed item has Look
+  at. The paragraph below about the bag getting only Take out is superseded.
+- **A menu that runs out goes back one step** (owner 2026-12-21, "Back one step"): when
+  an item's last copy goes, the deck lands on the Items list, or the top when nothing is
+  left; a use spent on a two-use item keeps its menu. One rule for every staying menu
+  (`buttons.RefreshStay`), not Items' own.
+- "Hold" is dropped (a plan decision): `equip` says "wear" for the Wearable subtype and
+  "wield" for anything else it takes, and the buttons use the command's own word.
+- Read shows on the Readable type only (a plan decision; 31 of the world's items), though
+  typed `read` shows any item's description: every item has one, so Read would sit on every
+  pack item. Look at shows the same text. `read` on a carried item fires no quest trigger
+  (`read.go` notifies a room feature only when nothing carried matches), so nothing a quest
+  waits for is lost.
 
 Look at and Salvage are added under option A because they work on the item wherever it
 reaches with no one else involved. The component bag gets only Take out: look by name does
@@ -359,7 +392,10 @@ panel's own item actions", so Quaff, Eat, Drink and Throw may show there as well
 their homes (More > Recover; Attack's moves; Interact > Look; Interact > Corpse > Salvage).
 The one-home guard learns the exception for Items' item levels and a closed list of verbs:
 quaff, eat, drink, throw, look, salvage. Any other verb homed elsewhere (Give, Sell) on an
-Items level still fails the guard.
+Items level still fails the guard. Amended 2026-12-21 (plan 3b-2c): two more entries, each
+by its form and no wider. Take out's `get <ref> from bandolier` or `from bag` (Interact's
+Get takes from the floor and a room's containers; a bare `get` on an Items level still
+fails), and Store's `storage add` (storage's list and Take out stay Interact's alone).
 
 **Throw is lit only when it can land** (owner 2026-12-09: "throw is only for the grenades,
 but they are basically offensive potions. only needs to be lit if you have a valid
diff --git a/internal/actions/context.md b/internal/actions/context.md
--- a/internal/actions/context.md
+++ b/internal/actions/context.md
@@ -113,7 +113,9 @@ the meal's conditions are applied; both verbs raise `eat`, a mob raises nothing
 
 The lookup (`FindFood`, exported for the touch deck's press check) and what it
 takes (`EatTakes(it, now)`: edible and not gone bad, the deck's Eat or drink
-list reads it). The lookup, in order: edible in the pack, edible in the bandolier
+list reads it). `EatWord(it)` is the verb the meal says, "drink" for the
+`Drink` type and "eat" for anything else; `ConsumeFood`'s lines, Recover's Eat
+or drink and Items' Eat or Drink read it (touch plan 3b-2c). The lookup, in order: edible in the pack, edible in the bandolier
 (`Character.FindInPotionsWhere`, oldest first), a potion in either (refused with
 `refusal.QuaffPotion`), anything else carried (the "can't" line), nothing
 (`refusal.NotCarrying`). An edible match always wins, so `drink tea` drinks the
diff --git a/internal/buttons/context.md b/internal/buttons/context.md
--- a/internal/buttons/context.md
+++ b/internal/buttons/context.md
@@ -194,12 +194,15 @@ pages wait), dialogue (a game menu), combat, asleep, free. Pages come before
 the menu because `world.processInput` gives a typed line to the pager first
 (`TestStateOf_PagesOutrankATalk`). A fight closes an open talk, so the deck
 goes from dialogue to combat (owner ruling 3).
-`RoleTarget` keeps its role and its cell (upright row 1, column 5;
-sideways row 3, column 2) and has no provider, by design (spec
-`docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md` section
-4.4): the Target button was dropped when every button took its own target
-(`internal/usercommands/touch_targets.go`), and the cell stays blank until
-plan 3b gives it away without a layout change.
+`RoleItems` (`items`) holds the cell spec 3 kept blank as Target (upright
+row 1, column 5; sideways row 3, column 2): the Target button was dropped
+when every button took its own target (spec
+`docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md`
+section 4.4), and plan 3b-2c gave the cell to Items without a layout change
+(spec 3b section 3.1; the provider is `internal/usercommands/touch_held.go`).
+The role was renamed from `RoleTarget` (`target`); a role's name never
+reaches the client, whose role buttons carry opaque ids (`RoleId`). Items
+shows free, asleep and in a fight.
 `ShortcutKinds` is the closed list of shortcut providers. `cellShown` says
 which states show a cell; the Interact role's cell is empty asleep, since
 typed play shows a sleeper nothing of the room (owner ruling R22).
diff --git a/internal/items/context.md b/internal/items/context.md
--- a/internal/items/context.md
+++ b/internal/items/context.md
@@ -151,7 +151,10 @@ Junk       ItemType = "junk"
 `ItemSpec.IsThrowable()` is the one throwable test (subtype `Throwable`;
 touch plan 3c A7). `throw`, the bandolier's routing, the spoiled-grenade
 checks, `AmbientBeneficial` and `actions.CarriedThrowables` call it; do not
-compare the subtype by hand.
+compare the subtype by hand. `ItemSpec.IsEquippable()` (a weapon, or the
+`Wearable` subtype) is what `equip` takes, read by `equip`, the actions' equip
+body and the touch deck's Items; `ItemSpec.IsUsable()` (the `Usable` subtype)
+is what `use` takes, read by `use` and Items (touch plan 3b-2c).
 ```go
 // Behavior Subtypes
 Wearable  ItemSubType = "wearable"
diff --git a/internal/usercommands/context.md b/internal/usercommands/context.md
--- a/internal/usercommands/context.md
+++ b/internal/usercommands/context.md
@@ -1448,11 +1448,26 @@ line). Rules are package vars (`ruleTalk`, `ruleConsider`, `ruleLook`,
   bandolier, then the component bag (`ruleDealable`, plan 3b-2b).
 - `tkThrowable`: `actions.CarriedThrowables`.
 - `tkIdentifiable`: what identify reads, in every place. Where `tkCarried`,
-  `tkDealable`, `tkIdentifiable`, `tkStorable`, `tkFood` and `tkPotion` look is
-  stated once, in `itemReach` (an `itemPlace` is a name and what is held
-  there); `takesHeld` is what each takes and `heldCheck` its press check. To
-  add an item list, add its row there and its commands to `reachCommands`
-  (`touch_reach_test.go`), which runs them in every place.
+  `tkDealable`, `tkIdentifiable`, `tkStorable`, `tkFood`, `tkPotion`,
+  `tkWorn`, `tkHeld` and `tkTakeOut` look is stated once, in `itemReach` (an
+  `itemPlace` is a name and what is held there, with the `source` FindItem
+  names, the `from` word get takes it out by, and `find`, the character's own
+  finder for the place); `takesHeld` is what each takes and `heldCheck` its
+  press check. To add an item list, add its row there and its commands to
+  `reachCommands` (`touch_reach_test.go`), which runs them in every place.
+- `tkWorn`, `tkHeld`, `tkTakeOut`: Items (plan 3b-2c). `tkWorn` is the worn
+  slots (Remove; listed by `ruleWorn`), `tkHeld` the bandolier, the component
+  bag and the pack (`ruleHeld`; Look at reads it with `tkWorn`), `tkTakeOut`
+  the places `get <ref> from <place>` names. `heldPiles` lists worn items one
+  each (keyed by UUID), then `pilesOf(s, ruleHeld)`, so the same item in two
+  places is one `heldPile` (owner 2026-12-21, "One button"), with `in` the
+  places its copies sit in, in list order, and `ids` their UUIDs. A level's
+  path step is `heldPile.step()`, the key and its first copy's UUID, and
+  `heldAt` finds it by key, else by that UUID, so a use spent (Uses is part
+  of the stack key) keeps the level. `heldIn(places, ref)` is the press check
+  of an action read from its reach rows; `looksAt`, `salvagesPile` and
+  `throwsPile` are look's, salvage's and throw's own finders; `throwsHeld`
+  asks `actions.CarriedThrowables` whether throw reaches any copy.
 - `tkWornSlot`: the worn items an enchant of target type `param` may take
   (`buildSlotCandidates`).
 - `tkStorable`: what storage add stores (`storageTakes`), the pack then the
@@ -1504,7 +1519,14 @@ the list, with `LongSub` when `offersMore`), `selPickItems` or
 `declaredRules` in `touch_targets_test.go` so
 `TestTargets_RuleNamesAreUnique` and `TestTargets_BareRulesHaveALine` see
 it. A new press check is a `holdsCheck` tag, a case in `candidate.holds`
-and an entry in `knownHoldsBuilders`; an item that names no object goes in
+and an entry in `knownHoldsBuilders`. Items' buttons (`touch_held.go`)
+take none of these tags (`heldCheck` gives `tkWorn`, `tkHeld` and
+`tkTakeOut` `holdsNone`): each action is bound by its own builder, `heldIn`
+over the places its reach rows name, or the command's own check
+(`quaffsPile`, `eatsPile`, `storesPile` by the pile's key; `looksAt`,
+`salvagesPile`, `throwsPile` by its ref), each named in
+`knownHoldsBuilders`; a new Items action states its reach in `itemReach`
+or its own builder there. An item that names no object goes in
 `unboundItems` with its reason. A face that reads a foe or makes a name
 changes `topBuildCosts`, which may go down and never up. Then record the
 golden diff below.
@@ -1574,7 +1596,9 @@ These register providers beside their commands, as Interact does.
   its sight (`countOf` zero, so pitch dark too) is dim and presses bare,
   refused as typed (owner report 2026-12-07 under the 12-05 ruling, P6). A
   move with no rule (venom-coat, cocoon) never dims for it. Throw dims with
-  nobody to hit (`throwCanLand`, plan 3b-2b): out of a fight nobody the
+  nobody to hit or while the special-move timer runs (`throwLit`, read by
+  Attack's Throw and Items' Throw alike, plan 3b-2c; `throwCanLand`, plan
+  3b-2b): out of a fight nobody the
   player makes out (`tkFoe`'s list, so a lit Throw never gives away a hidden
   creature), in one no creature the blast would strike (`throwHits`,
   `throw.go`) that fights them, or that they see clearly. Every
@@ -1718,7 +1742,8 @@ labels (`actions.VisibleLabels`).
 | `touch_interact.go` | the provider, `interactActions`, `interactScan` (the build's scan, its selector caches and memos), `lineFor`; look (`ruleLook`: Look's long level, shown only when something is listed), talk (`ruleTalk`, via `conversation.TopicsFor`), consider (`ruleConsider`: every figure below clear sight, B40), search |
 | `touch_interact_floor.go` | get, loot, corpse and container (`ruleGet`, `ruleLoot`, `ruleCorpse`, `ruleContainer`): `creatureCorpse` (below clear sight every corpse reads alike and gets a creature corpse's rows, B41), `lootable`, `corpseActions`, `containerContents` |
 | `touch_interact_locks.go` | open, give, steal and plant (`ruleLock`, `ruleBackpack`, `ruleRecipient`, `ruleMark`): `lockActions` (Unlock, Pick lock with `findLockpicks`, Lock, Defuse with `actions.DefuseMinRank` and `actions.FindDisarmKit`; Open lists the lock first, then its verbs), `quoteName`, `thief` |
-| `touch_items.go` | the carried stacks (touch 3b-0a): `itemFace` (the one place a deck item face is built: the panel icon's name, type and subtype, the count, `Stack.Mark`), `pilesOf(s, rule)` (a rule's candidates by `items.Stacks` with `SpoiledNow`, or for storage's slots, `tkStored`, one pile a slot with its count; called only where a level's items are made, so the top build stacks nothing), `carriedPile` (its key is `items.Stack.Key`, the panel tile's key too, or a slot's stored UUID; `ref` is `items.PileRef`; `place` the first copy's place, "in your pack" by default; `holds` is `carriesPile`, `dealsPile` for Sell and Appraise, `storesPile` for Put in, `inStorage` for Take out, `eatsPile` for Eat or drink, `quaffsPile` for Quaff), `pileLabel` (`targetLabel` plus inventory's marks by `markedListName`: "Iron Sword (quest gear)") and `pileItem` (key, label, face, an aria with the count and the place, `carriedPile.holds`). Storage's Put in and Take out (touch 3b-0a Task 8) list piles the same way. Sell, Appraise and Offer list one button per stack, Sell and Appraise from the pack, the bandolier and the component bag (`ruleDealable`), Offer from the pack; Give's stack pick opens by the stack key; Plant lists the stacks under a mark. Every level whose press runs a pile's line stays open after a press (Sell, Appraise, Offer, Give's people under a pile, Plant's stacks under a mark), so pressing again acts on another copy. Every such line names the pile ("sell @pile:<key>"), so a copy is chosen when the line runs and two quick taps act on two copies, as typing twice would (owner ruling 2026-12-10). Disenchant stays one button per item (`ruleDisenchant`, `carries`) |
+| `touch_items.go` | the carried stacks (touch 3b-0a): `itemFace` (the one place a deck item face is built: the panel icon's name, type and subtype, the count, `Stack.Mark`), `pilesOf(s, rule)` (a rule's candidates by `items.Stacks` with `SpoiledNow`, or for storage's slots, `tkStored`, one pile a slot with its count; called only where a level's items are made, so the top build stacks nothing), `carriedPile` (its key is `items.Stack.Key`, the panel tile's key too, or a slot's stored UUID; `ref` is `items.PileRef`; `place` the first copy's place, "in your pack" by default; `holds` is `carriesPile`, `dealsPile` for Sell and Appraise, `storesPile` for Put in, `inStorage` for Take out, `eatsPile` for Eat or drink, `quaffsPile` for Quaff), `pileLabel` (`targetLabel` plus inventory's marks by `markedListName`: "Iron Sword (quest gear)") and `pileItem` (key, label, face, an aria with the count and the place, `carriedPile.holds`). Storage's Put in and Take out (touch 3b-0a Task 8) list piles the same way. Sell, Appraise and Offer list one button per stack, Sell and Appraise from the pack, the bandolier and the component bag (`ruleDealable`), Offer from the pack; Give's stack pick opens by the stack key; Plant lists the stacks under a mark. Every level whose press runs a pile's line stays open after a press (Sell, Appraise, Offer, Give's people under a pile, Plant's stacks under a mark), so pressing again acts on another copy. Every such line names the pile ("sell @pile:<key>"), so a copy is chosen when the line runs and two quick taps act on two copies, as typing twice would (owner ruling 2026-12-10). Disenchant stays one button per item (`ruleDisenchant`, `carries`). Items' carried list is `pilesOf(s, ruleHeld)` too: a stack's `Members` index `s.selectFor(r).list`, which `heldPiles` reads for each copy's place |
+| `touch_held.go` | the Items button (plan 3b-2c, spec 3b sections 3.1 to 3.3): `heldProvider` fills `buttons.RoleItems`; its face ("Items", opening) reads nothing (guard 9); its level is `heldPiles` (worn items one each, then one button per stack across the bandolier, the component bag and the pack, placed where its first copies are), each opening its actions (`heldActions`, `heldActionItems`). An action shows when a place its reach states holds a copy (`heldAction.reach`, read from `itemReach`) and its own `takes` holds: Remove (`tkWorn`); Wear or Wield (`tkCarried`, `equipWears`, `ItemSpec.IsEquippable`); Use (`tkCarried`, `ItemSpec.IsUsable`); Read (`tkCarried`, the `Readable` type with `readText`); Quaff (`tkPotion`, `recoverTakes`); Eat or Drink (`tkFood`, `actions.EatWord`, `recoverTakes`); Throw (`throwsHeld`, dim by `throwLit`, hidden asleep); Salvage (a copy where `salvageableSource`, `salvageYields`); Look at (`tkWorn` and `tkHeld`, every listed item); Take out (`tkTakeOut`, `get <ref> from <place>`, the first place in list order holding a copy, `takeOutFrom`); Drop and Stash (`tkCarried`); Store (`tkStorable`, `storage add <ref>`, Put in's line, in a storage room on an item `storageTakes` takes; owner 2026-12-21). An item's button always opens its level, even with one action: it is not marked `Group` (owner 2026-12-21). Quest gear gets no Drop, Stash, Salvage or Store (owner 2026-12-19); a fight hides what `fightAllows` refuses. Lines name a worn item's handle or the pile ref. Each press is checked by its command's own finder: `heldIn` over the action's places (Take out's one place), else `quaffsPile`, `eatsPile`, `storesPile` (by key) or `looksAt`, `salvagesPile`, `throwsPile` (by ref). When a press leaves the level unbuilt the deck goes back one step (`buttons.RefreshStay`). Tested by `touch_held_test.go` |
 | `touch_interact_trade.go` | shop, bank, storage, craft and forage: `shopShown` (sends nothing, unlike `actions.RefuseIfShopClosed`), `merchantsHere`, `dealer` (the room's one merchant mob, owner ruling R23; none when any merchant here is not clearly seen), `recipeItems`, `recipeHolds`, `lastCraftHere`, `craftLevel` (Disenchant's items by `ruleDisenchant`; an enchant's slot pick, `slotPickOpens` and `slotLevel` over `enchantRule`), `storageLevel` (List, Stow, Put in over `ruleStorable` with lines "storage add @pile:<key>", Take out over `ruleStored` with lines "storage remove @<uuid>"; both stay open), `actions.ForageableBiome` |
 | `touch_targets.go` | the target selector (plan 3d; see "Targets: start here" above): the rules, `selectFor`, `eachCandidate` and the face reads (`countOf`, `listed`, `oneHostileRef`, `oneRaisable`), the item helpers (`selTapItem`, `selPickItems`, `selPickLevel`, `offersMore`), `cellKey` (an item keeps its cell by ref, but a figure seen only as a shape by its `Figure #N` label, so a cell never relabels in a way that tells a player from a creature, B40), the press-time checks `carries`, `carriedAnywhere`, `findsItem` and `inContainer` over `poolHolds`, `carriesPile` (a stack button's: a copy of its pile is still in the pack, found by `FindInBackpack` reading the pile ref), `dealsPile` (Sell's and Appraise's: `actions.FindToSell` still finds a copy), `storesPile` (Put in's: storage add still stores a copy of its pile, through `storageFindAddable` and `storageTakes`), `inStorage` (Take out's: `Storage.FindItem` still finds its slot's handle), Recover's food and potions (plan 3b-1b: kinds `tkFood` and `tkPotion`, rules `ruleFood` and `rulePotion`, listed with a place each, `placePack` or `placeBandolier`, in the finder's own order: the pack then the bandolier for food, the bandolier then the pack for potions; `recoverTakes` is what the command takes, `actions.EatTakes` or `actions.QuaffTakes`; the press checks `eatsPile` and `quaffsPile` find the pile as the line will, through `actions.FindFood` and `actions.FindPotion`), and `wornHolds` and `bothHold` for the enchant slot pick, `lockTarget` and `holdsKey` (over `keyFor`, the test unlock and lock use), and the spell targets; the room nouns in Look's list (3n: `nounCandidate`, `namedFigures`, `hasNoun`) |
 
```

- [ ] **Step 2: Run** `python tools/context_md_audit.py` and read its list for the four changed packages. Expected: no symbol of this plan named as missing.
- [ ] **Step 3: Commit** `docs(touch): plan 3b-2c, patch notes, package notes and the spec's amendments (#779)`

## Task 7: checks and shipping

- [ ] `gofmt -l internal modules`, `go build ./...`, `go vet ./...`, `bash tools/lint.sh`, `go test ./...` (report its own exit code)
- [ ] The isolated boot check (`dogmud-shipping` skill)
- [ ] The item sanity check, spec section 6a items 1 to 3, typed and through the panel's menu
- [ ] The page at phone size (360 x 800), upright and sideways: the Items cell, the list with its icons and counts, an item's actions, Back
- [ ] A skeptics review of the finished work (CAR), logged in its feedback file
- [ ] The hands-on below, then the PR ("Part of #779"), merge once green, comment on #779

## Hands-on steps (phone, ordinary play)

Make a new character with `new`, pick "New to DOGMud", and play to Pothole Coulee: Hadwen's rite, Toke's town walk, then Herbalist Birna's First Brew. Birna hands you a Firebomb (quest gear) when you take Wade the Marsh, and Falv gives a Leather Bandolier when you finish it, so do steps 5 and 9 before throwing the Firebomb. Stitcher Bex (the Patch-Tent) sells a Component Pouch and thread. Strongbox House is the storage room.

1. Tap **Items**. Your worn gear is first, then everything you carry. Twins show one button with a count.
2. Tap something you wear, then **Remove**. You land back on the Items list, and the item is now among the carried ones. Tap it, then **Wear** (or **Wield** for a weapon): the list again.
3. Tap a food item you hold two of, then **Eat**. The menu stays open; tap again and you land on the list.
4. Tap the thread in your pouch. Its menu has **Look at** and **Take out**. Tap Take out: one thread moves to the backpack, and the list still shows one thread button, now with Drop and Stash in its menu too.
5. Tap the quest Firebomb. It has no Drop, Stash or Salvage. With nobody else in the room **Throw** is grey. Walk to a creature you can fight: Throw is lit.
6. Tap a backpack item you do not need, then **Drop**. It is on the floor and you are back on the list without it.
7. In Strongbox House, tap a backpack item: it has **Store**. Tap it, then check Interact > Storage > List. The thread has Store too. Outside the room neither has it.
8. Start a fight and tap Items, then a worn item: only **Look at**. A backpack potion still has **Quaff**.
9. Sleep, then tap Items: the list is there, and the Firebomb has no Throw.
10. With a screen reader or the labels shown: a list button says its place ("Linen Thread, 40 of them, the first in your component bag").
