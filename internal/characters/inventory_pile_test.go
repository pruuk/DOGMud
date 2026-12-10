package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// pileRefOf is the pile ref of itm's stack as c sees it (SpoiledNow).
func pileRefOf(c *Character, itm items.Item) string {
	return items.PileRef(items.StackKey(itm, c.SpoiledNow()(itm)))
}

// A pile ref finds a copy of its own pile, the first in the finder's order,
// and still finds one when that copy has gone (owner ruling 2026-12-10). A
// quest pile and a bought pile of one item, same name, each find their own
// copies: by FindItem, FindInBackpack and the let-go finder, which would
// otherwise trade a quest copy for an ordinary one (#940).
func TestPileRef_FindsACopyOfItsOwnPile(t *testing.T) {
	registerHandleTestSpec(t)
	bought1, bought2 := items.New(testHandleItemId), items.New(testHandleItemId)
	quest := items.New(testHandleItemId)
	quest.QuestGiven = true
	c := &Character{Items: []items.Item{quest, bought1, bought2}}

	boughtRef, questRef := pileRefOf(c, bought1), pileRefOf(c, quest)
	if boughtRef == questRef {
		t.Fatalf("premise: two piles, two refs (%q)", boughtRef)
	}
	if got, src, ok := c.FindItem(boughtRef); !ok || got.UUID != bought1.UUID || src != "backpack" {
		t.Fatalf("FindItem(bought pile) = %v %q %s, want the first bought copy", ok, src, got.UUID)
	}
	if got, ok := c.FindInBackpack(questRef); !ok || got.UUID != quest.UUID {
		t.Fatalf("FindInBackpack(quest pile) = %v %s, want the quest copy", ok, got.UUID)
	}
	if got, ok := c.FindInBackpackToLetGo(questRef); !ok || got.UUID != quest.UUID {
		t.Fatalf("FindInBackpackToLetGo(quest pile) = %v %s: a pile ref is an explicit pick, never traded", ok, got.UUID)
	}
	if got, ok := c.FindInBackpackToLetGo(boughtRef); !ok || got.UUID != bought1.UUID {
		t.Fatalf("FindInBackpackToLetGo(bought pile) = %v %s, want a bought copy", ok, got.UUID)
	}

	// The first bought copy leaves: the same ref finds the next one.
	c.Items = []items.Item{quest, bought2}
	if got, ok := c.FindInBackpack(boughtRef); !ok || got.UUID != bought2.UUID {
		t.Fatalf("after the first copy left: %v %s, want the second bought copy", ok, got.UUID)
	}
	// The pile gone: refused, and the other pile is never taken instead.
	c.Items = []items.Item{quest}
	if got, ok := c.FindInBackpack(boughtRef); ok {
		t.Fatalf("the bought pile is gone, yet the ref found %s", got.UUID)
	}
	if _, _, ok := c.FindItem(boughtRef); ok {
		t.Fatalf("FindItem: the bought pile is gone")
	}
}

// The turned split needs the holder's spoiled test: a turned salve's pile
// ref finds the turned one, and a fresh salve's pile ref the fresh one, from
// the bandolier as from the pack.
func TestPileRef_TheTurnedSplitIsTheHolders(t *testing.T) {
	vtSeed(t)
	c := vtWearer(t, vtPlainBandId)
	c.SetSkill("alchemy", 6)
	old := items.New(vtSalveId)
	old.CraftedRound = vtNow - 30000
	fresh := items.New(vtSalveId)
	fresh.CraftedRound = vtNow - 10
	if !c.SpoiledNow()(old) || c.SpoiledNow()(fresh) {
		t.Fatalf("premise: the old salve reads turned, the fresh one does not")
	}
	c.PotionItems = []items.Item{fresh, old}
	if got, ok := c.FindInPotions(pileRefOf(c, old)); !ok || got.UUID != old.UUID {
		t.Fatalf("turned pile: %v %s, want the old salve", ok, got.UUID)
	}
	if got, ok := c.FindInPotions(pileRefOf(c, fresh)); !ok || got.UUID != fresh.UUID {
		t.Fatalf("fresh pile: %v %s, want the fresh salve", ok, got.UUID)
	}
}

// A pile ref names any copy, so a finder's keep filter picks among them: the
// first copy fails keep and the second passes, and the pile finds the
// second (review A-006; storage add's cool filter passes over a hot copy so).
// An exact "@<uuid>" pick still bypasses the filter, as on master.
func TestPileRef_KeepPicksAmongThePilesCopies(t *testing.T) {
	registerHandleTestSpec(t)
	a, b := items.New(testHandleItemId), items.New(testHandleItemId)
	c := &Character{Items: []items.Item{a, b}}
	pile := pileRefOf(c, a)
	if pile != pileRefOf(c, b) {
		t.Fatalf("premise: one pile")
	}
	notA := func(i items.Item) bool { return i.UUID != a.UUID }
	if got, ok := c.FindInBackpackWhere(pile, notA); !ok || got.UUID != b.UUID {
		t.Fatalf("FindInBackpackWhere(pile, keep) = %v %s, want the copy keep passes %s", ok, got.UUID, b.UUID)
	}
	if got, ok := c.FindInBackpackToLetGoWhere(pile, notA); !ok || got.UUID != b.UUID {
		t.Fatalf("FindInBackpackToLetGoWhere(pile, keep) = %v %s, want %s", ok, got.UUID, b.UUID)
	}
	if _, ok := c.FindInBackpackWhere(pile, func(items.Item) bool { return false }); ok {
		t.Fatalf("no copy passes keep: the pile finds nothing")
	}
	if got, ok := c.FindInBackpackWhere(items.ItemHandleSigil+a.UUID.String(), notA); !ok || got.UUID != a.UUID {
		t.Fatalf("@uuid bypasses keep as on master: %v %s", ok, got.UUID)
	}
}

// Every older form reads as before: a UUID handle, a ShorthandId ref and a
// name; a pile ref of a key no item has finds nothing.
func TestPileRef_OlderFormsUnchanged(t *testing.T) {
	registerHandleTestSpec(t)
	a, b := items.New(testHandleItemId), items.New(testHandleItemId)
	c := &Character{Items: []items.Item{a, b}}
	if got, ok := c.FindInBackpack(items.ItemHandleSigil + b.UUID.String()); !ok || got.UUID != b.UUID {
		t.Fatalf("@uuid: %v %s", ok, got.UUID)
	}
	if got, ok := c.FindInBackpack(b.ShorthandId()); !ok || got.UUID != b.UUID {
		t.Fatalf("!id:uuid: %v %s", ok, got.UUID)
	}
	if got, ok := c.FindInBackpack("widget"); !ok || got.UUID != a.UUID {
		t.Fatalf("a name: %v %s", ok, got.UUID)
	}
	if _, ok := c.FindInBackpack(items.PileRef("1.0.0.0.0.0.0..")); ok {
		t.Fatalf("a pile no item has: found")
	}
}
