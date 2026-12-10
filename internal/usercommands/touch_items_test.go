package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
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
// order; a buff row carries none. A shop row is not a held stack: no count.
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
	require.Nil(t, lf.Items[2].Item, "a buff row has no icon")
}
