package usercommands

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Touch 3b-0a Task 8: Interact > Storage's Put in and Take out, one item a
// tap, each line naming its pile (Put in) or its slot's stored item (Take
// out), so a press acts as typing its line would (owner ruling 2026-12-10).

// Test item ids registered by storageScene on top of seedAllRegistries'.
const (
	testOreId        = 10004 // Iron Ore, a crafting component
	testShortSwordId = 10005 // Short Sword: "sword" names it and the Iron Sword alike
)

// storageScene is a storage room with an empty store and the stack scene's
// pack: three Trail Rations, a bought Iron Sword and a quest's Iron Sword. It
// returns the pack in order.
func storageScene(t *testing.T) (*users.UserRecord, *rooms.Room, []items.Item) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: testRationId, Name: "Trail Ration", NameSimple: "ration",
		Type: items.Food, Subtype: items.Edible, Value: 10})
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: testOreId, Name: "Iron Ore", NameSimple: "ore",
		Type: items.Object, Subtype: items.Mundane, IsComponent: true, Value: 5})
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: testShortSwordId, Name: "Short Sword", NameSimple: "sword",
		Type: items.Weapon, Subtype: items.Slashing, Value: 50})
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	c := user.Character
	wasStorage, wasItems, wasBag, wasStr := user.ItemStorage, c.Items, c.ComponentItems, c.Stats.Strength.ValueAdj
	t.Cleanup(func() {
		room.IsStorage = false
		user.ItemStorage, c.Items, c.ComponentItems, c.Stats.Strength.ValueAdj = wasStorage, wasItems, wasBag, wasStr
	})
	room.IsStorage = true
	user.ItemStorage = users.Storage{}
	c.Stats.Strength.ValueAdj = 50
	quest := items.New(10001)
	quest.QuestGiven = true
	pack := []items.Item{items.New(testRationId), items.New(10001), items.New(testRationId), quest, items.New(testRationId)}
	c.Items = slices.Clone(pack)
	c.ComponentItems = nil
	return user, room, pack
}

// stored puts itm in user's storage n times and returns the slot's stored
// item (a slot keeps the first item it was given).
func stored(t *testing.T, user *users.UserRecord, itm items.Item, n int) items.Item {
	t.Helper()
	for range n {
		require.True(t, user.ItemStorage.AddItem(itm))
	}
	slots := user.ItemStorage.GetSlots()
	i := slices.IndexFunc(slots, func(s users.StorageSlot) bool { return items.SameStack(s.Item, itm) })
	require.GreaterOrEqual(t, i, 0)
	return slots[i].Item
}

// storageKeys is the storage level at path, by item key, in order.
func storageKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: append([]string{"storage"}, path...)})
	require.True(t, ok)
	var out []string
	for _, it := range lf.Items {
		out = append(out, it.Key)
	}
	return out
}

// storageHolds reports whether storage holds an item with itm's UUID.
func storageHolds(user *users.UserRecord, itm items.Item) bool {
	return slices.ContainsFunc(user.ItemStorage.GetSlots(), func(s users.StorageSlot) bool { return s.Item.UUID == itm.UUID })
}

// Storage's level is List, Stow, Put in and Take out: Put in only while
// something carried is one storage add stores, Take out only with a slot.
func TestInteract_StorageLevelOffersPutInAndTakeOut(t *testing.T) {
	user, room, pack := storageScene(t)
	require.Equal(t, []string{"list", "stow", "put"}, storageKeys(t, user, room), "a pack and an empty store: Put in")
	user.Character.Items = []items.Item{pack[3]}
	require.Equal(t, []string{"list", "stow"}, storageKeys(t, user, room), "a quest's copy alone: storage add would fade it, no Put in")
	user.Character.Items = nil
	stored(t, user, items.New(20001), 1)
	require.Equal(t, []string{"list", "stow", "take"}, storageKeys(t, user, room), "a slot and nothing to store: Take out")
}

// Put in lists one button per stack, the pack's then the bag's, leaving out
// a quest's copy; each line names its pile, each aria its count and place,
// and the level stays open after a press.
func TestInteract_StoragePutInListsStacks(t *testing.T) {
	user, room, pack := storageScene(t)
	ore := items.New(testOreId)
	user.Character.ComponentItems = []items.Item{ore}
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"storage", "put"}})
	require.True(t, ok)
	require.True(t, lf.Stay, "Put in stays open after a press")
	rations, rationRef := pileOf(user, pack[0])
	bought, _ := pileOf(user, pack[1])
	oreKey, oreRef := pileOf(user, ore)
	require.Equal(t, []string{rations, bought, oreKey}, []string{lf.Items[0].Key, lf.Items[1].Key, lf.Items[2].Key},
		"the pack's stacks, then the bag's; no quest copy")
	require.Len(t, lf.Items, 3)
	require.Equal(t, []string{"Trail Ration", `<ansi fg="green">Iron Sword</ansi>`, "Iron Ore"}, []string{lf.Items[0].Label, lf.Items[1].Label, lf.Items[2].Label})
	require.Equal(t, "Put in Trail Ration, 3 of them, in your pack", lf.Items[0].Aria)
	require.Equal(t, `Put in <ansi fg="green">Iron Sword</ansi>, in your pack`, lf.Items[1].Aria)
	require.Equal(t, "Put in Iron Ore, in your component bag", lf.Items[2].Aria)
	require.Equal(t, "storage add "+rationRef, lf.Items[0].Line)
	require.Equal(t, "storage add "+oreRef, lf.Items[2].Line)
	require.Equal(t, &buttons.ItemFace{Name: "Trail Ration", Type: "food", Subtype: "edible", Count: 3}, lf.Items[0].Item)
}

// A bag-only stack's press stores one from the bag, and the message names
// the item, never the ref (review A-016).
func TestInteract_StoragePutInFromTheBag(t *testing.T) {
	user, room, _ := storageScene(t)
	ore := items.New(testOreId)
	user.Character.ComponentItems = []items.Item{ore}
	ctx := interactCtx(user, room)
	put := openPath(t, ctx, "Storage", "Put in")
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, put, "Put in Iron Ore").Id, false)
	require.True(t, res.OK)
	out := strings.Join(runLine(t, user, res.Line), "\n")
	require.Empty(t, user.Character.ComponentItems, "the ore left the bag")
	require.True(t, storageHolds(user, ore), "and is in storage")
	require.Contains(t, out, `You placed the <ansi fg="itemname">Iron Ore</ansi> into storage.`)
	require.NotContains(t, out, items.PileRefPrefix, "the message names the item, not the ref")
}

// The bought sword's button stores the bought sword, by UUID; the quest's
// copy is never listed, stays carried and does not fade.
func TestInteract_StoragePutInTheBoughtCopy(t *testing.T) {
	user, room, pack := storageScene(t)
	bought, quest := pack[1], pack[3]
	ctx := interactCtx(user, room)
	put := openPath(t, ctx, "Storage", "Put in")
	require.False(t, slices.ContainsFunc(put.Items, func(b buttons.Button) bool { return strings.Contains(b.Aria, "quest gear") }),
		"a quest's copy is not listed")
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, put, "Put in Iron Sword").Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.True(t, storageHolds(user, bought), "the bought sword is stored")
	require.False(t, holding(user, bought))
	require.True(t, holding(user, quest), "the quest sword is still carried")
}

// A hot stolen bauble is not listed; a cool one is.
func TestInteract_StoragePutInLeavesOutAHotBauble(t *testing.T) {
	user, room, _ := storageScene(t)
	seedStolenCatalog(t)
	now := time.Now()
	origNow := storageNow
	storageNow = func() time.Time { return now }
	t.Cleanup(func() { storageNow = origNow })
	cmdTheftZone = room.Zone
	t.Cleanup(func() { cmdTheftZone = `` })
	hot := cmdBauble(t, "Tarnished Brass Thimble", "thimble", 2, now.Add(-time.Hour))
	cool := cmdBauble(t, "Painted Wooden Horse", "horse", 0, time.Time{})
	user.Character.Items = []items.Item{hot, cool}
	hotKey, _ := pileOf(user, hot)
	coolKey, _ := pileOf(user, cool)
	require.Equal(t, []string{coolKey}, storageKeys(t, user, room, "put"))
	require.NotContains(t, storageKeys(t, user, room, "put"), hotKey)
}

// Taps in a row store one ration each; the button then reads x1.
func TestInteract_StoragePutInTapsInARow(t *testing.T) {
	user, room, _ := storageScene(t)
	ctx := interactCtx(user, room)
	put := tapTwiceInARow(t, ctx, openPath(t, ctx, "Storage", "Put in"), "Put in Trail Ration",
		func(line string) { runLine(t, user, line) })
	require.Equal(t, 1, countOfId(user, testRationId), "two rations stored")
	require.Equal(t, 1, buttonByAria(t, put, "Put in Trail Ration").Item.Count)
	slots := user.ItemStorage.GetSlots()
	require.Len(t, slots, 1)
	require.Equal(t, 2, slots[0].Count)
}

// Two quick taps queued before either line runs store two rations: one
// line, naming the pile, run twice.
func TestInteract_StoragePutInTwoQuickTaps(t *testing.T) {
	user, room, pack := storageScene(t)
	ctx := interactCtx(user, room)
	b := buttonByAria(t, openPath(t, ctx, "Storage", "Put in"), "Put in Trail Ration")
	first := buttons.Press(ctx.Fresh(), b.Id, false)
	buttons.NoteStay(user.UserId)
	second := buttons.Press(ctx.Fresh(), b.Id, false)
	require.True(t, first.OK && second.OK)
	require.Equal(t, first.Line, second.Line)
	runLine(t, user, first.Line)
	runLine(t, user, second.Line)
	require.Equal(t, 1, countOfId(user, testRationId), "two rations stored")
	require.True(t, holding(user, pack[4]), "the third ration stays")
}

// takeOutScene is slots A (an Iron Sword), B (Chain Mail) and C (three Trail
// Rations), an empty pack, and the Take out level open.
func takeOutScene(t *testing.T) (*users.UserRecord, *buttons.Context, buttons.Level, [3]items.Item) {
	t.Helper()
	user, room, _ := storageScene(t)
	user.Character.Items = nil
	a := stored(t, user, items.New(10001), 1)
	b := stored(t, user, items.New(20001), 1)
	c := stored(t, user, items.New(testRationId), 3)
	ctx := interactCtx(user, room)
	return user, ctx, openPath(t, ctx, "Storage", "Take out"), [3]items.Item{a, b, c}
}

// Take out lists one button per slot: its face counts the slot, its line
// names the slot's stored item by handle, its aria the count and the place.
func TestInteract_StorageTakeOutListsSlots(t *testing.T) {
	user, room, _ := storageScene(t)
	user.Character.Items = nil
	a := stored(t, user, items.New(10001), 1)
	c := stored(t, user, items.New(testRationId), 3)
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"storage", "take"}})
	require.True(t, ok)
	require.True(t, lf.Stay, "Take out stays open after a press")
	require.Len(t, lf.Items, 2)
	require.Equal(t, []string{a.UUID.String(), c.UUID.String()}, []string{lf.Items[0].Key, lf.Items[1].Key})
	require.Equal(t, "storage remove @"+a.UUID.String(), lf.Items[0].Line)
	require.Equal(t, `Take out <ansi fg="green">Iron Sword</ansi>, in storage`, lf.Items[0].Aria)
	require.Equal(t, "Take out Trail Ration, 3 of them, in storage", lf.Items[1].Aria)
	require.Equal(t, &buttons.ItemFace{Name: "Trail Ration", Type: "food", Subtype: "edible", Count: 3}, lf.Items[1].Item)
}

// Two presses on one slot take two, as typing its line twice would: the
// slot keeps its stored item, and so its handle, while its count drops.
func TestInteract_StorageTakeOutTapsInARow(t *testing.T) {
	user, ctx, take, s := takeOutScene(t)
	take = tapTwiceInARow(t, ctx, take, "Take out Trail Ration", func(line string) { runLine(t, user, line) })
	require.Equal(t, 2, countOfId(user, testRationId), "two rations taken")
	require.Equal(t, 1, buttonByAria(t, take, "Take out Trail Ration").Item.Count)
	require.True(t, storageHolds(user, s[2]), "the slot keeps its handle")
}

// Queued presses: A's button then B's, both before either line runs: A and
// B leave, C stays.
func TestInteract_StorageTakeOutQueuedPresses(t *testing.T) {
	user, ctx, take, s := takeOutScene(t)
	first := buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Iron Sword").Id, false)
	buttons.NoteStay(user.UserId)
	second := buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Chain Mail").Id, false)
	require.True(t, first.OK && second.OK)
	runLine(t, user, first.Line)
	runLine(t, user, second.Line)
	require.True(t, holding(user, s[0]), "A left storage")
	require.True(t, holding(user, s[1]), "B left storage")
	require.Equal(t, 0, countOfId(user, testRationId), "C stays")
	require.Len(t, user.ItemStorage.GetSlots(), 1)
}

// Stale: once A's slot is empty, the old A button is refused.
func TestInteract_StorageTakeOutStale(t *testing.T) {
	user, ctx, take, s := takeOutScene(t)
	runLine(t, user, "storage remove @"+s[0].UUID.String())
	require.False(t, buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Iron Sword").Id, false).OK, "A's slot is gone: stale")
	require.True(t, buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Chain Mail").Id, false).OK, "premise: B still presses")
}

// Alike names: an Iron Sword and a Short Sword, both named by "sword": each
// button takes its own.
func TestInteract_StorageTakeOutAlikeNames(t *testing.T) {
	user, room, _ := storageScene(t)
	user.Character.Items = nil
	iron := stored(t, user, items.New(10001), 1)
	short := stored(t, user, items.New(testShortSwordId), 1)
	ctx := interactCtx(user, room)
	take := openPath(t, ctx, "Storage", "Take out")
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Short Sword").Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.True(t, holding(user, short), "the Short Sword's button took the Short Sword")
	require.True(t, storageHolds(user, iron), "and left the Iron Sword")
	res = buttons.Press(ctx.Fresh(), buttonByAria(t, take, "Take out Iron Sword").Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.True(t, holding(user, iron))
}

// Typed: storage remove @<uuid> takes one of that slot and refuses a handle
// not stored; storage add @pile:<key> stores through the shared finder.
func TestStorage_TypedHandles(t *testing.T) {
	user, _, pack := storageScene(t)
	_, rationRef := pileOf(user, pack[0])
	out := strings.Join(runLine(t, user, "storage add "+rationRef), "\n")
	require.Contains(t, out, `You placed the <ansi fg="itemname">Trail Ration</ansi> into storage.`)
	require.Equal(t, 2, countOfId(user, testRationId))
	slot := user.ItemStorage.GetSlots()[0].Item

	out = strings.Join(runLine(t, user, "storage remove @"+pack[1].UUID.String()), "\n")
	require.Contains(t, out, "in storage", "a handle not stored is refused")
	require.Equal(t, 2, countOfId(user, testRationId), "and nothing moves")
	require.Len(t, user.ItemStorage.GetSlots(), 1)

	out = strings.Join(runLine(t, user, "storage remove @"+slot.UUID.String()), "\n")
	require.Contains(t, out, `You removed the <ansi fg="itemname">Trail Ration</ansi> from storage.`)
	require.Equal(t, 3, countOfId(user, testRationId))
	require.Empty(t, user.ItemStorage.GetSlots())

	// A quantity or all with a handle: the summary names the item, never
	// the handle (storageWord, review A-003).
	slot = stored(t, user, items.New(testRationId), 4)
	out = strings.Join(runLine(t, user, "storage remove 2 @"+slot.UUID.String()), "\n")
	require.Contains(t, out, `You retrieved 2 <ansi fg="itemname">Trail Ration</ansi> from storage.`)
	out = strings.Join(runLine(t, user, "storage remove all @"+slot.UUID.String()), "\n")
	require.Contains(t, out, `You retrieved 2 <ansi fg="itemname">Trail Ration</ansi> from storage.`)
	require.NotContains(t, out, slot.UUID.String(), "the handle never shows")
	require.Empty(t, user.ItemStorage.GetSlots())
}

// Every older typed form moves what it moved on master and its reply reads
// as on master (review A-003): a slot number and a single remove name the
// item; a quantity's summary and all of a name echo the typed word. Storage
// add names the item (plan 3b-0a Task 8) when every moved item shares one
// name, and echoes the typed word, as on master, when they do not.
func TestStorage_OlderTypedFormsHold(t *testing.T) {
	user, _, _ := storageScene(t)
	user.Character.Items = nil
	stored(t, user, items.New(10001), 1)
	stored(t, user, items.New(20001), 1)
	stored(t, user, items.New(testRationId), 5)
	said := func(line string) string { return strings.Join(runLine(t, user, line), "\n") }
	nameOf := func(id int) string { it := items.New(id); return it.DisplayName() }
	removed := func(name string) string {
		return `You removed the <ansi fg="itemname">` + name + `</ansi> from storage.`
	}
	retrieved := func(n, word string) string {
		return `You retrieved ` + n + ` <ansi fg="itemname">` + word + `</ansi> from storage.`
	}

	out := said("storage remove 2")
	require.Equal(t, 1, countOfId(user, 20001), "slot 2 came out")
	require.Contains(t, out, removed(nameOf(20001)), "a slot number names the item, as on master")
	out = said("storage remove sword")
	require.Equal(t, 1, countOfId(user, 10001), "by name")
	require.Contains(t, out, removed(nameOf(10001)), "one by name names the item, as on master")
	out = said("storage remove 2 ration")
	require.Equal(t, 2, countOfId(user, testRationId), "a quantity and a name")
	require.Contains(t, out, removed("Trail Ration"), "each one names the item, as on master")
	require.Contains(t, out, retrieved("2", "ration"), "the summary echoes the typed word, as on master")
	out = said("storage remove all ration")
	require.Equal(t, 5, countOfId(user, testRationId), "all of a name")
	require.Contains(t, out, retrieved("3", "ration"), "all of a name echoes the typed word, as on master")
	require.Empty(t, user.ItemStorage.GetSlots())
	stored(t, user, items.New(testRationId), 1)
	out = said("storage remove all ration")
	require.Contains(t, out, removed("ration"), "all of a name, one moved: the typed word, as on master")

	said("storage add all")
	require.Empty(t, user.Character.Items, "add all")
	said("storage remove all")
	require.Len(t, user.Character.Items, 8, "remove all")

	user.Character.Items = []items.Item{items.New(testRationId), items.New(testRationId), items.New(testRationId)}
	out = said("storage add 2 ration")
	require.Contains(t, out, `You placed 2 <ansi fg="itemname">Trail Ration</ansi> into storage.`, "one name: the item's")

	user.Character.Items = []items.Item{items.New(10001), items.New(testShortSwordId)}
	out = said("storage add all sword")
	require.Contains(t, out, `You placed 2 <ansi fg="itemname">sword</ansi> into storage.`,
		"two names: the typed word, as on master")
	out = said("storage remove all sword")
	require.Contains(t, out, retrieved("2", "sword"), "two names out: the typed word, as on master")
}
