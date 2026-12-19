# Touch 3b-2b: item groundwork (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Everything the Items button (plan 3b-2c) needs from the item commands and lists. A player gets three things now: Sell and Appraise list the bandolier and the component bag, Throw greys out with nobody to hit, and the inventory panel's Look says where a carried item is in plain words.

**Architecture:** `touch_targets.go` gets one table, `itemReach`, saying where each item list looks, and one loop that reads it in place of four. `Character.FindItem` names an item's place in the same words for a handle as for a name, which is what salvage and look were missing (#1030). `get ... from` reads a handle through `items.FindHandleIn`, as storage does. `throwCanLand` decides Throw.

**Tech Stack:** Go, testify. No client change.

Issue: #779 (touch arc); #1030. Spec: `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md` section 3.2. Before it: plan 3b-2a (PR #1083). After it: 3b-2c (Items). Status: approved by the owner 2026-12-19. Branch: `feature/touch-items-base`.

## Owner rulings behind this plan

| Date | Ruling |
|---|---|
| 2026-12-19 | Appraise lists the bandolier and the component bag along with Sell (asked as A or B: "1 A") |
| 2026-12-19 | 3b-2 becomes three plans, each its own PR: "three way split is ok" |
| 2026-12-09 | Throw "only needs to be lit if you have a valid grenade-style potion available AND the cooldown is available AND you have a valid target to chuck it at" |
| 2026-12-09 | "I'm very much in favor of unifying the code into common helpers, but let's do our due diligence" (the item sanity check, spec section 6a) |
| 2026-12-10 | A button press acts as typing its line; a stack's button names the pile, and the copy is chosen when the line runs |
| 2026-12-05 | In pitch dark out of a fight an area spell is grey, "Grey like Spike" |

## Facts verified against source (master `a59fb7d0a`, 2026-12-19)

| # | Fact | Where |
|---|---|---|
| F1 | `sell` looks in the pack, the bandolier, then the bag; `appraise` in all three and what is worn. The buttons for both list the pack only | `internal/actions/sell.go` `sellFindItemInChar`; `internal/usercommands/appraise.go`; `touch_interact_trade.go` `shopLevel` |
| F2 | `offer`, `give` and `plant` look in the pack only, and their buttons list the pack | `offer.go`, `give.go`, `internal/actions/plant.go` |
| F3 | Four separate loops in `eachCandidate` each state where a list looks; `identifyPools` and `holdsAnItem` state identify's places again | `internal/usercommands/touch_targets.go` |
| F4 | `FindItem` says "in your backpack" for a name and "backpack" for a handle. Salvage accepts only the first form, so every handle and every pile ref is refused | `internal/characters/inventory.go`, `internal/usercommands/salvage.go` `salvageableSource` |
| F5 | The inventory panel's Look sends a handle, so it prints "You look at the Trail Ration backpack:" today | `webclient-pure.html:4685`, `look.go` |
| F6 | `get X from bandolier` and `from bag` match with `items.FindMatchIn`, which reads no handle and no pile ref | `internal/usercommands/get.go` |
| F7 | `FindInPotions` picks the oldest copy for a name; `get` picks the first in the list | `inventory.go`, `get.go` |
| F8 | A throw strikes creatures only, never a player, and every creature `mobs.CheckPlayerHarm` allows, seen or not | `throw.go` `stageThrowTargets` |
| F9 | With nobody here, a throw still uses up the item | `throw.go` `Throw` |
| F10 | Out of a fight each other aimed move is lit by its own rule's list (`countOf(r.key())`). For the melee moves that is a figure made out at shapes or better; fire needs full sight | `touch_attack.go` `moveItem`, `aimNeed` |
| F11 | Attack's own button is lit out of a fight, with nobody to attack, while any move under it is lit. Throw never dimmed, so a carried firebomb kept Attack lit in an empty room | `touch_attack.go` `anyMoveLit` |
| F13 | The inventory panel's menu sends Look, Identify, Remove, Equip, a use command and Drop. It offers no Salvage and no Take out | `webclient-pure.html:4625-4735` |
| F12 | A pile's key is 32 hex digits, one word, so it survives `get`'s word split and lowercasing | `internal/items/stacking.go` `StackKey` |

**Dry run.** Every code block below was applied to the worktree on 2026-12-19 and is the code that ran: the whole suite passed (150 packages), lint found 0 issues, and 34 deliberate breaks each failed a test. The recorded deck changed in four places, all of them the name of a press check. Tasks 1 to 3 were also applied one at a time to a clean checkout, and each built and passed on its own. A skeptics review of this plan found 12 points; all were checked against the source and acted on. Not yet run: the isolated boot check, a phone page, the skeptics review of the finished work and the hands-on.

## What the player sees

| Where | Today | After |
|---|---|---|
| Shop > Sell, Appraise | The backpack | The backpack, the bandolier and the component bag. A stack in two places is one button, and it sells from the pack first. A screen reader hears the place ("3 of them, the first in your pack"); the button itself shows no place |
| Shop, with an empty backpack | Neither button | Both, if the bandolier or the bag holds something |
| Shop > Offer | The backpack | Unchanged: `offer` looks nowhere else |
| Attack > Throw, nobody here | Lit | Grey. The tap still opens the list, as it does during the cooldown |
| Attack, in an empty room with a firebomb | Lit | Grey, unless another move can be used |
| The inventory panel's Look | "You look at the Trail Ration backpack:" | "You look at the Trail Ration in your backpack:" |

Throw greys when:

- the special-move cooldown is running (as today);
- out of a fight, there is nobody here you can make out. In the dark, or with only a hidden creature here, it stays grey, so the button never tells you someone is hiding;
- in a fight, neither of these is here: a creature fighting you (or that you fight), or a creature you see clearly. A fight with another player alone leaves it grey, since a throw never strikes players, and it stays grey if a hidden creature is near.

Typed commands keep doing what they do. The only typed change is that `salvage` and `get ... from` accept item handles, the form buttons and panels send. No page sends them to these two yet; 3b-2c will. Salvage by a handle to a quest's copy makes that copy crumble at once, as salvage by name does today when it is the only copy (ruling 2026-11-22).

A worn item still reads as it does when you type its name ("worn - light").

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| Appraise leaves out worn items, which the typed command takes | Its list then matches Sell's | Add the worn place to a list of its own |
| Out of a fight Throw is lit by who you can see. The spec says "the targets the command stages", which counts hidden creatures | A lit button in an empty-looking room would give away an ambush. It is also the melee moves' rule (F10) | Light it by the command's own targets |
| In a fight, a creature you can only see as a shape, and that is not fighting you, does not light Throw | It may be the other player, whom a throw cannot hit | Count shapes there too |
| Out of a fight, a figure in the half dark lights Throw, though it may be a player, whom a throw cannot hit | The button cannot tell which without giving it away. Kick and the rest do the same | None worth building |
| `get <name> from bandolier` still takes the first match, where `quaff` takes the oldest | Changing a typed command's pick was not asked for | One line |
| A worn item keeps "You need to remove that before you can salvage it.", and so does an item in the component bag named by a handle | No button offers either | Its own line for the bag |
| `itemReach` covers today's lists. Plan 3b-2c adds Items' own verbs as it builds them | A row nothing reads would be untested | None |

## Files

| File | Change |
|---|---|
| `internal/characters/inventory.go`, `inventory_handle.go` | One set of place names, for names and handles |
| `internal/items/handle.go`, `internal/users/storage.go` | `FindHandleIn` takes the holder's spoiled test; storage passes none |
| `internal/usercommands/salvage.go` | Reads the place names |
| `internal/usercommands/get.go` | Take out by handle or pile ref |
| `internal/actions/sell.go` | `sellFindItemInChar` becomes `FindToSell`, so the press check can read it |
| `internal/usercommands/touch_targets.go` | `itemReach`, one loop, `ruleDealable`, `dealsPile` |
| `internal/usercommands/touch_interact_trade.go`, `touch_items.go` | Sell and Appraise list `ruleDealable` |
| `internal/usercommands/touch_attack.go`, `throw.go` | `throwCanLand`, `throwHits` |
| `internal/usercommands/touch_reach_test.go`, `item_handle_commands_test.go`, `touch_throw_test.go` | New tests, one file per task |
| `touch_targets_guard_test.go`, the recorded deck, four tests in `internal/characters`, `internal/items` and `internal/actions` | The new press check and the new place names |
| Docs | `PATCH_NOTES.md`, `README.md`, three `context.md` files, the 3b spec |

## Task 1: one statement of where each list looks; Sell and Appraise widen

- [ ] **Step 1: Create `internal/usercommands/touch_reach_test.go`**

```go
package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3b-2b: one statement of where each item list looks (itemReach), and
// Sell and Appraise over all a merchant can be shown.

// reachPlaces are the four places a character holds items, each with the way
// a test puts its in it, everywhere else empty.
var reachPlaces = []struct {
	place itemPlace
	put   func(c *characters.Character, its ...items.Item)
}{
	{inPack, func(c *characters.Character, its ...items.Item) { c.Items = its }},
	{inBandolier, func(c *characters.Character, its ...items.Item) { c.PotionItems = its }},
	{inBag, func(c *characters.Character, its ...items.Item) { c.ComponentItems = its }},
	{onBody, func(c *characters.Character, its ...items.Item) {
		if len(its) > 0 {
			c.Equipment.Light = its[0]
		}
	}},
}

// reachScene is a market with storage and someone to give to, the player a
// thief with gold. hold empties every place, then puts its in one.
func reachScene(t *testing.T) (user *users.UserRecord, room *rooms.Room, hold func(place string, its ...items.Item)) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	registerRation()
	registerTonic()
	user, room = getTestUserAndRoom(t)
	forgetDeck(t, user)
	_, cleanup := seedMerchantInRoom(t, user, 100000)
	t.Cleanup(cleanup)
	c := user.Character
	was, stored := *c, room.IsStorage
	t.Cleanup(func() {
		c.Items, c.PotionItems, c.ComponentItems = was.Items, was.PotionItems, was.ComponentItems
		c.Equipment, c.Gold, c.Activity = was.Equipment, was.Gold, was.Activity
		c.SetSkill(string(skills.Skullduggery), 0)
		room.IsStorage = stored
	})
	room.IsStorage = true
	c.SetSkill(string(skills.Skullduggery), 3)
	return user, room, func(place string, its ...items.Item) {
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment.Light = nil, nil, nil, items.Item{}
		c.Gold = 1000
		c.Activity = activity.NewMachine()
		for _, p := range reachPlaces {
			if p.place.name == place {
				p.put(c, its...)
			}
		}
	}
}

// reachCommands are the commands behind each kind's list, as its buttons
// send them, and what they act on. more names a place the command also
// reaches that its list leaves out on purpose.
var reachCommands = map[targetKind][]struct {
	line func(ref string) string
	item int
	more string
}{
	tkCarried: {
		{line: func(ref string) string { return `give ` + ref + ` #100` }, item: testRationId},
		{line: func(ref string) string { return `plant ` + ref + ` #100` }, item: testRationId},
		{line: func(ref string) string { return `offer ` + ref }, item: testRationId},
	},
	tkDealable: {
		{line: func(ref string) string { return `sell ` + ref }, item: testRationId},
		// A worn thing can be appraised by typing. The list keeps to what
		// Sell shows beside it.
		{line: func(ref string) string { return `appraise ` + ref }, item: testRationId, more: placeWorn},
	},
	tkStorable: {{line: func(ref string) string { return `storage add ` + ref }, item: testRationId}},
	tkFood:     {{line: func(ref string) string { return `eat ` + ref }, item: testRationId}},
	tkPotion:   {{line: func(ref string) string { return `quaff ` + ref }, item: testTonicId}},
}

// TestItemReach_IsWhatEachCommandReaches: each list's statement (itemReach)
// names exactly the places its real commands find a pile in, so neither can
// drift from the other, and the list shows the pile in each of them, named
// by that place.
func TestItemReach_IsWhatEachCommandReaches(t *testing.T) {
	user, room, hold := reachScene(t)
	for kind := range itemReach {
		if kind == tkIdentifiable {
			continue // a spell, below
		}
		require.NotEmpty(t, reachCommands[kind], "kind %d has an item list and no command here", kind)
		for _, cmd := range reachCommands[kind] {
			for _, p := range reachPlaces {
				it := items.New(cmd.item)
				hold(p.place.name, it)
				_, ref := pileOf(user, it)
				line := cmd.line(ref)
				stated := slices.ContainsFunc(itemReach[kind], func(r itemPlace) bool { return r.name == p.place.name })

				list := newInteractScan(interactCtx(user, room)).selectFor(&targetRule{name: `t-reach`, kind: kind}).list
				if stated {
					require.Len(t, list, 1, "%s: an item %s is listed", line, p.place.name)
					require.Equal(t, p.place.name, list[0].place)
				} else {
					require.Empty(t, list, "%s: an item %s is not listed", line, p.place.name)
				}

				told := strings.Join(runLine(t, user, line), "\n")
				require.NotEmpty(t, told, "premise: %s answers", line)
				found := !strings.Contains(told, "You aren't carrying") && !strings.Contains(told, "You don't have")
				require.Equal(t, stated || cmd.more == p.place.name, found, "%s with the item %s answered %q", line, p.place.name, told)
			}
		}
	}
	for _, p := range reachPlaces {
		it := items.New(testRationId)
		hold(p.place.name, it)
		_, _, found := user.Character.FindItemOrBagRef(it.ShorthandId())
		stated := slices.ContainsFunc(itemReach[tkIdentifiable], func(r itemPlace) bool { return r.name == p.place.name })
		require.Equal(t, stated, found, "identify and an item %s", p.place.name)
		require.Equal(t, stated, holdsAnItem(user.Character), "holdsAnItem and an item %s", p.place.name)
	}
}

// A stack held in several places is one button, named by the first place
// its list reads. Each tap sells from there, in the order itemReach states.
func TestInteract_SellTakesFromThePlaceItNames(t *testing.T) {
	user, room, hold := reachScene(t)
	hold(placePack, items.New(testSellItemId))
	c := user.Character
	c.PotionItems = []items.Item{items.New(testSellItemId)}
	c.ComponentItems = []items.Item{items.New(testSellItemId)}
	for _, place := range itemReach[tkDealable] {
		before := len(place.held(c))
		sell := interactItems(t, user, room, "shop", "sell")
		require.Len(t, sell, 1, "one pile")
		for _, it := range sell {
			want := map[string]string{placePack: ", 3 of them, the first in your pack",
				placeBandolier: ", 2 of them, the first in your bandolier", placeBag: "Sword, in your component bag"}[place.name]
			require.True(t, strings.HasSuffix(it.Aria, want), "%q ends %q", it.Aria, want)
			require.True(t, it.Holds(interactCtx(user, room)), "lit while a copy is left")
			runLine(t, user, it.Line)
			require.Len(t, place.held(c), before-1, "%s sold the copy %s", it.Line, place.name)
		}
	}
	require.NotContains(t, interactItems(t, user, room, "shop"), "sell", "nothing left to sell")
}

// Sell and Appraise show with only a bandolier or a component bag to deal
// from, and their buttons go stale with their pile. Offer reads the pack
// alone, as offer does.
func TestInteract_DealingFromTheBandolierAndTheBag(t *testing.T) {
	user, room, hold := reachScene(t)
	for _, place := range []string{placeBandolier, placeBag} {
		hold(place, items.New(testSellItemId))
		require.Equal(t, []string{"list", "sell", "buy", "appraise"}, keysOf(t, user, room, "shop"), place)
		for _, step := range []string{"sell", "appraise"} {
			sword := items.New(testSellItemId)
			hold(place, sword)
			_, pile := pileOf(user, sword)
			listed := interactItems(t, user, room, "shop", step)
			require.Len(t, listed, 1, "%s lists the one %s", step, place)
			for _, it := range listed {
				require.Equal(t, step+" "+pile, it.Line)
				require.True(t, it.Holds(interactCtx(user, room)))
				hold(``)
				require.False(t, it.Holds(interactCtx(user, room)), "%s: the pile has gone", it.Aria)
			}
		}
	}
}
```

- [ ] **Step 2: Run it**

Run: `go test ./internal/usercommands -run 'ItemReach|Interact_Sell|Dealing'`. Expected: a build failure naming `itemPlace`, `inPack` and `itemReach`.

- [ ] **Step 3: Sell's own lookup, exported**

```diff
diff --git a/internal/actions/sell.go b/internal/actions/sell.go
--- a/internal/actions/sell.go
+++ b/internal/actions/sell.go
@@ -170,5 +170,5 @@ func firstMerchantInRoom(room *rooms.Room) (*mobs.Mob, *shops.ShopInventory) {
 func sellNamed(seller Actor, room *rooms.Room, itemName string, quantity int) SellResult {
 	char := seller.GetCharacter()
-	probe, found := sellFindItemInChar(char, itemName)
+	probe, found := FindToSell(char, itemName)
 	if !found {
 		if seller.IsPlayer() {
@@ -183,5 +183,5 @@ func sellNamed(seller Actor, room *rooms.Room, itemName string, quantity int) Se
 		return SellResult{Reason: SellStopRejected}
 	}
-	// sellFindItemInChar prefers a copy that is not quest gear, so the probe
+	// FindToSell prefers a copy that is not quest gear, so the probe
 	// is quest gear only when every match is (#940).
 	if probe.IsQuestGiven() {
@@ -209,5 +209,5 @@ func sellNamed(seller Actor, room *rooms.Room, itemName string, quantity int) Se
 		soldId := probe.ItemId
 		soldBauble := probe.IsBauble()
-		if next, ok := sellFindItemInChar(char, itemName); ok {
+		if next, ok := FindToSell(char, itemName); ok {
 			// Only quest gear left (#940): `sell all cudgel` sold every
 			// other copy and keeps this one, as a completed sale.
@@ -305,5 +305,5 @@ func sellOneToMerchant(seller Actor, itemName string, room *rooms.Room,
 
 	char := seller.GetCharacter()
-	item, found := sellFindItemInChar(char, itemName)
+	item, found := FindToSell(char, itemName)
 	if !found {
 		return 0, SellStopNoItem
@@ -450,10 +450,12 @@ func notifySaleToQuests(seller Actor, item items.Item, mob *mobs.Mob) {
 }
 
-// sellFindItemInChar searches backpack → potions → components for a match.
+// FindToSell is the copy sell takes for name: it searches the backpack, the
+// bandolier, then the component bag. The touch deck's Sell press check reads
+// it too.
 // Each search prefers a copy that is not quest gear (#940,
 // characters.FindInBackpackToLetGo): `sell cudgel` with a bought cudgel and
 // the one a quest gave sells the bought one. Only when every copy is quest
 // gear does it come back, for QuoteSale to refuse.
-func sellFindItemInChar(char *characters.Character, name string) (items.Item, bool) {
+func FindToSell(char *characters.Character, name string) (items.Item, bool) {
 	item, found := char.FindInBackpackToLetGo(name)
 	if !found {
```

In `internal/actions/sell_find_handle_test.go`, rename the four calls to `FindToSell`.

- [ ] **Step 4: `itemReach` and the one loop**

```diff
diff --git a/internal/usercommands/touch_targets.go b/internal/usercommands/touch_targets.go
--- a/internal/usercommands/touch_targets.go
+++ b/internal/usercommands/touch_targets.go
@@ -39,4 +39,5 @@ import (
 	"sync"
 	"testing"
+	"time"
 
 	"github.com/GoMudEngine/GoMud/internal/actions"
@@ -73,5 +74,6 @@ const (
 	tkContainerContent                   // the items in container param, Ref the container, Holds inContainer
 	tkLock                               // the locks on containers and known exits
-	tkCarried                            // the backpack
+	tkCarried                            // the backpack (itemReach)
+	tkDealable                           // what a merchant can be shown: sold or appraised (itemReach; plan 3b-2b)
 	tkThrowable                          // actions.CarriedThrowables
 	tkIdentifiable                       // identify's pools
@@ -89,6 +91,42 @@ const (
 	placeStorage   = `in storage`
 	placeBandolier = `in your bandolier`
+	placeWorn      = `worn`
 )
 
+// itemPlace is one place a character holds items: its name, as an aria says
+// it, and what is there.
+type itemPlace struct {
+	name string
+	held func(c *characters.Character) []items.Item
+}
+
+// The places a character holds items (spec 3b section 3.2).
+var (
+	inPack      = itemPlace{placePack, func(c *characters.Character) []items.Item { return c.Items }}
+	inBandolier = itemPlace{placeBandolier, func(c *characters.Character) []items.Item { return c.PotionItems }}
+	inBag       = itemPlace{placeBag, func(c *characters.Character) []items.Item { return c.GetComponentBagContents() }}
+	onBody      = itemPlace{placeWorn, func(c *characters.Character) []items.Item { return c.GetAllWornItems() }}
+)
+
+// itemReach is the one statement of where each item list looks (spec 3b
+// section 3.2, "one reach per verb"), in the order its commands read the
+// places: a stack in two places is one pile, named by the first, which is
+// where the line takes from. (Identify's buttons name one item each, never a
+// pile, so its order is only the order they are listed in.)
+// TestItemReach_IsWhatEachCommandReaches runs every list's real commands in
+// every place, and identify's finder, so a place missing here, or one a
+// command does not reach, fails. Two lists say it themselves: Throw's is
+// actions.CarriedThrowables, and holdsAnItem reads identify's places with no
+// list built, since a face asks it each round (the same test holds it to
+// this table).
+var itemReach = map[targetKind][]itemPlace{
+	tkCarried:      {inPack},
+	tkDealable:     {inPack, inBandolier, inBag},
+	tkIdentifiable: {inPack, onBody, inBandolier, inBag},
+	tkStorable:     {inPack, inBag},
+	tkFood:         {inPack, inBandolier},
+	tkPotion:       {inBandolier, inPack},
+}
+
 // candKey is one candidate scan: a build scans each once.
 type candKey struct {
@@ -163,4 +201,5 @@ const (
 	holdsFood                          // eatsPile(key) on its pile: eat still finds an edible copy not gone bad (carriedPile.holds)
 	holdsPotion                        // quaffsPile(key) on its pile: quaff still finds a drinkable copy not already sustained (carriedPile.holds)
+	holdsDealable                      // dealsPile(key) on its pile: sell still finds a copy (carriedPile.holds)
 )
 
@@ -185,5 +224,5 @@ func (c candidate) holds() func(*buttons.Context) bool {
 		return inStorage(c.ref)
 	}
-	// holdsStorable, holdsFood and holdsPotion bind a pile, never one copy:
+	// holdsStorable, holdsFood, holdsPotion and holdsDealable bind a pile, never one copy:
 	// carriedPile.holds builds them from the pile's key.
 	return nil
@@ -225,7 +264,11 @@ const (
 )
 
-// ruleBackpack is the backpack: Give, Plant, Sell, Appraise and Offer list
-// it (plan 3d Task 4).
-var ruleBackpack = &targetRule{name: `backpack`, kind: tkCarried}
+// ruleBackpack is the backpack: Give, Plant and Offer list it (plan 3d Task
+// 4). ruleDealable is what Sell and Appraise list: the backpack, the
+// bandolier and the component bag (plan 3b-2b).
+var (
+	ruleBackpack = &targetRule{name: `backpack`, kind: tkCarried}
+	ruleDealable = &targetRule{name: `dealable`, kind: tkDealable}
+)
 
 // ruleStorable and ruleStored are Storage's Put in and Take out (touch
@@ -249,6 +292,6 @@ func containerContentRule(name string) *targetRule {
 }
 
-// Interact's rows (plan 3d Task 4). Give, Plant, Sell, Appraise and Offer
-// read ruleBackpack and ruleRecipient or ruleMark and build their own items
+// Interact's rows (plan 3d Task 4). Give, Plant and Offer read ruleBackpack,
+// Sell and Appraise ruleDealable, and Give and Plant ruleRecipient or ruleMark and build their own items
 // (P2: two picks, the caller's own aria).
 var (
@@ -933,18 +976,24 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 			}
 		}
-	case tkCarried:
-		// The backpack (Character.Items), where give, plant, sell, appraise
-		// and offer look for an ordinary item (give's potion hand-in for a
-		// topic goes through Talk, and sell also looks in the potion
-		// bandolier). An item with no spec is skipped, as a container's
-		// contents skip one: it has no name to show.
+	case tkCarried, tkDealable, tkIdentifiable, tkStorable, tkFood, tkPotion:
+		// What the player holds, in the places the kind's commands look
+		// (itemReach), of what they take (takesHeld). An item with no spec is
+		// skipped: it has no name to show. The commands' own finders cannot
+		// share this list (some interleave the places per filter), so the
+		// tests run the real commands both ways:
+		// TestItemReach_IsWhatEachCommandReaches and
+		// TestRecover_EachButtonTakesWhatItNames.
 		c := s.user.Character
-		for i := range c.Items {
-			it := &c.Items[i]
-			if !it.IsValid() {
-				continue
-			}
-			if !yield(candidate{ref: it.ShorthandId(), item: it, check: holdsCarries}) {
-				return
+		now, clock := util.GetRoundCount(), storageNow()
+		for _, place := range itemReach[k.kind] {
+			held := place.held(c)
+			for i := range held {
+				it := &held[i]
+				if !it.IsValid() || !s.takesHeld(k.kind, it, now, clock) {
+					continue
+				}
+				if !yield(candidate{ref: it.ShorthandId(), item: it, place: place.name, check: heldCheck(k.kind)}) {
+					return
+				}
 			}
 		}
@@ -959,17 +1008,4 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 			}
 		}
-	case tkIdentifiable:
-		// What identify can read: every item in the pools
-		// Character.FindItemOrBagRef, identify's own lookup, searches
-		// (identifyPools), each named by its ref.
-		for _, pool := range identifyPools(s.user.Character) {
-			for i := range pool {
-				if it := &pool[i]; it.IsValid() {
-					if !yield(candidate{ref: it.ShorthandId(), item: it, check: holdsFinds}) {
-						return
-					}
-				}
-			}
-		}
 	case tkWornSlot:
 		// The worn items an enchant of target type param may take, in the
@@ -988,25 +1024,4 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 			}
 		}
-	case tkStorable:
-		// What storage add stores (storageTakes), where it looks
-		// (storageFindAddable): the backpack, then the component bag. A hot
-		// stolen bauble (refused) and a quest's copy (faded, #940) are left
-		// out. An item with no spec is skipped, as tkCarried skips one.
-		c := s.user.Character
-		now := storageNow()
-		for _, pool := range []struct {
-			its   []items.Item
-			place string
-		}{{c.Items, placePack}, {c.ComponentItems, placeBag}} {
-			for i := range pool.its {
-				it := &pool.its[i]
-				if !it.IsValid() || !storageTakes(*it, s.room.Zone, now) {
-					continue
-				}
-				if !yield(candidate{ref: it.ShorthandId(), item: it, place: pool.place, check: holdsStorable}) {
-					return
-				}
-			}
-		}
 	case tkStored:
 		// Storage's slots in order, each named by its stored item's handle
@@ -1029,38 +1044,37 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 			}
 		}
+	}
+}
+
+// takesHeld reports whether the commands behind kind take it, a held item:
+// storage add by storageTakes (a hot stolen bauble, refused, and a quest's
+// copy, which would fade, #940, are left out), eat, drink and quaff by
+// recoverTakes; the rest take anything. now is the round and clock storage's
+// time (storageNow), read once a scan.
+func (s *interactScan) takesHeld(kind targetKind, it *items.Item, now uint64, clock time.Time) bool {
+	switch kind {
+	case tkStorable:
+		return storageTakes(*it, s.room.Zone, clock)
 	case tkFood, tkPotion:
-		// What eat and drink, or quaff, take (recoverTakes: actions.EatTakes,
-		// actions.QuaffTakes), in the order each command's lookup reads the
-		// places (actions.FindFood: the pack, then the bandolier;
-		// actions.FindPotion: the bandolier, then the pack), each with its
-		// place. A stack in both places is one pile named by the place read
-		// first (pilesOf, the first copy's place), which is where the line
-		// takes from. An item with no spec is skipped, as tkCarried skips
-		// one. The finders cannot share this pool list (they interleave the
-		// places per filter), so TestRecover_EachButtonTakesWhatItNames runs
-		// the real commands both ways: a drift in order or filter fails it.
-		c := s.user.Character
-		pools := []struct {
-			its   []items.Item
-			place string
-		}{{c.Items, placePack}, {c.PotionItems, placeBandolier}}
-		check := holdsFood
-		if k.kind == tkPotion {
-			pools[0], pools[1] = pools[1], pools[0]
-			check = holdsPotion
-		}
-		now := util.GetRoundCount()
-		for _, pool := range pools {
-			for i := range pool.its {
-				it := &pool.its[i]
-				if !it.IsValid() || !recoverTakes(c, *it, k.kind, now) {
-					continue
-				}
-				if !yield(candidate{ref: it.ShorthandId(), item: it, place: pool.place, check: check}) {
-					return
-				}
-			}
-		}
+		return recoverTakes(s.user.Character, *it, kind, now)
 	}
+	return true
+}
+
+// heldCheck is the press check a kind's held items are bound by.
+func heldCheck(kind targetKind) holdsCheck {
+	switch kind {
+	case tkDealable:
+		return holdsDealable
+	case tkIdentifiable:
+		return holdsFinds
+	case tkStorable:
+		return holdsStorable
+	case tkFood:
+		return holdsFood
+	case tkPotion:
+		return holdsPotion
+	}
+	return holdsCarries
 }
 
@@ -1324,6 +1338,5 @@ func (s *interactScan) corpseOf(ref string) *rooms.Corpse {
 // names is still in the presser's backpack. Disenchant binds its item
 // buttons to it, so a press after the item left the pack is refused as
-// stale; a stack's button (Give, Plant, Sell, Appraise, Offer) is bound by
-// carriesPile instead.
+// stale; a stack's button is bound by its pile instead (carriedPile.holds).
 func carries(ref string) func(*buttons.Context) bool {
 	return func(ctx *buttons.Context) bool {
@@ -1335,7 +1348,6 @@ func carries(ref string) func(*buttons.Context) bool {
 // the pile with stack key key is still in the presser's backpack, found as
 // the line will find it (FindInBackpack reads the pile ref,
-// items.PileRef), so the match is the finder's own. Sell, Appraise,
-// Offer, Give and Plant bind their stack buttons to it (pilesOf
-// ruleBackpack, carriedPile.holds).
+// items.PileRef), so the match is the finder's own. Offer, Give and Plant
+// bind their stack buttons to it (pilesOf ruleBackpack, carriedPile.holds).
 func carriesPile(key string) func(*buttons.Context) bool {
 	ref := items.PileRef(key)
@@ -1346,4 +1358,15 @@ func carriesPile(key string) func(*buttons.Context) bool {
 }
 
+// dealsPile is the press-time check for a Sell or Appraise button (B31): a
+// copy of the pile with stack key key is still in the pack, the bandolier or
+// the component bag, found as sell finds it (actions.FindToSell).
+func dealsPile(key string) func(*buttons.Context) bool {
+	ref := items.PileRef(key)
+	return func(ctx *buttons.Context) bool {
+		_, ok := actions.FindToSell(ctx.User.Character, ref)
+		return ok
+	}
+}
+
 // storesPile is the press-time check for a Put in button (B31): storage add
 // still stores a copy of the pile with stack key key, found as the line will
@@ -1417,5 +1440,5 @@ func poolHolds(pool []items.Item, ref string) bool {
 // finds in either pool the player carries one in: the backpack or the potion
 // bandolier (drink.go:221-233, throw.go findThrowItem). carries checks the
-// backpack only, where give, plant and sell look.
+// backpack only, where give, plant and offer look.
 func carriedAnywhere(ref string) func(*buttons.Context) bool {
 	return func(ctx *buttons.Context) bool {
@@ -1447,11 +1470,4 @@ func inContainer(name, ref string) func(*buttons.Context) bool {
 }
 
-// identifyPools are the item pools identify reads by ref
-// (Character.FindItemOrBagRef), in its order: the backpack, worn items, the
-// potion bandolier, the component bag.
-func identifyPools(c *characters.Character) [][]items.Item {
-	return [][]items.Item{c.Items, c.GetAllWornItems(), c.PotionItems, c.GetComponentBagContents()}
-}
-
 // holdsAnItem reports whether c holds anything identify could read, with no
 // list built for the pools a player most often holds in (the face asks it
```

- [ ] **Step 5: The shop's lists, a split stack's words, and the press check**

```diff
diff --git a/internal/usercommands/touch_interact_trade.go b/internal/usercommands/touch_interact_trade.go
--- a/internal/usercommands/touch_interact_trade.go
+++ b/internal/usercommands/touch_interact_trade.go
@@ -100,6 +100,7 @@ func shopItem(s *interactScan) (buttons.Item, bool) {
 // room), so no line names a merchant. Offer shows only with a merchant mob
 // here, offer's own gate (offer.go:40). Sell, Appraise and Offer list one
-// button per carried stack, each bound to its pile in the pack (carriesPile,
-// B31), and stay open after a press; each Buy row is bound to the dealer
+// button per stack, each bound to its pile (carriedPile.holds, B31), and stay
+// open after a press: Sell and Appraise what the merchant can be shown
+// (ruleDealable: the pack, the bandolier, the component bag), Offer the pack; each Buy row is bound to the dealer
 // (Ref, seen clearly).
 func shopLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
@@ -108,18 +109,18 @@ func shopLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
 		return buttons.LevelFace{}, false
 	}
-	carried := s.selectFor(ruleBackpack).list
 	offers := len(s.room.GetMobs(rooms.FindMerchant)) > 0
 	if len(rest) == 0 {
+		deals := s.countOf(ruleDealable.key()) > 0
 		lf := buttons.LevelFace{Items: []buttons.Item{{Key: `list`, Label: `List`, Aria: `List what is for sale`, Line: `list`}}}
-		if len(carried) > 0 {
+		if deals {
 			lf.Items = append(lf.Items, buttons.Item{Key: `sell`, Label: `Sell`, Opens: true, Sub: `sell`})
 		}
 		lf.Items = append(lf.Items, buttons.Item{Key: `buy`, Label: `Buy`, Aria: `Buy from ` + d.name, Ref: d.ref,
 			Need: messaging.SightFull, Opens: true, Sub: `buy`})
-		if len(carried) > 0 {
+		if deals {
 			lf.Items = append(lf.Items, buttons.Item{Key: `appraise`, Label: `Appraise`, Opens: true, Sub: `appraise`})
-			if offers {
-				lf.Items = append(lf.Items, buttons.Item{Key: `offer`, Label: `Offer`, Opens: true, Sub: `offer`})
-			}
+		}
+		if offers && s.countOf(ruleBackpack.key()) > 0 {
+			lf.Items = append(lf.Items, buttons.Item{Key: `offer`, Label: `Offer`, Opens: true, Sub: `offer`})
 		}
 		return lf, true
@@ -130,10 +131,14 @@ func shopLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
 	switch step := rest[0]; {
 	case step == `sell` || step == `appraise` || (step == `offer` && offers):
-		// One button per stack (pilesOf ruleBackpack), its line naming the
+		// One button per stack (pilesOf), its line naming the
 		// pile, and the level stays open after a press (rebuilt once the line
 		// ran), so selling three rations is three taps.
 		verb := map[string]string{`sell`: `Sell`, `appraise`: `Appraise`, `offer`: `Offer`}[step]
+		rule := ruleDealable
+		if step == `offer` {
+			rule = ruleBackpack
+		}
 		lf := buttons.LevelFace{Stay: true}
-		for _, p := range pilesOf(s, ruleBackpack) {
+		for _, p := range pilesOf(s, rule) {
 			it := s.pileItem(p, func(label string) string { return verb + ` ` + label })
 			it.Line = step + ` ` + p.ref()
diff --git a/internal/usercommands/touch_items.go b/internal/usercommands/touch_items.go
--- a/internal/usercommands/touch_items.go
+++ b/internal/usercommands/touch_items.go
@@ -2,4 +2,5 @@ package usercommands
 
 import (
+	"slices"
 	"strconv"
 
@@ -27,4 +28,5 @@ type carriedPile struct {
 	key   string
 	first candidate
+	split bool // copies in more than one place; first is the one a line takes
 }
 
@@ -49,5 +51,6 @@ func (p carriedPile) place() string {
 // holds is the pile's press check (B31): Put in's storesPile, Take out's
 // inStorage on the slot's handle, Eat or drink's eatsPile, Quaff's
-// quaffsPile, else carriesPile (a copy is still in the pack).
+// quaffsPile, Sell's and Appraise's dealsPile, else carriesPile (a copy is
+// still in the pack).
 func (p carriedPile) holds() func(*buttons.Context) bool {
 	switch p.first.check {
@@ -60,4 +63,6 @@ func (p carriedPile) holds() func(*buttons.Context) bool {
 	case holdsPotion:
 		return quaffsPile(p.key)
+	case holdsDealable:
+		return dealsPile(p.key)
 	}
 	return carriesPile(p.key)
@@ -67,6 +72,6 @@ func (p carriedPile) holds() func(*buttons.Context) bool {
 // items.Stacks with the player's spoiled test, the one stacking rule
 // inventory and the panel use, or for storage's slots (tkStored) one pile a
-// slot with the slot's count. Only a level's items call it (Sell, Appraise,
-// Offer, Give, Plant on ruleBackpack; Put in, Take out): the top build
+// slot with the slot's count. Only a level's items call it (Sell and Appraise
+// on ruleDealable; Offer, Give, Plant on ruleBackpack; Put in, Take out): the top build
 // counts its rules through the iterator and stacks nothing (the cost rule).
 func pilesOf(s *interactScan, r *targetRule) []carriedPile {
@@ -84,5 +89,7 @@ func pilesOf(s *interactScan, r *targetRule) []carriedPile {
 	}
 	for _, st := range items.Stacks(list, s.user.Character.SpoiledNow()) {
-		out = append(out, carriedPile{st: st, key: st.Key(), first: cands[st.Members[0]]})
+		p := carriedPile{st: st, key: st.Key(), first: cands[st.Members[0]]}
+		p.split = slices.ContainsFunc(st.Members, func(i int) bool { return cands[i].place != p.first.place })
+		out = append(out, p)
 	}
 	return out
@@ -101,5 +108,6 @@ func (s *interactScan) pileLabel(p carriedPile) string {
 // pileItem is the button for p with no line yet: its key, its label
 // (pileLabel), its face, an aria of action with the count and the place
-// ("Sell Trail Ration, 3 of them, in your pack"), and its press check
+// ("Sell Trail Ration, 3 of them, in your pack"; "3 of them, the first in
+// your pack" when they are not all there), and its press check
 // (carriedPile.holds).
 func (s *interactScan) pileItem(p carriedPile, action func(label string) string) buttons.Item {
@@ -107,5 +115,9 @@ func (s *interactScan) pileItem(p carriedPile, action func(label string) string)
 	aria := action(label) + `, ` + p.place()
 	if p.st.Count > 1 {
-		aria = action(label) + `, ` + strconv.Itoa(p.st.Count) + ` of them, ` + p.place()
+		where := p.place()
+		if p.split {
+			where = `the first ` + where
+		}
+		aria = action(label) + `, ` + strconv.Itoa(p.st.Count) + ` of them, ` + where
 	}
 	return buttons.Item{Key: p.key, Label: label, Aria: aria, Holds: p.holds(), Item: itemFace(s.user.UserId, p.st)}
diff --git a/internal/usercommands/touch_targets_guard_test.go b/internal/usercommands/touch_targets_guard_test.go
--- a/internal/usercommands/touch_targets_guard_test.go
+++ b/internal/usercommands/touch_targets_guard_test.go
@@ -53,4 +53,5 @@ var knownHoldsBuilders = map[string]string{
 	`hasNoun`:         `the room still has the noun, or the found hidden noun (3n)`,
 	`storesPile`:      `storage add still stores a copy of the pile, from the pack or the bag (Put in)`,
+	`dealsPile`:       `sell still finds a copy of the pile, from the pack, the bandolier or the bag (Sell, Appraise)`,
 	`inStorage`:       `storage still holds the slot the handle names (Take out)`,
 	// Plan 3b-1b: More > Recover and More > Companions.
```

- [ ] **Step 6: Re-record the deck and read the diff**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands -run TestTouchDeck_Golden`, then `git diff internal/usercommands/testdata`. Expected: four lines, `holds=carriesPile` to `holds=dealsPile`, and nothing else.

- [ ] **Step 7: Test and commit**

Run: `go test ./internal/usercommands ./internal/actions`. Expected: PASS.

```bash
git add internal/actions/sell.go internal/actions/sell_find_handle_test.go internal/usercommands/touch_targets.go internal/usercommands/touch_interact_trade.go internal/usercommands/touch_items.go internal/usercommands/touch_reach_test.go internal/usercommands/touch_targets_guard_test.go internal/usercommands/testdata/touch_deck_golden.txt
git commit -F - <<'EOF'
feat(touch): Sell and Appraise reach the bandolier and the bag (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 2: handles in salvage, look and take out (#1030)

- [ ] **Step 1: Create `internal/usercommands/item_handle_commands_test.go`**

```go
package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/require"
)

// #1030: salvage takes a carried item by handle and by pile ref, as it does
// by name, and still refuses a worn one.
func TestSalvage_ByHandleAndByPile(t *testing.T) {
	user, _, hold := reachScene(t)
	const scrapId = 90032
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: scrapId, Name: "Cracked Flask", NameSimple: "flask", Type: items.Object,
		SalvageReturns: []items.SalvageReturn{{ItemTag: "glass", Quantity: 1}}})
	for _, p := range reachPlaces {
		for _, form := range []string{"name", "handle", "pile"} {
			it := items.New(scrapId)
			hold(p.place.name, it)
			_, pile := pileOf(user, it)
			ref := map[string]string{"name": "flask", "handle": items.ItemHandleSigil + it.UUID.String(), "pile": pile}[form]
			told := strings.Join(runLine(t, user, "salvage "+ref), "\n")
			carried := p.place.name == placePack || p.place.name == placeBandolier
			require.Equal(t, carried, strings.Contains(told, "You begin carefully disassembling"), "%s by %s: %q", p.place.name, form, told)
			require.Equal(t, carried, !user.Character.IsFree(), "%s by %s: the work started", p.place.name, form)
			if p.place.name == placeWorn {
				require.Contains(t, told, "You need to remove that", "by %s", form)
			}
		}
	}
}

// look says where the item is in the same words however it was named. By
// handle it used to read "You look at the Trail Ration backpack:".
func TestLook_SaysWhereByHandleAsByName(t *testing.T) {
	user, _, hold := reachScene(t)
	for place, want := range map[string]string{
		placePack: "Trail Ration in your backpack:", placeBandolier: "Trail Ration in your bandolier:",
		placeWorn: "Trail Ration worn - light:", placeBag: "Trail Ration in your component bag:",
	} {
		it := items.New(testRationId)
		hold(place, it)
		_, pile := pileOf(user, it)
		refs := []string{items.ItemHandleSigil + it.UUID.String(), pile}
		if place != placeBag { // a name does not reach the bag
			refs = append(refs, "trail ration")
		}
		for _, ref := range refs {
			told := aimTagPattern.ReplaceAllString(strings.Join(runLine(t, user, "look "+ref), "\n"), "")
			require.Contains(t, told, want, "look %s", ref)
		}
	}
}

// A handle to a quest's copy salvages that copy, which crumbles at once as it
// does by name (owner ruling 2026-11-22); a pile ref to the bought copies
// never touches it.
func TestSalvage_AHandlePicksItsOwnCopy(t *testing.T) {
	user, _, hold := reachScene(t)
	const scrapId = 90032
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: scrapId, Name: "Cracked Flask", NameSimple: "flask", Type: items.Object,
		SalvageReturns: []items.SalvageReturn{{ItemTag: "glass", Quantity: 1}}})
	quest, bought := items.New(scrapId), items.New(scrapId)
	quest.QuestGiven = true
	hold(placePack, quest, bought)
	_, pile := pileOf(user, bought)
	runLine(t, user, "salvage "+pile)
	data, ok := user.Character.Activity.SalvagingData()
	require.True(t, ok, "the work started")
	require.Equal(t, bought.UUID.String(), data.ItemUuid, "on the bought copy")

	hold(placePack, bought, quest)
	runLine(t, user, "salvage "+items.ItemHandleSigil+quest.UUID.String())
	require.Equal(t, []items.Item{bought}, user.Character.Items, "the quest copy alone is gone")
}

// Take out by handle or by pile ref moves one copy, and no other, from the
// bandolier or the bag to the pack.
func TestGet_TakesByHandleAndByPile(t *testing.T) {
	user, _, hold := reachScene(t)
	c := user.Character
	ids := func(its []items.Item) (out []string) {
		for _, it := range its {
			out = append(out, it.UUID.String())
		}
		return out
	}
	for _, p := range reachPlaces {
		from := map[string]string{placeBandolier: "bandolier", placeBag: "bag"}[p.place.name]
		if from == "" {
			continue
		}
		one, two, quest := items.New(testTonicId), items.New(testTonicId), items.New(testTonicId)
		quest.QuestGiven = true
		_, pile := pileOf(user, one)
		for ref, took := range map[string]items.Item{pile: one, items.ItemHandleSigil + two.UUID.String(): two,
			items.ItemHandleSigil + quest.UUID.String(): quest} {
			hold(p.place.name, one, two, quest)
			line := "get " + ref + " from " + from
			left := slices.DeleteFunc(ids(p.place.held(c)), func(id string) bool { return id == took.UUID.String() })
			runLine(t, user, line)
			require.Equal(t, []string{took.UUID.String()}, ids(c.Items), "%s took its copy", line)
			require.Equal(t, left, ids(p.place.held(c)), "%s left the others", line)
		}
		hold(p.place.name, quest)
		told := strings.Join(runLine(t, user, "get "+pile+" from "+from), "\n")
		require.Contains(t, told, "You aren't carrying", "no copy of that pile is left")
		require.Len(t, p.place.held(c), 1, "and the quest's copy is never taken instead")
	}
}
```

- [ ] **Step 2: Run it**

Run: `go test ./internal/usercommands -run 'Salvage|Look_SaysWhere|TestGet_Takes'`. Expected: the new tests FAIL: salvage refuses every handle, look says "backpack", get says you aren't carrying it.

- [ ] **Step 3: The place names, and their tests**

```diff
diff --git a/internal/characters/inventory.go b/internal/characters/inventory.go
--- a/internal/characters/inventory.go
+++ b/internal/characters/inventory.go
@@ -548,6 +548,18 @@ func (c *Character) FindOnBody(itemName string) (items.Item, bool) {
 }
 
-// FindItem searches backpack and equipped items as a single pool for
-// disambiguation. Returns the item, a source description, and whether found.
+// The words FindItem says a carried item is in (its source), the same for a
+// name and for a handle: look prints them ("You look at the Firebomb in your
+// bandolier:") and salvage takes only an item in the first two.
+const (
+	InBackpack     = "in your backpack"
+	InBandolier    = "in your bandolier"
+	InComponentBag = "in your component bag"
+)
+
+// FindItem searches backpack, bandolier and equipped items as a single pool
+// for disambiguation. Returns the item, where it is (InBackpack and its
+// siblings, or the worn slot: "wielded", "worn - head"), and whether found. A
+// handle (items.ParseHandle) is read first, over the same pool and then the
+// component bag's contents, which a name never reaches.
 func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 	if itemName == "" {
@@ -555,32 +567,4 @@ func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 	}
 
-	// Handle-first: resolve an exact item instance by opaque handle (UUID)
-	// across all of the actor's OWN reachable collections (backpack, worn,
-	// bandolier, component-bag contents), or a copy of a pile
-	// (items.PileRef) in that order. Owner-scoped by construction.
-	if match, _, ok := c.handleMatch(itemName); ok {
-		for _, item := range c.Items {
-			if match(item) {
-				return item, "backpack", true
-			}
-		}
-		for _, item := range c.GetAllWornItems() {
-			if match(item) {
-				return item, "worn", true
-			}
-		}
-		for _, item := range c.PotionItems {
-			if match(item) {
-				return item, "bandolier", true
-			}
-		}
-		for _, item := range c.GetComponentBagContents() {
-			if match(item) {
-				return item, "components", true
-			}
-		}
-		return items.Item{}, "", false
-	}
-
 	// Build combined pool of all items with source labels
 	type candidate struct {
@@ -592,5 +576,5 @@ func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 	for _, item := range c.Items {
 		if item.ItemId > 0 {
-			pool = append(pool, candidate{item, "in your backpack"})
+			pool = append(pool, candidate{item, InBackpack})
 		}
 	}
@@ -598,5 +582,5 @@ func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 	for _, item := range c.PotionItems {
 		if item.ItemId > 0 {
-			pool = append(pool, candidate{item, "in your bandolier"})
+			pool = append(pool, candidate{item, InBandolier})
 		}
 	}
@@ -639,4 +623,18 @@ func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 	}
 
+	if match, _, ok := c.handleMatch(itemName); ok {
+		for _, held := range pool {
+			if match(held.item) {
+				return held.item, held.source, true
+			}
+		}
+		for _, item := range c.ComponentItems {
+			if match(item) {
+				return item, InComponentBag, true
+			}
+		}
+		return items.Item{}, "", false
+	}
+
 	// Extract items for FindMatchIn
 	poolItems := make([]items.Item, len(pool))
@@ -654,5 +652,5 @@ func (c *Character) FindItem(itemName string) (items.Item, string, bool) {
 			}
 		}
-		return "in your backpack"
+		return InBackpack
 	}
 
diff --git a/internal/characters/inventory_handle.go b/internal/characters/inventory_handle.go
--- a/internal/characters/inventory_handle.go
+++ b/internal/characters/inventory_handle.go
@@ -40,5 +40,5 @@ func (c *Character) FindItemOrBagRef(itemName string) (items.Item, string, bool)
 	}
 	if _, full := items.FindMatchIn(itemName, c.ComponentItems...); full.ItemId > 0 {
-		return full, "components", true
+		return full, InComponentBag, true
 	}
 	return items.Item{}, "", false
diff --git a/internal/characters/inventory_handle_test.go b/internal/characters/inventory_handle_test.go
--- a/internal/characters/inventory_handle_test.go
+++ b/internal/characters/inventory_handle_test.go
@@ -47,5 +47,5 @@ func TestFindItem_HandleResolvesExactInstance(t *testing.T) {
 		t.Fatalf("FindItem by handle: resolved item1, expected item2")
 	}
-	if src != "backpack" {
+	if src != InBackpack {
 		t.Fatalf("FindItem by handle: source = %q, want \"backpack\"", src)
 	}
@@ -85,11 +85,11 @@ func TestFindItem_HandleWornAndBandolierAndComponents(t *testing.T) {
 	c.Equipment.Weapon = worn
 
-	if got, src, found := c.FindItem(items.ItemHandleSigil + worn.UUID.String()); !found || got.UUID.String() != worn.UUID.String() || src != "worn" {
+	if got, src, found := c.FindItem(items.ItemHandleSigil + worn.UUID.String()); !found || got.UUID.String() != worn.UUID.String() || src != "wielded" {
 		t.Fatalf("worn handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
 	}
-	if got, src, found := c.FindItem(items.ItemHandleSigil + potion.UUID.String()); !found || got.UUID.String() != potion.UUID.String() || src != "bandolier" {
+	if got, src, found := c.FindItem(items.ItemHandleSigil + potion.UUID.String()); !found || got.UUID.String() != potion.UUID.String() || src != InBandolier {
 		t.Fatalf("bandolier handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
 	}
-	if got, src, found := c.FindItem(items.ItemHandleSigil + comp.UUID.String()); !found || got.UUID.String() != comp.UUID.String() || src != "components" {
+	if got, src, found := c.FindItem(items.ItemHandleSigil + comp.UUID.String()); !found || got.UUID.String() != comp.UUID.String() || src != InComponentBag {
 		t.Fatalf("components handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
 	}
@@ -155,5 +155,5 @@ func TestFindItemOrBagRef_TheBagByRefOnly(t *testing.T) {
 
 	got, src, found := c.FindItemOrBagRef(bagged.ShorthandId())
-	if !found || got.UUID != bagged.UUID || src != "components" {
+	if !found || got.UUID != bagged.UUID || src != InComponentBag {
 		t.Fatalf("by ref: found=%v src=%q uuid=%s, want the bag item", found, src, got.UUID)
 	}
@@ -191,5 +191,5 @@ func TestFindInComponents_APileRefAndTheOlderUUIDForm(t *testing.T) {
 		t.Fatalf("FindInComponentsWhere(@uuid) found %s: master never read a handle in the bag", got.UUID)
 	}
-	if got, src, found := c.FindItem(byUUID); !found || got.UUID != b.UUID || src != "components" {
+	if got, src, found := c.FindItem(byUUID); !found || got.UUID != b.UUID || src != InComponentBag {
 		t.Fatalf("FindItem(@uuid) = %v %q %s: it read the bag by handle on master", found, src, got.UUID)
 	}
diff --git a/internal/characters/inventory_pile_test.go b/internal/characters/inventory_pile_test.go
--- a/internal/characters/inventory_pile_test.go
+++ b/internal/characters/inventory_pile_test.go
@@ -28,5 +28,5 @@ func TestPileRef_FindsACopyOfItsOwnPile(t *testing.T) {
 		t.Fatalf("premise: two piles, two refs (%q)", boughtRef)
 	}
-	if got, src, ok := c.FindItem(boughtRef); !ok || got.UUID != bought1.UUID || src != "backpack" {
+	if got, src, ok := c.FindItem(boughtRef); !ok || got.UUID != bought1.UUID || src != InBackpack {
 		t.Fatalf("FindItem(bought pile) = %v %q %s, want the first bought copy", ok, src, got.UUID)
 	}
```

- [ ] **Step 4: Salvage reads them**

This also puts the two functions' comments back on their own functions.

```diff
diff --git a/internal/usercommands/salvage.go b/internal/usercommands/salvage.go
--- a/internal/usercommands/salvage.go
+++ b/internal/usercommands/salvage.go
@@ -6,4 +6,5 @@ import (
 
 	"github.com/GoMudEngine/GoMud/internal/actions"
+	"github.com/GoMudEngine/GoMud/internal/characters"
 	"github.com/GoMudEngine/GoMud/internal/configs"
 	"github.com/GoMudEngine/GoMud/internal/crafting"
@@ -222,17 +223,4 @@ func startCorpseSalvage(user *users.UserRecord, room *rooms.Room, corpse rooms.C
 // NOTE: Salvage resolution happens in hooks/NewRound_UserRoundTick.go resolveSalvage()
 
-// salvageableSource reports whether Character.FindItem's source label describes
-// an item the character is CARRYING rather than wearing or wielding.
-//
-// The labels come from Character.FindItem: "in your backpack", "in your
-// bandolier", and the equipment-slot names ("wielded", "offhand", "arm 3" to
-// "arm 6", and the wearable slots). Anything carried can be salvaged;
-// anything equipped must be removed first.
-//
-// ⚠️ The component bag is absent from this list because Character.FindItem does
-// not search c.ComponentItems at all -- a crafted is_component item auto-routed
-// there cannot even be NAMED by this command. That is a FindItem gap rather
-// than a salvage one, and it is filed separately; actions.salvageItem already
-// searches all three containers, so closing it there is enough.
 // boughtCopyFirst swaps a found quest copy (#940) for an ordinary copy of
 // the same item that one of the let-go lookups finds (a handle or an
@@ -252,9 +240,9 @@ func boughtCopyFirst(name string, found items.Item, finders ...func(string) (ite
 }
 
-func salvageableSource(source string) bool {
-	switch source {
-	case "in your backpack", "in your bandolier":
-		return true
-	}
-	return false
+// salvageableSource reports whether where, the place Character.FindItem says
+// an item is in, is one salvage takes from: the backpack or the bandolier. A
+// worn or wielded item must be removed first. The component bag is left out:
+// a name never reaches it (FindItem), so a handle does not either.
+func salvageableSource(where string) bool {
+	return where == characters.InBackpack || where == characters.InBandolier
 }
```

- [ ] **Step 5: Take out by handle or pile ref**

```diff
diff --git a/internal/items/handle.go b/internal/items/handle.go
--- a/internal/items/handle.go
+++ b/internal/items/handle.go
@@ -73,10 +73,11 @@ func (h Handle) Matches(itm Item, spoiled func(Item) bool) bool {
 }
 
-// FindHandleIn is the item of list the item handle s names, for a holder
-// with no spoiled test (storage, users.Storage.FindItem, whose slots the
-// touch deck's Take out names by "@<uuid>"). isHandle reports whether s is a
+// FindHandleIn is the item of list the item handle s names. spoiled is the
+// holder's spoiled test, nil for a holder with none (storage,
+// users.Storage.FindItem, whose slots the touch deck's Take out names by
+// "@<uuid>"), which then finds nothing by a pile ref (Matches). isHandle reports whether s is a
 // handle at all; when it is, the caller looks no further, so a handle is
-// never read as a name. A pile ref finds nothing here (Matches with nil).
-func FindHandleIn(s string, list []Item) (itm Item, found, isHandle bool) {
+// never read as a name.
+func FindHandleIn(s string, list []Item, spoiled func(Item) bool) (itm Item, found, isHandle bool) {
 	h, ok := ParseHandle(s)
 	if !ok {
@@ -84,5 +85,5 @@ func FindHandleIn(s string, list []Item) (itm Item, found, isHandle bool) {
 	}
 	for _, it := range list {
-		if h.Matches(it, nil) {
+		if h.Matches(it, spoiled) {
 			return it, true, true
 		}
diff --git a/internal/items/handle_test.go b/internal/items/handle_test.go
--- a/internal/items/handle_test.go
+++ b/internal/items/handle_test.go
@@ -43,11 +43,11 @@ func TestHandleMatches(t *testing.T) {
 	assert.False(t, pile.Matches(a, nil), "a holder with no spoiled test reads no pile")
 
-	got, found, isHandle := FindHandleIn(ItemHandleSigil+b.UUID.String(), []Item{a, b})
+	got, found, isHandle := FindHandleIn(ItemHandleSigil+b.UUID.String(), []Item{a, b}, nil)
 	assert.True(t, found && isHandle)
 	assert.Equal(t, b.UUID, got.UUID)
-	_, found, isHandle = FindHandleIn(PileRef(StackKey(a, false)), []Item{a, b})
+	_, found, isHandle = FindHandleIn(PileRef(StackKey(a, false)), []Item{a, b}, nil)
 	assert.True(t, isHandle)
 	assert.False(t, found, "storage reads no pile ref")
-	_, _, isHandle = FindHandleIn("widget", []Item{a, b})
+	_, _, isHandle = FindHandleIn("widget", []Item{a, b}, nil)
 	assert.False(t, isHandle)
 }
diff --git a/internal/usercommands/get.go b/internal/usercommands/get.go
--- a/internal/usercommands/get.go
+++ b/internal/usercommands/get.go
@@ -354,8 +354,13 @@ func Get(rest string, user *users.UserRecord, room *rooms.Room, flags events.Eve
 			}
 
-			closeMatch, exactMatch := items.FindMatchIn(rest, *sourceItems...)
-			foundItem := exactMatch
-			if foundItem.ItemId == 0 {
-				foundItem = closeMatch
+			// A handle (the touch deck's Take out names a pile) is that item
+			// and never falls through to a name.
+			foundItem, _, isHandle := items.FindHandleIn(rest, *sourceItems, user.Character.SpoiledNow())
+			if !isHandle {
+				closeMatch, exactMatch := items.FindMatchIn(rest, *sourceItems...)
+				foundItem = exactMatch
+				if foundItem.ItemId == 0 {
+					foundItem = closeMatch
+				}
 			}
 
diff --git a/internal/users/storage.go b/internal/users/storage.go
--- a/internal/users/storage.go
+++ b/internal/users/storage.go
@@ -77,5 +77,5 @@ func (s *Storage) FindItem(itemName string) (items.Item, bool) {
 	}
 
-	if itm, found, isHandle := items.FindHandleIn(itemName, reps); isHandle {
+	if itm, found, isHandle := items.FindHandleIn(itemName, reps, nil); isHandle {
 		return itm, found
 	}
```

- [ ] **Step 6: Test and commit**

Run: `go test ./internal/usercommands ./internal/characters ./internal/items ./internal/users`. Expected: PASS.

```bash
git add internal/characters/inventory.go internal/characters/inventory_handle.go internal/characters/inventory_handle_test.go internal/characters/inventory_pile_test.go internal/items/handle.go internal/items/handle_test.go internal/users/storage.go internal/usercommands/salvage.go internal/usercommands/get.go internal/usercommands/item_handle_commands_test.go
git commit -F - <<'EOF'
fix(items): salvage, look and take out read an item handle as they read a name (#1030)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 3: Throw

- [ ] **Step 1: Create `internal/usercommands/touch_throw_test.go`**

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// throwButton is Attack's Throw as the moves level shows it.
func throwButton(t *testing.T, user *users.UserRecord, room *rooms.Room) buttons.Item {
	t.Helper()
	it, ok := byKey(attackLevel(t, interactCtx(user, room), true))["throw"]
	require.True(t, ok, "premise: a flask is carried, so Throw is listed")
	return it
}

// Owner ruling 2026-12-09: Throw is lit only with someone to hit. Out of a
// fight that is someone the player can make out, so it never gives away a
// hidden creature or one in the dark.
func TestAttack_ThrowIsDimWithNobodyToHit(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.False(t, throwButton(t, user, room).Dim, "a creature in sight: lit")

	foe := mobs.GetInstance(100)
	hideForAmbushTest(t, &foe.Character)
	require.NotEmpty(t, stageThrowTargets(room), "premise: the throw would hit the hidden creature")
	require.True(t, throwButton(t, user, room).Dim, "a hidden creature is not given away")
	face, ok := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.True(t, face.Dim, "nothing else to do, so Attack is dim too")
}

func TestAttack_ThrowInTheDark(t *testing.T) {
	user, room := aimScene(t, aimDark)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.Equal(t, messaging.SightNone, interactCtx(user, room).Sight(), "premise: pitch dark")
	require.NotEmpty(t, stageThrowTargets(room), "premise: someone is here")
	require.True(t, throwButton(t, user, room).Dim, "dim out of a fight, as an area spell is")
	fight(t, user)
	require.False(t, throwButton(t, user, room).Dim, "lit in a fight, where the blast finds them")

	// A fight at range: the blast stays in this room.
	foe, here := mobs.GetInstance(100), room.RoomId
	room.RemoveMob(100)
	foe.Character.RoomId = here + 1
	t.Cleanup(func() { room.AddMob(100); foe.Character.RoomId = here })
	require.True(t, throwButton(t, user, room).Dim, "the one you fight is in another room")
}

// In the dark, where nobody is seen, either side of a fight lights Throw: a
// creature attacking you while you fight someone else, and one you fight that
// has not answered.
func TestAttack_ThrowKnowsEitherSideOfAFight(t *testing.T) {
	user, room := aimScene(t, aimDark)
	forgetDeck(t, user)
	throwableFlask(t, user)
	fightWith(t, user, state.ActorRef{UserId: 2})
	require.True(t, throwButton(t, user, room).Dim, "premise: only a player to fight")
	foe := state.ActorRef{MobInstanceId: 100}
	user.Character.CombatPhase.RecordInboundAttacker(foe)
	require.False(t, throwButton(t, user, room).Dim, "a creature attacks you")

	user.Character.CombatPhase = combatphase.NewMachine()
	fight(t, user)
	require.Empty(t, user.Character.Attackers(), "premise: it has not answered")
	require.False(t, throwButton(t, user, room).Dim, "you fight a creature")
}

// The special-move timer greys Throw as it does every move, whoever is here.
func TestAttack_ThrowIsDimDuringTheCooldown(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.False(t, throwButton(t, user, room).Dim, "premise: someone to hit")
	was := user.Character.Cooldowns
	t.Cleanup(func() { user.Character.Cooldowns = was })
	user.Character.Cooldowns = nil
	require.True(t, actions.ClaimSpecialMove(user.Character), "premise: the timer was free")
	require.True(t, throwButton(t, user, room).Dim)
}

// A throw strikes nobody protected, so one alone, though it fights you,
// leaves Throw dim.
func TestAttack_ThrowAtAProtectedCreatureIsDim(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	for _, id := range room.GetMobs() {
		m := mobs.GetInstance(id)
		was := m.PlayerAttackImmune
		t.Cleanup(func() { m.PlayerAttackImmune = was })
		m.PlayerAttackImmune = true
	}
	fight(t, user)
	require.Empty(t, stageThrowTargets(room), "premise: the throw would strike nobody")
	require.True(t, throwButton(t, user, room).Dim)
}

// In a fight with another player only, a throw has nobody to hit: it
// strikes creatures alone. A creature in plain sight lights Throw. A hidden
// one does not, nor does the other player's shape in the half dark, so the
// button never gives a hidden creature away.
func TestAttack_ThrowInAFightWithAPlayer(t *testing.T) {
	for _, band := range []aimBand{aimFull, aimShapes} {
		user, room := aimScene(t, band)
		forgetDeck(t, user)
		throwableFlask(t, user)
		fightWith(t, user, state.ActorRef{UserId: 2})
		require.Equal(t, band != aimFull, throwButton(t, user, room).Dim, "a creature seen clearly lights it, a shape does not")
		for _, id := range room.GetMobs() {
			hideForAmbushTest(t, &mobs.GetInstance(id).Character)
		}
		require.NotEmpty(t, stageThrowTargets(room), "premise: the throw would hit the hidden creature")
		require.True(t, throwButton(t, user, room).Dim, "a hidden creature is not given away")
	}
}
```

- [ ] **Step 2: Run it**

Run: `go test ./internal/usercommands -run 'Attack_Throw'`. Expected: FAIL: Throw is lit with nobody to hit.

- [ ] **Step 3: `throwCanLand`**

```diff
diff --git a/internal/usercommands/throw.go b/internal/usercommands/throw.go
--- a/internal/usercommands/throw.go
+++ b/internal/usercommands/throw.go
@@ -67,9 +67,15 @@ func revalidateThrowItem(char *characters.Character, snapshot items.Item, locati
 }
 
+// throwHits reports whether a throw strikes mob: a live creature
+// mobs.CheckPlayerHarm lets a player harm.
+func throwHits(mob *mobs.Mob) bool {
+	return mob != nil && !mobs.CheckPlayerHarm(mob).Blocked()
+}
+
 func stageThrowTargets(room *rooms.Room) []stagedThrowTarget {
 	targets := make([]stagedThrowTarget, 0)
 	for _, instanceID := range room.GetMobs(rooms.FindAll) {
 		mob := mobs.GetInstance(instanceID)
-		if mob == nil || mobs.CheckPlayerHarm(mob).Blocked() {
+		if !throwHits(mob) {
 			continue
 		}
@@ -84,5 +90,5 @@ func revalidateThrowTarget(room *rooms.Room, staged stagedThrowTarget, liveIDs m
 	}
 	mob := mobs.GetInstance(staged.instanceID)
-	if mob == nil || mob != staged.mob || mob.Character.RoomId != room.RoomId || mobs.CheckPlayerHarm(mob).Blocked() {
+	if !throwHits(mob) || mob != staged.mob || mob.Character.RoomId != room.RoomId {
 		return nil
 	}
diff --git a/internal/usercommands/touch_attack.go b/internal/usercommands/touch_attack.go
--- a/internal/usercommands/touch_attack.go
+++ b/internal/usercommands/touch_attack.go
@@ -8,4 +8,5 @@ import (
 	"github.com/GoMudEngine/GoMud/internal/configs"
 	"github.com/GoMudEngine/GoMud/internal/messaging"
+	"github.com/GoMudEngine/GoMud/internal/mobs"
 	"github.com/GoMudEngine/GoMud/internal/state"
 )
@@ -319,5 +320,6 @@ func (s *attackScan) movesLevel() (buttons.LevelFace, bool) {
 // selTapItem, since its shape is its own (P2: no long press). A move with
 // no rule (no aim) runs bare; throw opens the pick of what can be thrown
-// (S8). In a fight an aimed move named at its target (fire) reads its
+// (S8), and is dim with nobody to hit (throwCanLand). In a fight an aimed
+// move named at its target (fire) reads its
 // selection and names its default, the combat target, bound to it at full
 // sight (S7); a melee move reads none and runs bare, as typed it keeps the
@@ -328,6 +330,6 @@ func (s *attackScan) movesLevel() (buttons.LevelFace, bool) {
 // That reads a count of the list, never a selection, since a move cell's
 // face reads it each round (moveProvider.Face, P4). dim is the special-move
-// timer's (K7); the item is dim when either holds. A move with no rule and
-// throw never dim for want of a target.
+// timer's (K7); the item is dim when either holds. A move with no rule
+// never dims for want of a target.
 func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
 	it := buttons.Item{Key: m.Verb, Label: m.Label, Dim: dim, Line: m.Verb}
@@ -337,4 +339,5 @@ func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
 	case r.kind == tkThrowable:
 		it.Line, it.Opens, it.Sub = ``, true, m.Verb
+		it.Dim = dim || !s.throwCanLand()
 	case s.combat:
 		// Only a named move's default names anyone (dfCombatTargetNamed); a
@@ -354,4 +357,25 @@ func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
 }
 
+// throwCanLand reports whether the player knows of someone here a throw would
+// hit (owner ruling 2026-12-09: lit only with "a valid target to chuck it
+// at"), so a lit Throw never gives away a creature the player does not
+// see. Out of a fight it is the melee moves' rule, a figure made out at
+// shapes or better. In one it is the creature the player fights, or one
+// fighting them, that a throw strikes (throwHits), even in the dark; else a
+// creature seen clearly. Another player is never a target, and a shape that
+// may be one does not count in a fight.
+func (s *interactScan) throwCanLand() bool {
+	if !s.combat {
+		return s.countOf(foeKey) > 0
+	}
+	c := s.user.Character
+	for _, ref := range append([]state.ActorRef{c.CurrentCombatTarget()}, c.Attackers()...) {
+		if m := mobs.GetInstance(ref.MobInstanceId); throwHits(m) && m.Character.RoomId == s.room.RoomId {
+			return true
+		}
+	}
+	return s.countOf(candKey{kind: tkFoe, need: messaging.SightFull}) > 0
+}
+
 // aimNeed is the sight a move's target pick needs, read from the move
 // alone (its rule is built once, moveRules): full for fire (an aimed shot,
```

- [ ] **Step 4: Test and commit**

Run: `go test ./internal/usercommands`. Expected: PASS, and no change to the recorded deck.

```bash
git add internal/usercommands/throw.go internal/usercommands/touch_attack.go internal/usercommands/touch_throw_test.go
git commit -F - <<'EOF'
feat(touch): Throw dims with nobody to hit (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 4: prove the tests can fail

Break the code one line at a time, run the package tests, and put the line back by undoing that line. Each of these must fail a test:

- the Sell list without the bag
- the Sell list with worn items
- the Sell list reading the bag first
- the Give list with the bandolier
- the storage list without the bag
- the identify list without worn items
- food read from the bandolier first
- potions read from the pack first
- `takesHeld` ignored
- Sell buttons checked against the pack only
- no place on a button
- Offer listing what Sell lists
- Offer shown for a bag alone
- "backpack" for a handle
- "components" for the bag
- salvage refusing the bandolier
- salvage taking from the bag
- take out reading a handle as a name
- take out refusing a pile ref
- take out emptying the bandolier
- take out removing another copy
- Throw never dim for want of a target
- Throw ignoring the cooldown
- Throw in a fight lit by a shape
- Throw in a fight lit by a hidden creature
- Throw out of a fight lit by a hidden creature
- Throw ignoring the creature that fights you
- Throw lit by a foe in another room
- a throw counting protected creatures
- a split stack said to be all in one place
- identify's button ignoring the component bag
- Throw in a fight reading only the one you fight
- Throw in a fight reading only who fights you
- Appraise listing the pack alone

## Task 5: docs

- [ ] **Step 1: Apply**

```diff
diff --git a/docs/PATCH_NOTES.md b/docs/PATCH_NOTES.md
--- a/docs/PATCH_NOTES.md
+++ b/docs/PATCH_NOTES.md
@@ -1,4 +1,12 @@
 # DOGMud Patch Notes
 
+## 2026-12-19 (touch and items)
+
+- On the touch controls, Sell and Appraise at a shop now list what is in your
+  bandolier and component bag as well as your backpack.
+- Throw greys out when there is nobody here to hit.
+- Looking at something you carry from the inventory panel now says where it
+  is in plain words: in your backpack, not just backpack.
+
 ## 2026-12-19 (touch and bounties)
 
diff --git a/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md b/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
--- a/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
+++ b/docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md
@@ -320,9 +320,9 @@ three load-bearing rows re-read by hand):
 | throw | first | yes | no | no | `throw.go:48-54` |
 | appraise, look at | yes | yes | appraise yes; look by name no | yes | `appraise.go:59-64`; `look.go:356` |
-| salvage | yes | yes | no | refused ("remove that first") | `salvage.go:40-65, 254-259` (and #1030: by `@` handle every item is refused) |
+| salvage | yes | yes | no | refused ("remove that first") | `salvage.go:40-65, 254-259` (by `@` handle or pile ref too, since plan 3b-2b; #1030) |
 | get X from bandolier / bag | (the destination) | yes | yes | no | `get.go:321-383`; one item, straight to the pack; a preserved potion can rot and the player is told |
 
-The deck's own item lists today read the pack only for Give, Plant, Sell, Appraise and Offer
-(F16), though `sell` and `appraise` reach further.
+The deck's own item lists today read the pack only for Give, Plant and Offer, as those
+commands do. Sell and Appraise did too (F16) until plan 3b-2b.
 
 **Proposed actions by place** (an item shows only the actions that work for it):
@@ -341,12 +341,13 @@ in the room: Give (a person, a fourth level, R10), Sell and Appraise (a merchant
 Shop), Offer (a merchant; Interact > Shop > Offer), Plant (a mark). Those keep their Interact homes.
 
-Sell's item list in Interact widens to the bandolier and the bag, because `sell` already
-reaches them (F19); a preserved potion still meets `sell`'s own refusal. Giving a bandolier
+Sell's and Appraise's item lists in Interact widen to the bandolier and the bag (Appraise
+since plan 3b-2b), because `sell` and `appraise` already
+reach them (F19); a preserved potion still meets `sell`'s own refusal. Giving a bandolier
 potion to a friend is Take out, then Interact > Give: `give` stays pack only for players, as
 it is now.
 
 **One reach per verb:** which places a verb's deck list reads is stated once in
-`usercommands`, as `actions.CarriedThrowables` already does for Throw and `identifyPools`
-for Identify, and each list (Items, Recover's Quaff and Eat, Interact's Sell, Storage's Put
+`usercommands`, as `actions.CarriedThrowables` already does for Throw and `itemReach` (plan
+3b-2b) for the rest, and each list (Items, Recover's Quaff and Eat, Interact's Sell, Storage's Put
 in) reads that statement. A guard test drives each verb's real command against an item in
 each place the statement names, so the statement cannot drift from the command (the drift
@@ -365,7 +366,9 @@ but they are basically offensive potions. only needs to be lit if you have a val
 grenade-style potion available AND the cooldown is available AND you have a valid target to
 chuck it at"): a throwable carried (pack or bandolier), the shared special-move cooldown
-ready, and a creature in the room for the blast to hit (`throw.go:69-78`, the targets the
-command stages). Otherwise it is dim. This applies to Attack's Throw as built too, which
-today is "never dim for want of a target" (`touch_attack.go:330`). One helper says whether
+ready, and a creature in the room for the blast to hit (`stageThrowTargets`, the
+targets the command stages; out of a fight, plan 3b-2b, someone here the player can make out; in a
+fight, a creature fighting you or one you see clearly; so a lit Throw never gives away a
+hidden creature). Otherwise it is dim. This applies to Attack's Throw as built too
+(never dim for want of a target until plan 3b-2b). One helper, `throwCanLand`, says whether
 a throw can land; Attack's Throw and Items' Throw both call it.
 
@@ -451,5 +454,8 @@ do our due diligence."
 | `inventory`'s grouping | Three copies of one loop: pack and bandolier compare spoiled too, the component bag does not | One helper, taking "how to tell spoiled" (none for the bag); the text stays byte for byte | 3b-0 |
 | The Void's exit | `drift` (goes nowhere) | `start`, which runs Start | 3b-0 |
-| Attack's Throw on the deck | Never dim for want of a target | Dim with no creature here (owner ruling) | 3b-2 |
+| Attack's Throw on the deck | Never dim for want of a target | Dim with nobody you know of to hit (owner ruling; section 3.2 has the rule) | 3b-2b |
+| `salvage @<handle>` or a pile ref | Every item refused (#1030) | Works from the pack and the bandolier, as by name. No page sends it yet | 3b-2b |
+| `get @<handle>` or a pile ref `from bandolier` or `from bag` | "You aren't carrying" it | Takes that copy | 3b-2b |
+| The panel's Look on a carried item | "You look at the Trail Ration backpack:" | "You look at the Trail Ration in your backpack:", as by name | 3b-2b |
 | Typed dismiss with two companions of one name and no live creature | dismiss 2.<name> removed the first record (both have instance id 0) | It removes the record its name found (owner 2026-12-12: "yes, this fix is needed") | 3b-1b |
 | dismiss asks first | It acted at once | It asks a yes/no question that says what happens to the companion's gear; Yes dismisses, No or Enter keeps it; typed and on the buttons alike (owner 2026-12-12: "dismiss also destroys any gear on that companion, so we need to be cautious. B", then "Both ask") | 3b-1b |
diff --git a/internal/characters/context.md b/internal/characters/context.md
--- a/internal/characters/context.md
+++ b/internal/characters/context.md
@@ -606,5 +606,7 @@ starting with `items.ItemHandleSigil` ("@") is a handle, read only against
 the character's own items. Each handle-first finder tests items with the
 one `handleMatch`, and reads `@<uuid>` exactly as before the pile ref came:
-`FindItem` (pack, worn, bandolier, bag), `FindInBackpackWhere` (an exact
+`FindItem` (pack, bandolier, worn, bag; it says where in the same words for a
+handle as for a name, `InBackpack`, `InBandolier`, `InComponentBag` or the worn
+slot, #1030), `FindInBackpackWhere` (an exact
 pick bypasses keep), `FindInPotionsWhere` (keep applies), `FindOnBody`;
 `FindInComponentsWhere` reads only the pile ref. A pile ref names any copy,
diff --git a/internal/items/context.md b/internal/items/context.md
--- a/internal/items/context.md
+++ b/internal/items/context.md
@@ -1191,6 +1191,7 @@ handle: `@<uuid>` names one item, `@pile:<key>` (`PileRefPrefix`,
 reports either form. `Handle.Matches(itm, spoiled)` tests one item, spoiled
 being the holder's spoiled test (a holder with none, nil, reads no pile ref).
-`FindHandleIn(s, list)` is the lookup for a holder with no spoiled test
-(`users.Storage.FindItem`): a pile ref there is a handle that finds nothing.
+`FindHandleIn(s, list, spoiled)` is the lookup in one list: `get ... from`
+passes the character's spoiled test; storage (`users.Storage.FindItem`) has
+none and passes nil, so a pile ref there is a handle that finds nothing.
 The character's finders read it through `characters.(*Character).handleMatch`.
 
diff --git a/internal/usercommands/context.md b/internal/usercommands/context.md
--- a/internal/usercommands/context.md
+++ b/internal/usercommands/context.md
@@ -1408,5 +1408,6 @@ candidates), `def` (the default, or nil) and `bare` (the tap sends the bare
 line). Rules are package vars (`ruleTalk`, `ruleConsider`, `ruleLook`,
 `ruleGet`, `ruleLoot`, `ruleCorpse`, `ruleContainer`, `ruleLock`,
-`ruleRecipient`, `ruleMark`, `ruleFollow`, `ruleInvite`, `ruleDisenchant`, `ruleBackpack`, `ruleAttack`,
+`ruleRecipient`, `ruleMark`, `ruleFollow`, `ruleInvite`, `ruleDisenchant`, `ruleBackpack`,
+`ruleDealable`, `ruleAttack`,
 `ruleSwitch`, `ruleTaunt`) or built by a constructor for a family
 (`spellRule`, `moveRule` over `moveRules`, `enchantRule`,
@@ -1444,6 +1445,13 @@ line). Rules are package vars (`ruleTalk`, `ruleConsider`, `ruleLook`,
 - `tkLock`: the locks on visible containers and known exits (`lockTarget`).
 - `tkCarried`: the backpack.
+- `tkDealable`: what a merchant can be shown, sold or appraised: the pack, the
+  bandolier, then the component bag (`ruleDealable`, plan 3b-2b).
 - `tkThrowable`: `actions.CarriedThrowables`.
-- `tkIdentifiable`: identify's pools (`identifyPools`).
+- `tkIdentifiable`: what identify reads, in every place. Where `tkCarried`,
+  `tkDealable`, `tkIdentifiable`, `tkStorable`, `tkFood` and `tkPotion` look is
+  stated once, in `itemReach` (an `itemPlace` is a name and what is held
+  there); `takesHeld` is what each takes and `heldCheck` its press check. To
+  add an item list, add its row there and its commands to `reachCommands`
+  (`touch_reach_test.go`), which runs them in every place.
 - `tkWornSlot`: the worn items an enchant of target type `param` may take
   (`buildSlotCandidates`).
@@ -1566,7 +1574,11 @@ These register providers beside their commands, as Interact does.
   its sight (`countOf` zero, so pitch dark too) is dim and presses bare,
   refused as typed (owner report 2026-12-07 under the 12-05 ruling, P6). A
-  move with no rule (venom-coat, cocoon) and Throw never dim for it. Every
+  move with no rule (venom-coat, cocoon) never dims for it. Throw dims with
+  nobody to hit (`throwCanLand`, plan 3b-2b): out of a fight nobody the
+  player makes out (`tkFoe`'s list, so a lit Throw never gives away a hidden
+  creature), in one no creature the blast would strike (`throwHits`,
+  `throw.go`) that fights them, or that they see clearly. Every
   move cell and moves level item also dims while the special-move timer runs
-  (K7); in a fight only the timer dims them.
+  (K7); in a fight only the timer dims them, and Throw with nobody to hit.
 - `touch_combat_context.go`: `contextProvider` (the three contextual cells,
   kind `contextual`): `planContext` ranks Cancel, Taunt, Assist and a healing
@@ -1666,5 +1678,5 @@ These register providers beside their commands, as Interact does.
   `raiseTakes` accepts (`actions.FindRaiseCorpse` by `corpse!<serial>`) for
   a raise, every pool identify reads by ref (`Character.FindItemOrBagRef`,
-  the component bag included, owner ruling 2026-12-05: `identifyPools`) for
+  the component bag included, owner ruling 2026-12-05: `itemReach`) for
   identify. In `touch_cast.go`: `spellTap` is a spell button's tap and reads
   the iterator only (`oneHostileRef`, `countOf`, `oneRaisable`,
@@ -1707,7 +1719,7 @@ labels (`actions.VisibleLabels`).
 | `touch_interact_floor.go` | get, loot, corpse and container (`ruleGet`, `ruleLoot`, `ruleCorpse`, `ruleContainer`): `creatureCorpse` (below clear sight every corpse reads alike and gets a creature corpse's rows, B41), `lootable`, `corpseActions`, `containerContents` |
 | `touch_interact_locks.go` | open, give, steal and plant (`ruleLock`, `ruleBackpack`, `ruleRecipient`, `ruleMark`): `lockActions` (Unlock, Pick lock with `findLockpicks`, Lock, Defuse with `actions.DefuseMinRank` and `actions.FindDisarmKit`; Open lists the lock first, then its verbs), `quoteName`, `thief` |
-| `touch_items.go` | the carried stacks (touch 3b-0a): `itemFace` (the one place a deck item face is built: the panel icon's name, type and subtype, the count, `Stack.Mark`), `pilesOf(s, rule)` (a rule's candidates by `items.Stacks` with `SpoiledNow`, or for storage's slots, `tkStored`, one pile a slot with its count; called only where a level's items are made, so the top build stacks nothing), `carriedPile` (its key is `items.Stack.Key`, the panel tile's key too, or a slot's stored UUID; `ref` is `items.PileRef`; `place` the first copy's place, "in your pack" by default; `holds` is `carriesPile`, `storesPile` for Put in, `inStorage` for Take out, `eatsPile` for Eat or drink, `quaffsPile` for Quaff), `pileLabel` (`targetLabel` plus inventory's marks by `markedListName`: "Iron Sword (quest gear)") and `pileItem` (key, label, face, an aria with the count and the place, `carriedPile.holds`). Storage's Put in and Take out (touch 3b-0a Task 8) list piles the same way. Sell, Appraise and Offer list one button per stack; Give's stack pick opens by the stack key; Plant lists the stacks under a mark. Every level whose press runs a pile's line stays open after a press (Sell, Appraise, Offer, Give's people under a pile, Plant's stacks under a mark), so pressing again acts on another copy. Every such line names the pile ("sell @pile:<key>"), so a copy is chosen when the line runs and two quick taps act on two copies, as typing twice would (owner ruling 2026-12-10). Disenchant stays one button per item (`ruleDisenchant`, `carries`) |
+| `touch_items.go` | the carried stacks (touch 3b-0a): `itemFace` (the one place a deck item face is built: the panel icon's name, type and subtype, the count, `Stack.Mark`), `pilesOf(s, rule)` (a rule's candidates by `items.Stacks` with `SpoiledNow`, or for storage's slots, `tkStored`, one pile a slot with its count; called only where a level's items are made, so the top build stacks nothing), `carriedPile` (its key is `items.Stack.Key`, the panel tile's key too, or a slot's stored UUID; `ref` is `items.PileRef`; `place` the first copy's place, "in your pack" by default; `holds` is `carriesPile`, `dealsPile` for Sell and Appraise, `storesPile` for Put in, `inStorage` for Take out, `eatsPile` for Eat or drink, `quaffsPile` for Quaff), `pileLabel` (`targetLabel` plus inventory's marks by `markedListName`: "Iron Sword (quest gear)") and `pileItem` (key, label, face, an aria with the count and the place, `carriedPile.holds`). Storage's Put in and Take out (touch 3b-0a Task 8) list piles the same way. Sell, Appraise and Offer list one button per stack, Sell and Appraise from the pack, the bandolier and the component bag (`ruleDealable`), Offer from the pack; Give's stack pick opens by the stack key; Plant lists the stacks under a mark. Every level whose press runs a pile's line stays open after a press (Sell, Appraise, Offer, Give's people under a pile, Plant's stacks under a mark), so pressing again acts on another copy. Every such line names the pile ("sell @pile:<key>"), so a copy is chosen when the line runs and two quick taps act on two copies, as typing twice would (owner ruling 2026-12-10). Disenchant stays one button per item (`ruleDisenchant`, `carries`) |
 | `touch_interact_trade.go` | shop, bank, storage, craft and forage: `shopShown` (sends nothing, unlike `actions.RefuseIfShopClosed`), `merchantsHere`, `dealer` (the room's one merchant mob, owner ruling R23; none when any merchant here is not clearly seen), `recipeItems`, `recipeHolds`, `lastCraftHere`, `craftLevel` (Disenchant's items by `ruleDisenchant`; an enchant's slot pick, `slotPickOpens` and `slotLevel` over `enchantRule`), `storageLevel` (List, Stow, Put in over `ruleStorable` with lines "storage add @pile:<key>", Take out over `ruleStored` with lines "storage remove @<uuid>"; both stay open), `actions.ForageableBiome` |
-| `touch_targets.go` | the target selector (plan 3d; see "Targets: start here" above): the rules, `selectFor`, `eachCandidate` and the face reads (`countOf`, `listed`, `oneHostileRef`, `oneRaisable`), the item helpers (`selTapItem`, `selPickItems`, `selPickLevel`, `offersMore`), `cellKey` (an item keeps its cell by ref, but a figure seen only as a shape by its `Figure #N` label, so a cell never relabels in a way that tells a player from a creature, B40), the press-time checks `carries`, `carriedAnywhere`, `findsItem` and `inContainer` over `poolHolds`, `carriesPile` (a stack button's: a copy of its pile is still in the pack, found by `FindInBackpack` reading the pile ref), `storesPile` (Put in's: storage add still stores a copy of its pile, through `storageFindAddable` and `storageTakes`), `inStorage` (Take out's: `Storage.FindItem` still finds its slot's handle), Recover's food and potions (plan 3b-1b: kinds `tkFood` and `tkPotion`, rules `ruleFood` and `rulePotion`, listed with a place each, `placePack` or `placeBandolier`, in the finder's own order: the pack then the bandolier for food, the bandolier then the pack for potions; `recoverTakes` is what the command takes, `actions.EatTakes` or `actions.QuaffTakes`; the press checks `eatsPile` and `quaffsPile` find the pile as the line will, through `actions.FindFood` and `actions.FindPotion`), and `wornHolds` and `bothHold` for the enchant slot pick, `lockTarget` and `holdsKey` (over `keyFor`, the test unlock and lock use), and the spell targets; the room nouns in Look's list (3n: `nounCandidate`, `namedFigures`, `hasNoun`) |
+| `touch_targets.go` | the target selector (plan 3d; see "Targets: start here" above): the rules, `selectFor`, `eachCandidate` and the face reads (`countOf`, `listed`, `oneHostileRef`, `oneRaisable`), the item helpers (`selTapItem`, `selPickItems`, `selPickLevel`, `offersMore`), `cellKey` (an item keeps its cell by ref, but a figure seen only as a shape by its `Figure #N` label, so a cell never relabels in a way that tells a player from a creature, B40), the press-time checks `carries`, `carriedAnywhere`, `findsItem` and `inContainer` over `poolHolds`, `carriesPile` (a stack button's: a copy of its pile is still in the pack, found by `FindInBackpack` reading the pile ref), `dealsPile` (Sell's and Appraise's: `actions.FindToSell` still finds a copy), `storesPile` (Put in's: storage add still stores a copy of its pile, through `storageFindAddable` and `storageTakes`), `inStorage` (Take out's: `Storage.FindItem` still finds its slot's handle), Recover's food and potions (plan 3b-1b: kinds `tkFood` and `tkPotion`, rules `ruleFood` and `rulePotion`, listed with a place each, `placePack` or `placeBandolier`, in the finder's own order: the pack then the bandolier for food, the bandolier then the pack for potions; `recoverTakes` is what the command takes, `actions.EatTakes` or `actions.QuaffTakes`; the press checks `eatsPile` and `quaffsPile` find the pile as the line will, through `actions.FindFood` and `actions.FindPotion`), and `wornHolds` and `bothHold` for the enchant slot pick, `lockTarget` and `holdsKey` (over `keyFor`, the test unlock and lock use), and the spell targets; the room nouns in Look's list (3n: `nounCandidate`, `namedFigures`, `hasNoun`) |
 
 ### Menus of one option (#1044)
```

`docs/README.md` gets one row for this plan. The coverage guard's `touchPlansBuilt` needs no change: no coverage row waits for 3b-2b.

## Task 6: checks and shipping

- [ ] `gofmt -l internal modules`, `go build ./...`, `go vet ./...`, `bash tools/lint.sh`, `go test ./...` (report its own exit code)
- [ ] The isolated boot check (`dogmud-shipping` skill)
- [ ] The item sanity check, spec section 6a items 1 to 3, typed and through the panel's menu
- [ ] The page at phone size, upright and sideways
- [ ] A skeptics review of the finished work (CAR), logged in its feedback file
- [ ] The hands-on below, then the PR ("Part of #779"), merge once green, comment on #779, close #1030

## Hands-on steps (phone, ordinary play)

Make a new character and play to Pothole Coulee. Stitcher Bex (the Patch-Tent) sells a Component Pouch and thread. Herbalist Birna (the Sheltered Pool) gives a Firebomb when you take her quest Wade the Marsh, after the one before it.

1. At Bex's, buy a Component Pouch, wear it, and buy some thread. The thread goes into the pouch.
2. Tap Interact > Shop > Sell. The thread is listed. Sell one.
3. Tap Appraise. The same things are listed.
4. In the inventory panel, tap an item in your pack and choose Look. It says "in your backpack".
5. Carrying Birna's Firebomb, hold Attack in a room with nobody else: Throw is grey. Walk to a room with a creature you can fight: Throw is lit.
