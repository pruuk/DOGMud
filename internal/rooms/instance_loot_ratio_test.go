package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// TestSpawnMob_InstanceLootUsesValueRatio verifies that SpawnMob in a paid
// instance room (gold_paid = 1500) equips LootPool items using
// bal.InstanceLootValueRatio (0.55), producing Affixed=true items whose
// EffectiveValue() is scaled by ~0.55 rather than 1.0.
func TestSpawnMob_InstanceLootUsesValueRatio(t *testing.T) {
	const (
		mobId    = 7871
		roomId   = 7872
		itemId   = 9871
		goldPaid = 1500
		runs     = 20
	)

	cfg := configs.GetConfig()
	cfg.Balance.LootBudgetScalar = 7.0
	cfg.Balance.InstanceLootValueRatio = 0.55
	cfg.Balance.InstanceStatPoolCap = 50000
	configs.SetConfigForTest(t, cfg)

	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		itemId: {
			ItemId:             itemId,
			Name:               "Instance Test Cuirass",
			Type:               items.Body,
			Subtype:            items.Wearable,
			Value:              400,
			PhysicalMitigation: 10,
		},
	}))

	var totalVal int
	for seed := int64(1); seed <= runs; seed++ {
		cleanupMobs := mobs.SeedMobsForTest(map[int]*mobs.Mob{
			mobId: {
				MobId:    mobId,
				Zone:     "Crash Site Interior",
				LootPool: []int{itemId},
				Character: characters.Character{
					Name: "Instance Loot Probe",
				},
			},
		}, map[int]*mobs.Mob{})

		room := &Room{
			RoomId:    roomId,
			Zone:      "Crash Site Interior",
			SpawnInfo: []SpawnInfo{{MobId: mobId, StatPool: 1}},
		}
		room.SetTempData("gold_paid", goldPaid)

		restoreRand := util.SetRandForTest(seed)
		room.Prepare(false)
		restoreRand()

		ids := room.GetMobs()
		require.Len(t, ids, 1, "seed %d: expected exactly one spawned mob", seed)
		m := mobs.GetInstance(ids[0])
		require.NotNil(t, m, "seed %d: mob instance should exist", seed)

		worn := m.Character.Equipment.Body
		require.Equal(t, itemId, worn.ItemId, "seed %d: mob should wear loot_pool cuirass", seed)
		require.True(t, worn.Affixed, "seed %d: 1500g instance loot should be Affixed=true", seed)
		require.NotNil(t, worn.Spec, "seed %d: affixed item should carry per-instance Spec", seed)

		val := worn.EffectiveValue()
		// At 1500g * 0.55 = 825g mean, even a +4 sigma roll is well below 1200g;
		// passing ratio=1.0 would land around 1500g.
		require.Greater(t, val, 400, "seed %d: EffectiveValue=%d unexpectedly low", seed, val)
		require.Less(t, val, 1200, "seed %d: EffectiveValue=%d looks un-discounted (expected ~0.55x of 1500g)", seed, val)
		totalVal += val

		cleanupMobs()
	}

	meanVal := float64(totalVal) / float64(runs)
	// Expected mean: ~1500 * 0.55 = 825g.
	if meanVal < 650 || meanVal > 1000 {
		t.Fatalf("mean EffectiveValue across %d spawns = %.1f, want within [650, 1000] (~825g at 0.55 ratio)", runs, meanVal)
	}
}
