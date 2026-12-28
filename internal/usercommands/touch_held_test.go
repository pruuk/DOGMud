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

// onlyActions is the actions of the one item Items lists (skipping the
// non-submenu "Equip all" command button when present).
func onlyActions(t *testing.T, ctx *buttons.Context) []buttons.Item {
	t.Helper()
	var subItems []buttons.Item
	for _, it := range heldLevel(t, ctx) {
		if it.Opens {
			subItems = append(subItems, it)
		}
	}
	require.Len(t, subItems, 1, "premise: one item held")
	return heldLevel(t, ctx, subItems[0].Sub)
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
	require.Equal(t, []string{`equip-all`, b1.UUID.String(), b2.UUID.String(), tonicKey, rationKey, swordKey}, heldKeys(heldLevel(t, ctx)))

	require.Equal(t, []string{"Equip everything you can from your backpack",
		"Storm Bracer, worn #1", "Storm Bracer, worn #2",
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
	// Worn/carried stale-press isolation (B31): losing a carried copy while
	// wearing an identical twin makes Look at stale too, and unequipping a
	// worn item makes its Look at stale even though it moved to the pack.
	put([]items.Item{items.New(heldBracerId)}, nil, nil, []items.Item{items.New(heldBracerId)})
	var twins []buttons.Item
	for _, it := range heldLevel(t, ctx) {
		if it.Opens {
			twins = append(twins, it)
		}
	}
	require.Len(t, twins, 2, "premise: worn bracer and pack bracer")
	wornActs := byKey(heldLevel(t, ctx, twins[0].Sub))
	packActs := byKey(heldLevel(t, ctx, twins[1].Sub))
	c.Items = nil
	require.False(t, packActs[`look`].Holds(ctx), "carried Look at goes stale when pack copy leaves even with a worn twin")
	put(nil, nil, nil, []items.Item{c.Equipment.Wrist1})
	require.False(t, wornActs[`look`].Holds(ctx), "worn Look at goes stale when unequipped to pack")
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
		var subItem buttons.Item
		for _, it := range list {
			if it.Opens {
				subItem = it
				break
			}
		}
		require.True(t, subItem.Opens, "%s: premise: item submenu present", hc.name)
		actionsNow := heldLevel(t, ctx, subItem.Sub)
		for _, a := range append(actionsNow, list...) {
			require.True(t, a.Holds(ctx), "%s: %s presses while held", hc.name, a.Key)
		}
		put(nil, nil, nil, nil)
		for _, a := range append(actionsNow, list...) {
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
// decisions). Tapping an action while asleep wakes the character and runs it
// as typed play does (owner 2026-12-21).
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

// Owner 2026-12-21 ("Inv" when empty-handed): Face shows "Inv" (Opens: false)
// and Line runs "inventory" when wearing and carrying nothing across all
// states (Free, Asleep, Combat), while long-press returns false. Holding a
// single item in any of the four places flips back to "Items" (Opens: true)
// with no direct Line. Nil context or nil Character stays safe.
func TestItems_FaceShowsInvWhenEmptyAndItemsWhenHolding(t *testing.T) {
	face, ok := heldProvider{}.Face(nil)
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: `Items`, Aria: `Your items`, Opens: true}, face)
	_, ok = heldProvider{}.Line(nil, false)
	require.False(t, ok)

	user, room, put := heldScene(t)
	put(nil, nil, nil, nil)
	for _, st := range []string{buttons.StateFree, buttons.StateAsleep, buttons.StateCombat} {
		ctx := heldCtx(user, room, st)
		face, ok := heldProvider{}.Face(ctx)
		require.True(t, ok, st)
		require.Equal(t, buttons.Face{Label: `Inv`, Aria: `Inventory`, Opens: false}, face, st)
		line, ok := heldProvider{}.Line(ctx, false)
		require.True(t, ok, st)
		require.Equal(t, `inventory`, line, st)
		_, ok = heldProvider{}.Line(ctx, true)
		require.False(t, ok, "long press does not run inventory (%s)", st)
	}

	nilCharCtx := heldCtx(&users.UserRecord{}, room, buttons.StateFree)
	face, ok = heldProvider{}.Face(nilCharCtx)
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: `Inv`, Aria: `Inventory`, Opens: false}, face)

	for _, c := range []heldCase{
		{name: `worn`, place: placeWorn, item: heldBracerId},
		{name: `bandolier`, place: placeBandolier, item: testTonicId},
		{name: `bag`, place: placeBag, item: testRationId},
		{name: `pack`, place: placePack, item: testRationId},
	} {
		putCase(user, put, c)
		ctx := heldCtx(user, room, buttons.StateFree)
		face, ok := heldProvider{}.Face(ctx)
		require.True(t, ok, c.name)
		require.Equal(t, buttons.Face{Label: `Items`, Aria: `Your items`, Opens: true}, face, c.name)
		_, ok = heldProvider{}.Line(ctx, false)
		require.False(t, ok, c.name)
		require.NotEmpty(t, heldLevel(t, ctx), "HasAnyItem agrees with heldPiles (%s)", c.name)
	}
}

// Store (owner 2026-12-21) shows in a storage room only (and awake only, per
// R22), on what storage add stores from where it looks: the pack and the
// component bag, never quest gear, a bandolier item or a worn one. Its line
// is Put in's, a press stores one, and it is stale once the pile has gone.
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

	// R22: Store is hidden asleep so it does not reveal room.IsStorage.
	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	require.NotContains(t, heldKeys(onlyActions(t, heldCtx(user, room, buttons.StateAsleep))), `store`, "no Store asleep (R22)")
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
// one from the list, so no list button is a Group. Checked both for a
// two-action component bag ration and a genuinely single-action worn item
// in combat (Look at only), through buttons.Open/rollup.
func TestItems_AnItemAlwaysOpensItsActions(t *testing.T) {
	user, room, put := heldScene(t)
	put(nil, nil, []items.Item{items.New(testRationId)}, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	list, actionsLv := openHeld(t, ctx, "Trail Ration, in your component bag")
	require.Len(t, list.Items, 1, "the list, with the one ration")
	require.True(t, list.Items[0].Opens)
	require.Equal(t, []string{"Look at Trail Ration", "Take out Trail Ration"}, arias(actionsLv))
	require.NotNil(t, actionsLv.Back, "the actions sit under the list")

	// A genuinely single-action item (worn bracer in combat: Look at alone)
	// still opens its menu rather than rolling up into a direct action.
	addSkeleton(t, room, 100)
	fight(t, user)
	put([]items.Item{items.New(heldBracerId)}, nil, nil, nil)
	combatCtx := heldCtx(user, room, buttons.StateCombat)
	list, actionsLv = openHeld(t, combatCtx, "Storm Bracer, worn")
	require.Len(t, list.Items, 1, "the list, with the one worn bracer")
	require.True(t, list.Items[0].Opens, "single-action item still opens")
	require.Equal(t, []string{"Look at Storm Bracer"}, arias(actionsLv))
	require.NotNil(t, actionsLv.Back, "the single action sits under the list")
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

	// Two copies of a two-use potion: three consecutive quaffs keep the menu
	// open (LevelFace.Step refreshes lv.desc so consuming u1 on tap 3 still
	// tracks u2), and the fourth quaff empties the stack and resets.
	put(nil, []items.Item{items.New(heldDraughtId), items.New(heldDraughtId)}, nil, nil)
	_, lv = openHeld(t, ctx, "Twin Draught, 2 of them, in your bandolier")
	for tap := 1; tap <= 3; tap++ {
		res = pressStay(t, ctx, lv, "Quaff Twin Draught")
		require.False(t, res.Reset, "tap %d keeps the menu open", tap)
		require.Equal(t, arias(lv), arias(res.Level), "tap %d stays on Twin Draught's actions", tap)
		lv = res.Level
	}
	res = pressStay(t, ctx, lv, "Quaff Twin Draught")
	require.True(t, res.Reset, "tap 4 consumes the last use and resets to top")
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
// (Remove, Wear, Wield, Drop) lands on the Items list rather than morphing
// into another item's menu or jumping to the top.
func TestItems_AnItemGoneLandsOnTheList(t *testing.T) {
	user, room, put := heldScene(t)
	ctx := heldCtx(user, room, buttons.StateFree)

	put([]items.Item{items.New(heldBracerId)}, nil, nil, []items.Item{items.New(testSellItemId)})
	_, lv := openHeld(t, ctx, "Storm Bracer, worn")
	res := pressStay(t, ctx, lv, "Remove Storm Bracer")
	require.Empty(t, user.Character.GetAllWornItems(), "premise: removed")
	require.False(t, res.Reset)
	require.Equal(t, lv.Seq, res.Level.Seq)
	require.Equal(t, []string{"Equip everything you can from your backpack", "Storm Bracer, in your pack", "Iron Sword, in your pack"}, arias(res.Level), "the Items list")
	require.Nil(t, res.Level.Back, "the list is Items' first level")

	// Wear the last carried copy of a bracer: heldAt's UUID fallback must not
	// match the newly worn bracer; the deck steps back to the Items list.
	put(nil, nil, nil, []items.Item{items.New(heldBracerId), items.New(testSellItemId)})
	_, lv = openHeld(t, ctx, "Storm Bracer, in your pack")
	res = pressStay(t, ctx, lv, "Wear Storm Bracer")
	require.Len(t, user.Character.GetAllWornItems(), 1, "premise: worn")
	require.False(t, res.Reset)
	require.Equal(t, lv.Seq, res.Level.Seq)
	require.Equal(t, []string{"Equip everything you can from your backpack", "Storm Bracer, worn", "Iron Sword, in your pack"}, arias(res.Level), "Wear lands on the Items list, not [Remove, Look at]")
	require.Nil(t, res.Level.Back, "the list is Items' first level")

	// Wield the last carried copy of a weapon: same rule.
	put(nil, nil, nil, []items.Item{items.New(testSellItemId)})
	_, lv = openHeld(t, ctx, "Iron Sword, in your pack")
	res = pressStay(t, ctx, lv, "Wield Iron Sword")
	require.Len(t, user.Character.GetAllWornItems(), 1, "premise: wielded")
	require.False(t, res.Reset)
	require.Equal(t, []string{"Iron Sword, worn"}, arias(res.Level), "Wield lands on the Items list")

	put(nil, nil, nil, []items.Item{items.New(testRationId), items.New(testSellItemId)})
	_, lv = openHeld(t, ctx, "Trail Ration, in your pack")
	res = pressStay(t, ctx, lv, "Drop Trail Ration")
	require.False(t, res.Reset)
	require.Equal(t, []string{"Equip everything you can from your backpack", "Iron Sword, in your pack"}, arias(res.Level), "the Items list")

	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	_, lv = openHeld(t, ctx, "Trail Ration, in your pack")
	res = pressStay(t, ctx, lv, "Drop Trail Ration")
	require.True(t, res.Reset, "nothing left to list: the top")
}

// Owner 2026-12-21: with nothing worn or carried, the cell shows "Inv"
// (Opens: false), pressing it sends "inventory", and Open answers Reset.
func TestItems_ATapWithNothingHeld(t *testing.T) {
	user, room, put := heldScene(t)
	put(nil, nil, nil, nil)
	ctx := heldCtx(user, room, buttons.StateFree)
	top := topByCell(t, user, room, uprightDeck, buttons.RoleItems)
	require.Contains(t, top, buttons.RoleItems, "the cell shows")
	require.Equal(t, `Inv`, top[buttons.RoleItems].Label)
	require.False(t, top[buttons.RoleItems].Opens)
	press := buttons.Press(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleItems), false)
	require.True(t, press.OK)
	require.Equal(t, `inventory`, press.Line)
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

// Smoke follow-up: Items lists "Equip all" first out of combat when the
// backpack holds at least one equippable item, omits it when empty / only
// non-equippables / in combat, and refuses a stale press if combat begins or
// the equippable item leaves the backpack.
func TestItems_EquipAllButton(t *testing.T) {
	user, room, put := heldScene(t)
	freeCtx := heldCtx(user, room, buttons.StateFree)

	// Non-equippable item only -> omitted.
	put(nil, nil, nil, []items.Item{items.New(testRationId)})
	require.NotContains(t, heldKeys(heldLevel(t, freeCtx)), `equip-all`)

	// Worn equippable only (pack empty) -> omitted.
	put([]items.Item{items.New(heldBracerId)}, nil, nil, nil)
	require.NotContains(t, heldKeys(heldLevel(t, freeCtx)), `equip-all`)

	// Equippable in backpack out of combat -> first item, sends "equip all".
	put(nil, nil, nil, []items.Item{items.New(testSellItemId)})
	lv := heldLevel(t, freeCtx)
	require.Equal(t, `equip-all`, lv[0].Key)
	require.Equal(t, `Equip all`, lv[0].Label)
	require.Equal(t, `equip all`, lv[0].Line)
	require.True(t, lv[0].Holds(freeCtx))

	// In combat -> omitted and previously built button goes stale.
	addSkeleton(t, room, 100)
	fight(t, user)
	combatCtx := heldCtx(user, room, buttons.StateCombat)
	require.NotContains(t, heldKeys(heldLevel(t, combatCtx)), `equip-all`)
	require.False(t, lv[0].Holds(combatCtx))

	// Leave combat, remove backpack item -> stale.
	user.Character.CombatPhase = combatphase.NewMachine()
	put(nil, nil, nil, nil)
	require.False(t, lv[0].Holds(freeCtx))
}
