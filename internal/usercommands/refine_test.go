package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ucRefineRawId = 98501
	ucRefineOutId = 98502
)

func seedUserCommandRefineSpecs(t *testing.T) {
	t.Helper()
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       ucRefineRawId,
		Name:         "Iron Ore",
		NameSimple:   "ore",
		IsComponent:  true,
		MaterialTier: 1,
		Value:        5,
		RefinesTo:    ucRefineOutId,
	})
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:       ucRefineOutId,
		Name:         "Iron Ingot",
		NameSimple:   "ingot",
		IsComponent:  true,
		MaterialTier: 1,
		Value:        5,
	})
}

func TestRefine_CommandRegisteredOutOfCombat(t *testing.T) {
	info, ok := userCommands["refine"]
	require.True(t, ok, "refine must be registered in userCommands")
	assert.False(t, info.AllowedInCombat, "refine must not be allowed in combat")
	assert.False(t, info.AllowedWhenDowned, "refine must not be allowed when downed")
	assert.False(t, info.AdminOnly, "refine must be a player command")
}

func TestRefine_BareListsCarriedMaterialsOrHint(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	seedUserCommandRefineSpecs(t)

	u, r := getTestUserAndRoom(t)
	prevItems := u.Character.Items
	prevComp := u.Character.ComponentItems
	t.Cleanup(func() {
		u.Character.Items = prevItems
		u.Character.ComponentItems = prevComp
	})

	// Empty inventory -> helpful hint.
	u.Character.Items = nil
	u.Character.ComponentItems = nil
	events.DrainQueuedMessagesForTest(u.UserId)

	handled, err := Refine("", u, r, events.CmdNone)
	require.NoError(t, err)
	assert.True(t, handled)
	outEmpty := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	assert.Contains(t, outEmpty, "not carrying any raw materials")

	// Carrying Poor x2 and Fine x1 -> lists quality prefixes, counts, and refined target.
	poor1 := items.New(ucRefineRawId)
	poor1.MaterialQuality = items.QualityPoor
	poor2 := items.New(ucRefineRawId)
	poor2.MaterialQuality = items.QualityPoor
	fine1 := items.New(ucRefineRawId)
	fine1.MaterialQuality = items.QualityFine
	u.Character.Items = []items.Item{poor1, poor2, fine1}

	events.DrainQueuedMessagesForTest(u.UserId)
	handled, err = Refine("", u, r, events.CmdNone)
	require.NoError(t, err)
	assert.True(t, handled)
	outList := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	assert.Contains(t, outList, "Poor Iron Ore")
	assert.Contains(t, outList, "(x2)")
	assert.Contains(t, outList, "Fine Iron Ore")
	assert.Contains(t, outList, "(x1)")
	assert.Contains(t, outList, "Iron Ingot")
}

func TestRefine_SuccessFailurePrefixStationChrysalisAndDarkness(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	seedUserCommandRefineSpecs(t)

	t.Run("success at any station emits player line and delivers refined item", func(t *testing.T) {
		cfg := configs.GetConfig()
		cfg.Balance.RefineBaseDifficulty = 10
		cfg.Balance.RefineTierDifficultyStep = 1
		cfg.Balance.CraftFloor = 1e-12
		configs.SetConfigForTest(t, cfg)

		u, r := getTestUserAndRoom(t)
		r.Station = "loom"
		r.Lamp = rooms.LampPtr(60)
		u.Character.Stats.Perception.ValueAdj = 5000
		u.Character.Items = []items.Item{items.New(ucRefineRawId)}
		u.Character.ComponentItems = nil

		events.DrainQueuedMessagesForTest(u.UserId)
		handled, err := Refine("iron ore", u, r, events.CmdNone)
		require.NoError(t, err)
		assert.True(t, handled)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, out, "You refine Iron Ore into")
		assert.Contains(t, out, "Iron Ingot")
		assert.NotContains(t, out, "—")
	})

	t.Run("failure ruins raw unit and emits failure line", func(t *testing.T) {
		cfg := configs.GetConfig()
		cfg.Balance.RefineBaseDifficulty = 1000000
		cfg.Balance.CraftFloor = 1e-12
		configs.SetConfigForTest(t, cfg)

		u, r := getTestUserAndRoom(t)
		r.Station = "forge"
		r.Lamp = rooms.LampPtr(60)
		u.Character.Stats.Perception.ValueAdj = 1
		u.Character.Items = []items.Item{items.New(ucRefineRawId), items.New(ucRefineRawId)}
		u.Character.ComponentItems = nil

		events.DrainQueuedMessagesForTest(u.UserId)
		handled, err := Refine("iron ore", u, r, events.CmdNone)
		require.NoError(t, err)
		assert.True(t, handled)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, out, "fails, ruining the material")
		assert.Len(t, u.Character.Items, 1, "failure must ruin exactly 1 unit")
	})

	t.Run("poor and fine prefix targeting", func(t *testing.T) {
		cfg := configs.GetConfig()
		cfg.Balance.RefineBaseDifficulty = 10
		cfg.Balance.CraftFloor = 1e-12
		configs.SetConfigForTest(t, cfg)

		u, r := getTestUserAndRoom(t)
		r.Station = "forge"
		r.Lamp = rooms.LampPtr(60)
		u.Character.Stats.Perception.ValueAdj = 5000

		poor := items.New(ucRefineRawId)
		poor.MaterialQuality = items.QualityPoor
		fine := items.New(ucRefineRawId)
		fine.MaterialQuality = items.QualityFine
		u.Character.Items = []items.Item{poor, fine}
		u.Character.ComponentItems = nil

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err := Refine("fine iron ore", u, r, events.CmdNone)
		require.NoError(t, err)
		outFine := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, outFine, "You refine Fine Iron Ore into")

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err = Refine("poor iron ore", u, r, events.CmdNone)
		require.NoError(t, err)
		outPoor := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, outPoor, "You refine Poor Iron Ore into")
	})

	t.Run("station refusal uses generic crafting station copy", func(t *testing.T) {
		u, r := getTestUserAndRoom(t)
		r.Station = ""
		r.Lamp = rooms.LampPtr(60)
		u.Character.Mutations = nil
		u.Character.Items = []items.Item{items.New(ucRefineRawId)}

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err := Refine("iron ore", u, r, events.CmdNone)
		require.NoError(t, err)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, out, actions.StationRefusalText("refine"))
		assert.Len(t, u.Character.Items, 1)
	})

	t.Run("Walking Chrysalis refines off-station", func(t *testing.T) {
		t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
			"walking-chrysalis": {
				Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}},
			},
		}))
		cfg := configs.GetConfig()
		cfg.Balance.RefineBaseDifficulty = 10
		cfg.Balance.CraftFloor = 1e-12
		configs.SetConfigForTest(t, cfg)

		u, r := getTestUserAndRoom(t)
		r.Station = ""
		r.Lamp = rooms.LampPtr(60)
		u.Character.Stats.Perception.ValueAdj = 5000
		u.Character.Mutations = map[string]int{"walking-chrysalis": 1}
		u.Character.Items = []items.Item{items.New(ucRefineRawId)}
		u.Character.ComponentItems = nil

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err := Refine("iron ore", u, r, events.CmdNone)
		require.NoError(t, err)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, out, "You refine Iron Ore into")
	})

	t.Run("darkness refusal blocks refining", func(t *testing.T) {
		u, r := getTestUserAndRoom(t)
		r.Station = "forge"
		r.Biome = "cave"
		r.Lamp = rooms.LampPtr(0)
		u.Character.Items = []items.Item{items.New(ucRefineRawId)}

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err := Refine("iron ore", u, r, events.CmdNone)
		require.NoError(t, err)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.Contains(t, out, "can't see well enough")
		assert.Len(t, u.Character.Items, 1)
	})

	t.Run("not found sanitizes ANSI markup via refusal.NotCarrying", func(t *testing.T) {
		u, r := getTestUserAndRoom(t)
		r.Station = "forge"
		r.Lamp = rooms.LampPtr(60)
		u.Character.Items = nil
		u.Character.ComponentItems = nil

		events.DrainQueuedMessagesForTest(u.UserId)
		_, err := Refine(`<ansi fg="alert-5">spoof</ansi>`, u, r, events.CmdNone)
		require.NoError(t, err)

		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		assert.NotContains(t, out, `fg="alert-5"`)
		assert.Contains(t, out, "You aren't carrying 'spoof'.")
		assert.Contains(t, out, "inventory")
	})
}
