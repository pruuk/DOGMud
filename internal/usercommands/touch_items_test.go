package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// itemFace reads what the inventory panel's icon reads (name, type, subtype),
// the stack's count and its marks.
func TestItemFace(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	sword := items.New(10001)
	require.Equal(t, &buttons.ItemFace{Name: "Iron Sword", Type: "weapon", Subtype: "slashing", Count: 3},
		itemFace(1, items.Stack{Item: sword, Count: 3}))
	spoiled := itemFace(1, items.Stack{Item: sword, Count: 1, Spoiled: true})
	require.Equal(t, items.SpoiledListTag, spoiled.Mark)
}

// Review A-010: the Buy level's buttons carry each row's own face, in row
// order; a condition row carries none. A shop row is not a held stack: no count.
func TestInteract_ShopBuyRowsCarryTheirFace(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	m := shopkeeper(t, room, 102, "Ana")
	m.Character.Shop = characters.Shop{
		{ItemId: 10001, Quantity: 3},
		{ItemId: 30001, Quantity: 2},
		{ConditionId: 100, Price: 100, Quantity: 1},
	}
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"shop", "buy"}})
	require.True(t, ok)
	require.Len(t, lf.Items, 3)
	require.Equal(t, &buttons.ItemFace{Name: "Iron Sword", Type: "weapon", Subtype: "slashing", Count: 1}, lf.Items[0].Item)
	require.Equal(t, &buttons.ItemFace{Name: "Healing Potion", Type: "potion", Subtype: "usable", Count: 1}, lf.Items[1].Item)
	for i, want := range []string{"Iron Sword", "Healing Potion"} {
		require.Equal(t, want, lf.Items[i].Label, "the face is the row's own")
	}
	require.Nil(t, lf.Items[2].Item, "a condition row has no icon")
}

// testRationId is a Trail Ration, registered on top of seedAllRegistries'
// items by stackScene.
const testRationId = 10002

// registerRation registers the Trail Ration (testRationId).
func registerRation() {
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: testRationId, Name: "Trail Ration", NameSimple: "ration",
		Type: items.Food, Subtype: items.Edible, Value: 10})
}

// testTonicId is a Trail Tonic, a registered drinkable potion (registerTonic).
// healingPotion's Mending Draught has an inline spec and no registry entry,
// so the deck's item lists skip it (Item.IsValid reads the registry).
const testTonicId = 90031

// registerTonic registers the Trail Tonic (testTonicId).
func registerTonic() {
	items.RegisterTestItemSpec(&items.ItemSpec{ItemId: testTonicId, Name: "Trail Tonic", NameSimple: "tonic",
		Type: items.Potion, Subtype: items.Drinkable, Uses: 1, Value: 10})
}

// pileOf is itm's stack key in user's pack and the pile ref its buttons'
// lines name (items.PileRef).
func pileOf(user *users.UserRecord, itm items.Item) (string, string) {
	key := items.StackKey(itm, user.Character.SpoiledNow()(itm))
	return key, items.PileRef(key)
}

// stackScene is the plan's carried stacks (touch 3b-0a Task 6): three Trail
// Rations, a bought Iron Sword and a quest's Iron Sword, with a merchant here
// who buys both (seedMerchantInRoom). It returns the items in pack order.
func stackScene(t *testing.T) (*users.UserRecord, *rooms.Room, []items.Item) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	registerRation()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	id, cleanup := seedMerchantInRoom(t, user, 100000)
	t.Cleanup(cleanup)
	m := mobs.GetInstance(id)
	m.Character.Shop = append(m.Character.Shop, characters.ShopItem{ItemId: testRationId, Price: 40})
	quest := items.New(10001)
	quest.QuestGiven = true
	pack := []items.Item{items.New(testRationId), items.New(10001), items.New(testRationId), quest, items.New(testRationId)}
	was := user.Character.Items
	t.Cleanup(func() { user.Character.Items = was })
	user.Character.Items = slices.Clone(pack)
	return user, room, pack
}

// openPath opens Interact, then each level item whose label is a step.
func openPath(t *testing.T, ctx *buttons.Context, steps ...string) buttons.Level {
	t.Helper()
	return openPathOn(t, ctx, buttons.RoleInteract, steps...)
}

// openPathOn opens role, then each level item whose label is a step.
func openPathOn(t *testing.T, ctx *buttons.Context, role string, steps ...string) buttons.Level {
	t.Helper()
	return openPathFrom(t, ctx, role, false, steps...)
}

// openPathFrom is openPathOn, opening role with a long press when long.
func openPathFrom(t *testing.T, ctx *buttons.Context, role string, long bool, steps ...string) buttons.Level {
	t.Helper()
	lv := buttons.Open(ctx.Fresh(), buttons.RoleId(ctx.User.UserId, role), 1, long).Level
	for i, step := range steps {
		j := slices.IndexFunc(lv.Items, func(b buttons.Button) bool { return b.Label == step })
		require.GreaterOrEqual(t, j, 0, "premise: %q is offered at %v", step, steps[:i])
		res := buttons.Open(ctx.Fresh(), lv.Items[j].Id, i+2, false)
		require.False(t, res.Reset, "%q opens", step)
		lv = res.Level
	}
	return lv
}

// buttonByAria is the button of lv whose aria starts with prefix.
func buttonByAria(t *testing.T, lv buttons.Level, prefix string) buttons.Button {
	t.Helper()
	j := slices.IndexFunc(lv.Items, func(b buttons.Button) bool { return strings.HasPrefix(b.Aria, prefix) })
	require.GreaterOrEqual(t, j, 0, "a button reads %q", prefix)
	return lv.Items[j]
}

// holding reports whether the pack holds an item with uuid's UUID.
func holding(user *users.UserRecord, it items.Item) bool {
	return slices.ContainsFunc(user.Character.Items, func(c items.Item) bool { return c.UUID == it.UUID })
}

// countOfId is how many items with itemId the pack holds.
func countOfId(user *users.UserRecord, itemId int) int {
	n := 0
	for _, it := range user.Character.Items {
		if it.ItemId == itemId {
			n++
		}
	}
	return n
}

// Spec 1.1, 1.1a: Sell lists one button per stack, in pack order: the
// rations with their count, the bought sword, the quest sword told apart by
// inventory's own words (owner ruling 2026-12-09). Each line names its pile,
// each aria its count and place, each face the icon the panel reads.
func TestInteract_SellListsOneButtonPerStack(t *testing.T) {
	user, room, pack := stackScene(t)
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"shop", "sell"}})
	require.True(t, ok)
	require.True(t, lf.Stay, "Sell stays open after a press")
	require.Len(t, lf.Items, 3)
	rations, _ := pileOf(user, pack[0])
	bought, boughtRef := pileOf(user, pack[1])
	quest, _ := pileOf(user, pack[3])
	require.Equal(t, []string{rations, bought, quest}, []string{lf.Items[0].Key, lf.Items[1].Key, lf.Items[2].Key})
	require.Equal(t, []string{"Trail Ration", `<ansi fg="green">Iron Sword</ansi>`, `<ansi fg="green">Iron Sword</ansi> (quest gear)`},
		[]string{lf.Items[0].Label, lf.Items[1].Label, lf.Items[2].Label})
	require.Equal(t, "Sell Trail Ration, 3 of them, in your pack", lf.Items[0].Aria)
	require.Equal(t, `Sell <ansi fg="green">Iron Sword</ansi>, in your pack`, lf.Items[1].Aria)
	require.Equal(t, "sell "+boughtRef, lf.Items[1].Line)
	require.Equal(t, &buttons.ItemFace{Name: "Trail Ration", Type: "food", Subtype: "edible", Count: 3}, lf.Items[0].Item)
	require.Equal(t, &buttons.ItemFace{Name: "Iron Sword", Type: "weapon", Subtype: "slashing", Count: 1, Mark: "quest gear"}, lf.Items[2].Item,
		"the face's name stays plain for the icon; the mark rides beside it")
	for _, step := range []string{"appraise", "offer"} {
		lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"shop", step}})
		require.True(t, ok, step)
		require.True(t, lf.Stay, "%s stays open after a press", step)
		require.Len(t, lf.Items, 3, step)
		require.Equal(t, step+" "+boughtRef, lf.Items[1].Line)
	}
}

// Review A-004: taps in a row on Rations x3 (press, the line runs, the level
// is rebuilt, press again) sell two rations; the level is still open and the
// button now reads x1.
func TestInteract_SellTapsInARow(t *testing.T) {
	user, room, _ := stackScene(t)
	ctx := interactCtx(user, room)
	sell := tapTwiceInARow(t, ctx, openPath(t, ctx, "Shop", "Sell"), "Sell Trail Ration",
		func(line string) { runLine(t, user, line) })
	require.Equal(t, 1, countOfId(user, testRationId), "two rations sold")
	b := buttonByAria(t, sell, "Sell Trail Ration")
	require.Equal(t, 1, b.Item.Count, "the button now reads x1")
}

// tapTwiceInARow presses the button of lv, a stay level, whose aria starts
// with prefix, has run run its line, and rebuilds the level as the deck does
// once the line ran (NoteStay, RefreshStay), twice in a row (taps in a row,
// review A-004). Each press must be taken and keep the level open; it
// returns the level after the second rebuild.
func tapTwiceInARow(t *testing.T, ctx *buttons.Context, lv buttons.Level, prefix string, run func(line string)) buttons.Level {
	t.Helper()
	require.True(t, lv.Stay, "premise: a level that stays open")
	for round := range 2 {
		res := buttons.Press(ctx.Fresh(), buttonByAria(t, lv, prefix).Id, false)
		require.True(t, res.OK && res.Stay, "round %d: the press is taken and its level stays", round)
		run(res.Line)
		buttons.NoteStay(ctx.User.UserId)
		refreshed, ok := buttons.RefreshStay(ctx.Fresh())
		require.True(t, ok)
		require.False(t, refreshed.Reset, "round %d: the level is still open", round)
		lv = refreshed.Level
	}
	return lv
}

// Give's people stay open under a pile: pressing the same person twice in a
// row gives two copies, and the level is still open.
func TestInteract_GiveTapsInARow(t *testing.T) {
	user, room, _ := stackScene(t)
	ctx := interactCtx(user, room)
	whom := openPath(t, ctx, "Give")
	res := buttons.Open(ctx.Fresh(), buttonByAria(t, whom, "Give Trail Ration").Id, 3, false)
	require.False(t, res.Reset)
	whom = tapTwiceInARow(t, ctx, res.Level, "Give Trail Ration to Skeleton",
		func(line string) { runLine(t, user, line) })
	require.Equal(t, 1, countOfId(user, testRationId), "two rations given")
	buttonByAria(t, whom, "Give Trail Ration to Skeleton")
}

// Plant's stacks stay open under a mark: two presses in a row each run the
// pile's line, and the level is still open. A plant is an opposed contest
// with a floor and arms the skullduggery cooldown, so the line itself cannot
// land twice on demand; each press is checked to plant a copy still in the
// pack (the finder plant uses reads the line), and that copy leaves as a
// landed plant takes it.
func TestInteract_PlantTapsInARow(t *testing.T) {
	user, room, _ := stackScene(t)
	user.Character.SetSkill(string(skills.Skullduggery), 1)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	ctx := interactCtx(user, room)
	plant := openPath(t, ctx, "Plant", "Skeleton")
	var planted []string
	plant = tapTwiceInARow(t, ctx, plant, "Plant Trail Ration on Skeleton", func(line string) {
		verb, rest := SplitInput(line)
		require.Equal(t, "plant", verb)
		ref, _, _ := strings.Cut(rest, " ")
		itm, ok := user.Character.FindInBackpackToLetGo(ref)
		require.True(t, ok, "%q plants a copy still in the pack", line)
		require.Equal(t, testRationId, itm.ItemId)
		planted = append(planted, itm.UUID.String())
		require.True(t, user.Character.RemoveItem(itm))
	})
	require.Len(t, planted, 2)
	require.NotEqual(t, planted[0], planted[1], "two copies")
	require.Equal(t, 1, buttonByAria(t, plant, "Plant Trail Ration on Skeleton").Item.Count)
}

// Review A-014, owner ruling 2026-12-10: two quick taps queued before either
// line runs both run, as typing the line twice would: both lines name the
// pile, and each finds a copy still there when it runs.
func TestInteract_SellTwoQuickTaps(t *testing.T) {
	user, room, pack := stackScene(t)
	ctx := interactCtx(user, room)
	sell := openPath(t, ctx, "Shop", "Sell")
	b := buttonByAria(t, sell, "Sell Trail Ration")
	first := buttons.Press(ctx.Fresh(), b.Id, false)
	buttons.NoteStay(user.UserId)
	second := buttons.Press(ctx.Fresh(), b.Id, false)
	buttons.NoteStay(user.UserId)
	require.True(t, first.OK && second.OK, "both taps are taken")
	require.Equal(t, first.Line, second.Line, "one pile, one line")
	runLine(t, user, first.Line)
	runLine(t, user, second.Line)
	require.Equal(t, 1, countOfId(user, testRationId), "two rations sold")
	require.True(t, holding(user, pack[4]), "the third ration stays")
	for range 2 {
		res, ok := buttons.RefreshStay(ctx.Fresh())
		require.True(t, ok)
		require.False(t, res.Reset)
		sell = res.Level
	}
	require.Equal(t, 1, buttonByAria(t, sell, "Sell Trail Ration").Item.Count)
}

// Review A-012: the quest sword's button never sells the bought sword, and
// the bought sword's button sells that one, by UUID. Sell refuses a quest's
// copy (#940), so its press sells nothing at all.
func TestInteract_SellTheRightCopy(t *testing.T) {
	user, room, pack := stackScene(t)
	bought, quest := pack[1], pack[3]
	ctx := interactCtx(user, room)
	sell := openPath(t, ctx, "Shop", "Sell")
	res := buttons.Press(ctx.Fresh(), buttonByAria(t, sell, "Sell Iron Sword (quest gear)").Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.True(t, holding(user, bought), "the quest sword's button left the bought sword")
	require.True(t, holding(user, quest), "a quest's copy is never sold")
	res = buttons.Press(ctx.Fresh(), buttonByAria(t, sell, "Sell Iron Sword, ").Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.False(t, holding(user, bought), "the bought sword's button sold the bought sword")
	require.True(t, holding(user, quest), "and not the quest sword")
}

// B31: once the rations are all gone, a press on their button is refused.
func TestInteract_SellAfterThePileIsGone(t *testing.T) {
	user, room, _ := stackScene(t)
	ctx := interactCtx(user, room)
	sell := openPath(t, ctx, "Shop", "Sell")
	b := buttonByAria(t, sell, "Sell Trail Ration")
	user.Character.Items = slices.DeleteFunc(slices.Clone(user.Character.Items), func(it items.Item) bool { return it.ItemId == testRationId })
	require.False(t, buttons.Press(ctx.Fresh(), b.Id, false).OK, "the pile is gone: stale")
	require.True(t, buttons.Press(ctx.Fresh(), buttonByAria(t, sell, "Sell Iron Sword, ").Id, false).OK, "premise: another pile still presses")
}

// Give lists the same stacks as Sell, and its second level, reached through
// a stack, gives a copy of that pile to the person pressed.
func TestInteract_GiveListsTheSameStacks(t *testing.T) {
	user, room, pack := stackScene(t)
	ctx := interactCtx(user, room)
	keys := func(path ...string) []string {
		lf, ok := interactProvider{}.Level(ctx.Fresh(), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
		require.True(t, ok)
		var out []string
		for _, it := range lf.Items {
			out = append(out, it.Key)
		}
		return out
	}
	require.Equal(t, keys("shop", "sell"), keys("give"))
	give := openPath(t, ctx, "Give")
	b := buttonByAria(t, give, "Give Trail Ration, 3 of them, in your pack")
	require.Equal(t, 3, b.Item.Count)
	whom := buttons.Open(ctx.Fresh(), b.Id, 3, false).Level
	to := buttonByAria(t, whom, "Give Trail Ration to Skeleton")
	res := buttons.Press(ctx.Fresh(), to.Id, false)
	require.True(t, res.OK)
	_, ref := pileOf(user, pack[0])
	require.Equal(t, "give "+ref+" #100", res.Line)
}

// Review A-009: a stack button's face reads what the inventory panel's tile
// reads for that item: Char.Inventory names it with NameFor (stackItems) and
// types it from its spec, so a finder-only bauble's face is its finder's
// own name, and anyone else's the trinket's.
func TestInteract_StackFaceIsThePanelsIcon(t *testing.T) {
	user, room, horse := finderBaubleScene(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	was := user.Character.Items
	t.Cleanup(func() { user.Character.Items = was })
	for _, finder := range []int{user.UserId, user.UserId + 1000} {
		itm := horse(finder)
		user.Character.Items = []items.Item{itm}
		lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"give"}})
		require.True(t, ok)
		require.Len(t, lf.Items, 1)
		spec := itm.GetSpec()
		require.Equal(t, &buttons.ItemFace{Name: itm.NameFor(user.UserId), Type: string(spec.Type), Subtype: string(spec.Subtype), Count: 1},
			lf.Items[0].Item, "found by %d", finder)
		mine := finder == user.UserId
		require.Equal(t, mine, lf.Items[0].Item.Name == "Painted Wooden Horse", "found by %d: %q", finder, lf.Items[0].Item.Name)
	}
}
