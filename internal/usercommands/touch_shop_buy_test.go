package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/stretchr/testify/require"
)

func TestBuyQuantityOptions(t *testing.T) {
	require.Nil(t, buyQuantityOptions(0, true))
	require.Nil(t, buyQuantityOptions(1, true))

	require.Equal(t, []buyQtyOption{
		{key: "x1", label: "x1", qty: 1},
		{key: "all", label: "All (2)", qty: 2, all: true},
	}, buyQuantityOptions(2, true))

	require.Equal(t, []buyQtyOption{
		{key: "all", label: "All (2)", qty: 2, all: true},
	}, buyQuantityOptions(2, false))

	require.Equal(t, []buyQtyOption{
		{key: "x1", label: "x1", qty: 1},
		{key: "all", label: "All (5)", qty: 5, all: true},
	}, buyQuantityOptions(5, true))

	require.Equal(t, []buyQtyOption{
		{key: "x1", label: "x1", qty: 1},
		{key: "x5", label: "x5", qty: 5},
		{key: "x10", label: "x10", qty: 10},
		{key: "all", label: "All (20)", qty: 20, all: true},
	}, buyQuantityOptions(20, true))

	require.Equal(t, []buyQtyOption{
		{key: "x5", label: "x5", qty: 5},
		{key: "x10", label: "x10", qty: 10},
		{key: "all", label: "All (20)", qty: 20, all: true},
	}, buyQuantityOptions(20, false))

	require.Equal(t, []buyQtyOption{
		{key: "x1", label: "x1", qty: 1},
		{key: "x5", label: "x5", qty: 5},
		{key: "x10", label: "x10", qty: 10},
		{key: "x20", label: "x20", qty: 20},
		{key: "x50", label: "x50", qty: 50},
		{key: "all", label: "All (100)", qty: 100, all: true},
	}, buyQuantityOptions(100, true))

	require.Equal(t, []buyQtyOption{
		{key: "x1", label: "x1", qty: 1},
		{key: "x5", label: "x5", qty: 5},
		{key: "x10", label: "x10", qty: 10},
		{key: "x20", label: "x20", qty: 20},
	}, buyQuantityOptions(-1, true))

	require.Equal(t, []buyQtyOption{
		{key: "x5", label: "x5", qty: 5},
		{key: "x10", label: "x10", qty: 10},
		{key: "x20", label: "x20", qty: 20},
	}, buyQuantityOptions(-1, false))
}

func TestInteract_ShopBuyStaysOpenAndLongPressOpensQuantityPicker(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	shops.IsolateForTest(t)
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	ana := shopkeeper(t, room, 102, "Ana")

	// Finite multi-stock (20): Stay=true, stable key item:10001, LongSub
	// opens leaf-only depth-4 picker whose Back returns to Buy (#1097).
	ana.Character.Shop = characters.Shop{
		{ItemId: 10001, Quantity: 20, QuantityMax: 20},
	}
	buyLF, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{
		Slot: buttons.RoleInteract,
		Path: []string{"shop", "buy"},
	})
	require.True(t, ok)
	require.True(t, buyLF.Stay, "Shop > Buy stays open after a purchase (#1097)")
	require.Len(t, buyLF.Items, 1)
	sword := buyLF.Items[0]
	require.Equal(t, "item:10001", sword.Key)
	require.Equal(t, "buy Iron Sword", sword.Line)
	require.Equal(t, "qty:item:10001", sword.LongSub)

	qtyLF, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{
		Slot: buttons.RoleInteract,
		Path: []string{"shop", "buy", "qty:item:10001"},
	})
	require.True(t, ok)
	require.True(t, qtyLF.Stay)
	require.Len(t, qtyLF.Items, 4)
	require.Equal(t, "x1", qtyLF.Items[0].Label)
	require.Equal(t, "buy Iron Sword", qtyLF.Items[0].Line)
	require.Equal(t, "x5", qtyLF.Items[1].Label)
	require.Equal(t, "buy 5 Iron Sword", qtyLF.Items[1].Line)
	require.Equal(t, "x10", qtyLF.Items[2].Label)
	require.Equal(t, "buy 10 Iron Sword", qtyLF.Items[2].Line)
	require.Equal(t, "All (20)", qtyLF.Items[3].Label)
	require.Equal(t, "buy 20 Iron Sword", qtyLF.Items[3].Line)

	// End-to-end Open + Back + RefreshStay via buttons package (CAR A-002):
	// Back from the quantity picker returns to Buy, and when stock drops to 1
	// RefreshStay steps back to Buy rather than Shop.
	for _, sr := range []bool{false, true} {
		ana.Character.Shop = characters.Shop{
			{ItemId: 10001, Quantity: 20, QuantityMax: 20},
		}
		ctx := interactCtx(user, room)
		ctx.ScreenReader = sr
		buttons.Forget(user.UserId)
		buttons.BuildTop(ctx)
		lvl1 := buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
		var shopId string
		for _, b := range lvl1.Items {
			if b.Label == "Shop" {
				shopId = b.Id
			}
		}
		require.NotEmpty(t, shopId)
		lvl2 := buttons.Open(ctx.Fresh(), shopId, 2, false).Level
		var buyId string
		for _, b := range lvl2.Items {
			if b.Label == "Buy" {
				buyId = b.Id
			}
		}
		require.NotEmpty(t, buyId)
		lvl3 := buttons.Open(ctx.Fresh(), buyId, 3, false).Level
		require.Len(t, lvl3.Items, 1)
		qtyRes := buttons.Open(ctx.Fresh(), lvl3.Items[0].Id, 4, !sr)
		require.False(t, qtyRes.Reset, "quantity picker opens (sr=%v)", sr)
		require.NotNil(t, qtyRes.Level.Back)
		require.Equal(t, "Buy", qtyRes.Level.Back.Label, "Back returns to Buy (sr=%v)", sr)
		require.Len(t, qtyRes.Level.Items, 4, "no duplicate 1x item on screen reader (sr=%v)", sr)

		// Drop stock to 1 and RefreshStay -> steps back to Buy (not Shop).
		buttons.NoteStay(user.UserId)
		ana.Character.Shop[0].Quantity = 1
		ref, handled := buttons.RefreshStay(ctx.Fresh())
		require.True(t, handled)
		require.False(t, ref.Reset)
		require.NotNil(t, ref.Level.Back)
		require.Equal(t, "Shop", ref.Level.Back.Label, "RefreshStay stepped back to Buy, whose Back is Shop (sr=%v)", sr)
		require.Len(t, ref.Level.Items, 1)

		// Drop stock to 0 (with QuantityMax > 0 so Ana is still a merchant,
		// just sold out) and RefreshStay from Buy -> steps back to Shop (CAR A-005).
		buttons.NoteStay(user.UserId)
		ana.Character.Shop = characters.Shop{{ItemId: 10001, Quantity: 0, QuantityMax: 1}}
		ref2, handled2 := buttons.RefreshStay(ctx.Fresh())
		require.True(t, handled2)
		require.False(t, ref2.Reset)
		for _, b := range ref2.Level.Items {
			require.NotEqual(t, "Buy", b.Label, "Shop omits Buy when stock is empty (CAR A-005)")
		}
	}

	// Unlimited stock (Quantity <= 0): LongSub set, picker offers x1, x5, x10, x20.
	ana.Character.Shop = characters.Shop{
		{ItemId: 10001, Quantity: 0, QuantityMax: 0},
	}
	buyLF, ok = interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{
		Slot: buttons.RoleInteract,
		Path: []string{"shop", "buy"},
	})
	require.True(t, ok)
	require.Len(t, buyLF.Items, 1)
	require.Equal(t, "qty:item:10001", buyLF.Items[0].LongSub)
	unlimLF, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{
		Slot: buttons.RoleInteract,
		Path: []string{"shop", "buy", "qty:item:10001"},
	})
	require.True(t, ok)
	require.Len(t, unlimLF.Items, 4)
	require.Equal(t, "x20", unlimLF.Items[3].Label)
	require.Equal(t, "buy 20 Iron Sword", unlimLF.Items[3].Line)
}

func TestInteract_ShopListRunsListAndOpensBuy(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	shops.IsolateForTest(t)
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	ana := shopkeeper(t, room, 102, "Ana")
	ana.Character.Shop = characters.Shop{
		{ItemId: 10001, Quantity: 5, QuantityMax: 5},
	}

	ctx := interactCtx(user, room)
	buttons.BuildTop(ctx)
	lvl1 := buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
	var shopId string
	for _, b := range lvl1.Items {
		if b.Label == "Shop" {
			shopId = b.Id
		}
	}
	require.NotEmpty(t, shopId)
	lvl2 := buttons.Open(ctx.Fresh(), shopId, 2, false).Level
	var listBtn buttons.Button
	for _, b := range lvl2.Items {
		if b.Label == "List" {
			listBtn = b
		}
	}
	require.NotEmpty(t, listBtn.Id)
	require.True(t, listBtn.Opens, "List opens Buy when merchant has stock (#1102)")

	// Opening List returns Line="list" and opens Shop > Buy (Stay=true).
	res := buttons.Open(ctx.Fresh(), listBtn.Id, 3, false)
	require.False(t, res.Reset)
	require.Equal(t, "list", res.Line)
	require.True(t, res.Level.Stay)
	require.Len(t, res.Level.Items, 1)
	require.NotNil(t, res.Level.Back)
	require.Equal(t, "Shop", res.Level.Back.Label)

	// Long-pressing an item in the Buy level opened via List still labels Back "Buy".
	qty := buttons.Open(ctx.Fresh(), res.Level.Items[0].Id, 4, true)
	require.False(t, qty.Reset)
	require.Empty(t, qty.Line)
	require.NotNil(t, qty.Level.Back)
	require.Equal(t, "Buy", qty.Level.Back.Label)

	// When the merchant is sold out, List does not open Buy; it just presses "list".
	ana.Character.Shop = characters.Shop{
		{ItemId: 10001, Quantity: 0, QuantityMax: 5},
	}
	lvl1 = buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), 5, false).Level
	for _, b := range lvl1.Items {
		if b.Label == "Shop" {
			shopId = b.Id
		}
	}
	lvl2 = buttons.Open(ctx.Fresh(), shopId, 6, false).Level
	listBtn = buttons.Button{}
	for _, b := range lvl2.Items {
		if b.Label == "List" {
			listBtn = b
		}
	}
	require.NotEmpty(t, listBtn.Id)
	require.False(t, listBtn.Opens, "sold-out shop List runs list without opening Buy")
	press := buttons.Press(ctx.Fresh(), listBtn.Id, false)
	require.True(t, press.OK)
	require.Equal(t, "list", press.Line)
}
