package characters

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// testHandleItemId is a throwaway item spec id registered for handle tests so
// that name-based matching (items.FindMatchIn -> GetSpec().Name) has something
// to resolve against. The characters test package does not load real item data
// files, so we register a minimal spec in-test.
const testHandleItemId = 990001

func registerHandleTestSpec(t *testing.T) {
	t.Helper()
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:     testHandleItemId,
		Name:       "test widget",
		NameSimple: "widget",
		Type:       items.Object,
	})
}

func TestFindItem_HandleResolvesExactInstance(t *testing.T) {
	registerHandleTestSpec(t)

	item1 := items.New(testHandleItemId)
	item2 := items.New(testHandleItemId)

	// Two same-named backpack items must have distinct UUIDs.
	if item1.UUID.String() == item2.UUID.String() {
		t.Fatalf("expected distinct UUIDs, both were %s", item1.UUID.String())
	}

	c := &Character{Items: []items.Item{item1, item2}}

	// Handle targets the second instance specifically.
	got, src, found := c.FindItem(items.ItemHandleSigil + item2.UUID.String())
	if !found {
		t.Fatalf("FindItem by handle: expected found=true")
	}
	if got.UUID.String() != item2.UUID.String() {
		t.Fatalf("FindItem by handle: got UUID %s, want item2 %s", got.UUID.String(), item2.UUID.String())
	}
	if got.UUID.String() == item1.UUID.String() {
		t.Fatalf("FindItem by handle: resolved item1, expected item2")
	}
	if src != InBackpack {
		t.Fatalf("FindItem by handle: source = %q, want \"backpack\"", src)
	}

	// FindInBackpack handle branch resolves the same instance.
	gotBp, foundBp := c.FindInBackpack(items.ItemHandleSigil + item2.UUID.String())
	if !foundBp || gotBp.UUID.String() != item2.UUID.String() {
		t.Fatalf("FindInBackpack by handle: found=%v uuid=%s, want item2 %s", foundBp, gotBp.UUID.String(), item2.UUID.String())
	}
}

func TestFindItem_HandleBogusReturnsNotFound(t *testing.T) {
	registerHandleTestSpec(t)

	item1 := items.New(testHandleItemId)
	c := &Character{Items: []items.Item{item1}}

	if _, _, found := c.FindItem(items.ItemHandleSigil + "deadbeef"); found {
		t.Fatalf("FindItem with bogus handle: expected found=false")
	}
	if _, found := c.FindInBackpack(items.ItemHandleSigil + "deadbeef"); found {
		t.Fatalf("FindInBackpack with bogus handle: expected found=false")
	}
}

func TestFindItem_HandleWornAndBandolierAndComponents(t *testing.T) {
	registerHandleTestSpec(t)

	worn := items.New(testHandleItemId)
	potion := items.New(testHandleItemId)
	comp := items.New(testHandleItemId)

	c := &Character{
		PotionItems:    []items.Item{potion},
		ComponentItems: []items.Item{comp},
	}
	c.Equipment.Weapon = worn

	if got, src, found := c.FindItem(items.ItemHandleSigil + worn.UUID.String()); !found || got.UUID.String() != worn.UUID.String() || src != "wielded" {
		t.Fatalf("worn handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
	}
	if got, src, found := c.FindItem(items.ItemHandleSigil + potion.UUID.String()); !found || got.UUID.String() != potion.UUID.String() || src != InBandolier {
		t.Fatalf("bandolier handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
	}
	if got, src, found := c.FindItem(items.ItemHandleSigil + comp.UUID.String()); !found || got.UUID.String() != comp.UUID.String() || src != InComponentBag {
		t.Fatalf("components handle: found=%v src=%q uuid=%s", found, src, got.UUID.String())
	}

	// FindOnBody resolves the worn instance by handle.
	if got, found := c.FindOnBody(items.ItemHandleSigil + worn.UUID.String()); !found || got.UUID.String() != worn.UUID.String() {
		t.Fatalf("FindOnBody worn handle: found=%v uuid=%s", found, got.UUID.String())
	}
}

// The web client's Bandolier tab sends "quaff @<uuid>", so the bandolier
// lookups resolve a handle to that exact instance. An older same-named potion
// must not win, a bogus handle finds nothing, and the filter still applies.
func TestFindInPotions_ResolvesAHandle(t *testing.T) {
	registerHandleTestSpec(t)

	older := items.New(testHandleItemId)
	older.CraftedRound = 1
	newer := items.New(testHandleItemId)
	newer.CraftedRound = 2
	c := &Character{PotionItems: []items.Item{older, newer}}

	got, found := c.FindInPotions(items.ItemHandleSigil + newer.UUID.String())
	if !found || got.UUID.String() != newer.UUID.String() {
		t.Fatalf("handle: found=%v uuid=%s, want the newer instance %s", found, got.UUID.String(), newer.UUID.String())
	}
	if _, found := c.FindInPotions(items.ItemHandleSigil + "deadbeef"); found {
		t.Fatalf("a bogus handle must find nothing")
	}
	refuse := func(items.Item) bool { return false }
	if _, found := c.FindInPotionsWhere(items.ItemHandleSigil+newer.UUID.String(), refuse); found {
		t.Fatalf("keep must still apply to a handle")
	}
}

func TestFindItem_NonHandleStillResolvesByName(t *testing.T) {
	registerHandleTestSpec(t)

	item1 := items.New(testHandleItemId)
	c := &Character{Items: []items.Item{item1}}

	got, _, found := c.FindItem("widget")
	if !found {
		t.Fatalf("FindItem by name: expected found=true for \"widget\"")
	}
	if got.ItemId != testHandleItemId {
		t.Fatalf("FindItem by name: got ItemId %d, want %d", got.ItemId, testHandleItemId)
	}

	gotBp, foundBp := c.FindInBackpack("widget")
	if !foundBp || gotBp.ItemId != testHandleItemId {
		t.Fatalf("FindInBackpack by name: found=%v itemId=%d", foundBp, gotBp.ItemId)
	}
}

// Owner ruling 2026-12-05: identify reaches a component-bag item by the
// deck's ref. FindItemOrBagRef finds it so; a name does not reach the bag,
// and FindItem itself keeps its reach.
func TestFindItemOrBagRef_TheBagByRefOnly(t *testing.T) {
	registerHandleTestSpec(t)
	bagged := items.New(testHandleItemId)
	c := &Character{ComponentItems: []items.Item{bagged}}

	got, src, found := c.FindItemOrBagRef(bagged.ShorthandId())
	if !found || got.UUID != bagged.UUID || src != InComponentBag {
		t.Fatalf("by ref: found=%v src=%q uuid=%s, want the bag item", found, src, got.UUID)
	}
	if _, _, found := c.FindItemOrBagRef("widget"); found {
		t.Fatalf("by name: the bag is not searched")
	}
	if _, _, found := c.FindItem(bagged.ShorthandId()); found {
		t.Fatalf("FindItem by ref: the bag is not searched")
	}
	c.ComponentItems = nil
	if _, _, found := c.FindItemOrBagRef(bagged.ShorthandId()); found {
		t.Fatalf("by ref, the bag empty: not found")
	}
}

// Touch 3b-0a Task 8: the component bag's lookups read a pile ref first, so
// storage add's bag pass finds a copy of a pile (items.PileRef), the filter
// still applying. A typed "@<uuid>" reads in the bag lookups exactly as on
// master (review A-001): as a name, which no item name holds, so typed
// `sell @<uuid>` and `storage add @<uuid>` never reach the bag by handle.
// FindItem keeps its own bag reach by "@<uuid>", as on master.
func TestFindInComponents_APileRefAndTheOlderUUIDForm(t *testing.T) {
	registerHandleTestSpec(t)
	a, b := items.New(testHandleItemId), items.New(testHandleItemId)
	c := &Character{ComponentItems: []items.Item{a, b}}

	byUUID := items.ItemHandleSigil + b.UUID.String()
	if got, found := c.FindInComponents(byUUID); found {
		t.Fatalf("FindInComponents(@uuid) found %s: master never read a handle in the bag", got.UUID)
	}
	if got, found := c.FindInComponentsToLetGo(byUUID); found {
		t.Fatalf("FindInComponentsToLetGo(@uuid) found %s: master never read a handle in the bag", got.UUID)
	}
	if got, found := c.FindInComponentsWhere(byUUID, func(items.Item) bool { return true }); found {
		t.Fatalf("FindInComponentsWhere(@uuid) found %s: master never read a handle in the bag", got.UUID)
	}
	if got, src, found := c.FindItem(byUUID); !found || got.UUID != b.UUID || src != InComponentBag {
		t.Fatalf("FindItem(@uuid) = %v %q %s: it read the bag by handle on master", found, src, got.UUID)
	}

	pile := items.PileRef(items.StackKey(a, false))
	got, found := c.FindInComponentsToLetGo(pile)
	if !found || got.UUID != a.UUID {
		t.Fatalf("pile: found=%v uuid=%s, want the first copy %s", found, got.UUID, a.UUID)
	}
	notA := func(i items.Item) bool { return i.UUID != a.UUID }
	if got, found := c.FindInComponentsWhere(pile, notA); !found || got.UUID != b.UUID {
		t.Fatalf("pile with keep: found=%v uuid=%s, want the copy keep passes %s", found, got.UUID, b.UUID)
	}
	refuse := func(items.Item) bool { return false }
	if _, found := c.FindInComponentsWhere(pile, refuse); found {
		t.Fatalf("keep must still apply to a pile ref")
	}
}
