package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/refusal"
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
	was, stored, wasRoomItems, wasStash := *c, room.IsStorage, slices.Clone(room.Items), slices.Clone(room.Stash)
	t.Cleanup(func() {
		c.Items, c.PotionItems, c.ComponentItems = was.Items, was.PotionItems, was.ComponentItems
		c.Equipment, c.Gold, c.Activity = was.Equipment, was.Gold, was.Activity
		c.SetSkill(string(skills.Skullduggery), 0)
		room.IsStorage = stored
		room.Items, room.Stash = wasRoomItems, wasStash
	})
	room.IsStorage = true
	c.SetSkill(string(skills.Skullduggery), 3)
	return user, room, func(place string, its ...items.Item) {
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment = nil, nil, nil, characters.Worn{}
		room.Items, room.Stash = slices.Clone(wasRoomItems), slices.Clone(wasStash)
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
// send them, and what they act on. line is the command's line for an item
// in place p, "" when no line of the command names that place (Take out's
// get names its place); more names a place the command also reaches that
// its list leaves out on purpose.
var reachCommands = map[targetKind][]struct {
	line func(ref string, p itemPlace) string
	item int
	more string
}{
	tkCarried: {
		{line: func(ref string, _ itemPlace) string { return `give ` + ref + ` #100` }, item: testRationId},
		{line: func(ref string, _ itemPlace) string { return `plant ` + ref + ` #100` }, item: testRationId},
		{line: func(ref string, _ itemPlace) string { return `offer ` + ref }, item: testRationId},
		{line: func(ref string, _ itemPlace) string { return `equip ` + ref }, item: heldBracerId},
		{line: func(ref string, _ itemPlace) string { return `use ` + ref }, item: heldWhetId},
		{line: func(ref string, _ itemPlace) string { return `read ` + ref }, item: heldLetterId},
		{line: func(ref string, _ itemPlace) string { return `drop ` + ref }, item: testRationId},
		{line: func(ref string, _ itemPlace) string { return `stash ` + ref }, item: testRationId},
	},
	tkDealable: {
		{line: func(ref string, _ itemPlace) string { return `sell ` + ref }, item: testRationId},
		// A worn thing can be appraised by typing. The list keeps to what
		// Sell shows beside it.
		{line: func(ref string, _ itemPlace) string { return `appraise ` + ref }, item: testRationId, more: placeWorn},
	},
	tkStorable: {{line: func(ref string, _ itemPlace) string { return `storage add ` + ref }, item: testRationId}},
	tkFood:     {{line: func(ref string, _ itemPlace) string { return `eat ` + ref }, item: testRationId}},
	tkPotion:   {{line: func(ref string, _ itemPlace) string { return `quaff ` + ref }, item: testTonicId}},
	// Items (plan 3b-2c), whose actions read these rows (touch_held.go's
	// heldActions): Look at reads the carried row and the worn row together
	// (look reaches the worn slots too, the worn row's own list), Remove the
	// worn row, Take out its own. What each item offers is
	// TestItems_ActionsByPlace's.
	tkHeld: {{line: func(ref string, _ itemPlace) string { return `look ` + ref }, item: testRationId, more: placeWorn}},
	tkWorn: {{line: func(ref string, _ itemPlace) string { return `remove ` + ref }, item: testRationId}},
	tkTakeOut: {{line: func(ref string, p itemPlace) string {
		if p.from == `` {
			return ``
		}
		return `get ` + ref + ` from ` + p.from
	}, item: testRationId}},
}

// reachFound reports whether told, a command's answer, found its item:
// none of the not-found refusals (carrying, wearing, having, here).
func reachFound(told string) bool {
	for _, miss := range []string{"You aren't carrying", "You don't have", "You aren't wearing", refusal.NotHereThingLine} {
		if strings.Contains(told, miss) {
			return false
		}
	}
	return true
}

// TestItemReach_IsWhatEachCommandReaches: each list's statement (itemReach)
// names exactly the places its real commands find a pile in, so neither can
// drift from the other, and the list shows the pile in each of them, named
// by that place.
func TestItemReach_IsWhatEachCommandReaches(t *testing.T) {
	user, room, hold := reachScene(t)
	registerHeldItems()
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
				if kind == tkWorn {
					// Items sends a worn item's @<uuid> handle (heldPile.ref).
					ref = items.ItemHandleSigil + it.UUID.String()
				}
				line := cmd.line(ref, p.place)
				stated := slices.ContainsFunc(itemReach[kind], func(r itemPlace) bool { return r.name == p.place.name })
				if line == `` {
					require.False(t, stated, "kind %d states %s, which no line of its command names", kind, p.place.name)
					continue
				}

				list := newInteractScan(interactCtx(user, room)).selectFor(&targetRule{name: `t-reach`, kind: kind}).list
				if stated {
					require.Len(t, list, 1, "%s: an item %s is listed", line, p.place.name)
					require.Equal(t, p.place.name, list[0].place)
				} else {
					require.Empty(t, list, "%s: an item %s is not listed", line, p.place.name)
				}

				told := strings.Join(runLine(t, user, line), "\n")
				require.NotEmpty(t, told, "premise: %s answers", line)
				found := reachFound(told)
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
		require.Equal(t, stated, holdsHeldItem(user.Character), "holdsHeldItem and an item %s", p.place.name)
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
				placeBandolier: ", 2 of them, the first in your bandolier", placeBag: `Sword</ansi>, in your component bag`}[place.name]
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
