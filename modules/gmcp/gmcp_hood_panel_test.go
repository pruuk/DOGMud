package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestEquipmentPanel_HoodAndUnhoodSerializationAndRefresh(t *testing.T) {
	const (
		lanternCondId = 9450
		torchCondId   = 9451
		lanternItemId = 9450
		torchItemId   = 9451
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		lanternCondId: {
			ConditionId:   lanternCondId,
			Name:          "Lantern Light",
			Effects:       map[conditions.EffectKind]conditions.EffectValue{conditions.EffectLightStrength: {Literal: 80}},
			Flags:         []conditions.Flag{conditions.Adjustable},
			TriggerCount:  conditions.TriggersLeftUnlimited,
			RoundInterval: 1,
		},
		torchCondId: {
			ConditionId:   torchCondId,
			Name:          "Torch Light",
			Effects:       map[conditions.EffectKind]conditions.EffectValue{conditions.EffectLightStrength: {Literal: 60}},
			TriggerCount:  conditions.TriggersLeftUnlimited,
			RoundInterval: 1,
		},
	})
	t.Cleanup(restoreConds)

	restoreItems := items.SeedItemsForTest(map[int]*items.ItemSpec{
		lanternItemId: {
			ItemId:           lanternItemId,
			Name:             "hooded lantern",
			Type:             items.Light,
			Subtype:          items.Wearable,
			WornConditionIds: []int{lanternCondId},
		},
		torchItemId: {
			ItemId:           torchItemId,
			Name:             "torch",
			Type:             items.Light,
			Subtype:          items.Wearable,
			WornConditionIds: []int{torchCondId},
		},
	})
	t.Cleanup(restoreItems)

	u := users.NewTestUser(99450, "hooduser", "HoodUser", 99450)
	require.NoError(t, u.Character.Validate())
	r := &rooms.Room{RoomId: 99450, Title: "Lit Room"}
	u.Character.RoomId = r.RoomId

	// 1. Worn hooded lantern: Hoodable=true, Hooded=false.
	_, worn, why := u.Character.Wear(items.New(lanternItemId))
	require.True(t, worn, why)
	findLight := func() *GMCPCharModule_Payload_Inventory_Item {
		for _, sl := range buildWornSlots(u.Character) {
			if sl.SlotKey == `light` {
				return sl.Item
			}
		}
		return nil
	}
	light := findLight()
	require.NotNil(t, light)
	require.True(t, light.Hoodable)
	require.False(t, light.Hooded)

	// 2. Hood -> Hooded=true AND queues EquipmentChange{StateOnly: true} -> Char.Inventory refresh.
	events.DrainQueuedEquipmentChangesForTest()
	events.DrainQueuedByTypeForTest(`GMCPCharUpdate`)
	_, err := usercommands.Hood("", u, r, 0)
	require.NoError(t, err)
	light = findLight()
	require.True(t, light.Hoodable)
	require.True(t, light.Hooded)

	eqChanges := events.DrainQueuedEquipmentChangesForTest()
	require.Len(t, eqChanges, 1)
	require.True(t, eqChanges[0].StateOnly)
	(&GMCPCharModule{}).equipmentChangeHandler(eqChanges[0])
	charUpdates := events.DrainQueuedByTypeForTest(`GMCPCharUpdate`)
	require.Len(t, charUpdates, 1)
	require.Equal(t, `Char.Inventory`, charUpdates[0].(GMCPCharUpdate).Identifier)

	// 3. Unhood -> Hooded=false AND queues EquipmentChange{StateOnly: true} -> Char.Inventory refresh (A-004).
	_, err = usercommands.Unhood("", u, r, 0)
	require.NoError(t, err)
	light = findLight()
	require.True(t, light.Hoodable)
	require.False(t, light.Hooded)

	eqChanges = events.DrainQueuedEquipmentChangesForTest()
	require.Len(t, eqChanges, 1)
	require.True(t, eqChanges[0].StateOnly)
	(&GMCPCharModule{}).equipmentChangeHandler(eqChanges[0])
	charUpdates = events.DrainQueuedByTypeForTest(`GMCPCharUpdate`)
	require.Len(t, charUpdates, 1)
	require.Equal(t, `Char.Inventory`, charUpdates[0].(GMCPCharUpdate).Identifier)

	// 4. Non-hoodable light (torch): Hoodable=false, Hooded=false.
	_, worn, why = u.Character.Wear(items.New(torchItemId))
	require.True(t, worn, why)
	light = findLight()
	require.NotNil(t, light)
	require.False(t, light.Hoodable)
	require.False(t, light.Hooded)
}
