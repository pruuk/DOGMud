package usercommands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// The `inventory` screen, locked byte for byte (touch 3b-0a). The pack, a
// worn bandolier and the component bag each stack by items.SameStack, with
// spoiled potions kept apart in the pack and the bandolier only. Run with
// UPDATE_INVENTORY_GOLDEN=1 to rewrite testdata/inventory.golden.
const (
	igRation   = 98801
	igLantern  = 98802
	igSword    = 98803
	igPotion   = 98804
	igBand     = 98805
	igBag      = 98806
	igHerb     = 98807
	igWand     = 98808
	igNow      = uint64(5_000_000)
	igGoldenFn = "inventory.golden"
)

func TestInventoryGolden(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t)
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		igRation:  {ItemId: igRation, Name: "Trail Ration", NameSimple: "ration", Type: items.Food, Subtype: items.Edible, Weight: 0.5, Value: 2},
		igLantern: {ItemId: igLantern, Name: "Brass Lantern", NameSimple: "lantern", Type: items.Object, Subtype: items.Mundane, Weight: 1, Value: 5},
		igSword:   {ItemId: igSword, Name: "Iron Sword", NameSimple: "sword", Type: items.Weapon, Subtype: items.Slashing, Weight: 3, Value: 9},
		igPotion: {ItemId: igPotion, Name: "Healing Salve", NameSimple: "salve", Type: items.Potion, Subtype: items.Drinkable,
			Weight: 0.1, Value: 4, Aging: items.AgingThresholds{FermentRounds: 1000, PeakRounds: 5000, DecayRounds: 15000, SpoilRounds: 25000}},
		igBand: {ItemId: igBand, Name: "Leather Bandolier", NameSimple: "bandolier", Type: items.Belt, Subtype: items.Wearable,
			IsBandolier: true, BandolierCapacity: 12, Weight: 1, Value: 8},
		igBag:  {ItemId: igBag, Name: "Crafter's Satchel", NameSimple: "satchel", Type: items.ComponentBag, Subtype: items.Wearable, Weight: 1, Value: 8},
		igHerb: {ItemId: igHerb, Name: "Moss Sprig", NameSimple: "moss", Type: items.Object, Subtype: items.Mundane, IsComponent: true, Weight: 0.1, Value: 1},
		igWand: {ItemId: igWand, Name: "Spark Wand", NameSimple: "wand", Type: items.Object, Subtype: items.Usable, Uses: 3, Weight: 0.5, Value: 7},
	}))
	util.SetRoundCountForTest(igNow)
	t.Cleanup(util.ResetRoundCountForTest)

	user, room := getTestUserAndRoom(t)
	c := user.Character
	origItems, origPotions, origComps, origEq, origSkills :=
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment, c.Skills
	t.Cleanup(func() {
		c.Items, c.PotionItems, c.ComponentItems, c.Equipment, c.Skills =
			origItems, origPotions, origComps, origEq, origSkills
	})

	c.Skills = map[string]int{}
	c.SetSkill(string(skills.Alchemy), 6)
	c.Equipment.Belt = items.New(igBand) // a plain belt: it does not preserve
	c.Equipment.ComponentBag = items.New(igBag)

	many := func(id, n int, edit func(*items.Item)) []items.Item {
		var out []items.Item
		for i := 0; i < n; i++ {
			it := items.New(id)
			if edit != nil {
				edit(&it)
			}
			out = append(out, it)
		}
		return out
	}
	spoiledAge := func(it *items.Item) { it.CraftedRound = igNow - 100000 }
	freshAge := func(it *items.Item) { it.CraftedRound = igNow - 10 }
	questGiven := func(it *items.Item) { it.QuestGiven = true }
	enchanted := func(it *items.Item) { it.EnchantType = "flaming"; it.EnchantTier = 2 }
	charged := func(it *items.Item) { it.Uses = 3 }

	var pack []items.Item
	pack = append(pack, many(igRation, 3, nil)...)
	pack = append(pack, many(igLantern, 1, nil)...)
	pack = append(pack, many(igLantern, 1, questGiven)...)
	pack = append(pack, many(igSword, 1, nil)...)
	pack = append(pack, many(igSword, 1, enchanted)...)
	pack = append(pack, many(igPotion, 2, freshAge)...)
	pack = append(pack, many(igPotion, 1, spoiledAge)...)
	pack = append(pack, many(igWand, 1, charged)...)
	c.Items = pack

	var belt []items.Item
	belt = append(belt, many(igPotion, 2, freshAge)...)
	belt = append(belt, many(igPotion, 1, spoiledAge)...)
	c.PotionItems = belt

	c.ComponentItems = many(igHerb, 5, nil)

	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Inventory("", user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	out := strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")

	// The fixture really holds the cases the golden is for.
	require.Contains(t, out, "(turned)")
	require.Contains(t, out, "(quest gear)")
	require.Contains(t, out, "Trail Ration")
	require.Contains(t, out, "(x3)")
	require.Contains(t, out, "Moss Sprig")
	require.Contains(t, out, "(x5)")

	// The template is CRLF; .gitattributes pins *.golden to LF, so compare
	// with line endings normalised (the screen's text is otherwise exact).
	out = strings.ReplaceAll(out, "\r\n", "\n")

	path := filepath.Join("testdata", igGoldenFn)
	if os.Getenv("UPDATE_INVENTORY_GOLDEN") != "" {
		require.NoError(t, os.MkdirAll("testdata", 0o755))
		require.NoError(t, os.WriteFile(path, []byte(out), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run once with UPDATE_INVENTORY_GOLDEN=1")
	require.Equal(t, string(want), out)
}
