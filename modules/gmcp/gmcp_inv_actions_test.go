package gmcp

import (
	"encoding/json"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func seedGMCPInvFixtures(t *testing.T) (swordId, potionId int) {
	t.Helper()
	swordId = 96101
	potionId = 96102
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		swordId:  {ItemId: swordId, Name: `Test Shortsword`, NameSimple: `shortsword`, Type: items.Weapon, Subtype: items.Wearable, Value: 10},
		potionId: {ItemId: potionId, Name: `Test Salve`, NameSimple: `salve`, Type: items.Potion, Subtype: items.Drinkable, Uses: 1, Value: 5},
	}))
	return swordId, potionId
}

func TestGMCPInventory_BackpackHasEquippableJSON(t *testing.T) {
	swordId, potionId := seedGMCPInvFixtures(t)
	const uid = 99601
	u := users.NewTestUser(uid, `invuser`, `InvUser`, uint64(uid))
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))

	mod := &GMCPCharModule{}
	u.Character.Items = []items.Item{items.New(potionId)}
	raw, name := mod.GetCharNode(u, `Char.Inventory`)
	require.Equal(t, `Char.Inventory`, name)
	b, err := json.Marshal(raw)
	require.NoError(t, err)
	require.Contains(t, string(b), `"hasEquippable":false`)

	// Add weapon -> hasEquippable must serialize as true.
	u.Character.Items = append(u.Character.Items, items.New(swordId))
	raw2, _ := mod.GetCharNode(u, `Char.Inventory`)
	b2, err := json.Marshal(raw2)
	require.NoError(t, err)
	require.Contains(t, string(b2), `"hasEquippable":true`)
}

func TestGMCPInventoryActions_RequestResponseAndDropWorn(t *testing.T) {
	swordId, potionId := seedGMCPInvFixtures(t)
	const uid = 99602
	const rid = 99602
	u := users.NewTestUser(uid, `invopuser`, `InvOpUser`, uint64(uid))
	u.Character.RoomId = rid
	room := &rooms.Room{RoomId: rid, Zone: `test`, Title: `Test Room`}
	room.AddPlayer(uid)
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{rid: room}, nil))
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPOut`) })

	sword := items.New(swordId)
	potion := items.New(potionId)
	u.Character.Equipment.Weapon = sword
	u.Character.Items = []items.Item{potion}

	mod := &GMCPModule{}
	drainGMCPOut := func() []GMCPOut {
		var out []GMCPOut
		for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
			if g, ok := e.(GMCPOut); ok && g.UserId == uid {
				out = append(out, g)
			}
		}
		return out
	}

	// 1. Valid backpack request -> emits Char.InventoryActions with lowercase JSON tags.
	reqBytes, _ := json.Marshal(map[string]any{
		`seq`:        7,
		`handle`:     potion.UUID.String(),
		`collection`: `backpack`,
	})
	_ = events.DrainQueuedByTypeForTest(`GMCPOut`)
	mod.handleCharOp(GMCPCharOp{
		ConnectionId: u.ConnectionId(),
		Command:      `Char.Inventory.Actions`,
		Payload:      reqBytes,
	})
	outs := drainGMCPOut()
	require.Len(t, outs, 1)
	require.Equal(t, `Char.InventoryActions`, outs[0].Module)
	b, err := json.Marshal(outs[0].Payload)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(b, &decoded))
	require.Equal(t, float64(7), decoded[`seq`])
	require.Equal(t, potion.UUID.String(), decoded[`handle`])
	require.Equal(t, `backpack`, decoded[`collection`])
	require.Equal(t, `Test Salve`, decoded[`name`])
	acts, ok := decoded[`actions`].([]any)
	require.True(t, ok)
	require.NotEmpty(t, acts)
	first := acts[0].(map[string]any)
	require.Equal(t, `Look`, first[`label`])
	require.Equal(t, `inspect`, first[`group`])
	require.Equal(t, true, first[`default`])

	// 2. Stale handle -> emits Char.InventoryActions with non-nil empty JSON array "actions":[].
	staleBytes, _ := json.Marshal(map[string]any{
		`seq`:        8,
		`handle`:     `00000000-0000-0000-0000-000000000000`,
		`collection`: `backpack`,
	})
	mod.handleCharOp(GMCPCharOp{
		ConnectionId: u.ConnectionId(),
		Command:      `Char.Inventory.Actions`,
		Payload:      staleBytes,
	})
	outs = drainGMCPOut()
	require.Len(t, outs, 1)
	sb, err := json.Marshal(outs[0].Payload)
	require.NoError(t, err)
	require.Contains(t, string(sb), `"actions":[]`)

	// 3. Invalid collection -> emits nothing, does not panic.
	badCol, _ := json.Marshal(map[string]any{
		`seq`:        9,
		`handle`:     potion.UUID.String(),
		`collection`: `floor`,
	})
	mod.handleCharOp(GMCPCharOp{
		ConnectionId: u.ConnectionId(),
		Command:      `Char.Inventory.Actions`,
		Payload:      badCol,
	})
	require.Empty(t, drainGMCPOut())

	// 4. Nil room for authenticated user -> emits empty "actions":[] without panicking (BAR A-001).
	u.Character.RoomId = 999999 // nonexistent room -> LoadRoom returns nil
	mod.handleCharOp(GMCPCharOp{
		ConnectionId: u.ConnectionId(),
		Command:      `Char.Inventory.Actions`,
		Payload:      reqBytes,
	})
	outs = drainGMCPOut()
	require.Len(t, outs, 1)
	nb, err := json.Marshal(outs[0].Payload)
	require.NoError(t, err)
	require.Contains(t, string(nb), `"actions":[]`)
	u.Character.RoomId = rid

	// 5. Char.Inventory.DropWorn -> atomically removes worn sword and drops to floor.
	dropBytes, _ := json.Marshal(map[string]any{`handle`: sword.UUID.String()})
	mod.handleCharOp(GMCPCharOp{
		ConnectionId: u.ConnectionId(),
		Command:      `Char.Inventory.DropWorn`,
		Payload:      dropBytes,
	})
	require.False(t, u.Character.Equipment.Weapon.IsValid())
	require.Len(t, room.Items, 1)
	require.Equal(t, sword.UUID, room.Items[0].UUID)
}
